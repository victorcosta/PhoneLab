package main

// Cadastra no AdGuard os nomes da casa (<domínio> e *.<domínio>) apontando para
// o IP do servidor, e corrige se o IP mudar. Assim ninguém precisa fazer isso à mão.

import (
	"log"
	"strings"
	"time"
)

type rewrite struct {
	Domain string `json:"domain"`
	Answer string `json:"answer"`
}

func ensureRewrites() {
	if mock {
		return
	}
	ip := hostIP(cfg.Interface)
	if ip == "" {
		return
	}
	var list []rewrite
	if err := agDo("GET", "/control/rewrite/list", nil, &list); err != nil {
		log.Printf("reescritas de DNS: %v", err)
		return
	}
	for _, want := range []string{domain(), "*." + domain()} {
		var found *rewrite
		for i := range list {
			if strings.EqualFold(list[i].Domain, want) {
				found = &list[i]
				break
			}
		}
		switch {
		case found == nil:
			if err := agDo("POST", "/control/rewrite/add", rewrite{want, ip}, nil); err != nil {
				log.Printf("não consegui cadastrar %s no AdGuard: %v", want, err)
			} else {
				log.Printf("AdGuard: %s → %s cadastrado", want, ip)
			}
		case found.Answer != ip:
			body := map[string]rewrite{"target": *found, "update": {want, ip}}
			if err := agDo("PUT", "/control/rewrite/update", body, nil); err != nil {
				log.Printf("não consegui atualizar %s no AdGuard: %v", want, err)
			} else {
				log.Printf("AdGuard: %s agora aponta para %s", want, ip)
			}
		}
	}
}

func rewriteKeeper() {
	time.Sleep(15 * time.Second) // dá tempo do AdGuard subir no boot
	for {
		ensureRewrites()
		time.Sleep(30 * time.Minute)
	}
}
