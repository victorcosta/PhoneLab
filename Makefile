VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: dev build release check clean

dev:            ## painel com dados simulados em http://localhost:8090
	cd panel && go run . -mock

build:          ## binário para o computador atual
	cd panel && go build -ldflags "$(LDFLAGS)" -o ../dist/phonelab .

release: check  ## pacotes para ARMv7 e ARM64 em dist/
	VERSION=$(VERSION) sh scripts/package.sh

check:          ## formatação, vet e sintaxe dos scripts
	cd panel && test -z "$$(gofmt -l .)" && go vet .
	sh -n scripts/install.sh scripts/package.sh
	node --check panel/web/app.js

clean:
	rm -rf dist
