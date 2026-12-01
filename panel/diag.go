package main

// Diagnóstico do aparelho (relato pronto para a issue, com rascunho de perfil)
// e a tabela de aparelhos do README gerada dos perfis.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// arquivos de power_supply que interessam para um perfil
var diagFiles = []string{"type", "status", "online", "capacity", "voltage_now", "temp",
	"charge_full", "charge_full_design", "cycle_count", "energy_full", "energy_full_design",
	"constant_charge_voltage", "constant_charge_voltage_max", "input_current_limit",
	"charge_control_end_threshold", "charge_behaviour", "f_chg_config"}

func handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	if mock {
		p, _ := json.MarshalIndent(dev, "", "  ")
		writeJSON(w, map[string]string{"report": "(modo simulado: sem /sys; no aparelho aparecem os dados reais)\n\nPhoneLab " + version, "profile": string(p)})
		return
	}
	writeJSON(w, map[string]string{"report": diagReport(), "profile": draftProfile()})
}

func diagReport() string {
	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	used, total := readMem()
	line("## PhoneLab")
	line("versão: %s · perfil em uso: %s (%s) · processador: %s", version, dev.ID, dev.Name, devArch())
	line("\n## Sistema")
	line("modelo: %s", strings.Trim(readStr("/proc/device-tree/model"), "\x00"))
	line("compatible: %s", strings.Join(dtCompatible(), ", "))
	line("sistema: %s · kernel: %s", osName(), readStr("/proc/sys/kernel/osrelease"))
	line("memória: %d MB (em uso %d MB)", total/1024/1024, used/1024/1024)
	line("\n## power_supply")
	dirs, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, d := range dirs {
		line("- %s", filepath.Base(d))
		for _, f := range diagFiles {
			if v := readStr(filepath.Join(d, f)); v != "" {
				line("    %s = %s", f, v)
			}
		}
		if w := writable(d); len(w) > 0 {
			line("    graváveis: %s", strings.Join(w, " "))
		}
	}
	line("\n## IIO (sensores)")
	iio, _ := filepath.Glob("/sys/bus/iio/devices/iio:device*")
	for _, d := range iio {
		var ch []string
		seen := map[string]bool{}
		for _, pat := range []string{"in_temp*", "in_voltage*_raw", "in_*_input"} {
			m, _ := filepath.Glob(filepath.Join(d, pat))
			for _, f := range m {
				if f = filepath.Base(f); !seen[f] {
					seen[f] = true
					ch = append(ch, f)
				}
			}
		}
		line("- %s: %s · %s", filepath.Base(d), readStr(d+"/name"), strings.Join(ch, " "))
	}
	line("\n## thermal")
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*")
	for _, z := range zones {
		line("- %s: %s = %s", filepath.Base(z), readStr(z+"/type"), readStr(z+"/temp"))
	}
	line("\n## backlight")
	bls, _ := filepath.Glob("/sys/class/backlight/*")
	for _, d := range bls {
		line("- %s: brightness %s / max %s", filepath.Base(d), readStr(d+"/brightness"), readStr(d+"/max_brightness"))
	}
	return b.String()
}

func osName() string {
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return "?"
}

func writable(dir string) []string {
	var out []string
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if i, err := f.Info(); err == nil && i.Mode().IsRegular() && i.Mode().Perm()&0200 != 0 {
			out = append(out, f.Name())
		}
	}
	return out
}

// draftProfile monta um perfil só com o que dá para deduzir com segurança; o resto fica para quem testa.
func draftProfile() string {
	compat := dtCompatible()
	p := map[string]any{"name": strings.Trim(readStr("/proc/device-tree/model"), "\x00"), "status": "em teste", "compatible": compat}
	if len(compat) > 0 {
		p["id"] = strings.ReplaceAll(compat[0], ",", "-")
	}
	g := genericProfile()
	if g.BatteryDir != "" {
		p["battery_dir"] = g.BatteryDir
		if _, ok := readInt(g.BatteryDir + "/temp"); ok {
			p["battery_temp"] = map[string]any{"type": "sysfs", "file": g.BatteryDir + "/temp", "scale": 0.1}
		}
		if _, ok := readInt(g.BatteryDir + "/charge_full_design"); ok {
			if _, ok := readInt(g.BatteryDir + "/charge_full"); ok {
				h := map[string]string{"full": "charge_full", "design": "charge_full_design"}
				if _, ok := readInt(g.BatteryDir + "/cycle_count"); ok {
					h["cycles"] = "cycle_count"
				}
				p["battery_health"] = h
			}
		}
	}
	if c := g.ChargerDir; c != "" {
		p["charger_dir"] = c
		// "cheia" = o que o kernel já aplica; nunca o _max (pode passar do que a bateria aguenta)
		if v, ok := readInt(c + "/constant_charge_voltage"); ok && v > 0 {
			p["charge_voltage"] = map[string]any{"file": "constant_charge_voltage", "full": v, "reduced": v - 100000}
		}
		if v, ok := readInt(c + "/input_current_limit"); ok && v > 0 {
			p["input_current"] = map[string]any{"file": "input_current_limit", "ua": v}
		}
	}
	p["notes"] = "Rascunho gerado pelo diagnóstico do painel: confira cada valor no aparelho antes de usar."
	b, _ := json.MarshalIndent(p, "", "  ")
	return string(b)
}

// ---------------------------------------------------------------- tabela do README

const (
	devTableStart = "<!-- aparelhos:início (gerado por make devices) -->"
	devTableEnd   = "<!-- aparelhos:fim -->"
)

func devicesTable() string {
	ps := allProfiles()
	sort.Slice(ps, func(i, j int) bool { return ps[i].Name < ps[j].Name })
	var b strings.Builder
	b.WriteString("| Aparelho | Codinome | Processador | Status | Observações |\n|---|---|---|---|---|\n")
	for _, p := range ps {
		st := map[string]string{"referência": "✅ Referência", "testado": "✅ Testado", "em teste": "🧪 Em teste"}[p.Status]
		if st == "" {
			st = p.Status
		}
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s |\n", p.Name, p.ID, p.Hardware, st, p.Summary)
	}
	return b.String()
}

// devicesCmd: "phonelab devices check|update README.md" (make devices / make check)
func devicesCmd(args []string) int {
	if len(args) != 2 || (args[0] != "check" && args[0] != "update") {
		fmt.Fprintln(os.Stderr, "uso: phonelab devices check|update README.md")
		return 2
	}
	b, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	i, j := bytes.Index(b, []byte(devTableStart)), bytes.Index(b, []byte(devTableEnd))
	if i < 0 || j < i {
		fmt.Fprintln(os.Stderr, "✗ marcadores da tabela de aparelhos não encontrados em", args[1])
		return 1
	}
	next := string(b[:i+len(devTableStart)]) + "\n" + devicesTable() + string(b[j:])
	if args[0] == "check" {
		if next != string(b) {
			fmt.Fprintln(os.Stderr, "✗ tabela de aparelhos desatualizada: rode \"make devices\" e inclua o resultado no commit")
			return 1
		}
		fmt.Println("ok: tabela de aparelhos em dia")
		return 0
	}
	if err := os.WriteFile(args[1], []byte(next), 0644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println("ok: tabela de aparelhos atualizada em", args[1])
	return 0
}
