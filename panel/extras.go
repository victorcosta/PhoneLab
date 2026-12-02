package main

// Detalhes extras da página Sistema: processador e sistema, o que ocupa o armazenamento
// (com previsão e "liberar espaço"), banda/tráfego/latência do Wi-Fi e quedas nas últimas 24 h.
// O que é caro (du, ping) roda em segundo plano e fica em cache.

import (
	"math"
	"net/http"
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
	writeJSON(w, map[string]any{
		"os": osn, "kernel": kernel, "version": version, "cores": cpuCores(), "mhz": fNow, "max_mhz": fMax,
		"storage": map[string]any{"parts": diskBreakdown(false), "forecast_days": round1(days), "history_hours": round1(hours)},
		"net": map[string]any{"band": band(wf.Chan), "ip": hostIP(cfg.Interface), "gateway": gw, "rx": rx, "tx": tx,
			"gateway_ms": ns.GatewayMS, "internet_ms": ns.NetMS, "wifi_down": ns.WifiDown, "internet_down": ns.NetDown, "checked": ns.Checked},
	})
}
