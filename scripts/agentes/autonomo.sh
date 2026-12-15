#!/usr/bin/env bash
# Trabajador de un carril del modo autónomo: una sesión NUEVA de Claude Code por iteración
# (flujo .agents/flujos/autonomo.md). Cada unidad de trabajo arranca con el contexto limpio.
#
# No se llama directo: lo lanza scripts/agentes/paralelo.sh (vía carril.sh lanzar) con
# POS_CARRIL=<carril> y POS_CONTROL=<control compartido>, dentro del worktree del carril.
# Antes de cada iteración pide su unidad de trabajo a scripts/agentes/cola.py; si la cola
# dice ESPERAR o FIN, sale sin abrir una sesión (paralelo.sh lo relanza cuando algo cambia).
#
# Uso:   POS_CARRIL=c1 POS_CONTROL=<ruta> scripts/agentes/autonomo.sh [máximo de iteraciones, 40] [etiqueta]
# Logs:  .dev-data/autonomo/ del worktree del carril (fuera del repositorio).
set -u

RAIZ="$(git rev-parse --show-toplevel)"
cd "$RAIZ"

CARRIL="${POS_CARRIL:-}"
CONTROL="${POS_CONTROL:-}"
if [ -z "$CARRIL" ] || [ -z "$CONTROL" ]; then
  echo "autonomo.sh es el trabajador de un carril: lanzá la corrida con «make autonomo» (scripts/agentes/paralelo.sh)." >&2
  exit 2
fi
MAX="${1:-40}"
LOGS=".dev-data/autonomo"
ESPERA_ERROR=1200        # 20 min ante un error que no es de cupo
ESPERA_CUPO_DEFECTO=1800 # 30 min si el cupo se agotó y no se puede leer a qué hora vuelve
MAX_ERRORES=9            # ~3 h seguidas de errores (sin contar los de cupo) → termina
MAX_SIN_AVANCE=2         # iteraciones seguidas sin ningún cambio → termina
TMP_BASE="${POS_TMP_BASE:-$HOME/.cache/pos-tmp}"   # temporales por iteración (en disco, no en /tmp)

mkdir -p "$LOGS"
command -v claude >/dev/null || { echo "Falta el comando claude." >&2; exit 1; }

campo() { { grep -m1 -E "^\| *$1 *\|" "$CONTROL" 2>/dev/null || true; } | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
huella() { { git rev-parse HEAD; git status --porcelain; git diff; git for-each-ref refs/heads; } | md5sum | cut -d' ' -f1; }
avisar() { command -v notify-send >/dev/null && notify-send -a "POS" "POS · carril $CARRIL" "$1" 2>/dev/null || true; }

# Cupo agotado: «You've hit your 5-hour limit · resets 11:10pm (America/Argentina/Buenos_Aires)».
# Imprime los segundos a esperar (hasta la hora + 2 min) o nada si el log no es de cupo.
espera_cupo() {
  local linea hora zona hasta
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
  if [ -n "${hasta:-}" ]; then echo $(( hasta - $(date +%s) + 120 )); else echo "$ESPERA_CUPO_DEFECTO"; fi
}

# Duerme de a 60 s y corta antes si el control deja de estar ACTIVO.
dormir() {
  local fin=$(( $(date +%s) + $1 ))
  while [ "$(date +%s)" -lt "$fin" ]; do
    [ "$(campo Estado)" = "ACTIVO" ] || return 1
    sleep 60
  done
}

# Unidad ya integrada en main («Merge <ID>…» de carril.sh integrar).
integrada() { [[ "$1" =~ ^T- ]] && git log main --first-parent --merges --format=%s | grep -qE "^Merge $1\b"; }

errores=0
sin_avance=0
for i in $(seq 1 "$MAX"); do
  e="$(campo Estado)"
  if [ "$e" != "ACTIVO" ]; then
    echo "$(date '+%F %T') Estado: ${e:-desconocido}. Termino."
    break
  fi
  LIMITE="$(campo Límite)"
  unidad="$(python3 scripts/agentes/cola.py tomar "$CARRIL" "$LIMITE")"
  case "$unidad" in
    ESPERAR*|FIN*) echo "$(date '+%F %T') Cola: $unidad. El carril $CARRIL se detiene (paralelo.sh lo relanza cuando haga falta)."; break ;;
  esac

  PROMPT="Seguí el flujo .agents/flujos/autonomo.md (modo autónomo). Sos el carril «${CARRIL}» y trabajás en el worktree $(pwd). \
TU UNIDAD DE TRABAJO (te la asignó la cola; no elijas otra): ${unidad}. Límite de la corrida: ${LIMITE}. \
Control compartido: ${CONTROL} (fuera del repositorio; se escribe solo con scripts/agentes/cola.py nota). \
Autonomía vigente: $(python3 scripts/agentes/autonomia.py reglas). Tag de etapa según el control: $(campo 'Tag de etapa'). \
Hacé UNA sola unidad de trabajo y terminá la respuesta; no uses ScheduleWakeup ni AskUserQuestion. \
Antes de terminar dejá ESTADO.md al día para que la próxima sesión retome sin tu memoria."

  antes="$(huella)"
  log="$LOGS/$(date '+%Y%m%d-%H%M%S')-$CARRIL-iter-$i.log"
  echo "$(date '+%F %T') Iteración $i: $unidad (límite $LIMITE) → $log"

  # Temporales propios de la iteración: los borra este script al terminar (el agente no puede: rm -rf está frenado).
  tmp="$TMP_BASE/$CARRIL/$(date '+%Y%m%d-%H%M%S')-iter-$i"
  mkdir -p "$tmp"

  inicio=$SECONDS
  TMPDIR="$tmp" GOTMPDIR="$tmp" claude -p --permission-mode bypassPermissions "$PROMPT" >"$log" 2>&1
  rc=$?
  echo "$(date '+%F %T') Iteración $i: $(( (SECONDS - inicio) / 60 )) min."
  rm -rf "$tmp"
  git worktree prune 2>/dev/null || true   # copias de mutación hechas con «git worktree add» dentro de $tmp

  cupo="$(espera_cupo "$log")"
  if [ -n "$cupo" ]; then
    echo "$(date '+%F %T') Cupo de uso agotado: espero $((cupo / 60)) min (hasta $(date -d "+$cupo sec" '+%H:%M')) y sigo."
    [ "$cupo" -gt 1800 ] && avisar "Cupo agotado: sigo a las $(date -d "+$cupo sec" '+%H:%M')."
    dormir "$cupo" || { echo "$(date '+%F %T') Estado: $(campo Estado). Termino."; break; }
    continue   # no cuenta como error ni como iteración sin avance
  fi

  if [ $rc -ne 0 ]; then
    errores=$((errores + 1))
    echo "$(date '+%F %T') La sesión terminó con error ($rc). Últimas líneas:"
    tail -n 5 "$log"
    if [ $errores -ge $MAX_ERRORES ]; then
      python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL: $MAX_ERRORES errores seguidos en $unidad. Mirá $RAIZ/$log."
      avisar "Se detuvo por errores en $unidad."
      echo "Demasiados errores seguidos. Termino."
      break
    fi
    echo "Espero $((ESPERA_ERROR / 60)) min y reintento."
    dormir "$ESPERA_ERROR" || { echo "$(date '+%F %T') Estado: $(campo Estado). Termino."; break; }
    continue
  fi
  errores=0

  if [ "$(huella)" = "$antes" ]; then
    sin_avance=$((sin_avance + 1))
    echo "$(date '+%F %T') La iteración no cambió nada ($sin_avance/$MAX_SIN_AVANCE)."
    if [ $sin_avance -ge $MAX_SIN_AVANCE ] && integrada "$unidad"; then
      # Ya está en main y la cola la seguía dando (le faltaba el texto «cerrada salvo» al ESTADO.md): se cierra sola.
      python3 scripts/agentes/cola.py terminar "$unidad" >/dev/null
      python3 scripts/agentes/cola.py nota "Bitácora" "Carril $CARRIL: $unidad ya estaba integrada en main; la di por terminada en la cola."
      echo "$(date '+%F %T') $unidad ya está en main: la doy por terminada y sigo."
      sin_avance=0
      continue
    fi
    if [ $sin_avance -ge $MAX_SIN_AVANCE ]; then
      python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL: dos iteraciones sin avance en $unidad. Mirá $RAIZ/$log."
      avisar "Se detuvo sin avance en $unidad."
      echo "Sin avance. Termino: revisá el último log."
      break
    fi
  else
    sin_avance=0
  fi
done

echo "Fin del carril $CARRIL. Ver: make autonomo-estado"
