#!/bin/sh
# Cria marcos, rótulos e issues no GitHub a partir de docs/BACKLOG.md.
# Requer o GitHub CLI autenticado (gh auth login). Pode rodar de novo: pula o que já existe.
# Uso: sh scripts/dev/criar-issues.sh [dono/repositorio]
set -e
REPO="${1:-$(gh repo view --json nameWithOwner -q .nameWithOwner)}"
echo "Repositório: $REPO"

milestone() { gh api "repos/$REPO/milestones" --paginate -q '.[].title' | grep -qxF "$1" || gh api "repos/$REPO/milestones" -f title="$1" -f description="$2" >/dev/null && echo "marco: $1"; }
label() { gh label create "$1" --repo "$REPO" --color "$2" --description "$3" --force >/dev/null && echo "rótulo: $1"; }
issue() { # título marco rótulos corpo
  if gh issue list --repo "$REPO" --state all --search "in:title \"$1\"" --json title -q '.[].title' | grep -qxF "$1"; then echo "já existe: $1"; return; fi
  gh issue create --repo "$REPO" --title "$1" --milestone "$2" --label "$3" --body "$4" >/dev/null && echo "criada: $1"
}

milestone 'Polimento' 'Bugs e ajustes pequenos, contínuo'
milestone 'v0.2 — Fase 2' 'Loja aberta, primeiro acesso e atualizações pelo GitHub'
milestone 'v0.3 — Fase 3' 'Sites, HTTPS, mais apps, aparelhos, idiomas e comunidade'

label 'épico: Polimento e bugs conhecidos' 5b8ff9 'Épico E0'
label 'épico: Catálogo de apps aberto' 5b8ff9 'Épico E1'
label 'épico: Primeiro acesso e núcleo como apps' 5b8ff9 'Épico E2'
label 'épico: Atualizações pelo GitHub' 5b8ff9 'Épico E3'
label 'épico: Qualidade e testes' 5b8ff9 'Épico E4'
label 'épico: Sites com banco de dados' 5b8ff9 'Épico E5'
label 'épico: HTTPS da casa' 5b8ff9 'Épico E6'
label 'épico: Mais apps na loja' 5b8ff9 'Épico E7'
label 'épico: Aparelhos e compatibilidade' 5b8ff9 'Épico E8'
label 'épico: Internacionalização' 5b8ff9 'Épico E9'
label 'épico: Acesso remoto seguro' 5b8ff9 'Épico E10'
label 'épico: Comunidade e divulgação' 5b8ff9 'Épico E11'
label 'prioridade: alta' d73a4a 'Fazer primeiro'
label 'prioridade: média' fbca04 ''
label 'prioridade: baixa' c5def5 ''
label 'tamanho: P' ededed 'Até 1 dia'
label 'tamanho: M' ededed '2–4 dias'
label 'tamanho: G' ededed '1 semana ou mais'

issue '[B1] Instalador: mensagem final quando o roteador já está configurado' 'Polimento' 'épico: Polimento e bugs conhecidos,prioridade: média,tamanho: P,bug' '**Épico:** Polimento e bugs conhecidos (E0)
**Depende de:** —
**Tamanho:** P (até 1 dia)

A mensagem final sempre diz '"'"'depois do passo abaixo'"'"' e lista o passo do roteador. Testar se o domínio já resolve para o IP do servidor (consultando o próprio AdGuard) e adaptar o texto.

### Pronto quando
- [ ] Se `nslookup DOMÍNIO 127.0.0.1` devolve o IP do servidor e o DNS do roteador já aponta para ele, o instalador diz que está tudo pronto
- [ ] Caso contrário mantém as instruções do roteador

_Detalhes em docs/BACKLOG.md#b1_'
issue '[B2] Migração: limpar serviços legados da config' 'Polimento' 'épico: Polimento e bugs conhecidos,prioridade: baixa,tamanho: P,bug' '**Épico:** Polimento e bugs conhecidos (E0)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Config migrada da versão '"'"'painel'"'"' mantém `carga` na lista de serviços (aparece como não instalado).

### Pronto quando
- [ ] Instalador remove `carga` e `painel` da lista `services` ao migrar
- [ ] Instalações já migradas são corrigidas ao rodar o instalador de novo

_Detalhes em docs/BACKLOG.md#b2_'
issue '[B3] Instalador: esconder avisos de redirecionamento do apk' 'Polimento' 'épico: Polimento e bugs conhecidos,prioridade: baixa,tamanho: P,bug' '**Épico:** Polimento e bugs conhecidos (E0)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Linhas `WARNING: Permanently redirected to http://mirror.nura.eco` assustam quem instala.

### Pronto quando
- [ ] Avisos de redirecionamento filtrados; erros reais continuam aparecendo

_Detalhes em docs/BACKLOG.md#b3_'
issue '[B4] Painel: lista de serviços sem itens '"'"'não instalados'"'"' por padrão' 'Polimento' 'épico: Polimento e bugs conhecidos,prioridade: baixa,tamanho: P,bug' '**Épico:** Polimento e bugs conhecidos (E0)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Serviços da lista padrão que não existem no aparelho (ex.: netdata com --no-netdata) aparecem como '"'"'não instalado'"'"'.

### Pronto quando
- [ ] Serviços inexistentes ficam ocultos, com opção '"'"'mostrar todos'"'"'

_Detalhes em docs/BACKLOG.md#b4_'
issue '[T1] Definir o formato do catálogo de apps' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: alta,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Formato JSON por app: id, versão do item, nome, categoria, ícone, descrição, dicas (com {domain}/{topic}), arquiteturas suportadas, RAM estimada, porta, host, portas extras, scripts install/remove/purge, versão mínima do PhoneLab.

### Pronto quando
- [ ] Esquema documentado em `catalog/README.md` (JSON Schema)
- [ ] Exemplo completo de um app

_Detalhes em docs/BACKLOG.md#t1_'
issue '[T2] Mover os 7 apps atuais para catalog/*.json' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: alta,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T1
**Tamanho:** P (até 1 dia)

File Browser, Syncthing, Memos, ntfy, Radicale, Navidrome e Forgejo saem do `catalog` em apps.go.

### Pronto quando
- [ ] Um arquivo por app em `catalog/`
- [ ] Comportamento idêntico ao atual em -mock e no aparelho

_Detalhes em docs/BACKLOG.md#t2_'
issue '[T3] CI: validar e publicar o catálogo' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: alta,tamanho: M' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T1
**Tamanho:** M (2–4 dias)

Workflow valida cada app contra o esquema (portas únicas, ids únicos, campos obrigatórios) e gera `catalog/index.json` com SHA-256, publicado junto com o Release e na branch main.

### Pronto quando
- [ ] PR com app inválido falha no CI
- [ ] `index.json` disponível em URL estável

_Detalhes em docs/BACKLOG.md#t3_'
issue '[T4] Painel: carregar catálogo embutido + catálogo publicado' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: alta,tamanho: M' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T2, T3
**Tamanho:** M (2–4 dias)

O binário embute o catálogo da sua versão (funciona offline). O painel baixa o publicado, verifica o hash, guarda em cache em `/var/lib/phonelab/catalog.json` e usa o mais novo compatível. Botão '"'"'Atualizar catálogo'"'"' na página Apps.

### Pronto quando
- [ ] Sem internet a loja continua funcionando com o embutido
- [ ] Catálogo corrompido ou com hash errado é ignorado com aviso
- [ ] Apps novos aparecem sem atualizar o painel

_Detalhes em docs/BACKLOG.md#t4_'
issue '[T5] Filtrar apps por arquitetura e versão mínima' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: média,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T4
**Tamanho:** P (até 1 dia)

Mostrar só o que roda no aparelho (armv7/arm64) e na versão instalada do PhoneLab.

### Pronto quando
- [ ] Em ARMv7 apps só-arm64 não aparecem (ou aparecem desabilitados com explicação)

_Detalhes em docs/BACKLOG.md#t5_'
issue '[T6] Checar conflito de porta antes de instalar' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: média,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T4
**Tamanho:** P (até 1 dia)

Antes de instalar, verificar se a porta do app já está em uso (`ss -ltn`) ou reservada por outro app.

### Pronto quando
- [ ] Instalação bloqueada com mensagem clara em caso de conflito

_Detalhes em docs/BACKLOG.md#t6_'
issue '[T7] Atualizar o guia '"'"'Adicionar um app'"'"' para o novo formato' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: média,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T2
**Tamanho:** P (até 1 dia)

Reescrever `docs/pt-br/adicionar-app.md` com o formato JSON, validação local e checklist do PR.

### Pronto quando
- [ ] Pessoa sem conhecer Go consegue propor um app só com o guia

_Detalhes em docs/BACKLOG.md#t7_'
issue '[T8] Comando local para testar um app do catálogo' 'v0.2 — Fase 2' 'épico: Catálogo de apps aberto,prioridade: baixa,tamanho: P' '**Épico:** Catálogo de apps aberto (E1)
**Depende de:** T2
**Tamanho:** P (até 1 dia)

`phonelab app-test catalog/x.json` no aparelho: instala, verifica serviço/porta/endereço, desinstala.

### Pronto quando
- [ ] Relatório de sucesso/falha por etapa

_Detalhes em docs/BACKLOG.md#t8_'
issue '[T9] Instalador mínimo' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: alta,tamanho: M' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** —
**Tamanho:** M (2–4 dias)

O instalador passa a preparar só o sistema (DNS, firewall, botão de power), instalar Caddy e o painel. O resto vira app.

### Pronto quando
- [ ] Instalação limpa termina sem perguntas no terminal além do sudo
- [ ] Painel abre em http://IP:8090 no modo de primeiro acesso

_Detalhes em docs/BACKLOG.md#t9_'
issue '[T10] Assistente de primeiro acesso no painel' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: alta,tamanho: M' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** T9
**Tamanho:** M (2–4 dias)

Sem senha configurada, o painel abre um assistente (aceito só da rede local): criar senha, escolher domínio e nome do servidor, escolher o bloqueador de anúncios.

### Pronto quando
- [ ] Nenhuma tela do painel é acessível antes de criar a senha
- [ ] Assistente não pode ser reaberto depois de concluído (só por reset via SSH)

_Detalhes em docs/BACKLOG.md#t10_'
issue '[T11] AdGuard Home como app com configuração automática' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: alta,tamanho: G' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** T10, T4
**Tamanho:** G (1 semana+)

Instalar e configurar o AdGuard sem o assistente web dele, usando a API de instalação (`/control/install/configure`): interface web na 8080, DNS na 53, usuário/senha gerados e guardados na config do painel.

### Pronto quando
- [ ] Usuário nunca vê o assistente do AdGuard
- [ ] Painel já mostra estatísticas logo após instalar
- [ ] Reescritas `DOMÍNIO` e `*.DOMÍNIO` criadas

_Detalhes em docs/BACKLOG.md#t11_'
issue '[T12] Netdata como app' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: média,tamanho: P' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** T4
**Tamanho:** P (até 1 dia)

Netdata sai do instalador e vira app opcional (aviso de consumo de memória).

### Pronto quando
- [ ] Atalho e endereço board.DOMÍNIO só existem com o app instalado

_Detalhes em docs/BACKLOG.md#t12_'
issue '[T13] Passo do roteador no assistente' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: alta,tamanho: M' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** T11
**Tamanho:** M (2–4 dias)

Tela guiada com instruções por fabricante (Deco, TP-Link, operadoras) e um teste ao vivo: o navegador tenta abrir http://DOMÍNIO/… para confirmar que o DNS da rede já aponta para o servidor.

### Pronto quando
- [ ] Indicador verde quando o aparelho que está configurando já usa o servidor como DNS
- [ ] Dicas de DNS privado/Retransmissão Privada/VPN quando o teste falha

_Detalhes em docs/BACKLOG.md#t13_'
issue '[T14] Migração: instalações v0.1 aparecem com AdGuard/Netdata como apps instalados' 'v0.2 — Fase 2' 'épico: Primeiro acesso e núcleo como apps,prioridade: alta,tamanho: P' '**Épico:** Primeiro acesso e núcleo como apps (E2)
**Depende de:** T11, T12
**Tamanho:** P (até 1 dia)

Quem instalou pela v0.1 não pode perder nada nem ver o AdGuard como '"'"'não instalado'"'"'.

### Pronto quando
- [ ] Atualizar de v0.1 para v0.2 mantém tudo funcionando e a loja mostra AdGuard/Netdata como instalados

_Detalhes em docs/BACKLOG.md#t14_'
issue '[T15] Consultar o último Release no GitHub' 'v0.2 — Fase 2' 'épico: Atualizações pelo GitHub,prioridade: alta,tamanho: P' '**Épico:** Atualizações pelo GitHub (E3)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Endpoint que consulta a API de Releases do repositório configurado, compara com a versão atual (semver) e guarda o resultado em cache.

### Pronto quando
- [ ] Funciona sem token (limite da API respeitado com cache de 6 h)
- [ ] Repositório configurável na config (forks)

_Detalhes em docs/BACKLOG.md#t15_'
issue '[T16] Atualizar o painel direto do GitHub' 'v0.2 — Fase 2' 'épico: Atualizações pelo GitHub,prioridade: alta,tamanho: M' '**Épico:** Atualizações pelo GitHub (E3)
**Depende de:** T15
**Tamanho:** M (2–4 dias)

Baixar o pacote da arquitetura certa, conferir com o SHA256SUMS do Release e reaproveitar o fluxo de self-update (teste com -version, backup, troca, reinício).

### Pronto quando
- [ ] Botão '"'"'Atualizar para vX.Y.Z'"'"' em Ajustes
- [ ] Hash errado aborta sem trocar nada
- [ ] Envio manual de arquivo continua disponível

_Detalhes em docs/BACKLOG.md#t16_'
issue '[T17] Aviso de nova versão' 'v0.2 — Fase 2' 'épico: Atualizações pelo GitHub,prioridade: média,tamanho: P' '**Épico:** Atualizações pelo GitHub (E3)
**Depende de:** T15
**Tamanho:** P (até 1 dia)

Badge em Ajustes e no menu quando há versão nova, com o resumo do changelog do Release.

### Pronto quando
- [ ] Aviso some depois de atualizar

_Detalhes em docs/BACKLOG.md#t17_'
issue '[T18] Verificação diária automática' 'v0.2 — Fase 2' 'épico: Atualizações pelo GitHub,prioridade: baixa,tamanho: P' '**Épico:** Atualizações pelo GitHub (E3)
**Depende de:** T15
**Tamanho:** P (até 1 dia)

Checagem diária (desligável) com alerta pelo ntfy quando há atualização.

### Pronto quando
- [ ] Opção em Ajustes, ligada por padrão

_Detalhes em docs/BACKLOG.md#t18_'
issue '[T19] Testes unitários do backend' 'v0.2 — Fase 2' 'épico: Qualidade e testes,prioridade: alta,tamanho: M' '**Épico:** Qualidade e testes (E4)
**Depende de:** —
**Tamanho:** M (2–4 dias)

Cobrir parseSites, caddyAddSite/caddyRemoveHost, isHidden, splitNmcli, customRuleMap, extractPanelBinary/checkELF, histerese do limite de carga.

### Pronto quando
- [ ] `go test ./...` no CI
- [ ] Casos de borda (blocos aninhados no Caddyfile, regras $important, OTG)

_Detalhes em docs/BACKLOG.md#t19_'
issue '[T20] sysfs falso para testar energia e sensores' 'v0.2 — Fase 2' 'épico: Qualidade e testes,prioridade: média,tamanho: M' '**Épico:** Qualidade e testes (E4)
**Depende de:** T19
**Tamanho:** M (2–4 dias)

Permitir apontar a raiz de /sys para uma pasta de teste (`-sysroot`), com perfis de exemplo, para testar limite de carga, tela e temperatura sem aparelho.

### Pronto quando
- [ ] Testes de power.go e battemp.go usando sysfs falso

_Detalhes em docs/BACKLOG.md#t20_'
issue '[T21] shellcheck no CI' 'v0.2 — Fase 2' 'épico: Qualidade e testes,prioridade: média,tamanho: P' '**Épico:** Qualidade e testes (E4)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Rodar shellcheck no install.sh, package.sh e nos scripts do catálogo.

### Pronto quando
- [ ] CI falha com erro de shellcheck

_Detalhes em docs/BACKLOG.md#t21_'
issue '[T22] Teste do instalador num container Alpine' 'v0.2 — Fase 2' 'épico: Qualidade e testes,prioridade: baixa,tamanho: G' '**Épico:** Qualidade e testes (E4)
**Depende de:** T9
**Tamanho:** G (1 semana+)

Executar o instalador num container Alpine (com systemd simulado ou partes isoladas) para pegar regressões básicas.

### Pronto quando
- [ ] Etapas de preparação do sistema testadas no CI

_Detalhes em docs/BACKLOG.md#t22_'
issue '[T23] Screenshots automáticos no CI' 'v0.2 — Fase 2' 'épico: Qualidade e testes,prioridade: baixa,tamanho: P' '**Épico:** Qualidade e testes (E4)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Gerar as imagens do README em modo -mock a cada release.

### Pronto quando
- [ ] `assets/` atualizado automaticamente no Release

_Detalhes em docs/BACKLOG.md#t23_'
issue '[T24] Sites estáticos pelo painel' 'v0.3 — Fase 3' 'épico: Sites com banco de dados,prioridade: média,tamanho: M' '**Épico:** Sites com banco de dados (E5)
**Depende de:** T4
**Tamanho:** M (2–4 dias)

Página '"'"'Sites'"'"': criar site com nome → pasta em /srv/sites/NOME e endereço NOME.DOMÍNIO servido pelo Caddy (file_server).

### Pronto quando
- [ ] Criar e remover site pelo painel
- [ ] Página padrão de boas-vindas

_Detalhes em docs/BACKLOG.md#t24_'
issue '[T25] PHP + SQLite por site' 'v0.3 — Fase 3' 'épico: Sites com banco de dados,prioridade: média,tamanho: G' '**Épico:** Sites com banco de dados (E5)
**Depende de:** T24
**Tamanho:** G (1 semana+)

Opção '"'"'PHP'"'"' no site: php-fpm com pool por site, `php_fastcgi` no Caddy, extensão pdo_sqlite, limites de memória.

### Pronto quando
- [ ] phpinfo() e um exemplo com SQLite funcionando
- [ ] Um site PHP com problema não derruba os outros

_Detalhes em docs/BACKLOG.md#t25_'
issue '[T26] Enviar arquivos dos sites' 'v0.3 — Fase 3' 'épico: Sites com banco de dados,prioridade: média,tamanho: M' '**Épico:** Sites com banco de dados (E5)
**Depende de:** T24
**Tamanho:** M (2–4 dias)

Integração com o File Browser (pasta do site) e instruções de SFTP.

### Pronto quando
- [ ] Atalho '"'"'Editar arquivos'"'"' em cada site

_Detalhes em docs/BACKLOG.md#t26_'
issue '[T27] MariaDB opcional' 'v0.3 — Fase 3' 'épico: Sites com banco de dados,prioridade: baixa,tamanho: M' '**Épico:** Sites com banco de dados (E5)
**Depende de:** T25
**Tamanho:** M (2–4 dias)

App MariaDB com criação de banco/usuário por site, avisando o consumo de memória.

### Pronto quando
- [ ] Credenciais do banco no botão Acesso do site

_Detalhes em docs/BACKLOG.md#t27_'
issue '[T28] HTTPS com certificado da casa' 'v0.3 — Fase 3' 'épico: HTTPS da casa,prioridade: média,tamanho: M' '**Épico:** HTTPS da casa (E6)
**Depende de:** —
**Tamanho:** M (2–4 dias)

Caddy `tls internal` para DOMÍNIO e *.DOMÍNIO, com opção de manter HTTP. Download do certificado raiz pelo painel.

### Pronto quando
- [ ] https://DOMÍNIO funciona após instalar o certificado
- [ ] Links do painel usam https quando ativo

_Detalhes em docs/BACKLOG.md#t28_'
issue '[T29] Guia de instalação do certificado' 'v0.3 — Fase 3' 'épico: HTTPS da casa,prioridade: média,tamanho: P' '**Épico:** HTTPS da casa (E6)
**Depende de:** T28
**Tamanho:** P (até 1 dia)

Passo a passo para iPhone (perfil + confiança total), Android, Mac e Windows.

### Pronto quando
- [ ] Capítulo novo no guia

_Detalhes em docs/BACKLOG.md#t29_'
issue '[T30] PWA completo no Android e ntfy no iPhone via HTTPS' 'v0.3 — Fase 3' 'épico: HTTPS da casa,prioridade: baixa,tamanho: P' '**Épico:** HTTPS da casa (E6)
**Depende de:** T28
**Tamanho:** P (até 1 dia)

Com HTTPS, validar instalação como app no Chrome e o ntfy no iPhone.

### Pronto quando
- [ ] Testado nos dois sistemas

_Detalhes em docs/BACKLOG.md#t30_'
issue '[T31] Vaultwarden na loja' 'v0.3 — Fase 3' 'épico: HTTPS da casa,prioridade: média,tamanho: M' '**Épico:** HTTPS da casa (E6)
**Depende de:** T28, T4
**Tamanho:** M (2–4 dias)

Gerenciador de senhas compatível com Bitwarden (exige HTTPS).

### Pronto quando
- [ ] App Bitwarden do iPhone conecta no servidor da casa

_Detalhes em docs/BACKLOG.md#t31_'
issue '[T32] Apps PHP: FreshRSS, Shaarli, DokuWiki, PrivateBin' 'v0.3 — Fase 3' 'épico: Mais apps na loja,prioridade: média,tamanho: M' '**Épico:** Mais apps na loja (E7)
**Depende de:** T25
**Tamanho:** M (2–4 dias)

Entrar na loja reaproveitando a infraestrutura de sites PHP.

### Pronto quando
- [ ] Os 4 apps instalam e desinstalam limpo em ARMv7

_Detalhes em docs/BACKLOG.md#t32_'
issue '[T33] Apps leves: Flatnotes, Vikunja, LibreSpeed, Gatus' 'v0.3 — Fase 3' 'épico: Mais apps na loja,prioridade: baixa,tamanho: M' '**Épico:** Mais apps na loja (E7)
**Depende de:** T4
**Tamanho:** M (2–4 dias)

Avaliar disponibilidade ARMv7/ARM64 de cada um e adicionar os viáveis.

### Pronto quando
- [ ] Pelo menos 2 adicionados ou documentado por que não

_Detalhes em docs/BACKLOG.md#t33_'
issue '[T34] Página de compatibilidade gerada dos perfis' 'v0.3 — Fase 3' 'épico: Aparelhos e compatibilidade,prioridade: média,tamanho: P' '**Épico:** Aparelhos e compatibilidade (E8)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Tabela de aparelhos no README/site gerada a partir de panel/devices/*.json + relatos.

### Pronto quando
- [ ] Tabela atualizada automaticamente no CI

_Detalhes em docs/BACKLOG.md#t34_'
issue '[T35] Diagnóstico do aparelho no painel' 'v0.3 — Fase 3' 'épico: Aparelhos e compatibilidade,prioridade: alta,tamanho: M' '**Épico:** Aparelhos e compatibilidade (E8)
**Depende de:** —
**Tamanho:** M (2–4 dias)

Botão em Ajustes que coleta compatible, power_supply, IIO, thermal e backlight e gera o texto pronto para a issue '"'"'Relato de aparelho'"'"' (com rascunho de perfil).

### Pronto quando
- [ ] Um clique gera o relato copiável
- [ ] Rascunho de perfil preenchido quando possível

_Detalhes em docs/BACKLOG.md#t35_'
issue '[T36] Perfis de aparelhos populares' 'v0.3 — Fase 3' 'épico: Aparelhos e compatibilidade,prioridade: média,tamanho: G' '**Épico:** Aparelhos e compatibilidade (E8)
**Depende de:** T35
**Tamanho:** G (1 semana+)

Com ajuda da comunidade, perfis para 2–3 aparelhos comuns (ex.: OnePlus 6, Xiaomi Redmi 2, Samsung Galaxy A5 2015).

### Pronto quando
- [ ] Perfis testados por quem tem o aparelho

_Detalhes em docs/BACKLOG.md#t36_'
issue '[T37] Saúde da bateria onde o kernel permitir' 'v0.3 — Fase 3' 'épico: Aparelhos e compatibilidade,prioridade: baixa,tamanho: P' '**Épico:** Aparelhos e compatibilidade (E8)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Campo opcional no perfil para charge_full/charge_full_design/cycle_count; mostrar só quando confiável.

### Pronto quando
- [ ] Nunca mostrar número estimado sem base

_Detalhes em docs/BACKLOG.md#t37_'
issue '[T38] Extrair textos da interface' 'v0.3 — Fase 3' 'épico: Internacionalização,prioridade: média,tamanho: G' '**Épico:** Internacionalização (E9)
**Depende de:** —
**Tamanho:** G (1 semana+)

Mover os textos de app.js e das mensagens do backend para arquivos de idioma (pt-BR como base).

### Pronto quando
- [ ] Nenhum texto voltado ao usuário fixo no código

_Detalhes em docs/BACKLOG.md#t38_'
issue '[T39] Interface em inglês' 'v0.3 — Fase 3' 'épico: Internacionalização,prioridade: média,tamanho: M' '**Épico:** Internacionalização (E9)
**Depende de:** T38
**Tamanho:** M (2–4 dias)

Tradução e seletor de idioma em Ajustes (padrão: idioma do navegador).

### Pronto quando
- [ ] Interface completa em inglês

_Detalhes em docs/BACKLOG.md#t39_'
issue '[T40] Guia em inglês' 'v0.3 — Fase 3' 'épico: Internacionalização,prioridade: média,tamanho: G' '**Épico:** Internacionalização (E9)
**Depende de:** —
**Tamanho:** G (1 semana+)

Traduzir docs/pt-br para docs/en mantendo a mesma estrutura.

### Pronto quando
- [ ] 9 capítulos + extras em inglês

_Detalhes em docs/BACKLOG.md#t40_'
issue '[T41] WireGuard para acessar de fora' 'v0.3 — Fase 3' 'épico: Acesso remoto seguro,prioridade: média,tamanho: M' '**Épico:** Acesso remoto seguro (E10)
**Depende de:** T4
**Tamanho:** M (2–4 dias)

App WireGuard: gera configuração e QR code para o celular, com guia de redirecionamento de porta UDP (única exceção segura).

### Pronto quando
- [ ] Celular no 4G/5G acessa o painel e usa o DNS da casa

_Detalhes em docs/BACKLOG.md#t41_'
issue '[T42] Site de documentação (GitHub Pages)' 'v0.3 — Fase 3' 'épico: Comunidade e divulgação,prioridade: média,tamanho: M' '**Épico:** Comunidade e divulgação (E11)
**Depende de:** —
**Tamanho:** M (2–4 dias)

Publicar docs/ como site com busca.

### Pronto quando
- [ ] Site no ar com domínio do GitHub Pages

_Detalhes em docs/BACKLOG.md#t42_'
issue '[T43] Posts de lançamento' 'v0.3 — Fase 3' 'épico: Comunidade e divulgação,prioridade: alta,tamanho: P' '**Épico:** Comunidade e divulgação (E11)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Textos para r/homelab, r/selfhosted, fórum postmarketOS/Nura e comunidades brasileiras de Linux.

### Pronto quando
- [ ] Posts revisados e publicados

_Detalhes em docs/BACKLOG.md#t43_'
issue '[T44] Vídeo/GIF da instalação e do painel' 'v0.3 — Fase 3' 'épico: Comunidade e divulgação,prioridade: média,tamanho: P' '**Épico:** Comunidade e divulgação (E11)
**Depende de:** —
**Tamanho:** P (até 1 dia)

Vídeo curto do celular ao painel funcionando, para o README e posts.

### Pronto quando
- [ ] Vídeo no README

_Detalhes em docs/BACKLOG.md#t44_'
echo "Pronto."
