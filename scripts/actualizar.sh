#!/usr/bin/env bash
# Actualiza el POS desde un paquete .tar.gz (local o URL http/https) con .sha256,
# backup cifrado previo y rollback automático a los POS_ROLLBACK_TIMEOUT_SEG (60 s)
# ante fallo de arranque (RF-74, CP-33, RN-21, RNF-04).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

pos_exportar_entorno

ORIGEN=""
SHA_EXPLICITO=""

while (($# > 0)); do
	case "$1" in
		--sha256)
			SHA_EXPLICITO="${2:-}"
			shift 2
			;;
		-h|--help)
			echo "Uso: actualizar.sh [--sha256 <archivo_o_url>] <paquete.tar.gz | url>"
			exit 0
			;;
		-*)
			pos_error "Opción desconocida: $1"
			exit 1
			;;
		*)
			if [[ -n "$ORIGEN" ]]; then
				pos_error "Pasá un solo paquete o URL."
				exit 1
			fi
			ORIGEN="$1"
			shift
			;;
	esac
done

[[ -n "$ORIGEN" ]] || {
	pos_error "Falta el paquete o URL. Uso: actualizar.sh <paquete.tar.gz | url>"
	exit 1
}

[[ -L "$POS_LINK_ACTUAL" ]] || {
	pos_error "No existe la instalación actual ($POS_LINK_ACTUAL). Corré scripts/instalar.sh primero."
	exit 1
}
RELEASE_ANTERIOR="$(readlink -f "$POS_LINK_ACTUAL")"
[[ -x "$RELEASE_ANTERIOR/pos-server" ]] || {
	pos_error "Falta pos-server en la versión actual ($RELEASE_ANTERIOR)."
	exit 1
}
VERSION_ANTERIOR=""
if [[ -f "$RELEASE_ANTERIOR/VERSION" ]]; then
	VERSION_ANTERIOR="$(tr -d '\r\n' <"$RELEASE_ANTERIOR/VERSION")"
fi
if [[ -z "$VERSION_ANTERIOR" ]]; then
	VERSION_ANTERIOR="$("$RELEASE_ANTERIOR/pos-server" version 2>/dev/null || echo "desconocida")"
fi

DIR_TRABAJO="$(mktemp -d)"
chmod 0700 "$DIR_TRABAJO"
DIR_FIFOS="$(mktemp -d)"
chmod 0700 "$DIR_FIFOS"
chown "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$DIR_FIFOS"
FIFO_ESTADO="$DIR_FIFOS/estado"
FIFO_ORDEN="$DIR_FIFOS/orden"
RESULTADO_CTRL="$DIR_TRABAJO/resultado"
MARCA_DETENIDO="$DIR_TRABAJO/detenido"
MARCA_REVIRTIENDO="$DIR_TRABAJO/revirtiendo"
PID_CTRL=""

cleanup() {
	set +e
	if [[ -n "$PID_CTRL" ]] && kill -0 "$PID_CTRL" 2>/dev/null; then
		kill "$PID_CTRL" 2>/dev/null || true
		wait "$PID_CTRL" 2>/dev/null || true
	fi
	# Se cortó con la caja detenida y antes de pasar a la versión nueva: se la vuelve a prender.
	if [[ -e "$MARCA_DETENIDO" ]]; then
		pos_servicio start "$POS_SERVICIO" || true
	elif [[ -e "$MARCA_REVIRTIENDO" ]]; then
		# La base puede estar a medio restaurar: no se prende sola.
		pos_error "Se cortó mientras se volvía a $VERSION_ANTERIOR y la caja quedó apagada. Corré volver-atras.sh antes de usarla."
	fi
	rm -rf "$DIR_TRABAJO" "$DIR_FIFOS"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

descargar_url() {
	local url="$1"
	local destino="$2"
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --connect-timeout 10 --max-time 300 -o "$destino" "$url"
	else
		python3 - "$url" "$destino" <<'PY'
import shutil, sys, urllib.request
with urllib.request.urlopen(sys.argv[1], timeout=30) as r, open(sys.argv[2], "wb") as f:
    shutil.copyfileobj(r, f)
PY
	fi
}

# Copia los comandos de la versión nueva a POS_DIR_OPT/scripts (M180). Cada uno va a un temporal y
# después con mv: este mismo guion puede estar corriendo desde ahí. La plantilla pos.service no se
# toca: es la que usó instalar.sh para el servicio instalado, y contra ella se ve si cambió.
instalar_scripts_nuevos() {
	local origen="$RELEASE_NUEVA/scripts"
	local destino="$POS_DIR_OPT/scripts"
	local lista rel tmp modo
	lista="$(cd "$origen" && find . -type f ! -path ./mint/pos.service)" || return 1
	while IFS= read -r rel; do
		rel="${rel#./}"
		modo=0644
		[[ "$rel" != *.sh ]] || modo=0755
		mkdir -p "$(dirname "$destino/$rel")" || return 1
		tmp="$(mktemp "$(dirname "$destino/$rel")/.nuevo-XXXXXX")" || return 1
		if ! { cp "$origen/$rel" "$tmp" && chmod "$modo" "$tmp" && mv -f "$tmp" "$destino/$rel"; }; then
			rm -f "$tmp"
			return 1
		fi
	done <<<"$lista"
}

PAQUETE=""
ARCHIVO_SHA=""

if [[ "$ORIGEN" =~ ^https?:// ]]; then
	PAQUETE="$DIR_TRABAJO/paquete.tar.gz"
	ARCHIVO_SHA="$DIR_TRABAJO/paquete.tar.gz.sha256"
	URL_SHA="${SHA_EXPLICITO:-$ORIGEN.sha256}"
	pos_info "Descargando paquete..."
	descargar_url "$ORIGEN" "$PAQUETE"
	if [[ "$URL_SHA" =~ ^https?:// ]]; then
		descargar_url "$URL_SHA" "$ARCHIVO_SHA"
	else
		ARCHIVO_SHA="$URL_SHA"
	fi
else
	PAQUETE="$ORIGEN"
	ARCHIVO_SHA="${SHA_EXPLICITO:-$ORIGEN.sha256}"
fi

pos_verificar_sha256 "$PAQUETE" "$ARCHIVO_SHA"

pos_verificar_tarball "$PAQUETE"

UNPACK="$DIR_TRABAJO/unpack"
mkdir -p "$UNPACK"
tar -xzf "$PAQUETE" --no-same-owner --no-same-permissions -C "$UNPACK"

RAIZ_PAQUETE=""
if [[ -x "$UNPACK/pos-server" ]]; then
	RAIZ_PAQUETE="$UNPACK"
else
	for candidato in "$UNPACK"/*; do
		if [[ -d "$candidato" && -x "$candidato/pos-server" ]]; then
			RAIZ_PAQUETE="$candidato"
			break
		fi
	done
fi
[[ -n "$RAIZ_PAQUETE" && -x "$RAIZ_PAQUETE/pos-server" ]] || {
	pos_error "El paquete no contiene un binario pos-server ejecutable."
	exit 1
}

NUEVA_VERSION=""
if [[ -f "$RAIZ_PAQUETE/VERSION" ]]; then
	NUEVA_VERSION="$(tr -d '\r\n' <"$RAIZ_PAQUETE/VERSION")"
fi
if [[ -z "$NUEVA_VERSION" ]]; then
	NUEVA_VERSION="$("$RAIZ_PAQUETE/pos-server" version 2>/dev/null || true)"
fi
[[ -n "$NUEVA_VERSION" ]] || {
	pos_error "No se pudo determinar la versión del paquete nuevo."
	exit 1
}
pos_validar_version "$NUEVA_VERSION"

RELEASE_NUEVA="$POS_DIR_RELEASES/$NUEVA_VERSION"
if [[ "$(readlink -f "$RELEASE_NUEVA" 2>/dev/null || echo "$RELEASE_NUEVA")" == "$RELEASE_ANTERIOR" ]]; then
	pos_error "La versión $NUEVA_VERSION ya es la versión activa actual."
	exit 1
fi

rm -rf "$RELEASE_NUEVA"
mkdir -p "$RELEASE_NUEVA"
cp -a "$RAIZ_PAQUETE/." "$RELEASE_NUEVA/"
find "$RELEASE_NUEVA" -type d -exec chmod 0755 {} +
find "$RELEASE_NUEVA" -type f -exec chmod 0644 {} +
find "$RELEASE_NUEVA" -type f -name '*.sh' -exec chmod 0755 {} +
chmod 0755 "$RELEASE_NUEVA/pos-server"
if [[ "$(id -u 2>/dev/null || echo "")" == "0" ]]; then
	chown -R root:root "$RELEASE_NUEVA"
fi

mkfifo -m 0600 "$FIFO_ESTADO" "$FIFO_ORDEN"
chown "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" "$DIR_FIFOS" "$FIFO_ESTADO" "$FIFO_ORDEN"

controlador_actualizacion() {
	set -euo pipefail
	exec 3<"$FIFO_ESTADO"
	exec 4>"$FIFO_ORDEN"

	local linea=""
	if ! IFS= read -r linea <&3 || [[ "$linea" != "AUTORIZADO" ]]; then
		echo "ERROR" >"$RESULTADO_CTRL"
		exec 3<&- 4>&-
		return 1
	fi

	: >"$MARCA_DETENIDO"
	pos_detener_servicio_si_activo "$POS_SERVICIO"
	printf 'RESPALDAR\n' >&4

	if ! IFS= read -r linea <&3 || [[ "$linea" != LISTO\ * ]]; then
		pos_servicio start "$POS_SERVICIO" || true
		echo "ERROR" >"$RESULTADO_CTRL"
		exec 3<&- 4>&-
		return 1
	fi

	local ruta_backup="${linea#LISTO }"
	pos_guardar_metadata_actualizacion \
		"$VERSION_ANTERIOR" "$RELEASE_ANTERIOR" \
		"$NUEVA_VERSION" "$RELEASE_NUEVA" "$ruta_backup"

	ln -sfn "$RELEASE_NUEVA" "$POS_LINK_ACTUAL"
	pos_servicio start "$POS_SERVICIO" || true
	rm -f "$MARCA_DETENIDO"

	if pos_esperar_salud "$POS_DIRECCION" "$POS_ROLLBACK_TIMEOUT_SEG" "$NUEVA_VERSION"; then
		printf 'CONFIRMAR\n' >&4
		echo "OK" >"$RESULTADO_CTRL"
		exec 3<&- 4>&-
		return 0
	fi

	pos_error "La versión $NUEVA_VERSION no levantó dentro de ${POS_ROLLBACK_TIMEOUT_SEG} s; volviendo a $VERSION_ANTERIOR..."
	: >"$MARCA_REVIRTIENDO"
	pos_detener_servicio_si_activo "$POS_SERVICIO"
	ln -sfn "$RELEASE_ANTERIOR" "$POS_LINK_ACTUAL"
	printf 'REVERTIR\n' >&4

	local resp_rev=""
	if ! IFS= read -r resp_rev <&3 || [[ "$resp_rev" != "REVERTIDO" ]]; then
		echo "ERROR_ROLLBACK" >"$RESULTADO_CTRL"
		exec 3<&- 4>&-
		return 1
	fi

	: >"$MARCA_DETENIDO"
	pos_servicio start "$POS_SERVICIO"
	rm -f "$MARCA_DETENIDO" "$MARCA_REVIRTIENDO"
	if ! pos_esperar_salud "$POS_DIRECCION" 20 "$VERSION_ANTERIOR"; then
		pos_esperar_salud "$POS_DIRECCION" 10 || true
	fi
	echo "ROLLBACK" >"$RESULTADO_CTRL"
	exec 3<&- 4>&-
	return 0
}

controlador_actualizacion &
PID_CTRL=$!

rc_guardia=0
set +e
pos_correr_como_servicio "$RELEASE_ANTERIOR/pos-server" actualizar-guardia \
	--estado "$FIFO_ESTADO" \
	--orden "$FIFO_ORDEN" \
	--nueva-version "$NUEVA_VERSION"
rc_guardia=$?
set -e

if ((rc_guardia != 0)); then
	# No se mata al controlador: puede estar por volver a levantar el servicio. Se le deja la línea «FIN»
	# para que salga de la espera en la que esté (también si la guardia no llegó a abrir los FIFOs). Los dos
	# quedan abiertos en lectura y escritura mientras tanto, así ningún open ni escritura suya se traba.
	exec 5<>"$FIFO_ESTADO" 6<>"$FIFO_ORDEN"
	printf 'FIN\n' >&5
	wait "$PID_CTRL" 2>/dev/null || true
	exec 5>&- 6>&-
	PID_CTRL=""
	exit "$rc_guardia"
fi

rc_ctrl=0
set +e
wait "$PID_CTRL"
rc_ctrl=$?
set -e
PID_CTRL=""

resultado="$(cat "$RESULTADO_CTRL" 2>/dev/null || echo "ERROR")"
case "$resultado" in
	OK)
		pos_info "Actualización completada a la versión $NUEVA_VERSION."
		reinstalar="Descomprimí el paquete y, con la caja cerrada: sudo systemctl stop $POS_SERVICIO, después sudo scripts/instalar.sh y al final sudo systemctl start $POS_SERVICIO."
		if ! instalar_scripts_nuevos; then
			pos_aviso "La caja quedó actualizada, pero no se pudieron copiar los comandos nuevos a $POS_DIR_OPT/scripts. $reinstalar"
		elif ! cmp -s "$RELEASE_NUEVA/scripts/mint/pos.service" "$POS_DIR_OPT/scripts/mint/pos.service"; then
			pos_aviso "En esta versión pos.service cambió y actualizar no lo toca. $reinstalar"
		fi
		exit 0
		;;
	ROLLBACK)
		pos_error "La actualización a $NUEVA_VERSION falló. Se restauró la versión $VERSION_ANTERIOR sin pérdida de datos."
		exit 1
		;;
	*)
		pos_error "La actualización falló (estado: $resultado, código: $rc_ctrl)."
		exit 1
		;;
esac
