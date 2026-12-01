package main

// Acesso de fora com WireGuard. O painel cuida de tudo: chaves (X25519 da stdlib),
// interface wg0, firewall e aparelhos. Túnel dividido: pelo túnel só passam o servidor
// e o DNS (o AdGuard continua bloqueando fora de casa); o resto da internet do celular
// sai direto, sem NAT. A chave privada de cada aparelho só aparece uma vez, no QR.

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	wgIface = "wg0"
	wgNet   = "10.66.0." // servidor .1, aparelhos .2 a .254
	wgFW    = "/etc/nftables.d/64_phonelab_wg.nft"
)

type wgPeer struct {
	Name    string `json:"name"`
	Pub     string `json:"pub"`
	IP      string `json:"ip"`
	Created string `json:"created"`
}

type wgState struct {
	Enabled  bool     `json:"enabled"`
	Endpoint string   `json:"endpoint"` // IP público ou nome (DDNS) da casa
	Port     int      `json:"port"`
	Private  string   `json:"private_key"`
	Peers    []wgPeer `json:"peers"`
}

var (
	wgMu     sync.Mutex
	wg       wgState
	reWgName = regexp.MustCompile(`^[\p{L}0-9][\p{L}0-9 ._-]{0,31}$`)
	reWgEnd  = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,252})$`)
)

func wgPath() string { return statePath("wireguard.json") }

func loadWG() {
	if b, err := os.ReadFile(wgPath()); err == nil {
		json.Unmarshal(b, &wg)
	}
	if wg.Port == 0 {
		wg.Port = 51820
	}
}

func saveWG() error {
	if mock {
		return nil
	}
	b, _ := json.MarshalIndent(wg, "", "  ")
	return writeAtomic(wgPath(), b, 0600) // tem a chave privada do servidor
}

func wgKeys() (priv, pub string, err error) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(k.Bytes()), base64.StdEncoding.EncodeToString(k.PublicKey().Bytes()), nil
}

func wgPubOf(priv string) string {
	b, err := base64.StdEncoding.DecodeString(priv)
	if err != nil {
		return ""
	}
	k, err := ecdh.X25519().NewPrivateKey(b)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
}

// wgConf é a config no formato do "wg setconf" (sem Address/DNS, que são do wg-quick).
func wgConf() string {
	var b strings.Builder
	fmt.Fprintf(&b, "[Interface]\nPrivateKey = %s\nListenPort = %d\n", wg.Private, wg.Port)
	for _, p := range wg.Peers {
		fmt.Fprintf(&b, "\n# %s\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\n", p.Name, p.Pub, p.IP)
	}
	return b.String()
}

// wgApply sobe (ou derruba) a wg0 e o firewall conforme o estado. Chamado com wgMu travado.
func wgApply() error {
	if mock {
		return nil
	}
	if !wg.Enabled {
		run(10*time.Second, "ip", "link", "del", "dev", wgIface)
		if _, err := os.Stat(wgFW); err == nil {
			os.Remove(wgFW)
			run(30*time.Second, "systemctl", "restart", "nftables")
		}
		return nil
	}
	conf := statePath("wg0.conf")
	if err := writeAtomic(conf, []byte(wgConf()), 0600); err != nil {
		return err
	}
	if out, err := run(10*time.Second, "modprobe", "wireguard"); err != nil {
		return fmt.Errorf("o kernel deste aparelho não tem WireGuard (%s)", strings.TrimSpace(out))
	}
	run(10*time.Second, "ip", "link", "add", "dev", wgIface, "type", "wireguard") // já existe = ok
	for _, c := range [][]string{
		{"wg", "setconf", wgIface, conf},
		{"ip", "address", "replace", wgNet + "1/24", "dev", wgIface},
		{"ip", "link", "set", "up", "dev", wgIface},
	} {
		if out, err := run(10*time.Second, c[0], c[1:]...); err != nil {
			return fmt.Errorf("%s: %s", strings.Join(c, " "), strings.TrimSpace(out))
		}
	}
	rule := fmt.Sprintf("table inet filter {\n\tchain input {\n\t\tiifname \"wlan*\" udp dport %d accept comment \"PhoneLab: WireGuard\"\n\t\tiifname \"%s\" accept comment \"PhoneLab: aparelhos do WireGuard\"\n\t}\n}\n", wg.Port, wgIface)
	if old, _ := os.ReadFile(wgFW); string(old) != rule {
		os.WriteFile(wgFW, []byte(rule), 0644)
		if out, err := run(30*time.Second, "systemctl", "restart", "nftables"); err != nil {
			return errors.New("firewall: " + strings.TrimSpace(out))
		}
	}
	return nil
}

// wgKeeper recria a wg0 no boot (o painel é quem guarda a config).
func wgKeeper() {
	wgMu.Lock()
	defer wgMu.Unlock()
	loadWG()
	if wg.Enabled {
		if err := wgApply(); err != nil {
			log.Printf("WireGuard: %v", err)
		}
	}
}

// último contato de cada aparelho (wg show wg0 latest-handshakes)
func wgHandshakes() map[string]int64 {
	out := map[string]int64{}
	if mock {
		for i, p := range wg.Peers {
			if i == 0 {
				out[p.Pub] = time.Now().Add(-2 * time.Minute).Unix()
			}
		}
		return out
	}
	s, _ := run(5*time.Second, "wg", "show", wgIface, "latest-handshakes")
	for _, l := range strings.Split(s, "\n") {
		if f := strings.Fields(l); len(f) == 2 {
			n, _ := strconv.ParseInt(f[1], 10, 64)
			out[f[0]] = n
		}
	}
	return out
}

func handleWG(w http.ResponseWriter, r *http.Request) {
	wgMu.Lock()
	defer wgMu.Unlock()
	hs := wgHandshakes()
	type peerView struct {
		wgPeer
		Last int64 `json:"last_handshake"`
	}
	peers := []peerView{}
	for _, p := range wg.Peers {
		peers = append(peers, peerView{p, hs[p.Pub]})
	}
	writeJSON(w, map[string]any{"enabled": wg.Enabled, "endpoint": wg.Endpoint, "port": wg.Port, "peers": peers, "server_ip": hostIP(cfg.Interface)})
}

// handleWGSetup liga/desliga e grava o endereço público. Ligar instala o "wg" se faltar.
func handleWGSetup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On       bool   `json:"on"`
		Endpoint string `json:"endpoint"`
		Port     int    `json:"port"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeErr(w, 400, "pedido inválido")
		return
	}
	body.Endpoint = strings.TrimSpace(body.Endpoint)
	if body.On && !reWgEnd.MatchString(body.Endpoint) {
		writeErr(w, 400, "informe o IP público ou o nome (DDNS) da sua casa, sem http:// (ex.: minhacasa.duckdns.org)")
		return
	}
	if body.Port == 0 {
		body.Port = 51820
	}
	if body.Port < 1024 || body.Port > 65535 {
		writeErr(w, 400, "porta inválida")
		return
	}
	if body.On && !mock {
		if _, err := exec.LookPath("wg"); err != nil {
			if out, err := run(5*time.Minute, "apk", "add", "-q", "--no-progress", "wireguard-tools-wg", "libqrencode-tools"); err != nil {
				writeErr(w, 500, "não consegui instalar o WireGuard: "+strings.TrimSpace(out))
				return
			}
		}
	}
	wgMu.Lock()
	defer wgMu.Unlock()
	prev := wg
	if wg.Private == "" {
		priv, _, err := wgKeys()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		wg.Private = priv
	}
	wg.Enabled, wg.Port = body.On, body.Port
	if body.On {
		wg.Endpoint = body.Endpoint
	}
	if err := wgApply(); err != nil {
		wg = prev
		wgApply()
		writeErr(w, 500, err.Error())
		return
	}
	if err := saveWG(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleWGAdd cria um aparelho e devolve a config dele (com a chave privada) uma única vez.
func handleWGAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	name := strings.TrimSpace(body.Name)
	if !reWgName.MatchString(name) {
		writeErr(w, 400, "dê um nome ao aparelho (ex.: Celular da Ana)")
		return
	}
	wgMu.Lock()
	defer wgMu.Unlock()
	if !wg.Enabled {
		writeErr(w, 400, "ligue o acesso de fora primeiro")
		return
	}
	used := map[string]bool{}
	for _, p := range wg.Peers {
		used[p.IP] = true
		if strings.EqualFold(p.Name, name) {
			writeErr(w, 409, "já existe um aparelho com esse nome")
			return
		}
	}
	ip := ""
	for i := 2; i < 255 && ip == ""; i++ {
		if c := wgNet + strconv.Itoa(i); !used[c] {
			ip = c
		}
	}
	if ip == "" {
		writeErr(w, 409, "limite de aparelhos atingido")
		return
	}
	priv, pub, err := wgKeys()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	wg.Peers = append(wg.Peers, wgPeer{Name: name, Pub: pub, IP: ip, Created: time.Now().Format(time.RFC3339)})
	if err := wgApply(); err != nil {
		wg.Peers = wg.Peers[:len(wg.Peers)-1]
		wgApply()
		writeErr(w, 500, err.Error())
		return
	}
	if err := saveWG(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// túnel dividido: só o servidor (IP da casa e do túnel) passa pelo WireGuard
	conf := fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\nDNS = %s1\n\n[Peer]\nPublicKey = %s\nEndpoint = %s:%d\nAllowedIPs = %s1/32, %s/32\nPersistentKeepalive = 25\n",
		priv, ip, wgNet, wgPubOf(wg.Private), wg.Endpoint, wg.Port, wgNet, hostIP(cfg.Interface))
	writeJSON(w, map[string]string{"config": conf, "qr": qrSVG(conf)})
}

func qrSVG(text string) string {
	if mock {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="#fff"/><text x="1" y="6" font-size="2">QR (simulação)</text></svg>`
	}
	cmd := exec.Command("qrencode", "-t", "SVG", "-o", "-", "-m", "2")
	cmd.Stdin = strings.NewReader(text)
	var out bytes.Buffer
	cmd.Stdout = &out
	if cmd.Run() != nil {
		return ""
	}
	return out.String()
}

func handleWGRemove(w http.ResponseWriter, r *http.Request) {
	ip := r.PathValue("ip")
	wgMu.Lock()
	defer wgMu.Unlock()
	prev := wg.Peers
	var keep []wgPeer
	for _, p := range wg.Peers {
		if p.IP != ip {
			keep = append(keep, p)
		}
	}
	if len(keep) == len(prev) {
		writeErr(w, 404, "aparelho não encontrado")
		return
	}
	wg.Peers = keep
	if err := wgApply(); err != nil {
		wg.Peers = prev
		writeErr(w, 500, err.Error())
		return
	}
	if err := saveWG(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
