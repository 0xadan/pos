#!/usr/bin/env bash
# Modo autónomo EN PARALELO, hasta donde digas (como autonomo.sh <límite>, pero con varios carriles).
#
#   scripts/agentes/paralelo.sh <límite> [--carriles N] [--tag-dueno] [--fondo]
#     <límite>       ID (T-PC5-03) o etapa entera (PC-4 = todas sus tareas y su cierre)
#     --carriles N   trabajadores a la vez (por defecto 3; más que eso solo alarga la cola de la e2e)
#     --tag-dueno    el tag etapa-… lo ponés vos: al cerrar una etapa la corrida espera tu tag
#                    (sin esto, lo pone el Dueño delegado, como en PC-2 y PC-3)
#     --fondo        corre en segundo plano; log en .dev-data/autonomo/paralelo.log
#
#   scripts/agentes/carril.sh estado    cómo va (tareas en curso, zonas, preguntas para vos)
#   scripts/agentes/carril.sh parar     frenar todo (termina la fase en curso)
#   Decisiones tuyas para la corrida: agregalas en «Decisiones del Dueño» del control
#   (<repo>/.git/pos-carriles/CONTROL.md) o en docs/tareas/AUTONOMO.md.
#
# Cómo trabaja: cada carril es un worktree (../pos-c1, ../pos-c2…) con autonomo.sh en «modo carril».
# Antes de cada iteración el carril le pide trabajo a la cola (scripts/agentes/cola.py), que respeta
# el orden del plan, las dependencias, la regla de oro y que cada tarea o cierre lo haga uno solo.
# Este script vigila: relanza carriles que se detuvieron esperando cuando algo cambia, suelta las
# zonas de tareas que ya quedaron tildadas en main y termina cuando la cola dice FIN.
set -euo pipefail

RAIZ="$(git rev-parse --show-toplevel)"
cd "$RAIZ"
S="$RAIZ/scripts/agentes"
COMUN="$(git rev-parse --path-format=absolute --git-common-dir)"
CTRL="$COMUN/pos-carriles"
CONTROL="$CTRL/CONTROL.md"
VIGILAR="${POS_VIGILAR:-300}"
RELANZAR_MAX=3600

LIMITE="" ; N=3 ; TAG="Dueño delegado" ; FONDO=0
while [ $# -gt 0 ]; do
  case "$1" in
    --carriles) N="${2:?}"; shift ;;
    --tag-dueno) TAG="Dueño" ;;
    --fondo) FONDO=1 ;;
    -*) echo "Opción desconocida: $1" >&2; exit 2 ;;
    *) LIMITE="${1^^}" ;;
  esac
  shift
done
[ -n "$LIMITE" ] || { sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'; exit 2; }
[[ "$N" =~ ^[1-6]$ ]] || { echo "--carriles entre 1 y 6." >&2; exit 2; }
python3 "$S/cola.py" global "$LIMITE" >/dev/null   # valida el límite

if [ $FONDO = 1 ]; then
  mkdir -p .dev-data/autonomo
  args=("$LIMITE" --carriles "$N"); [ "$TAG" = "Dueño" ] && args+=(--tag-dueno)
  nohup "$0" "${args[@]}" >>.dev-data/autonomo/paralelo.log 2>&1 </dev/null &
  echo "Corrida en segundo plano (pid $!) hasta $LIMITE con $N carriles. Log: $RAIZ/.dev-data/autonomo/paralelo.log"
  echo "Ver cómo va: scripts/agentes/carril.sh estado · Frenar: scripts/agentes/carril.sh parar"
  exit 0
fi
if [ -z "${POS_PARALELO_INHIBIDO:-}" ] && command -v systemd-inhibit >/dev/null; then
  export POS_PARALELO_INHIBIDO=1
  exec systemd-inhibit --what=idle:sleep:handle-lid-switch --who="POS en paralelo" --why="Tareas del POS en curso" "$0" "$LIMITE" --carriles "$N" $([ "$TAG" = "Dueño" ] && echo --tag-dueno)
fi

mkdir -p "$CTRL" "$COMUN/pos-candados"
exec 8>>"$COMUN/pos-candados/paralelo.lock"
flock -n 8 || { echo "Ya hay una corrida en paralelo." >&2; exit 1; }
command -v claude >/dev/null || { echo "Falta el comando claude." >&2; exit 1; }

log() { echo "$(date '+%F %T') $*"; }
campo() { { grep -m1 -E "^\| *$2 *\|" "$1" 2>/dev/null || true; } | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
poner() { sed -i -E "s/^(\| *$1 *\|).*/\1 $2 |/" "$CONTROL"; }
corriendo() { local pid; pid="$(cat "$CTRL/$1.pid" 2>/dev/null || true)"; [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; }
senal() { { git rev-parse main; python3 "$S/reservar.py" listar --json; } | md5sum | cut -d' ' -f1; }

if [ ! -f "$CONTROL" ]; then
  cat >"$CONTROL" <<EOT
# Corrida en paralelo — control

Lo leen los carriles en cada iteración (\`.agents/flujos/autonomo.md\`, «Modo carril») y \`scripts/agentes/paralelo.sh\`.
Lo podés editar: \`Estado\` en \`PARAR\` frena todo; en «Decisiones del Dueño» van órdenes tuyas para esta corrida.

| Campo | Valor |
| :--- | :--- |
| Estado | ACTIVO |
| Límite | $LIMITE |
| Carriles | $N |
| Tag de etapa | $TAG |

## Decisiones del Dueño
- Valen también las de \`docs/tareas/AUTONOMO.md\` → «Decisiones del Dueño real»; si chocan, mandan las de acá.
- Todo lo visible en estilo Mostrador (skill \`diseno-mostrador\`). Las inconsistencias de \`docs/diseno/GUIA-MOSTRADOR.md\` §8 las resuelve el Dueño delegado con la opción que use la mayoría de los artboards, y las anota en «Para el Dueño».
- Pasos [Persona] y servicios reales: se deja todo preparado y la tarea queda «cerrada salvo [Persona]», sin tildar. Cambios al documento maestro: solo propuestas.

## Para el Dueño

## Bitácora
EOT
else
  poner Estado ACTIVO; poner Límite "$LIMITE"; poner Carriles "$N"; poner "Tag de etapa" "$TAG"
fi

carriles=(); for i in $(seq 1 "$N"); do carriles+=("c$i"); done
for c in "${carriles[@]}"; do "$S/carril.sh" crear "$c"; done
log "Corrida hasta $LIMITE con ${#carriles[@]} carriles (tag de etapa: $TAG)."

lanzar() {
  local c="$1" ahora antes cuando
  corriendo "$c" && return 0
  ahora="$(senal)"; antes="$(cat "$CTRL/$c.senal" 2>/dev/null || true)"
  cuando="$(stat -c %Y "$CTRL/$c.senal" 2>/dev/null || echo 0)"
  if [ -n "$antes" ] && [ "$antes" = "$ahora" ] && [ $(( $(date +%s) - cuando )) -lt $RELANZAR_MAX ]; then
    return 0   # se detuvo esperando y nada cambió todavía
  fi
  echo "$ahora" >"$CTRL/$c.senal"
  "$S/carril.sh" lanzar "$c"
  log "Carril $c en marcha."
}

while :; do
  # Zonas de tareas que ya están tildadas en main (por ejemplo, una que hiciste en otra sesión).
  python3 "$S/reservar.py" listar --json | python3 -c 'import json,sys; print("\n".join(sorted({v["tarea"] for v in json.load(sys.stdin)["zonas"].values()})))' |
  while read -r id; do
    [ -n "$id" ] && git show main:docs/PLAN_IMPLEMENTACION.md | grep -qE "^- \[x\] \*\*$id " &&
      python3 "$S/reservar.py" liberar "$id" >/dev/null && log "$id tildada en main: libero sus zonas." || true
  done

  estado="$(campo "$CONTROL" Estado)"
  vivos=0; for c in "${carriles[@]}"; do corriendo "$c" && vivos=$((vivos + 1)); done

  if [ "$estado" != "ACTIVO" ]; then
    [ $vivos -eq 0 ] && { log "Estado $estado: termino."; exit 0; }
  else
    global="$(python3 "$S/cola.py" global "$LIMITE")"
    if [[ "$global" == FIN* ]] && [ $vivos -eq 0 ]; then
      poner Estado TERMINADO
      python3 "$S/cola.py" nota "Bitácora" "Corrida terminada: ${global#FIN }."
      log "Terminado: ${global#FIN }."
      "$S/carril.sh" estado
      exit 0
    fi
    for c in "${carriles[@]}"; do lanzar "$c"; done
  fi
  sleep "$VIGILAR"
done
