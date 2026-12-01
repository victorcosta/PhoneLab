# 5. Instalar o PhoneLab

Um comando prepara o celular. Rode **no celular** (pelo SSH):

```sh
# no celular
wget -qO- https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh | sudo sh
```

> Prefere ver o script antes de rodar? (Boa prática!) Baixe, leia e rode:
> `wget https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh && less install.sh && sudo sh install.sh`

Opção útil: `--version v0.2.0` (instala uma versão específica do painel).

O instalador não faz perguntas: a senha, o nome do servidor, o domínio e o bloqueador de anúncios são escolhidos depois, no navegador.

## O que o instalador faz

| Passo | Por quê |
|---|---|
| Desliga o `systemd-resolved` e fixa o `/etc/resolv.conf` | O resolved ocupa a porta 53 (que o bloqueador de anúncios precisa) e o NetworkManager reescreve o DNS do sistema. Sem isso, o celular fica sem conseguir resolver nomes. |
| Protege o botão de power | Um toque não desliga mais o servidor. |
| Instala o Caddy | É ele que faz os nomes funcionarem: `phonelab.lan` → painel, `notas.phonelab.lan` → app de notas… |
| Abre as portas 80 e 8090 no firewall | O postmarketOS bloqueia tudo que não for liberado. Cada app abre as próprias portas quando é instalado. |
| Instala o painel como serviço | Ele também cuida da tela, da bateria e do firewall dos apps. |

## Primeiro acesso no navegador

Ao final, o instalador mostra o endereço:

```
✅ PhoneLab instalado! Falta só o primeiro acesso.

    http://192.168.68.71:8090
```

Abra esse endereço num computador ou celular **conectado ao Wi-Fi da casa** (por segurança, o primeiro acesso só funciona de dentro da rede). O assistente pede:

1. **Senha do painel.**
2. **Nome do servidor** (ex.: `nexus`). Aparece nas notificações e no terminal.
3. **Domínio da casa** (ex.: `nexus.lan`). Os apps vão abrir em `nome.domínio`, como `notas.nexus.lan`. Prefira terminar em `.lan`; evite `.local`.
4. **Bloqueador de anúncios:** o **AdGuard Home** (recomendado) ou nenhum por enquanto.

Com o AdGuard escolhido, o painel instala e configura tudo sozinho, sem o assistente do AdGuard: interface na porta 8080 (`http://adguard.DOMÍNIO`), DNS na porta 53, um usuário gerado (veja em **Apps → AdGuard Home → Acesso**) e os nomes `DOMÍNIO` e `*.DOMÍNIO` cadastrados.

Em seguida o painel abre a página **Configurar o roteador**, que é o [próximo capítulo](06-roteador-e-aparelhos.md).

O assistente não pode ser reaberto depois de concluído. Esqueceu a senha? Pelo SSH, rode `sudo phonelab reset-password`: a senha é apagada e o assistente volta no próximo acesso (apps, dados e configurações continuam).

O **Netdata** (gráficos detalhados) virou app opcional na **Loja**: ele usa bastante memória.

> ⚠️ **Rode o instalador no celular, não no computador.** Confira o prompt antes de colar: tem que ser o do celular (`phonelab:~$`). Se rodar no Mac por engano, ele para logo no começo (não acha o `apk`), mas confira.

## Rodar de novo / atualizar

O instalador pode ser rodado de novo com segurança: ele só refaz o que falta e mantém sua configuração e seus apps. Para atualizar só o painel, use **Ajustes → Atualizar o painel**.

Quem instalou pela v0.1 não precisa fazer nada: ao atualizar, o AdGuard Home e o Netdata aparecem na Loja como apps instalados, com tudo como estava.

---
← [4. Primeiro acesso](04-primeiro-acesso.md) · Próximo: [6. Roteador e aparelhos da casa →](06-roteador-e-aparelhos.md)
