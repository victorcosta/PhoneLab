package main

// Perfis de aparelho: tudo o que é específico de um celular (caminhos do
// carregador, controle de carga, sensores de temperatura) fica num JSON em
// devices/. Sem perfil, o painel detecta o básico sozinho (bateria e carregador
// genéricos) e esconde os controles que o aparelho não oferece.

import (
	"embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
)

//go:embed devices/*.json
var devicesFS embed.FS

type Profile struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Compatible  []string `json:"compatible"`
	Status      string   `json:"status"`
	Hardware    string   `json:"hardware"` // para a tabela do README: "ARMv7 (32 bits), 2 GB"
	Summary     string   `json:"summary"`  // observação curta para a tabela do README
	BatteryDir  string   `json:"battery_dir"`
	ChargerDir  string   `json:"charger_dir"`
	ChargePause *struct {
		File string `json:"file"`
		On   int64  `json:"on"`
		Off  int64  `json:"off"`
	} `json:"charge_pause"`
	ChargeVoltage *struct {
		File    string `json:"file"`
		Full    int64  `json:"full"`
		Reduced int64  `json:"reduced"`
	} `json:"charge_voltage"`
	InputCurrent *struct {
		File string `json:"file"`
		UA   int64  `json:"ua"`
	} `json:"input_current"`
	BatteryTemp *struct {
		Type    string  `json:"type"` // vadc-ratio | sysfs
		Channel string  `json:"channel"`
		Gnd     string  `json:"gnd"`
		Vdd     string  `json:"vdd"`
		NTC     float64 `json:"ntc_ohms"`
		Pullup  float64 `json:"pullup_ohms"`
		Beta    float64 `json:"beta"`
		File    string  `json:"file"`  // para type=sysfs
		Scale   float64 `json:"scale"` // para type=sysfs (ex.: 0.1 para décimos de °C)
	} `json:"battery_temp"`
	// saúde da bateria: só quando o kernel informa a capacidade real (nunca estimada)
	BatteryHealth *struct {
		Full   string `json:"full"`   // ex.: charge_full
		Design string `json:"design"` // ex.: charge_full_design
		Cycles string `json:"cycles"` // ex.: cycle_count (opcional)
	} `json:"battery_health"`
	DeviceTemp *struct {
		IIOName string `json:"iio_name"`
	} `json:"device_temp"`
	ThermalStatus *struct {
		File string            `json:"file"`
		Map  map[string]string `json:"map"`
	} `json:"thermal_status"`
}

var dev Profile

// "lge,hammerhead\x00qcom,msm8974\x00" -> ["lge,hammerhead", "qcom,msm8974"]
func dtCompatible() []string {
	b, err := os.ReadFile("/proc/device-tree/compatible")
	if err != nil {
		return nil
	}
	var out []string
	for _, s := range strings.Split(string(b), "\x00") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func allProfiles() []Profile {
	var ps []Profile
	files, _ := devicesFS.ReadDir("devices")
	for _, f := range files {
		b, err := devicesFS.ReadFile("devices/" + f.Name())
		if err != nil {
			continue
		}
		var p Profile
		if json.Unmarshal(b, &p) == nil {
			ps = append(ps, p)
		}
	}
	// perfis extras do usuário em /etc/phonelab/devices/*.json
	var extra []string
	if cfgPath != "" { // na linha de comando (make devices) só valem os perfis embutidos
		extra, _ = filepath.Glob(filepath.Join(filepath.Dir(cfgPath), "devices", "*.json"))
	}
	for _, f := range extra {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var p Profile
		if json.Unmarshal(b, &p) == nil {
			ps = append([]Profile{p}, ps...) // o do usuário tem prioridade
		}
	}
	return ps
}

// detecção genérica: primeira bateria e primeiro carregador em power_supply
func genericProfile() Profile {
	p := Profile{ID: "generic", Name: "Aparelho genérico", Status: "genérico"}
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, d := range dirs {
		switch readStr(d + "/type") {
		case "Battery":
			if p.BatteryDir == "" {
				p.BatteryDir = d
			}
		case "USB", "Mains":
			if p.ChargerDir == "" {
				p.ChargerDir = d
			}
		}
	}
	if p.BatteryDir != "" {
		if _, ok := readInt(p.BatteryDir + "/temp"); ok {
			p.BatteryTemp = &struct {
				Type    string  `json:"type"`
				Channel string  `json:"channel"`
				Gnd     string  `json:"gnd"`
				Vdd     string  `json:"vdd"`
				NTC     float64 `json:"ntc_ohms"`
				Pullup  float64 `json:"pullup_ohms"`
				Beta    float64 `json:"beta"`
				File    string  `json:"file"`
				Scale   float64 `json:"scale"`
			}{Type: "sysfs", File: p.BatteryDir + "/temp", Scale: 0.1}
		}
	}
	return p
}

func loadDevice() {
	all := allProfiles()
	pick := func(id string) bool {
		for _, p := range all {
			if p.ID == id {
				dev = p
				return true
			}
		}
		return false
	}
	switch {
	case mock:
		pick("lg-hammerhead")
	case cfg.Device != "" && cfg.Device != "auto":
		if !pick(cfg.Device) {
			log.Printf("perfil %q não encontrado; usando detecção automática", cfg.Device)
		}
	}
	if dev.ID == "" {
		compat := dtCompatible()
	outer:
		for _, c := range compat {
			for _, p := range all {
				for _, pc := range p.Compatible {
					if pc == c {
						dev = p
						break outer
					}
				}
			}
		}
	}
	if dev.ID == "" {
		dev = genericProfile()
	}
	log.Printf("aparelho: %s (%s)", dev.Name, dev.ID)
}

// atalhos usados pelo resto do código
func batPath(f string) string {
	if dev.BatteryDir == "" {
		return ""
	}
	return dev.BatteryDir + "/" + f
}

func chgPath(f string) string {
	if dev.ChargerDir == "" || f == "" {
		return ""
	}
	return dev.ChargerDir + "/" + f
}
