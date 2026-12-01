package main

// Loja de apps: catálogo testado em celulares com postmarketOS/Nura (ARMv7 e ARM64).
// Instalar = baixar/instalar + serviço systemd + endereço no Caddy + firewall.
// Desinstalar desfaz tudo (os dados só são apagados se pedido).

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type App struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Desc     string   `json:"desc"`
	Category string   `json:"category"`
	Icon     string   `json:"icon"`
	Port     int      `json:"port"`
	Host     string   `json:"host"` // subdomínio: <host>.<domínio>
	RAM      int      `json:"ram_mb"`
	Service  string   `json:"service"`
	Extra    []string `json:"-"` // portas extras no firewall: "22000/tcp"
	Install  string   `json:"-"`
	Remove   string   `json:"-"` // remove programa (sempre)
	Purge    string   `json:"-"` // apaga dados (opcional)
	Tips     string   `json:"tips"`
}

// funções de apoio disponíveis para todos os scripts
const prelude = `
set -e
APPS="$STATE_DIR/apps"
mkdir -p "$APPS"
randpass() { tr -dc 'A-Za-z0-9' </dev/urandom | head -c 14; }
gh_asset() {
  wget -qO- "https://api.github.com/repos/$1/releases/latest" \
    | grep -o '"browser_download_url": *"[^"]*"' | sed 's/.*"\(https[^"]*\)"$/\1/' | grep -E "$2" | head -n1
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

var catalog = []App{
	{
		ID: "filebrowser", Name: "File Browser", Category: "Arquivos", Icon: "folder", Port: 8085, Host: "arquivos", RAM: 15, Service: "filebrowser",
		Desc: "Gerencie os arquivos do servidor pelo navegador: enviar, baixar, renomear e compartilhar.",
		Tips: "Os arquivos ficam em /srv/arquivos. A pasta Musicas é usada pelo Navidrome.",
		Install: `
mkdir -p /srv/arquivos /var/lib/filebrowser
fetch_bin https://github.com/filebrowser/filebrowser/releases/latest/download/linux-armv7-filebrowser.tar.gz filebrowser /usr/local/bin/filebrowser
DB=/var/lib/filebrowser/filebrowser.db
if [ ! -f "$DB" ]; then
  PASS=$(randpass)
  /usr/local/bin/filebrowser -d "$DB" config init --address 0.0.0.0 --port 8085 --root /srv/arquivos >/dev/null
  /usr/local/bin/filebrowser -d "$DB" users add admin "$PASS" --perm.admin >/dev/null
  printf 'Usuário: admin\nSenha: %s\n\nTroque a senha em Configurações → Perfil.\n' "$PASS" > "$APPS/filebrowser.info"
  echo "Usuário admin criado (a senha aparece no botão Acesso)"
fi
unit filebrowser root /var/lib/filebrowser "/usr/local/bin/filebrowser -d $DB"`,
		Remove: `dropunit filebrowser; rm -f /usr/local/bin/filebrowser`,
		Purge:  `rm -rf /var/lib/filebrowser "$APPS/filebrowser.info"; echo "Os arquivos em /srv/arquivos foram mantidos."`,
	},
	{
		ID: "syncthing", Name: "Syncthing", Category: "Arquivos", Icon: "refresh", Port: 8384, Host: "sync", RAM: 40, Service: "syncthing",
		Extra: []string{"22000/tcp", "22000/udp", "21027/udp"},
		Desc:  "Sincroniza pastas entre o servidor e seus computadores, sem nuvem.",
		Tips:  "Instale o Syncthing no computador e adicione o servidor como dispositivo. A pasta padrão fica em /var/lib/syncthing/Sync.",
		Install: `
apk add --no-progress syncthing
mkuser syncthing /var/lib/syncthing
if [ ! -f /var/lib/syncthing/config.xml ]; then
  PASS=$(randpass)
  su -s /bin/sh syncthing -c "syncthing generate --home=/var/lib/syncthing --gui-user=admin --gui-password=$PASS" || true
  printf 'Usuário: admin\nSenha: %s\n' "$PASS" > "$APPS/syncthing.info"
fi
unit syncthing syncthing /var/lib/syncthing "/usr/bin/syncthing serve --no-browser --gui-address=0.0.0.0:8384 --home=/var/lib/syncthing"`,
		Remove: `dropunit syncthing; apk del --no-progress syncthing || true`,
		Purge:  `rm -rf /var/lib/syncthing "$APPS/syncthing.info"`,
	},
	{
		ID: "memos", Name: "Memos", Category: "Notas", Icon: "note", Port: 5230, Host: "notas", RAM: 30, Service: "memos",
		Desc: "Notas rápidas estilo diário, com Markdown, tags e busca. Ótimo no celular.",
		Tips: "No primeiro acesso, crie sua conta: o primeiro usuário vira administrador. No iPhone, adicione à Tela de Início pelo Safari.",
		Install: `
URL=$(gh_asset usememos/memos 'linux_armv7\.tar\.gz$')
[ -n "$URL" ] || { echo "Não encontrei a versão ARMv7 do Memos"; exit 1; }
fetch_bin "$URL" memos /usr/local/bin/memos
mkuser memos /var/lib/memos
UNIT_ENV="MEMOS_MODE=prod MEMOS_PORT=5230 MEMOS_DATA=/var/lib/memos" unit memos memos /var/lib/memos /usr/local/bin/memos`,
		Remove: `dropunit memos; rm -f /usr/local/bin/memos`,
		Purge:  `rm -rf /var/lib/memos`,
	},
	{
		ID: "ntfy", Name: "ntfy", Category: "Sistema", Icon: "bell", Port: 8095, Host: "ntfy", RAM: 15, Service: "ntfy",
		Desc: "Servidor de notificações. O PhoneLab usa para mandar alertas pro seu celular.",
		Tips: "No app ntfy do iPhone: Configurações → servidor padrão http://ntfy.{domain} e assine o tópico {topic}. Teste em Ajustes do painel.",
		Install: `
URL=$(gh_asset binwiederhier/ntfy 'linux_armv7\.tar\.gz$')
[ -n "$URL" ] || { echo "Não encontrei a versão ARMv7 do ntfy"; exit 1; }
fetch_bin "$URL" ntfy /usr/local/bin/ntfy
mkuser ntfy /var/lib/ntfy
mkdir -p /var/lib/ntfy/attachments; chown -R ntfy /var/lib/ntfy
unit ntfy ntfy /var/lib/ntfy "/usr/local/bin/ntfy serve --listen-http :8095 --base-url http://ntfy.$DOMAIN --upstream-base-url https://ntfy.sh --cache-file /var/lib/ntfy/cache.db --attachment-cache-dir /var/lib/ntfy/attachments"`,
		Remove: `dropunit ntfy; rm -f /usr/local/bin/ntfy`,
		Purge:  `rm -rf /var/lib/ntfy`,
	},
	{
		ID: "radicale", Name: "Radicale", Category: "Agenda", Icon: "calendar", Port: 5232, Host: "agenda", RAM: 25, Service: "radicale",
		Desc: "Calendário e contatos (CalDAV/CardDAV). O iPhone conecta nativamente, sem app.",
		Tips: "iPhone: Ajustes → Calendário → Contas → Adicionar Conta → Outra → Conta CalDAV. Servidor agenda.{domain}, com usuário e senha do botão Acesso.",
		Install: `
apk add --no-progress radicale
mkuser radicale /var/lib/radicale
mkdir -p /etc/radicale /var/lib/radicale/collections
[ -f /etc/radicale/config ] && [ ! -f /etc/radicale/config.orig ] && cp /etc/radicale/config /etc/radicale/config.orig
cat > /etc/radicale/config <<EOF
[server]
hosts = 0.0.0.0:5232
[auth]
type = htpasswd
htpasswd_filename = /etc/radicale/users
htpasswd_encryption = plain
[storage]
filesystem_folder = /var/lib/radicale/collections
EOF
if [ ! -f /etc/radicale/users ]; then
  PASS=$(randpass)
  printf 'casa:%s\n' "$PASS" > /etc/radicale/users
  printf 'Servidor: agenda.$DOMAIN (ou %s:5232)\nUsuário: casa\nSenha: %s\n\nNo iPhone, em Avançado, desligue "Usar SSL".\n' "$(ip -4 -o addr show "$IFACE" | awk '{print $4}' | cut -d/ -f1)" "$PASS" > "$APPS/radicale.info"
fi
chown -R radicale /etc/radicale/users /var/lib/radicale; chmod 600 /etc/radicale/users
unit radicale radicale /var/lib/radicale "/usr/bin/radicale --config /etc/radicale/config"`,
		Remove: `dropunit radicale; apk del --no-progress radicale || true`,
		Purge:  `rm -rf /var/lib/radicale /etc/radicale/users "$APPS/radicale.info"`,
	},
	{
		ID: "navidrome", Name: "Navidrome", Category: "Mídia", Icon: "music", Port: 4533, Host: "musica", RAM: 40, Service: "navidrome",
		Desc: "Seu próprio Spotify com as suas músicas. Funciona com apps de iPhone como Amperfy.",
		Tips: "Envie as músicas para a pasta Musicas pelo File Browser. No primeiro acesso, crie o usuário administrador.",
		Install: `
URL=$(gh_asset navidrome/navidrome 'linux_armv7\.tar\.gz$')
[ -n "$URL" ] || { echo "Não encontrei a versão ARMv7 do Navidrome"; exit 1; }
fetch_bin "$URL" navidrome /usr/local/bin/navidrome
mkuser navidrome /var/lib/navidrome
mkdir -p /srv/arquivos/Musicas
unit navidrome navidrome /var/lib/navidrome "/usr/local/bin/navidrome --address 0.0.0.0 --port 4533 --datafolder /var/lib/navidrome --musicfolder /srv/arquivos/Musicas"`,
		Remove: `dropunit navidrome; rm -f /usr/local/bin/navidrome`,
		Purge:  `rm -rf /var/lib/navidrome; echo "As músicas em /srv/arquivos/Musicas foram mantidas."`,
	},
	{
		ID: "forgejo", Name: "Forgejo", Category: "Desenvolvimento", Icon: "code", Port: 3010, Host: "git", RAM: 110, Service: "forgejo",
		Desc: "GitHub caseiro: repositórios git com interface web, issues e pull requests.",
		Tips: "No primeiro acesso aparece o assistente: escolha SQLite como banco e use http://git.{domain}/ como URL base.",
		Install: `
apk add --no-progress forgejo
mkuser forgejo /var/lib/forgejo
mkdir -p /etc/forgejo; chown -R forgejo /etc/forgejo /var/lib/forgejo
UNIT_ENV="HOME=/var/lib/forgejo USER=forgejo" unit forgejo forgejo /var/lib/forgejo "/usr/bin/forgejo web --port 3010 --config /etc/forgejo/app.ini --work-path /var/lib/forgejo"`,
		Remove: `dropunit forgejo; apk del --no-progress forgejo || true`,
		Purge:  `rm -rf /var/lib/forgejo /etc/forgejo`,
	},
}

func catalogByID(id string) App {
	for _, a := range catalog {
		if a.ID == id {
			return a
		}
	}
	return App{}
}

// ---------------------------------------------------------------- estado

var mockInstalled = map[string]bool{"filebrowser": true}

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
	for _, a := range catalog {
		if appInstalled(a.ID) {
			out = append(out, a)
		}
	}
	return out
}

func allShortcuts() []Shortcut {
	out := append([]Shortcut{}, cfg.Shortcuts...)
	if len(cfg.Shortcuts) == 0 {
		out = []Shortcut{
			{Name: "AdGuard Home", URL: appURL("adguard"), Icon: "shield", Desc: "Bloqueio de anúncios e DNS"},
			{Name: "Netdata", URL: appURL("board"), Icon: "activity", Desc: "Métricas detalhadas"},
		}
	}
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
	for _, a := range catalog {
		a.Tips = strings.ReplaceAll(withDomain(a.Tips), "{topic}", cfg.NtfyTopic)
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
	writeJSON(w, map[string]any{"apps": out, "mem": map[string]int64{"used": used, "total": total}})
}

func handleAppInfo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if catalogByID(id).ID == "" {
		writeErr(w, 404, "app desconhecido")
		return
	}
	if mock {
		writeJSON(w, map[string]string{"info": "Usuário: admin\nSenha: Xk3m9QpL2vRt8w"})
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

func runScript(j *Job, a App, body string) error {
	env := []string{"STATE_DIR=" + cfg.StateDir, "PORT=" + strconv.Itoa(a.Port), "DOMAIN=" + domain(), "IFACE=" + cfg.Interface}
	return runStream(j, env, "sh", "-c", prelude+"\n"+body)
}

func handleAppInstall(w http.ResponseWriter, r *http.Request) {
	a := catalogByID(r.PathValue("id"))
	if a.ID == "" {
		writeErr(w, 404, "app desconhecido")
		return
	}
	j, err := startJob("Instalar "+a.Name, func(j *Job) error {
		if mock {
			for _, l := range []string{"Baixando " + a.Name + " para ARMv7…", "Criando usuário e pastas…", "Serviço " + a.Service + " iniciado", "Endereço " + appURL(a.Host) + " adicionado ao Caddy", fmt.Sprintf("Firewall liberado na porta %d", a.Port)} {
				time.Sleep(600 * time.Millisecond)
				j.log("%s", l)
			}
			mockInstalled[a.ID] = true
			c, _ := readCaddy()
			applyCaddy(caddyAddSite(c, appURL(a.Host), a.Port))
			return nil
		}
		j.log("== Instalando %s ==", a.Name)
		if err := runScript(j, a, a.Install); err != nil {
			return fmt.Errorf("a instalação falhou (%v). Veja as linhas acima", err)
		}
		os.WriteFile(markerPath(a.ID), []byte(time.Now().Format(time.RFC3339)), 0600)
		if len(a.Extra) > 0 {
			writeExtraFirewall(a)
		}
		j.log("Adicionando %s ao Caddy…", appURL(a.Host))
		c, _ := readCaddy()
		if ok, out := applyCaddy(caddyAddSite(c, appURL(a.Host), a.Port)); !ok {
			j.log("Aviso: não consegui atualizar o Caddy: %s", out)
		} else {
			j.log("%s", strings.TrimSpace(out))
		}
		dnsAt = time.Time{}
		j.log("Pronto! Abra em %s (ou pelo IP na porta %d).", appURL(a.Host), a.Port)
		go notify(a.Name+" instalado", "Disponível em "+appURL(a.Host), "package")
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]string{"job": j.ID})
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
			if next, ok := caddyRemoveHost(c, appURL(a.Host)); ok {
				applyCaddy(next)
			}
			return nil
		}
		j.log("== Removendo %s ==", a.Name)
		script := a.Remove
		if body.Purge {
			script += "\n" + a.Purge
		}
		if err := runScript(j, a, script); err != nil {
			j.log("Aviso: %v", err)
		}
		os.Remove(markerPath(a.ID))
		os.Remove(fmt.Sprintf("/etc/nftables.d/70_app_%s.nft", a.ID))
		c, _ := readCaddy()
		if next, changed := caddyRemoveHost(c, appURL(a.Host)); changed {
			if ok, out := applyCaddy(next); !ok {
				j.log("Aviso: não consegui atualizar o Caddy: %s", out)
			} else {
				j.log("Endereço %s removido do Caddy", appURL(a.Host))
			}
		}
		if body.Purge {
			j.log("Dados apagados.")
		} else {
			j.log("Os dados foram mantidos: reinstalar recupera tudo.")
		}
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
	return strings.TrimRight(content, "\n\t ") + fmt.Sprintf("\n\n%s {\n\treverse_proxy 127.0.0.1:%d\n}\n", host, port)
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
