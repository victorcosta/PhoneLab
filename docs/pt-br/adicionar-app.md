# Adicionar um app à loja

Na versão atual o catálogo fica em [`panel/apps.go`](../../panel/apps.go) (variável `catalog`). No roteiro está movê-lo para arquivos separados (`catalog/*.yaml`) e o painel baixar o catálogo atualizado do GitHub — aí qualquer pessoa adiciona um app sem tocar em Go.

## Critérios para um app entrar

- Roda em **ARMv7 ou ARM64** sem Docker (pacote do Alpine, binário oficial, PHP/Python/Node).
- Usa pouca memória (idealmente < 100 MB) — o DNS da casa divide o aparelho com ele.
- Tem interface web e funciona atrás de proxy (Caddy) em `http://app.DOMÍNIO`.
- Não vem com senha padrão: o script de instalação gera uma e grava em `$APPS/<id>.info` (aparece no botão **Acesso**).
- Instala e desinstala de forma limpa.

## Campos de um app

| Campo | Exemplo | Observação |
|---|---|---|
| `ID`, `Name`, `Category`, `Icon` | `memos`, `Memos`, `Notas`, `note` | Ícones disponíveis em `web/app.js` (`ICONS`) |
| `Port` | `5230` | Porta local; não pode repetir entre apps |
| `Host` | `notas` | Vira `notas.DOMÍNIO` |
| `RAM` | `30` | Estimativa em MB, mostrada antes de instalar |
| `Service` | `memos` | Nome do serviço systemd |
| `Extra` | `["22000/tcp"]` | Portas extras no firewall |
| `Install` / `Remove` / `Purge` | scripts sh | Rodam como root com as funções de apoio |
| `Tips` | texto | Pode usar `{domain}` e `{topic}` |

## Funções de apoio nos scripts

`gh_asset repo regex` (acha o arquivo de um Release do GitHub), `fetch_bin url nome destino` (baixa .tar.gz e instala o binário), `mkuser usuario pasta`, `unit nome usuario pasta comando` (cria e inicia o serviço; `UNIT_ENV="A=1 B=2"` para variáveis), `dropunit nome`, `randpass`. Variáveis: `$APPS`, `$DOMAIN`, `$PORT`, `$IFACE`, `$STATE_DIR`.

## Testando

Rode o painel em modo simulado no computador (`make dev`) para ver o card; para testar a instalação de verdade, use um aparelho. Descreva no pull request em qual aparelho testou.
