# Changelog

## v0.4.10

- Ajustes → Pasta compartilhada: botão **QR para o iPhone**. A câmera lê o código e o app Arquivos abre em "Conectar ao Servidor" com o endereço pronto (pelo IP); o login aparece embaixo para digitar uma vez. Ligar a pasta instala o `qrencode` se faltar.

## v0.4.9

- Ajustes → **Pasta compartilhada (Samba)**: escolha o nome de uma pasta em `/srv` e abra direto no Finder, no Explorador do Windows ou no app Arquivos do celular (`smb://<servidor>.lan/<pasta>`). O painel instala o Samba, gera a senha e libera a porta 445 só no Wi-Fi. Sem acesso de convidado, só SMB2 ou mais novo e sem seguir links para fora da pasta.
- Serviços: a pasta compartilhada aparece na lista quando está ligada, com a memória usada e o espaço que a pasta ocupa. A memória dos serviços agora diz "de memória".

## v0.4.8

- DNS → **Desempenho** (aba nova): servidores de consulta (escolhas prontas ou personalizados, testados antes de trocar), cache otimista, limite de consultas, medição do tempo do DNS e limpeza do cache.
- AdGuard instalado pelo PhoneLab já vem rápido: Cloudflare + Google em paralelo, cache otimista e sem limite de consultas. O padrão do AdGuard (20 consultas por segundo para a casa toda) deixava sites pesados lentos.

## v0.4.7

- Sistema → Wi-Fi: **Testar velocidade** (download e upload do servidor, nos endereços de teste da Cloudflare; ~25 s, ~35 MB). Roda sozinho todo dia às 4h e o último resultado fica salvo.
- Sistema → Informações: modelo do celular, processador (ex.: Qualcomm Snapdragon 800) e tipo dos núcleos (ex.: 4× Krait · 32 bits).
- Sistema → Armazenamento: itens em ordem, do que ocupa mais para o que ocupa menos.

## v0.4.6

- Atualizações e Loja sem depender da cota da API do GitHub (60 consultas por hora por IP). Atrás de CGNAT o IP é dividido com outros clientes da operadora, a cota acabava e aparecia "o GitHub respondeu 403 Forbidden". A versão nova vem do redirecionamento de `/releases/latest` e as notas do CHANGELOG; os apps usam a página de Releases quando a API não responde.

## v0.4.5

- Sistema → Informações: processador (núcleos e frequência, quando o kernel informa), temperatura da CPU, sistema, kernel, versão do PhoneLab, última reinicialização e resumo dos serviços.
- Sistema → Armazenamento: o que ocupa espaço (sistema, apps, AdGuard, logs, cache, PhoneLab), previsão de quando enche e botão **Liberar espaço** (logs antigos e cache de pacotes, com confirmação).
- Sistema → Wi-Fi: banda (2,4/5 GHz), IP do servidor e do roteador, tráfego desde que ligou, latência até o roteador e a internet, e quedas nas últimas 24 h.

## v0.4.4

- Saúde da bateria com condição, como no iPhone: **Normal** (80% ou mais), **Desgastada** (70–79%) e **Crítico** (abaixo de 70%), com aviso pelo ntfy quando piora.
- Medindo a saúde, o limite aparece em "Sem limite" e fica travado; ao terminar, volta sozinho ao limite escolhido.
- Selo "Descarregando" com cor própria.

## v0.4.3

- Bateria: "Pausada no limite" só aparece com o carregador conectado (sem cabo, mostra "Descarregando").
- Sistema: a escolha de 1 hora ou 24 horas fica salva no navegador.

## v0.4.2

- DNS → Consultas: filtro por aparelho (seletor com os nomes da rede, ou toque no aparelho de uma linha). Combina com "Bloqueadas" e com a busca.

## v0.4.1

- Saúde da bateria estimada, no estilo do iPhone: o painel registra até onde a bateria chega quando o carregador declara que encheu (botão **Medir saúde da bateria** em Sistema → Bateria, ou sozinho quando não há limite). Esse máximo vira o novo 100% do painel e o limite de carga passa a valer nessa escala. Dados reais do kernel, quando existem, têm prioridade.

## v0.4.0

- HTTPS da casa (Ajustes): o Caddy emite certificados com uma autoridade própria e todos os endereços ganham também o `https://` (o `http://` continua). Botão para baixar o certificado e guia de instalação por sistema (cap. 10).
- Loja: Vaultwarden (cofre de senhas compatível com Bitwarden; precisa do HTTPS).
- Acesso de fora com WireGuard (Ajustes): túnel dividido, QR code por aparelho, bloqueio de anúncios também no 4G/5G. Guia com redirecionamento de porta e CGNAT (cap. 11).
- Diagnóstico do aparelho (Ajustes e `phonelab diagnose`): relato pronto para a issue, com rascunho de perfil.
- Saúde da bateria (capacidade e ciclos) quando o perfil do aparelho declara os arquivos do kernel; nunca estimada.
- Tabela de aparelhos do README gerada dos perfis (`make devices`, conferida no `make check`).
- Site da documentação (GitHub Pages, com busca) e rascunhos dos posts de lançamento.
- Interface em inglês: segue o idioma do navegador, com seletor em Ajustes → Aparência. Guia completo em inglês em `docs/en`.

## v0.3.0

- Primeiro acesso no navegador: o instalador não faz mais perguntas. Sem senha, o painel abre um assistente (só da rede da casa) para criar a senha, escolher o nome do servidor, o domínio e o bloqueador de anúncios. Depois de concluído, só reabre com `sudo phonelab reset-password` pelo SSH.
- AdGuard Home e Netdata viraram apps da Loja. O AdGuard é instalado e configurado sozinho, sem o assistente dele (usuário gerado, interface na 8080, DNS na 53, nomes `DOMÍNIO` e `*.DOMÍNIO` cadastrados).
- Nova página **Configurar o roteador** (Ajustes), com passo a passo por fabricante e teste ao vivo do DNS.
- Instalador mínimo: prepara o sistema e instala só o Caddy e o painel. Saem as opções `--domain` e `--no-netdata`.
- Quem vem da v0.1 não perde nada: AdGuard e Netdata aparecem como apps instalados.
- Atualizações: ponto no menu Ajustes quando há versão nova do painel (some depois de atualizar).
- Atualizações: verificação diária com aviso pelo ntfy, ligada por padrão e desligável em Ajustes → Atualizar o painel.
- Nexus 5: o perfil do aparelho voltou a ser detectado (`lge,hammerhead`); limite de carga e controles de energia aplicados de novo.

## v0.2.0

- Loja: catálogo de apps em arquivos JSON (`panel/catalog/apps/`), validado no CI. O painel leva o catálogo embutido (funciona offline) e baixa o publicado na `main` uma vez por dia ou no botão **Atualizar catálogo**, conferindo o hash.
- Loja: apps que não rodam no aparelho (arquitetura ou versão do PhoneLab) aparecem desabilitados, com o motivo.
- Loja: a instalação é bloqueada, com mensagem clara, quando a porta do app já está em uso.
- Loja: os apps baixam o binário da arquitetura do aparelho (`$ARCH`), não mais sempre ARMv7.
- Novo comando `sudo phonelab app-test arquivo.json` para testar um app no aparelho, com relatório por etapa.
- Guia "Adicionar um app" reescrito para o novo formato.
- Instalador: mensagem final diz que está tudo pronto quando o roteador já usa o aparelho como DNS; avisos de redirecionamento do `apk` escondidos.
- Painel: serviços legados da migração (`carga`, `painel`) saem da config; a página Serviços esconde os não instalados, com opção de mostrar todos.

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
