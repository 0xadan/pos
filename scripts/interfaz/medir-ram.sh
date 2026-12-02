#!/usr/bin/env bash
# Mide la RAM de la caja para el ADR 0001 (RNF-02: backend ≤ 100 MB de RSS y
# backend + interfaz ≤ 50 % de la RAM libre con el sistema en reposo).
# Hueco 8a: PSS sumado de todos los procesos de la interfaz (Chromium y
# WebKitGTK usan varios), RSS y PSS del backend, "RAM libre en reposo" =
# MemAvailable. Lee /proc/<pid>/smaps_rollup (sin smem). T-PC1-08 (b).
#
# Uso:
#   medir-ram.sh reposo          recién iniciada la sesión, sin otras apps
#   medir-ram.sh kiosco|tauri    con la caja abierta en #/prueba-ram
#
# Variables:
#   POS_MEDICION_DIR   carpeta de la medición (por defecto ~/pos-medicion):
#                      guarda MemAvailable del reposo y suma cada fila a
#                      filas.md para copiarlas al ADR.
#   POS_PID_BACKEND    PID del backend; si falta, se busca el proceso pos-server.
#   POS_PID_INTERFAZ   PID raíz de la interfaz; si falta: en kiosco, el PID que
#                      guardó kiosco.sh o el Chromium raíz; en tauri, pos-caja.
#   PROC_DIR           por defecto /proc (las pruebas usan uno falso).
#
# Filas (MB = kB / 1024, redondeado):
#   | reposo | <MemTotal MB> | <MemAvailable MB> |
#   | <opción> | <backend RSS> | <backend PSS> | <interfaz PSS> | <procesos> | <total> | <x,y %> |
#   total = RSS del backend + PSS de la interfaz; % contra MemAvailable del reposo.
set -euo pipefail

PROC_DIR="${PROC_DIR:-/proc}"
MEDICION="${POS_MEDICION_DIR:-${HOME:-.}/pos-medicion}"
ARCHIVO_REPOSO="$MEDICION/reposo-memavailable-kb"
FILAS="$MEDICION/filas.md"

error() {
	printf 'medir-ram: %s\n' "$*" >&2
	exit 1
}

# Valor en kB de un campo "Nombre:   123 kB" de un archivo.
campo_kb() {
	local archivo="$1" nombre="$2" v
	[[ -r "$archivo" ]] || return 1
	v="$(awk -v n="$nombre:" '$1 == n { print $2; exit }' "$archivo")"
	[[ "$v" =~ ^[0-9]+$ ]] || return 1
	printf '%s\n' "$v"
}

mb() { awk -v k="$1" 'BEGIN { printf "%d\n", k / 1024 + 0.5 }'; }

guardar_fila() {
	mkdir -p "$MEDICION"
	printf '%s\n' "$1" >>"$FILAS"
	printf '%s\n' "$1"
}

# PIDs con ese nombre de proceso (comm), uno por línea.
pids_con_nombre() {
	local d n
	for d in "$PROC_DIR"/[0-9]*; do
		[[ -r "$d/comm" ]] || continue
		n="$(<"$d/comm")"
		for nombre in "$@"; do
			if [[ "$n" == "$nombre" ]]; then
				printf '%s\n' "${d##*/}"
				break
			fi
		done
	done
}

ppid_de() { awk '$1 == "PPid:" { print $2; exit }' "$PROC_DIR/$1/status" 2>/dev/null; }

comm_de() { [[ -r "$PROC_DIR/$1/comm" ]] && cat "$PROC_DIR/$1/comm"; }

# Uno solo, o error con lo que hay que pasar a mano.
unico() {
	local que="$1" variable="$2" lista="$3" cuantos
	cuantos="$(printf '%s' "$lista" | grep -c . || true)"
	if [[ "$cuantos" == 0 ]]; then
		error "no encontré $que; pasalo con $variable=<pid>"
	elif [[ "$cuantos" != 1 ]]; then
		error "hay más de un proceso de $que ($(printf '%s' "$lista" | tr '\n' ' ')); elegí uno con $variable=<pid>"
	fi
	printf '%s\n' "$lista"
}

buscar_backend() {
	unico "el backend (pos-server)" POS_PID_BACKEND "$(pids_con_nombre pos-server)"
}

NAVEGADORES=(chromium chromium-browse chrome)

buscar_interfaz() {
	local opcion="$1" pid raices=""
	if [[ "$opcion" == tauri ]]; then
		unico "la interfaz Tauri (pos-caja)" POS_PID_INTERFAZ "$(pids_con_nombre pos-caja)"
		return
	fi
	if [[ -r "$MEDICION/kiosco.pid" ]]; then
		pid="$(<"$MEDICION/kiosco.pid")"
		if [[ "$pid" =~ ^[0-9]+$ ]] && [[ -d "$PROC_DIR/$pid" ]]; then
			printf '%s\n' "$pid"
			return
		fi
	fi
	# Chromium raíz: un proceso del navegador cuyo padre no lo es.
	for pid in $(pids_con_nombre "${NAVEGADORES[@]}"); do
		local padre
		padre="$(comm_de "$(ppid_de "$pid")" 2>/dev/null || true)"
		local es_hijo=0
		for n in "${NAVEGADORES[@]}"; do [[ "$padre" == "$n" ]] && es_hijo=1; done
		((es_hijo)) || raices+="$pid"$'\n'
	done
	unico "el Chromium del kiosco" POS_PID_INTERFAZ "$raices"
}

# El PID y todos sus descendientes (por PPid), uno por línea.
arbol() {
	awk -v raiz="$1" '
		FNR == 1 { pid = FILENAME; sub(/\/status$/, "", pid); sub(/.*\//, "", pid) }
		$1 == "PPid:" { padre[pid] = $2 }
		END {
			cola[1] = raiz; n = 1; i = 1
			while (i <= n) {
				p = cola[i++]; print p
				for (h in padre) if (padre[h] == p && !(h in visto)) { visto[h] = 1; cola[++n] = h }
			}
		}' "$PROC_DIR"/[0-9]*/status
}

medir_reposo() {
	local total disponible
	total="$(campo_kb "$PROC_DIR/meminfo" MemTotal)" || error "no pude leer MemTotal de $PROC_DIR/meminfo"
	disponible="$(campo_kb "$PROC_DIR/meminfo" MemAvailable)" || error "no pude leer MemAvailable de $PROC_DIR/meminfo"
	mkdir -p "$MEDICION"
	printf '%s\n' "$disponible" >"$ARCHIVO_REPOSO"
	echo "| Momento | RAM total (MB) | RAM libre (MemAvailable, MB) |"
	guardar_fila "| reposo | $(mb "$total") | $(mb "$disponible") |"
}

medir_opcion() {
	local opcion="$1" reposo backend interfaz rss pss_b pss_i=0 procesos=0 pid v total pct
	[[ -r "$ARCHIVO_REPOSO" ]] || error "falta la medición en reposo: corré primero '$0 reposo'"
	reposo="$(<"$ARCHIVO_REPOSO")"
	[[ "$reposo" =~ ^[1-9][0-9]*$ ]] || error "la medición en reposo está dañada: corré de nuevo '$0 reposo'"

	backend="${POS_PID_BACKEND:-$(buscar_backend)}"
	[[ "$backend" =~ ^[0-9]+$ ]] || error "POS_PID_BACKEND no es un número"
	rss="$(campo_kb "$PROC_DIR/$backend/smaps_rollup" Rss)" || error "no existe el proceso del backend $backend (o no lo puedo leer)"
	pss_b="$(campo_kb "$PROC_DIR/$backend/smaps_rollup" Pss)" || error "no pude leer el PSS del backend $backend"

	interfaz="${POS_PID_INTERFAZ:-$(buscar_interfaz "$opcion")}"
	[[ "$interfaz" =~ ^[0-9]+$ ]] || error "POS_PID_INTERFAZ no es un número"
	[[ -d "$PROC_DIR/$interfaz" ]] || error "no existe el proceso de la interfaz $interfaz"
	for pid in $(arbol "$interfaz"); do
		# Un proceso que terminó entre medio se saltea.
		v="$(campo_kb "$PROC_DIR/$pid/smaps_rollup" Pss)" || continue
		pss_i=$((pss_i + v))
		procesos=$((procesos + 1))
	done
	((procesos > 0)) || error "no pude leer la memoria de la interfaz $interfaz"

	total=$((rss + pss_i))
	pct="$(awk -v t="$total" -v r="$reposo" 'BEGIN { x = sprintf("%.1f", t * 100 / r); sub(/\./, ",", x); print x }')"
	echo "| Opción | Backend RSS (MB) | Backend PSS (MB) | Interfaz PSS (MB) | Procesos | Total (MB) | % de la RAM libre |"
	guardar_fila "| $opcion | $(mb "$rss") | $(mb "$pss_b") | $(mb "$pss_i") | $procesos | $(mb "$total") | $pct % |"
	if ((rss > 100 * 1024)); then echo "Aviso: el backend pasa los 100 MB de RSS (RNF-02)." >&2; fi
	if ((total * 2 > reposo)); then echo "Aviso: backend + interfaz pasan el 50 % de la RAM libre (RNF-02)." >&2; fi
	return 0
}

case "${1:-}" in
reposo) medir_reposo ;;
kiosco | tauri) medir_opcion "$1" ;;
*) error "uso: $0 reposo|kiosco|tauri" ;;
esac
