package main

// Mantém as configurações de energia do aparelho: no boot o kernel volta tudo
// ao padrão (tela acesa, carga até 100%, entrada limitada), então o PhoneLab
// reaplica e confere a cada 30 s — também cobre o carregador sendo reconectado.
// O que é possível em cada aparelho vem do perfil (devices/*.json).

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func writeIfDiff(path string, want int64) bool {
	if path == "" {
		return false
	}
	if cur, ok := readInt(path); ok && cur != want {
		if os.WriteFile(path, []byte(strconv.FormatInt(want, 10)), 0644) != nil {
			return false
		}
		got, _ := readInt(path)
		return got == want
	}
	return true
}

// vira true se o kernel recusar pausar a carga; aí usamos o modo por tensão
var chgConfigBroken bool

func pausePath() string {
	if dev.ChargePause == nil {
		return ""
	}
	return chgPath(dev.ChargePause.File)
}

func applyPower() {
	if mock {
		return
	}
	applyChargeLimit()
	if dev.InputCurrent != nil {
		ua := dev.InputCurrent.UA
		if cfg.InputMA > 0 {
			ua = int64(cfg.InputMA) * 1000
		}
		writeIfDiff(chgPath(dev.InputCurrent.File), ua)
	}
	applyScreen(false)
}

func chargeLimit() int {
	if cfg.ChargeLimit >= 50 && cfg.ChargeLimit <= 100 {
		return cfg.ChargeLimit
	}
	if !boolOr(cfg.ChargeLimit80, true) {
		return 100
	}
	return 80
}

// "software" (pausa real), "tensao" (aproximado) ou "" (aparelho sem controle)
func limitMode() string {
	if p := pausePath(); p != "" && !chgConfigBroken {
		if _, ok := readInt(p); ok {
			return "software"
		}
	}
	if dev.ChargeVoltage != nil {
		if _, ok := readInt(chgPath(dev.ChargeVoltage.File)); ok {
			return "tensao"
		}
	}
	if mock {
		return "software"
	}
	return ""
}

// Limite por porcentagem: pausa a carga ao atingir o limite e retoma 5 pontos
// abaixo (o aparelho continua alimentado pela tomada). Se o kernel não deixar
// pausar, reduz a tensão de carga (modo aproximado).
func applyChargeLimit() {
	lim := chargeLimit()
	if measuring() {
		lim = 100 // medindo a saúde: deixa carregar até o fim
	}
	mode := limitMode()
	if raw, ok := readInt(batPath("capacity")); mode != "tensao" || lim >= 100 {
		trackFull(raw, ok) // no modo por tensão com limite, o "Full" vem cedo e não vale como medição
	}
	switch mode {
	case "tensao":
		cv := dev.ChargeVoltage
		v := cv.Full
		if lim < 100 {
			v = cv.Reduced
		}
		writeIfDiff(chgPath(cv.File), v)
	case "software":
		p := pausePath()
		cur, _ := readInt(p)
		on, off := dev.ChargePause.On, dev.ChargePause.Off
		if cur != on && cur != off { // outro modo (ex.: OTG): não mexe
			return
		}
		if dev.ChargeVoltage != nil {
			writeIfDiff(chgPath(dev.ChargeVoltage.File), dev.ChargeVoltage.Full)
		}
		raw, okc := readInt(batPath("capacity"))
		// o limite vale na escala da saúde: 80% com saúde 82% = 65,6% na leitura do kernel
		scale := 1.0
		if h := healthScale(); h > 0 {
			scale = h / 100
		}
		capacity := float64(raw)
		switch {
		case lim >= 100 || !okc:
			writeIfDiff(p, on)
		case capacity >= float64(lim)*scale:
			if !writeIfDiff(p, off) {
				chgConfigBroken = true
				applyChargeLimit()
			}
		case capacity <= float64(lim-5)*scale:
			writeIfDiff(p, on)
		}
	}
}

func powerKeeper() {
	applyPower()
	t := time.NewTicker(30 * time.Second)
	for range t.C {
		applyPower()
	}
}

// ---------------------------------------------------------------- tela

var mockBright = 0

func screenLevel() int {
	if cfg.ScreenLevel <= 0 || cfg.ScreenLevel > 100 {
		return 30
	}
	return cfg.ScreenLevel
}

func backlights() []string {
	bl, _ := filepath.Glob("/sys/class/backlight/*/brightness")
	return bl
}

// applyScreen grava o brilho desejado; force=true regrava mesmo se já estiver igual
func applyScreen(force bool) {
	pct := 0
	if !boolOr(cfg.ScreenOff, true) {
		pct = screenLevel()
	}
	if mock {
		mockBright = pct
		return
	}
	for _, p := range backlights() {
		mx, ok := readInt(filepath.Join(filepath.Dir(p), "max_brightness"))
		if !ok || mx <= 0 {
			mx = 255
		}
		want := mx * int64(pct) / 100
		if pct > 0 && want < 1 {
			want = 1
		}
		if cur, ok := readInt(p); force || !ok || cur != want {
			os.WriteFile(p, []byte(strconv.FormatInt(want, 10)), 0644)
		}
	}
}

// brilho atual em % (lido do kernel); -1 se o aparelho não tiver tela controlável
func screenNow() int {
	if mock {
		return mockBright
	}
	for _, p := range backlights() {
		cur, ok1 := readInt(p)
		mx, ok2 := readInt(filepath.Join(filepath.Dir(p), "max_brightness"))
		if ok1 && ok2 && mx > 0 {
			return int((cur*100 + mx/2) / mx)
		}
	}
	return -1
}

func handleScreen(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Off   *bool `json:"off"`
		Level *int  `json:"level"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	if body.Off != nil {
		off := *body.Off
		cfg.ScreenOff = &off
	}
	if body.Level != nil {
		l := *body.Level
		if l < 1 {
			l = 1
		}
		if l > 100 {
			l = 100
		}
		cfg.ScreenLevel = l
	}
	saveConfig()
	applyScreen(true)
	writeJSON(w, map[string]any{"ok": true, "screen_off": boolOr(cfg.ScreenOff, true), "level": screenLevel(), "now": screenNow()})
}
