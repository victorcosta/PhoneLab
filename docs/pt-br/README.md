# Guia do PhoneLab (português)

Este guia leva você de um celular parado na gaveta até um servidor caseiro com bloqueio de anúncios para a casa toda, endereços com nome (`phonelab.lan`) e um painel para instalar apps com um clique.

Ele foi escrito a partir de uma instalação real num **Nexus 5**, incluindo todos os tropeços pelo caminho — eles estão no capítulo de problemas comuns, cada um com a causa e a solução.

## Capítulos

| # | Capítulo | O que você faz |
|---|---|---|
| 1 | [Escolher o aparelho](01-escolher-aparelho.md) | Descobre se o seu celular serve e o que esperar dele |
| 2 | [Preparar o computador](02-preparar-computador.md) | Instala as ferramentas no Mac, Linux ou Windows |
| 3 | [Instalar o Linux no celular](03-instalar-linux.md) | Desbloqueia, monta a imagem e grava o postmarketOS |
| 4 | [Primeiro acesso](04-primeiro-acesso.md) | Entra por SSH e conecta no Wi-Fi |
| 5 | [Instalar o PhoneLab](05-instalar-phonelab.md) | Roda o instalador e faz o primeiro acesso no navegador |
| 6 | [Roteador e aparelhos da casa](06-roteador-e-aparelhos.md) | Faz a rede inteira usar o servidor |
| 7 | [Usando o painel](07-usando-o-painel.md) | DNS, apps, serviços, Caddy e ajustes |
| 8 | [Bateria e energia](08-bateria-e-energia.md) | Deixa o celular na tomada 24 h com segurança |
| 9 | [Problemas comuns](09-problemas-comuns.md) | Sintoma → causa → solução |
| 10 | [HTTPS da casa](10-https.md) | Liga o cadeado e instala o certificado nos aparelhos |
| 11 | [Acesso de fora de casa](11-acesso-remoto.md) | Usa o painel e o bloqueio no 4G/5G com WireGuard |

Extras:
- [Perfis de aparelho](perfis-de-aparelho.md) — como adicionar suporte ao seu celular
- [Adicionar um app à loja](adicionar-app.md)

## Antes de começar

> ⚠️ **Leia isto.** Desbloquear o celular **apaga tudo** que está nele. O Android sai e entra Linux no lugar — dá para voltar, mas não é o objetivo deste guia. Uma bateria antiga ligada na tomada o tempo todo pode **estufar**: o capítulo 8 mostra como reduzir esse risco, mas fique de olho no aparelho.

Você vai precisar de:
- um celular compatível com postmarketOS (capítulo 1);
- um **cabo USB que passa dados** (muitos cabos só carregam — é o erro número 1);
- um computador (Mac, Linux ou Windows com WSL);
- acesso às configurações do seu roteador;
- de 1 a 3 horas, dependendo do aparelho e da sua familiaridade com o terminal.

## Convenções deste guia

- Blocos de código mostram **onde** rodar: `# no computador`, `# na máquina Linux (VM)` ou `# no celular`.
- Quando colar vários comandos de uma vez, **aperte Enter no final** — se a última linha ficar sem Enter, ela não roda (isso aconteceu várias vezes durante a escrita deste guia).
- Não cole o prompt junto (`nexus:~$`). Cole só o comando.
