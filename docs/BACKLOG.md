# Backlog do PhoneLab

Lista de tarefas das próximas fases. Cada item tem prioridade, tamanho estimado, dependências e critério de pronto.
As issues no GitHub são criadas a partir deste arquivo com `scripts/dev/criar-issues.sh`.

**Prioridade:** Alta / Média / Baixa · **Tamanho:** P = até 1 dia, M = 2–4 dias, G = 1 semana ou mais

## Resumo

| Fase | Épicos | Tarefas |
|---|---|---|
| Contínuo — polimento | Polimento e bugs conhecidos | 4 |
| Fase 2 — loja aberta e primeiro acesso (v0.2) | Catálogo de apps aberto, Primeiro acesso e núcleo como apps, Atualizações pelo GitHub, Qualidade e testes | 23 |
| Fase 3 — recursos avançados e comunidade (v0.3+) | Sites com banco de dados, HTTPS da casa, Mais apps na loja, Aparelhos e compatibilidade, Internacionalização, Acesso remoto seguro, Comunidade e divulgação | 21 |

## Ordem sugerida

1. **Base da v0.2:** T1 → T2 → T3 → T4 (catálogo) em paralelo com T15 → T16 (atualizações) e T19 (testes).
2. **Primeiro acesso:** T9 → T10 → T11 → T13 → T14.
3. **Lançamento da v0.2:** T43, T44 e os bugs B1–B4.
4. **v0.3:** T35 (diagnóstico) cedo, para trazer aparelhos da comunidade; depois E6 (HTTPS) e E5 (sites).

## Contínuo — polimento

### E0 · Polimento e bugs conhecidos

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| B1 | ✅ [Instalador: mensagem final quando o roteador já está configurado](#b1) | Média | P | — |
| B2 | ✅ [Migração: limpar serviços legados da config](#b2) | Baixa | P | — |
| B3 | ✅ [Instalador: esconder avisos de redirecionamento do apk](#b3) | Baixa | P | — |
| B4 | ✅ [Painel: lista de serviços sem itens 'não instalados' por padrão](#b4) | Baixa | P | — |

## Fase 2 — loja aberta e primeiro acesso (v0.2)

### E1 · Catálogo de apps aberto

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T1 | ✅ [Definir o formato do catálogo de apps](#t1) | Alta | P | — |
| T2 | ✅ [Mover os 7 apps atuais para catalog/*.json](#t2) | Alta | P | T1 |
| T3 | ✅ [CI: validar e publicar o catálogo](#t3) | Alta | M | T1 |
| T4 | ✅ [Painel: carregar catálogo embutido + catálogo publicado](#t4) | Alta | M | T2, T3 |
| T5 | ✅ [Filtrar apps por arquitetura e versão mínima](#t5) | Média | P | T4 |
| T6 | ✅ [Checar conflito de porta antes de instalar](#t6) | Média | P | T4 |
| T7 | ✅ [Atualizar o guia 'Adicionar um app' para o novo formato](#t7) | Média | P | T2 |
| T8 | ✅ [Comando local para testar um app do catálogo](#t8) | Baixa | P | T2 |

### E2 · Primeiro acesso e núcleo como apps

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T9 | [Instalador mínimo](#t9) | Alta | M | — |
| T10 | ✅ [Assistente de primeiro acesso no painel](#t10) | Alta | M | T9 |
| T11 | ✅ [AdGuard Home como app com configuração automática](#t11) | Alta | G | T10, T4 |
| T12 | ✅ [Netdata como app](#t12) | Média | P | T4 |
| T13 | ✅ [Passo do roteador no assistente](#t13) | Alta | M | T11 |
| T14 | ✅ [Migração: instalações v0.1 aparecem com AdGuard/Netdata como apps instalados](#t14) | Alta | P | T11, T12 |

### E3 · Atualizações pelo GitHub

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T15 | ✅ [Consultar o último Release no GitHub](#t15) | Alta | P | — |
| T16 | ✅ [Atualizar o painel direto do GitHub](#t16) | Alta | M | T15 |
| T17 | ✅ [Aviso de nova versão](#t17) | Média | P | T15 |
| T18 | ✅ [Verificação diária automática](#t18) | Baixa | P | T15 |

### E4 · Qualidade e testes

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T19 | [Testes unitários do backend](#t19) | Alta | M | — |
| T20 | [sysfs falso para testar energia e sensores](#t20) | Média | M | T19 |
| T21 | [shellcheck no CI](#t21) | Média | P | — |
| T22 | [Teste do instalador num container Alpine](#t22) | Baixa | G | T9 |
| T23 | [Screenshots automáticos no CI](#t23) | Baixa | P | — |

## Fase 3 — recursos avançados e comunidade (v0.3+)

### E5 · Sites com banco de dados

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T24 | [Sites estáticos pelo painel](#t24) | Média | M | T4 |
| T25 | [PHP + SQLite por site](#t25) | Média | G | T24 |
| T26 | [Enviar arquivos dos sites](#t26) | Média | M | T24 |
| T27 | [MariaDB opcional](#t27) | Baixa | M | T25 |

### E6 · HTTPS da casa

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T28 | [HTTPS com certificado da casa](#t28) | Média | M | — |
| T29 | ✅ [Guia de instalação do certificado](#t29) | Média | P | T28 |
| T30 | [PWA completo no Android e ntfy no iPhone via HTTPS](#t30) | Baixa | P | T28 |
| T31 | [Vaultwarden na loja](#t31) | Média | M | T28, T4 |

### E7 · Mais apps na loja

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T32 | [Apps PHP: FreshRSS, Shaarli, DokuWiki, PrivateBin](#t32) | Média | M | T25 |
| T33 | [Apps leves: Flatnotes, Vikunja, LibreSpeed, Gatus](#t33) | Baixa | M | T4 |

### E8 · Aparelhos e compatibilidade

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T34 | ✅ [Página de compatibilidade gerada dos perfis](#t34) | Média | P | — |
| T35 | ✅ [Diagnóstico do aparelho no painel](#t35) | Alta | M | — |
| T36 | [Perfis de aparelhos populares](#t36) | Média | G | T35 |
| T37 | ✅ [Saúde da bateria onde o kernel permitir](#t37) | Baixa | P | — |

### E9 · Internacionalização

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T38 | ✅ [Extrair textos da interface](#t38) | Média | G | — |
| T39 | ✅ [Interface em inglês](#t39) | Média | M | T38 |
| T40 | ✅ [Guia em inglês](#t40) | Média | G | — |

### E10 · Acesso remoto seguro

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T41 | [WireGuard para acessar de fora](#t41) | Média | M | T4 |

### E11 · Comunidade e divulgação

| ID | Tarefa | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| T42 | ✅ [Site de documentação (GitHub Pages)](#t42) | Média | M | — |
| T43 | [Posts de lançamento](#t43) | Alta | P | — |
| T44 | [Vídeo/GIF da instalação e do painel](#t44) | Média | P | — |

## Detalhamento

### B1
✅ **Instalador: mensagem final quando o roteador já está configurado** · Polimento e bugs conhecidos · Contínuo — polimento

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: —

A mensagem final sempre diz 'depois do passo abaixo' e lista o passo do roteador. Testar se o domínio já resolve para o IP do servidor (consultando o próprio AdGuard) e adaptar o texto.

Pronto quando:
- [x] Se `nslookup DOMÍNIO 127.0.0.1` devolve o IP do servidor e o DNS do roteador já aponta para ele, o instalador diz que está tudo pronto
- [x] Caso contrário mantém as instruções do roteador

### B2
✅ **Migração: limpar serviços legados da config** · Polimento e bugs conhecidos · Contínuo — polimento

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: —

Config migrada da versão 'painel' mantém `carga` na lista de serviços (aparece como não instalado).

Pronto quando:
- [x] Instalador remove `carga` e `painel` da lista `services` ao migrar
- [x] Instalações já migradas são corrigidas ao rodar o instalador de novo

### B3
✅ **Instalador: esconder avisos de redirecionamento do apk** · Polimento e bugs conhecidos · Contínuo — polimento

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: —

Linhas `WARNING: Permanently redirected to http://mirror.nura.eco` assustam quem instala.

Pronto quando:
- [x] Avisos de redirecionamento filtrados; erros reais continuam aparecendo

### B4
✅ **Painel: lista de serviços sem itens 'não instalados' por padrão** · Polimento e bugs conhecidos · Contínuo — polimento

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: —

Serviços da lista padrão que não existem no aparelho (ex.: netdata com --no-netdata) aparecem como 'não instalado'.

Pronto quando:
- [x] Serviços inexistentes ficam ocultos, com opção 'mostrar todos'

### T1
✅ **Definir o formato do catálogo de apps** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: P (até 1 dia) · Depende de: —

Formato JSON por app: id, versão do item, nome, categoria, ícone, descrição, dicas (com {domain}/{topic}), arquiteturas suportadas, RAM estimada, porta, host, portas extras, scripts install/remove/purge, versão mínima do PhoneLab.

Pronto quando:
- [x] Esquema documentado em `catalog/README.md` (JSON Schema)
- [x] Exemplo completo de um app

### T2
✅ **Mover os 7 apps atuais para catalog/*.json** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: P (até 1 dia) · Depende de: T1

File Browser, Syncthing, Memos, ntfy, Radicale, Navidrome e Forgejo saem do `catalog` em apps.go.

Pronto quando:
- [x] Um arquivo por app em `catalog/`
- [x] Comportamento idêntico ao atual em -mock e no aparelho

### T3
✅ **CI: validar e publicar o catálogo** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: T1

Workflow valida cada app contra o esquema (portas únicas, ids únicos, campos obrigatórios) e gera `catalog/index.json` com SHA-256, publicado junto com o Release e na branch main.

Pronto quando:
- [x] PR com app inválido falha no CI
- [x] `index.json` disponível em URL estável

### T4
✅ **Painel: carregar catálogo embutido + catálogo publicado** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: T2, T3

O binário embute o catálogo da sua versão (funciona offline). O painel baixa o publicado, verifica o hash, guarda em cache em `/var/lib/phonelab/catalog.json` e usa o mais novo compatível. Botão 'Atualizar catálogo' na página Apps.

Pronto quando:
- [x] Sem internet a loja continua funcionando com o embutido
- [x] Catálogo corrompido ou com hash errado é ignorado com aviso
- [x] Apps novos aparecem sem atualizar o painel

### T5
✅ **Filtrar apps por arquitetura e versão mínima** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T4

Mostrar só o que roda no aparelho (armv7/arm64) e na versão instalada do PhoneLab.

Pronto quando:
- [x] Em ARMv7 apps só-arm64 não aparecem (ou aparecem desabilitados com explicação)

### T6
✅ **Checar conflito de porta antes de instalar** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T4

Antes de instalar, verificar se a porta do app já está em uso (`ss -ltn`) ou reservada por outro app.

Pronto quando:
- [x] Instalação bloqueada com mensagem clara em caso de conflito

### T7
✅ **Atualizar o guia 'Adicionar um app' para o novo formato** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T2

Reescrever `docs/pt-br/adicionar-app.md` com o formato JSON, validação local e checklist do PR.

Pronto quando:
- [x] Pessoa sem conhecer Go consegue propor um app só com o guia

### T8
✅ **Comando local para testar um app do catálogo** · Catálogo de apps aberto · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: T2

`phonelab app-test catalog/x.json` no aparelho: instala, verifica serviço/porta/endereço, desinstala.

Pronto quando:
- [x] Relatório de sucesso/falha por etapa

### T9
**Instalador mínimo** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: —

O instalador passa a preparar só o sistema (DNS, firewall, botão de power), instalar Caddy e o painel. O resto vira app.

Pronto quando:
- [ ] Instalação limpa termina sem perguntas no terminal além do sudo
- [ ] Painel abre em http://IP:8090 no modo de primeiro acesso

### T10
**Assistente de primeiro acesso no painel** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: T9

Sem senha configurada, o painel abre um assistente (aceito só da rede local): criar senha, escolher domínio e nome do servidor, escolher o bloqueador de anúncios.

Pronto quando:
- [ ] Nenhuma tela do painel é acessível antes de criar a senha
- [ ] Assistente não pode ser reaberto depois de concluído (só por reset via SSH)

### T11
**AdGuard Home como app com configuração automática** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: G (1 semana+) · Depende de: T10, T4

Instalar e configurar o AdGuard sem o assistente web dele, usando a API de instalação (`/control/install/configure`): interface web na 8080, DNS na 53, usuário/senha gerados e guardados na config do painel.

Pronto quando:
- [ ] Usuário nunca vê o assistente do AdGuard
- [ ] Painel já mostra estatísticas logo após instalar
- [ ] Reescritas `DOMÍNIO` e `*.DOMÍNIO` criadas

### T12
**Netdata como app** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T4

Netdata sai do instalador e vira app opcional (aviso de consumo de memória).

Pronto quando:
- [ ] Atalho e endereço board.DOMÍNIO só existem com o app instalado

### T13
**Passo do roteador no assistente** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: T11

Tela guiada com instruções por fabricante (Deco, TP-Link, operadoras) e um teste ao vivo: o navegador tenta abrir http://DOMÍNIO/… para confirmar que o DNS da rede já aponta para o servidor.

Pronto quando:
- [ ] Indicador verde quando o aparelho que está configurando já usa o servidor como DNS
- [ ] Dicas de DNS privado/Retransmissão Privada/VPN quando o teste falha

### T14
**Migração: instalações v0.1 aparecem com AdGuard/Netdata como apps instalados** · Primeiro acesso e núcleo como apps · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: P (até 1 dia) · Depende de: T11, T12

Quem instalou pela v0.1 não pode perder nada nem ver o AdGuard como 'não instalado'.

Pronto quando:
- [ ] Atualizar de v0.1 para v0.2 mantém tudo funcionando e a loja mostra AdGuard/Netdata como instalados

### T15
✅ **Consultar o último Release no GitHub** · Atualizações pelo GitHub · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: P (até 1 dia) · Depende de: —

Endpoint que consulta a API de Releases do repositório configurado, compara com a versão atual (semver) e guarda o resultado em cache.

Pronto quando:
- [x] Funciona sem token (limite da API respeitado com cache de 6 h)
- [x] Repositório configurável na config (forks)

### T16
✅ **Atualizar o painel direto do GitHub** · Atualizações pelo GitHub · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: T15

Baixar o pacote da arquitetura certa, conferir com o SHA256SUMS do Release e reaproveitar o fluxo de self-update (teste com -version, backup, troca, reinício).

Pronto quando:
- [x] Botão 'Atualizar para vX.Y.Z' em Ajustes
- [x] Hash errado aborta sem trocar nada
- [x] Envio manual de arquivo continua disponível

### T17
✅ **Aviso de nova versão** · Atualizações pelo GitHub · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T15

Badge em Ajustes e no menu quando há versão nova, com o resumo do changelog do Release.

Pronto quando:
- [x] Aviso some depois de atualizar

### T18
✅ **Verificação diária automática** · Atualizações pelo GitHub · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: T15

Checagem diária (desligável) com alerta pelo ntfy quando há atualização.

Pronto quando:
- [x] Opção em Ajustes, ligada por padrão

### T19
**Testes unitários do backend** · Qualidade e testes · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: —

Cobrir parseSites, caddyAddSite/caddyRemoveHost, isHidden, splitNmcli, customRuleMap, extractPanelBinary/checkELF, histerese do limite de carga.

Pronto quando:
- [ ] `go test ./...` no CI
- [ ] Casos de borda (blocos aninhados no Caddyfile, regras $important, OTG)

### T20
**sysfs falso para testar energia e sensores** · Qualidade e testes · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T19

Permitir apontar a raiz de /sys para uma pasta de teste (`-sysroot`), com perfis de exemplo, para testar limite de carga, tela e temperatura sem aparelho.

Pronto quando:
- [ ] Testes de power.go e battemp.go usando sysfs falso

### T21
**shellcheck no CI** · Qualidade e testes · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: —

Rodar shellcheck no install.sh, package.sh e nos scripts do catálogo.

Pronto quando:
- [ ] CI falha com erro de shellcheck

### T22
**Teste do instalador num container Alpine** · Qualidade e testes · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Baixa · Tamanho: G (1 semana+) · Depende de: T9

Executar o instalador num container Alpine (com systemd simulado ou partes isoladas) para pegar regressões básicas.

Pronto quando:
- [ ] Etapas de preparação do sistema testadas no CI

### T23
**Screenshots automáticos no CI** · Qualidade e testes · Fase 2 — loja aberta e primeiro acesso (v0.2)

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: —

Gerar as imagens do README em modo -mock a cada release.

Pronto quando:
- [ ] `assets/` atualizado automaticamente no Release

### T24
**Sites estáticos pelo painel** · Sites com banco de dados · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T4

Página 'Sites': criar site com nome → pasta em /srv/sites/NOME e endereço NOME.DOMÍNIO servido pelo Caddy (file_server).

Pronto quando:
- [ ] Criar e remover site pelo painel
- [ ] Página padrão de boas-vindas

### T25
**PHP + SQLite por site** · Sites com banco de dados · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: G (1 semana+) · Depende de: T24

Opção 'PHP' no site: php-fpm com pool por site, `php_fastcgi` no Caddy, extensão pdo_sqlite, limites de memória.

Pronto quando:
- [ ] phpinfo() e um exemplo com SQLite funcionando
- [ ] Um site PHP com problema não derruba os outros

### T26
**Enviar arquivos dos sites** · Sites com banco de dados · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T24

Integração com o File Browser (pasta do site) e instruções de SFTP.

Pronto quando:
- [ ] Atalho 'Editar arquivos' em cada site

### T27
**MariaDB opcional** · Sites com banco de dados · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Baixa · Tamanho: M (2–4 dias) · Depende de: T25

App MariaDB com criação de banco/usuário por site, avisando o consumo de memória.

Pronto quando:
- [ ] Credenciais do banco no botão Acesso do site

### T28
**HTTPS com certificado da casa** · HTTPS da casa · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: —

Caddy `tls internal` para DOMÍNIO e *.DOMÍNIO, com opção de manter HTTP. Download do certificado raiz pelo painel.

Pronto quando:
- [ ] https://DOMÍNIO funciona após instalar o certificado
- [ ] Links do painel usam https quando ativo

### T29
**Guia de instalação do certificado** · HTTPS da casa · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: T28

Passo a passo para iPhone (perfil + confiança total), Android, Mac e Windows.

Pronto quando:
- [ ] Capítulo novo no guia

### T30
**PWA completo no Android e ntfy no iPhone via HTTPS** · HTTPS da casa · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: T28

Com HTTPS, validar instalação como app no Chrome e o ntfy no iPhone.

Pronto quando:
- [ ] Testado nos dois sistemas

### T31
**Vaultwarden na loja** · HTTPS da casa · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T28, T4

Gerenciador de senhas compatível com Bitwarden (exige HTTPS).

Pronto quando:
- [ ] App Bitwarden do iPhone conecta no servidor da casa

### T32
**Apps PHP: FreshRSS, Shaarli, DokuWiki, PrivateBin** · Mais apps na loja · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T25

Entrar na loja reaproveitando a infraestrutura de sites PHP.

Pronto quando:
- [ ] Os 4 apps instalam e desinstalam limpo em ARMv7

### T33
**Apps leves: Flatnotes, Vikunja, LibreSpeed, Gatus** · Mais apps na loja · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Baixa · Tamanho: M (2–4 dias) · Depende de: T4

Avaliar disponibilidade ARMv7/ARM64 de cada um e adicionar os viáveis.

Pronto quando:
- [ ] Pelo menos 2 adicionados ou documentado por que não

### T34
**Página de compatibilidade gerada dos perfis** · Aparelhos e compatibilidade · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: —

Tabela de aparelhos no README/site gerada a partir de panel/devices/*.json + relatos.

Pronto quando:
- [ ] Tabela atualizada automaticamente no CI

### T35
**Diagnóstico do aparelho no painel** · Aparelhos e compatibilidade · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Alta · Tamanho: M (2–4 dias) · Depende de: —

Botão em Ajustes que coleta compatible, power_supply, IIO, thermal e backlight e gera o texto pronto para a issue 'Relato de aparelho' (com rascunho de perfil).

Pronto quando:
- [ ] Um clique gera o relato copiável
- [ ] Rascunho de perfil preenchido quando possível

### T36
**Perfis de aparelhos populares** · Aparelhos e compatibilidade · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: G (1 semana+) · Depende de: T35

Com ajuda da comunidade, perfis para 2–3 aparelhos comuns (ex.: OnePlus 6, Xiaomi Redmi 2, Samsung Galaxy A5 2015).

Pronto quando:
- [ ] Perfis testados por quem tem o aparelho

### T37
**Saúde da bateria onde o kernel permitir** · Aparelhos e compatibilidade · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Baixa · Tamanho: P (até 1 dia) · Depende de: —

Campo opcional no perfil para charge_full/charge_full_design/cycle_count; mostrar só quando confiável.

Pronto quando:
- [ ] Nunca mostrar número estimado sem base

### T38
**Extrair textos da interface** · Internacionalização · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: G (1 semana+) · Depende de: —

Mover os textos de app.js e das mensagens do backend para arquivos de idioma (pt-BR como base).

Pronto quando:
- [ ] Nenhum texto voltado ao usuário fixo no código

### T39
**Interface em inglês** · Internacionalização · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T38

Tradução e seletor de idioma em Ajustes (padrão: idioma do navegador).

Pronto quando:
- [ ] Interface completa em inglês

### T40
**Guia em inglês** · Internacionalização · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: G (1 semana+) · Depende de: —

Traduzir docs/pt-br para docs/en mantendo a mesma estrutura.

Pronto quando:
- [ ] 9 capítulos + extras em inglês

### T41
**WireGuard para acessar de fora** · Acesso remoto seguro · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: T4

App WireGuard: gera configuração e QR code para o celular, com guia de redirecionamento de porta UDP (única exceção segura).

Pronto quando:
- [ ] Celular no 4G/5G acessa o painel e usa o DNS da casa

### T42
**Site de documentação (GitHub Pages)** · Comunidade e divulgação · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: M (2–4 dias) · Depende de: —

Publicar docs/ como site com busca.

Pronto quando:
- [ ] Site no ar com domínio do GitHub Pages

### T43
**Posts de lançamento** · Comunidade e divulgação · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Alta · Tamanho: P (até 1 dia) · Depende de: —

Textos para r/homelab, r/selfhosted, fórum postmarketOS/Nura e comunidades brasileiras de Linux.

Pronto quando:
- [ ] Posts revisados e publicados

### T44
**Vídeo/GIF da instalação e do painel** · Comunidade e divulgação · Fase 3 — recursos avançados e comunidade (v0.3+)

Prioridade: Média · Tamanho: P (até 1 dia) · Depende de: —

Vídeo curto do celular ao painel funcionando, para o README e posts.

Pronto quando:
- [ ] Vídeo no README
