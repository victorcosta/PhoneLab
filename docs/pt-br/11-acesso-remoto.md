# 11. Acesso de fora de casa (WireGuard)

Com o WireGuard, o seu celular no 4G/5G (ou em outro Wi-Fi) abre o painel e os apps da casa como se estivesse em casa, e continua com o bloqueio de anúncios.

Como funciona, em uma frase: o celular cria um túnel criptografado até o servidor. Só passam pelo túnel o servidor e as consultas de DNS; o resto da internet do celular sai direto, como sempre (gasta menos bateria e não deixa a internet mais lenta).

> 🔒 É o único jeito seguro de abrir a casa para fora: **nunca** redirecione as portas do painel (8090), do Caddy (80/443) ou dos apps no roteador. O WireGuard só responde a quem tem uma chave cadastrada; para o resto da internet, a porta parece fechada.

## 11.1 Antes: sua internet permite?

O túnel precisa que o roteador da casa seja alcançável pela internet. Muitas operadoras no Brasil usam **CGNAT** (vários clientes dividindo o mesmo IP público), e aí não funciona.

Para conferir: compare o **IP da WAN** que aparece no roteador com o IP que aparece ao pesquisar "meu ip" no navegador (no Wi-Fi da casa).

- **Iguais:** pode seguir.
- **Diferentes** (ou o da WAN começa com `100.64` a `100.127`, `10.` ou `192.168.`): é CGNAT. Peça à operadora um **IP público** (algumas liberam de graça, outras cobram) ou um IPv6 público.

## 11.2 Um nome para a casa (recomendado)

O IP público da casa costuma mudar. Um nome de **DNS dinâmico** acompanha a mudança:

- muitos roteadores têm DDNS próprio (TP-Link: *tplinkdns.com*; procure "DDNS" nas configurações);
- ou crie um nome grátis em [duckdns.org](https://www.duckdns.org) e configure no roteador.

Sem DDNS, dá para usar o IP público direto, mas vai precisar atualizar quando ele mudar.

## 11.3 Liberar a porta no roteador

Crie um **redirecionamento de porta** (às vezes "Port Forwarding", "Servidores virtuais" ou "NAT"):

| Campo | Valor |
|---|---|
| Protocolo | **UDP** (só UDP) |
| Porta externa | 51820 |
| IP interno | o IP do servidor (o mesmo do DNS da casa) |
| Porta interna | 51820 |

No Deco: **Mais → Avançado → NAT Forwarding → Port Forwarding**.

## 11.4 Ligar no painel

**Ajustes → Acesso de fora (WireGuard)**: escreva o nome DDNS (ou o IP público) e toque em **Ligar**. Na primeira vez, o painel instala o WireGuard (alguns segundos).

## 11.5 Cadastrar um celular

1. Instale o app **WireGuard** (App Store ou Play Store; é o oficial, gratuito).
2. No painel, em **Aparelhos**, dê um nome (ex.: "Celular da Ana") e toque em **Adicionar**.
3. No app WireGuard: **+** → **Escanear código QR** → aponte para a tela → dê um nome ao túnel.

O QR aparece **uma vez só**: ele carrega a chave do aparelho, que não fica guardada no servidor. Perdeu? Remova o aparelho e cadastre de novo.

Para um computador, abra **Ver como texto**, salve como `casa.conf` e importe no app WireGuard do computador.

## 11.6 Testar

1. Desligue o Wi-Fi do celular (fique só no 4G/5G).
2. Ative o túnel no app WireGuard.
3. Abra `http://DOMÍNIO` (ex.: `http://nexus.lan`): o painel deve abrir. Em **Ajustes**, o aparelho aparece como "conectado agora".

Se não abrir:
- confira o redirecionamento de porta (UDP!) e o CGNAT (11.1);
- confira se o nome DDNS aponta para o IP certo;
- no app WireGuard, veja se "Últ. handshake" aparece: se não aparece nada, o túnel não chegou na casa.

## 11.7 Remover ou desligar

- **Remover um aparelho** (perdeu o celular, por exemplo): lixeira ao lado do nome. Ele deixa de entrar na hora.
- **Desligar tudo**: botão **Desligar**. O cadastro dos aparelhos é mantido para quando ligar de novo. Lembre de apagar o redirecionamento de porta no roteador se não for mais usar.

---
← [10. HTTPS da casa](10-https.md) · [Índice do guia](README.md)
