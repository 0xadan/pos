#!/usr/bin/env bash
# Revisa que NUT esté configurado para apagar la PC ordenadamente ante un corte
# (documento maestro §13 paso 7, RNF-14, T-PC6-17). Solo lee archivos: no instala ni
# cambia nada. Sale 0 si está configurado y 3 si no (el instalador avisa sin frenar).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=comun.sh
source "$SCRIPT_DIR/comun.sh"

DIR_NUT="$POS_DIR_SISTEMA/nut"
NUT_CONF="$DIR_NUT/nut.conf"
UPSMON_CONF="$DIR_NUT/upsmon.conf"

# Líneas activas (sin comentarios ni vacías) de un archivo de NUT.
lineas_activas() {
	sed -e 's/#.*$//' -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' "$1" | grep -v '^$' || true
}

if [[ ! -f "$NUT_CONF" ]]; then
	pos_aviso "UPS: no encontré $NUT_CONF (NUT no está instalado o no está configurado)."
	exit 3
fi

modo="$(lineas_activas "$NUT_CONF" | sed -n 's/^MODE[[:space:]]*=[[:space:]]*//p' | tail -n 1 | tr -d '"'\''[:space:]')"
case "$modo" in
	standalone|netserver|netclient) ;;
	*)
		pos_aviso "UPS: NUT está en MODE=${modo:-none} en $NUT_CONF; así no apaga la PC."
		exit 3
		;;
esac

if [[ ! -f "$UPSMON_CONF" ]]; then
	pos_aviso "UPS: falta $UPSMON_CONF (upsmon es el que apaga la PC)."
	exit 3
fi
activas="$(lineas_activas "$UPSMON_CONF")"
if ! grep -qE '^MONITOR[[:space:]]+[^[:space:]]+' <<<"$activas"; then
	pos_aviso "UPS: $UPSMON_CONF no tiene ninguna línea MONITOR activa."
	exit 3
fi
if ! grep -qE '^SHUTDOWNCMD[[:space:]]+[^[:space:]]+' <<<"$activas"; then
	pos_aviso "UPS: $UPSMON_CONF no tiene SHUTDOWNCMD activo."
	exit 3
fi

pos_info "UPS: NUT configurado (MODE=$modo) para apagar la PC ordenadamente."
