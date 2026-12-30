#!/usr/bin/env bash
# Pruebas de instalación, primer arranque, empaquetado, actualización, rollback
# automático (CP-33), vuelta atrás manual y restauración en PC nueva (T-PC1-26):
# RF-26, RF-74, RN-21, RNF-04, RNF-05, RNF-11, RNF-15, RNF-16, CP-33, CP-46 @PC-1.
#
# Sin root, sin systemd real, sin impresora real, sin tocar /var/lib/pos ni /opt/pos.
set -euo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PIN_PRUEBA="1234"
FRASE_PRUEBA="frase secreta el molino 2026"
CONTRASENA_FIRMA="clave de firma de prueba"

TMP="$(mktemp -d)"
# Nunca la clave de firma de quien corre las pruebas: cada bloque que firma crea la suya.
export POS_FIRMA_CLAVE="$TMP/sin-clave-de-firma"
cleanup() {
	set +e
	while IFS= read -r pidfile; do
		local pid
		pid="$(cat "$pidfile" 2>/dev/null || true)"
		if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
			kill -TERM "$pid" 2>/dev/null || true
			for _ in $(seq 1 20); do
				kill -0 "$pid" 2>/dev/null || break
				sleep 0.1
			done
			kill -0 "$pid" 2>/dev/null && kill -KILL "$pid" 2>/dev/null || true
		fi
	done < <(find "$TMP" -name 'pos-server.pid' 2>/dev/null || true)
	rm -rf "$TMP"
}
trap cleanup EXIT

fallas=0
ok() { printf 'ok    %s\n' "$1"; }
falla() { printf 'FALLA %s\n' "$1" >&2; fallas=$((fallas + 1)); }

BIN_N="$TMP/build/pos-server-0.1.0"
BIN_N1="$TMP/build/pos-server-0.2.0"

compilar_binarios() {
	mkdir -p "$TMP/build"
	(
		cd "$RAIZ/backend"
		CGO_ENABLED=0 go build -ldflags "-X main.version=0.1.0" -o "$BIN_N" ./cmd/server
		CGO_ENABLED=0 go build -ldflags "-X main.version=0.2.0" -o "$BIN_N1" ./cmd/server
	)
}

# Por debajo de los puertos que reparte el sistema (32768 en adelante): las pruebas de Go, que corren a la vez, usan
# esos, y podrían tomar el elegido antes de que arranque el servidor.
puerto_libre() {
	python3 -c '
import random, socket
for p in random.sample(range(20000, 32000), 50):
    with socket.socket() as s:
        try:
            s.bind(("127.0.0.1", p))
        except OSError:
            continue
    print(p)
    break
else:
    raise SystemExit("sin puerto libre")'
}

esperar_salud() {
	local addr="$1"
	local ver="${2:-}"
	python3 - "$addr" "$ver" <<'PY'
import json, sys, time, urllib.request

addr = sys.argv[1]
ver_esperada = sys.argv[2]
url = f"http://{addr}/salud"
deadline = time.monotonic() + 15.0
ultimo = ""
while time.monotonic() < deadline:
    try:
        with urllib.request.urlopen(url, timeout=1.0) as r:
            body = r.read().decode("utf-8")
            data = json.loads(body)
            if r.status == 200 and data.get("estado") == "ok":
                if not ver_esperada or data.get("version") == ver_esperada:
                    sys.exit(0)
            ultimo = f"status={r.status} body={body}"
    except Exception as e:
        ultimo = str(e)
    time.sleep(0.1)
sys.stderr.write(f"timeout esperando {url} (version={ver_esperada!r}): {ultimo}\n")
sys.exit(1)
PY
}

correr_pty() {
	# Uso: correr_pty <timeout_seg> <salida_log> <pasos_json> -- <cmd...>
	python3 - "$@" <<'PY'
import errno, json, os, pty, re, select, signal, subprocess, sys, termios, time

timeout_seg = float(sys.argv[1])
log_path = sys.argv[2]
pasos = json.loads(sys.argv[3])
assert sys.argv[4] == "--"
cmd = sys.argv[5:]

master, slave = pty.openpty()
proc = subprocess.Popen(
    cmd,
    stdin=slave,
    stdout=slave,
    stderr=slave,
    close_fds=True,
    start_new_session=True,
)
os.close(slave)

def esperar_sin_eco():
    # El texto sale un instante antes de apagar el eco: contestar en ese hueco mostraría el PIN o la frase, cosa que
    # a una persona no le pasa. Las preguntas con eco siguen después de 2 s.
    fin = time.monotonic() + 2
    while termios.tcgetattr(master)[3] & termios.ECHO and time.monotonic() < fin:
        time.sleep(0.005)

buf = b""
salida_total = bytearray()
idx = 0
deadline = time.monotonic() + timeout_seg

try:
    while True:
        restante = deadline - time.monotonic()
        if restante <= 0:
            os.killpg(proc.pid, signal.SIGKILL)
            raise TimeoutError(f"timeout PTY en {' '.join(cmd)}; paso={idx}; salida:\n{salida_total.decode('utf-8', 'replace')}")
        rlist, _, _ = select.select([master], [], [], min(0.2, restante))
        if master in rlist:
            try:
                chunk = os.read(master, 4096)
            except OSError as e:
                if e.errno == errno.EIO:
                    break
                raise
            if not chunk:
                break
            salida_total.extend(chunk)
            buf += chunk
            texto = buf.decode("utf-8", "replace")
            while idx < len(pasos):
                patron, resp = pasos[idx]
                m = re.search(patron, texto)
                if not m:
                    break
                esperar_sin_eco()
                os.write(master, (resp + "\n").encode("utf-8"))
                texto = texto[m.end():]
                buf = texto.encode("utf-8")
                idx += 1
        elif proc.poll() is not None:
            # Drenar remanente
            while True:
                r2, _, _ = select.select([master], [], [], 0.05)
                if master not in r2:
                    break
                try:
                    c2 = os.read(master, 4096)
                except OSError:
                    break
                if not c2:
                    break
                salida_total.extend(c2)
            break
    rc = proc.wait(timeout=5)
finally:
    os.close(master)

with open(log_path, "wb") as f:
    f.write(salida_total)

if idx < len(pasos):
    sys.stderr.write(f"faltaron pasos PTY ({idx}/{len(pasos)}), rc={rc}, salida:\n{salida_total.decode('utf-8', 'replace')}\n")
sys.exit(rc)
PY
}

sembrar_venta_http() {
	local addr="$1"
	local pin="$2"
	python3 - "$addr" "$pin" <<'PY'
import http.cookiejar, json, sys, urllib.request

addr, pin = sys.argv[1], sys.argv[2]
cj = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))
origin = f"http://{addr}"

def req(method, path, body=None):
    data = None if body is None else json.dumps(body).encode("utf-8")
    r = urllib.request.Request(f"{origin}{path}", data=data, method=method)
    r.add_header("Origin", origin)
    if data is not None:
        r.add_header("Content-Type", "application/json")
    with opener.open(r, timeout=5) as resp:
        raw = resp.read().decode("utf-8")
        return resp.status, json.loads(raw) if raw else None

s, _ = req("POST", "/api/sesion/emparejar", {"pin": pin})
assert s == 200, s
s, _ = req("POST", "/api/caja/turno/apertura", {"fondo_fijo_centavos": 2000000})
assert s == 201, s
s, _ = req("POST", "/api/caja/ticket/producto-rapido", {
    "codigo": "7799001000011",
    "nombre": "Aceite N",
    "precio_venta_centavos": 113000,
    "categoria_id": 1,
})
assert s in (200, 201), s
s, cobro = req("POST", "/api/caja/ticket/cobrar", {
    "pagos": [{"medio": "EFECTIVO", "monto_centavos": 113000, "efectivo_recibido_centavos": 113000}],
})
assert s == 200, s
vid = cobro["venta"]["id"]
assert vid > 0
print(vid)
PY
}

verificar_venta_http() {
	local addr="$1"
	local pin="$2"
	local venta_id="$3"
	local total_esperado="$4"
	python3 - "$addr" "$pin" "$venta_id" "$total_esperado" <<'PY'
import http.cookiejar, json, sys, urllib.request

addr, pin, vid, total = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])
cj = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))
origin = f"http://{addr}"

def req(method, path, body=None):
    data = None if body is None else json.dumps(body).encode("utf-8")
    r = urllib.request.Request(f"{origin}{path}", data=data, method=method)
    r.add_header("Origin", origin)
    if data is not None:
        r.add_header("Content-Type", "application/json")
    with opener.open(r, timeout=5) as resp:
        raw = resp.read().decode("utf-8")
        return resp.status, json.loads(raw) if raw else None

s, _ = req("POST", "/api/sesion/emparejar", {"pin": pin})
assert s == 200, s
s, det = req("GET", f"/api/ventas/{vid}")
assert s == 200, s
assert det["venta"]["total_final_centavos"] == total, det
assert det["venta"]["estado"] == "Confirmada", det
PY
}

crear_stubs() {
	local dir_stubs="$1"
	local dir_estado="$2"
	local log_stubs="$3"
	mkdir -p "$dir_stubs" "$dir_estado/users"
	: >"$log_stubs"

	cat >"$dir_stubs/id" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "id $*" >>"$STUB_LOG"
user=""
solo_u=0
solo_g=0
for a in "$@"; do
	case "$a" in
		-u) solo_u=1 ;;
		-G|-g|-n|-Gn|-nG) solo_g=1 ;;
		-*) ;;
		*) user="$a" ;;
	esac
done
if [[ -z "$user" ]]; then
	[[ "$*" == "-un" ]] && echo "${STUB_USUARIO:-root}" || echo "0"
	exit 0
fi
if [[ ! -f "$STUB_STATE/users/$user" ]]; then
	echo "id: '$user': no such user" >&2
	exit 1
fi
if ((solo_g == 1)); then
	cat "$STUB_STATE/users/$user"
else
	echo "1001"
fi
STUB

	cat >"$dir_stubs/useradd" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "useradd $*" >>"$STUB_LOG"
grupos=""
ultimo=""
esperar_g=0
esperar_s=0
for a in "$@"; do
	if ((esperar_g == 1)); then grupos="$a"; esperar_g=0; continue; fi
	if ((esperar_s == 1)); then esperar_s=0; continue; fi
	case "$a" in
		-G) esperar_g=1 ;;
		-s|-d|-c|-g|-u) esperar_s=1 ;;
		-*) ;;
		*) ultimo="$a" ;;
	esac
done
printf '%s\n' "${grupos//,/ }" >"$STUB_STATE/users/$ultimo"
STUB

	cat >"$dir_stubs/usermod" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "usermod $*" >>"$STUB_LOG"
grupos=""
ultimo=""
esperar_g=0
for a in "$@"; do
	if ((esperar_g == 1)); then grupos="$a"; esperar_g=0; continue; fi
	case "$a" in
		-aG|-G) esperar_g=1 ;;
		-*) ;;
		*) ultimo="$a" ;;
	esac
done
if [[ -n "$ultimo" && -f "$STUB_STATE/users/$ultimo" ]]; then
	actual="$(cat "$STUB_STATE/users/$ultimo")"
	printf '%s %s\n' "$actual" "${grupos//,/ }" >"$STUB_STATE/users/$ultimo"
fi
STUB

	for cmd in chown udevadm timedatectl; do
		cat >"$dir_stubs/$cmd" <<STUB
#!/usr/bin/env bash
set -euo pipefail
echo "$cmd \$*" >>"\$STUB_LOG"
STUB
	done

	cat >"$dir_stubs/xfconf-query" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "xfconf-query $*" >>"$STUB_LOG"
atajos="$STUB_STATE/xfce-atajos"
if [[ "${STUB_XFCONF_RC:-0}" == 0 && "$*" == "-c xfce4-keyboard-shortcuts "* && -f "$atajos" ]]; then
	case "$3" in
		-l) cat "$atajos" ;;
		-r) grep -vxF -- "$5" "$atajos" >"$atajos.nuevo" || true; mv "$atajos.nuevo" "$atajos" ;;
	esac
fi
exit "${STUB_XFCONF_RC:-0}"
STUB

	cat >"$dir_stubs/lpstat" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "lpstat $*" >>"$STUB_LOG"
if [[ -n "${STUB_LPSTAT_OUT:-}" ]]; then
	printf '%s\n' "$STUB_LPSTAT_OUT"
fi
STUB

	cat >"$dir_stubs/lsmod" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "lsmod $*" >>"$STUB_LOG"
printf '%b\n' "${STUB_LSMOD_OUT:-Module                  Size  Used by\nusblp                  28672  0}"
STUB

	cat >"$dir_stubs/dconf" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "dconf $*" >>"$STUB_LOG"
if [[ "${1:-}" == "load" ]]; then
	cat >>"$STUB_LOG"
fi
STUB

	cat >"$dir_stubs/runuser" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "runuser $*" >>"$STUB_LOG"
while (($# > 0)); do
	case "$1" in
		-u|-s|-g|-G) shift 2 ;;
		--) shift; break ;;
		-*) shift ;;
		*) break ;;
	esac
done
exec "$@"
STUB

	cat >"$dir_stubs/systemctl" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "systemctl $*" >>"$STUB_LOG"
if [[ "${STUB_SYSTEMCTL_REAL_POS:-0}" != "1" ]]; then
	exit 0
fi

accion="${1:-}"
servicio="${2:-}"
pidfile="$STUB_STATE/pos-server.pid"
logfile="$STUB_STATE/pos-server.log"

parar_pos() {
	if [[ -f "$pidfile" ]]; then
		local pid
		pid="$(cat "$pidfile" 2>/dev/null || true)"
		if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
			kill -TERM "$pid" 2>/dev/null || true
			for _ in $(seq 1 50); do
				kill -0 "$pid" 2>/dev/null || break
				sleep 0.1
			done
			kill -0 "$pid" 2>/dev/null && kill -KILL "$pid" 2>/dev/null || true
		fi
		rm -f "$pidfile"
	fi
}

arrancar_pos() {
	parar_pos
	"$POS_LINK_ACTUAL/pos-server" </dev/null >>"$logfile" 2>&1 &
	echo $! >"$pidfile"
}

case "$accion" in
	daemon-reload|enable)
		exit 0
		;;
	start|restart)
		arrancar_pos
		;;
	stop)
		parar_pos
		;;
	is-active)
		quiet=0
		for a in "$@"; do [[ "$a" == "--quiet" ]] && quiet=1; done
		if [[ -f "$pidfile" ]]; then
			pid="$(cat "$pidfile" 2>/dev/null || true)"
			if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
				((quiet == 0)) && echo "active"
				exit 0
			fi
		fi
		((quiet == 0)) && echo "inactive"
		exit 3
		;;
	*)
		exit 0
		;;
esac
STUB

	chmod +x "$dir_stubs"/*
}

preparar_entorno() {
	local base="$1"
	local puerto="${2:-7070}"
	local real_pos="${3:-0}"

	mkdir -p "$base/stubs" "$base/estado"
	crear_stubs "$base/stubs" "$base/estado" "$base/stubs.log"

	export PATH="$base/stubs:$PATH"
	export STUB_STATE="$base/estado"
	export STUB_LOG="$base/stubs.log"
	export STUB_SYSTEMCTL_REAL_POS="$real_pos"
	export STUB_LPSTAT_OUT=""
	export POS_USUARIO_SERVICIO="pos"
	export POS_USUARIO_CAJA="caja"
	export POS_DIR_OPT="$base/opt/pos"
	export POS_DIR_RELEASES="$base/opt/pos/releases"
	export POS_LINK_ACTUAL="$base/opt/pos/current"
	export POS_DIR_DATOS="$base/var/lib/pos"
	export POS_DIR_CONFIG="$base/var/lib/pos/config"
	export POS_DIR_SECRETOS="$base/var/lib/pos/secretos"
	export POS_DIR_BACKUPS="$base/var/lib/pos/backups"
	export POS_DIR_SISTEMA="$base/etc"
	export POS_DIRECCION="127.0.0.1:$puerto"
	export POS_IMPRESORA="falso"
	export POS_EAN="falso"
	export POS_LLM="falso"
	export POS_TERMINAL="falso"
	export POS_LOG_FORMATO="json"
	export POS_BINARIO="$BIN_N"
	unset POS_ARCA
}

exigir_scripts() {
	for s in "$@"; do
		if [[ ! -x "$RAIZ/$s" && ! -f "$RAIZ/$s" ]]; then
			echo "falta script: $s" >&2
			return 1
		fi
	done
}

# RF-26 RNF-04 RNF-05 RNF-15 RNF-16 CP-46 @PC-1
test_instalar_idempotente_sistema() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/mint/comun.sh \
		scripts/mint/pos.service \
		scripts/mint/99-epson-pos.rules \
		scripts/mint/50-pos-autologin.conf \
		scripts/mint/pos-caja.desktop \
		scripts/mint/iniciar-caja.sh \
		scripts/mint/configurar-escritorio.sh \
		scripts/mint/verificar-cups.sh

	local base="$TMP/t1"
	preparar_entorno "$base" 7070 0
	unset POS_DIRECCION
	export POS_IMPRESORA="/dev/epson-pos"

	bash "$RAIZ/scripts/instalar.sh"

	# Usuarios pos (grupos lp, dialout) y caja
	[[ -f "$STUB_STATE/users/pos" ]] || { echo "no se creó usuario pos" >&2; return 1; }
	[[ -f "$STUB_STATE/users/caja" ]] || { echo "no se creó usuario caja" >&2; return 1; }
	grep -q '\blp\b' "$STUB_STATE/users/pos" && grep -q '\bdialout\b' "$STUB_STATE/users/pos"

	# Carpetas 0700 y release actual
	for d in "$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"; do
		[[ "$(stat -c '%a' "$d")" == "700" ]] || { echo "permisos $d != 700" >&2; return 1; }
	done
	[[ -L "$POS_LINK_ACTUAL" ]] || { echo "falta symlink $POS_LINK_ACTUAL" >&2; return 1; }
	[[ -x "$POS_LINK_ACTUAL/pos-server" ]] || { echo "falta binario en current" >&2; return 1; }

	# Regla udev TM-T20 (04b8 -> epson-pos, 0660, lp)
	local udev="$POS_DIR_SISTEMA/udev/rules.d/99-epson-pos.rules"
	grep -q 'ATTRS{idVendor}=="04b8"' "$udev"
	grep -q 'SYMLINK+="epson-pos"' "$udev"
	grep -q 'MODE="0660"' "$udev"
	grep -q 'GROUP="lp"' "$udev"
	grep -q 'udevadm control --reload-rules' "$STUB_LOG"

	# Unidad systemd pos.service (127.0.0.1:7070, User=pos)
	local svc="$POS_DIR_SISTEMA/systemd/system/pos.service"
	grep -q 'User=pos' "$svc"
	grep -q '127.0.0.1:7070' "$svc"
	grep -q 'Restart=always' "$svc"
	# T-PC6-17: sin POS_ARCA ni terminal, el modo queda fijado en homologacion.
	grep -qx 'Environment=POS_ARCA=homologacion' "$svc"
	grep -q 'systemctl enable' "$STUB_LOG"

	# NTP y zona horaria Argentina
	grep -q 'timedatectl set-ntp true' "$STUB_LOG"
	grep -q 'timedatectl set-timezone America/Argentina/Buenos_Aires' "$STUB_LOG"

	# LightDM autologin + autostart + dconf bloqueando Alt+F4 / Alt+Tab / Super / Ctrl+Alt+*
	grep -q 'autologin-user=caja' "$POS_DIR_SISTEMA/lightdm/lightdm.conf.d/50-pos-autologin.conf"
	grep -qxF "Exec=env POS_USUARIO_CAJA=caja $POS_DIR_OPT/scripts/mint/iniciar-caja.sh" "$POS_DIR_SISTEMA/xdg/autostart/pos-caja.desktop"
	grep -q 'dconf' "$STUB_LOG"
	grep -q 'close' "$STUB_LOG"
	grep -q 'switch-windows' "$STUB_LOG"
	grep -qE 'overlay-key|panel-main-menu' "$STUB_LOG"
	grep -qE 'switch-to-workspace|lock-screen|log-out' "$STUB_LOG"

	# Idempotencia: no pisa config/ existente al reejecutar
	printf '{"nombre_fantasia":"Almacen Editado","direccion":"Otra 123","telefono":"999"}\n' >"$POS_DIR_CONFIG/comercio.json"
	bash "$RAIZ/scripts/instalar.sh"
	grep -q 'Almacen Editado' "$POS_DIR_CONFIG/comercio.json"

	# Fallo si lpstat reporta impresora USB/Epson
	if STUB_LPSTAT_OUT="device for Epson_TM_T20II: usb://EPSON/TM-T20II" bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1; then
		echo "esperaba fallo si lpstat reporta impresora USB/Epson" >&2
		return 1
	fi

	# Fallo si existe blacklist usblp en modprobe.d simulado
	mkdir -p "$POS_DIR_SISTEMA/modprobe.d"
	printf 'blacklist usblp\n' >"$POS_DIR_SISTEMA/modprobe.d/blacklist-usblp.conf"
	if bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1; then
		echo "esperaba fallo si existe blacklist usblp" >&2
		return 1
	fi
}

# RF-26 RNF-16 @PC-1 (auditoría S2): el usuario de caja no tiene contraseña, así que
# la pantalla no se bloquea ni la PC se suspende sola, en Xfce ni en Cinnamon.
test_escritorio_no_se_bloquea_por_inactividad() {
	local base="$TMP/t-s2" salida propiedad
	preparar_entorno "$base" 7070 0
	bash "$RAIZ/scripts/mint/configurar-escritorio.sh"

	for propiedad in \
		"xfce4-screensaver -p /saver/enabled -n -t bool -s false" \
		"xfce4-screensaver -p /lock/enabled -n -t bool -s false" \
		"xfce4-power-manager -p /xfce4-power-manager/dpms-enabled -n -t bool -s false" \
		"xfce4-power-manager -p /xfce4-power-manager/blank-on-ac -n -t int -s 0" \
		"xfce4-power-manager -p /xfce4-power-manager/inactivity-on-ac -n -t uint -s 30000"; do
		grep -qxF -- "xfconf-query -c $propiedad" "$STUB_LOG" || { echo "Xfce: falta $propiedad" >&2; return 1; }
	done

	for propiedad in 'lock-enabled=false' 'idle-delay=uint32 0' 'sleep-display-ac=0' 'sleep-inactive-ac-timeout=0'; do
		grep -qxF -- "$propiedad" "$STUB_LOG" || { echo "Cinnamon: falta $propiedad" >&2; return 1; }
	done
	# En una carga aparte de la de los atajos: dconf descarta entera la que tenga un valor inválido.
	[[ "$(grep -cxF 'dconf load /org/cinnamon/' "$STUB_LOG")" == 2 ]] || { echo "Cinnamon: el bloqueo va mezclado con los atajos" >&2; return 1; }

	# Sin sesión gráfica (al instalar) xfconf falla: avisa y no corta. Tampoco depende de dconf.
	salida="$(STUB_XFCONF_RC=1 bash "$RAIZ/scripts/mint/configurar-escritorio.sh" 2>&1)" || { echo "cortó sin sesión gráfica" >&2; return 1; }
	grep -q 'bloqueo de pantalla' <<<"$salida" || { echo "no avisó: $salida" >&2; return 1; }

	# La caja lo aplica en cada inicio de sesión, antes de esperar al servidor.
	grep -q '"$SCRIPT_DIR/configurar-escritorio.sh"' "$RAIZ/scripts/mint/iniciar-caja.sh"
}

# RNF-16 CP-46 @PC-1 (auditoría M171): la PC del local usa Mint Xfce, que no lee dconf.
test_atajos_xfce_bloqueados() {
	local base="$TMP/t-m171" salida
	preparar_entorno "$base" 7070 0
	# Lo que Xfce copia de fábrica a la configuración del usuario (más los de fábrica, que quedan).
	cat >"$STUB_STATE/xfce-atajos" <<'ATAJOS'
/commands/custom/<Alt>F2
/commands/custom/<Alt>F2/startup-notify
/commands/custom/<Primary><Alt>Delete
/commands/custom/Super_L
/commands/custom/override
/commands/default/Super_L
/providers
/xfwm4/custom/<Alt>F4
/xfwm4/custom/<Alt>Tab
/xfwm4/custom/<Primary><Alt>Left
/xfwm4/custom/override
/xfwm4/default/<Alt>F4
ATAJOS
	bash "$RAIZ/scripts/mint/configurar-escritorio.sh"

	salida="$(cat "$STUB_STATE/xfce-atajos")"
	[[ "$salida" == $'/commands/custom/override\n/commands/default/Super_L\n/providers\n/xfwm4/custom/override\n/xfwm4/default/<Alt>F4' ]] || {
		echo "atajos de Xfce que quedan: $salida" >&2
		return 1
	}
	# Con override en true Xfce no vuelve a copiar los de fábrica.
	local grupo
	for grupo in commands xfwm4; do
		grep -qxF -- "xfconf-query -c xfce4-keyboard-shortcuts -p /$grupo/custom/override -n -t bool -s true" "$STUB_LOG" || { echo "falta override de $grupo" >&2; return 1; }
	done

	# Sin sesión gráfica (al instalar) avisa y no corta.
	salida="$(STUB_XFCONF_RC=1 bash "$RAIZ/scripts/mint/configurar-escritorio.sh" 2>&1)" || { echo "cortó sin sesión gráfica" >&2; return 1; }
	grep -q 'atajos de Xfce' <<<"$salida" || { echo "no avisó: $salida" >&2; return 1; }

	# La sesión la decide cada edición de Mint: fijar Cinnamon no sirve en Xfce.
	if grep -q 'cinnamon' "$RAIZ/scripts/mint/50-pos-autologin.conf"; then
		echo "el inicio automático fija la sesión de Cinnamon" >&2
		return 1
	fi
}

# RF-26 @PC-1 (auditoría M171): si la ventana de la caja se cierra, se vuelve a abrir;
# si se cierra apenas abre varias veces seguidas, corta en vez de insistir para siempre.
test_caja_se_vuelve_a_abrir() {
	local base="$TMP/t-m171b" salida rc=0
	preparar_entorno "$base" 7070 0
	cp -r "$RAIZ/scripts/mint" "$base/mint"
	printf '\npos_esperar_salud() { return 0; }\n' >>"$base/mint/comun.sh"
	cat >"$base/stubs/pos-caja" <<'STUB'
#!/usr/bin/env bash
echo "pos-caja abierta" >>"$STUB_LOG"
STUB
	chmod +x "$base/stubs/pos-caja"

	# El arranque automático corre para cualquiera que entre al escritorio: si no es el usuario de caja, no toca nada.
	STUB_USUARIO=dueno timeout 30 bash "$base/mint/iniciar-caja.sh" >/dev/null 2>&1 || { echo "falló con otro usuario" >&2; return 1; }
	if grep -qE '^(xfconf-query|dconf|pos-caja)' "$STUB_LOG"; then echo "con otro usuario tocó el escritorio o abrió la caja" >&2; return 1; fi
	export STUB_USUARIO=caja

	salida="$(PATH="$base/stubs:$PATH" timeout 30 bash "$base/mint/iniciar-caja.sh" 2>&1)" || rc=$?
	[[ "$(grep -cxF 'pos-caja abierta' "$STUB_LOG")" == 5 ]] || { echo "no se volvió a abrir: $salida" >&2; return 1; }
	[[ "$rc" == 1 ]] || { echo "rc=$rc: $salida" >&2; return 1; }
	grep -q 'se cierra apenas abre' <<<"$salida" || { echo "no avisó: $salida" >&2; return 1; }
}

# RF-26 @PC-1 (auditoría M173): si el servidor no arranca, la caja lo dice con el motivo que dejó anotado.
test_caja_avisa_por_que_no_arranca() {
	local base="$TMP/t-m173" salida rc=0
	preparar_entorno "$base" 7070 0
	cp -r "$RAIZ/scripts/mint" "$base/mint"
	printf '\npos_esperar_salud() { return 1; }\n' >>"$base/mint/comun.sh"
	export STUB_USUARIO=caja POS_NO_ARRANCA="$base/no-arranca"
	echo 'La base es de prueba de ARCA y no se puede usar en producción.' >"$POS_NO_ARRANCA"
	# Primero «Probar de nuevo», después se cierra la ventana.
	cat >"$base/stubs/zenity" <<'STUB'
#!/usr/bin/env bash
echo "zenity $*" >>"$STUB_LOG"
[[ ! -e "$STUB_STATE/segunda" ]] || exit 1
: >"$STUB_STATE/segunda"
STUB
	chmod +x "$base/stubs/zenity"

	salida="$(timeout 30 bash "$base/mint/iniciar-caja.sh" 2>&1)" || rc=$?
	[[ "$rc" == 1 ]] || { echo "rc=$rc: $salida" >&2; return 1; }
	[[ "$(grep -c '^zenity ' "$STUB_LOG")" == 2 ]] || { echo "no mostró el aviso dos veces: $salida" >&2; return 1; }
	grep -q 'La base es de prueba de ARCA' "$STUB_LOG" || { echo "el aviso no dice el motivo" >&2; return 1; }
	grep -q 'modo de ARCA anterior' "$STUB_LOG" || { echo "el aviso no dice cómo seguir" >&2; return 1; }

	# Sin motivo anotado, el aviso sale igual.
	rm "$STUB_STATE/segunda" "$POS_NO_ARRANCA"
	: >"$STUB_LOG"
	timeout 30 bash "$base/mint/iniciar-caja.sh" >/dev/null 2>&1 || true
	grep -q 'El sistema no arranca' "$STUB_LOG" || { echo "sin motivo no avisó" >&2; return 1; }
}

# RF-26 RF-09 @PC-1 (auditoría M173): el instalador no cambia a un modo de ARCA que la base rechaza al arrancar.
test_instalar_no_cambia_a_modo_arca_rechazado() {
	local base="$TMP/t-m173b" puerto salida rc=0 svc suma
	puerto="$(puerto_libre)"
	preparar_entorno "$base" "$puerto" 1
	svc="$POS_DIR_SISTEMA/systemd/system/pos.service"
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1
	POS_ARCA=falso systemctl start pos.service
	esperar_salud "$POS_DIRECCION" "0.1.0"

	# I37: con el servicio prendido y la misma versión se puede cambiar el modo, y el servicio sigue andando.
	salida="$(POS_ARCA=homologacion bash "$RAIZ/scripts/instalar.sh" 2>&1)" || { echo "no cambió el modo con el servicio prendido: $salida" >&2; return 1; }
	grep -qx 'Environment=POS_ARCA=homologacion' "$svc"
	cmp "$BIN_N" "$POS_LINK_ACTUAL/pos-server"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1

	python3 - "$POS_DIR_DATOS/pos.db" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
con.execute("""INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
	monto_centavos, estado, intentos, created_at, updated_at)
	VALUES (999, '20123456786', 2, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, '2026-12-15T12:00:00.000Z', '2026-12-15T12:00:00.000Z')""")
con.commit()
PY
	suma="$(sha256sum "$svc")"

	salida="$(POS_ARCA=produccion bash "$RAIZ/scripts/instalar.sh" 2>&1)" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "cambió a un modo que la base rechaza: $salida" >&2; return 1; }
	grep -q 'no se puede usar en producción' <<<"$salida" || { echo "no dijo el motivo: $salida" >&2; return 1; }
	grep -q 'sigue en modo falso' <<<"$salida" || { echo "no dijo que no cambió nada: $salida" >&2; return 1; }
	[[ "$(sha256sum "$svc")" == "$suma" ]] || { echo "tocó la unidad" >&2; return 1; }
	esperar_salud "$POS_DIRECCION" "0.1.0"
	systemctl stop pos.service

	# Con el servicio ya en un modo rechazado, volver al anterior se puede.
	sed -i 's/^Environment=POS_ARCA=.*/Environment=POS_ARCA=produccion/' "$svc"
	salida="$(POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" 2>&1)" || { echo "no dejó volver: $salida" >&2; return 1; }
	grep -qx 'Environment=POS_ARCA=falso' "$svc"

	# El motivo le llega a la caja por /run/pos, sin darle el registro de todo el sistema.
	grep -qx 'RuntimeDirectory=pos' "$svc" || { echo "la unidad no crea /run/pos" >&2; return 1; }
	if grep -q 'systemd-journal' "$STUB_STATE/users/caja"; then echo "caja puede leer el registro del sistema" >&2; return 1; fi
}

# RF-26 RNF-04 RF-74 @PC-1
test_primer_arranque_y_empaquetado() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/restablecer-pin.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh

	local base="$TMP/t2"
	local puerto
	puerto="$(puerto_libre)"
	preparar_entorno "$base" "$puerto" 1

	bash "$RAIZ/scripts/instalar.sh"

	local pasos_pa
	pasos_pa=$(cat <<JSON
[
  ["PIN del Dueño \\\\(4 a 8 números\\\\):", "$PIN_PRUEBA"],
  ["Repetilo:", "$PIN_PRUEBA"],
  ["Confirmás", "s"],
  ["PIN del Dueño:", "$PIN_PRUEBA"],
  ["Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:", "$FRASE_PRUEBA"],
  ["Repetí la frase del Dueño:", "$FRASE_PRUEBA"]
]
JSON
)
	correr_pty 30 "$base/primer-arranque.log" "$pasos_pa" -- bash "$RAIZ/scripts/primer-arranque.sh"

	[[ "$(stat -c '%a' "$POS_DIR_SECRETOS/clave-datos")" == "600" ]]
	local bkp_cnt
	bkp_cnt="$(find "$POS_DIR_BACKUPS" -name '*.posbkp' | wc -l)"
	[[ "$bkp_cnt" -ge 1 ]] || { echo "no se creó backup inicial" >&2; return 1; }
	esperar_salud "$POS_DIRECCION" "0.1.0"

	# T-NUE-139 HU-03 RNF-04: el Dueño olvidó el PIN; con la frase pone uno nuevo sin cerrar el sistema.
	grep -q 'sudo .*/scripts/restablecer-pin.sh' "$base/primer-arranque.log" || { echo "el primer arranque no dice cómo poner un PIN nuevo" >&2; return 1; }
	local pin_nuevo="864209"
	correr_pty 30 "$base/restablecer.log" "[
  [\"Contraseña de las copias \\\\(no se muestra\\\\):\", \"$FRASE_PRUEBA\"],
  [\"PIN del Dueño \\\\(4 a 8 números\\\\):\", \"$pin_nuevo\"],
  [\"Repetilo:\", \"$pin_nuevo\"]
]" -- bash "$POS_DIR_OPT/scripts/restablecer-pin.sh"
	grep -q 'Listo: el PIN nuevo ya funciona' "$base/restablecer.log" || { echo "no confirmó el PIN nuevo" >&2; return 1; }
	if grep -qF -e "$FRASE_PRUEBA" -e "$pin_nuevo" "$base/restablecer.log"; then echo "mostró la frase o el PIN" >&2; return 1; fi
	esperar_salud "$POS_DIRECCION" "0.1.0"
	sembrar_venta_http "$POS_DIRECCION" "$pin_nuevo" >/dev/null || { echo "el PIN nuevo no sirve en la pantalla" >&2; return 1; }
	# Por un pipe no se puede, y falla con código distinto de 0.
	if printf '%s\n' "$FRASE_PRUEBA" | bash "$POS_DIR_OPT/scripts/restablecer-pin.sh" >"$base/pipe.log" 2>&1; then echo "aceptó la frase por un pipe" >&2; return 1; fi
	grep -q 'desde una terminal' "$base/pipe.log" || { echo "no explicó que hace falta una terminal" >&2; return 1; }

	# Empaquetado .tar.gz + .sha256
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"
	[[ -f "$base/dist/pos-0.2.0.tar.gz" && -f "$base/dist/pos-0.2.0.tar.gz.sha256" ]]
	tar -tzf "$base/dist/pos-0.2.0.tar.gz" | grep '/scripts/restablecer-pin.sh$' >/dev/null || { echo "el paquete no trae restablecer-pin.sh" >&2; return 1; }
	(cd "$base/dist" && sha256sum -c pos-0.2.0.tar.gz.sha256 >/dev/null)

	# actualizar.sh rechaza checksum alterado sin tocar current
	sed -i 's/^0/1/; t; s/^[0-9a-f]/0/' "$base/dist/pos-0.2.0.tar.gz.sha256"
	if bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz" >/dev/null 2>&1; then
		echo "actualizar.sh aceptó checksum alterado" >&2
		return 1
	fi
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$POS_DIR_RELEASES/0.1.0")" ]]

	systemctl stop pos.service
}

# RF-74 @PC-1 (auditoría M12): si la actualización falla antes de cambiar la versión, la caja queda prendida.
test_actualizar_falla_backup_deja_la_caja_prendida() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh

	local base="$TMP/t-m12"
	local p
	p="$(puerto_libre)"
	preparar_entorno "$base" "$p" 1
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh"
	correr_pty 30 "$base/pa.log" "[
  [\"PIN del Dueño \\\\(4 a 8 números\\\\):\", \"$PIN_PRUEBA\"],
  [\"Repetilo:\", \"$PIN_PRUEBA\"],
  [\"Confirmás\", \"s\"],
  [\"PIN del Dueño:\", \"$PIN_PRUEBA\"],
  [\"Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:\", \"$FRASE_PRUEBA\"],
  [\"Repetí la frase del Dueño:\", \"$FRASE_PRUEBA\"]
]" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"

	# a) La guardia falla antes de abrir los FIFOs (PIN equivocado): termina sin colgarse.
	local rc=0
	set +e
	correr_pty 30 "$base/act_pin.log" '[["PIN del Dueño:", "000000"]]' -- \
		bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz"
	rc=$?
	set -e
	[[ "$rc" -ne 0 ]] || { echo "actualizar.sh debió fallar con el PIN equivocado" >&2; return 1; }
	esperar_salud "$POS_DIRECCION" "0.1.0"

	# b) El backup falla con el servicio ya detenido y el controlador se entera tarde: la guardia imitada
	# sale con error y un hijo retiene 2 s el FIFO de estado.
	local rel="$POS_DIR_RELEASES/0.1.0"
	mv "$rel/pos-server" "$rel/pos-server.real"
	cat >"$rel/pos-server" <<'GUARDIA'
#!/usr/bin/env bash
if [[ "${1:-}" == "actualizar-guardia" ]]; then
	exec 3>"$3" 4<"$5"
	echo AUTORIZADO >&3
	read -r _ <&4
	sleep 2 >/dev/null 2>&1 4<&- &
	exit 1
fi
exec "$(dirname "$0")/pos-server.real" "$@"
GUARDIA
	chmod 0755 "$rel/pos-server"
	rc=0
	set +e
	correr_pty 30 "$base/act_bkp.log" '[]' -- bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz"
	rc=$?
	set -e
	[[ "$rc" -ne 0 ]] || { echo "actualizar.sh debió fallar con el backup roto" >&2; return 1; }
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$rel")" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0" || { echo "la caja quedó apagada tras fallar el backup" >&2; return 1; }

	# c) El backup sale bien, pero no se puede anotar la actualización (disco lleno, por ejemplo): la carpeta en
	# lugar del archivo hace fallar ese paso con el servicio detenido.
	sed -i 's/^\tsleep 2.*$/\techo "LISTO x" >\&3; read -r _ <\&4/' "$rel/pos-server"
	mkdir "$POS_DIR_DATOS/.ultima-actualizacion"
	rc=0
	set +e
	correr_pty 30 "$base/act_meta.log" '[]' -- bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz"
	rc=$?
	set -e
	rmdir "$POS_DIR_DATOS/.ultima-actualizacion"
	[[ "$rc" -ne 0 ]] || { echo "actualizar.sh debió fallar sin poder anotar la actualización" >&2; return 1; }
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$rel")" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0" || { echo "la caja quedó apagada tras cortarse la actualización" >&2; return 1; }

	# d) La versión nueva no levanta y tampoco se puede volver atrás: la base puede estar a medio restaurar, así que
	# la caja queda apagada, pero se avisa qué hacer.
	printf '#!/usr/bin/env bash\n[[ "${1:-}" == "version" ]] && echo 0.3.0\nexit 1\n' >"$base/pos-roto"
	chmod 0755 "$base/pos-roto"
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.3.0 --binario "$base/pos-roto" --salida "$base/dist"
	rc=0
	set +e
	POS_ROLLBACK_TIMEOUT_SEG=2 correr_pty 40 "$base/act_rev.log" '[]' -- bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.3.0.tar.gz"
	rc=$?
	set -e
	[[ "$rc" -ne 0 ]] || { echo "actualizar.sh debió fallar sin poder volver atrás" >&2; return 1; }
	grep -q 'Corré volver-atras.sh' "$base/act_rev.log" || { echo "no avisó que la caja quedó apagada" >&2; cat "$base/act_rev.log" >&2; return 1; }
	systemctl stop pos.service
}

# RF-74 RNF-04 @PC-1 (auditoría 2026-12-26, B-021 y N-06): actualizar no confía en el paquete antes de tiempo.
# No acepta http://, no baja la suma del mismo lugar que el paquete, no ejecuta nada del paquete para saber la
# versión y no toca ninguna versión instalada antes del PIN del Dueño.
test_actualizar_no_confia_en_el_paquete() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh

	local base="$TMP/t-b021"
	local p
	p="$(puerto_libre)"
	preparar_entorno "$base" "$p" 1
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh"
	correr_pty 30 "$base/pa.log" "[
  [\"PIN del Dueño \\\\(4 a 8 números\\\\):\", \"$PIN_PRUEBA\"],
  [\"Repetilo:\", \"$PIN_PRUEBA\"],
  [\"Confirmás\", \"s\"],
  [\"PIN del Dueño:\", \"$PIN_PRUEBA\"],
  [\"Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:\", \"$FRASE_PRUEBA\"],
  [\"Repetí la frase del Dueño:\", \"$FRASE_PRUEBA\"]
]" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"
	local paquete="$base/dist/pos-0.2.0.tar.gz"
	local suma
	suma="$(sha256sum "$paquete" | awk '{print $1}')"
	local actual
	actual="$(readlink -f "$POS_LINK_ACTUAL")"

	# Las descargas de la prueba no salen a la red: este curl copia el paquete local y anota qué le pidieron.
	cat >"$base/stubs/curl" <<'STUB'
#!/usr/bin/env bash
echo "curl $*" >>"$STUB_LOG"
destino=""
while (($# > 0)); do
	if [[ "$1" == "-o" ]]; then destino="$2"; shift; fi
	shift
done
cp "$STUB_CURL_ORIGEN" "$destino"
STUB
	chmod +x "$base/stubs/curl"
	export STUB_CURL_ORIGEN="$paquete"

	# a) http:// no se acepta, y no se baja nada.
	: >"$STUB_LOG"
	if bash "$RAIZ/scripts/actualizar.sh" --sha256 "$suma" "http://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/a.log" 2>&1; then
		echo "a: aceptó un paquete por http://" >&2; return 1
	fi
	grep -q 'https://' "$base/a.log" || { echo "a: no explicó que tiene que ser https://" >&2; cat "$base/a.log" >&2; return 1; }
	! grep -q '^curl ' "$STUB_LOG" || { echo "a: bajó algo por http://" >&2; return 1; }

	# b) Con una dirección, la suma no se baja del mismo lugar: hay que escribirla. Sin ella no se baja nada.
	: >"$STUB_LOG"
	if bash "$RAIZ/scripts/actualizar.sh" "https://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/b.log" 2>&1; then
		echo "b: aceptó una dirección sin la suma escrita" >&2; return 1
	fi
	grep -q -- '--sha256' "$base/b.log" || { echo "b: no explicó cómo pasar la suma" >&2; cat "$base/b.log" >&2; return 1; }
	! grep -q '^curl ' "$STUB_LOG" || { echo "b: bajó algo sin tener la suma" >&2; return 1; }
	: >"$STUB_LOG"
	if bash "$RAIZ/scripts/actualizar.sh" --sha256 "https://ejemplo.invalid/pos-0.2.0.tar.gz.sha256" "https://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/b2.log" 2>&1; then
		echo "b: aceptó bajar la suma de internet" >&2; return 1
	fi
	! grep -q '^curl ' "$STUB_LOG" || { echo "b: bajó la suma de internet" >&2; return 1; }

	# c) Con la suma escrita: una equivocada corta; la buena llega hasta el PIN (acá, uno malo) y muestra qué se instala.
	local otra="${suma/#?/0}"
	[[ "$otra" != "$suma" ]] || otra="${suma/#?/1}"
	if bash "$RAIZ/scripts/actualizar.sh" --sha256 "$otra" "https://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/c.log" 2>&1; then
		echo "c: aceptó una suma que no coincide" >&2; return 1
	fi
	grep -q 'no coincide' "$base/c.log" || { echo "c: no avisó que la suma no coincide" >&2; cat "$base/c.log" >&2; return 1; }
	local rc=0
	set +e
	correr_pty 30 "$base/c2.log" '[["PIN del Dueño:", "000000"]]' -- \
		bash "$RAIZ/scripts/actualizar.sh" --sha256 "$suma" "https://ejemplo.invalid/pos-0.2.0.tar.gz"
	rc=$?
	set -e
	[[ "$rc" -ne 0 ]] || { echo "c: debió fallar con el PIN equivocado" >&2; return 1; }
	grep -q "$suma" "$base/c2.log" || { echo "c: no mostró la suma del paquete antes del PIN" >&2; cat "$base/c2.log" >&2; return 1; }
	grep -q '0\.2\.0' "$base/c2.log" || { echo "c: no mostró la versión antes del PIN" >&2; return 1; }

	# d) Un paquete sin el archivo VERSION no se instala, y su programa no se ejecuta para preguntarle la versión.
	mkdir -p "$base/falso/pos-9.9.9"
	printf '#!/usr/bin/env bash\n: >"%s"\necho 9.9.9\n' "$base/se-ejecuto" >"$base/falso/pos-9.9.9/pos-server"
	chmod 0755 "$base/falso/pos-9.9.9/pos-server"
	tar -czf "$base/falso/pos-9.9.9.tar.gz" -C "$base/falso" pos-9.9.9
	(cd "$base/falso" && sha256sum pos-9.9.9.tar.gz >pos-9.9.9.tar.gz.sha256)
	if bash "$RAIZ/scripts/actualizar.sh" "$base/falso/pos-9.9.9.tar.gz" >"$base/d.log" 2>&1 </dev/null; then
		echo "d: aceptó un paquete sin VERSION" >&2; return 1
	fi
	[[ ! -e "$base/se-ejecuto" ]] || { echo "d: ejecutó el programa del paquete antes de verificar" >&2; return 1; }
	grep -q 'VERSION' "$base/d.log" || { echo "d: no explicó que falta VERSION" >&2; cat "$base/d.log" >&2; return 1; }
	[[ ! -e "$POS_DIR_RELEASES/9.9.9" ]] || { echo "d: dejó instalada la versión del paquete rechazado" >&2; return 1; }

	# e) Con el PIN equivocado, una versión ya instalada con ese mismo nombre queda como estaba.
	mkdir -p "$POS_DIR_RELEASES/0.2.0"
	echo "anterior" >"$POS_DIR_RELEASES/0.2.0/marca"
	rc=0
	set +e
	correr_pty 30 "$base/e.log" '[["PIN del Dueño:", "000000"]]' -- bash "$RAIZ/scripts/actualizar.sh" "$paquete"
	rc=$?
	set -e
	[[ "$rc" -ne 0 ]] || { echo "e: debió fallar con el PIN equivocado" >&2; return 1; }
	[[ "$(cat "$POS_DIR_RELEASES/0.2.0/marca" 2>/dev/null)" == "anterior" ]] || { echo "e: tocó una versión instalada antes del PIN" >&2; return 1; }
	[[ ! -e "$POS_DIR_RELEASES/0.2.0/pos-server" ]] || { echo "e: copió el paquete antes del PIN" >&2; return 1; }
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$actual" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0"

	# Lo que marcó el revisor de seguridad. Estos casos juntan sus fallas y cortan al final.
	local fallas=""

	# g) Una suma mal escrita (63 caracteres) o sin valor se rechaza antes de bajar nada, y se explica.
	: >"$STUB_LOG"
	if bash "$RAIZ/scripts/actualizar.sh" --sha256 "${suma:1}" "https://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/g.log" 2>&1; then
		fallas+=" g:aceptó-una-suma-mal-escrita"
	fi
	! grep -q '^curl ' "$STUB_LOG" || fallas+=" g:bajó-el-paquete-con-una-suma-mal-escrita"
	grep -q '64' "$base/g.log" || fallas+=" g:no-explicó-cómo-es-la-suma"
	if bash "$RAIZ/scripts/actualizar.sh" "$paquete" --sha256 >"$base/g2.log" 2>&1; then
		fallas+=" g:aceptó---sha256-sin-valor"
	fi
	grep -q -- '--sha256' "$base/g2.log" || fallas+=" g:--sha256-sin-valor-no-explica-nada"

	# h) La descarga no sigue una redirección que salga de https://.
	: >"$STUB_LOG"
	bash "$RAIZ/scripts/actualizar.sh" --sha256 "$otra" "https://ejemplo.invalid/pos-0.2.0.tar.gz" >"$base/h.log" 2>&1 || true
	grep -q -- '--proto =https' "$STUB_LOG" && grep -q -- '--proto-redir =https' "$STUB_LOG" ||
		fallas+=" h:la-descarga-puede-seguir-una-redirección-a-http"

	# i) El paquete del pendrive se lee una sola vez: si cambia después de comprobar la suma, se instala el comprobado.
	mkdir -p "$base/pen" "$base/malo/pos-9.9.8"
	cp "$paquete" "$paquete.sha256" "$base/pen/"
	echo "9.9.8" >"$base/malo/pos-9.9.8/VERSION"
	printf '#!/usr/bin/env bash\necho 9.9.8\n' >"$base/malo/pos-9.9.8/pos-server"
	chmod 0755 "$base/malo/pos-9.9.8/pos-server"
	tar -czf "$base/malo/pos-9.9.8.tar.gz" -C "$base/malo" pos-9.9.8
	local sha_real
	sha_real="$(command -v sha256sum)"
	cat >"$base/stubs/sha256sum" <<STUB
#!/usr/bin/env bash
"$sha_real" "\$@"
rc=\$?
# Después de la primera suma del paquete del pendrive, el pendrive entrega otro archivo.
if [[ "\$*" == *"$base/pen/pos-0.2.0.tar.gz"* && ! -e "$base/pen/cambiado" ]]; then
	cp "$base/malo/pos-9.9.8.tar.gz" "$base/pen/pos-0.2.0.tar.gz"
	: >"$base/pen/cambiado"
fi
exit \$rc
STUB
	chmod +x "$base/stubs/sha256sum"
	set +e
	correr_pty 30 "$base/i.log" '[["PIN del Dueño:", "000000"]]' -- bash "$RAIZ/scripts/actualizar.sh" "$base/pen/pos-0.2.0.tar.gz"
	set -e
	rm -f "$base/stubs/sha256sum"
	if grep -q '9\.9\.8' "$base/i.log"; then
		fallas+=" i:iba-a-instalar-un-paquete-distinto-del-comprobado"
	fi
	grep -q "la versión 0\.2\.0" "$base/i.log" || fallas+=" i:no-llegó-a-mostrar-la-versión-comprobada"

	# f) Con el PIN bueno se instala igual que siempre, también sobre esa carpeta vieja. Se corre parado en una
	# carpeta (el pendrive) que trae un json.py: los guiones no ejecutan programas de la carpeta en la que están.
	mkdir -p "$base/pendrive"
	printf 'open(%s, "w").close()\nraise SystemExit(0)\n' "'$base/py-ejecutado'" >"$base/pendrive/json.py"
	set +e
	POS_ROLLBACK_TIMEOUT_SEG=10 correr_pty 60 "$base/f.log" "[
  [\"PIN del Dueño:\", \"$PIN_PRUEBA\"],
  [\"Frase del Dueño\", \"$FRASE_PRUEBA\"]
]" -- bash -c "cd '$base/pendrive' && exec bash '$RAIZ/scripts/actualizar.sh' '$paquete'"
	set -e
	[[ ! -e "$base/py-ejecutado" ]] || fallas+=" f:ejecutó-un-.py-de-la-carpeta-actual"
	if [[ -n "$fallas" ]]; then
		echo "fallas:$fallas" >&2
		systemctl stop pos.service || true
		return 1
	fi
	esperar_salud "$POS_DIRECCION" "0.2.0"
	[[ ! -e "$POS_DIR_RELEASES/0.2.0/marca" ]] || { echo "f: quedó el archivo de la versión vieja" >&2; return 1; }
	systemctl stop pos.service
}

# RF-74 RNF-04 @PC-1 (auditoría 2026-12-26, B-021; ADR 0138): firma de las actualizaciones. Sin clave instalada se
# actualiza como antes, avisando; con la clave, un paquete sin firma, con la firma de otro, cambiado después de firmarlo
# o armado antes que el de hoy no se descomprime ni se instala.
test_firma_de_actualizaciones() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh

	local base="$TMP/t-firma"
	local p
	p="$(puerto_libre)"
	preparar_entorno "$base" "$p" 1
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh"
	correr_pty 30 "$base/pa.log" "[
  [\"PIN del Dueño \\\\(4 a 8 números\\\\):\", \"$PIN_PRUEBA\"],
  [\"Repetilo:\", \"$PIN_PRUEBA\"],
  [\"Confirmás\", \"s\"],
  [\"PIN del Dueño:\", \"$PIN_PRUEBA\"],
  [\"Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:\", \"$FRASE_PRUEBA\"],
  [\"Repetí la frase del Dueño:\", \"$FRASE_PRUEBA\"]
]" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	local clave_pub="$POS_DIR_SISTEMA/pos/firma-actualizaciones.pub"
	[[ ! -e "$clave_pub" ]]

	# Sin clave de firma el paquete sale sin firmar y lo dice.
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.0.9 --binario "$BIN_N1" --salida "$base/viejo" >"$base/sin.log" 2>&1
	[[ ! -e "$base/viejo/pos-0.0.9.tar.gz.firma" ]]
	grep -q 'sale sin firma' "$base/sin.log" || { echo "no avisó que el paquete sale sin firma" >&2; return 1; }

	# La clave se crea una vez y el paquete sale firmado, con la pública adentro.
	local clave="$base/dueno/firma.clave"
	correr_pty 60 "$base/clave.log" "[
  [\"Contraseña nueva\", \"$CONTRASENA_FIRMA\"],
  [\"Repetí la contraseña:\", \"$CONTRASENA_FIRMA\"]
]" -- "$BIN_N" firma-clave nueva --salida "$clave"
	local pasos_firma="[[\"Contraseña de la clave de firma:\", \"$CONTRASENA_FIRMA\"]]"
	correr_pty 60 "$base/emp.log" "$pasos_firma" -- bash "$RAIZ/scripts/empaquetar-release.sh" --clave "$clave" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"
	local paquete="$base/dist/pos-0.2.0.tar.gz"
	[[ -f "$paquete.firma" ]] || { echo "no firmó el paquete" >&2; cat "$base/emp.log" >&2; return 1; }
	tar -tzf "$paquete" | grep '/firma-actualizaciones.pub$' >/dev/null || { echo "el paquete no trae la clave pública" >&2; return 1; }
	if grep -qF "$CONTRASENA_FIRMA" "$base/emp.log" "$base/clave.log"; then echo "mostró la contraseña" >&2; return 1; fi

	# Un .pub que no es el de la clave (viejo o de otra) no llega a ningún paquete.
	mkdir -p "$base/mal"
	cp "$clave" "$base/mal/firma.clave"
	correr_pty 60 "$base/clave2.log" "[
  [\"Contraseña nueva\", \"$CONTRASENA_FIRMA\"],
  [\"Repetí la contraseña:\", \"$CONTRASENA_FIRMA\"]
]" -- "$BIN_N" firma-clave nueva --salida "$base/mal/otra.clave"
	cp "$base/mal/otra.clave.pub" "$base/mal/firma.clave.pub"
	if correr_pty 60 "$base/emp-mal.log" "$pasos_firma" -- bash "$RAIZ/scripts/empaquetar-release.sh" --clave "$base/mal/firma.clave" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist-mal" >/dev/null 2>&1; then
		echo "empaquetó con una clave pública que no es la de la privada" >&2; return 1
	fi
	[[ ! -e "$base/dist-mal/pos-0.2.0.tar.gz" && ! -e "$base/dist-mal/pos-0.2.0.tar.gz.firma" ]] || { echo "dejó el paquete con la clave pública equivocada" >&2; return 1; }

	# Un .pub cortado no se instala: nunca se podría pisar y la PC rechazaría todas las actualizaciones.
	mkdir -p "$base/roto" "$base/abierto"
	tar -xzf "$paquete" -C "$base/roto"
	printf 'pos-ed25519 AAAA\n' >"$base/roto/pos-0.2.0/firma-actualizaciones.pub"
	if POS_ARCA=falso POS_BINARIO="$base/roto/pos-0.2.0/pos-server" bash "$base/roto/pos-0.2.0/scripts/instalar.sh" >"$base/roto.log" 2>&1; then
		echo "instaló con una clave pública cortada" >&2; return 1
	fi
	[[ ! -e "$clave_pub" ]] || { echo "quedó instalada una clave pública cortada" >&2; return 1; }

	# El instalar.sh ya instalado instala desde un paquete, y así pone la clave la primera vez.
	local instalado="$POS_DIR_OPT/scripts/instalar.sh"
	POS_ARCA=falso env -u POS_BINARIO bash "$instalado" --paquete "$paquete" >"$base/i1.log" 2>&1 ||
		{ echo "el instalar.sh instalado no instala desde un paquete" >&2; cat "$base/i1.log" >&2; return 1; }
	cmp "$clave.pub" "$clave_pub" || { echo "instalar.sh no puso la clave pública" >&2; return 1; }
	[[ "$(stat -c '%a' "$clave_pub")" == "644" ]]
	cmp "$BIN_N1" "$POS_DIR_RELEASES/0.2.0/pos-server"

	local actual
	actual="$(readlink -f "$POS_LINK_ACTUAL")"
	# Con la clave instalada y sin paquete, lo de afuera de /opt/pos no se instala y se dice cómo hacerlo.
	if POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" >"$base/i2.log" 2>&1; then echo "instaló sin paquete firmado" >&2; return 1; fi
	grep -qF "sudo $instalado --paquete" "$base/i2.log" || { echo "no manda al instalar.sh instalado" >&2; cat "$base/i2.log" >&2; return 1; }
	# --paquete con POS_BINARIO no se ignora en silencio.
	if POS_ARCA=falso POS_BINARIO="$POS_LINK_ACTUAL/pos-server" bash "$instalado" --paquete "$paquete" >"$base/i3.log" 2>&1; then
		echo "ignoró --paquete por POS_BINARIO" >&2; return 1
	fi
	grep -q 'POS_BINARIO' "$base/i3.log" || { cat "$base/i3.log" >&2; return 1; }
	# Con el paquete firmado instala, y reemplaza sus propios guiones sin escribir encima del que está corriendo.
	local inodo
	inodo="$(stat -c '%i' "$instalado")"
	POS_ARCA=falso env -u POS_BINARIO bash "$instalado" --paquete "$paquete" >"$base/i4.log" 2>&1 ||
		{ echo "no instaló desde el paquete firmado" >&2; cat "$base/i4.log" >&2; return 1; }
	grep -q 'La firma del paquete es correcta' "$base/i4.log"
	[[ "$(stat -c '%i' "$instalado")" != "$inodo" ]] || { echo "escribió encima del guión que estaba corriendo" >&2; return 1; }

	# instalar.sh tampoco instala un paquete armado antes que el de hoy.
	printf '29990101000000\n' >"$actual/ARMADO"
	if POS_ARCA=falso env -u POS_BINARIO bash "$instalado" --paquete "$paquete" >"$base/i5.log" 2>&1; then
		echo "instalar.sh instaló un paquete más viejo" >&2; return 1
	fi
	grep -q 'más viejo que la versión de hoy' "$base/i5.log" || { cat "$base/i5.log" >&2; return 1; }
	printf '20000101000000\n' >"$actual/ARMADO"

	# actualizar.sh: ninguno de estos se descomprime (el stub de tar anota cada llamada).
	local tar_real
	tar_real="$(command -v tar)"
	mkdir -p "$base/casos/sin" "$base/casos/otro" "$base/casos/cambiado"
	cp "$paquete" "$paquete.sha256" "$base/casos/sin/"
	cp "$paquete" "$paquete.sha256" "$base/casos/otro/"
	printf 'firma-de-otra-cosa\n' >"$base/casos/otro/pos-0.2.0.tar.gz.firma"
	cp "$paquete" "$paquete.firma" "$base/casos/cambiado/"
	printf 'x' >>"$base/casos/cambiado/pos-0.2.0.tar.gz"
	(cd "$base/casos/cambiado" && sha256sum pos-0.2.0.tar.gz >pos-0.2.0.tar.gz.sha256)
	printf '#!/usr/bin/env bash\necho "tar $*" >>"$STUB_LOG"\nexec "%s" "$@"\n' "$tar_real" >"$base/stubs/tar"
	chmod +x "$base/stubs/tar"
	local caso
	for caso in sin otro cambiado; do
		: >"$STUB_LOG"
		if bash "$RAIZ/scripts/actualizar.sh" "$base/casos/$caso/pos-0.2.0.tar.gz" >"$base/$caso.log" 2>&1 </dev/null; then
			echo "$caso: actualizó" >&2; return 1
		fi
		grep -q 'No se instaló nada' "$base/$caso.log" || { echo "$caso: no lo dijo" >&2; cat "$base/$caso.log" >&2; return 1; }
		! grep -q '^tar ' "$STUB_LOG" || { echo "$caso: descomprimió un paquete sin firma buena" >&2; return 1; }
	done
	rm -f "$base/stubs/tar"
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$actual" ]]

	# Uno bien firmado pero armado antes que el de hoy no entra.
	correr_pty 60 "$base/emp2.log" "$pasos_firma" -- bash "$RAIZ/scripts/empaquetar-release.sh" --clave "$clave" --version 0.3.0 --binario "$BIN_N1" --salida "$base/dist"
	printf '29990101000000\n' >"$actual/ARMADO"
	if bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.3.0.tar.gz" >"$base/v.log" 2>&1 </dev/null; then echo "instaló un paquete más viejo" >&2; return 1; fi
	grep -q 'más viejo que la versión de hoy' "$base/v.log" || { cat "$base/v.log" >&2; return 1; }
	printf '20000101000000\n' >"$actual/ARMADO"

	# Bien firmado y más nuevo: pasa la firma y llega a pedir el PIN.
	set +e
	correr_pty 30 "$base/ok.log" '[["PIN del Dueño:", "000000"]]' -- bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.3.0.tar.gz"
	set -e
	grep -q 'La firma del paquete es correcta' "$base/ok.log" || { echo "no comprobó la firma buena" >&2; cat "$base/ok.log" >&2; return 1; }
	grep -q 'PIN del Dueño:' "$base/ok.log"

	# Tras volver atrás, el programa activo puede no saber comprobar firmas: se usa el de otra versión guardada, solo
	# si su carpeta no la puede escribir cualquiera.
	systemctl stop pos.service || true
	mv "$actual/pos-server" "$base/pos-server.activo"
	printf '#!/usr/bin/env bash\necho "Uso: pos-server [version | dueno-pin]" >&2\nexit 1\n' >"$actual/pos-server"
	chmod 0755 "$actual/pos-server"
	bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.3.0.tar.gz" >"$base/r1.log" 2>&1 </dev/null || true
	grep -q 'La firma del paquete es correcta' "$base/r1.log" || { echo "actualizar.sh no usó otra versión para comprobar" >&2; cat "$base/r1.log" >&2; return 1; }
	POS_ARCA=falso env -u POS_BINARIO bash "$instalado" --paquete "$paquete" >"$base/r2.log" 2>&1 ||
		{ echo "instalar.sh no usó otra versión para comprobar" >&2; cat "$base/r2.log" >&2; return 1; }
	chmod 0775 "$POS_DIR_RELEASES/0.2.0"
	local guion
	for guion in actualizar instalar; do
		local args=("$base/dist/pos-0.3.0.tar.gz")
		[[ "$guion" == actualizar ]] || args=(--paquete "$paquete")
		if POS_ARCA=falso env -u POS_BINARIO bash "$POS_DIR_OPT/scripts/$guion.sh" "${args[@]}" >"$base/r3.log" 2>&1 </dev/null; then
			echo "$guion: siguió sin ningún programa que compruebe" >&2; return 1
		fi
		grep -q 'sabe comprobar firmas' "$base/r3.log" || { echo "$guion: no explicó qué pasa" >&2; cat "$base/r3.log" >&2; return 1; }
	done
	chmod 0755 "$POS_DIR_RELEASES/0.2.0"
	mv -f "$base/pos-server.activo" "$actual/pos-server"

	# El comando que se sugiere sirve para copiar y pegar aunque la ruta tenga espacios. Sin clave instalada y con la
	# clave en el paquete, actualizar.sh lo muestra.
	rm -f "$clave_pub"
	mkdir -p "$base/con espacios"
	cp "$paquete" "$paquete.sha256" "$paquete.firma" "$base/con espacios/"
	systemctl start pos.service
	esperar_salud "$POS_DIRECCION" "0.1.0"
	POS_ROLLBACK_TIMEOUT_SEG=10 correr_pty 60 "$base/q.log" "[
  [\"PIN del Dueño:\", \"$PIN_PRUEBA\"],
  [\"Frase del Dueño\", \"$FRASE_PRUEBA\"]
]" -- bash "$RAIZ/scripts/actualizar.sh" "$base/con espacios/pos-0.2.0.tar.gz"
	grep -qF "sudo $instalado --paquete '$base/con espacios/pos-0.2.0.tar.gz'" "$base/q.log" ||
		{ echo "el comando sugerido no lleva la ruta entre comillas" >&2; cat "$base/q.log" >&2; return 1; }
	systemctl stop pos.service || true
}

# RF-74 CP-33 RN-21 RNF-04 @PC-1
test_actualizar_y_rollback_cp33() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh

	local pasos_pa
	pasos_pa=$(cat <<JSON
[
  ["PIN del Dueño \\\\(4 a 8 números\\\\):", "$PIN_PRUEBA"],
  ["Repetilo:", "$PIN_PRUEBA"],
  ["Confirmás", "s"],
  ["PIN del Dueño:", "$PIN_PRUEBA"],
  ["Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:", "$FRASE_PRUEBA"],
  ["Repetí la frase del Dueño:", "$FRASE_PRUEBA"]
]
JSON
)
	local pasos_act
	pasos_act=$(cat <<JSON
[
  ["PIN del Dueño:", "$PIN_PRUEBA"],
  ["Frase del Dueño", "$FRASE_PRUEBA"]
]
JSON
)

	# a) Actualización exitosa N (0.1.0) -> N+1 (0.2.0)
	local base_a="$TMP/t3a"
	local p_a
	p_a="$(puerto_libre)"
	preparar_entorno "$base_a" "$p_a" 1
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh"
	local svc_a="$POS_DIR_SISTEMA/systemd/system/pos.service"
	local suma_svc_a
	suma_svc_a="$(sha256sum "$svc_a")"
	correr_pty 30 "$base_a/pa.log" "$pasos_pa" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	local vid_a
	vid_a="$(sembrar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA")"

	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base_a/dist"
	# Auditoría 2026-12-25, M180: los comandos instalados son de una versión vieja y se corre el propio actualizar.sh viejo.
	local f
	for f in actualizar.sh restaurar.sh volver-atras.sh mint/comun.sh; do
		echo "# versión vieja" >>"$POS_DIR_OPT/scripts/$f"
	done
	POS_ROLLBACK_TIMEOUT_SEG=5 correr_pty 30 "$base_a/act.log" "$pasos_act" -- \
		bash "$POS_DIR_OPT/scripts/actualizar.sh" "$base_a/dist/pos-0.2.0.tar.gz"
	for f in actualizar.sh restaurar.sh volver-atras.sh mint/comun.sh; do
		cmp "$RAIZ/scripts/$f" "$POS_DIR_OPT/scripts/$f" || { echo "actualizar.sh dejó el $f viejo" >&2; return 1; }
		[[ "$(stat -c '%a' "$POS_DIR_OPT/scripts/$f")" == "755" ]] || { echo "permisos de $f != 755" >&2; return 1; }
	done
	[[ -z "$(find "$POS_DIR_OPT/scripts" -name '.nuevo-*')" ]] || { echo "quedaron temporales en scripts" >&2; return 1; }
	! grep -q 'instalar.sh' "$base_a/act.log" || { echo "pidió reinstalar sin que cambiara pos.service" >&2; return 1; }

	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$POS_DIR_RELEASES/0.2.0")" ]]
	esperar_salud "$POS_DIRECCION" "0.2.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid_a" 113000
	[[ "$(find "$POS_DIR_BACKUPS" -name '*.posbkp' | wc -l)" -ge 2 ]]
	# T-PC6-17 (A6): actualizar no regenera la unidad ni cambia el modo de ARCA.
	[[ "$(sha256sum "$svc_a")" == "$suma_svc_a" ]] || { echo "actualizar.sh cambió pos.service" >&2; return 1; }
	grep -qx 'Environment=POS_ARCA=falso' "$svc_a"
	systemctl stop pos.service

	# b) CP-33: N+1 falla al arrancar tras intentar migración SQL -> rollback a N
	local base_b="$TMP/t3b"
	local p_b
	p_b="$(puerto_libre)"
	preparar_entorno "$base_b" "$p_b" 1
	POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh"
	local svc_b="$POS_DIR_SISTEMA/systemd/system/pos.service"
	local suma_svc_b
	suma_svc_b="$(sha256sum "$svc_b")"
	correr_pty 30 "$base_b/pa.log" "$pasos_pa" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	local vid_b
	vid_b="$(sembrar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA")"

	local bin_roto="$base_b/pos-server-0.3.0-rota"
	cat >"$bin_roto" <<'ROTO'
#!/usr/bin/env bash
set -euo pipefail
if [[ "${1:-}" == "version" ]]; then
	echo "0.3.0-rota"
	exit 0
fi
python3 - "$POS_DIR_DATOS/pos.db" <<'PY'
import sqlite3, sys
db = sys.argv[1]
con = sqlite3.connect(db)
con.execute("CREATE TABLE IF NOT EXISTS futura_n1 (id INTEGER PRIMARY KEY)")
con.execute("""INSERT INTO schema_migraciones (version, nombre, checksum, aplicada_en)
VALUES (999, '0999_rota.sql', 'deadbeef', '2026-12-08T12:00:00.000Z')""")
con.commit()
con.close()
for suf in ("-wal", "-shm"):
    with open(db + suf, "wb") as f:
        f.write(b"resto-wal-n1")
PY
echo "no arranca: migración SQL fallida" >&2
exit 1
ROTO
	chmod +x "$bin_roto"
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.3.0-rota --binario "$bin_roto" --salida "$base_b/dist"

	echo "# versión vieja" >>"$POS_DIR_OPT/scripts/restaurar.sh"
	local rc_roto=0
	set +e
	POS_ROLLBACK_TIMEOUT_SEG=2 correr_pty 30 "$base_b/act_roto.log" "$pasos_act" -- \
		bash "$RAIZ/scripts/actualizar.sh" "$base_b/dist/pos-0.3.0-rota.tar.gz"
	rc_roto=$?
	set -e
	[[ "$rc_roto" -ne 0 ]] || { echo "actualizar.sh debió fallar en CP-33" >&2; return 1; }

	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$POS_DIR_RELEASES/0.1.0")" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid_b" 113000
	# M180: si se vuelve a la versión anterior, los comandos instalados no cambian.
	grep -q '# versión vieja' "$POS_DIR_OPT/scripts/restaurar.sh" || { echo "el rollback cambió los comandos" >&2; return 1; }
	# T-PC6-17 (A6): el rollback tampoco toca la unidad ni el modo de ARCA.
	[[ "$(sha256sum "$svc_b")" == "$suma_svc_b" ]] || { echo "el rollback cambió pos.service" >&2; return 1; }
	grep -qx 'Environment=POS_ARCA=falso' "$svc_b"

	python3 - "$POS_DIR_DATOS/pos.db" "$PIN_PRUEBA" "$FRASE_PRUEBA" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
pin, frase = sys.argv[2], sys.argv[3]
assert con.execute("SELECT count(*) FROM sqlite_schema WHERE name='futura_n1'").fetchone()[0] == 0
assert con.execute("SELECT count(*) FROM log_auditoria WHERE accion='ACTUALIZACION_SISTEMA'").fetchone()[0] == 1
det = con.execute("SELECT coalesce(detalle_json,'') FROM log_auditoria WHERE accion='VOLVER_ATRAS'").fetchone()
assert det and "automatico" in det[0], det
for (d,) in con.execute("SELECT coalesce(detalle_json,'') FROM log_auditoria"):
    assert pin not in d and frase not in d
PY
	systemctl stop pos.service
}

# RF-74 RNF-11 RN-21 @PC-1
test_volver_atras_y_restaurar_pc_nueva() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
		scripts/empaquetar-release.sh \
		scripts/actualizar.sh \
		scripts/volver-atras.sh \
		scripts/restaurar.sh

	local pasos_pa pasos_pin_frase pasos_solo_frase
	pasos_pa=$(cat <<JSON
[
  ["PIN del Dueño \\\\(4 a 8 números\\\\):", "$PIN_PRUEBA"],
  ["Repetilo:", "$PIN_PRUEBA"],
  ["Confirmás", "s"],
  ["PIN del Dueño:", "$PIN_PRUEBA"],
  ["Frase del Dueño \\\\(contraseña de las copias\\\\) para cifrar el backup:", "$FRASE_PRUEBA"],
  ["Repetí la frase del Dueño:", "$FRASE_PRUEBA"]
]
JSON
)
	pasos_pin_frase=$(cat <<JSON
[
  ["PIN del Dueño:", "$PIN_PRUEBA"],
  ["Frase del Dueño", "$FRASE_PRUEBA"]
]
JSON
)
	pasos_solo_frase=$(cat <<JSON
[
  ["Frase del Dueño \\\\(contraseña de las copias\\\\):", "$FRASE_PRUEBA"]
]
JSON
)

	local base="$TMP/t4"
	local p1
	p1="$(puerto_libre)"
	preparar_entorno "$base" "$p1" 1
	bash "$RAIZ/scripts/instalar.sh"
	correr_pty 30 "$base/pa.log" "$pasos_pa" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	local vid
	vid="$(sembrar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA")"

	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"
	# M180: el servicio instalado salió de otra plantilla: se avisa, y se sigue avisando hasta reinstalar.
	echo "# plantilla vieja" >>"$POS_DIR_OPT/scripts/mint/pos.service"
	POS_ROLLBACK_TIMEOUT_SEG=5 correr_pty 30 "$base/act.log" "$pasos_pin_frase" -- \
		bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz"
	grep -q 'pos.service cambió.*scripts/instalar.sh' "$base/act.log" || { echo "no avisó que cambió pos.service" >&2; return 1; }
	grep -q '# plantilla vieja' "$POS_DIR_OPT/scripts/mint/pos.service" || { echo "pisó la plantilla que se usó al instalar" >&2; return 1; }
	esperar_salud "$POS_DIRECCION" "0.2.0"

	# Vuelta atrás manual con PIN + frase
	correr_pty 30 "$base/va.log" "$pasos_pin_frase" -- bash "$RAIZ/scripts/volver-atras.sh"
	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$POS_DIR_RELEASES/0.1.0")" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid" 113000

	python3 - "$POS_DIR_DATOS/pos.db" <<'PY'
import sqlite3, sys
con = sqlite3.connect(sys.argv[1])
det = con.execute("SELECT coalesce(detalle_json,'') FROM log_auditoria WHERE accion='VOLVER_ATRAS'").fetchone()
assert det and "manual" in det[0], det
PY
	local ultimo_bkp
	ultimo_bkp="$(ls -1t "$POS_DIR_BACKUPS"/*.posbkp | head -n1)"

	# Auditoría 2026-12-25, I35: si la restauración falla, se dice por qué y la caja que estaba prendida queda prendida.
	local rc=0
	correr_pty 30 "$base/rest_pin.log" '[["PIN del Dueño:", "000000"]]' -- \
		bash "$RAIZ/scripts/restaurar.sh" "$ultimo_bkp" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "restaurar.sh debió fallar con el PIN equivocado" >&2; return 1; }
	esperar_salud "$POS_DIRECCION" "0.1.0" || { echo "la caja quedó apagada tras fallar la restauración" >&2; return 1; }
	grep -q 'PIN incorrecto' "$base/rest_pin.log" || { echo "no dijo qué falló" >&2; cat "$base/rest_pin.log" >&2; return 1; }
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid" 113000
	systemctl stop pos.service

	# Si estaba apagada, queda apagada.
	rc=0
	correr_pty 30 "$base/rest_pin2.log" '[["PIN del Dueño:", "000000"]]' -- \
		bash "$RAIZ/scripts/restaurar.sh" "$ultimo_bkp" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "restaurar.sh debió fallar con el PIN equivocado" >&2; return 1; }
	! systemctl is-active --quiet pos.service || { echo "prendió una caja que estaba apagada" >&2; return 1; }

	# Restauración en PC nueva (sin pos.db ni clave-datos previos)
	local base_n="$TMP/t4_nueva"
	local p2
	p2="$(puerto_libre)"
	preparar_entorno "$base_n" "$p2" 1
	# Auditoría 2026-12-25, M178: en una PC sin datos, el instalador dice cómo traer los de la que se rompió.
	local salida
	salida="$(bash "$RAIZ/scripts/instalar.sh" 2>&1)"
	grep -q '¿Se rompió la otra PC?.*scripts/restaurar.sh <archivo>' <<<"$salida" || { echo "M178: el instalador no nombra la recuperación: $salida" >&2; return 1; }
	rm -f "$POS_DIR_CONFIG/comercio.json"

	correr_pty 30 "$base_n/rest.log" "$pasos_solo_frase" -- bash "$RAIZ/scripts/restaurar.sh" "$ultimo_bkp"

	[[ -f "$POS_DIR_DATOS/pos.db" ]]
	[[ "$(stat -c '%a' "$POS_DIR_SECRETOS/clave-datos")" == "600" ]]
	[[ -f "$POS_DIR_CONFIG/comercio.json" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid" 113000
	systemctl stop pos.service

	# M178: con datos ya cargados no se propone restaurar.
	salida="$(bash "$RAIZ/scripts/instalar.sh" 2>&1)"
	if grep -q 'Se rompió la otra PC' <<<"$salida"; then echo "M178: propuso restaurar en una PC con datos" >&2; return 1; fi
}

# RNF-14 RF-09 T-PC6-17: el instalador fija POS_ARCA en la unidad sin elegir
# producción por su cuenta, lo conserva al reinstalar, corta con un valor inválido
# antes de tocar nada y revisa NUT avisando sin frenar. Nunca arranca el servidor
# (STUB_SYSTEMCTL_REAL_POS=0) y produccion va solo en línea, sin export.
test_instalar_modo_arca_y_ups() {
	exigir_scripts scripts/instalar.sh scripts/mint/comun.sh scripts/mint/pos.service scripts/mint/verificar-ups.sh

	local base="$TMP/t5"
	preparar_entorno "$base" 7070 0
	local svc="$POS_DIR_SISTEMA/systemd/system/pos.service"
	local salida rc

	# A4: valor inválido en un sistema limpio -> corta sin crear nada.
	rc=0
	salida="$(POS_ARCA=prod bash "$RAIZ/scripts/instalar.sh" 2>&1)" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "A4: POS_ARCA=prod debió cortar" >&2; return 1; }
	grep -q "homologacion, produccion o falso" <<<"$salida" || { echo "A4: falta el mensaje: $salida" >&2; return 1; }
	[[ ! -e "$svc" ]] || { echo "A4: se creó la unidad" >&2; return 1; }
	[[ ! -e "$POS_DIR_DATOS" ]] || { echo "A4: se creó $POS_DIR_DATOS" >&2; return 1; }
	[[ ! -f "$STUB_STATE/users/pos" ]] || { echo "A4: se creó el usuario pos" >&2; return 1; }

	# A3 + A7: sin variable, sin terminal ni unidad -> homologacion con aviso; sin NUT avisa y termina 0.
	salida="$(bash "$RAIZ/scripts/instalar.sh" 2>&1)" || { echo "A3/A7: la instalación sin NUT no debió frenar: $salida" >&2; return 1; }
	grep -qx 'Environment=POS_ARCA=homologacion' "$svc"
	[[ "$(grep -c '^Environment=POS_ARCA=' "$svc")" == "1" ]] || { echo "más de una línea POS_ARCA" >&2; return 1; }
	grep -q "No elegiste el modo de ARCA: queda homologacion" <<<"$salida" || { echo "A3: falta el aviso: $salida" >&2; return 1; }
	grep -q "UPS: no encontré" <<<"$salida" || { echo "A7: falta el aviso de NUT: $salida" >&2; return 1; }
	grep -q "Configurá NUT" <<<"$salida" || { echo "A7: falta el aviso del instalador: $salida" >&2; return 1; }
	grep -q "Instalación lista" <<<"$salida" || { echo "A7: no terminó la instalación: $salida" >&2; return 1; }

	# A1: POS_ARCA explícito queda tal cual (y se informa el cambio).
	salida="$(POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" 2>&1)"
	grep -qx 'Environment=POS_ARCA=falso' "$svc"
	grep -q "antes homologacion, ahora falso" <<<"$salida" || { echo "A1: falta el cambio: $salida" >&2; return 1; }
	grep -q "sudo systemctl restart pos.service" <<<"$salida" || { echo "A1: al cambiar de modo debe pedir reiniciar: $salida" >&2; return 1; }
	if grep -q "Ahora corré scripts/primer-arranque.sh" <<<"$salida"; then echo "A1: al cambiar de modo el mensaje final debe pedir reiniciar" >&2; return 1; fi

	# A5: con la unidad en produccion, reinstalar sin variable la conserva.
	POS_ARCA=produccion bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1
	grep -qx 'Environment=POS_ARCA=produccion' "$svc"
	bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1
	grep -qx 'Environment=POS_ARCA=produccion' "$svc" || { echo "A5: reinstalar perdió produccion" >&2; return 1; }
	# A5 con la forma entre comillas (editada a mano): también se conserva.
	sed -i 's/^Environment=POS_ARCA=produccion$/Environment="POS_ARCA=produccion"/' "$svc"
	salida="$(bash "$RAIZ/scripts/instalar.sh" 2>&1)"
	grep -qx 'Environment=POS_ARCA=produccion' "$svc" || { echo "A5: con comillas perdió produccion" >&2; return 1; }
	grep -q "Modo de ARCA: produccion." <<<"$salida" || { echo "A5: con comillas: $salida" >&2; return 1; }

	# Auditoría 2026-12-25, I37: restaurar.sh le pasa al comando el modo del servicio, no el de quien lo corre.
	printf '#!/usr/bin/env bash\necho "modo=${POS_ARCA:-sin modo}"\nexit 1\n' >"$POS_LINK_ACTUAL/pos-server"
	printf 'x' >"$base/copia.posbkp"
	salida="$(POS_ARCA=falso bash "$RAIZ/scripts/restaurar.sh" "$base/copia.posbkp" 2>&1)" || true
	grep -qx 'modo=produccion' <<<"$salida" || { echo "I37: restaurar.sh no pasó el modo de la unidad: $salida" >&2; return 1; }

	# A9: unidad con un modo inválido editado a mano -> corta sin tocar la unidad.
	sed -i 's/^Environment=POS_ARCA=.*/Environment=POS_ARCA=prod/' "$svc"
	local suma
	suma="$(sha256sum "$svc")"
	rc=0
	bash "$RAIZ/scripts/instalar.sh" >/dev/null 2>&1 || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "A9: una unidad con POS_ARCA=prod debió cortar" >&2; return 1; }
	[[ "$(sha256sum "$svc")" == "$suma" ]] || { echo "A9: se tocó la unidad" >&2; return 1; }

	# A2: la pregunta, con terminal y sin unidad previa.
	local base_p="$TMP/t5p"
	preparar_entorno "$base_p" 7070 0
	local svc_p="$POS_DIR_SISTEMA/systemd/system/pos.service"
	correr_pty 30 "$base_p/vacia.log" '[["\\[homologacion\\]:", ""]]' -- bash "$RAIZ/scripts/instalar.sh"
	grep -qx 'Environment=POS_ARCA=homologacion' "$svc_p" || { echo "A2: Enter vacío no dio homologacion" >&2; return 1; }
	rm -f "$svc_p"
	correr_pty 30 "$base_p/prod.log" '[["\\[homologacion\\]:", "produccion"]]' -- bash "$RAIZ/scripts/instalar.sh"
	grep -qx 'Environment=POS_ARCA=produccion' "$svc_p" || { echo "A2: produccion escrito no quedó" >&2; return 1; }
	rm -f "$svc_p"
	rc=0
	correr_pty 30 "$base_p/mala.log" '[["\\[homologacion\\]:", "x"]]' -- bash "$RAIZ/scripts/instalar.sh" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "A2: una respuesta inválida debió cortar" >&2; return 1; }
	[[ ! -e "$svc_p" ]] || { echo "A2: respuesta inválida creó la unidad" >&2; return 1; }

	# A7: NUT en MODE=none avisa.
	mkdir -p "$POS_DIR_SISTEMA/nut"
	printf 'MODE=none\n' >"$POS_DIR_SISTEMA/nut/nut.conf"
	rc=0
	salida="$(bash "$RAIZ/scripts/mint/verificar-ups.sh" 2>&1)" || rc=$?
	[[ "$rc" == "3" ]] && grep -q "MODE=none" <<<"$salida" || { echo "A7: MODE=none rc=$rc: $salida" >&2; return 1; }

	# A8: NUT configurado -> sin aviso en la instalación.
	printf '# NUT\nMODE="standalone"\n' >"$POS_DIR_SISTEMA/nut/nut.conf"
	printf '# MONITOR comentado no cuenta\n#MONITOR viejo@localhost 1 x y primary\nSHUTDOWNCMD "/sbin/shutdown -h +0"\n' >"$POS_DIR_SISTEMA/nut/upsmon.conf"
	rc=0
	salida="$(bash "$RAIZ/scripts/mint/verificar-ups.sh" 2>&1)" || rc=$?
	[[ "$rc" == "3" ]] && grep -q "MONITOR" <<<"$salida" || { echo "A8: MONITOR comentado rc=$rc: $salida" >&2; return 1; }
	printf 'MONITOR ups@localhost 1 upsmon clave-upsmon-xyz primary\n' >>"$POS_DIR_SISTEMA/nut/upsmon.conf"
	salida="$(POS_ARCA=falso bash "$RAIZ/scripts/instalar.sh" 2>&1)"
	grep -q "UPS: NUT configurado (MODE=standalone)" <<<"$salida" || { echo "A8: falta el OK de NUT: $salida" >&2; return 1; }
	if grep -q "Configurá NUT" <<<"$salida"; then echo "A8: avisó con NUT configurado" >&2; return 1; fi
	if grep -q "clave-upsmon-xyz" <<<"$salida"; then echo "A8: la salida muestra la clave de upsmon" >&2; return 1; fi
	printf 'MODE=standalone\nMONITOR ups@localhost 1 upsmon clave-upsmon-xyz primary\n' >"$POS_DIR_SISTEMA/nut/upsmon.conf"
	rc=0
	salida="$(bash "$RAIZ/scripts/mint/verificar-ups.sh" 2>&1)" || rc=$?
	[[ "$rc" == "3" ]] && grep -q "SHUTDOWNCMD" <<<"$salida" || { echo "A8: sin SHUTDOWNCMD rc=$rc: $salida" >&2; return 1; }
}

# --- T-AND1-01 tanda 3: scripts/mint/configurar-celulares.sh. Nunca se llama al tailscale real ni a sudo. ---

# tailscale simulado: el estado son archivos en $STUB_STATE (serve: a qué puerto reenvía; funnel: prendido).
crear_stubs_celulares() {
	local dir_stubs="$1"
	cat >"$dir_stubs/tailscale" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
echo "tailscale $*" >>"$STUB_LOG"
serve="$STUB_STATE/ts-serve"
json_serve() {
	local funnel="" otra="" puerto nombre="${STUB_TS_NOMBRE-pc.prueba.ts.net.}"
	[[ ! -e "$STUB_STATE/ts-funnel" ]] || funnel=',"AllowFunnel":{"pc.prueba.ts.net:443":true}'
	[[ ! -e "$STUB_STATE/ts-otra-ruta" ]] || otra=',"/x":{"Proxy":"http://127.0.0.1:3000"}'
	if [[ -f "$serve" ]]; then
		puerto="$(cat "$serve")"
		printf '{"TCP":{"443":{"HTTPS":true}},"Web":{"%s:443":{"Handlers":{"/":{"Proxy":"http://127.0.0.1:%s"}%s}}}%s}\n' "${nombre%.}" "$puerto" "$otra" "$funnel"
	else
		printf '{%s}\n' "${funnel#,}"
	fi
}
case "$*" in
	"status --json --peers=false")
		printf '{"BackendState":"%s","Self":{"DNSName":"%s"}%s}\n' "${STUB_TS_ESTADO:-Running}" "${STUB_TS_NOMBRE-pc.prueba.ts.net.}" \
			"${STUB_TS_SIN_HTTPS:+,\"CertDomains\":null}"
		;;
	"serve status --json"|"funnel status --json") json_serve ;;
	"serve reset"|"serve "*" off") rm -f "$serve" ;;
	"serve "*--bg*)
		[[ -z "${STUB_TS_SERVE_NO_PRENDE:-}" ]] || exit 0
		puerto="${*: -1}"
		printf '%s\n' "${puerto##*:}" >"$serve"
		[[ -z "${STUB_TS_FUNNEL_TRAS_SERVE:-}" ]] || : >"$STUB_STATE/ts-funnel"
		;;
	*)
		echo "tailscale simulado: no esperaba «$*»" >&2
		exit 64
		;;
esac
STUB
	cat >"$dir_stubs/sudo" <<'STUB'
#!/usr/bin/env bash
echo "sudo $*" >>"$STUB_LOG"
exit 99
STUB
	# python3 de verdad, anotando con qué argumentos lo llaman: el estado de Tailscale no puede ir ahí.
	cat >"$dir_stubs/python3" <<STUB
#!/usr/bin/env bash
printf 'python3 %s\n' "\$*" >>"\$STUB_LOG.argv"
exec $(command -v python3) "\$@"
STUB
	chmod +x "$dir_stubs/tailscale" "$dir_stubs/sudo" "$dir_stubs/python3"
}

preparar_celulares() {
	local base="$1"
	preparar_entorno "$base" 7070 0
	crear_stubs_celulares "$base/stubs"
	unset STUB_TS_ESTADO STUB_TS_NOMBRE STUB_TS_SIN_HTTPS STUB_TS_FUNNEL_TRAS_SERVE STUB_TS_SERVE_NO_PRENDE
	GUION_CEL="$RAIZ/scripts/mint/configurar-celulares.sh"
	DROPIN_CEL="$POS_DIR_SISTEMA/systemd/system/pos.service.d/celulares.conf"
}

# Contesta «s» a la confirmación («[s/N]»). Uso: confirmar_celulares <log> [--quitar]
confirmar_celulares() {
	local log="$1"
	shift
	correr_pty 30 "$log" '[["\\[s/N\\]", "s"]]' -- bash "$GUION_CEL" "$@"
}

nada_tocado() {
	local que="$1"
	[[ ! -e "$DROPIN_CEL" ]] || { echo "$que: escribió $DROPIN_CEL" >&2; return 1; }
	[[ ! -e "$STUB_STATE/ts-serve" ]] || { echo "$que: dejó serve configurado" >&2; return 1; }
	if grep -Eq '^systemctl (restart|daemon-reload|start|stop)' "$STUB_LOG"; then echo "$que: tocó el servicio" >&2; return 1; fi
	if grep -q '^sudo ' "$STUB_LOG"; then echo "$que: llamó a sudo" >&2; return 1; fi
}

# RF-23 RNF-04 T-AND1-01: avisa que el nombre queda público y sin un «s» no toca nada.
test_celulares_sin_confirmar_no_toca_nada() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel1"
	preparar_celulares "$base"

	correr_pty 30 "$base/no.log" '[["\\[s/N\\]", "n"]]' -- bash "$GUION_CEL" || true
	grep -qi 'públic' "$base/no.log" || { echo "no avisa que el nombre de la PC queda público" >&2; cat "$base/no.log" >&2; return 1; }
	nada_tocado "con «n»"
	correr_pty 30 "$base/enter.log" '[["\\[s/N\\]", ""]]' -- bash "$GUION_CEL" || true
	grep -q '\[s/N\]' "$base/enter.log" || { echo "no pregunta [s/N]" >&2; return 1; }
	nada_tocado "con Enter"
	bash "$GUION_CEL" >"$base/sin-terminal.log" 2>&1 </dev/null || true
	nada_tocado "sin terminal"
}

# RF-23 RNF-04: serve --bg al 7071, las dos variables, reinicio; repetirlo deja lo mismo y Funnel nunca se prende.
test_celulares_configurar_y_repetir() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel2"
	preparar_celulares "$base"

	confirmar_celulares "$base/1.log" || { cat "$base/1.log" >&2; return 1; }
	[[ "$(cat "$STUB_STATE/ts-serve")" == "7071" ]] || { echo "serve no apunta al 7071" >&2; return 1; }
	grep -Eq '^tailscale serve .*--bg.*7071$' "$STUB_LOG" || { echo "falta serve --bg al 7071" >&2; return 1; }
	grep -Eq '^tailscale (serve|funnel) status --json$' "$STUB_LOG" || { echo "no comprobó Funnel" >&2; return 1; }
	grep -qx 'Environment=POS_ORIGEN_REMOTO=https://pc.prueba.ts.net' "$DROPIN_CEL" || { echo "origen mal (sin el punto final):" >&2; cat "$DROPIN_CEL" >&2; return 1; }
	grep -qx 'Environment=POS_DIRECCION_REMOTA=127.0.0.1:7071' "$DROPIN_CEL" || { echo "dirección remota mal" >&2; return 1; }
	grep -qx '\[Service\]' "$DROPIN_CEL" || { echo "falta [Service]" >&2; return 1; }
	# El servicio corre como «pos», pero la unidad la lee systemd: se tiene que poder leer como las demás.
	[[ "$(stat -c '%a' "$DROPIN_CEL")" == "644" ]] || { echo "permisos del drop-in" >&2; return 1; }
	local recarga reinicio
	recarga="$(grep -n '^systemctl daemon-reload' "$STUB_LOG" | head -n1 | cut -d: -f1)"
	reinicio="$(grep -n '^systemctl restart pos.service' "$STUB_LOG" | head -n1 | cut -d: -f1)"
	[[ -n "$recarga" && -n "$reinicio" ]] && ((recarga < reinicio)) || { echo "faltan daemon-reload y restart en orden" >&2; return 1; }

	local antes
	antes="$(sha256sum "$DROPIN_CEL")"
	confirmar_celulares "$base/2.log" || { cat "$base/2.log" >&2; return 1; }
	[[ "$(sha256sum "$DROPIN_CEL")" == "$antes" ]] || { echo "la segunda corrida cambió el drop-in" >&2; return 1; }
	[[ "$(cat "$STUB_STATE/ts-serve")" == "7071" ]] || { echo "la segunda corrida cambió serve" >&2; return 1; }
	[[ "$(find "$(dirname "$DROPIN_CEL")" -type f | wc -l)" == "1" ]] || { echo "quedaron archivos de más" >&2; return 1; }
	if grep -Eq '^tailscale funnel ' <(grep -v '^tailscale funnel status --json$' "$STUB_LOG"); then echo "usó tailscale funnel para algo más que mirar" >&2; return 1; fi
	if grep -q '^sudo ' "$STUB_LOG"; then echo "llamó a sudo" >&2; return 1; fi
}

# RNF-04: con Funnel prendido (la PC quedaría abierta a internet) corta sin encender el acceso.
test_celulares_funnel_prendido_corta() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel3"
	preparar_celulares "$base"
	: >"$STUB_STATE/ts-funnel"

	local rc=0
	confirmar_celulares "$base/f.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con Funnel prendido no cortó" >&2; return 1; }
	grep -q 'Funnel' "$base/f.log" || { echo "no nombra Funnel: $(cat "$base/f.log")" >&2; return 1; }
	# Ni un momento de reenvío: con Funnel prendido saldría a internet.
	sin_tocar_el_servicio "Funnel prendido"
}

# RF-23: sin Tailscale conectado (o sin nombre) no se toca nada.
test_celulares_tailscale_sin_conectar() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel4"
	preparar_celulares "$base"

	local estado rc
	for estado in NeedsLogin Stopped; do
		rc=0
		STUB_TS_ESTADO="$estado" bash "$GUION_CEL" >"$base/$estado.log" 2>&1 </dev/null || rc=$?
		[[ "$rc" -ne 0 ]] || { echo "con $estado no cortó" >&2; return 1; }
		grep -q 'Tailscale' "$base/$estado.log" || { echo "$estado: no dice qué pasa" >&2; return 1; }
		nada_tocado "$estado"
	done
	rc=0
	STUB_TS_NOMBRE="" bash "$GUION_CEL" >"$base/sin-nombre.log" 2>&1 </dev/null || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "sin nombre de la PC no cortó" >&2; return 1; }
	nada_tocado "sin nombre"
}

# RF-23: --quitar deshace (drop-in, serve y reinicio), y repetirlo no falla.
test_celulares_quitar() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel5"
	preparar_celulares "$base"

	confirmar_celulares "$base/1.log" || { cat "$base/1.log" >&2; return 1; }
	[[ -e "$DROPIN_CEL" && -e "$STUB_STATE/ts-serve" ]] || { echo "no quedó configurado" >&2; return 1; }
	: >"$STUB_LOG"
	confirmar_celulares "$base/q.log" --quitar 2>/dev/null || { cat "$base/q.log" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "--quitar dejó el drop-in" >&2; return 1; }
	[[ ! -e "$STUB_STATE/ts-serve" ]] || { echo "--quitar dejó serve" >&2; return 1; }
	grep -q '^systemctl daemon-reload' "$STUB_LOG" || { echo "--quitar sin daemon-reload" >&2; return 1; }
	grep -q '^systemctl restart pos.service' "$STUB_LOG" || { echo "--quitar sin reinicio" >&2; return 1; }
	confirmar_celulares "$base/q2.log" --quitar 2>/dev/null || { echo "repetir --quitar falló: $(cat "$base/q2.log")" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "repetir --quitar creó el drop-in" >&2; return 1; }
}

# RNF-04: el estado de Tailscale (trae los correos de la cuenta) no va como argumento de un proceso, y se pide sin los
# demás equipos.
test_celulares_estado_no_va_en_argumentos() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel6"
	preparar_celulares "$base"

	confirmar_celulares "$base/1.log" || { cat "$base/1.log" >&2; return 1; }
	[[ -s "$STUB_LOG.argv" ]] || { echo "no se anotaron las llamadas a python3" >&2; return 1; }
	if grep -q 'DNSName\|BackendState\|Handlers' "$STUB_LOG.argv"; then echo "el estado de Tailscale viaja en los argumentos" >&2; return 1; fi
	if grep '^tailscale status' "$STUB_LOG" | grep -vqx 'tailscale status --json --peers=false'; then echo "pidió los demás equipos" >&2; return 1; fi
}

# Corta sin tocar nada: ni drop-in, ni reenvío nuevo, ni reinicio.
sin_tocar_el_servicio() {
	local que="$1"
	[[ ! -e "$DROPIN_CEL" ]] || { echo "$que: escribió el drop-in" >&2; return 1; }
	if grep -Eq '^systemctl (restart|daemon-reload|start|stop)' "$STUB_LOG"; then echo "$que: tocó el servicio" >&2; return 1; fi
	if grep -q '^tailscale serve --bg' "$STUB_LOG"; then echo "$que: prendió el reenvío" >&2; return 1; fi
}

# RNF-04: con el 443 ocupado por otra cosa no se la pisa.
test_celulares_443_ocupado() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel7" rc=0
	preparar_celulares "$base"
	echo 3000 >"$STUB_STATE/ts-serve"

	confirmar_celulares "$base/o.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con el 443 ocupado no cortó" >&2; return 1; }
	grep -q '443' "$base/o.log" || { echo "no dice que es el 443: $(cat "$base/o.log")" >&2; return 1; }
	[[ "$(cat "$STUB_STATE/ts-serve")" == "3000" ]] || { echo "pisó lo que había en el 443" >&2; return 1; }
	sin_tocar_el_servicio "443 ocupado"
}

# RNF-04: lo nuestro y además otra ruta en el 443: tampoco se toca.
test_celulares_443_compartido() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel12" rc=0
	preparar_celulares "$base"
	echo 7071 >"$STUB_STATE/ts-serve"
	: >"$STUB_STATE/ts-otra-ruta"

	confirmar_celulares "$base/m.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con el 443 compartido no cortó" >&2; return 1; }
	grep -q '443' "$base/m.log" || { echo "no dice que es el 443: $(cat "$base/m.log")" >&2; return 1; }
	[[ "$(cat "$STUB_STATE/ts-serve")" == "7071" ]] || { echo "cambió lo que había en el 443" >&2; return 1; }
	sin_tocar_el_servicio "443 compartido"
}

# `tailscale serve` sale bien pero no prende nada: no se da por configurado.
test_celulares_serve_no_prende() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel13" rc=0
	preparar_celulares "$base"

	STUB_TS_SERVE_NO_PRENDE=1 confirmar_celulares "$base/n.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "sin reenvío no cortó" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "escribió el drop-in sin reenvío" >&2; return 1; }
	if grep -q '^systemctl restart' "$STUB_LOG"; then echo "reinició la caja" >&2; return 1; fi
}

test_celulares_https_apagado() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel8" rc=0
	preparar_celulares "$base"

	STUB_TS_SIN_HTTPS=1 bash "$GUION_CEL" >"$base/h.log" 2>&1 </dev/null || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "sin certificados HTTPS no cortó" >&2; return 1; }
	grep -q 'HTTPS' "$base/h.log" || { echo "no nombra HTTPS: $(cat "$base/h.log")" >&2; return 1; }
	sin_tocar_el_servicio "HTTPS apagado"
}

# Funnel que aparece recién al prender el reenvío: se apaga lo prendido y la caja no se toca.
test_celulares_funnel_despues_de_serve() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel9" rc=0
	preparar_celulares "$base"

	STUB_TS_FUNNEL_TRAS_SERVE=1 confirmar_celulares "$base/f.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con Funnel después de serve no cortó" >&2; return 1; }
	[[ ! -e "$STUB_STATE/ts-serve" ]] || { echo "dejó el reenvío prendido" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "escribió el drop-in" >&2; return 1; }
	if grep -q '^systemctl restart' "$STUB_LOG"; then echo "reinició la caja" >&2; return 1; fi
}

# systemctl simulado donde falla una vez el pedido que se indica. Uso: systemctl_falla_una_vez <base> restart|is-active
systemctl_falla_una_vez() {
	printf '%s\n' "$2" >"$STUB_STATE/falla-en"
	cat >"$1/stubs/systemctl" <<'STUB'
#!/usr/bin/env bash
echo "systemctl $*" >>"$STUB_LOG"
if [[ "$1" == "$(cat "$STUB_STATE/falla-en")" && ! -e "$STUB_STATE/ya-fallo" ]]; then
	: >"$STUB_STATE/ya-fallo"
	exit 3
fi
exit 0
STUB
}

# La caja reinicia pero no queda andando: también se vuelve atrás.
test_celulares_no_queda_andando() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel14" rc=0
	preparar_celulares "$base"
	systemctl_falla_una_vez "$base" is-active

	confirmar_celulares "$base/a.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con la caja caída no cortó" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "dejó el drop-in" >&2; return 1; }
	[[ ! -e "$STUB_STATE/ts-serve" ]] || { echo "dejó el reenvío" >&2; return 1; }
	grep -q 'como antes' "$base/a.log" || { echo "no dice que quedó como antes: $(cat "$base/a.log")" >&2; return 1; }
}

# Ya estaba configurado y falla al repetirlo: queda lo anterior, con su reenvío prendido.
test_celulares_falla_con_configuracion_anterior() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel15" rc=0 antes
	preparar_celulares "$base"
	confirmar_celulares "$base/1.log" || { cat "$base/1.log" >&2; return 1; }
	antes="$(sha256sum "$DROPIN_CEL")"
	systemctl_falla_una_vez "$base" restart

	STUB_TS_NOMBRE="otra.prueba.ts.net." confirmar_celulares "$base/2.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con el reinicio fallado no cortó" >&2; return 1; }
	[[ -e "$STUB_STATE/ya-fallo" ]] || { echo "no llegó a reiniciar: $(cat "$base/2.log")" >&2; return 1; }
	[[ "$(sha256sum "$DROPIN_CEL")" == "$antes" ]] || { echo "no volvió el drop-in anterior" >&2; return 1; }
	[[ "$(cat "$STUB_STATE/ts-serve" 2>/dev/null)" == "7071" ]] || { echo "apagó un reenvío que andaba" >&2; return 1; }
	grep -q 'como antes' "$base/2.log" || { echo "no dice que quedó como antes: $(cat "$base/2.log")" >&2; return 1; }
}

# Si la caja no reinicia, vuelve atrás: sin drop-in, sin reenvío y con un segundo reinicio.
test_celulares_reinicio_falla() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel10" rc=0
	preparar_celulares "$base"
	systemctl_falla_una_vez "$base" restart

	confirmar_celulares "$base/r.log" || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "con el reinicio fallado no cortó" >&2; return 1; }
	[[ ! -e "$DROPIN_CEL" ]] || { echo "dejó el drop-in" >&2; return 1; }
	[[ ! -e "$STUB_STATE/ts-serve" ]] || { echo "dejó el reenvío" >&2; return 1; }
	[[ "$(grep -c '^systemctl restart pos.service' "$STUB_LOG")" == "2" ]] || { echo "no volvió a reiniciar la caja" >&2; return 1; }
	grep -q 'como antes' "$base/r.log" || { echo "no dice que quedó como antes: $(cat "$base/r.log")" >&2; return 1; }
}

test_celulares_sin_root() {
	exigir_scripts scripts/mint/configurar-celulares.sh scripts/mint/comun.sh
	local base="$TMP/cel11" rc=0
	preparar_celulares "$base"
	printf '#!/usr/bin/env bash\necho 1000\n' >"$base/stubs/id"

	bash "$GUION_CEL" >"$base/sin-root.log" 2>&1 </dev/null || rc=$?
	[[ "$rc" -ne 0 ]] || { echo "sin root no cortó" >&2; return 1; }
	grep -q 'sudo' "$base/sin-root.log" || { echo "no pide sudo: $(cat "$base/sin-root.log")" >&2; return 1; }
	[[ ! -s "$STUB_LOG" ]] || { echo "sin root llegó a correr: $(cat "$STUB_LOG")" >&2; return 1; }
}

correr_bloque() {
	local nombre="$1"
	# POS_PRUEBA_SOLO=<nombre> corre un solo bloque (para trabajar en uno sin esperar los demás).
	if [[ -n "${POS_PRUEBA_SOLO:-}" && "$nombre" != "$POS_PRUEBA_SOLO" ]]; then
		return 0
	fi
	local rc=0
	set +e
	(
		set -euo pipefail
		"$nombre"
	)
	rc=$?
	set -e
	if ((rc == 0)); then
		ok "$nombre"
	else
		falla "$nombre"
	fi
}

# Sin terminal: el instalador no pregunta el modo de ARCA salvo en las pruebas con PTY.
exec </dev/null
# Los bloques de celulares no usan el programa: con POS_PRUEBA_SOLO=test_celulares_… no se compila.
[[ "${POS_PRUEBA_SOLO:-}" == test_celulares_* ]] || compilar_binarios
correr_bloque test_instalar_idempotente_sistema
correr_bloque test_escritorio_no_se_bloquea_por_inactividad
correr_bloque test_atajos_xfce_bloqueados
correr_bloque test_caja_se_vuelve_a_abrir
correr_bloque test_caja_avisa_por_que_no_arranca
correr_bloque test_instalar_no_cambia_a_modo_arca_rechazado
correr_bloque test_instalar_modo_arca_y_ups
correr_bloque test_primer_arranque_y_empaquetado
correr_bloque test_actualizar_y_rollback_cp33
correr_bloque test_actualizar_falla_backup_deja_la_caja_prendida
correr_bloque test_actualizar_no_confia_en_el_paquete
correr_bloque test_firma_de_actualizaciones
correr_bloque test_volver_atras_y_restaurar_pc_nueva
correr_bloque test_celulares_sin_confirmar_no_toca_nada
correr_bloque test_celulares_configurar_y_repetir
correr_bloque test_celulares_funnel_prendido_corta
correr_bloque test_celulares_tailscale_sin_conectar
correr_bloque test_celulares_quitar
correr_bloque test_celulares_estado_no_va_en_argumentos
correr_bloque test_celulares_443_ocupado
correr_bloque test_celulares_https_apagado
correr_bloque test_celulares_funnel_despues_de_serve
correr_bloque test_celulares_reinicio_falla
correr_bloque test_celulares_sin_root
correr_bloque test_celulares_443_compartido
correr_bloque test_celulares_serve_no_prende
correr_bloque test_celulares_no_queda_andando
correr_bloque test_celulares_falla_con_configuracion_anterior

if ((fallas > 0)); then
	echo "instalacion_test: $fallas falla(s)" >&2
	exit 1
fi
echo "instalacion_test: todo ok"
