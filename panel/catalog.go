package main

// Catálogo de apps em arquivos (catalog/apps/<id>.json).
// O binário embute o catálogo da sua versão (funciona offline) e o painel baixa o
// publicado na branch main (catalog/index.json + hash). Para cada app vale a versão
// mais nova que roda neste aparelho e nesta versão do PhoneLab.

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed catalog/apps/*.json catalog/core/*.json
var catalogFS embed.FS

type App struct {
	ID          string   `json:"id"`
	Version     int      `json:"version"` // versão do item no catálogo (sobe a cada mudança)
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Icon        string   `json:"icon"`
	Desc        string   `json:"desc"`
	Tips        string   `json:"tips"` // pode usar {domain} e {topic}
	Arch        []string `json:"arch"`
	RAM         int      `json:"ram_mb"`
	Port        int      `json:"port"`
	Host        string   `json:"host"` // subdomínio: <host>.<domínio>
	Service     string   `json:"service"`
	Extra       []string `json:"extra_ports,omitempty"` // portas extras no firewall: "22000/tcp"
	MinPhoneLab string   `json:"min_phonelab,omitempty"`
	Install     []string `json:"install,omitempty"`
	Remove      []string `json:"remove,omitempty"`      // remove o programa (sempre)
	Purge       []string `json:"purge,omitempty"`       // apaga os dados (opcional)
	Unsupported string   `json:"unsupported,omitempty"` // calculado: por que não roda aqui
}

type catalogIndex struct {
	Apps []App `json:"apps"`
}

// ---------------------------------------------------------------- validação

var (
	reAppID   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
	reIcon    = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
	reService = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9@._-]{0,63}$`)
	reExtra   = regexp.MustCompile(`^([0-9]{1,5})/(tcp|udp)$`)
	// portas e endereços do próprio PhoneLab (DNS, Caddy, AdGuard, painel, Netdata)
	reservedPorts = []int{53, 80, 443, 3000, 8080, 8090, 19999}
	reservedHosts = []string{"adguard", "board", "www"}
	knownArch     = []string{"armv7", "arm64", "amd64"}
	// núcleo (catalog/core): vem só embutido no binário e é o único que usa porta/endereço reservados
	coreApps = map[string]struct {
		port int
		host string
	}{"adguard": {8080, "adguard"}, "netdata": {19999, "board"}}
)

// validateApp confere um app. O catálogo publicado vem da internet e os scripts rodam
// como root: id, host, serviço e ícone viram caminhos, comandos e HTML.
func validateApp(a App) error {
	var errs []string
	bad := func(f string, args ...any) { errs = append(errs, fmt.Sprintf(f, args...)) }
	if !reAppID.MatchString(a.ID) {
		bad("id inválido (use letras minúsculas, números e hífen)")
	}
	if a.Version < 1 {
		bad("version deve ser 1 ou mais")
	}
	for f, v := range map[string]string{"name": a.Name, "category": a.Category, "desc": a.Desc} {
		if strings.TrimSpace(v) == "" {
			bad("%s é obrigatório", f)
		}
	}
	if !reIcon.MatchString(a.Icon) {
		bad("icon inválido")
	}
	if len(a.Arch) == 0 {
		bad("arch é obrigatório")
	}
	for _, ar := range a.Arch {
		if !slices.Contains(knownArch, ar) {
			bad("arch desconhecida: %q (use %s)", ar, strings.Join(knownArch, ", "))
		}
	}
	if a.RAM < 1 {
		bad("ram_mb é obrigatório")
	}
	if a.Port < 1024 || a.Port > 65535 {
		bad("port deve estar entre 1024 e 65535")
	} else if slices.Contains(reservedPorts, a.Port) && coreApps[a.ID].port != a.Port {
		bad("port %d é reservada pelo PhoneLab", a.Port)
	}
	if !reAppID.MatchString(a.Host) {
		bad("host inválido (use letras minúsculas, números e hífen)")
	} else if slices.Contains(reservedHosts, a.Host) && coreApps[a.ID].host != a.Host {
		bad("host %q é reservado pelo PhoneLab", a.Host)
	}
	if !reService.MatchString(a.Service) {
		bad("service inválido")
	}
	for _, e := range a.Extra {
		m := reExtra.FindStringSubmatch(e)
		if m == nil {
			bad("extra_ports: %q deve ser PORTA/tcp ou PORTA/udp", e)
		} else if p, _ := strconv.Atoi(m[1]); p < 1 || p > 65535 {
			bad("extra_ports: porta fora do intervalo em %q", e)
		}
	}
	if a.MinPhoneLab != "" {
		if _, ok := semver(a.MinPhoneLab); !ok {
			bad("min_phonelab deve ser vX.Y.Z")
		}
	}
	if len(a.Install) == 0 {
		bad("install é obrigatório")
	}
	if len(a.Remove) == 0 {
		bad("remove é obrigatório")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// validateCatalog confere cada app e o que não pode repetir entre eles.
func validateCatalog(apps []App) error {
	var errs []string
	ids, hosts, ports := map[string]bool{}, map[string]string{}, map[string]string{}
	for _, a := range apps {
		if err := validateApp(a); err != nil {
			errs = append(errs, a.ID+": "+err.Error())
			continue
		}
		if ids[a.ID] {
			errs = append(errs, a.ID+": id repetido")
		}
		ids[a.ID] = true
		if o, ok := hosts[a.Host]; ok {
			errs = append(errs, fmt.Sprintf("%s: host %q já usado por %s", a.ID, a.Host, o))
		}
		hosts[a.Host] = a.ID
		for _, p := range append([]string{strconv.Itoa(a.Port) + "/tcp"}, a.Extra...) {
			if o, ok := ports[p]; ok && o != a.ID {
				errs = append(errs, fmt.Sprintf("%s: porta %s já usada por %s", a.ID, p, o))
			}
			ports[p] = a.ID
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
}

// ---------------------------------------------------------------- leitura

// loadAppsDir lê <dir>/*.json, um app por arquivo (o nome do arquivo é o id).
// Campos desconhecidos são erro, para pegar erros de digitação.
func loadAppsDir(fsys fs.FS, dir string) ([]App, error) {
	files, err := fs.Glob(fsys, dir+"/*.json")
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("nenhum app em %s", dir)
	}
	var apps []App
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		a, err := decodeAppFile(f, b)
		if err != nil {
			return nil, err
		}
		apps = append(apps, a)
	}
	return apps, nil
}

func decodeAppFile(name string, b []byte) (App, error) {
	var a App
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&a); err != nil {
		return a, fmt.Errorf("%s: %v", name, err)
	}
	a.Unsupported = ""
	if want := a.ID + ".json"; filepath.Base(name) != want {
		return a, fmt.Errorf("%s: o arquivo deve se chamar %s", name, want)
	}
	return a, nil
}

func buildIndex(apps []App) []byte {
	sorted := slices.Clone(apps)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	b, _ := json.MarshalIndent(catalogIndex{Apps: sorted}, "", "  ")
	return append(b, '\n')
}

func indexSum(index []byte) string {
	s := sha256.Sum256(index)
	return hex.EncodeToString(s[:]) + "  index.json\n"
}

// parseIndex lê um index.json (aceita campos novos, de versões futuras) e valida.
func parseIndex(b []byte) ([]App, error) {
	var idx catalogIndex
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, fmt.Errorf("index.json inválido: %v", err)
	}
	for i := range idx.Apps {
		idx.Apps[i].Unsupported = ""
	}
	if err := validateCatalog(idx.Apps); err != nil {
		return nil, err
	}
	return idx.Apps, nil
}

// ---------------------------------------------------------------- compatibilidade

// devArch é a arquitetura deste aparelho nos nomes do catálogo (o modo simulado finge o Nexus 5).
func devArch() string {
	if mock {
		return "armv7"
	}
	if runtime.GOARCH == "arm" {
		return "armv7"
	}
	return runtime.GOARCH
}

func meetsMin(min string) bool {
	if _, ok := semver(version); min == "" || !ok { // sem exigência, ou build sem tag ("dev")
		return true
	}
	return !newerVersion(min, version)
}

func incompat(a App) string {
	if !slices.Contains(a.Arch, devArch()) {
		label := map[string]string{"armv7": "ARM 32 bits", "arm64": "ARM 64 bits"}[devArch()]
		if label == "" {
			label = devArch()
		}
		return "Não roda neste aparelho (" + label + ")"
	}
	if !meetsMin(a.MinPhoneLab) {
		return "Precisa do PhoneLab " + a.MinPhoneLab + " ou mais novo"
	}
	return ""
}

// mergeApps escolhe, para cada id, a versão mais nova que roda aqui; se nenhuma roda,
// fica a mais nova, marcada com o motivo (a interface mostra desabilitada).
func mergeApps(embedded, published []App) (apps []App, fromPub int) {
	best, pub := map[string]App{}, map[string]bool{}
	consider := func(a App, isPub bool) {
		a.Unsupported = incompat(a)
		cur, ok := best[a.ID]
		aOK, curOK := a.Unsupported == "", cur.Unsupported == ""
		if !ok || (aOK && !curOK) || (aOK == curOK && a.Version > cur.Version) {
			best[a.ID], pub[a.ID] = a, isPub
		}
	}
	for _, a := range embedded {
		consider(a, false)
	}
	for _, a := range published {
		if _, core := coreApps[a.ID]; core {
			continue // o catálogo da internet não redefine o núcleo
		}
		consider(a, true)
	}
	for id, a := range best {
		apps = append(apps, a)
		if pub[id] {
			fromPub++
		}
	}
	sort.Slice(apps, func(i, j int) bool { return strings.ToLower(apps[i].Name) < strings.ToLower(apps[j].Name) })
	return apps, fromPub
}

// ---------------------------------------------------------------- estado

var (
	catMu       sync.RWMutex
	catEmbedded []App
	catApps     []App
	catFromPub  int
	catChecked  time.Time // última vez que o catálogo publicado foi baixado com sucesso
	catErr      string
)

func catalogApps() []App {
	catMu.RLock()
	defer catMu.RUnlock()
	return catApps
}

func catalogByID(id string) App {
	for _, a := range catalogApps() {
		if a.ID == id {
			return a
		}
	}
	return App{}
}

func setPublished(published []App) {
	apps, n := mergeApps(catEmbedded, published)
	catMu.Lock()
	catApps, catFromPub = apps, n
	catMu.Unlock()
}

func cachePath() string { return filepath.Join(cfg.StateDir, "catalog.json") }

// initCatalog carrega o embutido e, se houver, o último catálogo publicado baixado.
func initCatalog() {
	emb, err := loadAppsDir(catalogFS, "catalog/apps")
	if err == nil {
		var core []App
		if core, err = loadAppsDir(catalogFS, "catalog/core"); err == nil {
			emb = append(emb, core...)
		}
	}
	if err == nil {
		err = validateCatalog(emb)
	}
	if err != nil {
		log.Fatalf("catálogo embutido inválido: %v", err)
	}
	catEmbedded = emb
	setPublished(nil)
	b, err := os.ReadFile(cachePath())
	if err != nil {
		return
	}
	pub, err := parseIndex(b)
	if err != nil {
		catErr = "o catálogo guardado é inválido e foi ignorado: " + err.Error()
		log.Print(catErr)
		return
	}
	setPublished(pub)
	if st, err := os.Stat(cachePath()); err == nil {
		catChecked = st.ModTime()
	}
}

func catalogURL() string {
	return "https://raw.githubusercontent.com/" + repo() + "/main/panel/catalog/"
}

// refreshCatalog baixa o catálogo publicado, confere hash e conteúdo e só então troca.
func refreshCatalog() error {
	err := func() error {
		if mock {
			time.Sleep(700 * time.Millisecond)
			return nil
		}
		sum, err := download(catalogURL()+"index.json.sha256", 4096)
		if err != nil {
			return err
		}
		data, err := download(catalogURL()+"index.json", 4<<20)
		if err != nil {
			return err
		}
		if f := strings.Fields(string(sum)); len(f) == 0 || indexSum(data) != strings.ToLower(f[0])+"  index.json\n" {
			return errors.New("o catálogo baixado não confere com o hash publicado; o atual foi mantido")
		}
		pub, err := parseIndex(data)
		if err != nil {
			return errors.New("o catálogo publicado tem problemas e foi ignorado: " + err.Error())
		}
		tmp := cachePath() + ".tmp"
		if err := os.WriteFile(tmp, data, 0644); err != nil {
			return err
		}
		if err := os.Rename(tmp, cachePath()); err != nil {
			return err
		}
		setPublished(pub)
		return nil
	}()
	catMu.Lock()
	defer catMu.Unlock()
	if err != nil {
		catErr = err.Error()
		return err
	}
	catErr, catChecked = "", time.Now()
	return nil
}

func catalogKeeper() {
	time.Sleep(2 * time.Minute)
	for {
		if err := refreshCatalog(); err != nil {
			log.Printf("catálogo: %v", err)
		}
		time.Sleep(24 * time.Hour)
	}
}

func catalogStatus() map[string]any {
	catMu.RLock()
	defer catMu.RUnlock()
	st := map[string]any{"total": len(catApps), "published": catFromPub, "error": catErr}
	if !catChecked.IsZero() {
		st["checked"] = catChecked
	}
	return st
}

func handleCatalogRefresh(w http.ResponseWriter, r *http.Request) {
	if err := refreshCatalog(); err != nil {
		writeErr(w, 502, err.Error())
		return
	}
	writeJSON(w, catalogStatus())
}

// ---------------------------------------------------------------- linha de comando

// catalogCmd: "phonelab catalog check DIR" (CI) e "phonelab catalog index DIR" (make catalog).
func catalogCmd(args []string) int {
	if len(args) != 2 || (args[0] != "check" && args[0] != "index") {
		fmt.Fprintln(os.Stderr, "uso: phonelab catalog check|index PASTA")
		return 2
	}
	dir := args[1]
	apps, err := loadAppsDir(os.DirFS(dir), "apps")
	if err == nil {
		var core []App // o núcleo não entra no index.json: painéis antigos recusariam as portas reservadas
		if core, err = loadAppsDir(os.DirFS(dir), "core"); err == nil {
			err = validateCatalog(append(slices.Clone(apps), core...))
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "✗ catálogo inválido:\n"+err.Error())
		return 1
	}
	idx := buildIndex(apps)
	idxPath, sumPath := filepath.Join(dir, "index.json"), filepath.Join(dir, "index.json.sha256")
	if args[0] == "index" {
		if err := os.WriteFile(idxPath, idx, 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if err := os.WriteFile(sumPath, []byte(indexSum(idx)), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("ok: %d apps em %s\n", len(apps), idxPath)
		return 0
	}
	cur, _ := os.ReadFile(idxPath)
	curSum, _ := os.ReadFile(sumPath)
	if !bytes.Equal(cur, idx) || string(curSum) != indexSum(idx) {
		fmt.Fprintln(os.Stderr, "✗ index.json desatualizado: rode \"make catalog\" e inclua o resultado no commit")
		return 1
	}
	fmt.Printf("ok: %d apps válidos, index.json em dia\n", len(apps))
	return 0
}
