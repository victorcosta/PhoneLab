package main

// HTTPS da casa: o Caddy emite os certificados com a própria autoridade (local_certs)
// e cada site ganha também o endereço https://, sem perder o http:// (acesso pelo IP,
// teste do roteador e aparelhos que ainda não instalaram o certificado).

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
)

// o Caddy roda com HOME=/var/lib/caddy
const caddyRootCert = "/var/lib/caddy/.local/share/caddy/pki/authorities/local/root.crt"

var httpsGlobals = []string{"local_certs", "skip_install_trust"}

func scheme() string {
	if cfg.HTTPS {
		return "https://"
	}
	return "http://"
}

// caddyHTTPS liga (on) ou desliga o HTTPS no Caddyfile inteiro.
func caddyHTTPS(content string, on bool) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines)+4)
	depth := 0
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if depth == 0 && siteHeader.MatchString(l) && !strings.HasPrefix(t, "(") {
			l = httpsHeader(l, on)
		}
		if depth == 1 && slices.Contains(httpsGlobals, t) {
			depth += strings.Count(l, "{") - strings.Count(l, "}")
			continue // tira; se for para ligar, volta logo abaixo
		}
		depth += strings.Count(l, "{") - strings.Count(l, "}")
		if depth < 0 {
			depth = 0
		}
		out = append(out, l)
	}
	res := strings.Join(out, "\n")
	res = strings.Replace(res, "{\n}\n\n", "", 1) // bloco global que ficou vazio
	if !on {
		return res
	}
	g := "\t" + strings.Join(httpsGlobals, "\n\t") + "\n"
	if strings.HasPrefix(strings.TrimLeft(res, "\n"), "{\n") {
		res = strings.TrimLeft(res, "\n")
		return "{\n" + g + res[2:]
	}
	return "{\n" + g + "}\n\n" + res
}

// httpsHeader acrescenta (ou tira) https://nome ao lado de cada http://nome. IPs ficam só em http.
func httpsHeader(line string, on bool) string {
	m := siteHeader.FindStringSubmatch(line)
	var hosts []string
	have := map[string]bool{}
	for _, h := range strings.Split(m[1], ",") {
		if h = strings.TrimSpace(h); h != "" {
			have[strings.ToLower(h)] = true
		}
	}
	for _, h := range strings.Split(m[1], ",") {
		h = strings.TrimSpace(h)
		if h == "" || (strings.HasPrefix(h, "https://") && !on) {
			continue
		}
		hosts = append(hosts, h)
		name, ok := strings.CutPrefix(h, "http://")
		if on && ok && net.ParseIP(strings.Split(name, ":")[0]) == nil && !strings.Contains(name, ":") && !have["https://"+strings.ToLower(name)] {
			hosts = append(hosts, "https://"+name)
		}
	}
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	return indent + strings.Join(hosts, ", ") + " {"
}

func handleHTTPS(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On bool `json:"on"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256)).Decode(&body); err != nil {
		writeErr(w, 400, "pedido inválido")
		return
	}
	c, err := readCaddy()
	if err != nil {
		writeErr(w, 500, "não consegui ler o Caddyfile: "+err.Error())
		return
	}
	prev := cfg.HTTPS
	cfg.HTTPS = body.On // o firewall (porta 443) segue esta opção
	ok, out := applyCaddy(caddyHTTPS(c, body.On))
	if !ok {
		cfg.HTTPS = prev
		writeErr(w, 500, "o Caddy recusou a mudança: "+out)
		return
	}
	if err := saveConfig(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "output": out})
}

func handleRootCert(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(caddyRootCert)
	if mock {
		b, err = []byte("-----BEGIN CERTIFICATE-----\n(certificado simulado)\n-----END CERTIFICATE-----\n"), nil
	}
	if err != nil {
		writeErr(w, 404, "o Caddy ainda não criou o certificado da casa. Ligue o HTTPS e espere alguns segundos.")
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="phonelab-`+strings.ReplaceAll(domain(), ".", "-")+`.crt"`)
	w.Write(b)
}
