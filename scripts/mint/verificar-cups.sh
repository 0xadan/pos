#!/usr/bin/env bash
# Verifica que la Epson TM-T20 no esté dada de alta en CUPS y que usblp esté activo.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=comun.sh
source "$SCRIPT_DIR/comun.sh"

if command -v lpstat >/dev/null 2>&1; then
	salida_cups="$(lpstat -v 2>/dev/null || true)"
	if printf '%s\n' "$salida_cups" | grep -qiE 'usb://|epson|tm-t20'; then
		pos_error "Hay una impresora USB/Epson dada de alta en CUPS. Borrala de CUPS antes de instalar (el POS imprime directo por /dev/epson-pos)."
		exit 1
	fi
fi

if [[ -d "$POS_DIR_SISTEMA/modprobe.d" ]]; then
	if grep -RqsE '^[[:space:]]*blacklist[[:space:]]+usblp\b' "$POS_DIR_SISTEMA/modprobe.d"; then
		pos_error "Existe 'blacklist usblp' en $POS_DIR_SISTEMA/modprobe.d. Quitalo para usar /dev/epson-pos."
		exit 1
	fi
fi

if command -v lsmod >/dev/null 2>&1; then
	if ! lsmod | grep -qE '^usblp\b'; then
		if command -v modprobe >/dev/null 2>&1 && modprobe usblp 2>/dev/null; then
			pos_info "Módulo usblp cargado."
		else
			pos_error "El módulo del kernel usblp no está cargado."
			exit 1
		fi
	fi
fi
