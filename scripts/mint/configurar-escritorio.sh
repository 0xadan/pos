#!/usr/bin/env bash
# Deshabilita atajos del escritorio, en Xfce y en Cinnamon (Alt+F4, Alt+Tab, Super, Ctrl+Alt+*,
# teclas de función globales) y el teclado táctil en pantalla para el usuario de caja
# (RNF-16). También apaga, en Xfce y en Cinnamon, el bloqueo por inactividad, el
# apagado de pantalla y la suspensión con corriente: ese usuario no tiene contraseña
# para desbloquear.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=comun.sh
source "$SCRIPT_DIR/comun.sh"

cargar_dconf() {
	dconf load /org/cinnamon/ <<'DCONF'
[desktop/keybindings]
overlay-key=''
panel-main-menu=[]
panel-run-dialog=[]

[desktop/keybindings/wm]
close=[]
switch-windows=[]
switch-windows-backward=[]
switch-group=[]
switch-group-backward=[]
switch-panels=[]
switch-to-workspace-left=[]
switch-to-workspace-right=[]
switch-to-workspace-up=[]
switch-to-workspace-down=[]
move-to-workspace-left=[]
move-to-workspace-right=[]
show-desktop=[]
panel-main-menu=[]
panel-run-dialog=[]

[desktop/keybindings/media-keys]
screensaver=[]
lock-screen=[]
log-out=[]
terminal=[]
www=[]
home=[]
help=[]

[muffin/keybindings]
close=[]
switch-windows=[]
switch-windows-backward=[]
switch-to-workspace-left=[]
switch-to-workspace-right=[]
switch-to-workspace-up=[]
switch-to-workspace-down=[]

[desktop/a11y/applications]
screen-keyboard-enabled=false
DCONF
}

# Cinnamon: va en una carga aparte porque un solo valor inválido descarta la carga entera.
apagar_bloqueo_cinnamon() {
	dconf load /org/cinnamon/ <<'DCONF'
[desktop/screensaver]
lock-enabled=false

[desktop/session]
idle-delay=uint32 0

[settings-daemon/plugins/power]
sleep-display-ac=0
sleep-inactive-ac-timeout=0
DCONF
}

# Xfce (la PC del local): protector, bloqueo, apagado de pantalla y suspensión.
# inactivity-on-ac va en minutos y «nunca» es 14 hasta xfce4-power-manager 4.18 y 0
# desde 4.20 (cada uno suspende con el valor del otro): 30000 (20 días) sirve en los dos.
apagar_bloqueo_xfce() {
	local fallo=0 energia=/xfce4-power-manager
	xfconf-query -c xfce4-screensaver -p /saver/enabled -n -t bool -s false || fallo=1
	xfconf-query -c xfce4-screensaver -p /lock/enabled -n -t bool -s false || fallo=1
	xfconf-query -c xfce4-power-manager -p "$energia/dpms-enabled" -n -t bool -s false || fallo=1
	xfconf-query -c xfce4-power-manager -p "$energia/blank-on-ac" -n -t int -s 0 || fallo=1
	xfconf-query -c xfce4-power-manager -p "$energia/inactivity-on-ac" -n -t uint -s 30000 || fallo=1
	return "$fallo"
}

if command -v xfconf-query >/dev/null 2>&1 && ! apagar_bloqueo_xfce 2>/dev/null; then
	pos_aviso "No se pudo apagar el bloqueo de pantalla de Xfce ahora; se aplicará al iniciar sesión."
fi

# Atajos de Xfce (la PC del local). Xfce copia los de fábrica a «custom» y, con override
# en true, solo mira esa copia: vaciarla los apaga en el momento y no vuelven a copiarse.
bloquear_atajos_xfce() {
	local fallo=0 canal=xfce4-keyboard-shortcuts atajos atajo
	xfconf-query -c "$canal" -p /commands/custom/override -n -t bool -s true || fallo=1
	xfconf-query -c "$canal" -p /xfwm4/custom/override -n -t bool -s true || fallo=1
	atajos="$(xfconf-query -c "$canal" -l)" || return 1
	while IFS= read -r atajo; do
		case "$atajo" in
			/commands/custom/override | /xfwm4/custom/override) ;;
			/commands/custom/* | /xfwm4/custom/*) xfconf-query -c "$canal" -r -p "$atajo" || fallo=1 ;;
		esac
	done <<<"$atajos"
	return "$fallo"
}

if command -v xfconf-query >/dev/null 2>&1 && ! bloquear_atajos_xfce 2>/dev/null; then
	pos_aviso "No se pudieron bloquear los atajos de Xfce ahora; se aplicará al iniciar sesión."
fi

if ! command -v dconf >/dev/null 2>&1; then
	pos_aviso "dconf no está disponible; se omite el bloqueo de atajos de Cinnamon."
	exit 0
fi

for carga in apagar_bloqueo_cinnamon cargar_dconf; do
	"$carga" 2>/dev/null && continue
	if [[ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ]] && command -v dbus-run-session >/dev/null 2>&1; then
		dbus-run-session -- bash -c "$(declare -f "$carga"); $carga" 2>/dev/null && continue
	fi
	pos_aviso "No se pudo aplicar dconf ahora (sin sesión D-Bus activa); se aplicará al iniciar sesión."
done
