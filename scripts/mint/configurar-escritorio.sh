#!/usr/bin/env bash
# Deshabilita atajos del escritorio Cinnamon (Alt+F4, Alt+Tab, Super, Ctrl+Alt+*,
# teclas de función globales) y el teclado táctil en pantalla para el usuario de caja
# (RNF-16).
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

if ! command -v dconf >/dev/null 2>&1; then
	pos_aviso "dconf no está disponible; se omite el bloqueo de atajos de Cinnamon."
	exit 0
fi

if ! cargar_dconf 2>/dev/null; then
	if [[ -z "${DBUS_SESSION_BUS_ADDRESS:-}" ]] && command -v dbus-run-session >/dev/null 2>&1; then
		if ! dbus-run-session -- bash -c "$(declare -f cargar_dconf); cargar_dconf" 2>/dev/null; then
			pos_aviso "No se pudo aplicar dconf ahora (sin sesión D-Bus activa); se aplicará al iniciar sesión."
		fi
	else
		pos_aviso "No se pudo aplicar dconf ahora (sin sesión D-Bus activa); se aplicará al iniciar sesión."
	fi
fi
