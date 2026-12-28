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
# Clave privada de firma (ADR 0138): vive fuera del repositorio; se crea una vez con `pos-server firma-clave nueva`.
CLAVE_FIRMA="${POS_FIRMA_CLAVE:-${HOME:-}/.config/pos/firma-actualizaciones.clave}"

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
		--clave)
			CLAVE_FIRMA="${2:-}"
			shift 2
			;;
		*)
			pos_error "Opción desconocida: $1"
			echo "Uso: empaquetar-release.sh [--version <ver>] [--binario <ruta>] [--salida <dir>] [--clave <archivo>]" >&2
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
# Cuándo se armó (UTC): con la clave de firma instalada, actualizar.sh no instala un paquete armado antes que el de hoy.
date -u +%Y%m%d%H%M%S >"$DEST/ARMADO"
if [[ -f "$CLAVE_FIRMA" ]]; then
	[[ -f "$CLAVE_FIRMA.pub" ]] || {
		pos_error "Falta la clave pública: $CLAVE_FIRMA.pub"
		exit 1
	}
	cp "$CLAVE_FIRMA.pub" "$DEST/firma-actualizaciones.pub"
fi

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
rm -f "$SALIDA/$ARCHIVO_TAR.firma" # la de un armado anterior no sirve para este
tar -C "$TMP_PACK" -czf "$SALIDA/$ARCHIVO_TAR" "$CARPETA"
(
	cd "$SALIDA"
	sha256sum "$ARCHIVO_TAR" >"$ARCHIVO_TAR.sha256"
)

pos_info "Paquete creado: $SALIDA/$ARCHIVO_TAR"
if [[ -f "$CLAVE_FIRMA" ]]; then
	"$BINARIO" firmar-paquete --clave "$CLAVE_FIRMA" "$SALIDA/$ARCHIVO_TAR" || {
		pos_error "El paquete quedó sin firmar. Volvé a armarlo."
		exit 1
	}
	# El .pub viaja en el paquete y la PC del local no lo pisa nunca: tiene que ser el de la clave que firmó.
	"$BINARIO" verificar-paquete --publica "$CLAVE_FIRMA.pub" "$SALIDA/$ARCHIVO_TAR" "$SALIDA/$ARCHIVO_TAR.firma" >/dev/null || {
		rm -f "$SALIDA/$ARCHIVO_TAR" "$SALIDA/$ARCHIVO_TAR.sha256" "$SALIDA/$ARCHIVO_TAR.firma"
		pos_error "$CLAVE_FIRMA.pub no es la clave pública de esa clave de firma. Se borró el paquete: poné el .pub que corresponde y armalo de nuevo."
		exit 1
	}
	pos_info "Copiá al pendrive los tres archivos: el paquete, el .sha256 y el .firma."
else
	pos_aviso "El paquete sale sin firma: no hay clave en $CLAVE_FIRMA. Se crea una vez con: pos-server firma-clave nueva"
fi
# actualizar.sh muestra esta misma suma antes de pedir el PIN, y la pide escrita si el paquete se baja de internet.
pos_info "Suma del paquete (anotala para compararla al actualizar): $(awk 'NR==1 {print $1}' "$SALIDA/$ARCHIVO_TAR.sha256")"
