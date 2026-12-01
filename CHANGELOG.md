# Changelog

## v0.1.3

- Ajustes: caixas organizadas em colunas, sem espaço sobrando entre elas.

## v0.1.2

- Painel: Ajustes → Atualizar o painel verifica o último Release no GitHub e atualiza com um clique (confere o pacote com o `SHA256SUMS`; o envio manual continua disponível).
- Config: campo opcional `repo` (`dono/repo`) para buscar atualizações de um fork.
- Login: Enter no campo de senha entra (no Safari, antes não funcionava).

## v0.1.1

- Instalador: rodado via `wget … | sh`, agora sempre baixa o painel dos Releases (antes usava um binário que estivesse na pasta atual).

## v0.1.0 — primeira versão pública

- Painel: início, sistema (gráficos 1 h/24 h, Wi-Fi), DNS (visão geral, aparelhos, consultas, regras e privacidade), apps, serviços, Caddy e ajustes.
- Loja de apps: File Browser, Syncthing, Memos, ntfy, Radicale, Navidrome, Forgejo.
- Bloquear/liberar domínios, "esquecer" um site, nomear e bloquear aparelhos.
- Energia: limite de carga por porcentagem, tela apagada/brilho, corrente de entrada, temperatura da bateria, alertas via ntfy.
- Perfis de aparelho (Nexus 5 como referência) com detecção automática e modo genérico.
- Domínio configurável (padrão `phonelab.lan`) e cadastro automático dos nomes no AdGuard.
- Atualização do painel pelo próprio painel, com volta para a versão anterior.
- Instalador (`scripts/install.sh`) com migração da versão de testes ("painel").
- Guia completo em português.
