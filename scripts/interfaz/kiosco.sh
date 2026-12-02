#!/usr/bin/env bash
# Abre la caja en Chromium en modo kiosco apuntando al backend local
# (http://127.0.0.1:7070/, mismo origen que sirve la interfaz; ADR 0001,
# opción kiosco). El backend tiene que estar arrancado antes. Guarda el PID
# del Chromium en $POS_MEDICION_DIR/kiosco.pid para medir-ram.sh. El
# autoarranque y la configuración del escritorio son de T-PC1-26.
# T-PC1-08 (b).
#
# Variables:
#   POS_KIOSCO_PERFIL   perfil propio de Chromium (cookie de la sesión de la
#                       caja); por defecto ~/.local/share/pos/kiosco.
#   POS_MEDICION_DIR    por defecto ~/pos-medicion.
#   POS_CHROMIUM        ejecutable; si falta, se busca chromium, chromium-browser
#                       o google-chrome.
set -euo pipefail

URL="http://127.0.0.1:7070/"
PERFIL="${POS_KIOSCO_PERFIL:-$HOME/.local/share/pos/kiosco}"
MEDICION="${POS_MEDICION_DIR:-$HOME/pos-medicion}"

navegador="${POS_CHROMIUM:-}"
if [[ -z "$navegador" ]]; then
	for candidato in chromium chromium-browser google-chrome; do
		if command -v "$candidato" >/dev/null 2>&1; then
			navegador="$candidato"
			break
		fi
	done
fi
if [[ -z "$navegador" ]]; then
	echo "kiosco: no encontré Chromium. Instalalo (sudo apt install chromium) o pasá POS_CHROMIUM=<ejecutable>." >&2
	exit 1
fi

mkdir -p -m 0700 "$PERFIL"
mkdir -p "$MEDICION"

# --password-store=basic: que no aparezca el pedido del llavero del escritorio.
# Pellizco, deslizar para volver y traducción apagados (hueco 5a).
"$navegador" \
	--kiosk \
	--app="$URL" \
	--user-data-dir="$PERFIL" \
	--no-first-run \
	--no-default-browser-check \
	--noerrdialogs \
	--disable-session-crashed-bubble \
	--disable-pinch \
	--overscroll-history-navigation=0 \
	--disable-features=Translate,TouchpadOverscrollHistoryNavigation \
	--password-store=basic &
pid=$!
printf '%s\n' "$pid" >"$MEDICION/kiosco.pid"
echo "Kiosco abierto (PID $pid). Para salir: Alt+F4."
wait "$pid"
