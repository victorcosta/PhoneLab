package main

// Temperaturas: da bateria (pelo perfil do aparelho) e do interior do aparelho.
// No Nexus 5 o kernel não converte a temperatura da bateria, mas o conversor do
// PM8941 expõe o termistor e as referências GND/VDD; com a razão do divisor e os
// dados do NTC do perfil chega-se a °C (estimativa de ±2–3 °C).

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	thermOnce                sync.Once
	thermRaw, gndRaw, vddRaw string
	devTempPath              string
)

func findIIO() {
	devs, _ := filepath.Glob("/sys/bus/iio/devices/iio:device*")
	for _, d := range devs {
		name := readStr(d + "/name")
		if dev.DeviceTemp != nil && name == dev.DeviceTemp.IIOName {
			devTempPath = d + "/in_temp_input"
		}
		if dev.BatteryTemp == nil || dev.BatteryTemp.Type != "vadc-ratio" {
			continue
		}
		labels, _ := filepath.Glob(d + "/in_voltage*_label")
		for _, l := range labels {
			raw := strings.TrimSuffix(l, "_label") + "_raw"
			switch readStr(l) {
			case dev.BatteryTemp.Channel:
				thermRaw = raw
			case dev.BatteryTemp.Gnd:
				gndRaw = raw
			case dev.BatteryTemp.Vdd:
				vddRaw = raw
			}
		}
	}
}

func batteryTempC() float64 {
	if mock {
		return 33 + 2*math.Sin(float64(time.Now().Unix())/600)
	}
	bt := dev.BatteryTemp
	if bt == nil {
		return math.NaN()
	}
	if bt.Type == "sysfs" {
		v, ok := readInt(bt.File)
		if !ok {
			return math.NaN()
		}
		sc := bt.Scale
		if sc == 0 {
			sc = 1
		}
		return float64(v) * sc
	}
	thermOnce.Do(findIIO)
	if thermRaw == "" || gndRaw == "" || vddRaw == "" {
		return math.NaN()
	}
	t, ok1 := readInt(thermRaw)
	g, ok2 := readInt(gndRaw)
	v, ok3 := readInt(vddRaw)
	if !ok1 || !ok2 || !ok3 || v <= g {
		return math.NaN()
	}
	ratio := float64(t-g) / float64(v-g)
	if ratio <= 0.02 || ratio >= 0.98 {
		return math.NaN() // termistor desconectado ou leitura fora da faixa
	}
	r := ratio / (1 - ratio) * bt.Pullup
	c := 1/(1/298.15+math.Log(r/bt.NTC)/bt.Beta) - 273.15
	if c < -20 || c > 90 {
		return math.NaN()
	}
	return c
}

func deviceTempC() float64 {
	if mock {
		return 41 + 2*math.Sin(float64(time.Now().Unix())/700)
	}
	thermOnce.Do(findIIO)
	if devTempPath == "" {
		return math.NaN()
	}
	b, err := os.ReadFile(devTempPath)
	if err != nil {
		return math.NaN()
	}
	var mc float64
	if _, err := fmt.Sscan(strings.TrimSpace(string(b)), &mc); err != nil {
		return math.NaN()
	}
	return mc / 1000
}

// estado térmico informado pelo carregador
func ntcState() string {
	if mock {
		return "normal"
	}
	ts := dev.ThermalStatus
	if ts == nil {
		return ""
	}
	v, ok := readInt(chgPath(ts.File))
	if !ok {
		return ""
	}
	if s, ok := ts.Map[fmt.Sprint(v)]; ok {
		return s
	}
	return "anormal"
}
