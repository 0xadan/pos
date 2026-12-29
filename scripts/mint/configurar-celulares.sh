#!/usr/bin/env bash
# Prepara (o quita) en esta PC la entrada de los celulares por Tailscale (T-AND1-01, RF-23, RNF-04).
# No lo llama instalar.sh: se corre a mano con sudo y se puede repetir. No instala ni conecta Tailscale.
# Uso: configurar-celulares.sh [--quitar]   (runbook: docs/runbooks/celulares-tailscale.md)
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=comun.sh
source "$SCRIPT_DIR/comun.sh"

# Donde escucha la entrada de celulares del servidor (config.DireccionRemotaPorDefecto).
DIRECCION_REMOTA="127.0.0.1:7071"
DIR_DROPIN="$POS_DIR_SISTEMA/systemd/system/$POS_SERVICIO.d"
DROPIN="$DIR_DROPIN/celulares.conf"
APAGAR_SERVE="sudo tailscale serve --https=443 off"

# Lo que dice Tailscale (leer_tailscale).
TS_ESTADO=""      # BackendState
TS_NOMBRE=""      # nombre de la PC en la red de Tailscale, sin el punto final
TS_HTTPS=""       # no = los certificados HTTPS están apagados; ? = no lo informa
TS_FUNNEL=""      # puertos con Funnel prendido
TS_443=""         # libre | nuestro | mezclado (lo nuestro y algo más) | otro
TS_APUNTA=""      # si = https://<nombre> reenvía a DIRECCION_REMOTA
TS_OTROS=""       # otros puertos que ya usa `tailscale serve`

leer_tailscale() {
	local estado serve datos
	# Sin los demás equipos. El estado trae correos: va por descriptores, nunca como argumento (lo ve cualquier usuario).
	estado="$(timeout 20 tailscale status --json --peers=false)" || return 1
	serve="$(timeout 20 tailscale serve status --json)" || return 1
	datos="$(python3 -I - "http://$DIRECCION_REMOTA" 3<<<"$estado" 4<<<"${serve:-null}" <<'PY'
import json, re, sys

estado, serve = json.load(open(3)), json.load(open(4)) or {}
destino = sys.argv[1]
yo = estado.get("Self") or {}
nombre = (yo.get("DNSName") or "").rstrip(".").lower()
https = "?"
if "CertDomains" in estado:
    https = "si" if estado["CertDomains"] else "no"

# La configuración guardada y la de los `serve` que alguien dejó corriendo en una terminal.
partes = [serve, *(serve.get("Foreground") or {}).values()]
funnel = sorted({k.rsplit(":", 1)[-1] for p in partes for k, v in (p.get("AllowFunnel") or {}).items() if v})
puertos = {str(k) for p in partes for k in (p.get("TCP") or {})}
webs = [(k, v.get("Handlers") or {}) for p in partes for k, v in (p.get("Web") or {}).items()]
puertos |= {k.rsplit(":", 1)[-1] for k, _ in webs}
en_443 = [h for k, h in webs if k.endswith(":443")]
nuestro = {"Proxy": destino}
de_terminal = any("443" in (p.get("TCP") or {}) for p in partes[1:])
if "443" not in puertos:
    uso = "libre"
elif not de_terminal and en_443 and all(h == {"/": nuestro} for h in en_443):
    uso = "nuestro"
elif not de_terminal and any(h.get("/") == nuestro for h in en_443):
    uso = "mezclado"
else:
    uso = "otro"
raiz = ((serve.get("Web") or {}).get(f"{nombre}:443") or {}).get("Handlers", {}).get("/")

for valor in (estado.get("BackendState") or "", nombre if re.fullmatch(r"[a-z0-9-]+(\.[a-z0-9-]+)+", nombre) else "",
              https, " ".join(funnel), uso, "si" if raiz == nuestro else "no", " ".join(sorted(puertos - {"443"}))):
    print(valor)
PY
	)" || return 1
	{
		IFS= read -r TS_ESTADO
		IFS= read -r TS_NOMBRE
		IFS= read -r TS_HTTPS
		IFS= read -r TS_FUNNEL
		IFS= read -r TS_443
		IFS= read -r TS_APUNTA
		IFS= read -r TS_OTROS || true
	} <<<"$datos"
}

# Sin terminal o sin un «s» no se sigue.
confirmar() {
	local respuesta=""
	if [[ ! -t 0 ]]; then
		pos_error "Corré este comando desde una terminal: pide que confirmes. No se cambió nada."
		exit 1
	fi
	printf '[pos] ¿Seguir? [s/N]: '
	IFS= read -r respuesta || true
	case "$respuesta" in
		s | S | si | Si | SI | sí | Sí) return 0 ;;
	esac
	pos_info "No se cambió nada."
	exit 0
}

# Estado para deshacer si algo falla a mitad de camino.
EN_CURSO=0
SERVE_NUEVO=0
DROPIN_TOCADO=0
REINICIADO=0
DIR_TMP=""

al_salir() {
	local rc=$? completo=1
	trap - EXIT
	set +e
	if ((EN_CURSO == 1)); then
		pos_error "No se pudo completar. Deshaciendo los cambios..."
		if ((DROPIN_TOCADO == 1)); then
			if [[ -f "$DIR_TMP/anterior" ]]; then
				pos_copiar_reemplazando "$DIR_TMP/anterior" "$DROPIN" 0644 || completo=0
			else
				rm -f "$DROPIN" || completo=0
				rmdir "$DIR_DROPIN" 2>/dev/null
			fi
			systemctl daemon-reload || completo=0
			if ((REINICIADO == 1)); then
				pos_servicio restart || completo=0
			fi
		fi
		if ((SERVE_NUEVO == 1)); then
			# Puede fallar porque nunca llegó a prenderse: se mira cómo quedó.
			timeout 20 tailscale serve --https=443 off >/dev/null 2>&1
			leer_tailscale && [[ "$TS_443" == libre ]] || {
				completo=0
				pos_aviso "Revisá que no haya quedado el reenvío: $APAGAR_SERVE"
			}
		fi
		if ((completo == 1)); then
			pos_error "Quedó como antes. Corregí lo que dice arriba y volvé a correr este comando."
		else
			pos_error "No todo se pudo deshacer. Mirá que la caja abra; si no, corré: sudo systemctl restart $POS_SERVICIO"
		fi
		((rc != 0)) || rc=1
	fi
	[[ -z "$DIR_TMP" ]] || rm -rf "$DIR_TMP"
	exit "$rc"
}

configurar() {
	if ! command -v tailscale >/dev/null 2>&1; then
		pos_error "Falta Tailscale en esta PC. Instalalo, conectalo y volvé a correr este comando."
		exit 1
	fi
	if ! systemctl cat "$POS_SERVICIO" >/dev/null 2>&1; then
		pos_error "El sistema de caja no está instalado en esta PC ($POS_SERVICIO). Primero corré instalar.sh."
		exit 1
	fi
	if ! leer_tailscale; then
		pos_error "No se pudo consultar Tailscale. Fijate que esté andando: tailscale status"
		exit 1
	fi
	if [[ "$TS_ESTADO" != "Running" ]]; then
		pos_error "Tailscale no está conectado. Conectalo con: sudo tailscale up"
		exit 1
	fi
	if [[ -z "$TS_NOMBRE" ]]; then
		pos_error "Tailscale no le da un nombre a esta PC. Activá MagicDNS en la página de Tailscale (DNS) y volvé a probar."
		exit 1
	fi
	if [[ "$TS_HTTPS" == no ]]; then
		pos_error "Faltan los certificados HTTPS. En la página de Tailscale (DNS) activá «HTTPS Certificates» y volvé a probar."
		exit 1
	fi
	if [[ -n "$TS_FUNNEL" ]]; then
		pos_error "Funnel está prendido (puerto $TS_FUNNEL) y publica esta PC en internet. No se cambió nada."
		local puerto
		for puerto in $TS_FUNNEL; do
			pos_error "Apagalo con: sudo tailscale funnel --https=$puerto off"
		done
		exit 1
	fi
	if [[ "$TS_443" == otro || "$TS_443" == mezclado ]]; then
		pos_error "Tailscale ya usa el puerto 443 de esta PC para otra cosa. No se cambió nada."
		pos_error "Miralo con «tailscale serve status». Si no hace falta, apagalo con: $APAGAR_SERVE"
		exit 1
	fi

	pos_info "Los celulares van a entrar por https://$TS_NOMBRE, solo desde tu red de Tailscale."
	pos_info "Atención: el nombre «$TS_NOMBRE» queda público, para siempre, en los registros de certificados de internet."
	pos_info "Cualquiera puede ver el nombre, pero no entrar. Si dice algo del local o de una persona, cortá y cambialo en Tailscale."
	pos_info "La caja se reinicia: hacelo sin una venta a medio cargar."
	[[ -z "$TS_OTROS" ]] || pos_info "Lo que Tailscale ya comparte en el puerto $TS_OTROS no se toca."
	confirmar

	DIR_TMP="$(mktemp -d)"
	[[ ! -f "$DROPIN" ]] || cp "$DROPIN" "$DIR_TMP/anterior"
	cat >"$DIR_TMP/nuevo" <<EOF
# Lo escribe configurar-celulares.sh. Para sacarlo: configurar-celulares.sh --quitar
[Service]
Environment=POS_ORIGEN_REMOTO=https://$TS_NOMBRE
Environment=POS_DIRECCION_REMOTA=$DIRECCION_REMOTA
EOF

	EN_CURSO=1
	[[ "$TS_443" != libre ]] || SERVE_NUEVO=1
	# Con plazo: si falta habilitar algo en la cuenta, Tailscale muestra un enlace y se queda esperando.
	timeout --foreground 120 tailscale serve --bg --https=443 "http://$DIRECCION_REMOTA" </dev/null || {
		pos_error "Tailscale no pudo prender el reenvío. Si arriba mostró un enlace, abrilo y habilitá lo que pide."
		exit 1
	}
	if ! leer_tailscale || [[ "$TS_APUNTA" != si || -n "$TS_FUNNEL" ]]; then
		pos_error "El reenvío de Tailscale no quedó como se esperaba (o quedó Funnel prendido)."
		exit 1
	fi
	DROPIN_TOCADO=1
	pos_copiar_reemplazando "$DIR_TMP/nuevo" "$DROPIN" 0644
	systemctl daemon-reload
	REINICIADO=1
	pos_servicio restart
	sleep 2
	if ! pos_servicio is-active --quiet; then
		pos_error "El sistema de caja no volvió a arrancar. Detalle: journalctl -u $POS_SERVICIO"
		exit 1
	fi
	EN_CURSO=0

	pos_info "Listo. En la PC: Configuración › Dispositivos tiene que decir «Los celulares pueden entrar.»"
}

quitar() {
	local leido=0 reenvio=0 fallo=0
	if command -v tailscale >/dev/null 2>&1 && leer_tailscale; then
		leido=1
		[[ "$TS_443" != nuestro && "$TS_443" != mezclado ]] || reenvio=1
	fi
	if [[ ! -f "$DROPIN" ]] && ((reenvio == 0)); then
		if ((leido == 0)); then
			pos_aviso "No pude consultar Tailscale. Si quedó el reenvío, apagalo con: $APAGAR_SERVE"
		fi
		pos_info "El acceso desde celulares no estaba configurado. No se cambió nada."
		return 0
	fi
	pos_info "Se apaga el acceso desde celulares y la caja se reinicia: hacelo sin una venta a medio cargar."
	confirmar

	# Primero se cierra la entrada de afuera.
	if ((reenvio == 1)); then
		local -a apagar=(--https=443)
		[[ "$TS_443" != mezclado ]] || apagar+=(--set-path=/)
		timeout 20 tailscale serve "${apagar[@]}" off || {
			pos_aviso "No se pudo apagar el reenvío. Hacelo a mano: $APAGAR_SERVE"
			fallo=1
		}
	elif ((leido == 0)); then
		pos_aviso "No pude consultar Tailscale. Revisá que no quede el reenvío: $APAGAR_SERVE"
		fallo=1
	fi
	if [[ -f "$DROPIN" ]]; then
		rm -f "$DROPIN"
		rmdir "$DIR_DROPIN" 2>/dev/null || true
		if ! { systemctl daemon-reload && pos_servicio restart; }; then
			pos_error "No se pudo reiniciar la caja. Corré: sudo systemctl daemon-reload && sudo systemctl restart $POS_SERVICIO"
			exit 1
		fi
	fi
	if ((fallo == 1)); then
		pos_error "Quedó algo sin quitar: mirá el aviso de arriba."
		exit 1
	fi
	pos_info "Listo: los celulares ya no entran. Siguen en Configuración › Dispositivos hasta que los des de baja."
}

if (($# > 1)) || [[ -n "${1:-}" && "${1:-}" != "--quitar" ]]; then
	pos_error "Uso: configurar-celulares.sh [--quitar]"
	exit 2
fi
if [[ "$(id -u)" != "0" ]]; then
	pos_error "Corré este comando con sudo."
	exit 1
fi
umask 022
trap al_salir EXIT
trap 'exit 130' INT TERM HUP

if [[ "${1:-}" == "--quitar" ]]; then
	quitar
else
	configurar
fi
