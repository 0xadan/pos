#!/usr/bin/env bash
# Helpers y rutas compartidas para instalación, arranque y actualización del POS.
# Todas las rutas y usuarios son configurables vía POS_* (sin rutas fijas).
set -euo pipefail

POS_USUARIO_SERVICIO="${POS_USUARIO_SERVICIO:-pos}"
POS_USUARIO_CAJA="${POS_USUARIO_CAJA:-caja}"

POS_DIR_OPT="${POS_DIR_OPT:-/opt/pos}"
POS_DIR_RELEASES="${POS_DIR_RELEASES:-$POS_DIR_OPT/releases}"
POS_LINK_ACTUAL="${POS_LINK_ACTUAL:-$POS_DIR_OPT/current}"

POS_DIR_DATOS="${POS_DIR_DATOS:-/var/lib/pos}"
POS_DIR_CONFIG="${POS_DIR_CONFIG:-$POS_DIR_DATOS/config}"
POS_DIR_SECRETOS="${POS_DIR_SECRETOS:-$POS_DIR_DATOS/secretos}"
POS_DIR_BACKUPS="${POS_DIR_BACKUPS:-$POS_DIR_DATOS/backups}"
POS_DIR_SISTEMA="${POS_DIR_SISTEMA:-/etc}"

POS_DIRECCION="${POS_DIRECCION:-127.0.0.1:7070}"
POS_IMPRESORA="${POS_IMPRESORA:-/dev/epson-pos}"
POS_EAN="${POS_EAN:-openfoodfacts}"
POS_LLM="${POS_LLM:-gemini}"
POS_TERMINAL="${POS_TERMINAL:-manual}"
POS_LOG_FORMATO="${POS_LOG_FORMATO:-json}"
POS_INTERFAZ="${POS_INTERFAZ:-tauri}"

POS_SERVICIO="${POS_SERVICIO:-pos.service}"
# Motivo por el que no arrancó el servidor (lo escribe pos-server en RuntimeDirectory).
POS_NO_ARRANCA="${POS_NO_ARRANCA:-/run/pos/no-arranca}"
POS_ROLLBACK_TIMEOUT_SEG="${POS_ROLLBACK_TIMEOUT_SEG:-60}"

pos_info() {
	printf '[pos] %s\n' "$*"
}

pos_aviso() {
	printf '[pos] aviso: %s\n' "$*" >&2
}

pos_error() {
	printf '[pos] error: %s\n' "$*" >&2
}

pos_exportar_entorno() {
	export POS_USUARIO_SERVICIO POS_USUARIO_CAJA \
		POS_DIR_OPT POS_DIR_RELEASES POS_LINK_ACTUAL \
		POS_DIR_DATOS POS_DIR_CONFIG POS_DIR_SECRETOS POS_DIR_BACKUPS POS_DIR_SISTEMA \
		POS_DIRECCION POS_IMPRESORA POS_EAN POS_LLM POS_TERMINAL POS_LOG_FORMATO \
		POS_INTERFAZ POS_SERVICIO POS_ROLLBACK_TIMEOUT_SEG
}

# Modos de ARCA que acepta el backend (POS_ARCA, ADR 0037). El instalador nunca
# elige produccion por su cuenta (T-PC6-17).
pos_validar_modo_arca() {
	local modo="${1:-}"
	case "$modo" in
		homologacion|produccion|falso) return 0 ;;
	esac
	pos_error "Modo de ARCA inválido: '$modo'. Tiene que ser homologacion, produccion o falso."
	return 1
}

# Imprime el POS_ARCA fijado en una unidad systemd instalada (vacío si no hay).
pos_modo_arca_de_unidad() {
	local unidad="$1"
	[[ -f "$unidad" ]] || return 0
	# Acepta también la forma con comillas: Environment="POS_ARCA=produccion".
	sed -n 's/^[[:space:]]*Environment="\{0,1\}POS_ARCA=\(.*\)$/\1/p' "$unidad" | tail -n 1 | tr -d '[:space:]"'
}

# Elige el modo de ARCA para el servicio y lo deja en POS_ARCA_ELEGIDO
# (POS_ARCA_CAMBIADO=1 si la unidad instalada tenía otro).
# Orden: POS_ARCA del entorno, el de la unidad ya instalada, la pregunta (solo con
# terminal; Enter = homologacion) y, sin terminal, homologacion con aviso.
pos_elegir_modo_arca() {
	local unidad="$1"
	local anterior elegido respuesta
	anterior="$(pos_modo_arca_de_unidad "$unidad")"
	if [[ -n "${POS_ARCA:-}" ]]; then
		elegido="$POS_ARCA"
	elif [[ -n "$anterior" ]]; then
		elegido="$anterior"
	elif [[ -t 0 ]]; then
		printf '[pos] Modo de ARCA del servicio: homologacion (facturas de prueba) o produccion.\n' >&2
		printf '[pos] Para facturar de verdad escribí produccion completo. [homologacion]: ' >&2
		respuesta=""
		IFS= read -r respuesta || true
		respuesta="$(printf '%s' "$respuesta" | tr -d '[:space:]')"
		elegido="${respuesta:-homologacion}"
	else
		elegido="homologacion"
		pos_aviso "No elegiste el modo de ARCA: queda homologacion (facturas de prueba). Para producción: POS_ARCA=produccion scripts/instalar.sh"
	fi
	pos_validar_modo_arca "$elegido" || return 1
	POS_ARCA_CAMBIADO=0
	if [[ -n "$anterior" && "$anterior" != "$elegido" ]]; then
		POS_ARCA_CAMBIADO=1
		pos_info "Modo de ARCA: antes $anterior, ahora $elegido."
	else
		pos_info "Modo de ARCA: $elegido."
	fi
	POS_ARCA_ELEGIDO="$elegido"
}

# Ejecuta un comando como el usuario del servicio pasando solo variables POS_*
# no sensibles (nunca secretos ni frases).
pos_correr_como_servicio() {
	pos_exportar_entorno
	local usuario_actual
	usuario_actual="$(id -un 2>/dev/null || echo "")"
	if [[ "$usuario_actual" == "$POS_USUARIO_SERVICIO" ]]; then
		"$@"
		return $?
	fi
	runuser -u "$POS_USUARIO_SERVICIO" -- env \
		"POS_DIR_DATOS=$POS_DIR_DATOS" \
		"POS_DIR_CONFIG=$POS_DIR_CONFIG" \
		"POS_DIR_SECRETOS=$POS_DIR_SECRETOS" \
		"POS_DIR_BACKUPS=$POS_DIR_BACKUPS" \
		"POS_DIRECCION=$POS_DIRECCION" \
		"POS_IMPRESORA=$POS_IMPRESORA" \
		"POS_EAN=$POS_EAN" \
		"POS_LLM=$POS_LLM" \
		"POS_TERMINAL=$POS_TERMINAL" \
		"POS_LOG_FORMATO=$POS_LOG_FORMATO" \
		"$@"
}

pos_propietario_servicio() {
	chown -R "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$@"
}

# Ejecuta systemctl; en start/restart ignora SIGHUP para que en entornos de prueba
# sin daemon systemd real el proceso de fondo sobreviva al cierre de una TTY/PTY.
pos_servicio() {
	local accion="$1"
	shift
	if (($# == 0)); then
		set -- "$POS_SERVICIO"
	fi
	case "$accion" in
		start|restart)
			(
				trap '' HUP
				exec systemctl "$accion" "$@"
			)
			;;
		*)
			systemctl "$accion" "$@"
			;;
	esac
}

# Detiene el servicio solo si está activo; si falla detenerlo, propaga el error.
pos_detener_servicio_si_activo() {
	local servicio="${1:-$POS_SERVICIO}"
	if pos_servicio is-active --quiet "$servicio" 2>/dev/null; then
		pos_servicio stop "$servicio"
	fi
}

# Valida que una versión sea segura como nombre de carpeta (sin traversal ni '/').
pos_validar_version() {
	local ver="${1:-}"
	if [[ -z "$ver" || "$ver" == "." || "$ver" == ".." || "$ver" == */* ]]; then
		pos_error "Versión inválida: '$ver'."
		return 1
	fi
	if [[ ! "$ver" =~ ^[A-Za-z0-9._+-]+$ ]]; then
		pos_error "Versión inválida: '$ver' (solo letras, números, '.', '_', '+' y '-')."
		return 1
	fi
}

# Inspecciona un .tar.gz antes de extraerlo: rechaza rutas absolutas, '..' y symlinks/especiales.
pos_verificar_tarball() {
	local paquete="$1"
	local listado listado_detallado

	listado="$(tar -tzf "$paquete")" || {
		pos_error "No se pudo leer el contenido del paquete: $paquete"
		return 1
	}
	while IFS= read -r entrada; do
		[[ -z "$entrada" ]] && continue
		if [[ "$entrada" == /* || "$entrada" == ".." || "$entrada" == ../* || "$entrada" == */.. || "$entrada" == */../* ]]; then
			pos_error "El paquete contiene una ruta insegura: $entrada"
			return 1
		fi
	done <<<"$listado"

	listado_detallado="$(tar -tvzf "$paquete")" || {
		pos_error "No se pudieron verificar las entradas del paquete: $paquete"
		return 1
	}
	while IFS= read -r linea; do
		[[ -z "$linea" ]] && continue
		if [[ "$linea" =~ ^l || ! "$linea" =~ ^[-d] ]]; then
			pos_error "El paquete contiene una entrada no permitida (symlink o tipo especial): $linea"
			return 1
		fi
	done <<<"$listado_detallado"
}

# Clave pública con la que se comprueban los paquetes (ADR 0138). La pone instalar.sh y es de root: no va en la
# carpeta de datos, que es del usuario del servicio.
pos_clave_firma() {
	printf '%s\n' "$POS_DIR_SISTEMA/pos/firma-actualizaciones.pub"
}

# Dice si un pos-server conoce verificar-paquete (uno de antes de la firma contesta con la ayuda general).
pos_sabe_verificar() {
	local salida
	[[ -f "$1" && -x "$1" ]] || return 1
	salida="$("$1" verificar-paquete 2>&1 || true)"
	[[ "$salida" == *"Uso: pos-server verificar-paquete "* ]]
}

# Del usuario que instala (root en la PC del local), sin permiso de escritura para nadie más y sin ser un enlace.
pos_solo_de_root() {
	local ruta="$1" modo
	[[ -e "$ruta" && ! -L "$ruta" ]] || return 1
	[[ "$(stat -c '%u' "$ruta")" == "$EUID" ]] || return 1
	modo="$(stat -c '%a' "$ruta")"
	(((8#$modo & 8#022) == 0))
}

# El programa con el que se comprueban las firmas: el activo y, si es uno de antes de la firma (tras volver atrás), el de
# otra versión guardada en una carpeta que solo root puede escribir.
pos_programa_que_verifica() {
	local dir
	if pos_sabe_verificar "$POS_LINK_ACTUAL/pos-server"; then
		printf '%s\n' "$POS_LINK_ACTUAL/pos-server"
		return 0
	fi
	pos_solo_de_root "$POS_DIR_RELEASES" || return 1
	for dir in "$POS_DIR_RELEASES"/*; do
		if pos_solo_de_root "$dir" && pos_solo_de_root "$dir/pos-server" && pos_sabe_verificar "$dir/pos-server"; then
			printf '%s\n' "$dir/pos-server"
			return 0
		fi
	done
	return 1
}

# Comprueba la firma de un paquete con la clave instalada, siempre con un programa que ya está en la PC.
pos_verificar_firma() {
	local paquete="$1" firma="$2" programa
	programa="$(pos_programa_que_verifica)" || {
		pos_error "Ninguna versión instalada en esta PC sabe comprobar firmas. No se instaló nada. No sigas a mano: llamá a quien mantiene el sistema (runbook «actualizaciones-firmadas»)."
		return 1
	}
	"$programa" verificar-paquete --publica "$(pos_clave_firma)" "$paquete" "$firma" || {
		pos_error "La firma del paquete no se pudo comprobar. No se instaló nada."
		return 1
	}
}

# Con la clave instalada no se vuelve a un paquete viejo, aunque esté bien firmado (ADR 0138). Se compara cuándo se armó
# cada uno (archivo ARMADO): el nombre de la versión sale de git describe y no se puede ordenar.
pos_comprobar_armado() {
	local raiz_nueva="$1" release_hoy="$2" nuevo hoy
	nuevo="$(tr -d '\r\n' <"$raiz_nueva/ARMADO" 2>/dev/null || true)"
	hoy="$(tr -d '\r\n' <"$release_hoy/ARMADO" 2>/dev/null || true)"
	if [[ ! "$nuevo" =~ ^[0-9]{14}$ ]]; then
		pos_error "El paquete no dice cuándo se armó. Armalo de nuevo con empaquetar-release.sh. No se instaló nada."
		return 1
	fi
	if [[ "$hoy" =~ ^[0-9]{14}$ ]] && ((10#$nuevo < 10#$hoy)); then
		pos_error "El paquete (versión $(tr -d '\r\n' <"$raiz_nueva/VERSION" 2>/dev/null || true)) es más viejo que la versión de hoy ($(tr -d '\r\n' <"$release_hoy/VERSION" 2>/dev/null || true)). No se instaló nada. Para volver atrás está volver-atras.sh."
		return 1
	fi
}

# Un archivo de clave pública sirve si tiene al menos una línea «pos-ed25519 <32 bytes en base64>» y nada raro.
pos_validar_publica() {
	local linea hay=0
	while IFS= read -r linea || [[ -n "$linea" ]]; do
		linea="${linea%$'\r'}"
		[[ "$linea" =~ ^[[:space:]]*(#.*)?$ ]] && continue
		[[ "$linea" =~ ^[[:space:]]*pos-ed25519[[:space:]]+[A-Za-z0-9+/]{43}=[[:space:]]*$ ]] || return 1
		hay=1
	done <"$1"
	((hay == 1))
}

# Copia a un temporal y después mv: el destino puede ser el guion que está corriendo (M180).
pos_copiar_reemplazando() {
	local origen="$1" destino="$2" modo="$3" tmp
	mkdir -p "$(dirname "$destino")" || return 1
	tmp="$(mktemp "$(dirname "$destino")/.nuevo-XXXXXX")" || return 1
	if ! { cp "$origen" "$tmp" && chmod "$modo" "$tmp" && mv -f "$tmp" "$destino"; }; then
		rm -f "$tmp"
		return 1
	fi
}

# Un argumento listo para copiar y pegar en la terminal.
pos_entre_comillas() {
	local texto="$1" comilla="'\\''"
	printf "'%s'" "${texto//\'/$comilla}"
}

# Verifica un archivo contra su archivo .sha256.
pos_verificar_sha256() {
	local archivo="$1"
	local archivo_sha="$2"
	[[ -f "$archivo" ]] || { pos_error "No existe el paquete: $archivo"; return 1; }
	[[ -f "$archivo_sha" ]] || { pos_error "Falta el archivo de verificación: $archivo_sha"; return 1; }

	local esperado actual
	esperado="$(awk 'NR==1 {print tolower($1)}' "$archivo_sha")"
	if [[ ! "$esperado" =~ ^[0-9a-f]{64}$ ]]; then
		pos_error "El archivo $archivo_sha no tiene una suma SHA-256 válida."
		return 1
	fi
	actual="$(sha256sum "$archivo" | awk '{print tolower($1)}')"
	if [[ "$actual" != "$esperado" ]]; then
		pos_error "La suma SHA-256 de $archivo no coincide. Descarga o archivo dañado."
		return 1
	fi
}

# Consulta GET http://<addr>/salud y verifica estado=="ok" y opcionalmente version.
pos_consultar_salud() {
	local direccion="$1"
	local version_esperada="${2:-}"
	python3 -I - "$direccion" "$version_esperada" <<'PY'
import json, sys, urllib.request

addr = sys.argv[1]
ver = sys.argv[2]
url = f"http://{addr}/salud"
try:
    with urllib.request.urlopen(url, timeout=1.5) as r:
        if r.status != 200:
            sys.exit(1)
        data = json.loads(r.read().decode("utf-8"))
        if data.get("estado") != "ok":
            sys.exit(1)
        if ver and data.get("version") != ver:
            sys.exit(1)
        sys.exit(0)
except Exception:
    sys.exit(1)
PY
}

# Espera hasta <timeout_seg> a que /salud responda ok (y version si se indica).
pos_esperar_salud() {
	local direccion="$1"
	local timeout_seg="${2:-30}"
	local version_esperada="${3:-}"
	python3 -I - "$direccion" "$timeout_seg" "$version_esperada" <<'PY'
import json, sys, time, urllib.request

addr = sys.argv[1]
timeout = float(sys.argv[2])
ver = sys.argv[3]
url = f"http://{addr}/salud"
deadline = time.monotonic() + timeout
while time.monotonic() < deadline:
    try:
        with urllib.request.urlopen(url, timeout=1.5) as r:
            if r.status == 200:
                data = json.loads(r.read().decode("utf-8"))
                if data.get("estado") == "ok" and (not ver or data.get("version") == ver):
                    sys.exit(0)
    except Exception:
        pass
    time.sleep(0.2)
sys.exit(1)
PY
}

# Sustituye placeholders __CLAVE__ en una plantilla y escribe destino de forma atómica.
pos_render_plantilla() {
	local plantilla="$1"
	local destino="$2"
	shift 2
	python3 -I - "$plantilla" "$destino" "$@" <<'PY'
import os, sys, tempfile

plantilla, destino = sys.argv[1], sys.argv[2]
pares = sys.argv[3:]
with open(plantilla, "r", encoding="utf-8") as f:
    contenido = f.read()
for par in pares:
    clave, valor = par.split("=", 1)
    contenido = contenido.replace(clave, valor)
os.makedirs(os.path.dirname(destino), exist_ok=True)
fd, tmp = tempfile.mkstemp(dir=os.path.dirname(destino), prefix=".tmp-")
try:
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        f.write(contenido)
    os.chmod(tmp, 0o644)
    os.replace(tmp, destino)
except Exception:
    if os.path.exists(tmp):
        os.unlink(tmp)
    raise
PY
}

pos_leer_metadata_actualizacion() {
	local clave="$1"
	local archivo="$POS_DIR_DATOS/.ultima-actualizacion"
	[[ -f "$archivo" ]] || return 1
	python3 -I - "$archivo" "$clave" <<'PY'
import json, sys
with open(sys.argv[1], "r", encoding="utf-8") as f:
    data = json.load(f)
val = data.get(sys.argv[2], "")
if not isinstance(val, str) or not val:
    sys.exit(1)
print(val)
PY
}

pos_guardar_metadata_actualizacion() {
	local version_anterior="$1"
	local release_anterior="$2"
	local version_nueva="$3"
	local release_nueva="$4"
	local backup="$5"
	local archivo="$POS_DIR_DATOS/.ultima-actualizacion"
	python3 -I - "$archivo" "$version_anterior" "$release_anterior" "$version_nueva" "$release_nueva" "$backup" <<'PY'
import datetime, json, os, sys, tempfile

destino, va, ra, vn, rn, bkp = sys.argv[1:7]
data = {
    "version_anterior": va,
    "release_anterior": ra,
    "version_nueva": vn,
    "release_nueva": rn,
    "backup": bkp,
    "fecha_utc": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
}
fd, tmp = tempfile.mkstemp(dir=os.path.dirname(destino), prefix=".meta-")
try:
    with os.fdopen(fd, "w", encoding="utf-8") as f:
        json.dump(data, f, ensure_ascii=False, indent=2)
        f.write("\n")
    os.chmod(tmp, 0o600)
    os.replace(tmp, destino)
except Exception:
    if os.path.exists(tmp):
        os.unlink(tmp)
    raise
PY
	chown "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$archivo" 2>/dev/null || true
}
