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

TMP="$(mktemp -d)"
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

puerto_libre() {
	python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()'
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
import errno, json, os, pty, re, select, signal, subprocess, sys, time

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
	echo "0"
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
	grep -q 'systemctl enable' "$STUB_LOG"

	# NTP y zona horaria Argentina
	grep -q 'timedatectl set-ntp true' "$STUB_LOG"
	grep -q 'timedatectl set-timezone America/Argentina/Buenos_Aires' "$STUB_LOG"

	# LightDM autologin + autostart + dconf bloqueando Alt+F4 / Alt+Tab / Super / Ctrl+Alt+*
	grep -q 'autologin-user=caja' "$POS_DIR_SISTEMA/lightdm/lightdm.conf.d/50-pos-autologin.conf"
	grep -q 'iniciar-caja.sh' "$POS_DIR_SISTEMA/xdg/autostart/pos-caja.desktop"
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

# RF-26 RNF-04 RF-74 @PC-1
test_primer_arranque_y_empaquetado() {
	exigir_scripts \
		scripts/instalar.sh \
		scripts/primer-arranque.sh \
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
  ["Frase del Dueño para cifrar el backup:", "$FRASE_PRUEBA"],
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

	# Empaquetado .tar.gz + .sha256
	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base/dist"
	[[ -f "$base/dist/pos-0.2.0.tar.gz" && -f "$base/dist/pos-0.2.0.tar.gz.sha256" ]]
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
  ["Frase del Dueño para cifrar el backup:", "$FRASE_PRUEBA"],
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
	bash "$RAIZ/scripts/instalar.sh"
	correr_pty 30 "$base_a/pa.log" "$pasos_pa" -- bash "$RAIZ/scripts/primer-arranque.sh"
	esperar_salud "$POS_DIRECCION" "0.1.0"
	local vid_a
	vid_a="$(sembrar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA")"

	bash "$RAIZ/scripts/empaquetar-release.sh" --version 0.2.0 --binario "$BIN_N1" --salida "$base_a/dist"
	POS_ROLLBACK_TIMEOUT_SEG=5 correr_pty 30 "$base_a/act.log" "$pasos_act" -- \
		bash "$RAIZ/scripts/actualizar.sh" "$base_a/dist/pos-0.2.0.tar.gz"

	[[ "$(readlink -f "$POS_LINK_ACTUAL")" == "$(readlink -f "$POS_DIR_RELEASES/0.2.0")" ]]
	esperar_salud "$POS_DIRECCION" "0.2.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid_a" 113000
	[[ "$(find "$POS_DIR_BACKUPS" -name '*.posbkp' | wc -l)" -ge 2 ]]
	systemctl stop pos.service

	# b) CP-33: N+1 falla al arrancar tras intentar migración SQL -> rollback a N
	local base_b="$TMP/t3b"
	local p_b
	p_b="$(puerto_libre)"
	preparar_entorno "$base_b" "$p_b" 1
	bash "$RAIZ/scripts/instalar.sh"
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
  ["Frase del Dueño para cifrar el backup:", "$FRASE_PRUEBA"],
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
  ["Frase del Dueño:", "$FRASE_PRUEBA"]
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
	POS_ROLLBACK_TIMEOUT_SEG=5 correr_pty 30 "$base/act.log" "$pasos_pin_frase" -- \
		bash "$RAIZ/scripts/actualizar.sh" "$base/dist/pos-0.2.0.tar.gz"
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
	systemctl stop pos.service

	# Restauración en PC nueva (sin pos.db ni clave-datos previos)
	local base_n="$TMP/t4_nueva"
	local p2
	p2="$(puerto_libre)"
	preparar_entorno "$base_n" "$p2" 1
	bash "$RAIZ/scripts/instalar.sh"
	rm -f "$POS_DIR_CONFIG/comercio.json"

	correr_pty 30 "$base_n/rest.log" "$pasos_solo_frase" -- bash "$RAIZ/scripts/restaurar.sh" "$ultimo_bkp"

	[[ -f "$POS_DIR_DATOS/pos.db" ]]
	[[ "$(stat -c '%a' "$POS_DIR_SECRETOS/clave-datos")" == "600" ]]
	[[ -f "$POS_DIR_CONFIG/comercio.json" ]]
	esperar_salud "$POS_DIRECCION" "0.1.0"
	verificar_venta_http "$POS_DIRECCION" "$PIN_PRUEBA" "$vid" 113000
	systemctl stop pos.service
}

correr_bloque() {
	local nombre="$1"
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

compilar_binarios
correr_bloque test_instalar_idempotente_sistema
correr_bloque test_primer_arranque_y_empaquetado
correr_bloque test_actualizar_y_rollback_cp33
correr_bloque test_volver_atras_y_restaurar_pc_nueva

if ((fallas > 0)); then
	echo "instalacion_test: $fallas falla(s)" >&2
	exit 1
fi
echo "instalacion_test: todo ok"
