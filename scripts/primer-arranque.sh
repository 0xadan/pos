#!/usr/bin/env bash
# Primer arranque (§13.4): fija PIN del Dueño, confirma datos del comercio,
# genera el backup inicial cifrado y arranca pos.service (RF-26, RNF-04).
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

# 1. PIN del Dueño (inicializa clave-datos 0600, base y Dueño).
pos_correr_como_servicio "$BINARIO" dueno-pin

# 2. Revisar/confirmar datos del comercio.
COMERCIO_JSON="$POS_DIR_CONFIG/comercio.json"
if [[ -f "$COMERCIO_JSON" ]]; then
	pos_info "Datos actuales del comercio:"
	python3 -I - "$COMERCIO_JSON" <<'PY'
import json, sys
with open(sys.argv[1], "r", encoding="utf-8") as f:
    d = json.load(f)
print(f"  Nombre:    {d.get('nombre_fantasia', '')}")
print(f"  Dirección: {d.get('direccion', '')}")
print(f"  Teléfono:  {d.get('telefono', '')}")
PY
fi

printf '¿Confirmás estos datos del comercio? [S/n]: '
read -r resp
if [[ "${resp,,}" == "n" || "${resp,,}" == "no" ]]; then
	printf 'Nombre de fantasía: '
	read -r nuevo_nombre
	printf 'Dirección: '
	read -r nueva_dir
	printf 'Teléfono: '
	read -r nuevo_tel
	python3 -I - "$COMERCIO_JSON" "$nuevo_nombre" "$nueva_dir" "$nuevo_tel" <<'PY'
import json, os, sys, tempfile
ruta, nombre, direc, tel = sys.argv[1:5]
actual = {}
if os.path.exists(ruta):
    with open(ruta, "r", encoding="utf-8") as f:
        actual = json.load(f)
if nombre.strip():
    actual["nombre_fantasia"] = nombre.strip()
if direc.strip():
    actual["direccion"] = direc.strip()
if tel.strip():
    actual["telefono"] = tel.strip()
fd, tmp = tempfile.mkstemp(dir=os.path.dirname(ruta), prefix=".comercio-")
try:
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(actual, f, ensure_ascii=False, indent=2)
        f.write("\n")
    os.chmod(tmp, 0o600)
    os.replace(tmp, ruta)
except Exception:
    if os.path.exists(tmp):
        os.unlink(tmp)
    raise
PY
	chown "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$COMERCIO_JSON" 2>/dev/null || true
fi

pos_info "Importante: anotá el PIN y la frase del Dueño (contraseña de las copias) en papel fuera de la PC."
pos_info "Si olvidás el PIN, con esa contraseña podés poner uno nuevo: sudo $POS_DIR_OPT/scripts/restablecer-pin.sh"

# 3. Backup inicial cifrado.
pos_correr_como_servicio "$BINARIO" crear-backup

# 4. Iniciar el servicio y esperar /salud.
pos_servicio start "$POS_SERVICIO"
if ! pos_esperar_salud "$POS_DIRECCION" 30; then
	pos_error "El servidor no respondió en $POS_DIRECCION después de arrancar."
	exit 1
fi

pos_info "Primer arranque completo. El POS ya está funcionando en http://$POS_DIRECCION."
