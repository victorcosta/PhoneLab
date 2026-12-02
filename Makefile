VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: dev build release check catalog devices hooks clean

dev:            ## painel com dados simulados em http://localhost:8090
	cd panel && go run . -mock

build:          ## binário para o computador atual
	cd panel && go build -ldflags "$(LDFLAGS)" -o ../dist/phonelab .

release: check  ## pacotes para ARMv7 e ARM64 em dist/
	VERSION=$(VERSION) sh scripts/package.sh

check:          ## formatação, vet, catálogo de apps e sintaxe dos scripts
	cd panel && test -z "$$(gofmt -l .)" && go vet .
	cd panel && go run . catalog check catalog
	cd panel && go run . devices check ../README.md
	sh -n scripts/install.sh scripts/package.sh scripts/check-secrets.sh
	node --check panel/web/app.js
	sh scripts/check-secrets.sh --all

hooks:          ## ativa o bloqueio de segredos antes de cada commit (uma vez por clone)
	git config core.hooksPath scripts/hooks
	@echo "ok: o commit agora passa por scripts/check-secrets.sh"

catalog:        ## valida os apps e gera panel/catalog/index.json (+ .sha256)
	cd panel && go run . catalog index catalog

devices:        ## regenera a tabela de aparelhos do README a partir de panel/devices
	cd panel && go run . devices update ../README.md

clean:
	rm -rf dist
