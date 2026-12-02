package main

// Detalhes extras da página Sistema: processador e sistema, o que ocupa o armazenamento
// (com previsão e "liberar espaço"), banda/tráfego/latência do Wi-Fi e quedas nas últimas 24 h.
// O que é caro (du, ping) roda em segundo plano e fica em cache.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	mrand "math/rand"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ---------------------------------------------------------------- processador

func cpuFreqMHz() (now, max int64) {
	files, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq")
	for _, f := range files {
		if v, ok := readInt(f); ok && v/1000 > now {
			now = v / 1000
		}
		if v, ok := readInt(filepath.Join(filepath.Dir(f), "cpuinfo_max_freq")); ok && v/1000 > max {
			max = v / 1000
		}
	}
	return
}

func cpuCores() int {
	m, _ := filepath.Glob("/sys/devices/system/cpu/cpu[0-9]*")
	if len(m) > 0 {
		return len(m)
	}
	return runtime.NumCPU()
}

// ---------------------------------------------------------------- armazenamento

type diskPart struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

var (
	diskMu    sync.Mutex
	diskParts []diskPart
	diskAt    time.Time
)

func duBytes(path string) int64 {
	out, _ := run(2*time.Minute, "du", "-sk", path)
	for _, l := range strings.Split(out, "\n") { // pula avisos ("cannot read directory") e fica com o total
		if f := strings.Fields(l); len(f) == 2 && f[1] == path {
			kb, _ := strconv.ParseInt(f[0], 10, 64)
			return kb * 1024
		}
	}
	return 0
}

// diskBreakdown mede o que ocupa o disco; o du é lento no celular, então vale por 1 h.
func diskBreakdown(force bool) []diskPart {
	diskMu.Lock()
	defer diskMu.Unlock()
	if !force && diskParts != nil && time.Since(diskAt) < time.Hour {
		return diskParts
	}
	if mock {
		g := int64(1 << 30)
		diskParts = []diskPart{{"Sistema e programas", g * 11 / 10}, {"Apps e arquivos", g / 3}, {"AdGuard (consultas e estatísticas)", g / 5}, {"Logs do sistema", g / 8}, {"Cache de pacotes", g / 20}, {"PhoneLab", g / 50}}
		diskAt = time.Now()
		return diskParts
	}
	used, _ := diskUsage()
	ag, pl := duBytes(cfg.AdGuardWorkdir), duBytes(cfg.StateDir)
	lib := duBytes("/var/lib")
	apps := lib + duBytes("/srv")
	for _, p := range []string{cfg.AdGuardWorkdir, cfg.StateDir} { // já contados à parte
		if strings.HasPrefix(p, "/var/lib/") {
			apps -= map[string]int64{cfg.AdGuardWorkdir: ag, cfg.StateDir: pl}[p]
		}
	}
	parts := []diskPart{{"Apps e arquivos", apps}, {"AdGuard (consultas e estatísticas)", ag}, {"Logs do sistema", duBytes("/var/log")}, {"Cache de pacotes", duBytes("/var/cache/apk")}, {"PhoneLab", pl}}
	var sum int64
	for _, p := range parts {
		sum += p.Bytes
	}
	if rest := int64(used) - sum; rest > 0 {
		parts = append([]diskPart{{"Sistema e programas", rest}}, parts...)
	}
	diskParts, diskAt = parts, time.Now()
	return parts
}

func diskUsage() (used, total uint64) {
	var st syscall.Statfs_t
	if syscall.Statfs("/", &st) != nil || st.Blocks == 0 {
		return 0, 0
	}
	return (st.Blocks - st.Bavail) * uint64(st.Bsize), st.Blocks * uint64(st.Bsize)
}

// diskForecast: em quantos dias o disco enche no ritmo das últimas horas (-1 = estável ou sem dados).
func diskForecast() (days float64, hours float64) {
	histMu.RLock()
	defer histMu.RUnlock()
	var xs, ys []float64
	for _, s := range longHist.buf {
		if s.Disk > 0 {
			xs, ys = append(xs, float64(s.T)), append(ys, s.Disk)
		}
	}
	if len(xs) < 2 {
		return -1, 0
	}
	hours = (xs[len(xs)-1] - xs[0]) / 3600
	if hours < 6 { // pouco tempo: qualquer arquivo baixado vira "tendência"
		return -1, hours
	}
	// regressão linear simples (% por segundo)
	var mx, my float64
	for i := range xs {
		mx += xs[i]
		my += ys[i]
	}
	mx, my = mx/float64(len(xs)), my/float64(len(xs))
	var num, den float64
	for i := range xs {
		num += (xs[i] - mx) * (ys[i] - my)
		den += (xs[i] - mx) * (xs[i] - mx)
	}
	if den == 0 {
		return -1, hours
	}
	slope := num / den
	if slope*86400 < 0.01 { // menos de 0,01% por dia: estável
		return -1, hours
	}
	return (100 - ys[len(ys)-1]) / slope / 86400, hours
}

// handleCleanup apaga logs antigos do sistema e o cache de pacotes (comandos fixos).
func handleCleanup(w http.ResponseWriter, r *http.Request) {
	j, err := startJob("Liberar espaço", func(j *Job) error {
		before, _ := diskUsage()
		if mock {
			for _, l := range []string{"$ journalctl --vacuum-size=50M", "Vacuuming done, freed 180.0M", "$ apk cache clean", "Cache de pacotes limpo"} {
				time.Sleep(500 * time.Millisecond)
				j.log("%s", l)
			}
			j.log("Pronto: %s liberados.", "~190 MB")
			return nil
		}
		j.log("$ journalctl --vacuum-size=50M")
		if err := runStream(j, nil, "journalctl", "--vacuum-size=50M"); err != nil {
			j.log("Aviso: %v", err)
		}
		j.log("$ apk cache clean")
		if err := runStream(j, nil, "apk", "cache", "clean"); err != nil {
			j.log("(sem cache de pacotes ativado: nada a limpar)")
		}
		after, _ := diskUsage()
		freed := int64(before) - int64(after)
		if freed < 0 {
			freed = 0
		}
		j.log("Pronto: %.1f MB liberados.", float64(freed)/1024/1024)
		go diskBreakdown(true)
		return nil
	})
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	writeJSON(w, map[string]string{"job": j.ID})
}

// ---------------------------------------------------------------- rede: latência e quedas

type netState struct {
	GatewayMS float64 `json:"gateway_ms"` // -1 = sem resposta
	NetMS     float64 `json:"internet_ms"`
	WifiDown  []int64 `json:"wifi_down"` // quedas nas últimas 24 h (unix)
	NetDown   []int64 `json:"internet_down"`
	Checked   int64   `json:"checked"`
}

var (
	netMu       sync.Mutex
	netSt       = netState{GatewayMS: -1, NetMS: -1}
	gwFail      int
	inetFail    int
	reTimeMS    = regexp.MustCompile(`time[=<]([0-9.]+) ?ms`)
	pingTargetV = "1.1.1.1" // o mesmo DNS que o sistema usa
)

func gateway() string {
	out, _ := run(5*time.Second, "ip", "-4", "route", "show", "default")
	f := strings.Fields(out)
	for i := 0; i+1 < len(f); i++ {
		if f[i] == "via" {
			return f[i+1]
		}
	}
	return ""
}

func pingMS(host string) float64 {
	if host == "" {
		return -1
	}
	out, err := run(5*time.Second, "ping", "-c", "1", "-W", "2", host)
	if m := reTimeMS.FindStringSubmatch(out); err == nil && m != nil {
		v, _ := strconv.ParseFloat(m[1], 64)
		return round1(v)
	}
	return -1
}

// netKeeper mede a latência a cada minuto e registra quedas (2 falhas seguidas = queda).
func netKeeper() {
	for {
		var gw, inet float64
		if mock {
			gw, inet = round1(2+3*math.Abs(math.Sin(float64(time.Now().Unix())/50))), round1(14+4*math.Abs(math.Cos(float64(time.Now().Unix())/70)))
		} else {
			gw, inet = pingMS(gateway()), pingMS(pingTargetV)
		}
		now := time.Now().Unix()
		netMu.Lock()
		netSt.GatewayMS, netSt.NetMS, netSt.Checked = gw, inet, now
		if gw < 0 {
			gwFail++
			if gwFail == 2 {
				netSt.WifiDown = append(netSt.WifiDown, now)
			}
		} else {
			gwFail = 0
			if inet < 0 {
				inetFail++
				if inetFail == 2 {
					netSt.NetDown = append(netSt.NetDown, now)
				}
			} else {
				inetFail = 0
			}
		}
		netSt.WifiDown, netSt.NetDown = last24h(netSt.WifiDown, now), last24h(netSt.NetDown, now)
		netMu.Unlock()
		time.Sleep(time.Minute)
	}
}

func last24h(ts []int64, now int64) []int64 {
	out := ts[:0]
	for _, t := range ts {
		if now-t < 86400 {
			out = append(out, t)
		}
	}
	return out
}

func band(chanStr string) string {
	c, err := strconv.Atoi(chanStr)
	switch {
	case err != nil || c <= 0:
		return ""
	case c <= 14:
		return "2,4 GHz"
	}
	return "5 GHz"
}

// ---------------------------------------------------------------- rota

func handleExtras(w http.ResponseWriter, r *http.Request) {
	fNow, fMax := cpuFreqMHz()
	if mock {
		fNow, fMax = 1190+int64(time.Now().Unix()%4)*300, 2265
	}
	osn, kernel := osName(), readStr("/proc/sys/kernel/osrelease")
	if mock {
		osn, kernel = "Nura edge (simulação)", "6.16.12"
	}
	rx, tx := readNet(cfg.Interface)
	if mock {
		rx, tx = 3_412_000_000, 418_000_000
	}
	gw := gateway()
	if mock {
		gw = "192.168.68.1"
	}
	days, hours := diskForecast()
	netMu.Lock()
	ns := netSt
	ns.WifiDown, ns.NetDown = append([]int64{}, netSt.WifiDown...), append([]int64{}, netSt.NetDown...)
	netMu.Unlock()
	wf := wifiCached()
	model, soc, coreTypes, bits := phoneModel(), socName(), cpuCoreTypes(), strconv.IntSize
	if mock { // finge o Nexus 5, como o resto do modo simulado
		model, soc, coreTypes, bits = "Google/LG Nexus 5", "Qualcomm Snapdragon 800 (MSM8974)", "4× Krait", 32
	}
	writeJSON(w, map[string]any{
		"model": model, "soc": soc, "core_types": coreTypes, "bits": bits,
		"speed": lastSpeed(),
		"os":    osn, "kernel": kernel, "version": version, "cores": cpuCores(), "mhz": fNow, "max_mhz": fMax,
		"storage": map[string]any{"parts": diskBreakdown(false), "forecast_days": round1(days), "history_hours": round1(hours)},
		"net": map[string]any{"band": band(wf.Chan), "ip": hostIP(cfg.Interface), "gateway": gw, "rx": rx, "tx": tx,
			"gateway_ms": ns.GatewayMS, "internet_ms": ns.NetMS, "wifi_down": ns.WifiDown, "internet_down": ns.NetDown, "checked": ns.Checked},
	})
}

// ---------------------------------------------------------------- celular e processador

// SoCs comuns em celulares com postmarketOS (compatible do device-tree → nome comercial)
var socNames = map[string]string{
	"qcom,msm8974": "Qualcomm Snapdragon 800", "qcom,msm8974pro": "Qualcomm Snapdragon 801",
	"qcom,apq8084": "Qualcomm Snapdragon 805", "qcom,msm8916": "Qualcomm Snapdragon 410",
	"qcom,msm8939": "Qualcomm Snapdragon 615", "qcom,msm8953": "Qualcomm Snapdragon 625",
	"qcom,msm8996": "Qualcomm Snapdragon 820", "qcom,msm8998": "Qualcomm Snapdragon 835",
	"qcom,sdm632": "Qualcomm Snapdragon 632", "qcom,sdm660": "Qualcomm Snapdragon 660",
	"qcom,sdm845": "Qualcomm Snapdragon 845", "qcom,sm7225": "Qualcomm Snapdragon 750G",
	"qcom,sm8150": "Qualcomm Snapdragon 855", "qcom,sm8250": "Qualcomm Snapdragon 865",
	"qcom,sc7180": "Qualcomm Snapdragon 7c", "samsung,exynos7870": "Samsung Exynos 7870",
	"samsung,exynos5420": "Samsung Exynos 5420", "mediatek,mt6765": "MediaTek Helio P35",
	"rockchip,rk3399": "Rockchip RK3399", "allwinner,sun50i-a64": "Allwinner A64",
	"nvidia,tegra30": "NVIDIA Tegra 3", "nvidia,tegra124": "NVIDIA Tegra K1",
}

// núcleos: "implementador:parte" do /proc/cpuinfo → nome
var coreNames = map[string]string{
	"0x41:0xc07": "Cortex-A7", "0x41:0xc09": "Cortex-A9", "0x41:0xc0f": "Cortex-A15",
	"0x41:0xd03": "Cortex-A53", "0x41:0xd04": "Cortex-A35", "0x41:0xd05": "Cortex-A55",
	"0x41:0xd07": "Cortex-A57", "0x41:0xd08": "Cortex-A72", "0x41:0xd09": "Cortex-A73",
	"0x41:0xd0a": "Cortex-A75", "0x41:0xd0b": "Cortex-A76", "0x41:0xd0d": "Cortex-A77",
	"0x51:0x06f": "Krait", "0x51:0x201": "Kryo", "0x51:0x205": "Kryo", "0x51:0x211": "Kryo",
	"0x51:0x800": "Kryo 2xx Gold", "0x51:0x801": "Kryo 2xx Silver", "0x51:0x802": "Kryo 3xx Gold",
	"0x51:0x803": "Kryo 3xx Silver", "0x51:0x804": "Kryo 4xx Gold", "0x51:0x805": "Kryo 4xx Silver",
}

// socName: o primeiro compatible que não é o do próprio aparelho (ex.: qcom,msm8974)
func socName() string {
	c := dtCompatible()
	for i := len(c) - 1; i >= 0; i-- {
		if n, ok := socNames[c[i]]; ok {
			_, chip, _ := strings.Cut(c[i], ",")
			return n + " (" + strings.ToUpper(chip) + ")"
		}
	}
	if len(c) > 1 {
		return c[len(c)-1]
	}
	return ""
}

// cpuCoreTypes: "4× Krait" ou "4× Cortex-A55 + 4× Cortex-A75" (big.LITTLE)
func cpuCoreTypes() string {
	var order []string
	count := map[string]int{}
	impl := ""
	for _, l := range strings.Split(readStr("/proc/cpuinfo"), "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "CPU implementer":
			impl = v
		case "CPU part":
			name := coreNames[impl+":"+v]
			if name == "" {
				name = "núcleo " + v
			}
			if count[name] == 0 {
				order = append(order, name)
			}
			count[name]++
		}
	}
	var parts []string
	for _, n := range order {
		parts = append(parts, strconv.Itoa(count[n])+"× "+n)
	}
	return strings.Join(parts, " + ")
}

func phoneModel() string {
	if dev.ID != "" && dev.ID != "generic" {
		return dev.Name
	}
	return strings.Trim(readStr("/proc/device-tree/model"), "\x00 ")
}

// ---------------------------------------------------------------- teste de velocidade

type speedResult struct {
	Down float64 `json:"down_mbps"`
	Up   float64 `json:"up_mbps"`
	At   int64   `json:"at"`
}

var (
	speedMu    sync.Mutex // um teste por vez
	speedResMu sync.Mutex // protege speedLast (lido pela página enquanto um teste roda)
	speedLast  speedResult
)

// conta os bytes que já passaram (para medir mesmo se o tempo acabar no meio)
type countReader struct {
	r io.Reader
	n int64
}

func (c *countReader) Read(p []byte) (int, error) {
	k, err := c.r.Read(p)
	c.n += int64(k)
	return k, err
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

const (
	speedDown = 25_000_000 // bytes baixados no máximo
	speedUp   = 10_000_000
	speedMax  = 12 * time.Second // por sentido; o que passou até aí já vale como medida
)

func mbps(n int64, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return round1(float64(n) * 8 / d.Seconds() / 1e6)
}

// speedTest mede a internet do servidor nos endereços de teste da Cloudflare (sem conta, sem dados pessoais).
func speedTest() (speedResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), speedMax)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://speed.cloudflare.com/__down?bytes="+strconv.Itoa(speedDown), nil)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return speedResult{}, fmt.Errorf("não consegui falar com o servidor de teste: %v", err)
	}
	cr := &countReader{r: resp.Body}
	io.Copy(io.Discard, cr) // erro de tempo esgotado é esperado em internet lenta
	resp.Body.Close()
	down := mbps(cr.n, time.Since(start))

	ctx2, cancel2 := context.WithTimeout(context.Background(), speedMax)
	defer cancel2()
	body := &countReader{r: io.LimitReader(zeroReader{}, speedUp)}
	req2, _ := http.NewRequestWithContext(ctx2, "POST", "https://speed.cloudflare.com/__up", body)
	req2.ContentLength = speedUp
	start = time.Now()
	if resp2, err := http.DefaultClient.Do(req2); err == nil {
		io.Copy(io.Discard, resp2.Body)
		resp2.Body.Close()
	}
	up := mbps(body.n, time.Since(start))
	if cr.n == 0 && body.n == 0 {
		return speedResult{}, errors.New("o teste não conseguiu transferir nada; a internet está funcionando?")
	}
	return speedResult{Down: down, Up: up, At: time.Now().Unix()}, nil
}

func handleSpeedTest(w http.ResponseWriter, r *http.Request) {
	if !speedMu.TryLock() {
		writeErr(w, 409, "já existe um teste de velocidade em andamento")
		return
	}
	defer speedMu.Unlock()
	var res speedResult
	var err error
	if mock {
		time.Sleep(3 * time.Second)
		res = speedResult{Down: round1(38 + mrand.Float64()*10), Up: round1(9 + mrand.Float64()*4), At: time.Now().Unix()}
	} else {
		res, err = speedTest()
	}
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	saveSpeed(res)
	writeJSON(w, res)
}

func lastSpeed() speedResult {
	speedResMu.Lock()
	defer speedResMu.Unlock()
	return speedLast
}

// o último resultado fica em disco (sobrevive a reinícios)
func saveSpeed(res speedResult) {
	speedResMu.Lock()
	speedLast = res
	speedResMu.Unlock()
	if b, err := json.Marshal(res); err == nil && !mock {
		writeAtomic(statePath("speed.json"), b, 0600)
	}
}

const speedHour = 4 // teste automático às 4h: a casa está dormindo e ninguém sente a rede ocupada

// speedKeeper roda o teste de velocidade uma vez por dia, de madrugada.
func speedKeeper() {
	if b, err := os.ReadFile(statePath("speed.json")); err == nil {
		var r speedResult
		if json.Unmarshal(b, &r) == nil {
			speedResMu.Lock()
			speedLast = r
			speedResMu.Unlock()
		}
	}
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day(), speedHour, 0, 0, 0, now.Location())
		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}
		time.Sleep(time.Until(next))
		if !speedMu.TryLock() {
			continue // alguém está testando na mão agora
		}
		res, err := speedTest()
		speedMu.Unlock()
		if err != nil {
			log.Printf("teste de velocidade: %v", err)
			continue
		}
		saveSpeed(res)
	}
}
