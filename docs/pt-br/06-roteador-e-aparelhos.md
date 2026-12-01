# 6. Roteador e aparelhos da casa

Até aqui só o próprio servidor usa o AdGuard. Agora vamos fazer **a rede inteira** usar.

O painel tem uma página com este passo a passo e um **teste ao vivo**: **Ajustes → Configurar o roteador** (ela abre sozinha no fim do primeiro acesso). O indicador fica verde quando o aparelho em que você está já usa o servidor como DNS.

## 6.1 No roteador

São dois ajustes:

1. **Reserva de IP (DHCP)** — fixe o IP do celular servidor, para ele não mudar ao reiniciar.
2. **DNS primário** — coloque o IP do servidor como DNS do DHCP. **Deixe o secundário vazio**: se houver um secundário (ex.: `1.1.1.1`), os aparelhos às vezes usam ele e os anúncios passam.

Onde fica em alguns roteadores:

| Roteador | Caminho |
|---|---|
| TP-Link Deco (app) | Mais → Avançado → Servidor DHCP → DNS primário. Reserva: Mais → Avançado → Reserva de endereço |
| TP-Link (web) | Avançado → Rede → Servidor DHCP |
| Roteadores de operadora | Geralmente em LAN → DHCP. Alguns não deixam trocar o DNS: nesse caso configure o DNS aparelho por aparelho |

> O Deco só tem campo de DNS primário — melhor ainda.

> ⚠️ **Ponto único de falha:** se o servidor desligar, a casa toda fica sem abrir sites. Se precisar, volte o DNS do roteador para o automático até ele voltar.

Os aparelhos pegam o DNS novo quando reconectam: desligue e ligue o Wi-Fi de cada um.

## 6.2 Testar

```sh
# em qualquer computador da rede
dig phonelab.lan +short                       # → IP do servidor
dig @IP_DO_SERVIDOR doubleclick.net +short    # → 0.0.0.0 (bloqueado)
dig @IP_DO_SERVIDOR google.com +short         # → um IP normal
```

No navegador, digite **com** o `http://`: `http://phonelab.lan`. Sem ele, o navegador acha que `.lan` é uma pesquisa e manda para o Google.

## 6.3 Aparelhos que "fogem" do DNS da rede

Alguns recursos fazem o aparelho usar outro DNS — o bloqueio não funciona e os nomes `.lan` não abrem.

### iPhone
- **Retransmissão Privada do iCloud**: Ajustes → [seu nome] → iCloud → Retransmissão Privada → desligar. Ou só para a sua rede: Ajustes → Wi-Fi → (i) → desligar **"Limitar rastreamento de IP"**.

### Android
- **DNS privado**: Configurações → Rede e internet → DNS privado → **Desativado**.

### Navegadores
- **Chrome**: Configurações → Privacidade e segurança → Usar DNS seguro → desligar (ou "Com seu provedor atual").
- **Opera / Firefox / Brave**: procure "DNS" nas configurações e desligue o "DNS sobre HTTPS".

### Mac com VPN
VPNs corporativas (Pritunl, OpenVPN, etc.) costumam impor o próprio DNS — no Mac aparece um resolver "Supplemental" com `8.8.8.8` em `scutil --dns`. Com a VPN ligada, os anúncios passam, mas dá para fazer os nomes `.lan` funcionarem sempre com uma regra do macOS:

```sh
# no Mac
sudo mkdir -p /etc/resolver
echo "nameserver IP_DO_SERVIDOR" | sudo tee /etc/resolver/lan
```

(Se o seu domínio não termina em `.lan`, troque o nome do arquivo pela terminação.) O comando `dig` ignora essa regra; teste com `ping phonelab.lan` ou `dscacheutil -q host -a name phonelab.lan`.

### IPv6
Se a sua rede tem IPv6, o roteador pode anunciar um DNS próprio por IPv6 que os celulares preferem. Se depois de tudo algum aparelho ainda escapar, desative o IPv6 no roteador.

## 6.4 Evite `.local`

Não use domínios terminados em `.local`: Mac e iPhone reservam essa terminação para o Bonjour e o endereço pode não abrir. `.lan` ou `.home.arpa` funcionam bem.

---
← [5. Instalar o PhoneLab](05-instalar-phonelab.md) · Próximo: [7. Usando o painel →](07-usando-o-painel.md)
