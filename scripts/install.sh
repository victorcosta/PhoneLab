#!/bin/sh
# PhoneLab — instalador
# Prepara um celular com postmarketOS/Nura (Alpine + systemd) para ser um servidor caseiro:
# DNS do sistema, firewall, botão de power, Caddy (nomes) e o painel PhoneLab.
# O resto (senha, domínio, bloqueador de anúncios e apps) é feito no painel, no primeiro acesso.
#
# Uso (no celular, como root):
#   wget -qO- https://raw.githubusercontent.com/victorcosta/PhoneLab/main/scripts/install.sh | sudo sh
#   ou, dentro de um pacote baixado dos Releases:  sudo sh install.sh
#
# Opções:
#   --version vX.Y.Z   versão do painel a baixar (padrão: a mais recente)
#
# O script pode ser rodado de novo com segurança: ele só refaz o que falta
# e nunca apaga a configuração nem os apps.

set -e

REPO="${PHONELAB_REPO:-victorcosta/PhoneLab}"
VERSION="latest"

while [ $# -gt 0 ]; do
	case "$1" in
	--version) VERSION="$2"; shift ;;
	-h|--help) sed -n '2,16p' "$0"; exit 0 ;;
	*) echo "Opção desconhecida: $1"; exit 1 ;;
	esac
	shift
done

# ------------------------------------------------------------------ utilidades
c_ok() { printf '\033[32m[ok]\033[0m %s\n' "$*"; }
c_info() { printf '\033[36m[..]\033[0m %s\n' "$*"; }
c_warn() { printf '\033[33m[!!]\033[0m %s\n' "$*"; }
die() { printf '\033[31m[erro]\033[0m %s\n' "$*"; exit 1; }

# ------------------------------------------------------------------ checagens
[ "$(id -u)" = 0 ] || die "rode como root: sudo sh install.sh"
command -v apk >/dev/null || die "este instalador é para postmarketOS/Nura (Alpine). Não encontrei o apk."
command -v systemctl >/dev/null || die "o PhoneLab precisa de systemd. Instale o postmarketOS com o service manager systemd (padrão nas versões recentes)."

case "$(uname -m)" in
	armv7l|armv7*) ARCH=armv7 ;;
	aarch64|arm64) ARCH=arm64 ;;
	x86_64) ARCH=amd64 ;;
	*) die "processador não suportado: $(uname -m)" ;;
esac

IFACE=$(ip -4 route show default 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="dev"){print $(i+1); exit}}')
[ -n "$IFACE" ] || IFACE=wlan0
IP=$(ip -4 -o addr show "$IFACE" 2>/dev/null | awk '{print $4}' | cut -d/ -f1 | head -n1)
[ -n "$IP" ] || die "não achei o IP na interface $IFACE. O Wi-Fi está conectado? (nmcli device wifi connect \"REDE\" password \"SENHA\")"

# Só usa um binário local quando o script é rodado de dentro de um pacote
# (sh install.sh). Via pipe (wget … | sh) o $0 é "sh": baixa dos Releases.
SRC_DIR=""
case "$0" in
	*install.sh) SRC_DIR="$(cd "$(dirname "$0")" 2>/dev/null && pwd)" ;;
esac
CONF_DIR=/etc/phonelab
CONF="$CONF_DIR/config.json"
STATE=/var/lib/phonelab
CADDYFILE=/etc/caddy/Caddyfile

echo
echo "  ┌──────────────────────────────────────────┐"
echo "  │  PhoneLab — o homelab no seu celular     │"
echo "  └──────────────────────────────────────────┘"
echo "  Aparelho: $(cat /proc/device-tree/model 2>/dev/null | tr -d '\0' || echo desconhecido)"
echo "  Rede:     $IFACE  $IP   ·  processador: $ARCH"
echo

# ------------------------------------------------------------------ migração da versão "painel"
if [ -f /etc/painel/config.json ] && [ ! -f "$CONF" ]; then
	c_info "Encontrei uma instalação antiga (painel). Migrando para PhoneLab…"
	mkdir -p "$CONF_DIR" "$STATE"
	# mantém o domínio que você já usava (era nexus.lan)
	cp /etc/painel/config.json "$CONF"
	grep -q '"domain"' "$CONF" || sed -i '1a\  "domain": "nexus.lan",' "$CONF"
	sed -i 's#/var/lib/painel#/var/lib/phonelab#; s/"painel"/"phonelab"/' "$CONF"
	chmod 600 "$CONF"
	[ -d /var/lib/painel ] && cp -a /var/lib/painel/. "$STATE"/ 2>/dev/null || true
	systemctl disable --now painel >/dev/null 2>&1 || true
	systemctl disable --now carga >/dev/null 2>&1 || true   # o PhoneLab cuida da corrente de carga agora
	rm -f /etc/nftables.d/62_painel.nft /etc/tmpfiles.d/tela-off.conf /etc/tmpfiles.d/zz-painel-bateria.conf
	c_ok "configuração migrada (domínio nexus.lan mantido)"
fi

# ------------------------------------------------------------------ 1. DNS do próprio sistema
# O systemd-resolved ocupa a porta 53 e o NetworkManager reescreve o resolv.conf.
# O bloqueador (AdGuard, instalado pelo painel) precisa da porta 53 e o sistema precisa de um DNS fixo para não depender de si mesmo.
c_info "Preparando o DNS do sistema…"
for u in systemd-resolved.service systemd-resolved-varlink.socket systemd-resolved-monitor.socket; do
	systemctl mask --now "$u" >/dev/null 2>&1 || true
done
mkdir -p /etc/NetworkManager/conf.d
printf '[main]\ndns=none\nrc-manager=unmanaged\n' > /etc/NetworkManager/conf.d/phonelab-dns.conf
if [ -L /etc/resolv.conf ] || ! grep -q '^nameserver' /etc/resolv.conf 2>/dev/null || grep -q '127.0.0.53' /etc/resolv.conf; then
	rm -f /etc/resolv.conf
	printf 'nameserver 1.1.1.1\nnameserver 9.9.9.9\n' > /etc/resolv.conf
fi
c_ok "DNS do sistema fixo (1.1.1.1 e 9.9.9.9) e porta 53 livre"

c_info "Testando a internet…"
wget -q -T 10 -O /dev/null https://dl-cdn.alpinelinux.org/ 2>/dev/null || wget -q -T 10 -O /dev/null https://github.com 2>/dev/null \
	|| die "sem internet. Confira o Wi-Fi e rode de novo."
c_ok "internet funcionando"

# O botão de power, por padrão, DESLIGA o sistema num toque. Num servidor isso derruba
# a internet da casa. Toque rápido passa a não fazer nada; segurar continua desligando.
mkdir -p /etc/systemd/logind.conf.d
printf '[Login]\nHandlePowerKey=ignore\nHandlePowerKeyLongPress=poweroff\n' > /etc/systemd/logind.conf.d/phonelab-power.conf
systemctl kill -s HUP systemd-logind >/dev/null 2>&1 || true
c_ok "botão de power protegido (toque rápido não desliga mais)"

# ------------------------------------------------------------------ 2. pacotes
c_info "Instalando pacotes (pode levar alguns minutos)…"
# apk sem os avisos "Permanently redirected" do espelho (assustam e não são erro); o resto aparece
apk_q() {
	if out=$(apk "$@" 2>&1); then st=0; else st=$?; fi
	printf '%s\n' "$out" | grep -v 'Permanently redirected' | grep -v '^$' || true
	return $st
}
apk_q update -q
PKGS="caddy caddy-systemd ca-certificates"
# shellcheck disable=SC2086
apk_q add -q --no-progress $PKGS
c_ok "pacotes instalados: $PKGS"

# ------------------------------------------------------------------ 3. firewall
# só o Caddy e o painel; cada app abre as próprias portas quando é instalado
if [ -d /etc/nftables.d ]; then
	cat > /etc/nftables.d/62_phonelab.nft <<'EOF'
table inet filter {
	chain input {
		iifname "wlan*" tcp dport { 80, 8090 } accept comment "PhoneLab: Caddy e painel"
	}
}
EOF
	systemctl restart nftables >/dev/null 2>&1 || c_warn "não consegui recarregar o firewall (nftables)"
	c_ok "firewall liberado para o Caddy e o painel"
fi

# ------------------------------------------------------------------ 4. configuração do painel
mkdir -p "$CONF_DIR" "$STATE/apps"
chmod 700 "$STATE"
if [ ! -f "$CONF" ]; then
	# sem senha: o painel abre no primeiro acesso (senha, nome, domínio e bloqueador)
	cat > "$CONF" <<EOF
{
  "listen": ":8090",
  "domain": "phonelab.lan",
  "password_sha256": "",
  "caddyfile": "$CADDYFILE",
  "interface": "$IFACE",
  "device": "auto"
}
EOF
	chmod 600 "$CONF"
	c_ok "configuração criada em $CONF"
else
	c_ok "configuração existente mantida ($CONF)"
fi
DOMAIN=$(sed -n 's/.*"domain": *"\([^"]*\)".*/\1/p' "$CONF" | head -n1)
[ -n "$DOMAIN" ] || DOMAIN=phonelab.lan

# ------------------------------------------------------------------ 5. binário do painel
if [ -n "$SRC_DIR" ] && [ -x "$SRC_DIR/phonelab" ]; then
	c_info "Usando o painel deste pacote ($SRC_DIR/phonelab)"
	BIN_SRC="$SRC_DIR/phonelab"
else
	if [ "$VERSION" = latest ]; then
		URL="https://github.com/$REPO/releases/latest/download/phonelab-linux-$ARCH.tar.gz"
	else
		URL="https://github.com/$REPO/releases/download/$VERSION/phonelab-linux-$ARCH.tar.gz"
	fi
	c_info "Baixando o painel: $URL"
	TMP=$(mktemp -d)
	wget -q -O "$TMP/p.tgz" "$URL" || die "não consegui baixar o painel. Confira o endereço do repositório ($REPO)."
	tar xzf "$TMP/p.tgz" -C "$TMP"
	BIN_SRC=$(find "$TMP" -type f -name phonelab | head -n1)
	[ -n "$BIN_SRC" ] || die "pacote sem o binário phonelab"
fi
"$BIN_SRC" -version >/dev/null 2>&1 || die "o binário do painel não roda neste aparelho ($ARCH)"
systemctl stop phonelab >/dev/null 2>&1 || true
install -m 755 "$BIN_SRC" /usr/local/bin/phonelab
c_ok "painel instalado: $(/usr/local/bin/phonelab -version)"

cat > /etc/systemd/system/phonelab.service <<'EOF'
[Unit]
Description=PhoneLab (painel)
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/phonelab -config /etc/phonelab/config.json
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable phonelab >/dev/null 2>&1
systemctl restart phonelab
c_ok "serviço phonelab ativo (a tela, a bateria e o firewall dos apps ficam por conta dele)"

# ------------------------------------------------------------------ 6. Caddy
if [ -f "$CADDYFILE" ] && grep -q "127.0.0.1:8090" "$CADDYFILE"; then
	c_ok "Caddy já aponta para o painel"
else
	[ -f "$CADDYFILE" ] && cp "$CADDYFILE" "$CADDYFILE.antes-do-phonelab"
	cat > "$CADDYFILE" <<EOF
http://$DOMAIN, http://$IP {
	reverse_proxy 127.0.0.1:8090
}
EOF
	if caddy validate --config "$CADDYFILE" --adapter caddyfile >/dev/null 2>&1; then
		systemctl enable caddy >/dev/null 2>&1
		systemctl restart caddy
		c_ok "Caddy configurado"
	else
		[ -f "$CADDYFILE.antes-do-phonelab" ] && cp "$CADDYFILE.antes-do-phonelab" "$CADDYFILE"
		c_warn "o Caddy recusou a configuração; a anterior foi mantida"
	fi
fi

# ------------------------------------------------------------------ 7. conferência final
sleep 2
FAIL=""
for s in caddy phonelab; do
	systemctl is-active -q "$s" || FAIL="$FAIL $s"
done
wget -q -T 5 -O /dev/null "http://127.0.0.1:8090/" || FAIL="$FAIL painel(http)"

echo
if [ -n "$FAIL" ]; then
	c_warn "alguns serviços não subiram:$FAIL"
	echo "     Veja os logs com: journalctl -u NOME -n 40"
	exit 1
fi

if grep -q '"password_sha256": *""' "$CONF"; then
	cat <<EOF
  ✅ PhoneLab instalado! Falta só o primeiro acesso.

  Num computador ou celular conectado ao Wi-Fi da casa, abra:

      http://$IP:8090

  e siga o assistente: senha, nome do servidor, domínio e bloqueador de anúncios.

  Guia completo: https://github.com/$REPO/tree/main/docs/pt-br
EOF
else
	cat <<EOF
  ✅ PhoneLab instalado e atualizado!

  Painel:     http://$DOMAIN
              http://$IP:8090        (sempre funciona)

  Para conferir o roteador: Ajustes → Configurar o roteador.

  Guia completo: https://github.com/$REPO/tree/main/docs/pt-br
EOF
fi
