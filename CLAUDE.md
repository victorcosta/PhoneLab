# PhoneLab — contexto para o Claude Code

PhoneLab transforma um celular antigo com postmarketOS/Nura (Alpine + systemd) num servidor caseiro: AdGuard Home (DNS + bloqueio), Caddy (nomes `.lan`), painel web próprio e uma loja de apps. Interface e documentação em **português do Brasil**.

## Estrutura

- `panel/` — painel em Go, **sem dependências externas** (só stdlib), um único binário com a interface embutida.
  - `main.go` — config, auth, métricas, AdGuard, serviços, Caddy, rotas
  - `apps.go` — catálogo da loja (scripts de instalação em sh) + helpers do Caddy/firewall
  - `adguard2.go` — aparelhos, consultas, regras, "esquecer" domínio
  - `system.go` — jobs com saída ao vivo, atualizações, energia, Wi-Fi, senha, alertas ntfy, `registerExtra` (rotas)
  - `power.go`, `battemp.go`, `device.go` — energia/temperatura guiadas pelos perfis em `panel/devices/*.json`
  - `selfupdate.go`, `persist.go`, `rewrites.go`, `names.go`
  - `web/` — HTML/CSS/JS puro (sem framework). `app.js` tem router por hash e gráficos SVG próprios
- `scripts/install.sh` — instalador (POSIX sh/busybox ash). `scripts/package.sh` — empacota releases
- `docs/pt-br/` — guia em 9 capítulos + perfis de aparelho + adicionar app
- `.github/workflows/` — CI (`make check` + build + smoke test em modo mock) e Release (tag `v*` → pacotes armv7/arm64)

## Comandos

```sh
make dev       # painel com dados simulados em http://localhost:8090 (sem senha)
make check     # gofmt, go vet, sh -n nos scripts, node --check no app.js
make release   # dist/phonelab-linux-{armv7,arm64}.tar.gz + SHA256SUMS
```

Release: atualizar `CHANGELOG.md`, commit, `git tag vX.Y.Z && git push origin main vX.Y.Z`. O Actions publica.

## Aparelho de testes (rede local)

- Nexus 5 (`lg-hammerhead`, ARMv7, 2 GB), hostname `nexus`, IP `192.168.68.71`, domínio `nexus.lan`.
- `ssh user@192.168.68.71` (entra por chave). **`sudo` pede senha: peça ao usuário para rodar comandos com sudo ou para digitar a senha — nunca grave senhas em arquivos.**
- Painel: `http://192.168.68.71:8090`. Serviço: `phonelab` (`journalctl -u phonelab -n 50`).
- Config `/etc/phonelab/config.json` (0600), estado `/var/lib/phonelab`, binário `/usr/local/bin/phonelab`.
- Para testar uma build no aparelho: `make release`, `scp dist/phonelab-linux-armv7.tar.gz user@192.168.68.71:` e no aparelho `tar xzf … && cd phonelab-linux-armv7 && sudo sh install.sh` (ou enviar pela página Ajustes → Atualizar o painel).
- O Mac do usuário usa VPN (Pritunl) que impõe DNS; `nexus.lan` resolve via `/etc/resolver/lan`.

## Convenções

- Tudo específico de aparelho vai em `panel/devices/*.json`, nunca hardcoded. Sem perfil → modo genérico, controles escondidos.
- Domínio nunca hardcoded: use `domain()` / `appURL()` no Go e `DOMAIN` / `appURL()` no JS.
- Ações destrutivas pedem confirmação na interface; comandos como root só para serviços/apps em listas permitidas.
- Sem senhas padrão: apps geram senha e gravam em `$APPS/<id>.info`.
- Todo recurso novo precisa funcionar em `-mock` (para dev e CI).
- Textos voltados ao usuário: PT-BR, claros, sem jargão desnecessário.
- Aprendizados do aparelho real (ver `docs/pt-br/09-problemas-comuns.md`): o kernel reseta energia/tela no boot e ao reconectar o carregador (por isso `powerKeeper` reaplica a cada 30 s); `systemd-resolved` precisa de `mask` (e dos sockets); NetworkManager precisa de `dns=none`.

## Estado atual

- v0.1.1 publicada e instalada no Nexus (migração da versão de testes "painel" funcionou; download via Releases testado).

## Próximos passos (Fase 2 do roteiro)

1. Catálogo de apps em arquivos (`catalog/*.yaml` ou JSON) baixado do GitHub, em vez do `catalog` em `apps.go`.
2. AdGuard e Netdata como apps da loja + assistente de primeiro acesso no próprio painel (senha, DNS, roteador).
3. Atualização do painel direto dos Releases (botão "verificar atualização"), mantendo o envio manual.
4. Sites com banco de dados (PHP + SQLite) pelo painel.
5. HTTPS com certificado da casa (Caddy `tls internal`) — necessário para Vaultwarden e PWA completo no Android.
