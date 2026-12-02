package main

// Primeiro acesso (assistente), AdGuard configurado sem o assistente dele,
// migração das instalações v0.1 e "phonelab reset-password".

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const adguardYAML = "/etc/adguardhome/AdGuardHome.yaml"

// ---------------------------------------------------------------- AdGuard automático

// setupAdGuard responde o assistente do AdGuard pela API de instalação: interface web na
// 8080, DNS na 53, usuário e senha gerados. A porta 3000 só é usada por aqui (localhost):
// o firewall não a abre, então ninguém da rede consegue tomar o AdGuard nesse meio-tempo.
func setupAdGuard(j *Job) error {
	if fi, err := os.Stat(adguardYAML); err == nil && fi.Size() > 0 {
		j.log("O AdGuard já tinha configuração; ela foi mantida.")
		ensureRewrites()
		return nil
	}
	j.log("Configurando o AdGuard (você não precisa abrir o assistente dele)…")
	if !waitHTTP("http://127.0.0.1:3000/", 90*time.Second) {
		return errors.New("o AdGuard não respondeu na porta 3000 para ser configurado")
	}
	user, pass := "phonelab", newToken()[:24]
	ent := func(port int) map[string]any { return map[string]any{"ip": "0.0.0.0", "port": port} }
	body, _ := json.Marshal(map[string]any{"web": ent(8080), "dns": ent(53), "username": user, "password": pass})
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Post("http://127.0.0.1:3000/control/install/configure", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("não consegui configurar o AdGuard: %v", err)
	}
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("o AdGuard recusou a configuração (%d): %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	cfg.AdGuardURL, cfg.AdGuardUser, cfg.AdGuardPass = "http://127.0.0.1:8080", user, pass
	if err := saveConfig(); err != nil {
		return fmt.Errorf("não consegui guardar o usuário do AdGuard: %v", err)
	}
	info := fmt.Sprintf("Usuário: %s\nSenha: %s\n\nO painel usa este usuário para falar com o AdGuard: se trocar a senha, a parte de DNS do painel para.\n", user, pass)
	os.WriteFile(filepath.Join(cfg.StateDir, "apps", "adguard.info"), []byte(info), 0600)
	j.log("Usuário %s criado (a senha aparece no botão Acesso).", user)
	deadline := time.Now().Add(60 * time.Second)
	for agDo("GET", "/control/status", nil, nil) != nil {
		if time.Now().After(deadline) {
			return errors.New("o AdGuard foi configurado, mas não voltou a responder na porta 8080")
		}
		time.Sleep(2 * time.Second)
	}
	ensureRewrites()
	// o padrão do AdGuard (20 consultas/s somando a casa toda) deixa sites pesados lentos
	if err := agDo("POST", "/control/dns_config", dnsRecommended, nil); err != nil {
		j.log("Aviso: não consegui aplicar o desempenho recomendado do DNS (%v); ajuste em DNS → Desempenho.", err)
	} else {
		j.log("DNS com Cloudflare + Quad9 em paralelo, cache otimista e sem limite de consultas.")
	}
	j.log("DNS na porta 53 e nomes %s e *.%s cadastrados.", domain(), domain())
	return nil
}

// waitHTTP espera alguém responder no endereço.
func waitHTTP(url string, max time.Duration) bool {
	c := &http.Client{Timeout: 3 * time.Second}
	for deadline := time.Now().Add(max); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		if resp, err := c.Get(url); err == nil {
			resp.Body.Close()
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- migração v0.1

// migrateCoreApps: na v0.1 o instalador instalava AdGuard e Netdata direto. Se o serviço
// existe e o app não está marcado, marca como instalado (nada é reinstalado) e garante o
// firewall, que agora é por app.
func migrateCoreApps() {
	for id := range coreApps {
		a := catalogByID(id)
		if a.ID == "" || appInstalled(id) {
			continue
		}
		if _, err := os.Stat("/etc/systemd/system/" + a.Service + ".service"); err != nil {
			continue
		}
		os.WriteFile(markerPath(id), []byte(time.Now().Format(time.RFC3339)), 0600)
		if len(a.Extra) > 0 {
			writeExtraFirewall(a)
		}
		if c, err := readCaddy(); err == nil {
			syncCaddyFirewall(c)
		}
		log.Printf("migração: %s marcado como app instalado", a.Name)
	}
}

// ---------------------------------------------------------------- assistente de primeiro acesso

var (
	setupMu  sync.Mutex
	reName   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?$`)
	reDomain = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{1,62}$`)
)

// sem senha = primeiro acesso (no modo simulado sem arquivo de config, entra direto)
func setupNeeded() bool { return cfg.PasswordSHA256 == "" && !(mock && !cfgLoaded) }

// fromLAN: só aceita quem está na rede local. O X-Forwarded-For só vale se veio do Caddy
// (conexão local); direto na 8090, qualquer um poderia inventar o cabeçalho.
func fromLAN(r *http.Request) bool {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	if ip != nil && ip.IsLoopback() {
		if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
			parts := strings.Split(xf, ",")
			ip = net.ParseIP(strings.TrimSpace(parts[len(parts)-1]))
		}
	}
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast())
}

func handleSetupInfo(w http.ResponseWriter, r *http.Request) {
	if !setupNeeded() {
		writeJSON(w, map[string]bool{"needed": false})
		return
	}
	writeJSON(w, map[string]any{"needed": true, "lan": fromLAN(r), "name": hostName(), "domain": domain(), "ip": hostIP(cfg.Interface)})
}

func handleSetup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
		Name     string `json:"name"`
		Domain   string `json:"domain"`
		Blocker  string `json:"blocker"` // "adguard" ou "" (nenhum)
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	name, dom := strings.ToLower(strings.TrimSpace(body.Name)), strings.Trim(strings.ToLower(strings.TrimSpace(body.Domain)), ".")
	setupMu.Lock()
	defer setupMu.Unlock()
	switch {
	case !setupNeeded():
		writeErr(w, 403, "o PhoneLab já foi configurado. Para recomeçar, rode no servidor: sudo phonelab reset-password")
		return
	case !fromLAN(r):
		writeErr(w, 403, "o primeiro acesso só pode ser feito de um aparelho na rede da casa")
		return
	case len(body.Password) < 4:
		writeErr(w, 400, "a senha precisa ter pelo menos 4 caracteres")
		return
	case !reName.MatchString(name):
		writeErr(w, 400, "nome do servidor inválido: use letras minúsculas, números e hífen (ex.: nexus)")
		return
	case !reDomain.MatchString(dom) || len(dom) > 200:
		writeErr(w, 400, "domínio inválido (ex.: casa.lan)")
		return
	case strings.HasSuffix(dom, ".local"):
		writeErr(w, 400, "não use .local (é reservado para outra coisa e não funciona bem); prefira .lan")
		return
	case body.Blocker != "" && body.Blocker != "adguard":
		writeErr(w, 400, "bloqueador desconhecido")
		return
	}
	if name != hostName() && !mock {
		if err := setHostname(hostName(), name); err != nil {
			writeErr(w, 500, "não consegui trocar o nome do servidor: "+err.Error())
			return
		}
	}
	if old := domain(); dom != old {
		if c, err := readCaddy(); err == nil {
			if next := renameCaddyDomain(c, old, dom); next != c {
				if ok, out := applyCaddy(next); !ok {
					writeErr(w, 500, "o Caddy recusou o domínio novo: "+out)
					return
				}
			}
		}
		cfg.Domain = dom
	}
	sum := sha256.Sum256([]byte(body.Password))
	cfg.PasswordSHA256 = hex.EncodeToString(sum[:])
	if err := saveConfig(); err != nil {
		cfg.PasswordSHA256 = ""
		writeErr(w, 500, err.Error())
		return
	}
	startSession(w)
	out := map[string]any{"ok": true}
	if a := catalogByID("adguard"); body.Blocker == "adguard" && a.ID != "" && !appInstalled(a.ID) {
		if msg := portConflict(a); msg != "" {
			out["warning"] = msg
		} else if j, err := startInstall(a); err != nil {
			out["warning"] = err.Error()
		} else {
			out["job"] = j.ID
		}
	}
	writeJSON(w, out)
}

// setHostname troca o nome do aparelho e o /etc/hosts (senão o sudo reclama do nome).
func setHostname(old, name string) error {
	if out, err := run(15*time.Second, "hostnamectl", "set-hostname", name); err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	b, err := os.ReadFile("/etc/hosts")
	if err != nil {
		return nil
	}
	lines, found := strings.Split(strings.TrimRight(string(b), "\n"), "\n"), false
	for i, l := range lines {
		f := strings.Fields(l)
		if len(f) < 2 || (f[0] != "127.0.0.1" && f[0] != "127.0.1.1") {
			continue
		}
		for k := 1; k < len(f); k++ {
			if f[k] == old {
				f[k] = name
			}
			found = found || f[k] == name
		}
		lines[i] = f[0] + "\t" + strings.Join(f[1:], " ")
	}
	if !found {
		lines = append(lines, "127.0.1.1\t"+name)
	}
	return writeAtomic("/etc/hosts", []byte(strings.Join(lines, "\n")+"\n"), 0644)
}

// renameCaddyDomain troca o domínio nos endereços dos sites (http://velho, http://x.velho).
func renameCaddyDomain(content, old, dom string) string {
	re := regexp.MustCompile(`(//|\.)` + regexp.QuoteMeta(old) + `([,\s{:/]|$)`)
	lines := strings.Split(content, "\n")
	for i, l := range lines {
		if siteHeader.MatchString(l) {
			lines[i] = re.ReplaceAllString(l, "${1}"+dom+"${2}")
		}
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------- reset pelo SSH

// resetPasswordCmd: "sudo phonelab reset-password" apaga a senha e as sessões; o painel
// volta ao primeiro acesso (domínio, apps e dados ficam como estão).
func resetPasswordCmd(args []string) int {
	fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	path := fs.String("config", "/etc/phonelab/config.json", "arquivo de configuração")
	if fs.Parse(args) != nil {
		return 2
	}
	b, err := os.ReadFile(*path)
	var m map[string]any
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "não consegui ler a config (rode com sudo):", err)
		return 1
	}
	m["password_sha256"] = ""
	b, _ = json.MarshalIndent(m, "", "  ")
	if err := writeAtomic(*path, b, 0600); err != nil {
		fmt.Fprintln(os.Stderr, "não consegui gravar a config (rode com sudo):", err)
		return 1
	}
	state, _ := m["state_dir"].(string)
	if state == "" {
		state = "/var/lib/phonelab"
	}
	os.Remove(filepath.Join(state, "sessions.json"))
	if out, err := exec.Command("systemctl", "restart", "phonelab").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "senha apagada, mas não consegui reiniciar o painel: %s\nRode: sudo systemctl restart phonelab\n", strings.TrimSpace(string(out)))
		return 1
	}
	fmt.Println("Senha apagada. Abra o painel (http://IP:8090) num aparelho da rede da casa para configurar de novo.")
	return 0
}
