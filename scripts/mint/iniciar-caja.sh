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

# Imprime el último «no arranca» del registro desde que se prendió la PC (vacío si no hay o no se puede leer).
motivo_no_arranca() {
	{ journalctl -u "$POS_SERVICIO" -b -n 200 -o cat --no-pager 2>/dev/null || true; } | python3 -c '
import json, sys

motivo = ""
for linea in sys.stdin.buffer:
    try:
        d = json.loads(linea)
        msg = d["msg"]
        if msg.startswith("no arranca"):
            motivo = d.get("motivo") or msg.removeprefix("no arranca").lstrip(": ")
    except (ValueError, KeyError, TypeError, AttributeError):
        pass
if motivo:
    print(motivo[:1].upper() + motivo[1:])
'
}

# Ventana con el motivo. Sale 0 con «Probar de nuevo» y otra cosa si se cierra o no hay con qué mostrarla.
mostrar_no_arranca() {
	local motivo texto
	motivo="$(motivo_no_arranca)" || motivo=""
	texto="El sistema no arranca."
	[[ -z "$motivo" ]] || texto+=$'\n\n'"$motivo"
	if [[ "$motivo" == *ARCA* ]]; then
		texto+=$'\n\n'"Si recién cambiaste el modo, volvé al modo de ARCA anterior: los pasos están en la guía produccion-arca.md, «Si algo sale mal»."
	fi
	pos_error "$texto"
	if command -v zenity >/dev/null 2>&1; then
		zenity --error --title="POS Caja" --width=600 --no-markup --ok-label="Probar de nuevo" --text="$texto"
	else
		xmessage -center -buttons "Probar de nuevo:0" "$texto"
	fi
}

pos_info "Esperando que arranque el servidor en $POS_DIRECCION..."
until pos_esperar_salud "$POS_DIRECCION" 30; do
	pos_error "El servidor no respondió en $POS_DIRECCION después de 30 s."
	mostrar_no_arranca || exit 1
done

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
