#!/usr/bin/env bash
# RNF-02 (backend ≤ 100 MB de RSS; backend + interfaz ≤ 50 % de la RAM libre
# con el sistema en reposo) y hueco 8a (PSS sumado de todos los procesos de la
# interfaz, RSS del backend, "RAM libre en reposo" = MemAvailable). Plan
# T-PC1-08 (b), "medir-ram: suma PSS" y nota 3 del orquestador (PROC_DIR).
# Lo corre make test. Sin /proc real, sin procesos reales: todo sale de
# testdata/interfaz/proc/. T-PC1-08 (b).
#
# Contrato que asume esta prueba (scripts/interfaz/medir-ram.sh):
#
#   medir-ram.sh reposo
#       Lee $PROC_DIR/meminfo (PROC_DIR por defecto /proc). Imprime la fila
#       "| reposo | <MemTotal MB> | <MemAvailable MB> |" y guarda MemAvailable
#       en $POS_MEDICION_DIR (carpeta de la medición) para las corridas que siguen.
#   medir-ram.sh tauri|kiosco
#       POS_PID_BACKEND: PID del backend; POS_PID_INTERFAZ: PID raíz de la
#       interfaz (si faltan, el script puede buscarlos solo; eso no se prueba
#       acá). Backend: Rss y Pss de $PROC_DIR/<pid>/smaps_rollup. Interfaz: suma
#       de Pss del PID raíz y de TODOS sus descendientes (por PPid; Chromium y
#       WebKitGTK usan varios procesos). Imprime:
#       "| <opción> | <backend RSS MB> | <backend PSS MB> | <interfaz PSS MB> | <procesos> | <total MB> | <%> |"
#       total = backend RSS + interfaz PSS; % = total / MemAvailable en reposo,
#       con un decimal y coma ("5,9 %"). MB = kB / 1024.
#       Sin reposo guardado, opción desconocida o PID inexistente: sale con
#       código distinto de 0 y un mensaje en stderr.
#   Puede imprimir otras líneas (encabezado, avisos); la prueba busca la fila exacta.
#
# Datos (testdata/interfaz/proc/):
#   reposo/meminfo: MemTotal 7997440 kB (7810 MB), MemAvailable 6291456 kB (6144 MB).
#   caja/: MemAvailable 5000000 kB (distinta a propósito: el % es contra el reposo).
#     1500 pos-server   Rss 61440 (60 MB)  Pss 51200 (50 MB)
#     2000 chromium     PPid 1     Pss 102400 (100 MB)  ┐
#     2001 chromium     PPid 2000  Pss  51200 ( 50 MB)  ├ árbol: 300 MB, 3 procesos
#     2002 chromium     PPid 2001  Pss 153600 (150 MB)  ┘ (nieto)
#     20000 firefox     PPid 1     Pss 795648 (trampa: "2000" es prefijo de "20000")
#     3000 bash         PPid 20000 (trampa: hijo de 20000, no de 2000)
#     1 systemd         PPid 0
#   Total = 60 + 300 = 360 MB; 360 / 6144 = 5,859… % → "5,9 %".
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRIPT="$RAIZ/scripts/interfaz/medir-ram.sh"
DATOS="$RAIZ/testdata/interfaz/proc"

fallas=0
ok() { printf 'ok    %s\n' "$1"; }
falla() { printf 'FALLA %s\n' "$1"; fallas=$((fallas + 1)); }

if [[ ! -f "$SCRIPT" ]]; then
	echo "FALLA no existe $SCRIPT"
	exit 1
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# Corre el script con el /proc falso indicado. Deja stdout, stderr y código.
correr() {
	local proc="$1"
	shift
	env -i PATH="$PATH" HOME="$TMP/home" LC_ALL=C \
		PROC_DIR="$proc" POS_MEDICION_DIR="$TMP/medicion" "$@" \
		>"$TMP/out" 2>"$TMP/err"
	echo $? >"$TMP/rc"
}
codigo() { cat "$TMP/rc"; }
tiene_fila() { grep -Fxq -- "$1" "$TMP/out"; }

mkdir -p "$TMP/home"
huella() { (cd "$DATOS" && find . -type f -print0 | sort -z | xargs -0 sha256sum); }
HUELLA_ANTES="$(huella)"

# 1. Opción sin reposo guardado → error que nombra "reposo".
correr "$DATOS/caja" POS_PID_BACKEND=1500 POS_PID_INTERFAZ=2000 bash "$SCRIPT" kiosco
if [[ "$(codigo)" != 0 ]] && grep -qi reposo "$TMP/err"; then
	ok "kiosco sin reposo previo: error que pide correr reposo"
else
	falla "kiosco sin reposo previo: esperaba código ≠ 0 y 'reposo' en stderr (código $(codigo))"
fi

# 2. Reposo.
correr "$DATOS/reposo" bash "$SCRIPT" reposo
if [[ "$(codigo)" == 0 ]] && tiene_fila "| reposo | 7810 | 6144 |"; then
	ok "reposo: fila con MemTotal y MemAvailable en MB"
else
	falla "reposo: esperaba código 0 y la fila '| reposo | 7810 | 6144 |'"
	sed 's/^/      /' "$TMP/out" "$TMP/err"
fi

# 3. Kiosco y Tauri: suma de PSS del árbol, RSS del backend, % contra el reposo.
for opcion in kiosco tauri; do
	correr "$DATOS/caja" POS_PID_BACKEND=1500 POS_PID_INTERFAZ=2000 bash "$SCRIPT" "$opcion"
	esperada="| $opcion | 60 | 50 | 300 | 3 | 360 | 5,9 % |"
	if [[ "$(codigo)" == 0 ]] && tiene_fila "$esperada"; then
		ok "$opcion: $esperada"
	else
		falla "$opcion: esperaba código 0 y la fila '$esperada' (código $(codigo))"
		sed 's/^/      /' "$TMP/out" "$TMP/err"
	fi
done

# 4. Interfaz con un solo proceso (sin hijos): 2002 → 150 MB, 1 proceso.
correr "$DATOS/caja" POS_PID_BACKEND=1500 POS_PID_INTERFAZ=2002 bash "$SCRIPT" kiosco
esperada="| kiosco | 60 | 50 | 150 | 1 | 210 | 3,4 % |"
if [[ "$(codigo)" == 0 ]] && tiene_fila "$esperada"; then
	ok "kiosco con un solo proceso: $esperada"
else
	falla "kiosco con un solo proceso: esperaba '$esperada' (código $(codigo))"
	sed 's/^/      /' "$TMP/out" "$TMP/err"
fi

# 5. Errores: opción desconocida y PID inexistente.
correr "$DATOS/caja" POS_PID_BACKEND=1500 POS_PID_INTERFAZ=2000 bash "$SCRIPT" firefox
if [[ "$(codigo)" != 0 ]] && [[ -s "$TMP/err" ]]; then ok "opción desconocida: error"; else falla "opción desconocida: esperaba código ≠ 0 y mensaje"; fi

correr "$DATOS/caja" POS_PID_BACKEND=9999 POS_PID_INTERFAZ=2000 bash "$SCRIPT" kiosco
if [[ "$(codigo)" != 0 ]] && [[ -s "$TMP/err" ]]; then ok "backend inexistente: error"; else falla "backend inexistente: esperaba código ≠ 0 y mensaje"; fi

correr "$DATOS/caja" POS_PID_BACKEND=1500 POS_PID_INTERFAZ=9999 bash "$SCRIPT" tauri
if [[ "$(codigo)" != 0 ]] && [[ -s "$TMP/err" ]]; then ok "interfaz inexistente: error"; else falla "interfaz inexistente: esperaba código ≠ 0 y mensaje"; fi

# 6. No escribe en testdata (el /proc falso queda intacto).
if [[ "$(huella)" != "$HUELLA_ANTES" ]] || [[ -n "$(find "$DATOS" -newer "$TMP/home" -print -quit)" ]]; then
	falla "el script modificó testdata/interfaz"
else
	ok "testdata/interfaz sin cambios"
fi

if ((fallas > 0)); then
	echo "medir-ram: $fallas falla(s)"
	exit 1
fi
echo "medir-ram: todo ok"
