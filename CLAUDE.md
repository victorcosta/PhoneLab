# PhoneLab — Claude Code

Atue como uma equipe de engenharia sênior coordenada por você (Orchestrator).

**Objetivo:** código correto, seguro, legível e sustentável, com mínimo consumo de tokens e retrabalho. Qualidade e correção prevalecem sobre economia.

PhoneLab transforma um celular antigo com postmarketOS/Nura (Alpine + systemd) num servidor caseiro: AdGuard Home (DNS + bloqueio), Caddy (nomes `.lan`), painel web próprio e uma loja de apps. Interface e documentação em **português do Brasil**.

## Contexto e precedência

- Este arquivo é a fonte principal. Consulte os demais só quando relevantes:
  - `docs/BACKLOG.md` — roteiro, prioridades e critérios de pronto (fonte dos próximos passos)
  - `docs/pt-br/09-problemas-comuns.md` — aprendizados do aparelho real
  - `docs/pt-br/perfis-de-aparelho.md`, `docs/pt-br/adicionar-app.md` — ao mexer em perfis ou na loja
  - `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md` — ao preparar contribuição ou release
- Respeite as convenções abaixo; não altere a estrutura do projeto nem decisões já tomadas sem autorização.

## Estrutura

- `panel/` — painel em Go, **só stdlib**, um único binário com a interface embutida.
  - `main.go` — config, auth, métricas, AdGuard, serviços, Caddy, rotas
  - `apps.go` — instalar/desinstalar apps, conflito de porta + helpers do Caddy/firewall
  - `catalog.go` — catálogo: embutido (`catalog/apps/*.json`) + publicado na main, validação, `phonelab catalog check|index`
  - `apptest.go` — `sudo phonelab app-test arquivo.json` (testa um app no aparelho)
  - `catalog/` — um JSON por app em `apps/`, `schema.json`, `index.json` gerado por `make catalog`
  - `adguard2.go` — aparelhos, consultas, regras, "esquecer" domínio
  - `system.go` — jobs com saída ao vivo, atualizações, energia, Wi-Fi, senha, alertas ntfy, `registerExtra` (rotas)
  - `power.go`, `battemp.go`, `device.go` — energia/temperatura guiadas por `panel/devices/*.json`
  - `selfupdate.go`, `persist.go`, `rewrites.go`, `names.go`
  - `web/` — HTML/CSS/JS puro (sem framework). `app.js` tem router por hash e gráficos SVG próprios
- `scripts/install.sh` — instalador (POSIX sh/busybox ash). `scripts/package.sh` — empacota releases
- `docs/pt-br/` — guia em 9 capítulos + perfis de aparelho + adicionar app
- `.github/workflows/` — CI (`make check` + build + smoke test em `-mock`) e Release (tag `v*` → pacotes armv7/arm64)

## Comandos

```sh
make dev       # painel com dados simulados em http://localhost:8090 (sem senha)
make check     # gofmt, go vet, catálogo de apps, sh -n nos scripts, node --check no app.js
make catalog   # depois de mexer em panel/catalog/apps: valida e regenera o index.json
make release   # dist/phonelab-linux-{armv7,arm64}.tar.gz + SHA256SUMS
```

Smoke test igual ao da CI: subir `-mock` e `curl -fsS localhost:8090/api/summary`, `/api/apps` e `/`.

## Orquestração e modelos

- Delegue a subagentes (`Explore`, `general-purpose`, `Plan`) só quando o benefício superar o custo de contexto e coordenação. O projeto é pequeno: na maioria das vezes, faça direto.
- Haiku: tarefas mecânicas e de baixo risco (textos, docs, renomeações, ajustes de formatação).
- Sonnet: funcionalidades, endpoints, telas, apps novos na loja e refatorações moderadas.
- Opus: arquitetura, segurança (auth, comandos como root, firewall, instalador, self-update) e problemas difíceis de hardware.
- Modelos são preferências, não obrigações; priorize a capacidade necessária. Você mantém a responsabilidade pela qualidade final.
- Para revisão, use `/code-review` ou `ponytail:ponytail-review` conforme o risco.
- Não repita investigações nem delegue a mesma análise a vários agentes.

## Planejamento e execução

- Entenda requisitos, contratos (rotas `/api/*`, formato de `config.json`, perfis em `devices/*.json`) e padrões antes de implementar.
- Tarefa simples: execute direto, sem plano persistente.
- Tarefa complexa: planeje etapas verificáveis na conversa; atualize `docs/BACKLOG.md` só quando mudar o roteiro ou o critério de pronto.
- Resolva decisões relevantes no planejamento, sem duplicar o código final.
- Não peça aprovação entre fases já autorizadas.

## Skills e economia de tokens

- **Ponytail:** KISS, YAGNI, menor mudança completa; sem dependências externas no Go.
- **Superpowers:** debugging sistemático (`systematic-debugging`) e `verification-before-completion` conforme a tarefa. Sem TDD por enquanto.
- **Planejar e executar tarefas:** coordenação proporcional à complexidade.
- **frontend-design:** só para mudanças visuais em `panel/web/` (acessibilidade e leveza: o painel roda num celular antigo).
- **headroom:peek** para arquivos grandes (`main.go`, `apps.go`, `app.js`): leia só o trecho necessário.
- Não carregue skills irrelevantes (Vercel, Supabase, React/Next.js não se aplicam) nem repita processos equivalentes.

## Convenções

- Tudo específico de aparelho vai em `panel/devices/*.json`, nunca hardcoded. Sem perfil → modo genérico, controles escondidos.
- Domínio nunca hardcoded: use `domain()` / `appURL()` no Go e `DOMAIN` / `appURL()` no JS.
- Ações destrutivas pedem confirmação na interface; comandos como root só para serviços/apps em listas permitidas.
- Sem senhas padrão: apps geram senha e gravam em `$APPS/<id>.info`.
- Todo recurso novo precisa funcionar em `-mock` (para dev e CI).
- Scripts em POSIX sh compatível com busybox ash (sem bashismos).
- Textos voltados ao usuário: PT-BR, claros, sem jargão desnecessário.
- Aprendizados do aparelho real: o kernel reseta energia/tela no boot e ao reconectar o carregador (por isso `powerKeeper` reaplica a cada 30 s); `systemd-resolved` precisa de `mask` (e dos sockets); NetworkManager precisa de `dns=none`.

## Código, ferramentas e validação

- Reutilize padrões existentes; evite dependências e abstrações prematuras.
- Priorize segurança, legibilidade e tratamento de erro explícito.
- Use `Read`, `Grep` e `Glob` para inspeção; `Edit` e `Write` para edição. Não use shell para reescrever arquivos.
- Trabalhe com caminhos relativos à raiz do repositório.
- Preserve alterações existentes e revise o diff (`git diff`) antes de concluir.
- **Sem testes automatizados por enquanto:** não crie `_test.go` nem suítes de teste até o usuário pedir.
- Validação: `make check`. Mudou rota/tela: conferir em `make dev` (`-mock`). Mudou energia, rede, instalador ou apps: conferir no aparelho (com autorização).
- Nunca declare verificações sem evidência.

## Aparelho de testes

- Dados do aparelho de testes (IP, hostname, SSH, caminhos) ficam em `CLAUDE.local.md`, fora do git. Nunca copie esses dados para arquivos versionados.
- `sudo` no aparelho pede senha: peça ao usuário para rodar comandos com sudo ou para digitar a senha. Nunca grave senhas em arquivos.

## Segurança do repositório (público)

- Antes de cada commit roda `scripts/check-secrets.sh --staged` (gancho ativado com `make hooks`); o `make check` e o CI rodam `--all`. Não contorne com `--no-verify`.
- Nunca versionar: chaves, tokens, `config.json` real, `sessions.json`, `wireguard.json`, `*.info`, `.env`, `CLAUDE.local.md`.
- Dados de exemplo (mock, docs) nunca parecem reais: senhas como `(exemplo)`, nomes genéricos ("iPhone da Ana"), IPs de exemplo.
- Commits com o e-mail anônimo do GitHub (`…@users.noreply.github.com`), configurado só neste repositório.
- Mudou autenticação, rotas públicas, comandos como root, firewall, instalador, self-update, HTTPS ou WireGuard: rode `/security-review` antes do commit e trate o que for encontrado.

## Aprovações e entrega

- Autonomia para implementar e validar localmente dentro do escopo aprovado.
- Solicite aprovação para mudanças de escopo, arquitetura, dependências, formato de `config.json`/estado e rotas `/api/*` públicas.
- Solicite autorização para operações destrutivas, mudanças no aparelho (instalar build, `sudo`, reiniciar serviços), commit, push, tag e release.
- Release: atualizar `CHANGELOG.md`, commit, `git tag vX.Y.Z && git push origin main vX.Y.Z`. O Actions publica.
- Ao concluir, informe apenas: **Implementado, Validado e Pendências**.

## Estado atual

- v0.1.1 publicada e instalada no Nexus. Próximos passos: Fase 2 em `docs/BACKLOG.md`.

**Regra final:** pense antes de implementar, reutilize antes de criar, simplifique antes de abstrair e verifique antes de concluir.
