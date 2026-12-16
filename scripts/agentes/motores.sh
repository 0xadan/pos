# shellcheck shell=bash
# Motores: los agentes CLI que puede usar un carril (autonomo.sh lo carga con «source»).
#
# Para sumar uno (por ejemplo codex), alcanza con agregar acá sus tres funciones; autonomia.py saca la lista de
# motores válidos de los nombres «correr_<motor>»:
#   correr_<motor> "<prompt>"   corre una sesión sin pedir permisos; usa MOTOR_MODELO y MOTOR_ESFUERZO si tienen valor
#   preparar_<motor>            deja listo el worktree; sale con error (y lo explica) si no se puede trabajar
#   cupo_<motor> <log> <rc>     imprime los segundos a esperar si se quedó sin cupo; nada si no es eso
# Un motor nuevo tiene que frenar lo mismo que los hooks de Claude Code (.agents/adaptadores/): si su CLI no tiene
# hooks, no puede correr sin pedir permisos.

ESPERA_CUPO_DEFECTO="${ESPERA_CUPO_DEFECTO:-1800}" # 30 min si el log no dice a qué hora vuelve
ESPERA_CUPO_MAX="${ESPERA_CUPO_MAX:-21600}"        # 6 h: con un límite semanal se vuelve a probar cada tanto

acotar_espera() {
  local s="$1"
  [ "$s" -ge 60 ] || s=60
  [ "$s" -le "$ESPERA_CUPO_MAX" ] || s="$ESPERA_CUPO_MAX"
  echo "$s"
}

# --- Claude Code -----------------------------------------------------------------------------------------------
correr_claude() {
  claude -p --permission-mode bypassPermissions ${MOTOR_MODELO:+--model "$MOTOR_MODELO"} ${MOTOR_ESFUERZO:+--effort "$MOTOR_ESFUERZO"} "$1"
}

preparar_claude() { :; } # sus hooks vienen en el plugin pos (plugin-al-dia.sh)

# «You've hit your 5-hour limit · resets 11:10pm (America/Argentina/Buenos_Aires)»: hasta esa hora + 2 min.
cupo_claude() {
  local linea hora zona hasta=""
  # Solo un log corto (el aviso de cupo es casi toda la salida): un resumen largo que diga «limit» no cuenta.
  [ "$(wc -l <"$1" 2>/dev/null || echo 999)" -le 20 ] || return 0
  linea="$(grep -m1 -iE "hit your .*limit" "$1" 2>/dev/null || true)"
  [ -n "$linea" ] || return 0
  hora="$(grep -oiE 'resets? (at )?[0-9]{1,2}(:[0-9]{2})? ?[ap]m' <<<"$linea" | grep -oiE '[0-9]{1,2}(:[0-9]{2})? ?[ap]m' | tr -d ' ' || true)"
  zona="$(grep -oE '\([A-Za-z_]+/[A-Za-z_/]+\)' <<<"$linea" | tr -d '()' || true)"
  if [ -n "$hora" ]; then
    hasta="$(TZ="${zona:-America/Argentina/Buenos_Aires}" date -d "today $hora" +%s 2>/dev/null || true)"
    [ -n "$hasta" ] && [ "$hasta" -le "$(date +%s)" ] && hasta=$((hasta + 86400))
  fi
  if [ -n "$hasta" ]; then acotar_espera $((hasta - $(date +%s) + 120)); else echo "$ESPERA_CUPO_DEFECTO"; fi
}

# --- Antigravity (agy) -----------------------------------------------------------------------------------------
correr_agy() {
  # El prompt va pegado a -p=: «agy -p --otra-opción» toma la opción como si fuera el prompt.
  agy --dangerously-skip-permissions ${MOTOR_MODELO:+--model "$MOTOR_MODELO"} ${MOTOR_ESFUERZO:+--effort "$MOTOR_ESFUERZO"} -p="$1"
}

# Pone los frenos en el worktree y comprueba que bloquean. Sin eso, agy no arranca.
preparar_agy() {
  local fuente=.agents/adaptadores/antigravity r
  if ! git diff --quiet "$(git merge-base main HEAD)" -- .agents/adaptadores scripts/agentes/guardarrailes.py 2>/dev/null; then
    echo "Esta rama cambió los frenos del kit: agy no arranca." >&2; return 1
  fi
  cp "$fuente/hooks.json" .agents/hooks.json || return 1
  r="$(cd .agents && printf '%s' '{"hookEventName":"PreToolUse","toolCall":{"name":"run_command","args":{"CommandLine":"git push origin main"}}}' |
    sh -c "$(python3 -c 'import json; print(json.load(open("hooks.json"))["pos-freno"]["PreToolUse"][0]["hooks"][0]["command"])')")"
  if ! grep -q '"decision": "deny".*git push' <<<"$r"; then
    echo "El freno de agy no bloqueó la prueba (git push): agy no arranca." >&2; return 1
  fi
}

# agy no dice en el log a qué hora vuelve: lo dice «agy usage». Los modelos claude-* y gpt-* tienen su propio cupo.
cupo_agy() {
  local segundos
  if [ "$2" -eq 0 ] && [ "$(wc -l <"$1" 2>/dev/null || echo 999)" -gt 20 ]; then return 0; fi
  segundos="$(timeout 60 agy usage --json 2>/dev/null | python3 -c '
import json, sys
from datetime import datetime, timezone
try:
    grupos = json.load(sys.stdin)["command"]["data"]["groups"]
    pre = "3p-" if sys.argv[1].lower().startswith(("claude", "gpt")) else "gemini-"
    horas = [b.get("reset_time") for g in grupos for b in g["buckets"] if b["id"].startswith(pre) and b.get("remaining_fraction", 0) <= 0.005]
    if horas:
        fin = [datetime.fromisoformat(h.replace("Z", "+00:00")) for h in horas if h]
        print(int((max(fin) - datetime.now(timezone.utc)).total_seconds()) + 120 if fin else "sin-hora")
except (ValueError, KeyError, TypeError, AttributeError):
    pass' "${MOTOR_MODELO:-gemini}" 2>/dev/null || true)"
  if [[ "$segundos" =~ ^-?[0-9]+$ ]]; then acotar_espera "$segundos"; return 0; fi
  if [ -n "$segundos" ] || tail -n 20 "$1" 2>/dev/null |
    grep -qiE 'RESOURCE_EXHAUSTED|quota (exceeded|exhausted|reached)|exceeded your .*quota|exhausted your .*(quota|capacity)|rate.?limit(ed| exceeded| reached)|too many requests|(error|status|code|http)[^0-9]{0,12}429'; then
    echo "$ESPERA_CUPO_DEFECTO"
  fi
}
