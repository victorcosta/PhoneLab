package main

// Loja de apps: catálogo testado em celulares com postmarketOS/Nura (ARMv7 e ARM64).
// Instalar = baixar/instalar + serviço systemd + endereço no Caddy + firewall.
// Desinstalar desfaz tudo (os dados só são apagados se pedido).

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// funções de apoio disponíveis para todos os scripts
const prelude = `
set -e
APPS="$STATE_DIR/apps"
mkdir -p "$APPS"
randpass() { tr -dc 'A-Za-z0-9' </dev/urandom | head -c 14; }
gh_asset() { # dono/repo regex -> URL do arquivo do último Release
  u=$(wget -qO- "https://api.github.com/repos/$1/releases/latest" 2>/dev/null \
    | grep -o '"browser_download_url": *"[^"]*"' | sed 's/.*"\(https[^"]*\)"$/\1/' | grep -E "$2" | head -n1)
  if [ -z "$u" ]; then # API sem cota (comum atrás de CGNAT): usa as páginas de Releases, que não têm esse limite
    t=$(wget -S --spider "https://github.com/$1/releases/latest" 2>&1 | sed -n 's/.*[Ll]ocation: .*\/releases\/tag\/\([^ ]*\).*/\1/p' | head -n1 | tr -d '\r')
    [ -n "$t" ] && u=$(wget -qO- "https://github.com/$1/releases/expanded_assets/$t" \
      | grep -o 'href="/[^"]*/releases/download/[^"]*"' | sed 's|^href="|https://github.com|; s|"$||' | grep -E "$2" | head -n1)
  fi
  echo "$u"
}
fetch_bin() { # url nome-do-binario destino
  t=$(mktemp -d)
  echo "Baixando $1"
  wget -q -O "$t/pkg.tgz" "$1"
  tar xzf "$t/pkg.tgz" -C "$t"
  f=$(find "$t" -type f -name "$2" | head -n1)
  [ -n "$f" ] || { echo "Binário $2 não encontrado no pacote"; exit 1; }
  install -m 755 "$f" "$3"
  rm -rf "$t"
  echo "Instalado em $3"
}
mkuser() { # usuario pasta
  id "$1" >/dev/null 2>&1 || adduser -S -D -H -h "$2" -s /sbin/nologin "$1"
  mkdir -p "$2"; chown -R "$1" "$2"
}
unit() { # nome usuario pasta comando  (UNIT_ENV opcional: "A=1 B=2")
  {
    echo "[Unit]"; echo "Description=$1 (PhoneLab)"; echo "After=network-online.target"; echo "Wants=network-online.target"
    echo; echo "[Service]"; echo "User=$2"; echo "WorkingDirectory=$3"
    for e in $UNIT_ENV; do echo "Environment=$e"; done
    echo "ExecStart=$4"; echo "Restart=on-failure"; echo "RestartSec=5"
    echo; echo "[Install]"; echo "WantedBy=multi-user.target"
  } > "/etc/systemd/system/$1.service"
  systemctl daemon-reload
  systemctl enable "$1" >/dev/null 2>&1
  systemctl restart "$1"
  echo "Serviço $1 iniciado"
}
dropunit() {
  systemctl disable --now "$1" >/dev/null 2>&1 || true
  rm -f "/etc/systemd/system/$1.service"
  systemctl daemon-reload
}
`

// ---------------------------------------------------------------- estado

var mockInstalled = map[string]bool{"filebrowser": true, "adguard": true, "netdata": true}

func markerPath(id string) string { return filepath.Join(cfg.StateDir, "apps", id+".installed") }

func appInstalled(id string) bool {
	if mock {
		return mockInstalled[id]
	}
	_, err := os.Stat(markerPath(id))
	return err == nil
}

func installedApps() []App {
	var out []App
	for _, a := range catalogApps() {
		if appInstalled(a.ID) {
			out = append(out, a)
		}
	}
	return out
}

func allShortcuts() []Shortcut {
	out := append([]Shortcut{}, cfg.Shortcuts...)
	for _, a := range installedApps() {
		out = append(out, Shortcut{Name: a.Name, URL: appURL(a.Host), Icon: a.Icon, Desc: a.Category})
	}
	return out
}

type AppView struct {
	App
	Installed bool    `json:"installed"`
	State     string  `json:"state"`
	URL       string  `json:"url"`
	HasInfo   bool    `json:"has_info"`
	MemMB     float64 `json:"mem_mb"`
}

func handleApps(w http.ResponseWriter, r *http.Request) {
	var out []AppView
	for _, a := range catalogApps() {
		a.Install, a.Remove, a.Purge = nil, nil, nil // scripts ficam só no servidor
		a.Tips = strings.ReplaceAll(withDomain(a.Tips), "{topic}", cfg.NtfyTopic)
		a.Desc = withDomain(a.Desc)
		v := AppView{App: a, Installed: appInstalled(a.ID), URL: appURL(a.Host)}
		if v.Installed {
			si := serviceInfo(a.Service)
			v.State, v.MemMB = si.Active, si.MemMB
			if mock {
				v.HasInfo = true
			} else if _, err := os.Stat(filepath.Join(cfg.StateDir, "apps", a.ID+".info")); err == nil {
				v.HasInfo = true
			}
		}
		out = append(out, v)
	}
	used, total := readMem()
	writeJSON(w, map[string]any{"apps": out, "mem": map[string]int64{"used": used, "total": total}, "catalog": catalogStatus()})
}

func handleAppInfo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if catalogByID(id).ID == "" {
		writeErr(w, 404, "app desconhecido")
		return
	}
	if mock {
		writeJSON(w, map[string]string{"info": "Usuário: admin\nSenha: (exemplo do modo simulado)"})
		return
	}
	b, err := os.ReadFile(filepath.Join(cfg.StateDir, "apps", id+".info"))
	if err != nil {
		writeErr(w, 404, "sem informações de acesso para este app")
		return
	}
	writeJSON(w, map[string]string{"info": string(b)})
}

// ---------------------------------------------------------------- instalar / desinstalar

func runScript(j *Job, a App, lines []string) error {
	env := []string{"STATE_DIR=" + cfg.StateDir, "PORT=" + strconv.Itoa(a.Port), "DOMAIN=" + domain(), "IFACE=" + cfg.Interface, "ARCH=" + devArch()}
	return runStream(j, env, "sh", "-c", prelude+"\n"+strings.Join(lines, "\n"))
}

// portConflict diz por que a porta do app não está livre ("" = livre).
func portConflict(a App) string {
	for _, o := range catalogApps() {
		if o.ID != a.ID && o.Port == a.Port && appInstalled(o.ID) {
			return fmt.Sprintf("A porta %d já é usada pelo app %s. Desinstale-o antes de instalar o %s.", a.Port, o.Name, a.Name)
		}
	}
	if appInstalled(a.ID) {
		return "" // reinstalação: a porta é dele mesmo
	}
	busy := fmt.Sprintf("A porta %d já está em uso por outro programa no servidor; o %s não conseguiria abrir.", a.Port, a.Name)
	// alguém atende na porta, ou ela não pode ser aberta (Listen sozinho falha em IPv6 x IPv4)
	if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", a.Port), time.Second); err == nil {
		c.Close()
		return busy
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf(":%d", a.Port))
	if err != nil {
		return busy
	}
	ln.Close()
	return ""
}

// installApp roda o script, marca como instalado, libera o firewall e cria o endereço no Caddy.
func installApp(j *Job, a App) error {
	j.log("== Instalando %s ==", a.Name)
	if err := runScript(j, a, a.Install); err != nil {
		return fmt.Errorf("a instalação falhou (%v). Veja as linhas acima", err)
	}
	if a.ID == "adguard" {
		if err := setupAdGuard(j); err != nil {
			return err
		}
	}
	os.WriteFile(markerPath(a.ID), []byte(time.Now().Format(time.RFC3339)), 0600)
	if len(a.Extra) > 0 {
		writeExtraFirewall(a)
	}
	j.log("Adicionando %s ao Caddy…", appURL(a.Host))
	c, _ := readCaddy()
	if ok, out := applyCaddy(caddyAddSite(c, siteAddr(a.Host), a.Port)); !ok {
		j.log("Aviso: não consegui atualizar o Caddy: %s", out)
	} else {
		j.log("%s", strings.TrimSpace(out))
	}
	dnsAt = time.Time{}
	j.log("Pronto! Abra em %s (ou pelo IP na porta %d).", appURL(a.Host), a.Port)
	return nil
}

// uninstallApp desfaz a instalação; com purge, apaga também os dados.
func uninstallApp(j *Job, a App, purge bool) {
	j.log("== Removendo %s ==", a.Name)
	script := a.Remove
	if purge {
		script = append(slices.Clone(script), a.Purge...)
	}
	if err := runScript(j, a, script); err != nil {
		j.log("Aviso: %v", err)
	}
	os.Remove(markerPath(a.ID))
	os.Remove(fmt.Sprintf("/etc/nftables.d/70_app_%s.nft", a.ID))
	c, _ := readCaddy()
	if next, changed := caddyRemoveHost(c, siteAddr(a.Host)); changed {
		if ok, out := applyCaddy(next); !ok {
			j.log("Aviso: não consegui atualizar o Caddy: %s", out)
		} else {
			j.log("Endereço %s removido do Caddy", appURL(a.Host))
		}
	}
	if purge && a.ID == "adguard" { // a configuração do AdGuard foi apagada: o usuário gerado não existe mais
		cfg.AdGuardUser, cfg.AdGuardPass = "", ""
		saveConfig()
	}
	if purge {
		j.log("Dados apagados.")
	} else {
		j.log("Os dados foram mantidos: reinstalar recupera tudo.")
	}
}

func handleAppInstall(w http.ResponseWriter, r *http.Request) {
	a := catalogByID(r.PathValue("id"))
	if a.ID == "" {
		writeErr(w, 404, "app desconhecido")
		return
	}
	if a.Unsupported != "" {
		writeErr(w, 400, a.Unsupported)
		return
	}
	if msg := portConflict(a); msg != "" {
		writeErr(w, 409, msg)
		return
	}
	j, err := startInstall(a)
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]string{"job": j.ID})
}

func startInstall(a App) (*Job, error) {
	return startJob("Instalar "+a.Name, func(j *Job) error {
		if mock {
			for _, l := range []string{"Baixando " + a.Name + " para " + devArch() + "…", "Criando usuário e pastas…", "Serviço " + a.Service + " iniciado", "Endereço " + appURL(a.Host) + " adicionado ao Caddy", fmt.Sprintf("Firewall liberado na porta %d", a.Port)} {
				time.Sleep(600 * time.Millisecond)
				j.log("%s", l)
			}
			mockInstalled[a.ID] = true
			c, _ := readCaddy()
			applyCaddy(caddyAddSite(c, siteAddr(a.Host), a.Port))
			return nil
		}
		if err := installApp(j, a); err != nil {
			return err
		}
		go notify(a.Name+" instalado", "Disponível em "+appURL(a.Host), "package")
		return nil
	})
}

func handleAppUninstall(w http.ResponseWriter, r *http.Request) {
	a := catalogByID(r.PathValue("id"))
	if a.ID == "" {
		writeErr(w, 404, "app desconhecido")
		return
	}
	var body struct {
		Purge bool `json:"purge"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	j, err := startJob("Desinstalar "+a.Name, func(j *Job) error {
		if mock {
			time.Sleep(800 * time.Millisecond)
			j.log("Serviço parado e removido")
			delete(mockInstalled, a.ID)
			c, _ := readCaddy()
			if next, ok := caddyRemoveHost(c, siteAddr(a.Host)); ok {
				applyCaddy(next)
			}
			return nil
		}
		uninstallApp(j, a, body.Purge)
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]string{"job": j.ID})
}

// ---------------------------------------------------------------- Caddy: helpers compartilhados

// applyCaddy valida, faz backup, grava, recarrega e sincroniza o firewall.
func applyCaddy(content string) (bool, string) {
	ok, out := caddyValidate(content)
	if !ok {
		return false, out
	}
	if mock {
		mockCaddy = content
		return true, "Configuração aplicada (simulação)" + syncCaddyFirewall(content)
	}
	old, _ := os.ReadFile(cfg.Caddyfile)
	backup := fmt.Sprintf("%s.bak-%s", cfg.Caddyfile, time.Now().Format("20060102-150405"))
	os.WriteFile(backup, old, 0644)
	pruneBackups()
	if err := os.WriteFile(cfg.Caddyfile, []byte(content), 0644); err != nil {
		return false, err.Error()
	}
	if rout, err := run(30*time.Second, "systemctl", "reload", "caddy.service"); err != nil {
		os.WriteFile(cfg.Caddyfile, old, 0644)
		run(30*time.Second, "systemctl", "reload", "caddy.service")
		return false, "O Caddy recusou a nova config e a anterior foi restaurada.\n" + cleanCaddyOutput(rout)
	}
	return true, "Configuração aplicada. Backup: " + backup + syncCaddyFirewall(content)
}

func caddyAddSite(content, host string, port int) string {
	for _, s := range parseSites(content) {
		for _, h := range s.Hosts {
			if strings.EqualFold(h, host) {
				return content
			}
		}
	}
	addr := host
	if cfg.HTTPS {
		addr += ", " + strings.Replace(host, "http://", "https://", 1)
	}
	return strings.TrimRight(content, "\n\t ") + fmt.Sprintf("\n\n%s {\n\treverse_proxy 127.0.0.1:%d\n}\n", addr, port)
}

// remove o bloco cujo cabeçalho contém exatamente esse host
func caddyRemoveHost(content, host string) (string, bool) {
	lines := strings.Split(content, "\n")
	depth, start, end := 0, -1, -1
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if depth == 0 && start < 0 {
			if m := siteHeader.FindStringSubmatch(line); m != nil {
				for _, h := range strings.Split(m[1], ",") {
					if strings.EqualFold(strings.TrimSpace(h), host) {
						start = i
					}
				}
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			depth = 0
			if start >= 0 && i >= start {
				end = i
				break
			}
		}
	}
	if start < 0 || end < 0 {
		return content, false
	}
	out := append(append([]string{}, lines[:start]...), lines[end+1:]...)
	res := strings.Join(out, "\n")
	for strings.Contains(res, "\n\n\n") {
		res = strings.ReplaceAll(res, "\n\n\n", "\n\n")
	}
	return strings.TrimLeft(res, "\n"), true
}

// libera no Wi-Fi todas as portas locais usadas no Caddyfile (link por IP funciona)
func syncCaddyFirewall(content string) string {
	set := map[int]bool{}
	for _, s := range parseSites(content) {
		if m := localTarget.FindStringSubmatch(s.Target); m != nil {
			if p, err := strconv.Atoi(m[1]); err == nil {
				set[p] = true
			}
		}
	}
	var ports []int
	for p := range set {
		ports = append(ports, p)
	}
	if cfg.HTTPS {
		ports = append(ports, 443)
	}
	sort.Ints(ports)
	if len(ports) == 0 {
		return ""
	}
	var ps []string
	for _, p := range ports {
		ps = append(ps, strconv.Itoa(p))
	}
	msg := "\nFirewall: portas " + strings.Join(ps, ", ") + " liberadas no Wi-Fi."
	if mock {
		return msg
	}
	rule := fmt.Sprintf("table inet filter {\n\tchain input {\n\t\tiifname \"wlan*\" tcp dport { %s } accept comment \"Painel: portas do Caddy\"\n\t}\n}\n", strings.Join(ps, ", "))
	path := "/etc/nftables.d/63_phonelab_caddy.nft"
	if old, _ := os.ReadFile(path); string(old) == rule {
		return msg
	}
	if err := os.WriteFile(path, []byte(rule), 0644); err != nil {
		return "\nFirewall: não consegui gravar (" + err.Error() + ")"
	}
	if out, err := run(30*time.Second, "systemctl", "restart", "nftables"); err != nil {
		return "\nFirewall: erro ao recarregar: " + strings.TrimSpace(out)
	}
	return msg
}

func writeExtraFirewall(a App) {
	var rules []string
	for _, e := range a.Extra {
		port, proto, _ := strings.Cut(e, "/")
		rules = append(rules, fmt.Sprintf("\t\tiifname \"wlan*\" %s dport %s accept comment \"%s\"", proto, port, a.Name))
	}
	rule := "table inet filter {\n\tchain input {\n" + strings.Join(rules, "\n") + "\n\t}\n}\n"
	os.WriteFile(fmt.Sprintf("/etc/nftables.d/70_app_%s.nft", a.ID), []byte(rule), 0644)
	run(30*time.Second, "systemctl", "restart", "nftables")
}

// ---------------------------------------------------------------- pequenos helpers

func diskUsedPct() float64 {
	var st syscall.Statfs_t
	if syscall.Statfs("/", &st) != nil || st.Blocks == 0 {
		return 0
	}
	return 100 * float64(st.Blocks-st.Bavail) / float64(st.Blocks)
}

func uptimeStr() string {
	f := strings.Fields(readStr("/proc/uptime"))
	if len(f) == 0 {
		return "?"
	}
	s, _ := strconv.ParseFloat(f[0], 64)
	d := time.Duration(s) * time.Second
	if d > 24*time.Hour {
		return fmt.Sprintf("%dd %dh", int(d.Hours())/24, int(d.Hours())%24)
	}
	return fmt.Sprintf("%dh %dmin", int(d.Hours()), int(d.Minutes())%60)
}
