# 5. Instalar o PhoneLab

Um comando prepara tudo. Rode **no celular** (pelo SSH):

```sh
# no celular
wget -qO- https://raw.githubusercontent.com/SEU_USUARIO/phonelab/main/scripts/install.sh | sudo sh
```

> Prefere ver o script antes de rodar? (Boa prática!) Baixe, leia e rode:
> `wget https://raw.githubusercontent.com/SEU_USUARIO/phonelab/main/scripts/install.sh && less install.sh && sudo sh install.sh`

Opções úteis: `--domain casa.lan` (outro domínio), `--no-netdata` (sem o Netdata), `--version v0.2.0`.

## O que o instalador faz

| Passo | Por quê |
|---|---|
| Desliga o `systemd-resolved` e fixa o `/etc/resolv.conf` | O resolved ocupa a porta 53 (que o AdGuard precisa) e o NetworkManager reescreve o DNS do sistema. Sem isso, o celular fica sem conseguir resolver nomes. |
| Protege o botão de power | Um toque não desliga mais o servidor. |
| Instala Caddy, AdGuard Home e Netdata | Proxy com nomes, DNS com bloqueio de anúncios, métricas. |
| Abre as portas no firewall | O postmarketOS bloqueia tudo que não for liberado. |
| Guia o assistente do AdGuard | Veja abaixo. |
| Instala o painel como serviço | Ele também cuida da tela, da bateria e do firewall dos apps. |
| Configura o Caddy | `phonelab.lan` → painel, `adguard.phonelab.lan`, `board.phonelab.lan`. |

## O assistente do AdGuard

No meio da instalação o script pausa e pede para você abrir `http://IP_DO_CELULAR:3000` no navegador. No assistente:

1. **Interface web de administração**: "Todas as interfaces", **porta 8080** ← importante (a 80 é do Caddy).
2. **Servidor DNS**: "Todas as interfaces", porta **53**.
3. Crie **usuário e senha** — o instalador vai pedir em seguida, para o painel mostrar as estatísticas.

Se você deixar a porta 80 por engano, o instalador move para 8080 sozinho.

Volte ao terminal e aperte Enter. O script pede ainda:
- o **domínio** da casa (padrão `phonelab.lan`);
- uma **senha para o painel**;
- o **usuário e a senha do AdGuard**.

## Ao final

```
✅ PhoneLab instalado!
Painel:  http://192.168.68.71:8090   (sempre funciona)
         http://phonelab.lan         (depois de configurar o roteador)
```

Abra o endereço com IP no navegador e entre com a senha do painel. O painel cadastra sozinho no AdGuard os nomes `phonelab.lan` e `*.phonelab.lan`.

> ⚠️ **Rode o instalador no celular, não no computador.** Confira o prompt antes de colar: tem que ser o do celular (`phonelab:~$`). Se rodar no Mac por engano, ele para logo no começo (não acha o `apk`), mas confira.

## Rodar de novo / atualizar

O instalador pode ser rodado de novo com segurança: ele só refaz o que falta e mantém sua configuração. Para atualizar só o painel, use **Ajustes → Atualizar o painel** e envie o `.tar.gz` dos Releases.

---
← [4. Primeiro acesso](04-primeiro-acesso.md) · Próximo: [6. Roteador e aparelhos da casa →](06-roteador-e-aparelhos.md)
