#!/usr/bin/env bash
# Pone un PIN nuevo del Dueño con la frase de las copias, si lo olvidó (RF-26,
# RNF-04, ADR 0121). No hace falta cerrar el sistema ni tener internet.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

pos_exportar_entorno

BINARIO="$POS_LINK_ACTUAL/pos-server"
[[ -x "$BINARIO" ]] || {
	pos_error "Falta $BINARIO. Corré scripts/instalar.sh primero."
	exit 1
}

pos_correr_como_servicio "$BINARIO" dueno-pin restablecer
