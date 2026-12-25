#!/usr/bin/env bash
# Espera que el servidor local responda /salud y abre la interfaz de caja.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=comun.sh
source "$SCRIPT_DIR/comun.sh"

if [[ -x "$SCRIPT_DIR/configurar-escritorio.sh" ]]; then
	"$SCRIPT_DIR/configurar-escritorio.sh" || \
		pos_aviso "No se pudieron aplicar los bloqueos de atajos del escritorio al iniciar la caja."
fi

pos_info "Esperando que arranque el servidor en $POS_DIRECCION..."
if ! pos_esperar_salud "$POS_DIRECCION" 30; then
	pos_error "El servidor no respondió en $POS_DIRECCION después de 30 s."
	exit 1
fi

if [[ "$POS_INTERFAZ" == "kiosco" ]]; then
	exec "$SCRIPT_DIR/../interfaz/kiosco.sh"
fi

if command -v pos-caja >/dev/null 2>&1; then
	# Si la ventana se cierra, se vuelve a abrir. Cinco cierres seguidos a menos de 5 s
	# de abrir (falla, o se está cerrando la sesión) cortan.
	cierres=0
	while ((cierres < 5)); do
		abierta=$SECONDS
		pos-caja || true
		if ((SECONDS - abierta < 5)); then
			cierres=$((cierres + 1))
		else
			cierres=0
		fi
		sleep 1
	done
	pos_error "La caja se cierra apenas abre. Reiniciá la PC."
	exit 1
fi

if [[ -x "$SCRIPT_DIR/../interfaz/kiosco.sh" ]]; then
	pos_aviso "No encontré pos-caja; abriendo navegador en modo kiosco."
	exec "$SCRIPT_DIR/../interfaz/kiosco.sh"
fi

pos_error "No encontré ni pos-caja (Tauri) ni kiosco.sh para abrir la caja."
exit 1
