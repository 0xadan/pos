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
ESPERA_ERROR=1200        # 20 min ante un error (por ejemplo, cupo de uso agotado)
MAX_ERRORES=9            # ~3 h seguidas de errores → termina
MAX_SIN_AVANCE=2         # iteraciones seguidas sin ningún cambio → termina

mkdir -p "$LOGS"
command -v claude >/dev/null || { echo "Falta el comando claude." >&2; exit 1; }

campo() { { grep -m1 -E "^\| *$1 *\|" "$CONTROL" 2>/dev/null || true; } | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
huella() { { git rev-parse HEAD; git status --porcelain; git diff; git for-each-ref refs/heads; } | md5sum | cut -d' ' -f1; }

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

  inicio=$SECONDS
  claude -p --permission-mode bypassPermissions "$PROMPT" >"$log" 2>&1
  rc=$?
  echo "$(date '+%F %T') Iteración $i: $(( (SECONDS - inicio) / 60 )) min."

  if [ $rc -ne 0 ]; then
    errores=$((errores + 1))
    echo "$(date '+%F %T') La sesión terminó con error ($rc). Últimas líneas:"
    tail -n 5 "$log"
    if [ $errores -ge $MAX_ERRORES ]; then
      echo "Demasiados errores seguidos. Termino."
      break
    fi
    echo "Espero $((ESPERA_ERROR / 60)) min y reintento."
    sleep "$ESPERA_ERROR"
    continue
  fi
  errores=0

  if [ "$(huella)" = "$antes" ]; then
    sin_avance=$((sin_avance + 1))
    echo "$(date '+%F %T') La iteración no cambió nada ($sin_avance/$MAX_SIN_AVANCE)."
    if [ $sin_avance -ge $MAX_SIN_AVANCE ]; then
      python3 scripts/agentes/cola.py nota "Para el Dueño" "Carril $CARRIL: dos iteraciones sin avance en $unidad. Mirá $RAIZ/$log."
      echo "Sin avance. Termino: revisá el último log."
      break
    fi
  else
    sin_avance=0
  fi
done

echo "Fin del carril $CARRIL. Ver: make autonomo-estado"
