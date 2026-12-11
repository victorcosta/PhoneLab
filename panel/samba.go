package main

// Pasta compartilhada na rede (Samba/SMB). O painel cuida de tudo: instala o samba,
// grava o smb.conf, cria o usuário "phonelab" com senha gerada e libera a porta 445
// só no Wi-Fi. Compartilha uma única pasta dentro de /srv, escolhida pelo nome.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	smbRoot = "/srv"
	smbUser = "phonelab"
	smbConf = "/etc/samba/smb.conf"
	smbUnit = "/etc/systemd/system/phonelab-smb.service"
	smbFW   = "/etc/nftables.d/65_phonelab_smb.nft"
)

type smbState struct {
	Enabled  bool   `json:"enabled"`
	Folder   string `json:"folder"`
	Password string `json:"password"`
}

var (
	smbMu sync.Mutex
	smb   smbState
	smbOn atomic.Bool // cópia de smb.Enabled para Serviços, sem esperar o smbMu (ligar pode levar minutos)

	smbDuMu    sync.Mutex
	smbDuDir   string // pasta medida (cópia, pelo mesmo motivo do smbOn)
	smbDuBytes int64
	smbDuAt    time.Time
	// só um nome simples: nada de "/", "..", nem caminho fora de /srv
	reSmbFolder = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`)
)

func smbPath() string { return statePath("samba.json") }

func loadSMB() {
	if b, err := os.ReadFile(smbPath()); err == nil {
		json.Unmarshal(b, &smb)
	}
	if smb.Folder == "" {
		smb.Folder = "arquivos"
	}
}

func saveSMB() error {
	if mock {
		return nil
	}
	b, _ := json.MarshalIndent(smb, "", "  ")
	return writeAtomic(smbPath(), b, 0600) // tem a senha
}

func smbConfText() string {
	return fmt.Sprintf(`# Gerado pelo PhoneLab: alterações manuais são sobrescritas.
[global]
   server string = PhoneLab
   interfaces = lo %s
   bind interfaces only = yes
   smb ports = 445
   disable netbios = yes
   server min protocol = SMB2_10
   map to guest = never
   load printers = no
   printing = bsd
   printcap name = /dev/null
   disable spoolss = yes
   log level = 1

[%s]
   path = %s
   valid users = %s
   force user = %s
   read only = no
   browseable = yes
   follow symlinks = no
   wide links = no
`, cfg.Interface, smb.Folder, filepath.Join(smbRoot, smb.Folder), smbUser, smbUser)
}

// smbApply liga (instala, configura, sobe) ou desliga o Samba. Chamado com smbMu travado.
func smbApply() error {
	if mock {
		return nil
	}
	if !smb.Enabled {
		run(30*time.Second, "systemctl", "disable", "--now", "phonelab-smb")
		if _, err := os.Stat(smbFW); err == nil {
			os.Remove(smbFW)
			run(30*time.Second, "systemctl", "restart", "nftables")
		}
		return nil
	}
	if _, err := exec.LookPath("smbd"); err != nil {
		if out, err := run(5*time.Minute, "apk", "add", "-q", "--no-progress", "samba-server", "samba-common-tools"); err != nil {
			return errors.New("não consegui instalar o Samba: " + strings.TrimSpace(out))
		}
	}
	if _, err := exec.LookPath("qrencode"); err != nil {
		run(2*time.Minute, "apk", "add", "-q", "--no-progress", "libqrencode-tools") // só para o QR do iPhone; sem ele o painel mostra o texto
	}
	if _, err := run(10*time.Second, "id", smbUser); err != nil {
		if out, err := run(10*time.Second, "adduser", "-S", "-D", "-H", "-h", "/nonexistent", "-s", "/sbin/nologin", smbUser); err != nil {
			return errors.New("usuário: " + strings.TrimSpace(out))
		}
	}
	dir := filepath.Join(smbRoot, smb.Folder)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// os arquivos passam a ser do usuário do Samba (os outros apps rodam como root e continuam lendo).
	// Lchown e WalkDir não seguem links: um link para /etc dentro da pasta não muda nada fora dela.
	u, err := user.Lookup(smbUser)
	if err != nil {
		return errors.New("usuário: " + err.Error())
	}
	uid, _ := strconv.Atoi(u.Uid)
	if err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(p, uid, -1)
	}); err != nil {
		return errors.New("permissões: " + err.Error())
	}
	os.MkdirAll(filepath.Dir(smbConf), 0755)
	if err := writeAtomic(smbConf, []byte(smbConfText()), 0644); err != nil {
		return err
	}
	if smb.Password == "" {
		smb.Password = newToken()[:16]
	}
	cmd := exec.Command("smbpasswd", "-s", "-a", smbUser)
	cmd.Stdin = strings.NewReader(smb.Password + "\n" + smb.Password + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return errors.New("senha do Samba: " + strings.TrimSpace(string(out)))
	}
	unit := "[Unit]\nDescription=Pasta compartilhada (PhoneLab)\nAfter=network-online.target\nWants=network-online.target\n\n" +
		"[Service]\nExecStart=/usr/sbin/smbd --foreground --no-process-group\nExecReload=/bin/kill -HUP $MAINPID\nRestart=on-failure\nRestartSec=5\n\n" +
		"[Install]\nWantedBy=multi-user.target\n"
	if old, _ := os.ReadFile(smbUnit); string(old) != unit {
		os.WriteFile(smbUnit, []byte(unit), 0644)
		run(30*time.Second, "systemctl", "daemon-reload")
	}
	run(10*time.Second, "systemctl", "enable", "phonelab-smb")
	if out, err := run(30*time.Second, "systemctl", "restart", "phonelab-smb"); err != nil {
		return errors.New("serviço: " + strings.TrimSpace(out))
	}
	rule := "table inet filter {\n\tchain input {\n\t\tiifname \"wlan*\" tcp dport 445 accept comment \"PhoneLab: pasta compartilhada\"\n\t}\n}\n"
	if old, _ := os.ReadFile(smbFW); string(old) != rule {
		os.WriteFile(smbFW, []byte(rule), 0644)
		if out, err := run(30*time.Second, "systemctl", "restart", "nftables"); err != nil {
			return errors.New("firewall: " + strings.TrimSpace(out))
		}
	}
	return nil
}

func smbKeeper() {
	smbMu.Lock()
	defer smbMu.Unlock()
	loadSMB()
	smbOn.Store(smb.Enabled)
	smbDuMu.Lock()
	smbDuDir, smbDuAt = filepath.Join(smbRoot, smb.Folder), time.Time{}
	smbDuMu.Unlock()
	if smb.Enabled && !mock {
		if _, err := os.Stat(smbConf); err != nil || smb.Password == "" {
			if err := smbApply(); err != nil {
				log.Printf("Samba: %v", err)
			} else if err := saveSMB(); err != nil { // a senha pode ter sido gerada agora
				log.Printf("Samba: %v", err)
			}
		}
	}
}

func handleSMB(w http.ResponseWriter, r *http.Request) {
	smbMu.Lock()
	defer smbMu.Unlock()
	out := map[string]any{"enabled": smb.Enabled, "folder": smb.Folder, "path": filepath.Join(smbRoot, smb.Folder), "user": smbUser, "host": domain(), "ip": hostIP(cfg.Interface)}
	if smb.Enabled {
		out["password"] = smb.Password
		if mock {
			out["password"] = "(exemplo)"
		}
		// Pelo IP: funciona mesmo se o iPhone não usar o AdGuard. Sem login no link: o app Arquivos ignora e pede mesmo assim.
		host := hostIP(cfg.Interface)
		if host == "" {
			host = domain()
		}
		out["url"] = "smb://" + host + "/" + smb.Folder
		out["qr"] = qrSVG(out["url"].(string))
	}
	writeJSON(w, out)
}

// handleSMBSetup liga/desliga e escolhe a pasta. Ligar instala o Samba se faltar.
func handleSMBSetup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		On     bool   `json:"on"`
		Folder string `json:"folder"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&body); err != nil {
		writeErr(w, 400, "pedido inválido")
		return
	}
	body.Folder = strings.TrimSpace(body.Folder)
	if body.On && !reSmbFolder.MatchString(body.Folder) {
		writeErr(w, 400, "nome da pasta: só letras sem acento, números, - e _ (ex.: arquivos)")
		return
	}
	switch strings.ToLower(body.Folder) {
	case "global", "homes", "printers", "print$", "ipc$":
		writeErr(w, 400, "esse nome é reservado pelo Samba, escolha outro")
		return
	}
	smbMu.Lock()
	defer smbMu.Unlock()
	prev := smb
	smb.Enabled = body.On
	if body.On {
		smb.Folder = body.Folder
	}
	if err := smbApply(); err != nil {
		smb = prev
		smbApply()
		writeErr(w, 500, err.Error())
		return
	}
	if err := saveSMB(); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	smbOn.Store(smb.Enabled)
	smbDuMu.Lock()
	smbDuDir, smbDuAt = filepath.Join(smbRoot, smb.Folder), time.Time{}
	smbDuMu.Unlock()
	writeJSON(w, map[string]bool{"ok": true})
}

// smbDiskBytes é o tamanho da pasta compartilhada; o du é lento no celular, então vale por 10 min.
func smbDiskBytes() int64 {
	smbDuMu.Lock()
	defer smbDuMu.Unlock()
	if !smbDuAt.IsZero() && time.Since(smbDuAt) < 10*time.Minute {
		return smbDuBytes
	}
	if mock {
		smbDuBytes = 1288490188 // 1,2 GB
	} else {
		smbDuBytes = duBytes(smbDuDir)
	}
	smbDuAt = time.Now()
	return smbDuBytes
}
