#!/usr/bin/env bash
# Instalación idempotente del POS en Linux Mint (RF-26, RNF-04, RNF-05, RNF-15, RNF-16, CP-46).
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RAIZ_ORIGEN="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=mint/comun.sh
source "$SCRIPT_DIR/mint/comun.sh"

pos_exportar_entorno

PAQUETE=""
if [[ "${1:-}" == "--paquete" && -n "${2:-}" ]]; then
	PAQUETE="$2"
elif (($# > 0)); then
	pos_error "Uso: instalar.sh [--paquete <paquete.tar.gz>]"
	exit 1
fi

DIR_REVISION=""
DIR_PAQUETE=""
limpiar_temporales() {
	[[ -z "$DIR_REVISION" ]] || rm -rf "$DIR_REVISION"
	[[ -z "$DIR_PAQUETE" ]] || rm -rf "$DIR_PAQUETE"
}
trap limpiar_temporales EXIT

if [[ -n "$PAQUETE" && -n "${POS_BINARIO:-}" ]]; then
	pos_error "--paquete y POS_BINARIO no se usan juntos: con --paquete se instala el programa del paquete."
	exit 1
fi

# Lo que ya está en /opt/pos lo puso root: no necesita paquete.
esta_instalado() {
	local ruta raiz
	ruta="$(readlink -f "$1")"
	raiz="$(readlink -f "$POS_DIR_OPT")"
	[[ "$ruta" == "$raiz" || "$ruta" == "$raiz"/* ]]
}

CLAVE_FIRMA="$(pos_clave_firma)"
BINARIO="${POS_BINARIO:-}"
if [[ -n "$PAQUETE" ]]; then
	# Con --paquete se comprueba la firma (con un programa ya instalado) y recién ahí se descomprime en una carpeta propia:
	# todo sale de ahí (ADR 0138).
	[[ -f "$PAQUETE" ]] || { pos_error "No existe el paquete: $PAQUETE"; exit 1; }
	DIR_PAQUETE="$(mktemp -d)"
	cp -- "$PAQUETE" "$DIR_PAQUETE/paquete.tar.gz"
	[[ ! -f "$PAQUETE.firma" ]] || cp -- "$PAQUETE.firma" "$DIR_PAQUETE/paquete.firma"
	if [[ -e "$CLAVE_FIRMA" ]]; then
		if [[ ! -f "$DIR_PAQUETE/paquete.firma" ]]; then
			pos_error "Este paquete no está firmado (falta el archivo .firma) y esta PC solo instala paquetes firmados. No se instaló nada."
			exit 1
		fi
		pos_verificar_firma "$DIR_PAQUETE/paquete.tar.gz" "$DIR_PAQUETE/paquete.firma" || exit 1
	else
		pos_aviso "En esta PC no hay ninguna clave de firma instalada: no se puede comprobar quién armó el paquete."
	fi
	pos_verificar_tarball "$DIR_PAQUETE/paquete.tar.gz"
	mkdir "$DIR_PAQUETE/unpack"
	tar -xzf "$DIR_PAQUETE/paquete.tar.gz" --no-same-owner --no-same-permissions -C "$DIR_PAQUETE/unpack"
	RAIZ_ORIGEN=""
	for candidato in "$DIR_PAQUETE/unpack" "$DIR_PAQUETE/unpack"/*; do
		if [[ -f "$candidato/pos-server" && -d "$candidato/scripts/mint" ]]; then
			RAIZ_ORIGEN="$candidato"
			break
		fi
	done
	[[ -n "$RAIZ_ORIGEN" ]] || {
		pos_error "El paquete no trae el programa y sus guiones."
		exit 1
	}
	if [[ -e "$CLAVE_FIRMA" && -L "$POS_LINK_ACTUAL" ]]; then
		pos_comprobar_armado "$RAIZ_ORIGEN" "$(readlink -f "$POS_LINK_ACTUAL")" || exit 1
	fi
	chmod 0755 "$RAIZ_ORIGEN/pos-server"
	chmod 0755 "$RAIZ_ORIGEN/scripts/mint/"*.sh
	BINARIO="$RAIZ_ORIGEN/pos-server"
	SCRIPT_DIR="$RAIZ_ORIGEN/scripts"
elif [[ -z "$BINARIO" ]]; then
	if [[ -x "$RAIZ_ORIGEN/dist/pos-server" ]]; then
		BINARIO="$RAIZ_ORIGEN/dist/pos-server"
	elif [[ -x "$RAIZ_ORIGEN/pos-server" ]]; then
		BINARIO="$RAIZ_ORIGEN/pos-server"
	fi
fi
if [[ -z "$BINARIO" || ! -x "$BINARIO" ]]; then
	pos_error "No encontré el binario pos-server. Compilalo con 'make build', pasá POS_BINARIO=<ruta> o usá --paquete <paquete.tar.gz>."
	exit 1
fi

if [[ -z "$PAQUETE" && -e "$CLAVE_FIRMA" ]] && ! { esta_instalado "$RAIZ_ORIGEN" && esta_instalado "$BINARIO"; }; then
	pos_error "Esta PC solo instala paquetes firmados. Usá el instalar.sh que ya está instalado, con el paquete y su .firma: sudo $POS_DIR_OPT/scripts/instalar.sh --paquete <paquete.tar.gz>"
	exit 1
fi

# Una clave pública rota no se instala: después no se pisa y la PC rechazaría todas las actualizaciones.
if [[ -f "$RAIZ_ORIGEN/firma-actualizaciones.pub" && ! -e "$CLAVE_FIRMA" ]] && ! pos_validar_publica "$RAIZ_ORIGEN/firma-actualizaciones.pub"; then
	pos_error "La clave de firma que trae el paquete está dañada. No se instaló nada: armalo de nuevo."
	exit 1
fi

UNIDAD_SERVICIO="$POS_DIR_SISTEMA/systemd/system/$POS_SERVICIO"

# 0. Modo de ARCA del servicio (T-PC6-17, ADR 0037, ADR 0066): se elige y se valida
# antes de tocar nada; un valor inválido corta la instalación.
POS_ARCA_ELEGIDO=""
POS_ARCA_CAMBIADO=0
pos_elegir_modo_arca "$UNIDAD_SERVICIO" || exit 1

# Si la base no acepta el modo nuevo, el servicio no arrancaría: se corta acá, sin tocar el que anda (M173).
# El binario se copia a una carpeta temporal porque el usuario del servicio puede no llegar a la del paquete.
if [[ "$POS_ARCA_CAMBIADO" == "1" && -f "$POS_DIR_DATOS/pos.db" ]]; then
	DIR_REVISION="$(mktemp -d)"
	chmod 0755 "$DIR_REVISION"
	cp "$BINARIO" "$DIR_REVISION/pos-server"
	chmod 0755 "$DIR_REVISION/pos-server"
	if ! pos_correr_como_servicio env "POS_ARCA=$POS_ARCA_ELEGIDO" "$DIR_REVISION/pos-server" revisar-modo-arca; then
		pos_error "No se cambió nada: el servicio sigue en modo $(pos_modo_arca_de_unidad "$UNIDAD_SERVICIO")."
		exit 1
	fi
fi

# 1. Validar impresora sin CUPS y usblp activo antes de instalar.
"$SCRIPT_DIR/mint/verificar-cups.sh"

# 2. Usuarios de servicio (pos en lp, dialout) y de caja (separado).
if id "$POS_USUARIO_SERVICIO" >/dev/null 2>&1; then
	usermod -aG lp,dialout "$POS_USUARIO_SERVICIO"
else
	useradd --system --no-create-home --shell /usr/sbin/nologin -G lp,dialout "$POS_USUARIO_SERVICIO"
fi

if ! id "$POS_USUARIO_CAJA" >/dev/null 2>&1; then
	useradd --create-home --shell /bin/bash "$POS_USUARIO_CAJA"
fi

# 3. Carpetas del sistema, releases y datos con permisos 0700.
mkdir -p "$POS_DIR_OPT" "$POS_DIR_RELEASES" "$POS_DIR_OPT/scripts/mint" "$POS_DIR_OPT/scripts/interfaz"
mkdir -p -m 0700 "$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"
chmod 0700 "$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"

# Clave pública de las actualizaciones (ADR 0138): solo si el paquete la trae y todavía no hay ninguna. Una que ya está
# no se pisa nunca: se cambia a mano, con sudo.
if [[ -f "$RAIZ_ORIGEN/firma-actualizaciones.pub" && ! -e "$CLAVE_FIRMA" ]]; then
	mkdir -p "$(dirname "$CLAVE_FIRMA")"
	chmod 0755 "$(dirname "$CLAVE_FIRMA")"
	pos_copiar_reemplazando "$RAIZ_ORIGEN/firma-actualizaciones.pub" "$CLAVE_FIRMA" 0644
	if [[ "$(id -u 2>/dev/null || echo "")" == "0" ]]; then
		chown -R root:root "$(dirname "$CLAVE_FIRMA")"
	fi
	pos_info "Clave de firma instalada: desde ahora solo se instalan paquetes firmados. Comparala con la de la PC donde armás los paquetes:"
	pos_info "$(cat "$CLAVE_FIRMA")"
fi

# 4. Instalar release inicial sin pisar un current existente en reejecución.
VERSION_BIN="$("$BINARIO" version 2>/dev/null || true)"
VERSION_BIN="${VERSION_BIN:-dev}"
pos_validar_version "$VERSION_BIN"
DIR_RELEASE="$POS_DIR_RELEASES/$VERSION_BIN"
mkdir -p "$DIR_RELEASE"
# A un temporal y después mv: con el servicio prendido no se puede escribir sobre el binario en uso.
cp "$BINARIO" "$DIR_RELEASE/.pos-server.nuevo"
chmod 0755 "$DIR_RELEASE/.pos-server.nuevo"
mv -f "$DIR_RELEASE/.pos-server.nuevo" "$DIR_RELEASE/pos-server"
printf '%s\n' "$VERSION_BIN" >"$DIR_RELEASE/VERSION"
if [[ -f "$RAIZ_ORIGEN/ARMADO" && "$(readlink -f "$RAIZ_ORIGEN/ARMADO")" != "$(readlink -f "$DIR_RELEASE/ARMADO")" ]]; then
	cp "$RAIZ_ORIGEN/ARMADO" "$DIR_RELEASE/ARMADO"
fi

if [[ -d "$RAIZ_ORIGEN/config" ]]; then
	mkdir -p "$DIR_RELEASE/config"
	cp -a "$RAIZ_ORIGEN/config/." "$DIR_RELEASE/config/"
fi

if [[ ! -L "$POS_LINK_ACTUAL" ]]; then
	ln -sfn "$DIR_RELEASE" "$POS_LINK_ACTUAL"
fi

# Copiar scripts operativos a POS_DIR_OPT/scripts (si no estamos ya ahí).
if [[ "$(readlink -f "$RAIZ_ORIGEN")" != "$(readlink -f "$POS_DIR_OPT")" ]]; then
	# Reemplazando cada archivo: este guion puede estar corriendo desde esa carpeta.
	for f in instalar.sh primer-arranque.sh actualizar.sh volver-atras.sh restaurar.sh restablecer-pin.sh empaquetar-release.sh; do
		if [[ -f "$RAIZ_ORIGEN/scripts/$f" ]]; then
			pos_copiar_reemplazando "$RAIZ_ORIGEN/scripts/$f" "$POS_DIR_OPT/scripts/$f" 0755
		fi
	done
	for f in "$RAIZ_ORIGEN/scripts/mint/"*; do
		[[ -f "$f" ]] || continue
		modo=0644
		[[ "$f" != *.sh ]] || modo=0755
		pos_copiar_reemplazando "$f" "$POS_DIR_OPT/scripts/mint/$(basename "$f")" "$modo"
	done
	if [[ -f "$RAIZ_ORIGEN/scripts/interfaz/kiosco.sh" ]]; then
		pos_copiar_reemplazando "$RAIZ_ORIGEN/scripts/interfaz/kiosco.sh" "$POS_DIR_OPT/scripts/interfaz/kiosco.sh" 0755
	fi
fi

# 5. Copiar configuración por defecto sin pisar archivos existentes.
if [[ -d "$RAIZ_ORIGEN/config" ]]; then
	for cfg in "$RAIZ_ORIGEN/config"/*.json; do
		[[ -f "$cfg" ]] || continue
		destino="$POS_DIR_CONFIG/$(basename "$cfg")"
		if [[ ! -e "$destino" ]]; then
			cp "$cfg" "$destino"
			chmod 0600 "$destino"
		fi
	done
fi

find "$POS_DIR_OPT" -type d -exec chmod 0755 {} +
find "$DIR_RELEASE" -type f -exec chmod 0644 {} +
chmod 0755 "$DIR_RELEASE/pos-server"
if [[ -d "$POS_DIR_OPT/scripts" ]]; then
	find "$POS_DIR_OPT/scripts" -type f ! -name '*.sh' -exec chmod 0644 {} +
	find "$POS_DIR_OPT/scripts" -type f -name '*.sh' -exec chmod 0755 {} +
fi
if [[ "$(id -u 2>/dev/null || echo "")" == "0" ]]; then
	chown -R root:root "$POS_DIR_OPT"
fi

chown -R "$POS_USUARIO_SERVICIO:$POS_USUARIO_SERVICIO" \
	"$POS_DIR_DATOS" "$POS_DIR_CONFIG" "$POS_DIR_SECRETOS" "$POS_DIR_BACKUPS"

# 6. Regla udev para Epson TM-T20 (/dev/epson-pos).
mkdir -p "$POS_DIR_SISTEMA/udev/rules.d"
cp "$SCRIPT_DIR/mint/99-epson-pos.rules" "$POS_DIR_SISTEMA/udev/rules.d/99-epson-pos.rules"
chmod 0644 "$POS_DIR_SISTEMA/udev/rules.d/99-epson-pos.rules"
udevadm control --reload-rules
udevadm trigger --subsystem-match=usbmisc || udevadm trigger || true

# 7. Unidad systemd pos.service.
pos_render_plantilla \
	"$SCRIPT_DIR/mint/pos.service" \
	"$UNIDAD_SERVICIO" \
	"__POS_USUARIO_SERVICIO__=$POS_USUARIO_SERVICIO" \
	"__POS_LINK_ACTUAL__=$POS_LINK_ACTUAL" \
	"__POS_DIR_DATOS__=$POS_DIR_DATOS" \
	"__POS_DIR_CONFIG__=$POS_DIR_CONFIG" \
	"__POS_DIR_SECRETOS__=$POS_DIR_SECRETOS" \
	"__POS_DIR_BACKUPS__=$POS_DIR_BACKUPS" \
	"__POS_DIRECCION__=$POS_DIRECCION" \
	"__POS_IMPRESORA__=$POS_IMPRESORA" \
	"__POS_EAN__=$POS_EAN" \
	"__POS_LLM__=$POS_LLM" \
	"__POS_TERMINAL__=$POS_TERMINAL" \
	"__POS_LOG_FORMATO__=$POS_LOG_FORMATO" \
	"__POS_ARCA__=$POS_ARCA_ELEGIDO"
systemctl daemon-reload
systemctl enable "$POS_SERVICIO"

# 8. Reloj: NTP activo y zona horaria de Argentina.
timedatectl set-ntp true
timedatectl set-timezone America/Argentina/Buenos_Aires

# 9. Autologin LightDM, autostart de caja y bloqueo de atajos del escritorio.
# La sesión (Xfce o Cinnamon) la fija cada edición de Mint en lightdm.conf.d.
pos_render_plantilla \
	"$SCRIPT_DIR/mint/50-pos-autologin.conf" \
	"$POS_DIR_SISTEMA/lightdm/lightdm.conf.d/50-pos-autologin.conf" \
	"__POS_USUARIO_CAJA__=$POS_USUARIO_CAJA"

pos_render_plantilla \
	"$SCRIPT_DIR/mint/pos-caja.desktop" \
	"$POS_DIR_SISTEMA/xdg/autostart/pos-caja.desktop" \
	"__POS_USUARIO_CAJA__=$POS_USUARIO_CAJA" \
	"__POS_DIR_OPT__=$POS_DIR_OPT"

if [[ -n "${POS_TAURI_DEB:-}" && -f "${POS_TAURI_DEB:-}" ]]; then
	apt-get install -y "$POS_TAURI_DEB"
fi

SCRIPT_ESCRITORIO="$POS_DIR_OPT/scripts/mint/configurar-escritorio.sh"
if [[ "$(id -un 2>/dev/null || echo "")" == "$POS_USUARIO_CAJA" ]]; then
	"$SCRIPT_ESCRITORIO"
else
	CAJA_HOME="$(getent passwd "$POS_USUARIO_CAJA" 2>/dev/null | cut -d: -f6 || true)"
	if [[ -n "$CAJA_HOME" ]]; then
		runuser -u "$POS_USUARIO_CAJA" -- env -u DBUS_SESSION_BUS_ADDRESS -u XDG_RUNTIME_DIR "HOME=$CAJA_HOME" "$SCRIPT_ESCRITORIO" || \
			pos_aviso "No se pudo configurar el escritorio de $POS_USUARIO_CAJA ahora; se aplicará al iniciar sesión."
	else
		runuser -u "$POS_USUARIO_CAJA" -- env -u DBUS_SESSION_BUS_ADDRESS -u XDG_RUNTIME_DIR "$SCRIPT_ESCRITORIO" || \
			pos_aviso "No se pudo configurar el escritorio de $POS_USUARIO_CAJA ahora; se aplicará al iniciar sesión."
	fi
fi

# 10. UPS (documento maestro §13 paso 7, RNF-14): solo se revisa; si falta, avisa sin frenar.
if ! "$SCRIPT_DIR/mint/verificar-ups.sh"; then
	pos_aviso "Sin UPS configurada, un corte de luz apaga la PC de golpe. Configurá NUT para que la apague ordenadamente."
fi

if [[ "$POS_ARCA_CAMBIADO" == "1" ]]; then
	pos_info "Instalación lista (versión $VERSION_BIN). Para que tome el modo de ARCA nuevo, reiniciá el servicio: sudo systemctl restart $POS_SERVICIO (si nunca corriste scripts/primer-arranque.sh, corrélo primero)."
else
	pos_info "Instalación lista (versión $VERSION_BIN). Ahora corré scripts/primer-arranque.sh."
fi
if [[ ! -f "$POS_DIR_DATOS/pos.db" ]]; then
	pos_info "¿Se rompió la otra PC? En vez del primer arranque, corré scripts/restaurar.sh <archivo> con la última copia (.posbkp)."
fi
