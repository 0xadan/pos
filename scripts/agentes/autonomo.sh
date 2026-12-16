#!/usr/bin/env bash
# Trabajador de un carril del modo autónomo: una sesión NUEVA del agente CLI del carril por iteración
# (flujo .agents/flujos/autonomo.md). Cada unidad de trabajo arranca con el contexto limpio.
#
# No se llama directo: lo lanza scripts/agentes/paralelo.sh (vía carril.sh lanzar) con
# POS_CARRIL=<carril> y POS_CONTROL=<control compartido>, dentro del worktree del carril.
# Antes de cada iteración pide su unidad de trabajo a scripts/agentes/cola.py; si la cola
# dice ESPERAR o FIN, sale sin abrir una sesión (paralelo.sh lo relanza cuando algo cambia).
#
# Uso:   POS_CARRIL=c1 POS_CONTROL=<ruta> scripts/agentes/autonomo.sh [máximo de iteraciones, 40] [etiqueta]
# Motor: claude, agy… según autonomia.json o POS_MOTORES; se lee antes de cada iteración. Cómo se llama cada uno,
#        sus frenos y su aviso de cupo están en motores.sh.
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
MAX_ERRORES=9            # ~3 h seguidas de errores (sin contar los de cupo) → termina
MAX_SIN_AVANCE=2         # iteraciones seguidas sin ningún cambio → termina
TMP_BASE="${POS_TMP_BASE:-$HOME/.cache/pos-tmp}"   # temporales por iteración (en disco, no en /tmp)

mkdir -p "$LOGS"
CTRL_DIR="$(dirname "$CONTROL")"
# shellcheck source=scripts/agentes/motores.sh
. scripts/agentes/motores.sh
PAUSA="${POS_PAUSA:-60}"

campo() { { grep -m1 -E "^\| *$1 *\|" "$CONTROL" 2>/dev/null || true; } | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
huella() { { git rev-parse HEAD; git status --porcelain; git diff; git for-each-ref refs/heads; } | md5sum | cut -d' ' -f1; }

motor_vigente() { python3 scripts/agentes/autonomia.py motor "$CARRIL"; }

# Duerme de a 60 s y corta antes si el control deja de estar ACTIVO (error) o si al carril le cambiaron el motor.
dormir() {
  local fin=$(( $(date +%s) + $1 ))
  while [ "$(date +%s)" -lt "$fin" ]; do
    [ "$(campo Estado)" = "ACTIVO" ] || return 1
    [ "$(motor_vigente)" = "$MOTOR" ] || return 0
    sleep "$PAUSA"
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
  MOTOR="$(motor_vigente)" || break
  command -v "$MOTOR" >/dev/null || {
    python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL: falta el comando $MOTOR en esta PC. Instalalo o cambiá el motor (autonomia.py poner motores …)."
    echo "Falta el comando $MOTOR." >&2; exit 1
  }
  MOTOR_MODELO="$(python3 scripts/agentes/autonomia.py motor "$CARRIL" modelo)"
  MOTOR_ESFUERZO="$(python3 scripts/agentes/autonomia.py motor "$CARRIL" esfuerzo)"
  echo "$MOTOR" >"$CTRL_DIR/$CARRIL.motor"
  unidad="$(python3 scripts/agentes/cola.py tomar "$CARRIL" "$LIMITE")"
  case "$unidad" in
    ESPERAR*|FIN*) echo "$(date '+%F %T') Cola: $unidad. El carril $CARRIL se detiene (paralelo.sh lo relanza cuando haga falta)."; break ;;
  esac

  if ! motivo="$("preparar_$MOTOR" 2>&1)"; then
    python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL [$MOTOR]: no arranca. $motivo"
    echo "$(date '+%F %T') $motivo"; exit 1
  fi

  PROMPT="Seguí el flujo .agents/flujos/autonomo.md (modo autónomo). Sos el carril «${CARRIL}» y trabajás en el worktree $(pwd). \
TU UNIDAD DE TRABAJO (te la asignó la cola; no elijas otra): ${unidad}. Límite de la corrida: ${LIMITE}. \
Control compartido: ${CONTROL} (fuera del repositorio; se escribe solo con scripts/agentes/cola.py nota). \
Autonomía vigente: $(python3 scripts/agentes/autonomia.py reglas). Tag de etapa según el control: $(campo 'Tag de etapa'). \
Hacé UNA sola unidad de trabajo y terminá la respuesta; no uses ScheduleWakeup ni AskUserQuestion. \
Antes de terminar dejá ESTADO.md al día para que la próxima sesión retome sin tu memoria."

  [ -z "$(git status --porcelain)" ] || PROMPT+=" Hay cambios sin commitear en el worktree: son de esta unidad, de una \
sesión anterior que se cortó (por ejemplo, sin cupo). Revisalos y seguí desde ahí; no los descartes."
  PROMPT+=" Corrés con el motor «$MOTOR»: anotalo en la bitácora. Antes de integrar son obligatorios guardarrailes.py, los \
revisores de F4 y el veredicto del Dueño delegado, con cualquier motor."
  [ "$MOTOR" = claude ] || PROMPT+=" No sos Claude Code: leé AGENTS.md; los subagentes están en .agents/agents y donde el flujo \
pide model fable u opus usá tu nivel más alto. Si al terminar F2 la tarea es de riesgo alto (.agents/ORQUESTADOR.md §6), no la \
implementes: seguí la sección «Motor que no es Claude» de .agents/flujos/autonomo.md."

  antes="$(huella)"
  log="$LOGS/$(date '+%Y%m%d-%H%M%S')-$CARRIL-$MOTOR-iter-$i.log"
  echo "$(date '+%F %T') Iteración $i [$MOTOR]: $unidad (límite $LIMITE) → $log"

  # Temporales propios de la iteración: los borra este script al terminar (el agente no puede: rm -rf está frenado).
  tmp="$TMP_BASE/$CARRIL/$(date '+%Y%m%d-%H%M%S')-iter-$i"
  mkdir -p "$tmp"

  inicio=$SECONDS
  POS_FRENO_MARCA="$tmp/freno" TMPDIR="$tmp" GOTMPDIR="$tmp" "correr_$MOTOR" "$PROMPT" >"$log" 2>&1 </dev/null
  rc=$?
  echo "$(date '+%F %T') Iteración $i [$MOTOR]: $(( (SECONDS - inicio) / 60 )) min, salida $rc."
  freno_corrio=1; { [ "$MOTOR" = agy ] && [ ! -e "$tmp/freno" ]; } && freno_corrio=0
  rm -rf "$tmp"
  git worktree prune 2>/dev/null || true   # copias de mutación hechas con «git worktree add» dentro de $tmp

  # agy actualizado podría ignorar los hooks: si hubo cambios y el freno no corrió ni una vez, se para.
  if [ $freno_corrio = 0 ] && [ "$(huella)" != "$antes" ]; then
    python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL [$MOTOR]: trabajó en $unidad sin que corrieran los frenos. Lo paré: revisá esos cambios antes de seguir. Log: $RAIZ/$log."
    echo "Los frenos no corrieron. Termino."; exit 1
  fi

  cupo="$("cupo_$MOTOR" "$log" "$rc")"
  if [ -n "$cupo" ]; then
    echo "$(date '+%F %T') [$MOTOR] sin cupo: espero $((cupo / 60)) min (hasta $(date -d "+$cupo sec" '+%d/%m %H:%M')) y sigo con $unidad."
    echo $(( $(date +%s) + cupo )) >"$CTRL_DIR/$CARRIL.cupo"
    dormir "$cupo"; sigue=$?
    rm -f "$CTRL_DIR/$CARRIL.cupo"
    [ $sigue = 0 ] || { echo "$(date '+%F %T') Estado: $(campo Estado). Termino."; break; }
    continue   # no cuenta como error ni como iteración sin avance
  fi

  if [ $rc -ne 0 ]; then
    errores=$((errores + 1))
    echo "$(date '+%F %T') La sesión terminó con error ($rc). Últimas líneas:"
    tail -n 5 "$log"
    if [ $errores -ge $MAX_ERRORES ]; then
      python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL [$MOTOR]: $MAX_ERRORES errores seguidos en $unidad. Mirá $RAIZ/$log."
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
      python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL [$MOTOR]: dos iteraciones sin avance en $unidad. Mirá $RAIZ/$log."
      echo "Sin avance. Termino: revisá el último log."
      break
    fi
  else
    sin_avance=0
  fi
done

echo "Fin del carril $CARRIL. Ver: make autonomo-estado"
