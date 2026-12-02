package main

// Administração do sistema: tarefas com saída ao vivo, atualizações, energia,
// Wi-Fi, troca de senha e alertas via ntfy.

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------- tarefas (jobs)

type Job struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Lines   []string  `json:"lines"`
	Done    bool      `json:"done"`
	OK      bool      `json:"ok"`
	Started time.Time `json:"started"`
	mu      sync.Mutex
	echo    bool
}

func (j *Job) log(format string, a ...any) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.Lines = append(j.Lines, fmt.Sprintf(format, a...))
	if j.echo { // app-test no terminal
		fmt.Println("    " + strings.ReplaceAll(j.Lines[len(j.Lines)-1], "\n", "\n    "))
	}
	if len(j.Lines) > 2000 {
		j.Lines = j.Lines[len(j.Lines)-2000:]
	}
}

var (
	jobsMu  sync.Mutex
	jobs    = map[string]*Job{}
	jobBusy *Job
)

// startJob roda fn em segundo plano; só uma tarefa por vez (evita conflito no apk).
func startJob(title string, fn func(j *Job) error) (*Job, error) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	if jobBusy != nil && !jobBusy.Done {
		return nil, fmt.Errorf("já existe uma tarefa em andamento: %s", jobBusy.Title)
	}
	j := &Job{ID: newToken()[:12], Title: title, Started: time.Now()}
	jobs[j.ID] = j
	jobBusy = j
	go func() {
		err := fn(j)
		if err != nil {
			j.log("✗ %v", err)
		} else {
			j.log("✓ Concluído.")
		}
		j.mu.Lock()
		j.Done, j.OK = true, err == nil
		j.mu.Unlock()
	}()
	return j, nil
}

// runStream executa um comando jogando cada linha da saída no log da tarefa.
func runStream(j *Job, env []string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = append(os.Environ(), env...)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			j.log("%s", sc.Text())
		}
		close(done)
	}()
	err := cmd.Wait()
	pw.Close()
	<-done
	return err
}

func handleJob(w http.ResponseWriter, r *http.Request) {
	jobsMu.Lock()
	j := jobs[r.PathValue("id")]
	jobsMu.Unlock()
	if j == nil {
		writeErr(w, 404, "tarefa não encontrada")
		return
	}
	from, _ := strconv.Atoi(r.URL.Query().Get("from"))
	j.mu.Lock()
	defer j.mu.Unlock()
	if from > len(j.Lines) || from < 0 {
		from = 0
	}
	writeJSON(w, map[string]any{"id": j.ID, "title": j.Title, "done": j.Done, "ok": j.OK, "lines": j.Lines[from:], "next": len(j.Lines)})
}

// ---------------------------------------------------------------- atualizações

var (
	updMu   sync.Mutex
	updList []string
	updAt   time.Time
)

func handleUpdates(w http.ResponseWriter, r *http.Request) {
	updMu.Lock()
	defer updMu.Unlock()
	if r.URL.Query().Get("refresh") == "1" || time.Since(updAt) > time.Hour {
		if mock {
			updList = []string{"caddy-2.11.9-r0 < 2.11.10-r0", "openssh-10.2-r0 < 10.2-r1", "busybox-1.38.0-r8 < 1.38.0-r9"}
		} else {
			run(90*time.Second, "apk", "update", "-q")
			out, _ := run(60*time.Second, "apk", "version", "-l", "<")
			updList = nil
			for _, l := range strings.Split(out, "\n") {
				l = strings.TrimSpace(l)
				if l == "" || strings.HasPrefix(l, "Installed:") || strings.HasPrefix(l, "WARNING") {
					continue
				}
				updList = append(updList, strings.Join(strings.Fields(l), " "))
			}
		}
		updAt = time.Now()
	}
	writeJSON(w, map[string]any{"packages": updList, "checked": updAt.Format(time.RFC3339)})
}

func handleUpgrade(w http.ResponseWriter, r *http.Request) {
	j, err := startJob("Atualizar sistema", func(j *Job) error {
		if mock {
			for _, l := range []string{"(1/3) Upgrading busybox (1.38.0-r8 -> 1.38.0-r9)", "(2/3) Upgrading openssh (10.2-r0 -> 10.2-r1)", "(3/3) Upgrading caddy (2.11.9-r0 -> 2.11.10-r0)", "OK: 606 MiB in 448 packages"} {
				time.Sleep(700 * time.Millisecond)
				j.log("%s", l)
			}
		} else {
			j.log("$ apk upgrade -U")
			if err := runStream(j, nil, "apk", "upgrade", "-U", "--no-progress"); err != nil {
				return err
			}
		}
		updMu.Lock()
		updAt = time.Time{}
		updMu.Unlock()
		j.log("Dica: se o kernel ou o firmware foram atualizados, reinicie o servidor.")
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]string{"job": j.ID})
}

// ---------------------------------------------------------------- energia

func handlePower(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action string `json:"action"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	if body.Action != "reboot" && body.Action != "poweroff" {
		writeErr(w, 400, "ação inválida")
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
	if mock {
		return
	}
	go func() {
		saveHistory()
		saveSessions()
		time.Sleep(time.Second)
		run(30*time.Second, "systemctl", body.Action)
	}()
}

// ---------------------------------------------------------------- Wi-Fi

type WifiInfo struct {
	SSID   string `json:"ssid"`
	Signal int    `json:"signal"`
	Rate   string `json:"rate"`
	Chan   string `json:"chan"`
	OK     bool   `json:"ok"`
}

var (
	wifiMu   sync.Mutex
	wifiInfo WifiInfo
	wifiAt   time.Time
)

// nmcli -t separa campos com ":" e escapa ":" dentro dos valores como "\:"
func splitNmcli(line string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\\' && i+1 < len(line) {
			cur.WriteByte(line[i+1])
			i++
			continue
		}
		if c == ':' {
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	return append(out, cur.String())
}

func wifiCached() WifiInfo {
	wifiMu.Lock()
	defer wifiMu.Unlock()
	if time.Since(wifiAt) < 50*time.Second {
		return wifiInfo
	}
	wifiAt = time.Now()
	if mock {
		wifiInfo = WifiInfo{SSID: "Danger!", Signal: 72 + int(time.Now().Unix()%6), Rate: "433 Mbit/s", Chan: "36", OK: true}
		return wifiInfo
	}
	out, err := run(8*time.Second, "nmcli", "-t", "-f", "IN-USE,SSID,SIGNAL,RATE,CHAN", "device", "wifi", "list", "--rescan", "no")
	wifiInfo = WifiInfo{}
	if err != nil {
		return wifiInfo
	}
	for _, l := range strings.Split(out, "\n") {
		f := splitNmcli(l)
		if len(f) >= 5 && f[0] == "*" {
			sig, _ := strconv.Atoi(f[2])
			wifiInfo = WifiInfo{SSID: f[1], Signal: sig, Rate: f[3], Chan: f[4], OK: true}
			break
		}
	}
	return wifiInfo
}

// ---------------------------------------------------------------- senha do painel

func handlePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	cur := sha256.Sum256([]byte(body.Current))
	if cfg.PasswordSHA256 != "" && subtle.ConstantTimeCompare([]byte(hex.EncodeToString(cur[:])), []byte(strings.ToLower(cfg.PasswordSHA256))) != 1 {
		time.Sleep(800 * time.Millisecond)
		writeErr(w, 403, "senha atual incorreta")
		return
	}
	if len(body.New) < 4 {
		writeErr(w, 400, "a nova senha precisa ter pelo menos 4 caracteres")
		return
	}
	n := sha256.Sum256([]byte(body.New))
	cfg.PasswordSHA256 = hex.EncodeToString(n[:])
	if err := saveConfig(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// desconecta as outras sessões, mantém a atual
	keep := ""
	if c, err := r.Cookie(sessionCookie); err == nil {
		keep = c.Value
	}
	sessMu.Lock()
	for k := range sessions {
		if k != keep {
			delete(sessions, k)
		}
	}
	sessMu.Unlock()
	saveSessions()
	writeJSON(w, map[string]bool{"ok": true})
}

// ---------------------------------------------------------------- alertas (ntfy)

func ntfyURL() string {
	if !appInstalled("ntfy") {
		return ""
	}
	return fmt.Sprintf("http://127.0.0.1:%d/%s", catalogByID("ntfy").Port, cfg.NtfyTopic)
}

func notify(title, msg, tags string) {
	u := ntfyURL()
	if u == "" || mock {
		return
	}
	req, err := http.NewRequest("POST", u, strings.NewReader(msg))
	if err != nil {
		return
	}
	req.Header.Set("Title", title)
	if tags != "" {
		req.Header.Set("Tags", tags)
	}
	c := &http.Client{Timeout: 5 * time.Second}
	if resp, err := c.Do(req); err == nil {
		resp.Body.Close()
	}
}

var (
	alertMu   sync.Mutex
	alertLast = map[string]time.Time{}
)

func alertOnce(key, title, msg, tags string, every time.Duration) {
	alertMu.Lock()
	if time.Since(alertLast[key]) < every {
		alertMu.Unlock()
		return
	}
	alertLast[key] = time.Now()
	alertMu.Unlock()
	go notify(title, msg, tags)
}

var lastAlertCheck time.Time

func checkAlerts(s Sample) {
	if time.Since(lastAlertCheck) < time.Minute || ntfyURL() == "" {
		return
	}
	lastAlertCheck = time.Now()
	b := readBattery()
	if b.Present && b.Capacity <= 20 && !b.Charging {
		alertOnce("bat", "Bateria baixa", fmt.Sprintf("O %s está com %d%% e não está carregando.", hostName(), b.Capacity), "battery,warning", time.Hour)
	}
	if b.Present && b.TempC >= 45 {
		alertOnce("battemp", "Bateria quente", fmt.Sprintf("A bateria do %s está em ~%.0f °C. Verifique se ele está ventilado e longe do sol.", hostName(), b.TempC), "thermometer,warning", time.Hour)
	}
	if b.Present && b.Thermal == "quente" {
		alertOnce("ntc", "Carregador detectou bateria quente", "O carregador reduziu ou parou a carga por temperatura.", "rotating_light", time.Hour)
	}
	if s.Temp >= 65 {
		alertOnce("temp", hostName()+" esquentando", fmt.Sprintf("Temperatura da CPU em %.0f °C.", s.Temp), "thermometer,warning", time.Hour)
	}
	if s.Mem >= 90 {
		alertOnce("mem", "Memória quase cheia", fmt.Sprintf("Uso de memória em %.0f%%. Algum app pode estar pesando.", s.Mem), "warning", time.Hour)
	}
	if si := serviceInfo("adguardhome"); si.Exists && si.Active != "active" {
		alertOnce("adguard", "AdGuard parado", "O DNS da casa caiu: os aparelhos não conseguem abrir sites. Abra o painel e inicie o AdGuard.", "rotating_light", 30*time.Minute)
	}
	if d := diskUsedPct(); d >= 90 {
		alertOnce("disk", "Armazenamento quase cheio", fmt.Sprintf("O %s está com %.0f%% do armazenamento usado.", hostName(), d), "warning", 6*time.Hour)
	}
}

func handleTestAlert(w http.ResponseWriter, r *http.Request) {
	if ntfyURL() == "" && !mock {
		writeErr(w, 400, "instale o ntfy na página Apps para receber alertas")
		return
	}
	notify("Teste do painel", "Se você está lendo isto, os alertas do PhoneLab estão funcionando. 🎉", "tada")
	writeJSON(w, map[string]bool{"ok": true})
}

func handleSettings(w http.ResponseWriter, r *http.Request) {
	ip := hostIP(cfg.Interface)
	writeJSON(w, map[string]any{
		"ntfy_installed": appInstalled("ntfy"),
		"ntfy_server":    appURL("ntfy"),
		"ntfy_ip":        fmt.Sprintf("http://%s:%d", ip, catalogByID("ntfy").Port),
		"ntfy_topic":     cfg.NtfyTopic,
		"screen_off":     boolOr(cfg.ScreenOff, true),
		"screen_level":   screenLevel(),
		"domain":         domain(),
		"device":         map[string]string{"id": dev.ID, "name": dev.Name, "status": dev.Status},
		"has_screen":     screenNow() >= 0,
		"limit_mode":     limitMode(),
		"screen_now":     screenNow(),
		"update_check":   boolOr(cfg.UpdateCheck, true),
		"https":          cfg.HTTPS,
	})
}

// ---------------------------------------------------------------- rotas extras

func registerExtra(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/jobs/{id}", requireAuth(handleJob))
	mux.HandleFunc("GET /api/system/updates", requireAuth(handleUpdates))
	mux.HandleFunc("POST /api/system/upgrade", requireAuth(handleUpgrade))
	mux.HandleFunc("POST /api/system/power", requireAuth(handlePower))
	mux.HandleFunc("POST /api/password", requireAuth(handlePassword))
	mux.HandleFunc("GET /api/settings", requireAuth(handleSettings))
	mux.HandleFunc("POST /api/screen", requireAuth(handleScreen))
	mux.HandleFunc("POST /api/alerts/test", requireAuth(handleTestAlert))

	mux.HandleFunc("GET /api/apps", requireAuth(handleApps))
	mux.HandleFunc("POST /api/apps/catalog", requireAuth(handleCatalogRefresh))
	mux.HandleFunc("POST /api/apps/{id}/install", requireAuth(handleAppInstall))
	mux.HandleFunc("POST /api/apps/{id}/uninstall", requireAuth(handleAppUninstall))
	mux.HandleFunc("GET /api/apps/{id}/info", requireAuth(handleAppInfo))

	mux.HandleFunc("GET /api/dns/log", requireAuth(handleQueryLog))
	mux.HandleFunc("GET /api/dns/rules", requireAuth(handleRules))
	mux.HandleFunc("GET /api/dns/perf", requireAuth(handleDNSPerf))
	mux.HandleFunc("POST /api/dns/perf", requireAuth(handleDNSPerfSave))
	mux.HandleFunc("POST /api/dns/perf/measure", requireAuth(handleDNSMeasure))
	mux.HandleFunc("POST /api/dns/perf/cache-clear", requireAuth(handleDNSCacheClear))
	mux.HandleFunc("POST /api/dns/rule", requireAuth(handleRuleSet))
	mux.HandleFunc("POST /api/dns/forget", requireAuth(handleForget))
	mux.HandleFunc("POST /api/dns/client", requireAuth(handleClientName))
	mux.HandleFunc("GET /api/dns/devices", requireAuth(handleDevices))
	mux.HandleFunc("POST /api/dns/device-block", requireAuth(handleDeviceBlock))
	mux.HandleFunc("POST /api/dns/reset-stats", requireAuth(handleResetStats))
}
