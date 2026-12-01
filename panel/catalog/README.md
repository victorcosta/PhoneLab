# Catálogo de apps

Cada app da loja é um arquivo JSON em [`apps/`](apps/), chamado `<id>.json`. O formato está em [`schema.json`](schema.json) (JSON Schema). Editores como o VS Code completam e validam os campos se você apontar o arquivo para esse esquema.

Os apps do núcleo (AdGuard Home e Netdata) ficam em [`core/`](core/): só vão embutidos no painel, não entram no `index.json` e não podem ser trocados pelo catálogo publicado. São os únicos que usam as portas e os endereços reservados (8080/`adguard`, 19999/`board`).

Para propor um app, siga o guia [Adicionar um app à loja](../../docs/pt-br/adicionar-app.md).

## Como o painel usa o catálogo

- **Embutido:** o painel leva dentro dele os apps desta pasta, da versão em que foi compilado. A loja funciona mesmo sem internet.
- **Publicado:** uma vez por dia, ou no botão **Atualizar catálogo** da página Apps, o painel baixa `index.json` e `index.json.sha256` da branch `main`. Se o hash não bater ou algum app for inválido, o catálogo baixado é ignorado, com aviso, e o atual continua.
- **Qual vale:** para cada app, o painel usa a `version` mais nova que roda no aparelho (`arch`) e na versão instalada do PhoneLab (`min_phonelab`). Um app que não roda aparece desabilitado, com o motivo.

## Arquivos gerados

`index.json` e `index.json.sha256` são gerados a partir de `apps/` com:

```sh
make catalog
```

Inclua os dois no commit. O `make check` (e o CI) falha se algum app for inválido ou se o `index.json` estiver desatualizado. Os dois arquivos também vão junto em cada Release.

## Exemplo completo

```json
{
  "id": "memos",
  "version": 1,
  "name": "Memos",
  "category": "Notas",
  "icon": "note",
  "desc": "Notas rápidas estilo diário, com Markdown, tags e busca. Ótimo no celular.",
  "tips": "No primeiro acesso, crie sua conta: o primeiro usuário vira administrador.",
  "arch": ["armv7", "arm64"],
  "ram_mb": 30,
  "port": 5230,
  "host": "notas",
  "service": "memos",
  "install": [
    "URL=$(gh_asset usememos/memos \"linux_${ARCH}\\.tar\\.gz\\$\")",
    "[ -n \"$URL\" ] || { echo \"Não encontrei a versão $ARCH do Memos\"; exit 1; }",
    "fetch_bin \"$URL\" memos /usr/local/bin/memos",
    "mkuser memos /var/lib/memos",
    "UNIT_ENV=\"MEMOS_MODE=prod MEMOS_PORT=5230 MEMOS_DATA=/var/lib/memos\" unit memos memos /var/lib/memos /usr/local/bin/memos"
  ],
  "remove": ["dropunit memos; rm -f /usr/local/bin/memos"],
  "purge": ["rm -rf /var/lib/memos"]
}
```
