# Segurança

O PhoneLab foi feito para rodar **dentro da rede de casa**. Ele administra o sistema (como root) e não deve ser exposto à internet.

Boas práticas:
- Não redirecione portas do roteador para o servidor.
- Use senhas fortes no painel, no AdGuard e no usuário do sistema.
- Mantenha o sistema atualizado (Ajustes → Atualizações).
- Para acessar de fora, prefira uma VPN (ex.: WireGuard) a expor o painel.

## Segredos no repositório

O repositório é público. Cada commit passa por `scripts/check-secrets.sh` (ative com `make hooks`), o CI repete a verificação e o GitHub bloqueia pushes com chaves conhecidas (*push protection*). Se uma chave ou senha vazar mesmo assim, **troque-a primeiro**: apagar do histórico não desfaz o vazamento.

## Reportar uma vulnerabilidade

Não abra uma issue pública. Use o recurso **"Report a vulnerability"** (Security → Advisories) do repositório no GitHub, descrevendo o problema e como reproduzir. Responderemos assim que possível.
