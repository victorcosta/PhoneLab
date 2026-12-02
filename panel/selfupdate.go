package main

// Atualização do próprio painel: recebe o .tar.gz (ou o binário), confere que é
// um executável para o processador deste aparelho, testa rodando "-version", troca e reinicia.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var version = "dev"

const maxUpload = 60 << 20

func extractPanelBinary(data []byte) ([]byte, error) {
	if len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("arquivo .tar.gz inválido: %v", err)
		}
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("erro lendo o .tar.gz: %v", err)
			}
			if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == "phonelab" {
				return io.ReadAll(io.LimitReader(tr, maxUpload))
			}
		}
		return nil, fmt.Errorf("não encontrei o arquivo \"phonelab\" dentro do pacote")
	}
	return data, nil
}

func checkELF(b []byte) error {
	if len(b) < 20 || string(b[:4]) != "\x7fELF" {
		return fmt.Errorf("o arquivo não é um programa Linux")
	}
	if mock {
		return nil
	}
	class, machine := b[4], binary.LittleEndian.Uint16(b[18:20])
	ok := false
	switch runtime.GOARCH {
	case "arm":
		ok = class == 1 && machine == 40 // ELF32, ARM
	case "arm64":
		ok = class == 2 && machine == 183 // ELF64, AArch64
	case "amd64":
		ok = class == 2 && machine == 62
	}
	if !ok {
		return fmt.Errorf("este programa é para outro processador (o servidor é " + archName() + ")")
	}
	return nil
}

func handleSelfUpdate(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(io.LimitReader(r.Body, maxUpload+1))
	if err != nil {
		writeErr(w, 400, "falha no envio: "+err.Error())
		return
	}
	if len(data) > maxUpload {
		writeErr(w, 400, "arquivo grande demais")
		return
	}
	installPanel(w, data)
}

// installPanel confere o pacote, testa a versão nova, guarda a atual em .bak, troca e reinicia.
func installPanel(w http.ResponseWriter, data []byte) {
	bin, err := extractPanelBinary(data)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := checkELF(bin); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	self, err := os.Executable()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	self, _ = filepath.EvalSymlinks(self)
	if mock {
		writeJSON(w, map[string]any{"ok": true, "old": version, "new": "simulação", "restarting": false})
		return
	}
	newPath := self + ".new"
	if err := os.WriteFile(newPath, bin, 0755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	out, err := run(15*time.Second, newPath, "-version")
	out = strings.TrimSpace(out)
	if err != nil || !strings.HasPrefix(out, "phonelab ") {
		os.Remove(newPath)
		writeErr(w, 400, "a versão enviada não rodou no servidor, nada foi trocado ("+strings.TrimSpace(out+" "+fmt.Sprint(err))+")")
		return
	}
	// guarda a versão atual para poder voltar
	if cur, err := os.ReadFile(self); err == nil {
		os.WriteFile(self+".bak", cur, 0755)
	}
	if err := os.Rename(newPath, self); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "old": version, "new": strings.TrimPrefix(out, "phonelab "), "restarting": true})
	go func() {
		saveHistory()
		saveSessions()
		time.Sleep(700 * time.Millisecond)
		run(20*time.Second, "systemctl", "restart", "phonelab.service")
	}()
}

func handleRollback(w http.ResponseWriter, r *http.Request) {
	self, _ := os.Executable()
	self, _ = filepath.EvalSymlinks(self)
	if mock {
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	bak := self + ".bak"
	if _, err := os.Stat(bak); err != nil {
		writeErr(w, 404, "não há versão anterior guardada")
		return
	}
	cur, _ := os.ReadFile(self)
	if err := os.Rename(bak, self); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	os.WriteFile(bak, cur, 0755)
	writeJSON(w, map[string]any{"ok": true})
	go func() {
		saveHistory()
		saveSessions()
		time.Sleep(700 * time.Millisecond)
		run(20*time.Second, "systemctl", "restart", "phonelab.service")
	}()
}

func handleVersion(w http.ResponseWriter, r *http.Request) {
	self, _ := os.Executable()
	self, _ = filepath.EvalSymlinks(self)
	_, err := os.Stat(self + ".bak")
	writeJSON(w, map[string]any{"version": version, "has_backup": err == nil || mock})
}

// ---- atualização pelos Releases do GitHub

const defaultRepo = "victorcosta/PhoneLab"

func repo() string {
	if cfg.Repo != "" {
		return cfg.Repo
	}
	return defaultRepo
}

type release struct {
	Tag       string    `json:"tag"`
	Name      string    `json:"name"`
	Notes     string    `json:"notes"`
	URL       string    `json:"url"`
	Published string    `json:"published"`
	Current   string    `json:"current"`
	Newer     bool      `json:"newer"`
	Checked   time.Time `json:"checked"`
}

var (
	relMu    sync.Mutex
	relCache *release
	dlClient = &http.Client{Timeout: 5 * time.Minute} // Wi-Fi do celular pode ser lento
	ghBase   = "https://github.com/"                  // de onde vêm os pacotes dos Releases
)

// latestRelease descobre o último Release sem a API do GitHub: a API aceita só 60 consultas
// por hora por IP público, e atrás de CGNAT esse IP é dividido com outros clientes da operadora
// (a cota acaba e o GitHub responde 403). A página /releases/latest redireciona para a versão
// e as notas vêm do CHANGELOG.md daquela tag. Guarda por 6 h.
func latestRelease(refresh bool) (release, error) {
	relMu.Lock()
	defer relMu.Unlock()
	if relCache != nil && !refresh && time.Since(relCache.Checked) < 6*time.Hour {
		return *relCache, nil
	}
	var rel release
	if mock {
		rel = release{Tag: "v9.9.9", Name: "PhoneLab v9.9.9 (simulação)", Notes: "- Exemplo de novidade\n- Exemplo de correção", URL: "https://github.com/" + repo() + "/releases", Published: time.Now().Format(time.RFC3339)}
	} else {
		noRedirect := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		req, _ := http.NewRequest("GET", ghBase+repo()+"/releases/latest", nil)
		req.Header.Set("User-Agent", "phonelab/"+version)
		resp, err := noRedirect.Do(req)
		if err != nil {
			return rel, fmt.Errorf("não consegui falar com o GitHub: %v", err)
		}
		resp.Body.Close()
		loc := resp.Header.Get("Location")
		_, tag, ok := strings.Cut(loc, "/releases/tag/")
		switch {
		case resp.StatusCode == 404 || (ok && tag == ""):
			return rel, fmt.Errorf("nenhum Release publicado em %s", repo())
		case !ok:
			return rel, fmt.Errorf("o GitHub respondeu %s", resp.Status)
		}
		tag, _ = url.PathUnescape(strings.Trim(tag, "/"))
		rel = release{Tag: tag, Name: "PhoneLab " + tag, URL: loc, Notes: releaseNotes(tag)}
	}
	rel.Current = version
	rel.Newer = newerVersion(rel.Tag, version)
	rel.Checked = time.Now()
	relCache = &rel
	return rel, nil
}

// semver lê "vX.Y.Z"; o que vier depois (como "-3-gabc123-dirty") é ignorado.
// releaseNotes pega a seção "## <tag>" do CHANGELOG.md daquela versão ("" se não achar).
func releaseNotes(tag string) string {
	b, err := download("https://raw.githubusercontent.com/"+repo()+"/"+url.PathEscape(tag)+"/CHANGELOG.md", 512<<10)
	if err != nil {
		return ""
	}
	_, rest, ok := strings.Cut(string(b), "\n## "+tag+"\n")
	if !ok {
		return ""
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return strings.TrimSpace(rest)
}

func semver(s string) (v [3]int, ok bool) {
	parts := strings.SplitN(strings.TrimPrefix(s, "v"), ".", 3)
	if len(parts) != 3 {
		return v, false
	}
	if i := strings.IndexFunc(parts[2], func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		parts[2] = parts[2][:i]
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newerVersion(latest, current string) bool {
	l, ok := semver(latest)
	if !ok {
		return false
	}
	c, ok := semver(current)
	if !ok {
		return true // build sem tag ("dev"): qualquer Release é novidade
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func download(url string, max int64) ([]byte, error) {
	name := url[strings.LastIndex(url, "/")+1:]
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "phonelab/"+version)
	resp, err := dlClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("não consegui baixar %s: %v", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("não consegui baixar %s (o GitHub respondeu %s)", name, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("download de %s interrompido: %v", name, err)
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("%s é grande demais", name)
	}
	return b, nil
}

func handleLatest(w http.ResponseWriter, r *http.Request) {
	rel, err := latestRelease(r.URL.Query().Get("refresh") == "1")
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, rel)
}

// handleUpdateGitHub baixa o pacote deste processador, confere com o SHA256SUMS e instala.
func handleUpdateGitHub(w http.ResponseWriter, r *http.Request) {
	rel, err := latestRelease(false)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	if !rel.Newer {
		writeErr(w, 400, "o painel já está na versão mais nova ("+version+")")
		return
	}
	if mock {
		writeJSON(w, map[string]any{"ok": true, "old": version, "new": rel.Tag + " (simulação)", "restarting": false})
		return
	}
	arch := runtime.GOARCH
	if arch == "arm" {
		arch = "armv7"
	}
	name := "phonelab-linux-" + arch + ".tar.gz"
	base := ghBase + repo() + "/releases/download/" + rel.Tag + "/"
	sums, err := download(base+"SHA256SUMS", 1<<16)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		writeErr(w, 502, "o Release "+rel.Tag+" não tem o pacote para este processador ("+name+")")
		return
	}
	data, err := download(base+name, maxUpload)
	if err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != want {
		writeErr(w, 502, "o arquivo baixado não confere com o SHA256SUMS do Release; nada foi trocado")
		return
	}
	installPanel(w, data)
}

// updateKeeper: uma vez por dia, avisa pelo ntfy quando sai versão nova (desligável em Ajustes).
func updateKeeper() {
	time.Sleep(10 * time.Minute)
	for {
		if boolOr(cfg.UpdateCheck, true) {
			rel, err := latestRelease(false) // o cache é de 6 h: aqui sempre consulta de novo
			if err != nil {
				log.Printf("verificação de atualização: %v", err)
			} else if rel.Newer {
				alertOnce("update-"+rel.Tag, "PhoneLab "+rel.Tag+" disponível", "Atualize em Ajustes → Atualizar o painel.", "arrow_up", 7*24*time.Hour)
			}
		}
		time.Sleep(24 * time.Hour)
	}
}

func handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On bool `json:"on"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256)).Decode(&body); err != nil {
		writeErr(w, 400, "pedido inválido")
		return
	}
	cfg.UpdateCheck = &body.On
	if err := saveConfig(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func archName() string {
	switch runtime.GOARCH {
	case "arm":
		return "ARM 32 bits"
	case "arm64":
		return "ARM 64 bits"
	}
	return runtime.GOARCH
}
