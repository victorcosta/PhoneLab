#!/bin/sh
# Gera dist/phonelab-linux-<arch>.tar.gz com o binário, o instalador e a versão.
set -e
cd "$(dirname "$0")/.."
VERSION="${VERSION:-dev}"
mkdir -p dist
for arch in armv7 arm64; do
	case $arch in
		armv7) GOARCH=arm GOARM=7 ;;
		arm64) GOARCH=arm64 GOARM= ;;
	esac
	out="dist/phonelab-linux-$arch"
	rm -rf "$out" && mkdir -p "$out"
	( cd panel && CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH GOARM=$GOARM \
		go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "../$out/phonelab" . )
	cp scripts/install.sh "$out/install.sh"
	echo "$VERSION" > "$out/VERSION"
	tar czf "$out.tar.gz" -C dist "phonelab-linux-$arch"
	rm -rf "$out"
	echo "ok: $out.tar.gz"
done
( cd dist && sha256sum phonelab-linux-*.tar.gz > SHA256SUMS )
