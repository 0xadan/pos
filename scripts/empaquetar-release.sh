#!/usr/bin/env bash
# Empaqueta dist/pos-<version>.tar.gz y dist/pos-<version>.tar.gz.sha256 (RF-74).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RAIZ="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

VERSION=""
BINARIO="$RAIZ/dist/pos-server"
SALIDA="$RAIZ/dist"

while (($# > 0)); do
	case "$1" in
		--version)
			VERSION="${2:-}"
			shift 2
			;;
		--binario)
			BINARIO="${2:-}"
			shift 2
			;;
		--salida)
			SALIDA="${2:-}"
			shift 2
			;;
		*)
			pos_error "Opción desconocida: $1"
			echo "Uso: empaquetar-release.sh [--version <ver>] [--binario <ruta>] [--salida <dir>]" >&2
			exit 1
			;;
	esac
done

[[ -x "$BINARIO" ]] || {
	pos_error "No encontré el binario ejecutable: $BINARIO"
	exit 1
}

if [[ -z "$VERSION" ]]; then
	VERSION="$("$BINARIO" version 2>/dev/null || true)"
	VERSION="${VERSION:-dev}"
fi
pos_validar_version "$VERSION"

mkdir -p "$SALIDA"
TMP_PACK="$(mktemp -d)"
trap 'rm -rf "$TMP_PACK"' EXIT

CARPETA="pos-$VERSION"
DEST="$TMP_PACK/$CARPETA"
mkdir -p "$DEST/scripts/mint" "$DEST/scripts/interfaz"

cp "$BINARIO" "$DEST/pos-server"
chmod 0755 "$DEST/pos-server"
printf '%s\n' "$VERSION" >"$DEST/VERSION"

if [[ -d "$RAIZ/config" ]]; then
	mkdir -p "$DEST/config"
	cp -a "$RAIZ/config/." "$DEST/config/"
fi

for f in instalar.sh primer-arranque.sh actualizar.sh volver-atras.sh restaurar.sh restablecer-pin.sh empaquetar-release.sh; do
	if [[ -f "$RAIZ/scripts/$f" ]]; then
		cp "$RAIZ/scripts/$f" "$DEST/scripts/$f"
		chmod 0755 "$DEST/scripts/$f"
	fi
done

for f in "$RAIZ"/scripts/mint/*; do
	[[ -f "$f" ]] || continue
	base_f="$(basename "$f")"
	[[ "$base_f" == *_test.sh ]] && continue
	cp "$f" "$DEST/scripts/mint/$base_f"
	if [[ "$base_f" == *.sh ]]; then
		chmod 0755 "$DEST/scripts/mint/$base_f"
	fi
done

if [[ -f "$RAIZ/scripts/interfaz/kiosco.sh" ]]; then
	cp "$RAIZ/scripts/interfaz/kiosco.sh" "$DEST/scripts/interfaz/kiosco.sh"
	chmod 0755 "$DEST/scripts/interfaz/kiosco.sh"
fi

ARCHIVO_TAR="pos-$VERSION.tar.gz"
tar -C "$TMP_PACK" -czf "$SALIDA/$ARCHIVO_TAR" "$CARPETA"
(
	cd "$SALIDA"
	sha256sum "$ARCHIVO_TAR" >"$ARCHIVO_TAR.sha256"
)

pos_info "Paquete creado: $SALIDA/$ARCHIVO_TAR"
# actualizar.sh muestra esta misma suma antes de pedir el PIN, y la pide escrita si el paquete se baja de internet.
pos_info "Suma del paquete (anotala para compararla al actualizar): $(awk 'NR==1 {print $1}' "$SALIDA/$ARCHIVO_TAR.sha256")"
