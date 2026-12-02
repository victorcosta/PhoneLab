package main

// Saúde estimada da bateria, no estilo do iPhone: se carregada até o fim (o carregador
// declara "Full") ela só chega a 82%, a saúde é 82% e esses 82% viram o novo 100% do
// painel. O limite de carga passa a valer nessa escala (80% = 80% de 82 na leitura do kernel).
// É estimativa: em aparelhos sem medidor de carga o kernel calcula a % pela tensão.
// Se o perfil tiver os dados reais do kernel (battery_health), eles têm prioridade.

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type fullSample struct {
	T   time.Time `json:"t"`
	Cap int64     `json:"capacity"` // leitura do kernel com o carregador em "Full"
}

type batState struct {
	Samples   []fullSample `json:"samples"`
	Measuring bool         `json:"measuring"` // carga liberada até o fim para medir
	Since     time.Time    `json:"since"`
	Notified  string       `json:"notified"` // última condição avisada pelo ntfy
}

// healthCondition: faixas da Apple (80% = fim da vida útil projetada) e uma a mais para
// o risco que importa num servidor na tomada, o inchaço.
func healthCondition(pct float64) string {
	switch {
	case pct < 0:
		return ""
	case pct >= 80:
		return "normal"
	case pct >= 70:
		return "desgastada"
	}
	return "critico"
}

var conditionRank = map[string]int{"": 0, "normal": 0, "desgastada": 1, "critico": 2}

// avisa uma vez quando a condição piora. Chamar com batMu.
func notifyCondition() {
	c := healthCondition(estimatedHealth())
	if c == "" || dev.BatteryHealth != nil {
		return
	}
	if conditionRank[c] > conditionRank[bat.Notified] {
		msg := map[string]string{
			"desgastada": "A saúde estimada da bateria caiu para a faixa \"desgastada\": numa queda de energia o servidor fica ligado por menos tempo. Fique de olho no inchaço.",
			"critico":    "A saúde estimada da bateria está crítica. Baterias assim têm mais risco de inchar: verifique se a tampa ou a tela está levantando e considere trocar.",
		}[c]
		go notify("Bateria "+map[string]string{"desgastada": "desgastada", "critico": "crítica"}[c], msg, "battery,warning")
	}
	bat.Notified = c // melhorou (bateria nova, nova medição): volta a avisar se piorar de novo
}

const (
	maxSamples  = 5
	measureMax  = 6 * time.Hour
	minFullRead = 50 // abaixo disso a leitura em "Full" não é plausível (sensor com problema)
)

var (
	batMu   sync.Mutex
	bat     batState
	inFull  bool // o carregador estava em "Full" na última checagem (um episódio = uma medição)
	mockBat = batState{Samples: []fullSample{{T: time.Now().Add(-48 * time.Hour), Cap: 85}}}
)

func batStatePath() string { return statePath("battery.json") }

func loadBatState() {
	batMu.Lock()
	defer batMu.Unlock()
	if mock {
		bat = mockBat
		return
	}
	if b, err := os.ReadFile(batStatePath()); err == nil {
		json.Unmarshal(b, &bat)
	}
}

func saveBatState() {
	if mock {
		return
	}
	b, _ := json.MarshalIndent(bat, "", "  ")
	writeAtomic(batStatePath(), b, 0600)
}

// estimatedHealth: mediana das últimas medições (0 = ainda não medida). Chamar com batMu.
func estimatedHealth() float64 {
	n := len(bat.Samples)
	if n == 0 {
		return 0
	}
	c := make([]int64, n)
	for i, s := range bat.Samples {
		c[i] = s.Cap
	}
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	if n%2 == 1 {
		return float64(c[n/2])
	}
	return float64(c[n/2-1]+c[n/2]) / 2
}

// healthScale devolve a saúde usada na escala (0 = sem escala).
func healthScale() float64 {
	if dev.BatteryHealth != nil { // dados reais do kernel: a % dele já é da capacidade atual
		return 0
	}
	batMu.Lock()
	defer batMu.Unlock()
	return estimatedHealth()
}

// shownCapacity converte a leitura do kernel para a escala nova.
func shownCapacity(raw int64, health float64) int64 {
	if health <= 0 {
		return raw
	}
	return int64(math.Min(100, math.Round(float64(raw)*100/health)))
}

// trackFull é chamado a cada 30 s: registra a leitura quando o carregador chega em "Full"
// com a carga liberada, e encerra a medição pedida pelo botão.
func trackFull(raw int64, rawOK bool) {
	batMu.Lock()
	defer batMu.Unlock()
	full := rawOK && readStr(chgPath("status")) == "Full" && chargingAllowed()
	changed := false
	switch {
	case full && raw >= minFullRead && raw <= 100:
		if inFull && len(bat.Samples) > 0 {
			// mesmo episódio: fica com a maior leitura (a % ainda pode subir um pouco)
			if last := &bat.Samples[len(bat.Samples)-1]; raw > last.Cap {
				last.Cap, changed = raw, true
			}
		} else {
			bat.Samples = append(bat.Samples, fullSample{T: time.Now(), Cap: raw})
			if len(bat.Samples) > maxSamples {
				bat.Samples = bat.Samples[len(bat.Samples)-maxSamples:]
			}
			changed = true
		}
		if bat.Measuring {
			bat.Measuring, changed = false, true
		}
	case bat.Measuring && time.Since(bat.Since) > measureMax:
		bat.Measuring, changed = false, true // não chegou em "Full": volta ao limite normal
	}
	inFull = full
	if changed {
		notifyCondition()
		saveBatState()
	}
}

// a carga está liberada (não foi pausada pelo limite)
func chargingAllowed() bool {
	p := pausePath()
	if p == "" || dev.ChargePause == nil {
		return true
	}
	v, ok := readInt(p)
	return !ok || v == dev.ChargePause.On
}

func measuring() bool {
	batMu.Lock()
	defer batMu.Unlock()
	return bat.Measuring
}

// fillHealth completa a bateria com a saúde estimada e a escala nova.
func fillHealth(b *Battery, raw int64) {
	batMu.Lock()
	est := estimatedHealth()
	b.Measuring = bat.Measuring
	if n := len(bat.Samples); n > 0 {
		b.HealthAt = bat.Samples[n-1].T.Format(time.RFC3339)
	}
	batMu.Unlock()
	b.Raw = raw
	if dev.BatteryHealth != nil || est <= 0 {
		return // sem escala: dado real do kernel (já preenchido) ou ainda não medida
	}
	b.Capacity = shownCapacity(raw, est)
	b.HealthPct, b.HealthEst = est, true
}

// handleBatteryMeasure: {"action": "start" | "cancel" | "reset"}
func handleBatteryMeasure(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Action string `json:"action"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 256)).Decode(&body)
	if limitMode() != "software" && body.Action == "start" {
		writeErr(w, 400, "este aparelho não permite controlar a carga; a saúde é medida quando ele carregar até o fim sozinho")
		return
	}
	batMu.Lock()
	switch body.Action {
	case "start":
		bat.Measuring, bat.Since = true, time.Now()
	case "cancel":
		bat.Measuring = false
	case "reset": // bateria trocada: começa do zero
		bat = batState{}
	default:
		batMu.Unlock()
		writeErr(w, 400, "ação inválida")
		return
	}
	saveBatState()
	if mock {
		mockBat = bat
	}
	batMu.Unlock()
	applyPower()
	writeJSON(w, map[string]bool{"ok": true})
}
