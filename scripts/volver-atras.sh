#!/usr/bin/env bash
# Vuelta atrás manual a la versión anterior con PIN del Dueño, frase y
# restauración del backup previo a la actualización (RF-74, RN-21).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

pos_exportar_entorno

RELEASE_ANTERIOR=""
BACKUP_PREVIO=""

while (($# > 0)); do
	case "$1" in
		--release)
			RELEASE_ANTERIOR="${2:-}"
			shift 2
			;;
		--backup)
			BACKUP_PREVIO="${2:-}"
			shift 2
			;;
		-h|--help)
			echo "Uso: volver-atras.sh [--release <dir_release> --backup <archivo.posbkp>]"
			exit 0
			;;
		*)
			pos_error "Argumento desconocido: $1"
			exit 1
			;;
	esac
done

if [[ -z "$RELEASE_ANTERIOR" ]]; then
	RELEASE_ANTERIOR="$(pos_leer_metadata_actualizacion release_anterior 2>/dev/null || true)"
fi
if [[ -z "$BACKUP_PREVIO" ]]; then
	BACKUP_PREVIO="$(pos_leer_metadata_actualizacion backup 2>/dev/null || true)"
fi

[[ -n "$RELEASE_ANTERIOR" && -x "$RELEASE_ANTERIOR/pos-server" ]] || {
	pos_error "No encontré la versión anterior para volver atrás."
	exit 1
}
[[ -n "$BACKUP_PREVIO" && -f "$BACKUP_PREVIO" ]] || {
	pos_error "No encontré el backup previo a la actualización ($BACKUP_PREVIO)."
	exit 1
}

servicio_activo=0
if pos_servicio is-active --quiet "$POS_SERVICIO" 2>/dev/null; then
	servicio_activo=1
fi

pos_detener_servicio_si_activo "$POS_SERVICIO"

rc=0
set +e
pos_correr_como_servicio "$RELEASE_ANTERIOR/pos-server" restaurar-backup --volver-atras "$BACKUP_PREVIO"
rc=$?
set -e

if ((rc != 0)); then
	if ((servicio_activo == 1)); then
		pos_servicio start "$POS_SERVICIO" || true
	fi
	exit "$rc"
fi

ln -sfn "$RELEASE_ANTERIOR" "$POS_LINK_ACTUAL"
pos_servicio start "$POS_SERVICIO"
if ! pos_esperar_salud "$POS_DIRECCION" 20; then
	pos_error "El servidor volvió a la versión anterior pero no respondió /salud a tiempo."
	exit 1
fi

pos_info "Vuelta atrás completada."
