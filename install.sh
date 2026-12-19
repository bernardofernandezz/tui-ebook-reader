#!/bin/sh
# Instala o tbook a partir das releases do GitHub.
#
#   curl -fsSL https://raw.githubusercontent.com/bernardofernandezz/tui-ebook-reader/main/install.sh | sh
#
# Variáveis opcionais:
#   TBOOK_VERSION      versão a instalar (ex.: v0.1.0); padrão: a última
#   TBOOK_BIN_DIR      onde gravar o binário; padrão: $HOME/.local/bin
#   TBOOK_RELEASE_BASE raiz dos downloads; útil para testar um pacote local

set -eu

REPO="bernardofernandezz/tui-ebook-reader"
BIN_DIR="${TBOOK_BIN_DIR:-$HOME/.local/bin}"

die() {
	printf 'erro: %s\n' "$1" >&2
	exit 1
}

need() {
	command -v "$1" >/dev/null 2>&1 || die "é preciso ter '$1' instalado"
}

detect_platform() {
	case "$(uname -s)" in
		Linux) OS=linux ;;
		Darwin) OS=darwin ;;
		*) die "sistema não suportado: $(uname -s) (use Linux ou macOS)" ;;
	esac
	case "$(uname -m)" in
		x86_64 | amd64) ARCH=amd64 ;;
		arm64 | aarch64) ARCH=arm64 ;;
		*) die "arquitetura não suportada: $(uname -m)" ;;
	esac
}

# latest_tag pega a tag da última release seguindo o redirect de
# /releases/latest, o que não usa a API do GitHub (e o limite dela).
latest_tag() {
	url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest") ||
		die "não foi possível consultar a última versão"
	tag=${url##*/}
	case "$tag" in
		v[0-9]*) printf '%s\n' "$tag" ;;
		*) die "nenhuma release publicada ainda" ;;
	esac
}

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	else
		shasum -a 256 "$1" | awk '{print $1}'
	fi
}

main() {
	need curl
	need tar
	need awk
	detect_platform

	tag=${TBOOK_VERSION:-$(latest_tag)}
	version=${tag#v}
	archive="tbook_${version}_${OS}_${ARCH}.tar.gz"
	base=${TBOOK_RELEASE_BASE:-https://github.com/$REPO/releases/download/$tag}

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT INT TERM

	printf 'baixando tbook %s para %s/%s...\n' "$tag" "$OS" "$ARCH"
	curl -fsSL -o "$tmp/$archive" "$base/$archive" ||
		die "não foi possível baixar $archive (esta versão tem build para $OS/$ARCH?)"
	curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" ||
		die "não foi possível baixar checksums.txt"

	want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
	[ -n "$want" ] || die "checksums.txt não lista $archive"
	got=$(sha256_of "$tmp/$archive")
	[ "$want" = "$got" ] || die "checksum não confere para $archive; download corrompido?"

	tar -xzf "$tmp/$archive" -C "$tmp" tbook || die "pacote inválido"
	mkdir -p "$BIN_DIR"
	install -m 0755 "$tmp/tbook" "$BIN_DIR/tbook"

	printf 'tbook %s instalado em %s/tbook\n' "$tag" "$BIN_DIR"
	case ":$PATH:" in
		*":$BIN_DIR:"*) ;;
		*)
			printf '\nesse diretório não está no PATH. Adicione ao seu shell:\n'
			printf '  export PATH="%s:$PATH"\n' "$BIN_DIR"
			;;
	esac
	printf '\nexperimente: tbook --help\n'
}

main "$@"
