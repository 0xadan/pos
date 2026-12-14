#!/usr/bin/env bash
# Modo autónomo con una sesión NUEVA de Claude Code por iteración (flujo .agents/flujos/autonomo.md).
# Cada tarea arranca con el contexto limpio: no arrastra lo anterior, gasta menos tokens y un corte
# solo afecta a una iteración. El estado vive en docs/tareas/AUTONOMO.md y en cada ESTADO.md.
#
# Uso:   scripts/agentes/autonomo.sh <ID límite> [máximo de iteraciones, por defecto 40] [etiqueta]
# Parar: poner `| Estado | PARAR |` en docs/tareas/AUTONOMO.md (o Ctrl+C).
# En paralelo: no se llama directo, lo lanza scripts/agentes/paralelo.sh (vía carril.sh lanzar) con
# POS_CARRIL=<carril> y POS_CONTROL=<control compartido>. Antes de cada iteración pide su unidad de
# trabajo a scripts/agentes/cola.py; si la cola dice ESPERAR o FIN, sale sin abrir una sesión.
# Logs:  .dev-data/autonomo/ (fuera del repositorio).
set -u

RAIZ="$(git rev-parse --show-toplevel)"
cd "$RAIZ"

LIMITE="${1:?Uso: scripts/agentes/autonomo.sh <ID límite, ej. T-PC3-05> [máx iteraciones]}"
MAX="${2:-40}"
CONTROL="${POS_CONTROL:-docs/tareas/AUTONOMO.md}"
CARRIL="${POS_CARRIL:-}"
LOGS=".dev-data/autonomo"
ESPERA_ERROR=1200        # 20 min ante un error (por ejemplo, cupo de uso agotado)
MAX_ERRORES=9            # ~3 h seguidas de errores → termina
MAX_SIN_AVANCE=2         # iteraciones seguidas sin ningún cambio → termina

mkdir -p "$LOGS"
command -v claude >/dev/null || { echo "Falta el comando claude." >&2; exit 1; }

# Evita que la PC se suspenda mientras corre (si systemd-inhibit existe).
if [ -z "${POS_AUTONOMO_INHIBIDO:-}" ] && command -v systemd-inhibit >/dev/null; then
  export POS_AUTONOMO_INHIBIDO=1
  exec systemd-inhibit --what=idle:sleep:handle-lid-switch --who="POS autónomo" \
    --why="Tareas del POS en curso" "$0" "$@"
fi

estado() { grep -m1 -E '^\| *Estado *\|' "$CONTROL" | awk -F'|' '{gsub(/ /, "", $3); print $3}'; }
huella() { { git rev-parse HEAD; git status --porcelain; git diff; } | md5sum | cut -d' ' -f1; }

PROMPT="Seguí el flujo .agents/flujos/autonomo.md (modo autónomo). Donde dice {{ARGUMENTOS}}, el límite es ${LIMITE}. \
Te lanzó scripts/agentes/autonomo.sh: hacé UNA sola iteración (una unidad de trabajo) y terminá la respuesta; \
no uses ScheduleWakeup ni AskUserQuestion. Antes de terminar, dejá ESTADO.md y ${CONTROL} al día para que la próxima sesión retome sin tu memoria."
if [ -n "$CARRIL" ]; then
  PROMPT="${PROMPT} MODO CARRIL: sos el carril «${CARRIL}» y trabajás en el worktree $(pwd), en paralelo con otros carriles. \
Tu control es ${CONTROL} (fuera del repositorio; reemplaza a docs/tareas/AUTONOMO.md en todo el flujo). Seguí la sección \
«Modo carril» de .agents/flujos/autonomo.md: nunca git switch main, integrás con scripts/agentes/carril.sh integrar y \
escribís en el control solo con scripts/agentes/cola.py nota."
fi
errores=0
sin_avance=0
for i in $(seq 1 "$MAX"); do
  e="$(estado)"
  if [ "$e" != "ACTIVO" ]; then
    echo "$(date '+%F %T') Estado: ${e:-desconocido}. Termino."
    break
  fi

  prompt_it="$PROMPT"
  if [ -n "$CARRIL" ]; then
    unidad="$(python3 scripts/agentes/cola.py tomar "$CARRIL" "$LIMITE")"
    case "$unidad" in
      ESPERAR*|FIN*) echo "$(date '+%F %T') Cola: $unidad. El carril $CARRIL se detiene (paralelo.sh lo relanza cuando haga falta)."; break ;;
    esac
    prompt_it="$PROMPT TU UNIDAD DE TRABAJO EN ESTA ITERACIÓN (te la asignó la cola): $unidad."
  fi

  antes="$(huella)"
  log="$LOGS/$(date '+%Y%m%d-%H%M%S')-iter-$i.log"
  echo "$(date '+%F %T') Iteración $i (límite $LIMITE) → $log"

  inicio=$SECONDS
  claude -p --permission-mode bypassPermissions "$prompt_it" >"$log" 2>&1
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
      echo "Sin avance. Termino: revisá $CONTROL y el último log."
      break
    fi
  else
    sin_avance=0
  fi
done

echo "Fin. Resumen en $CONTROL"
