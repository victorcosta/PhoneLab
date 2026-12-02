package main

// Recursos extras do AdGuard: nomes dos aparelhos, registro de consultas,
// bloquear/liberar com um clique e "esquecer" um domínio.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------- nomes dos aparelhos

var (
	clientsMu  sync.Mutex
	clientsMap = map[string]string{}
	clientsAt  time.Time
)

func clientNames() map[string]string {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	if time.Since(clientsAt) < time.Minute {
		return clientsMap
	}
	clientsAt = time.Now()
	m := map[string]string{}
	if mock {
		m = map[string]string{"192.168.68.52": "iPhone da Ana", "192.168.68.60": "MacBook", "192.168.68.71": "PhoneLab"}
		for k, v := range mockClientNames {
			m[k] = v
		}
	} else {
		var resp struct {
			Clients []struct {
				Name string   `json:"name"`
				IDs  []string `json:"ids"`
			} `json:"clients"`
			Auto []struct {
				IP   string `json:"ip"`
				Name string `json:"name"`
			} `json:"auto_clients"`
		}
		if agDo("GET", "/control/clients", nil, &resp) == nil {
			for _, c := range resp.Auto {
				if c.Name != "" {
					m[c.IP] = c.Name
				}
			}
			for _, c := range resp.Clients { // nomes cadastrados manualmente têm prioridade
				for _, id := range c.IDs {
					m[id] = c.Name
				}
			}
		}
	}
	clientsMap = m
	return m
}

var mockClientNames = map[string]string{}

// ---------------------------------------------------------------- domínios ocultos

var (
	hiddenMu sync.Mutex
	hidden   []string
	hiddenAt time.Time
)

func hiddenDomains() []string {
	hiddenMu.Lock()
	defer hiddenMu.Unlock()
	if time.Since(hiddenAt) < time.Minute {
		return hidden
	}
	hiddenAt = time.Now()
	if mock {
		hidden = append([]string{}, mockHidden...)
		return hidden
	}
	var c map[string]any
	hidden = nil
	if agDo("GET", "/control/querylog/config", nil, &c) == nil {
		if arr, ok := c["ignored"].([]any); ok {
			for _, v := range arr {
				if s, ok := v.(string); ok {
					hidden = append(hidden, s)
				}
			}
		}
	}
	return hidden
}

var mockHidden []string

func isHidden(domain string, list []string) bool {
	d := strings.ToLower(strings.TrimSuffix(domain, "."))
	for _, h := range list {
		h = strings.ToLower(strings.TrimPrefix(h, "||"))
		h = strings.TrimSuffix(h, "^")
		if d == h || strings.HasSuffix(d, "."+h) {
			return true
		}
	}
	return false
}

func enrichDNS(d *DNSInfo) {
	names := clientNames()
	for i := range d.TopClients {
		d.TopClients[i].Label = names[d.TopClients[i].Name]
	}
	hl := hiddenDomains()
	filter := func(in []namedCount) []namedCount {
		var out []namedCount
		for _, x := range in {
			if !isHidden(x.Name, hl) {
				out = append(out, x)
			}
		}
		return out
	}
	d.TopQueried = filter(d.TopQueried)
	d.TopBlocked = filter(d.TopBlocked)
	d.Rules = customRuleMap()
}

// ---------------------------------------------------------------- regras personalizadas

var mockRules = []string{"||tiktok.com^"}

func getUserRules() ([]string, error) {
	if mock {
		return append([]string{}, mockRules...), nil
	}
	var st struct {
		UserRules []string `json:"user_rules"`
	}
	if err := agDo("GET", "/control/filtering/status", nil, &st); err != nil {
		return nil, err
	}
	return st.UserRules, nil
}

func setUserRules(rules []string) error {
	if mock {
		mockRules = rules
		return nil
	}
	return agDo("POST", "/control/filtering/set_rules", map[string]any{"rules": rules}, nil)
}

// domínio -> "block" | "allow"
func customRuleMap() map[string]string {
	rules, _ := getUserRules()
	m := map[string]string{}
	for _, r := range rules {
		r = strings.TrimSpace(r)
		allow := strings.HasPrefix(r, "@@")
		r = strings.TrimPrefix(r, "@@")
		r = strings.TrimSuffix(r, "$important")
		if strings.HasPrefix(r, "||") && strings.HasSuffix(r, "^") {
			d := strings.TrimSuffix(strings.TrimPrefix(r, "||"), "^")
			if allow {
				m[d] = "allow"
			} else {
				m[d] = "block"
			}
		}
	}
	return m
}

func validDomain(d string) bool {
	if d == "" || len(d) > 253 {
		return false
	}
	for _, c := range d {
		if !(c == '.' || c == '-' || c == '_' || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func handleRules(w http.ResponseWriter, r *http.Request) {
	rules, err := getUserRules()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"rules": rules, "map": customRuleMap()})
}

func handleRuleSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Domain string `json:"domain"`
		Action string `json:"action"` // block | allow | clear
	}
	json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&body)
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(body.Domain), "."))
	if !validDomain(d) {
		writeErr(w, 400, "domínio inválido")
		return
	}
	rules, err := getUserRules()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	var next []string
	for _, rl := range rules {
		t := strings.TrimSpace(rl)
		if t == "||"+d+"^" || t == "@@||"+d+"^" || t == "||"+d+"^$important" || t == "@@||"+d+"^$important" {
			continue
		}
		next = append(next, rl)
	}
	switch body.Action {
	case "block":
		next = append(next, "||"+d+"^")
	case "allow":
		next = append(next, "@@||"+d+"^$important")
	case "clear":
	default:
		writeErr(w, 400, "ação inválida")
		return
	}
	if err := setUserRules(next); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	dnsAt = time.Time{}
	writeJSON(w, map[string]any{"ok": true, "map": customRuleMap()})
}

// ---------------------------------------------------------------- registro de consultas

type LogEntry struct {
	Time       string  `json:"time"`
	Domain     string  `json:"domain"`
	Type       string  `json:"type"`
	Client     string  `json:"client"`
	ClientName string  `json:"client_name"`
	Blocked    bool    `json:"blocked"`
	Allowed    bool    `json:"allowed"`
	Reason     string  `json:"reason"`
	Rule       string  `json:"rule"`
	ElapsedMS  float64 `json:"elapsed_ms"`
}

func handleQueryLog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := "all"
	if q.Get("filter") == "blocked" {
		status = "blocked"
	}
	search := q.Get("search")
	client := q.Get("client") // IP de um aparelho: só as consultas dele
	if client != "" && net.ParseIP(client) == nil {
		writeErr(w, 400, "aparelho inválido")
		return
	}
	var out []LogEntry
	if mock {
		doms := []string{"www.google.com", "doubleclick.net", "i.instagram.com", "app-measurement.com", "api.whatsapp.net", "graph.facebook.com", "ads.youtube.com", "time.apple.com"}
		ips := []string{"192.168.68.52", "192.168.68.60", "192.168.68.80"}
		names := clientNames()
		for i := 0; i < 60; i++ {
			d := doms[i%len(doms)]
			blk := strings.Contains(d, "doubleclick") || strings.Contains(d, "ads.") || strings.Contains(d, "measurement")
			ip := ips[i%len(ips)]
			if isHidden(d, mockHidden) || (status == "blocked" && !blk) || (search != "" && !strings.Contains(d, search)) || (client != "" && ip != client) {
				continue
			}
			e := LogEntry{Time: time.Now().Add(-time.Duration(i*37) * time.Second).Format(time.RFC3339), Domain: d, Type: "A", Client: ip, ClientName: names[ip], Blocked: blk, ElapsedMS: 12.4}
			if blk {
				e.Reason, e.Rule = "FilteredBlackList", "||"+d+"^"
			}
			out = append(out, e)
		}
		writeJSON(w, map[string]any{"entries": out, "rules": customRuleMap()})
		return
	}
	v := url.Values{}
	v.Set("limit", "150")
	v.Set("response_status", status)
	if search != "" {
		v.Set("search", search)
	} else if client != "" {
		v.Set("search", client) // o AdGuard também busca pelo aparelho; a conferência exata é feita abaixo
	}
	if client != "" {
		v.Set("limit", "500") // o filtro por aparelho descarta parte: busca mais para sobrar o bastante
	}
	var resp struct {
		Data []struct {
			Time     string `json:"time"`
			Client   string `json:"client"`
			Elapsed  string `json:"elapsedMs"`
			Reason   string `json:"reason"`
			Question struct {
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"question"`
			ClientInfo struct {
				Name string `json:"name"`
			} `json:"client_info"`
			Rules []struct {
				Text string `json:"text"`
			} `json:"rules"`
		} `json:"data"`
	}
	if err := agDo("GET", "/control/querylog?"+v.Encode(), nil, &resp); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	names := clientNames()
	for _, e := range resp.Data {
		if client != "" && e.Client != client {
			continue
		}
		le := LogEntry{Time: e.Time, Domain: strings.TrimSuffix(e.Question.Name, "."), Type: e.Question.Type, Client: e.Client, ClientName: e.ClientInfo.Name, Reason: e.Reason}
		if le.ClientName == "" {
			le.ClientName = names[e.Client]
		}
		fmt.Sscanf(e.Elapsed, "%f", &le.ElapsedMS)
		le.Blocked = strings.HasPrefix(e.Reason, "Filtered")
		le.Allowed = e.Reason == "NotFilteredWhiteList"
		if len(e.Rules) > 0 {
			le.Rule = e.Rules[0].Text
		}
		out = append(out, le)
	}
	writeJSON(w, map[string]any{"entries": out, "rules": customRuleMap()})
}

// ---------------------------------------------------------------- esquecer domínio

func addIgnored(path, domain string) error {
	var c map[string]any
	if err := agDo("GET", path, nil, &c); err != nil {
		return err
	}
	var list []any
	if arr, ok := c["ignored"].([]any); ok {
		list = arr
	}
	for _, v := range list {
		if s, _ := v.(string); strings.EqualFold(s, domain) {
			return nil
		}
	}
	c["ignored"] = append(list, domain)
	return agDo("PUT", path+"/update", c, nil)
}

// remove do arquivo do registro de consultas as linhas daquele domínio
func purgeQueryLogFile(path, domain string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	defer f.Close()
	var keep []string
	removed := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		var e struct {
			QH string `json:"QH"`
		}
		if json.Unmarshal([]byte(line), &e) == nil && isHidden(e.QH, []string{domain}) {
			removed++
			continue
		}
		keep = append(keep, line)
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	if removed == 0 {
		return 0, nil
	}
	data := strings.Join(keep, "\n")
	if len(keep) > 0 {
		data += "\n"
	}
	return removed, writeAtomic(path, []byte(data), 0644)
}

func handleForget(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Domain string `json:"domain"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&body)
	d := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(body.Domain), "."))
	if !validDomain(d) {
		writeErr(w, 400, "domínio inválido")
		return
	}
	if mock {
		mockHidden = append(mockHidden, d)
		hiddenAt, dnsAt = time.Time{}, time.Time{}
		writeJSON(w, map[string]any{"ok": true, "removed": 42, "message": "Simulação: registros removidos"})
		return
	}
	var notes []string
	// 1) não registrar mais (registro e estatísticas)
	if err := addIgnored("/control/querylog/config", d); err != nil {
		notes = append(notes, "não consegui ocultar no registro: "+err.Error())
	}
	if err := addIgnored("/control/stats/config", d); err != nil {
		notes = append(notes, "não consegui ocultar nas estatísticas: "+err.Error())
	}
	// 2) apagar o que já foi registrado (o AdGuard para ~2 s para gravar o que está em memória)
	run(30*time.Second, "systemctl", "stop", "adguardhome")
	total := 0
	for _, f := range []string{"querylog.json", "querylog.json.1"} {
		n, err := purgeQueryLogFile(filepath.Join(cfg.AdGuardWorkdir, "data", f), d)
		if err != nil {
			notes = append(notes, f+": "+err.Error())
		}
		total += n
	}
	run(30*time.Second, "systemctl", "start", "adguardhome")
	hiddenAt, dnsAt = time.Time{}, time.Time{}
	msg := fmt.Sprintf("%d registros de %s apagados. Novos acessos não serão mais registrados.", total, d)
	if len(notes) > 0 {
		msg += " Avisos: " + strings.Join(notes, "; ")
	}
	writeJSON(w, map[string]any{"ok": true, "removed": total, "message": msg})
}

// ---------------------------------------------------------------- nomear aparelho / zerar

func handleClientName(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IP   string `json:"ip"`
		Name string `json:"name"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&body)
	body.Name = strings.TrimSpace(body.Name)
	if body.IP == "" || body.Name == "" || len(body.Name) > 60 {
		writeErr(w, 400, "nome inválido")
		return
	}
	if mock {
		mockClientNames[body.IP] = body.Name
	} else {
		data := map[string]any{"name": body.Name, "ids": []string{body.IP}, "use_global_settings": true, "use_global_blocked_services": true, "filtering_enabled": true, "tags": []string{}, "upstreams": []string{}}
		if err := agDo("POST", "/control/clients/add", data, nil); err != nil {
			// já existe um cliente com esse IP: atualiza o nome
			var resp struct {
				Clients []struct {
					Name string   `json:"name"`
					IDs  []string `json:"ids"`
				} `json:"clients"`
			}
			old := ""
			if agDo("GET", "/control/clients", nil, &resp) == nil {
				for _, c := range resp.Clients {
					for _, id := range c.IDs {
						if id == body.IP {
							old = c.Name
						}
					}
				}
			}
			if old == "" {
				writeErr(w, 502, err.Error())
				return
			}
			if err := agDo("POST", "/control/clients/update", map[string]any{"name": old, "data": data}, nil); err != nil {
				writeErr(w, 502, err.Error())
				return
			}
		}
	}
	clientsAt, dnsAt = time.Time{}, time.Time{}
	writeJSON(w, map[string]bool{"ok": true})
}

func handleResetStats(w http.ResponseWriter, r *http.Request) {
	var body struct {
		What string `json:"what"` // stats | log
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	path := map[string]string{"stats": "/control/stats_reset", "log": "/control/querylog_clear"}[body.What]
	if path == "" {
		writeErr(w, 400, "opção inválida")
		return
	}
	if !mock {
		if err := agDo("POST", path, nil, nil); err != nil {
			writeErr(w, 502, err.Error())
			return
		}
	}
	dnsAt = time.Time{}
	writeJSON(w, map[string]bool{"ok": true})
}

// ---------------------------------------------------------------- aparelhos (listar / bloquear)

type Device struct {
	IP       string `json:"ip"`
	Name     string `json:"name"`
	Queries  int64  `json:"queries"`
	Blocked  bool   `json:"blocked"`
	LastSeen string `json:"last_seen,omitempty"`
	Self     bool   `json:"self"`
	Server   bool   `json:"server"`
}

var mockDisallowed = map[string]bool{}

type accessList struct {
	Allowed    []string `json:"allowed_clients"`
	Disallowed []string `json:"disallowed_clients"`
	Hosts      []string `json:"blocked_hosts"`
}

func getAccess() (accessList, error) {
	var a accessList
	if mock {
		for ip := range mockDisallowed {
			a.Disallowed = append(a.Disallowed, ip)
		}
		return a, nil
	}
	err := agDo("GET", "/control/access/list", nil, &a)
	return a, err
}

// IP de quem está usando o painel (o Caddy repassa em X-Forwarded-For)
func viewerIP(r *http.Request) string {
	if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
		return strings.TrimSpace(strings.Split(xf, ",")[0])
	}
	h := r.RemoteAddr
	if i := strings.LastIndex(h, ":"); i > 0 {
		h = h[:i]
	}
	return strings.Trim(h, "[]")
}

func handleDevices(w http.ResponseWriter, r *http.Request) {
	names := clientNames()
	devs := map[string]*Device{}
	get := func(ip string) *Device {
		if ip == "" {
			return nil
		}
		if d, ok := devs[ip]; ok {
			return d
		}
		d := &Device{IP: ip, Name: names[ip]}
		devs[ip] = d
		return d
	}
	dns := getDNS(false)
	for _, c := range dns.TopClients {
		if d := get(c.Name); d != nil {
			d.Queries = c.Count
		}
	}
	for ip := range names {
		get(ip)
	}
	// aparelhos vistos recentemente no registro de consultas
	if mock {
		for _, ip := range []string{"192.168.68.52", "192.168.68.60", "192.168.68.71", "192.168.68.80", "192.168.68.91"} {
			get(ip).LastSeen = time.Now().Add(-3 * time.Minute).Format(time.RFC3339)
		}
	} else {
		var ql struct {
			Data []struct {
				Time   string `json:"time"`
				Client string `json:"client"`
			} `json:"data"`
		}
		if agDo("GET", "/control/querylog?limit=500", nil, &ql) == nil {
			for _, e := range ql.Data {
				if d := get(e.Client); d != nil && d.LastSeen == "" {
					d.LastSeen = e.Time
				}
			}
		}
	}
	acc, err := getAccess()
	for _, ip := range acc.Disallowed {
		if d := get(ip); d != nil {
			d.Blocked = true
		}
	}
	me, server := viewerIP(r), hostIP(cfg.Interface)
	var out []Device
	for ip, d := range devs {
		if ip == "127.0.0.1" || ip == "::1" || strings.Contains(ip, "/") {
			continue
		}
		d.Self = ip == me
		d.Server = ip == server
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Queries != out[j].Queries {
			return out[i].Queries > out[j].Queries
		}
		return out[i].IP < out[j].IP
	})
	resp := map[string]any{"devices": out, "me": me}
	if err != nil {
		resp["warning"] = "não consegui ler a lista de bloqueio do AdGuard: " + err.Error()
	}
	writeJSON(w, resp)
}

func handleDeviceBlock(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IP      string `json:"ip"`
		Blocked bool   `json:"blocked"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body)
	if net.ParseIP(body.IP) == nil {
		writeErr(w, 400, "IP inválido")
		return
	}
	if body.Blocked && body.IP == hostIP(cfg.Interface) {
		writeErr(w, 400, "não dá para bloquear o próprio servidor")
		return
	}
	if mock {
		if body.Blocked {
			mockDisallowed[body.IP] = true
		} else {
			delete(mockDisallowed, body.IP)
		}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}
	acc, err := getAccess()
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	var list []string
	for _, ip := range acc.Disallowed {
		if ip != body.IP {
			list = append(list, ip)
		}
	}
	if body.Blocked {
		list = append(list, body.IP)
	}
	acc.Disallowed = list
	if acc.Allowed == nil {
		acc.Allowed = []string{}
	}
	if acc.Disallowed == nil {
		acc.Disallowed = []string{}
	}
	if acc.Hosts == nil {
		acc.Hosts = []string{}
	}
	if err := agDo("POST", "/control/access/set", acc, nil); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}
