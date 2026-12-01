package main

// "phonelab app-test arquivo.json": testa um app do catálogo no aparelho de verdade.
// Instala com o mesmo código do painel, confere serviço, porta e endereço, e desinstala
// apagando os dados. Sem root, só valida o arquivo.

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

func waitFor(timeout time.Duration, fn func() error) error {
	end := time.Now().Add(timeout)
	for {
		err := fn()
		if err == nil || time.Now().After(end) {
			return err
		}
		time.Sleep(2 * time.Second)
	}
}

func appTestCmd(args []string) int {
	fset := flag.NewFlagSet("app-test", flag.ContinueOnError)
	fset.StringVar(&cfgPath, "config", "/etc/phonelab/config.json", "arquivo de configuração")
	keep := fset.Bool("keep", false, "deixa o app instalado no fim (não desinstala)")
	if fset.Parse(args) != nil || fset.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "uso: sudo phonelab app-test [-keep] catalog/apps/ID.json")
		return 2
	}
	file := fset.Arg(0)

	type result struct {
		name string
		err  error
		dur  time.Duration
	}
	var results []result
	step := func(name string, fn func() error) bool {
		fmt.Printf("▶ %s\n", name)
		t := time.Now()
		err := fn()
		results = append(results, result{name, err, time.Since(t).Round(time.Second)})
		if err != nil {
			fmt.Printf("  ✗ %v\n", err)
		}
		return err == nil
	}
	report := func() int {
		fmt.Println("\n== Relatório ==")
		failed := 0
		for _, r := range results {
			if r.err != nil {
				failed++
				fmt.Printf("✗ %-32s %v\n", r.name, r.err)
			} else {
				fmt.Printf("✓ %-32s %s\n", r.name, r.dur)
			}
		}
		if failed > 0 {
			fmt.Printf("\n%d etapa(s) falharam.\n", failed)
			return 1
		}
		fmt.Println("\nTudo certo.")
		return 0
	}

	var a App
	if !step("Ler e validar o arquivo", func() error {
		b, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if a, err = decodeAppFile(file, b); err != nil {
			return err
		}
		// junto com os apps do catálogo, para pegar porta ou host repetidos
		emb, err := loadAppsDir(catalogFS, "catalog/apps")
		if err != nil {
			return err
		}
		all := []App{a}
		for _, o := range emb {
			if o.ID != a.ID {
				all = append(all, o)
			}
		}
		return validateCatalog(all)
	}) {
		return report()
	}
	if os.Geteuid() != 0 {
		fmt.Println("\nO arquivo é válido. Para instalar e testar de verdade, rode no aparelho com sudo:\n  sudo phonelab app-test " + file)
		return report()
	}

	loadConfig(cfgPath)
	initCatalog()
	ok := step("Compatível com este aparelho", func() error {
		if m := incompat(a); m != "" {
			return errors.New(m)
		}
		return nil
	}) && step("Ainda não instalado", func() error {
		if appInstalled(a.ID) {
			return errors.New("o app já está instalado; desinstale pelo painel antes (o teste apaga os dados no fim)")
		}
		return nil
	}) && step("Porta livre", func() error {
		if m := portConflict(a); m != "" {
			return errors.New(m)
		}
		return nil
	})
	if !ok {
		return report()
	}

	j := &Job{echo: true}
	if step("Instalar", func() error { return installApp(j, a) }) {
		step("Serviço "+a.Service+" ativo", func() error {
			return waitFor(30*time.Second, func() error {
				if st := serviceInfo(a.Service).Active; st != "active" {
					return fmt.Errorf("estado: %s (veja journalctl -u %s)", st, a.Service)
				}
				return nil
			})
		})
		step("Porta "+strconv.Itoa(a.Port)+" respondendo", func() error {
			return waitFor(60*time.Second, func() error {
				c, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(a.Port), 2*time.Second)
				if err == nil {
					c.Close()
				}
				return err
			})
		})
		step("Endereço "+siteAddr(a.Host), func() error {
			u, err := url.Parse(siteAddr(a.Host))
			if err != nil {
				return err
			}
			client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			return waitFor(30*time.Second, func() error {
				req, _ := http.NewRequest("GET", "http://127.0.0.1/", nil)
				req.Host = u.Host // pelo Caddy, como um navegador da casa
				resp, err := client.Do(req)
				if err != nil {
					return err
				}
				resp.Body.Close()
				if resp.StatusCode >= 500 {
					return fmt.Errorf("o Caddy respondeu %s", resp.Status)
				}
				return nil
			})
		})
	}
	if *keep {
		fmt.Println("\n-keep: o app continua instalado.")
		return report()
	}
	step("Desinstalar e apagar os dados", func() error {
		uninstallApp(j, a, true)
		if appInstalled(a.ID) {
			return errors.New("o app continua marcado como instalado")
		}
		if serviceInfo(a.Service).Exists {
			return fmt.Errorf("o serviço %s continua existindo", a.Service)
		}
		return nil
	})
	return report()
}
