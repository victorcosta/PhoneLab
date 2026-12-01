package main

// Atualização do próprio painel: recebe o .tar.gz (ou o binário), confere que é
// um executável para o processador deste aparelho, testa rodando "-version", troca e reinicia.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func archName() string {
	switch runtime.GOARCH {
	case "arm":
		return "ARM 32 bits"
	case "arm64":
		return "ARM 64 bits"
	}
	return runtime.GOARCH
}
