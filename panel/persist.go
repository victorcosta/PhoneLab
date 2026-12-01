package main

// Persistência: sessões de login e histórico dos gráficos sobrevivem a reinícios.

import (
	"encoding/json"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func statePath(name string) string { return filepath.Join(cfg.StateDir, name) }

func writeAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ---------------------------------------------------------------- sessões

func saveSessions() {
	sessMu.Lock()
	now := time.Now()
	for k, exp := range sessions {
		if now.After(exp) {
			delete(sessions, k)
		}
	}
	b, _ := json.Marshal(sessions)
	sessMu.Unlock()
	writeAtomic(statePath("sessions.json"), b, 0600)
}

func loadSessions() {
	b, err := os.ReadFile(statePath("sessions.json"))
	if err != nil {
		return
	}
	m := map[string]time.Time{}
	if json.Unmarshal(b, &m) == nil {
		sessMu.Lock()
		for k, v := range m {
			if time.Now().Before(v) {
				sessions[k] = v
			}
		}
		sessMu.Unlock()
	}
}

// ---------------------------------------------------------------- histórico

type histFile struct {
	Short []Sample `json:"short"`
	Long  []Sample `json:"long"`
}

func saveHistory() {
	histMu.RLock()
	b, _ := json.Marshal(histFile{Short: shortHist.buf, Long: longHist.buf})
	histMu.RUnlock()
	writeAtomic(statePath("history.json"), b, 0600)
}

func loadHistory() bool {
	b, err := os.ReadFile(statePath("history.json"))
	if err != nil {
		return false
	}
	var h histFile
	if json.Unmarshal(b, &h) != nil {
		return false
	}
	now := time.Now().Unix()
	histMu.Lock()
	defer histMu.Unlock()
	for _, s := range h.Short {
		if now-s.T < 3600 {
			shortHist.add(s)
		}
	}
	for _, s := range h.Long {
		if now-s.T < 86400 {
			longHist.add(s)
		}
	}
	if n := len(shortHist.buf); n > 0 {
		current = shortHist.buf[n-1]
	}
	return len(shortHist.buf) > 0 || len(longHist.buf) > 0
}

// grava a cada 5 minutos e ao receber sinal de parada
func historySaver() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	t := time.NewTicker(5 * time.Minute)
	for {
		select {
		case <-t.C:
			saveHistory()
		case <-sig:
			saveHistory()
			saveSessions()
			os.Exit(0)
		}
	}
}
