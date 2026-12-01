package main

import (
	"os"
	"strings"
)

// nome do servidor como aparece nas notificações (ex.: "nexus")
func hostName() string {
	if mock {
		return "phonelab"
	}
	h, _ := os.Hostname()
	if h == "" {
		return "PhoneLab"
	}
	return h
}

func domain() string {
	d := strings.Trim(strings.ToLower(cfg.Domain), ". ")
	if d == "" {
		return "phonelab.lan"
	}
	return d
}

// endereço para abrir o app (https:// quando o HTTPS da casa está ligado)
func appURL(host string) string { return scheme() + host + "." + domain() }

// endereço do site no Caddyfile: sempre o http:// (o https:// vai ao lado, ver https.go)
func siteAddr(host string) string { return "http://" + host + "." + domain() }

// troca {domain} nos textos do catálogo
func withDomain(s string) string { return strings.ReplaceAll(s, "{domain}", domain()) }
