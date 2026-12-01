<div align="center">

<img src="panel/web/icon-192.png" width="88" alt="">

# PhoneLab

**O homelab no seu celular antigo.**

Transforme aquele celular parado na gaveta num servidor caseiro: bloqueio de anúncios para a casa toda, endereços com nome e um painel bonito para instalar apps com um clique.

[Guia em português](docs/pt-br/README.md) · [English guide](docs/en/README.md) · [Problemas comuns](docs/pt-br/09-problemas-comuns.md) · [Contribuir](CONTRIBUTING.md)

</div>

![Painel do PhoneLab](assets/screenshot-home.png)

## O que ele faz

- 🛡️ **Bloqueio de anúncios e rastreadores para a casa inteira** com o AdGuard Home — inclusive em TVs e celulares, sem instalar nada neles.
- 🏷️ **Endereços com nome**: `phonelab.lan`, `arquivos.phonelab.lan`, `notas.phonelab.lan`… em vez de `192.168.0.42:8085`.
- 📊 **Painel** com CPU, memória, temperatura, bateria, Wi-Fi e gráficos de 1 h e 24 h.
- 📱 **Aparelhos da rede**: veja quem está conectado, dê nomes e bloqueie a internet de um aparelho com um clique.
- 🔍 **Registro de consultas**: descubra por que um app parou de funcionar e libere o domínio na hora.
- 🧩 **Loja de apps**: File Browser, Syncthing, Memos, ntfy, Radicale, Navidrome, Forgejo, Vaultwarden, Netdata — instalar e desinstalar pelo painel.
- 🔒 **HTTPS da casa** com certificado próprio, e **acesso de fora** pelo WireGuard (com o bloqueio de anúncios junto).
- 🔋 **Cuidados com a bateria**: limite de carga por porcentagem, tela apagada, temperatura e alertas — feito para ficar na tomada 24 h.
- 🔔 **Alertas no celular** (via ntfy): bateria baixa ou quente, servidor esquentando, DNS parado.
- 📲 **Vira app no iPhone e no Android** (Adicionar à Tela de Início).

<table>
<tr>
<td><img src="assets/screenshot-dns.png" alt="DNS"></td>
<td><img src="assets/screenshot-apps.png" alt="Loja de apps"></td>
</tr>
</table>

## Como funciona

```
Celular antigo ──► postmarketOS / Nura (Linux) ──► PhoneLab
                                                    ├─ AdGuard Home  (DNS + bloqueio)
                                                    ├─ Caddy         (nomes .lan)
                                                    ├─ Painel        (porta 8090)
                                                    └─ Apps da loja
Roteador ── DNS da rede = celular ──► todos os aparelhos da casa
```

## Começo rápido

1. **Instale o postmarketOS/Nura no celular** — siga os capítulos [1 a 4 do guia](docs/pt-br/README.md).
2. **No celular, pelo SSH:**
   ```sh
   wget -qO- https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh | sudo sh
   ```
3. **No navegador**, abra o endereço que o instalador mostrar (`http://IP:8090`) e siga o assistente: senha, nome, domínio e bloqueador de anúncios.
4. **No roteador**, coloque o IP do celular como DNS da rede. O painel guia e testa ao vivo ([capítulo 6](docs/pt-br/06-roteador-e-aparelhos.md)).

## Aparelhos testados

<!-- aparelhos:início (gerado por make devices) -->
| Aparelho | Codinome | Processador | Status | Observações |
|---|---|---|---|---|
| Google/LG Nexus 5 | `lg-hammerhead` | ARMv7 (32 bits), 2 GB | ✅ Referência | Precisa do lk2nd; temperatura da bateria estimada |
<!-- aparelhos:fim -->

Testou em outro? [Abra um relato de aparelho](../../issues/new?template=device-report.yml) — e, se quiser, um [perfil](docs/pt-br/perfis-de-aparelho.md).

**Requisitos:** aparelho suportado pelo postmarketOS/Nura com Wi-Fi, USB e carga funcionando; postmarketOS com **systemd**; 1 GB de RAM ou mais.

## ⚠️ Avisos importantes

- **Desbloquear o bootloader apaga tudo** no celular.
- **Baterias antigas na tomada 24 h podem estufar.** Use o limite de carga, deixe o aparelho ventilado e verifique de vez em quando.
- **Não exponha o painel para a internet** (nada de redirecionar as portas do painel ou dos apps no roteador). Para acessar de fora, use o WireGuard ([capítulo 11](docs/pt-br/11-acesso-remoto.md)).
- **O servidor vira o DNS da casa**: se ele desligar, os aparelhos param de abrir sites até ele voltar (ou até você voltar o DNS do roteador para o automático).
- Este é um projeto da comunidade, **sem ligação** com o postmarketOS/Nura, Google, LG, AdGuard ou qualquer fabricante.

## Desenvolvimento

O painel é um único binário em Go, sem dependências externas, com a interface (HTML/CSS/JS puro) embutida.

```sh
make dev        # roda o painel com dados simulados em http://localhost:8090
make release    # compila para ARMv7 e ARM64 e gera os pacotes em dist/
```

Estrutura:

```
panel/            código do painel (Go) + interface (panel/web) + perfis de aparelho (panel/devices)
scripts/          instalador e empacotamento
docs/pt-br/       guia completo em português
docs/en/          guia em inglês
assets/           imagens do README
```

## Roteiro

Detalhes, prioridades e critérios de cada tarefa no [backlog](docs/BACKLOG.md).

- [x] Painel, loja de apps, DNS, Caddy, energia, alertas
- [x] Guia completo em português
- [x] Catálogo de apps em arquivos (`panel/catalog/apps/*.json`) baixado do GitHub
- [x] AdGuard e Netdata como apps da loja + assistente de primeiro acesso no painel
- [x] Atualização do painel direto dos Releases do GitHub
- [ ] Sites com banco de dados (PHP + SQLite) pelo painel
- [x] HTTPS com certificado da casa
- [x] Acesso de fora com WireGuard
- [x] Diagnóstico do aparelho para relatos e perfis
- [ ] Mais perfis de aparelho (relatos da comunidade)
- [x] Interface e guia em inglês

## Créditos

Feito em cima de projetos incríveis: [postmarketOS / Nura](https://nura.eco), [Alpine Linux](https://alpinelinux.org), [AdGuard Home](https://github.com/AdguardTeam/AdGuardHome), [Caddy](https://caddyserver.com), [Netdata](https://github.com/netdata/netdata) e os apps da loja.

## Licença

[MIT](LICENSE).
