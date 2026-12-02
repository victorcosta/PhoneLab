# Como contribuir

Obrigado por querer ajudar! O PhoneLab é feito por gente que tem um celular velho na gaveta e quer dar uma utilidade a ele.

## Jeitos de ajudar (do mais fácil ao mais trabalhoso)

1. **Relatar seu aparelho** — funcionou ou não? Abra uma issue "Relato de aparelho". Isso alimenta a tabela do README.
2. **Melhorar o guia** — achou um passo confuso ou um problema que não está em [Problemas comuns](docs/pt-br/09-problemas-comuns.md)? Edite o Markdown e abra um pull request.
3. **Criar um perfil de aparelho** — veja [Perfis de aparelho](docs/pt-br/perfis-de-aparelho.md).
4. **Adicionar um app à loja** — veja [Adicionar um app](docs/pt-br/adicionar-app.md).
5. **Código do painel** — bugs e itens do roteiro.

## Ambiente de desenvolvimento

Requisitos: Go 1.22+ e Node (só para checar o JavaScript).

```sh
make hooks    # uma vez por clone: barra chaves e senhas antes de cada commit
make dev      # painel com dados simulados em http://localhost:8090
make check    # gofmt, go vet, catálogo, scripts, JS e busca de segredos
make release  # pacotes ARMv7/ARM64 em dist/
```

O repositório é público: **nunca** versione chaves, tokens, o `config.json` do aparelho, senhas de apps (`*.info`) ou `.env`. O `make hooks` ativa `scripts/check-secrets.sh`, que recusa o commit quando encontra algo assim; o CI roda a mesma verificação. Dados de exemplo (mock e docs) não podem parecer reais: use `(exemplo)` no lugar de senhas e nomes genéricos.

O modo simulado (`-mock`) inventa métricas, apps, consultas DNS etc. Dá para mexer em toda a interface sem um celular.

## Padrões

- **Português do Brasil** na interface e na documentação (a tradução vem depois; mantenha os textos fáceis de extrair).
- **Sem dependências externas** no Go nem frameworks no frontend: o binário precisa ser pequeno e rodar em aparelhos de 32 bits.
- **Nada específico de um aparelho fora dos perfis** (`panel/devices/`).
- **Segurança**: nada de senhas padrão; ações destrutivas pedem confirmação; tudo que o painel faz como root passa por listas permitidas.
- Commits e PRs pequenos e descritos: o que mudou, por quê, e **em qual aparelho você testou**.

## Código de conduta

Seja gentil e paciente — muita gente vai chegar aqui instalando Linux pela primeira vez.
