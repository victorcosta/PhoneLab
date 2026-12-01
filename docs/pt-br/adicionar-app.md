# Adicionar um app à loja

Cada app da loja é um arquivo JSON em [`panel/catalog/apps/`](../../panel/catalog/apps/). Para propor um app novo você **não precisa saber Go**: basta escrever esse arquivo, conferir com um comando e abrir um pull request. Depois que o PR entra na branch `main`, o app aparece na loja de todo mundo, sem precisar atualizar o painel.

## Critérios para um app entrar

- Roda em **ARMv7 ou ARM64** sem Docker (pacote do Alpine, binário oficial, PHP/Python/Node).
- Usa pouca memória (idealmente menos de 100 MB): o DNS da casa divide o aparelho com ele.
- Tem interface web e funciona atrás de proxy (Caddy) em `http://app.DOMÍNIO`.
- Não vem com senha padrão: o script de instalação gera uma e grava em `$APPS/<id>.info` (aparece no botão **Acesso**).
- Instala e desinstala de forma limpa.

## Passo a passo

1. Copie um app parecido, por exemplo [`memos.json`](../../panel/catalog/apps/memos.json), para `panel/catalog/apps/<id>.json`. O nome do arquivo tem que ser igual ao `id`.
2. Preencha os campos (tabela abaixo) e escreva os scripts.
3. Confira e gere o índice:
   ```sh
   make catalog   # valida e gera panel/catalog/index.json
   make check     # o mesmo que o CI roda
   ```
   Os erros dizem o arquivo e o campo, por exemplo `porta 5230/tcp já usada por memos`.
4. Veja o card na loja com `make dev` (http://localhost:8090, página Apps).
5. Teste a instalação de verdade num aparelho (seção [Testando no aparelho](#testando-no-aparelho)).
6. Abra o pull request com o checklist do fim desta página.

## Campos

| Campo | Exemplo | Observação |
|---|---|---|
| `id` | `memos` | Letras minúsculas, números e hífen. Igual ao nome do arquivo |
| `version` | `1` | Suba a cada mudança no app: o painel usa a versão mais nova |
| `name`, `category` | `Memos`, `Notas` | Mostrados na loja |
| `icon` | `note` | Um dos ícones de `ICONS` em [`panel/web/app.js`](../../panel/web/app.js) |
| `desc` | texto | Uma ou duas frases, em português, sem jargão |
| `tips` | texto | Aparece depois de instalar. Pode usar `{domain}` e `{topic}` |
| `arch` | `["armv7", "arm64"]` | Só as arquiteturas em que o app roda. Nas outras ele aparece desabilitado |
| `ram_mb` | `30` | Estimativa em MB, mostrada antes de instalar |
| `port` | `5230` | Porta local, de 1024 a 65535. Não pode repetir entre apps nem usar 3000, 8080, 8090 ou 19999 |
| `host` | `notas` | O app abre em `http://notas.DOMÍNIO`. `adguard`, `board` e `www` são reservados |
| `service` | `memos` | Nome do serviço systemd que o `install` cria |
| `extra_ports` | `["22000/tcp"]` | Opcional: portas extras abertas no firewall |
| `min_phonelab` | `v0.2.0` | Opcional: versão mínima do PhoneLab, se o app depender de algo novo do painel |
| `install` | linhas de script | Instala e inicia o app |
| `remove` | linhas de script | Para o serviço e remove o programa. **Mantém os dados** |
| `purge` | linhas de script | Opcional: apaga os dados (só quando a pessoa marca essa opção) |

Os scripts são listas de linhas de um script `sh` (busybox ash, sem bashismos) e rodam como root com `set -e`. Aspas dentro das linhas precisam de `\"` por causa do JSON.

## Funções e variáveis nos scripts

- `gh_asset dono/repo 'regex'`: acha o arquivo de um Release do GitHub (devolve a URL).
- `fetch_bin url nome destino`: baixa um `.tar.gz` e instala o binário `nome` em `destino`.
- `mkuser usuario pasta`: cria o usuário do serviço e a pasta dele.
- `unit nome usuario pasta comando`: cria, habilita e inicia o serviço. Use `UNIT_ENV="A=1 B=2"` antes para variáveis de ambiente.
- `dropunit nome`: para e remove o serviço.
- `randpass`: gera uma senha aleatória.
- Variáveis: `$ARCH` (`armv7` ou `arm64`), `$APPS` (onde gravar `<id>.info`), `$DOMAIN`, `$PORT`, `$IFACE`, `$STATE_DIR`.

Use `$ARCH` para baixar o binário certo do aparelho, por exemplo `gh_asset dono/repo "linux_${ARCH}\.tar\.gz\$"`.

## Testando no aparelho

Com o PhoneLab instalado no aparelho, copie o arquivo para lá e rode:

```sh
sudo phonelab app-test memos.json
```

O comando usa o mesmo código do painel e mostra um relatório por etapa: validação, compatibilidade, porta livre, instalação, serviço ativo, porta respondendo, endereço pelo Caddy e desinstalação. No fim ele **desinstala e apaga os dados** do app (use `-keep` para deixar instalado). Se o app já estiver instalado, o teste para antes de mexer em qualquer coisa.

Sem `sudo` (ou no computador, com `cd panel && go run . app-test catalog/apps/memos.json`) ele só valida o arquivo.

## Checklist do pull request

- [ ] Um arquivo `panel/catalog/apps/<id>.json`, com `index.json` e `index.json.sha256` regenerados (`make catalog`)
- [ ] `make check` passa
- [ ] `sudo phonelab app-test` passou no aparelho (cole o relatório no PR e diga qual aparelho e arquitetura)
- [ ] Sem senha padrão: a senha gerada fica em `$APPS/<id>.info`
- [ ] `remove` mantém os dados e `purge` apaga só os dados do app
