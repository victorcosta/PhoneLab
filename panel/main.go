// PhoneLab — painel web leve para transformar um celular antigo em servidor caseiro.
// Um único binário, sem dependências: coleta métricas de /proc e /sys,
// conversa com a API do AdGuard Home, controla serviços do systemd e edita o Caddyfile.
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	mrand "math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed web
var webFS embed.FS

// ---------------------------------------------------------------- config

type Shortcut struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Icon string `json:"icon"`
	Desc string `json:"desc"`
}

type Config struct {
	Listen         string     `json:"listen"`
	PasswordSHA256 string     `json:"password_sha256"`
	AdGuardURL     string     `json:"adguard_url"`
	AdGuardUser    string     `json:"adguard_user"`
	AdGuardPass    string     `json:"adguard_pass"`
	Caddyfile      string     `json:"caddyfile"`
	Services       []string   `json:"services"`
	Shortcuts      []Shortcut `json:"shortcuts"`
	Interface      string     `json:"interface"`
	AdGuardWorkdir string     `json:"adguard_workdir"`
	StateDir       string     `json:"state_dir"`
	NtfyTopic      string     `json:"ntfy_topic"`
	Domain         string     `json:"domain"`          // domínio base: painel em <domain>, apps em <app>.<domain>
	Device         string     `json:"device"`          // perfil de aparelho ("auto" = detectar)
	Repo           string     `json:"repo,omitempty"`  // "dono/repo" dos Releases (forks); vazio = oficial
	HTTPS          bool       `json:"https,omitempty"` // sites também em https:// (certificado da casa)
	// energia: o painel reaplica estes valores (o kernel volta ao padrão no boot)
	ChargeLimit80 *bool `json:"charge_limit80,omitempty"` // legado (v ≤ 2026.12.01-3)
	ChargeLimit   int   `json:"charge_limit,omitempty"`   // % máximo da bateria (50–100)
	ScreenOff     *bool `json:"screen_off,omitempty"`
	UpdateCheck   *bool `json:"update_check,omitempty"` // aviso diário de versão nova (padrão: ligado)
	ScreenLevel   int   `json:"screen_level,omitempty"` // brilho em % quando a tela fica acesa
	InputMA       int   `json:"input_current_ma,omitempty"`
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

var (
	cfg       Config
	cfgPath   string
	cfgLoaded bool // havia arquivo de config (no modo simulado, sem arquivo = entra sem senha)
	mock      bool
	cfgMu     sync.Mutex
)

func loadConfig(path string) {
	cfg = Config{
		Listen:         ":8090",
		AdGuardURL:     "http://127.0.0.1:8080",
		Caddyfile:      "/etc/caddy/Caddyfile",
		Interface:      "wlan0",
		AdGuardWorkdir: "/var/lib/adguardhome",
		StateDir:       "/var/lib/phonelab",
		NtfyTopic:      "phonelab-alertas",
		Domain:         "phonelab.lan",
		Services:       []string{"caddy", "phonelab", "nftables", "sshd", "NetworkManager"}, // os apps instalados entram sozinhos
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if mock {
			return
		}
		log.Fatalf("não consegui ler a config %s: %v", path, err)
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		log.Fatalf("config inválida: %v", err)
	}
	cfgLoaded = true
	// configs migradas da versão "painel" trazem serviços que não existem mais (e às vezes repetidos)
	seen := map[string]bool{"carga": true, "painel": true}
	svcs := cfg.Services[:0]
	for _, s := range cfg.Services {
		if !seen[s] {
			seen[s] = true
			svcs = append(svcs, s)
		}
	}
	if len(svcs) != len(cfg.Services) {
		cfg.Services = svcs
		if err := saveConfig(); err != nil {
			log.Printf("aviso: não consegui gravar a config limpa: %v", err)
		}
	}
}

func saveConfig() error {
	if mock {
		return nil
	}
	cfgMu.Lock()
	defer cfgMu.Unlock()
	b, _ := json.MarshalIndent(cfg, "", "  ")
	tmp := cfgPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, cfgPath)
}

// ---------------------------------------------------------------- auth

var (
	sessMu   sync.Mutex
	sessions = map[string]time.Time{}
)

const sessionCookie = "phonelab_session"

func newToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func authed(r *http.Request) bool {
	if cfg.PasswordSHA256 == "" { // primeiro acesso: nada abre antes de criar a senha
		return mock && !cfgLoaded
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	sessMu.Lock()
	defer sessMu.Unlock()
	exp, ok := sessions[c.Value]
	if !ok || time.Now().After(exp) {
		delete(sessions, c.Value)
		return false
	}
	return true
}

func requireAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			writeErr(w, http.StatusUnauthorized, "login necessário")
			return
		}
		h(w, r)
	}
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	sum := sha256.Sum256([]byte(body.Password))
	got := hex.EncodeToString(sum[:])
	if cfg.PasswordSHA256 == "" || subtle.ConstantTimeCompare([]byte(got), []byte(strings.ToLower(cfg.PasswordSHA256))) != 1 {
		time.Sleep(800 * time.Millisecond) // freia tentativas em sequência
		writeErr(w, http.StatusUnauthorized, "senha incorreta")
		return
	}
	startSession(w)
	writeJSON(w, map[string]bool{"ok": true})
}

func startSession(w http.ResponseWriter) {
	tok := newToken()
	sessMu.Lock()
	sessions[tok] = time.Now().Add(30 * 24 * time.Hour)
	sessMu.Unlock()
	saveSessions()
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 30 * 24 * 3600})
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		sessMu.Lock()
		delete(sessions, c.Value)
		sessMu.Unlock()
		saveSessions()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, map[string]bool{"ok": true})
}

// ---------------------------------------------------------------- helpers

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}

func readStr(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readInt(path string) (int64, bool) {
	s := readStr(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	return v, err == nil
}

func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

// ---------------------------------------------------------------- metrics

type cpuTimes struct{ idle, total uint64 }

func readCPU() cpuTimes {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuTimes{}
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if sc.Scan() {
		fields := strings.Fields(sc.Text())
		var t cpuTimes
		for i, v := range fields[1:] {
			n, _ := strconv.ParseUint(v, 10, 64)
			t.total += n
			if i == 3 || i == 4 { // idle + iowait
				t.idle += n
			}
		}
		return t
	}
	return cpuTimes{}
}

func readMem() (used, total int64) {
	if mock {
		return 860 * 1024 * 1024, 1868 * 1024 * 1024
	}
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	vals := map[string]int64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) >= 2 {
			n, _ := strconv.ParseInt(fs[1], 10, 64)
			vals[strings.TrimSuffix(fs[0], ":")] = n * 1024
		}
	}
	total = vals["MemTotal"]
	used = total - vals["MemAvailable"]
	return
}

func readNet(iface string) (rx, tx uint64) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		name := strings.TrimSpace(line[:i])
		if name != iface {
			continue
		}
		fs := strings.Fields(line[i+1:])
		if len(fs) >= 9 {
			rx, _ = strconv.ParseUint(fs[0], 10, 64)
			tx, _ = strconv.ParseUint(fs[8], 10, 64)
		}
	}
	return
}

func readTemp() float64 {
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	var cpu []string
	for _, z := range zones {
		if strings.HasPrefix(readStr(filepath.Dir(z)+"/type"), "cpu") {
			cpu = append(cpu, z)
		}
	}
	if len(cpu) > 0 {
		zones = cpu
	}
	best := math.NaN()
	for _, z := range zones {
		v, ok := readInt(z)
		if !ok {
			continue
		}
		c := float64(v) / 1000
		if c > 0 && c < 130 && (math.IsNaN(best) || c > best) {
			best = c
		}
	}
	return best
}

type Battery struct {
	Present   bool    `json:"present"`
	Capacity  int64   `json:"capacity"`
	Status    string  `json:"status"`
	Charging  bool    `json:"charging"`
	VoltageV  float64 `json:"voltage_v"`
	InputMA   int64   `json:"input_ma"`
	Limit     int     `json:"limit"`
	Paused    bool    `json:"paused"` // carga pausada pelo painel por ter atingido o limite
	LimitMode string  `json:"limit_mode"`
	TempC     float64 `json:"temp_c"`   // bateria (estimada); -1 = sem leitura
	DeviceC   float64 `json:"device_c"` // interior do aparelho; -1 = sem leitura
	Thermal   string  `json:"thermal"`  // normal | fria | quente (carregador)
	ChargerOK bool    `json:"charger_online"`
	HealthPct float64 `json:"health_pct"`       // capacidade atual / de fábrica; -1 = sem dado confiável
	Cycles    int64   `json:"cycles"`           // -1 = sem dado
	HealthEst bool    `json:"health_estimated"` // saúde pelo máximo que a bateria alcança (battery_health.go)
	HealthAt  string  `json:"health_at,omitempty"`
	Measuring bool    `json:"measuring"`           // carga liberada até o fim para medir a saúde
	Raw       int64   `json:"raw"`                 // leitura do kernel; Capacity já vem na escala da saúde
	Condition string  `json:"condition,omitempty"` // normal | desgastada | critico (pela saúde)
}

func readBattery() Battery {
	b := readBatteryBase()
	if b.Present {
		b.TempC, b.DeviceC, b.Thermal = nanToNeg(round1(batteryTempC())), nanToNeg(round1(deviceTempC())), ntcState()
	}
	return b
}

func nanToNeg(f float64) float64 {
	if math.IsNaN(f) {
		return -1
	}
	return f
}

func readBatteryBase() Battery {
	if mock {
		b := Battery{Present: true, Capacity: int64(60 + 8*math.Sin(float64(time.Now().Unix())/900)), Status: "Charging", Charging: true, VoltageV: 3.93, InputMA: 1200, Limit: chargeLimit(), LimitMode: "software", ChargerOK: true, HealthPct: -1, Cycles: -1}
		fillHealth(&b, b.Capacity)
		b.Condition = healthCondition(b.HealthPct)
		return b
	}
	var b Battery
	c, ok := readInt(batPath("capacity"))
	if !ok {
		return b
	}
	b.Present = true
	b.Capacity = c
	b.Status = readStr(chgPath("status"))
	if b.Status == "" {
		b.Status = readStr(batPath("status"))
	}
	b.Charging = b.Status == "Charging"
	if v, ok := readInt(batPath("voltage_now")); ok {
		b.VoltageV = round1(float64(v)/100000) / 10
	}
	if v, ok := readInt(chgPath("input_current_limit")); ok {
		b.InputMA = v / 1000
	}
	b.Limit = chargeLimit()
	b.LimitMode = limitMode()
	online, okOnline := readInt(chgPath("online"))
	b.ChargerOK = okOnline && online == 1
	// sem carregador a carga também fica desligada: não é pausa (aparelho sem "online": vale o de antes)
	if b.LimitMode == "software" && (b.ChargerOK || !okOnline) {
		v, _ := readInt(pausePath())
		b.Paused = v == dev.ChargePause.Off && b.Limit < 100
	}
	b.HealthPct, b.Cycles = -1, -1
	if h := dev.BatteryHealth; h != nil {
		full, ok1 := readInt(batPath(h.Full))
		design, ok2 := readInt(batPath(h.Design))
		if ok1 && ok2 && full > 0 && design > 0 && full <= design*12/10 { // fora disso o kernel está inventando
			b.HealthPct = round1(100 * float64(full) / float64(design))
		}
		if v, ok := readInt(batPath(h.Cycles)); ok && h.Cycles != "" && v >= 0 {
			b.Cycles = v
		}
	}
	fillHealth(&b, c)
	b.Condition = healthCondition(b.HealthPct)
	return b
}

// ---------------------------------------------------------------- history sampler

type Sample struct {
	T    int64   `json:"t"`
	CPU  float64 `json:"cpu"`
	Mem  float64 `json:"mem"`
	Temp float64 `json:"temp"`
	RX   float64 `json:"rx"` // KB/s
	TX   float64 `json:"tx"`
	Bat  float64 `json:"bat"`
	Sig  float64 `json:"sig"`            // sinal do Wi-Fi (%)
	BatT float64 `json:"batt"`           // temperatura da bateria (°C, -1 = sem leitura)
	Disk float64 `json:"disk,omitempty"` // % do armazenamento usado (para a previsão de quando enche)
}

type ring struct {
	buf  []Sample
	size int
}

func (r *ring) add(s Sample) {
	r.buf = append(r.buf, s)
	if len(r.buf) > r.size {
		r.buf = r.buf[len(r.buf)-r.size:]
	}
}

var (
	histMu    sync.RWMutex
	shortHist = &ring{size: 360} // 10s × 360 = 1h
	longHist  = &ring{size: 288} // 5min × 288 = 24h
	current   Sample
)

const sampleEvery = 10 * time.Second

func sampler() {
	prevCPU := readCPU()
	prevRX, prevTX := readNet(cfg.Interface)
	prevT := time.Now()
	var acc []Sample
	tick := time.NewTicker(sampleEvery)
	for now := range tick.C {
		var s Sample
		s.T = now.Unix()
		if mock {
			x := float64(now.Unix())
			s.CPU = round1(12 + 8*math.Sin(x/120) + mrand.Float64()*6)
			s.Mem = round1(41 + 3*math.Sin(x/600))
			s.Temp = round1(39 + 3*math.Sin(x/300) + mrand.Float64())
			s.RX = round1(20 + 15*math.Abs(math.Sin(x/90)) + mrand.Float64()*10)
			s.TX = round1(8 + 6*math.Abs(math.Cos(x/70)) + mrand.Float64()*4)
			s.Bat = float64(readBattery().Capacity)
			s.Sig = float64(70 + mrand.Intn(8))
			s.BatT = round1(batteryTempC())
		} else {
			c := readCPU()
			if dt := c.total - prevCPU.total; dt > 0 {
				s.CPU = round1(100 * float64(dt-(c.idle-prevCPU.idle)) / float64(dt))
			}
			prevCPU = c
			u, t := readMem()
			if t > 0 {
				s.Mem = round1(100 * float64(u) / float64(t))
			}
			s.Temp = round1(readTemp())
			rx, tx := readNet(cfg.Interface)
			secs := now.Sub(prevT).Seconds()
			if secs > 0 && rx >= prevRX && tx >= prevTX {
				s.RX = round1(float64(rx-prevRX) / 1024 / secs)
				s.TX = round1(float64(tx-prevTX) / 1024 / secs)
			}
			prevRX, prevTX, prevT = rx, tx, now
			s.Bat = float64(readBattery().Capacity)
			s.Sig = float64(wifiCached().Signal)
			s.BatT = nanToNeg(round1(batteryTempC()))
		}
		if math.IsNaN(s.Temp) {
			s.Temp = -1
		}
		s.Disk = round1(diskUsedPct())
		histMu.Lock()
		current = s
		shortHist.add(s)
		acc = append(acc, s)
		if len(acc) >= 30 { // 5 min
			longHist.add(average(acc))
			acc = acc[:0]
		}
		histMu.Unlock()
		checkAlerts(s)
	}
}

func average(ss []Sample) Sample {
	var a Sample
	n := float64(len(ss))
	for _, s := range ss {
		a.CPU += s.CPU
		a.Mem += s.Mem
		a.Temp += s.Temp
		a.RX += s.RX
		a.TX += s.TX
		a.Bat += s.Bat
		a.Sig += s.Sig
		a.BatT += s.BatT
		a.Disk += s.Disk
	}
	return Sample{T: ss[len(ss)-1].T, CPU: round1(a.CPU / n), Mem: round1(a.Mem / n), Temp: round1(a.Temp / n), RX: round1(a.RX / n), TX: round1(a.TX / n), Bat: round1(a.Bat / n), Sig: round1(a.Sig / n), BatT: round1(a.BatT / n), Disk: round1(a.Disk / n)}
}

func seedMockHistory() {
	now := time.Now().Unix()
	for i := 359; i >= 0; i-- {
		x := float64(now - int64(i)*10)
		shortHist.add(Sample{T: now - int64(i)*10, CPU: round1(12 + 8*math.Sin(x/120) + mrand.Float64()*6), Mem: round1(41 + 3*math.Sin(x/600)), Temp: round1(39 + 3*math.Sin(x/300)), RX: round1(20 + 15*math.Abs(math.Sin(x/90))), TX: round1(8 + 6*math.Abs(math.Cos(x/70))), Bat: round1(72 + 6*math.Sin(x/900))})
	}
	for i := 287; i >= 0; i-- {
		x := float64(now - int64(i)*300)
		longHist.add(Sample{T: now - int64(i)*300, CPU: round1(14 + 9*math.Sin(x/5000) + mrand.Float64()*4), Mem: round1(42 + 4*math.Sin(x/9000)), Temp: round1(40 + 4*math.Sin(x/7000)), RX: round1(25 + 20*math.Abs(math.Sin(x/4000))), TX: round1(9 + 7*math.Abs(math.Cos(x/3000))), Bat: round1(75 + 5*math.Sin(x/20000)), Disk: round1(15 + float64(287-i)*0.004)})
	}
	current = shortHist.buf[len(shortHist.buf)-1]
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
	histMu.RLock()
	defer histMu.RUnlock()
	src := shortHist.buf
	if r.URL.Query().Get("range") == "24h" {
		src = longHist.buf
		if len(src) < 2 { // ainda sem dados de 24h: usa a última hora
			src = shortHist.buf
		}
	}
	out := make([]Sample, len(src))
	copy(out, src)
	writeJSON(w, out)
}

// ---------------------------------------------------------------- adguard

type agStats struct {
	NumQueries int64              `json:"num_dns_queries"`
	NumBlocked int64              `json:"num_blocked_filtering"`
	AvgTime    float64            `json:"avg_processing_time"`
	Queries    []int64            `json:"dns_queries"`
	Blocked    []int64            `json:"blocked_filtering"`
	TopQueried []map[string]int64 `json:"top_queried_domains"`
	TopBlocked []map[string]int64 `json:"top_blocked_domains"`
	TopClients []map[string]int64 `json:"top_clients"`
	TimeUnits  string             `json:"time_units"`
}

type agStatus struct {
	ProtectionEnabled bool   `json:"protection_enabled"`
	Running           bool   `json:"running"`
	Version           string `json:"version"`
}

var agClient = &http.Client{Timeout: 4 * time.Second}

func agDo(method, path string, body any, out any) error {
	return agDoWith(agClient, method, path, body, out)
}

// agSlow: para pedidos que o AdGuard demora a responder (ex.: testar servidores criptografados)
var agSlow = &http.Client{Timeout: 25 * time.Second}

func agDoWith(client *http.Client, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, strings.TrimRight(cfg.AdGuardURL, "/")+path, rd)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cfg.AdGuardUser != "" {
		req.SetBasicAuth(cfg.AdGuardUser, cfg.AdGuardPass)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return fmt.Errorf("usuário/senha do AdGuard incorretos em /etc/phonelab/config.json")
	}
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("AdGuard respondeu %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

type namedCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
	Label string `json:"label,omitempty"`
}

func flatten(in []map[string]int64, n int) []namedCount {
	var out []namedCount
	for _, m := range in {
		for k, v := range m {
			out = append(out, namedCount{Name: k, Count: v})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	if len(out) > n {
		out = out[:n]
	}
	return out
}

type DNSInfo struct {
	Rules      map[string]string `json:"rules"`
	OK         bool              `json:"ok"`
	Error      string            `json:"error,omitempty"`
	Missing    bool              `json:"missing,omitempty"` // AdGuard não instalado
	Protection bool              `json:"protection"`
	Version    string            `json:"version"`
	Queries    int64             `json:"queries"`
	Blocked    int64             `json:"blocked"`
	BlockedPct float64           `json:"blocked_pct"`
	AvgMS      float64           `json:"avg_ms"`
	HourlyQ    []int64           `json:"hourly_queries"`
	HourlyB    []int64           `json:"hourly_blocked"`
	TopQueried []namedCount      `json:"top_queried"`
	TopBlocked []namedCount      `json:"top_blocked"`
	TopClients []namedCount      `json:"top_clients"`
}

var (
	dnsMu    sync.Mutex
	dnsCache DNSInfo
	dnsAt    time.Time
)

func getDNS(force bool) DNSInfo {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	if !force && time.Since(dnsAt) < 10*time.Second {
		return dnsCache
	}
	var d DNSInfo
	if !appInstalled("adguard") {
		d.Missing, d.Error = true, "o AdGuard Home não está instalado"
	} else if mock {
		d = mockDNS()
	} else {
		var st agStatus
		var s agStats
		if err := agDo("GET", "/control/status", nil, &st); err != nil {
			d.Error = err.Error()
		} else if err := agDo("GET", "/control/stats", nil, &s); err != nil {
			d.Error = err.Error()
		} else {
			d.OK = true
			d.Protection = st.ProtectionEnabled
			d.Version = st.Version
			d.Queries, d.Blocked = s.NumQueries, s.NumBlocked
			if s.NumQueries > 0 {
				d.BlockedPct = round1(100 * float64(s.NumBlocked) / float64(s.NumQueries))
			}
			d.AvgMS = round1(s.AvgTime * 1000)
			d.HourlyQ, d.HourlyB = s.Queries, s.Blocked
			d.TopQueried = flatten(s.TopQueried, 10)
			d.TopBlocked = flatten(s.TopBlocked, 10)
			d.TopClients = flatten(s.TopClients, 10)
		}
	}
	if d.OK {
		enrichDNS(&d)
	}
	dnsCache, dnsAt = d, time.Now()
	return d
}

var mockProtection = true

func mockDNS() DNSInfo {
	d := DNSInfo{OK: true, Protection: mockProtection, Version: "v1.0.0", AvgMS: 14.2}
	for i := 0; i < 24; i++ {
		q := int64(300 + 250*math.Sin(float64(i)/24*2*math.Pi-1.8) + 250 + float64(mrand.Intn(80)))
		b := q * int64(18+mrand.Intn(10)) / 100
		d.HourlyQ = append(d.HourlyQ, q)
		d.HourlyB = append(d.HourlyB, b)
		d.Queries += q
		d.Blocked += b
	}
	d.BlockedPct = round1(100 * float64(d.Blocked) / float64(d.Queries))
	d.TopQueried = []namedCount{{Name: "www.google.com", Count: 1842}, {Name: "i.instagram.com", Count: 1210}, {Name: "api.whatsapp.net", Count: 988}, {Name: "graph.facebook.com", Count: 640}, {Name: "youtubei.googleapis.com", Count: 512}, {Name: "time.apple.com", Count: 301}}
	d.TopBlocked = []namedCount{{Name: "doubleclick.net", Count: 620}, {Name: "app-measurement.com", Count: 455}, {Name: "graph.instagram.com", Count: 310}, {Name: "ads.youtube.com", Count: 220}, {Name: "googleadservices.com", Count: 140}}
	d.TopClients = []namedCount{{Name: "192.168.68.52", Count: 3120}, {Name: "192.168.68.60", Count: 2210}, {Name: "192.168.68.71", Count: 640}, {Name: "192.168.68.80", Count: 402}}
	return d
}

func handleDNS(w http.ResponseWriter, r *http.Request) { writeJSON(w, getDNS(false)) }

func handleProtection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	if mock {
		mockProtection = body.Enabled
	} else if err := agDo("POST", "/control/protection", map[string]bool{"enabled": body.Enabled}, nil); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, getDNS(true))
}

// ---------------------------------------------------------------- services

type Service struct {
	Name   string  `json:"name"`
	Desc   string  `json:"desc"`
	Active string  `json:"active"`
	Sub    string  `json:"sub"`
	Since  string  `json:"since"`
	MemMB  float64 `json:"mem_mb"`
	Disk   int64   `json:"disk_bytes,omitempty"` // espaço dos dados, quando o painel sabe medir
	Exists bool    `json:"exists"`
}

func serviceNames() []string {
	names := append([]string{}, cfg.Services...)
	seen := map[string]bool{}
	for _, n := range names {
		seen[n] = true
	}
	for _, a := range installedApps() {
		if !seen[a.Service] {
			names = append(names, a.Service)
			seen[a.Service] = true
		}
	}
	if smbOn.Load() && !seen["phonelab-smb"] {
		names = append(names, "phonelab-smb")
	}
	return names
}

func allowed(name string) bool {
	for _, s := range serviceNames() {
		if s == name {
			return true
		}
	}
	return false
}

var mockState = map[string]string{}

func serviceInfo(name string) Service {
	s := Service{Name: name}
	if mock {
		st := mockState[name]
		if st == "" {
			st = "active"
		}
		return Service{Name: name, Desc: name, Active: st, Sub: map[string]string{"active": "running", "inactive": "dead"}[st], Since: time.Now().Add(-3 * time.Hour).Format(time.RFC3339), MemMB: float64(5 + mrand.Intn(40)), Exists: true}
	}
	out, _ := run(5*time.Second, "systemctl", "show", name+".service", "--no-pager",
		"--property=Description,ActiveState,SubState,ActiveEnterTimestamp,MemoryCurrent,LoadState")
	props := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			props[k] = v
		}
	}
	s.Exists = props["LoadState"] == "loaded"
	s.Desc = props["Description"]
	s.Active = props["ActiveState"]
	s.Sub = props["SubState"]
	if t, err := time.Parse("Mon 2006-01-02 15:04:05 MST", props["ActiveEnterTimestamp"]); err == nil {
		s.Since = t.Format(time.RFC3339)
	}
	if m, err := strconv.ParseFloat(props["MemoryCurrent"], 64); err == nil && m < 1e15 {
		s.MemMB = round1(m / 1024 / 1024)
	}
	return s
}

func listServices() []Service {
	names := serviceNames()
	out := make([]Service, len(names))
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func(i int, n string) {
			defer wg.Done()
			out[i] = serviceInfo(n)
			if n == "phonelab-smb" {
				out[i].Disk = smbDiskBytes()
			}
		}(i, n)
	}
	wg.Wait()
	return out
}

func handleServices(w http.ResponseWriter, r *http.Request) { writeJSON(w, listServices()) }

func handleServiceAction(w http.ResponseWriter, r *http.Request) {
	name, action := r.PathValue("name"), r.PathValue("action")
	if !allowed(name) {
		writeErr(w, 404, "serviço não permitido")
		return
	}
	if action != "start" && action != "stop" && action != "restart" {
		writeErr(w, 400, "ação inválida")
		return
	}
	if mock {
		mockState[name] = map[string]string{"start": "active", "stop": "inactive", "restart": "active"}[action]
		writeJSON(w, serviceInfo(name))
		return
	}
	if name == "phonelab" {
		// reiniciar a si mesmo: responde antes de morrer
		writeJSON(w, map[string]any{"ok": true, "self": true})
		go func() {
			time.Sleep(500 * time.Millisecond)
			run(10*time.Second, "systemctl", action, "phonelab.service")
		}()
		return
	}
	if out, err := run(30*time.Second, "systemctl", action, name+".service"); err != nil {
		writeErr(w, 500, strings.TrimSpace(out+" "+err.Error()))
		return
	}
	writeJSON(w, serviceInfo(name))
}

func handleServiceLogs(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !allowed(name) {
		writeErr(w, 404, "serviço não permitido")
		return
	}
	if mock {
		var b strings.Builder
		for i := 0; i < 30; i++ {
			fmt.Fprintf(&b, "%s nexus %s[1234]: linha de log de exemplo %d\n", time.Now().Add(time.Duration(i-30)*time.Minute).Format("2006-01-02T15:04:05"), name, i)
		}
		writeJSON(w, map[string]string{"logs": b.String()})
		return
	}
	out, _ := run(10*time.Second, "journalctl", "-u", name+".service", "-n", "200", "--no-pager", "-o", "short-iso")
	writeJSON(w, map[string]string{"logs": out})
}

// ---------------------------------------------------------------- caddy

type Site struct {
	Hosts  []string `json:"hosts"`
	Target string   `json:"target"`
}

var siteHeader = regexp.MustCompile(`^\s*([^{}#]+?)\s*\{\s*$`)
var proxyLine = regexp.MustCompile(`^\s*reverse_proxy\s+(\S+)`)

func parseSites(content string) []Site {
	var sites []Site
	depth := 0
	var cur *Site
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "#") || trim == "" {
			continue
		}
		if depth == 0 {
			if m := siteHeader.FindStringSubmatch(line); m != nil && !strings.HasPrefix(trim, "(") {
				var hosts []string
				for _, h := range strings.Split(m[1], ",") {
					if h = strings.TrimSpace(h); h != "" {
						hosts = append(hosts, h)
					}
				}
				sites = append(sites, Site{Hosts: hosts})
				cur = &sites[len(sites)-1]
			}
		} else if depth == 1 && cur != nil && cur.Target == "" {
			if m := proxyLine.FindStringSubmatch(line); m != nil {
				cur.Target = m[1]
			}
		}
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			depth = 0
			cur = nil
		}
	}
	return sites
}

var mockCaddy = "http://phonelab.lan, http://192.168.68.71 {\n\treverse_proxy 127.0.0.1:8090\n}\n\nhttp://adguard.phonelab.lan {\n\treverse_proxy 127.0.0.1:8080\n}\n\nhttp://board.phonelab.lan {\n\treverse_proxy 127.0.0.1:19999\n}\n"

func readCaddy() (string, error) {
	if mock {
		return mockCaddy, nil
	}
	b, err := os.ReadFile(cfg.Caddyfile)
	return string(b), err
}

func handleCaddyGet(w http.ResponseWriter, r *http.Request) {
	c, err := readCaddy()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"content": c, "sites": parseSites(c), "path": cfg.Caddyfile})
}

func caddyValidate(content string) (bool, string) {
	if mock {
		if strings.Count(content, "{") != strings.Count(content, "}") {
			return false, "Error: unexpected EOF (chaves desbalanceadas)"
		}
		return true, "Valid configuration"
	}
	tmp, err := os.CreateTemp("", "Caddyfile-*")
	if err != nil {
		return false, err.Error()
	}
	defer os.Remove(tmp.Name())
	tmp.WriteString(content)
	tmp.Close()
	out, err := run(20*time.Second, "caddy", "validate", "--config", tmp.Name(), "--adapter", "caddyfile")
	out = cleanCaddyOutput(out)
	return err == nil, out
}

// a saída do caddy é JSON por linha; extrai só as mensagens
func cleanCaddyOutput(out string) string {
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil {
			msg, _ := m["msg"].(string)
			if e, ok := m["error"].(string); ok {
				msg += ": " + e
			}
			if msg != "" {
				lines = append(lines, msg)
			}
			continue
		}
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

func handleCaddyValidate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	ok, out := caddyValidate(body.Content)
	writeJSON(w, map[string]any{"ok": ok, "output": out})
}

func handleCaddyApply(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	if strings.TrimSpace(body.Content) == "" {
		writeErr(w, 400, "conteúdo vazio")
		return
	}
	ok, out := applyCaddy(body.Content)
	writeJSON(w, map[string]any{"ok": ok, "output": out, "sites": parseSites(body.Content)})
}

func pruneBackups() {
	files, _ := filepath.Glob(cfg.Caddyfile + ".bak-*")
	sort.Strings(files)
	for len(files) > 5 {
		os.Remove(files[0])
		files = files[1:]
	}
}

// links: para cada endereço do Caddyfile que aponta para uma porta local,
// devolve a porta — o painel usa isso para montar links por IP quando o DNS não resolve.
var localTarget = regexp.MustCompile(`^(?:https?://)?(?:127\.0\.0\.1|localhost|\[::1\])?:(\d+)$`)

func handleLinks(w http.ResponseWriter, r *http.Request) {
	out := map[string]string{}
	if c, err := readCaddy(); err == nil {
		for _, site := range parseSites(c) {
			m := localTarget.FindStringSubmatch(site.Target)
			if m == nil {
				continue
			}
			for _, h := range site.Hosts {
				h = strings.TrimPrefix(strings.TrimPrefix(h, "http://"), "https://")
				h = strings.TrimSuffix(strings.SplitN(h, "/", 2)[0], ":80")
				out[strings.ToLower(h)] = m[1]
			}
		}
	}
	writeJSON(w, out)
}

// ---------------------------------------------------------------- battery control

const tmpfilesBattery = "/etc/tmpfiles.d/zz-painel-bateria.conf" // legado

func handleBatteryLimit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Limit int `json:"limit"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	if body.Limit < 50 || body.Limit > 100 {
		writeErr(w, 400, "o limite precisa estar entre 50% e 100%")
		return
	}
	if measuring() {
		writeErr(w, 409, "medindo a saúde da bateria: o limite volta sozinho quando a medição terminar")
		return
	}
	cfg.ChargeLimit = body.Limit
	cfg.ChargeLimit80 = nil
	if err := saveConfig(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	os.Remove(tmpfilesBattery)
	applyPower()
	writeJSON(w, readBattery())
}

// ---------------------------------------------------------------- summary

func hostIP(iface string) string {
	if mock {
		return "192.168.68.71"
	}
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return ""
	}
	addrs, _ := ifi.Addrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
			return ipn.IP.String()
		}
	}
	return ""
}

func handleSummary(w http.ResponseWriter, r *http.Request) {
	histMu.RLock()
	s := current
	histMu.RUnlock()

	used, total := readMem()
	var st syscall.Statfs_t
	var dUsed, dTotal uint64
	if syscall.Statfs("/", &st) == nil {
		dTotal = st.Blocks * uint64(st.Bsize)
		dUsed = dTotal - st.Bavail*uint64(st.Bsize)
	}
	up := 0.0
	if f := strings.Fields(readStr("/proc/uptime")); len(f) > 0 {
		up, _ = strconv.ParseFloat(f[0], 64)
	}
	load := strings.Fields(readStr("/proc/loadavg"))
	if len(load) > 3 {
		load = load[:3]
	}
	host, _ := os.Hostname()
	if mock {
		used, total = 860*1024*1024, 1868*1024*1024
		dUsed, dTotal = 1400*1024*1024, 12*1024*1024*1024
		up = 3*86400 + 4*3600 + 1200
		load = []string{"0.42", "0.38", "0.31"}
		host = "phonelab"
	}
	dns := getDNS(false)
	writeJSON(w, map[string]any{
		"host":      host,
		"ip":        hostIP(cfg.Interface),
		"now":       s,
		"mem":       map[string]int64{"used": used, "total": total},
		"disk":      map[string]uint64{"used": dUsed, "total": dTotal},
		"uptime":    int64(up),
		"load":      load,
		"battery":   readBattery(),
		"dns":       dns,
		"services":  listServices(),
		"shortcuts": allShortcuts(),
		"wifi":      wifiCached(),
	})
}

// ---------------------------------------------------------------- main

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "catalog":
			os.Exit(catalogCmd(os.Args[2:]))
		case "app-test":
			os.Exit(appTestCmd(os.Args[2:]))
		case "diagnose": // relato do aparelho pelo SSH (sem o painel)
			loadDevice()
			fmt.Printf("### Diagnóstico\n```\n%s```\n\n### Rascunho de perfil\n```json\n%s\n```\n", diagReport(), draftProfile())
			return
		case "devices":
			os.Exit(devicesCmd(os.Args[2:]))
		case "reset-password":
			os.Exit(resetPasswordCmd(os.Args[2:]))
		}
	}
	flag.StringVar(&cfgPath, "config", "/etc/phonelab/config.json", "arquivo de configuração")
	flag.BoolVar(&mock, "mock", false, "dados simulados (para testes fora do aparelho)")
	showVersion := flag.Bool("version", false, "mostra a versão e sai")
	flag.Parse()
	if *showVersion {
		fmt.Println("phonelab " + version)
		return
	}
	loadConfig(cfgPath)
	if mock {
		cfg.StateDir = filepath.Join(os.TempDir(), "phonelab-mock")
	}
	os.MkdirAll(filepath.Join(cfg.StateDir, "apps"), 0700)
	initCatalog()
	if !mock {
		migrateCoreApps()
		go catalogKeeper()
		go updateKeeper()
	} else if setupNeeded() {
		mockInstalled = map[string]bool{} // primeiro acesso simulado: aparelho recém-instalado
		mockCaddy = mockCaddy[:strings.Index(mockCaddy, "\n\n")+1]
	}
	loadDevice()
	loadBatState()
	loadSessions()
	if !loadHistory() && mock {
		seedMockHistory()
	}
	go historySaver()
	go powerKeeper()
	go wgKeeper()
	go smbKeeper()
	go netKeeper()
	if !mock {
		go speedKeeper()
	}
	go rewriteKeeper()
	go sampler()
	go func() {
		time.Sleep(90 * time.Second)
		notify(hostName()+" ligado", "O PhoneLab iniciou. Ligado há "+uptimeStr()+".", "white_check_mark")
	}()

	sub, _ := fs.Sub(webFS, "web")
	files := http.FileServer(http.FS(sub))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", handleLogin)
	mux.HandleFunc("POST /api/logout", handleLogout)
	mux.HandleFunc("GET /api/setup", handleSetupInfo)
	mux.HandleFunc("POST /api/setup", handleSetup)
	mux.HandleFunc("GET /api/version", requireAuth(handleVersion))
	mux.HandleFunc("POST /api/panel/update", requireAuth(handleSelfUpdate))
	mux.HandleFunc("POST /api/panel/rollback", requireAuth(handleRollback))
	mux.HandleFunc("GET /api/panel/latest", requireAuth(handleLatest))
	mux.HandleFunc("POST /api/panel/update-github", requireAuth(handleUpdateGitHub))
	mux.HandleFunc("POST /api/panel/update-check", requireAuth(handleUpdateCheck))
	mux.HandleFunc("GET /api/me", requireAuth(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]bool{"ok": true}) }))
	mux.HandleFunc("GET /api/summary", requireAuth(handleSummary))
	mux.HandleFunc("GET /api/history", requireAuth(handleHistory))
	mux.HandleFunc("GET /api/dns", requireAuth(handleDNS))
	mux.HandleFunc("POST /api/dns/protection", requireAuth(handleProtection))
	mux.HandleFunc("GET /api/services", requireAuth(handleServices))
	mux.HandleFunc("POST /api/services/{name}/{action}", requireAuth(handleServiceAction))
	mux.HandleFunc("GET /api/services/{name}/logs", requireAuth(handleServiceLogs))
	mux.HandleFunc("GET /api/links", requireAuth(handleLinks))
	mux.HandleFunc("GET /api/caddy", requireAuth(handleCaddyGet))
	mux.HandleFunc("POST /api/caddy/validate", requireAuth(handleCaddyValidate))
	mux.HandleFunc("POST /api/caddy/apply", requireAuth(handleCaddyApply))
	mux.HandleFunc("POST /api/battery/limit", requireAuth(handleBatteryLimit))
	mux.HandleFunc("POST /api/battery/measure", requireAuth(handleBatteryMeasure))
	mux.HandleFunc("GET /api/system/extras", requireAuth(handleExtras))
	mux.HandleFunc("POST /api/system/cleanup", requireAuth(handleCleanup))
	mux.HandleFunc("POST /api/system/speedtest", requireAuth(handleSpeedTest))
	mux.HandleFunc("POST /api/https", requireAuth(handleHTTPS))
	mux.HandleFunc("GET /api/device/diagnostics", requireAuth(handleDiagnostics))
	mux.HandleFunc("GET /api/wireguard", requireAuth(handleWG))
	mux.HandleFunc("POST /api/wireguard", requireAuth(handleWGSetup))
	mux.HandleFunc("POST /api/wireguard/peers", requireAuth(handleWGAdd))
	mux.HandleFunc("POST /api/wireguard/peers/{ip}/remove", requireAuth(handleWGRemove))
	mux.HandleFunc("GET /api/samba", requireAuth(handleSMB))
	mux.HandleFunc("POST /api/samba", requireAuth(handleSMBSetup))
	mux.HandleFunc("GET /api/https/root.crt", requireAuth(handleRootCert))
	registerExtra(mux)
	mux.Handle("/", files)

	log.Printf("PhoneLab %s ouvindo em %s (mock=%v)", version, cfg.Listen, mock)
	log.Fatal(http.ListenAndServe(cfg.Listen, mux))
}
