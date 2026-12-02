package main

// DNS → Desempenho: servidores de consulta (com teste antes de trocar), cache otimista,
// limite de consultas, medição de tempo e limpeza do cache. Tudo pela API do AdGuard.
// O padrão do AdGuard (20 consultas/s somando a casa inteira) deixava sites pesados lentos.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

type dnsPreset struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Desc string   `json:"desc"`
	Up   []string `json:"upstreams"`
}

var dnsPresets = []dnsPreset{
	// Cloudflare + Google: os dois responderam em todos os testes, inclusive atrás de CGNAT (o Quad9 oscilou)
	{"cf-google", "Cloudflare + Google (recomendado)", "Criptografado. Os dois em paralelo: vale o que responder primeiro.", []string{"https://cloudflare-dns.com/dns-query", "https://dns.google/dns-query"}},
	{"cf-quad9", "Cloudflare + Quad9", "Criptografado, em paralelo. O Quad9 também bloqueia sites maliciosos, mas oscila em algumas operadoras.", []string{"https://cloudflare-dns.com/dns-query", "https://dns.quad9.net/dns-query"}},
	{"cloudflare", "Cloudflare", "Criptografado.", []string{"https://cloudflare-dns.com/dns-query"}},
	{"quad9", "Quad9", "Criptografado. Também bloqueia sites maliciosos conhecidos.", []string{"https://dns.quad9.net/dns-query"}},
	{"google", "Google", "Criptografado.", []string{"https://dns.google/dns-query"}},
	{"adguard", "AdGuard DNS", "Criptografado. Bloqueia anúncios também na origem.", []string{"https://dns.adguard-dns.com/dns-query"}},
	{"plain", "Sem criptografia (mais rápido)", "Cloudflare e Google comuns: o mais leve para um celular antigo, mas a operadora consegue ver quais sites a casa acessa.", []string{"1.1.1.1", "8.8.8.8"}},
}

// valores recomendados (também aplicados quando o PhoneLab instala o AdGuard)
var dnsRecommended = map[string]any{"upstream_dns": dnsPresets[0].Up, "upstream_mode": "parallel", "ratelimit": 0, "cache_optimistic": true}

type dnsPerf struct {
	Upstreams  []string `json:"upstreams"`
	Mode       string   `json:"mode"`
	Ratelimit  int      `json:"ratelimit"`
	Optimistic bool     `json:"cache_optimistic"`
	Bootstrap  []string `json:"-"`
}

var (
	mockPerfMu sync.Mutex
	mockPerf   = dnsPerf{Upstreams: []string{"https://cloudflare-dns.com/dns-query"}, Mode: "load_balance", Ratelimit: 20}
)

func readDNSPerf() (dnsPerf, error) {
	if mock {
		mockPerfMu.Lock()
		defer mockPerfMu.Unlock()
		return mockPerf, nil
	}
	var info struct {
		Upstreams  []string `json:"upstream_dns"`
		Bootstrap  []string `json:"bootstrap_dns"`
		Mode       string   `json:"upstream_mode"`
		Ratelimit  int      `json:"ratelimit"`
		Optimistic bool     `json:"cache_optimistic"`
	}
	if err := agDo("GET", "/control/dns_info", nil, &info); err != nil {
		return dnsPerf{}, err
	}
	return dnsPerf{info.Upstreams, info.Mode, info.Ratelimit, info.Optimistic, info.Bootstrap}, nil
}

func presetOf(up []string) string {
	for _, p := range dnsPresets {
		if slices.Equal(p.Up, up) {
			return p.ID
		}
	}
	return "custom"
}

func handleDNSPerf(w http.ResponseWriter, r *http.Request) {
	p, err := readDNSPerf()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"current": p, "preset": presetOf(p.Upstreams), "presets": dnsPresets})
}

// validUpstream: endereços que o AdGuard entende (IP, IP:porta, tls://, https://, quic://, sdns://)
func validUpstream(u string) bool {
	if u == "" || len(u) > 200 || strings.ContainsAny(u, " \t\"'<>") {
		return false
	}
	for _, pre := range []string{"https://", "tls://", "quic://", "h3://", "sdns://", "udp://", "tcp://"} {
		if strings.HasPrefix(u, pre) {
			return len(u) > len(pre)+3
		}
	}
	if host, _, err := net.SplitHostPort(u); err == nil {
		return net.ParseIP(host) != nil
	}
	return net.ParseIP(u) != nil
}

func handleDNSPerfSave(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Preset     string   `json:"preset"`
		Custom     []string `json:"custom"`
		Ratelimit  int      `json:"ratelimit"`
		Optimistic bool     `json:"cache_optimistic"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&body); err != nil {
		writeErr(w, 400, "pedido inválido")
		return
	}
	var ups []string
	if body.Preset == "custom" {
		for _, u := range body.Custom {
			if u = strings.TrimSpace(u); u != "" {
				if !validUpstream(u) {
					writeErr(w, 400, "endereço de servidor inválido: "+u)
					return
				}
				ups = append(ups, u)
			}
		}
	} else {
		for _, p := range dnsPresets {
			if p.ID == body.Preset {
				ups = p.Up
			}
		}
	}
	if len(ups) == 0 || len(ups) > 8 {
		writeErr(w, 400, "escolha de 1 a 8 servidores de consulta")
		return
	}
	if body.Ratelimit < 0 || body.Ratelimit > 1000 {
		writeErr(w, 400, "o limite precisa estar entre 0 (sem limite) e 1000 consultas por segundo")
		return
	}
	mode := "load_balance"
	if len(ups) > 1 {
		mode = "parallel"
	}
	if mock {
		time.Sleep(600 * time.Millisecond)
		mockPerfMu.Lock()
		mockPerf = dnsPerf{Upstreams: ups, Mode: mode, Ratelimit: body.Ratelimit, Optimistic: body.Optimistic}
		mockPerfMu.Unlock()
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	cur, err := readDNSPerf()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	// testa antes de trocar: um endereço errado derrubaria o DNS da casa
	var res map[string]string
	test := map[string]any{"upstream_dns": ups, "bootstrap_dns": cur.Bootstrap, "fallback_dns": []string{}}
	if err := agDoWith(agSlow, "POST", "/control/test_upstream_dns", test, &res); err != nil {
		writeErr(w, 502, "não consegui testar os servidores: "+err.Error())
		return
	}
	// o AdGuard devolve os endereços reescritos (ex.: com ":443"): confere todos os resultados
	var bad []string
	for u, v := range res {
		if v != "OK" {
			bad = append(bad, u+" ("+v+")")
		}
	}
	if len(res) < len(ups) {
		bad = append(bad, "o AdGuard não testou todos os servidores")
	}
	if len(bad) > 0 {
		writeErr(w, 400, "estes servidores não responderam, nada foi trocado: "+strings.Join(bad, "; "))
		return
	}
	cfgBody := map[string]any{"upstream_dns": ups, "upstream_mode": mode, "ratelimit": body.Ratelimit, "cache_optimistic": body.Optimistic}
	if err := agDo("POST", "/control/dns_config", cfgBody, nil); err != nil {
		writeErr(w, 502, "o AdGuard recusou a configuração: "+err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleDNSMeasure consulta nomes que ninguém pediu ainda (fora do cache) e mede o tempo.
func handleDNSMeasure(w http.ResponseWriter, r *http.Request) {
	domains := []string{"globo.com", "uol.com.br", "google.com", "youtube.com", "wikipedia.org", "terra.com.br", "mercadolivre.com.br", "github.com"}
	if mock {
		time.Sleep(800 * time.Millisecond)
		writeJSON(w, map[string]any{"avg_ms": round1(60 + mrand.Float64()*40), "max_ms": round1(110 + mrand.Float64()*60), "count": len(domains), "failed": 0})
		return
	}
	res := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, network, "127.0.0.1:53")
	}}
	var sum, mx float64
	ok, failed := 0, 0
	for _, d := range domains {
		name := fmt.Sprintf("phonelab-%d.%s", mrand.Int63(), d) // nome novo: força a consulta lá fora
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		start := time.Now()
		_, err := res.LookupHost(ctx, name)
		ms := float64(time.Since(start).Microseconds()) / 1000
		cancel()
		var dnsErr *net.DNSError
		if err != nil && !(errors.As(err, &dnsErr) && dnsErr.IsNotFound) { // "não existe" é resposta válida
			failed++
			continue
		}
		ok++
		sum += ms
		if ms > mx {
			mx = ms
		}
	}
	if ok == 0 {
		writeErr(w, 502, "nenhuma consulta respondeu; o AdGuard está funcionando?")
		return
	}
	writeJSON(w, map[string]any{"avg_ms": round1(sum / float64(ok)), "max_ms": round1(mx), "count": ok, "failed": failed})
}

func handleDNSCacheClear(w http.ResponseWriter, r *http.Request) {
	if !mock {
		if err := agDo("POST", "/control/cache_clear", nil, nil); err != nil {
			writeErr(w, 502, err.Error())
			return
		}
	}
	writeJSON(w, map[string]bool{"ok": true})
}
