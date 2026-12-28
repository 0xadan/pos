#!/usr/bin/env bash
# Restaura un paquete POS-BKP1 (.posbkp) en una PC existente o en una PC nueva
# recuperando base, configuración y clave de datos envuelta (RF-74, RNF-11).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

pos_exportar_entorno

if (($# != 1)); then
	pos_error "Uso: restaurar.sh <archivo.posbkp>"
	exit 1
fi

ARCHIVO_BKP="$1"
[[ -f "$ARCHIVO_BKP" ]] || {
	pos_error "No existe el archivo de backup: $ARCHIVO_BKP"
	exit 1
}

BINARIO="$POS_LINK_ACTUAL/pos-server"
[[ -x "$BINARIO" ]] || {
	pos_error "Falta $BINARIO. Corré scripts/instalar.sh primero."
	exit 1
}

DIR_TMP=""
VOLVER_A_PRENDER=0
cleanup() {
	set +e
	[[ -n "$DIR_TMP" ]] && rm -rf "$DIR_TMP"
	# Si algo falló con el servicio ya detenido, la caja que estaba prendida se vuelve a prender.
	if ((VOLVER_A_PRENDER == 1)); then
		if pos_servicio start "$POS_SERVICIO"; then
			pos_aviso "La restauración no terminó. El sistema se volvió a prender."
		else
			pos_error "La restauración no terminó y el sistema quedó apagado. Reiniciá la PC."
		fi
	fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

ARCHIVO_PARA_POS="$ARCHIVO_BKP"
# Si el backup viene de un pendrive u otra carpeta ajena al usuario del servicio,
# lo copiamos a una carpeta temporal 0700 accesible para pos.
if [[ "$(readlink -f "$(dirname "$ARCHIVO_BKP")")" != "$(readlink -f "$POS_DIR_BACKUPS")" ]]; then
	DIR_TMP="$(mktemp -d)"
	chmod 0700 "$DIR_TMP"
	ARCHIVO_PARA_POS="$DIR_TMP/backup.posbkp"
	cp "$ARCHIVO_BKP" "$ARCHIVO_PARA_POS"
	chmod 0600 "$ARCHIVO_PARA_POS"
	chown -R "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$DIR_TMP"
fi

if pos_servicio is-active --quiet "$POS_SERVICIO" 2>/dev/null; then
	VOLVER_A_PRENDER=1
fi
pos_detener_servicio_si_activo "$POS_SERVICIO"

# El modo de ARCA es el del servicio, el que va a regir al arrancar: si la copia es de otro, se corta antes de instalarla.
MODO_ARCA="$(pos_modo_arca_de_unidad "$POS_DIR_SISTEMA/systemd/system/$POS_SERVICIO")"
pos_correr_como_servicio env "POS_ARCA=$MODO_ARCA" "$BINARIO" restaurar-backup "$ARCHIVO_PARA_POS"

chmod 0700 "$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"
if [[ -f "$POS_DIR_SECRETOS/clave-datos" ]]; then
	chmod 0600 "$POS_DIR_SECRETOS/clave-datos"
fi
chown -R "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" \
	"$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"

VOLVER_A_PRENDER=0
pos_servicio start "$POS_SERVICIO"
if ! pos_esperar_salud "$POS_DIRECCION" 20; then
	pos_error "Se restauró el backup pero el servidor no respondió /salud a tiempo."
	exit 1
fi

pos_info "Backup restaurado y servidor en funcionamiento."
