#!/usr/bin/env bash
# Modo autónomo: la única forma de trabajar el plan sin el Dueño. Uno o varios carriles a la vez.
#
#   scripts/agentes/paralelo.sh [<límite>] [--carriles N] [--motores M] [--tag-dueno] [--fondo]   (= make autonomo)
#     Sin argumentos usa .agents/config/autonomia.json (nivel, límite, modo, carriles, hora de corte):
#     se cambia con /pos:autonomia o `python3 scripts/agentes/autonomia.py poner …`, también con la
#     corrida andando (vale desde la próxima vuelta; los carriles, desde el próximo lanzamiento).
#     <límite>       ID (T-PC5-03) o etapa entera (PC-4 = todas sus tareas y su cierre); pisa al archivo
#     --carriles N   trabajadores a la vez (1 a 4; 1 = en serie)
#     --motores M    agente CLI de cada carril, solo en esta corrida: claude,agy,agy (uno solo = todos)
#     --tag-dueno    el tag de etapa lo ponés vos aunque el nivel sea 4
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

au() { python3 "$S/autonomia.py" valor "$1"; }
regla() { python3 "$S/autonomia.py" reglas | python3 -c "import json,sys; print(json.load(sys.stdin)['$1'])"; }
LIMITE="" ; LIMITE_FIJO=0 ; N="$(au carriles)" ; TAG="" ; FONDO=0
while [ $# -gt 0 ]; do
  case "$1" in
    --carriles) N="${2:?}"; shift ;;
    --motores) export POS_MOTORES="${2:?}"; shift ;;
    --tag-dueno) TAG="Dueño" ;;
    --fondo) FONDO=1 ;;
    -*) echo "Opción desconocida: $1" >&2; exit 2 ;;
    *) LIMITE="${1^^}"; LIMITE_FIJO=1 ;;
  esac
  shift
done
[ "$(regla corrida)" = "True" ] || { echo "Autonomía en nivel 1 (Con vos): no hay corrida sin vos. Subí el nivel con /pos:autonomia o trabajá con /pos:tarea." >&2; exit 2; }
[ -n "$LIMITE" ] || LIMITE="$(au limite)"
[ -n "$TAG" ] || { [ "$(regla tag_etapa)" = "delegado" ] && TAG="Dueño delegado" || TAG="Dueño"; }
[[ "$N" =~ ^[1-4]$ ]] || { echo "--carriles entre 1 y 4." >&2; exit 2; }
export POS_CARRILES="$N"
MOTORES="$(python3 "$S/autonomia.py" motores)"     # valida los motores
python3 "$S/cola.py" global "$LIMITE" >/dev/null   # valida el límite

if [ $FONDO = 1 ]; then
  mkdir -p .dev-data/autonomo
  args=(--carriles "$N"); [ $LIMITE_FIJO = 1 ] && args+=("$LIMITE"); [ "$TAG" = "Dueño" ] && args+=(--tag-dueno)
  nohup "$0" "${args[@]}" >>.dev-data/autonomo/paralelo.log 2>&1 </dev/null &
  echo "Corrida en segundo plano (pid $!) hasta $LIMITE con $N carriles ($MOTORES). Log: $RAIZ/.dev-data/autonomo/paralelo.log"
  echo "Ver cómo va: make autonomo-estado · Frenar: make autonomo-parar"
  exit 0
fi
if [ -z "${POS_PARALELO_INHIBIDO:-}" ] && command -v systemd-inhibit >/dev/null; then
  export POS_PARALELO_INHIBIDO=1
  exec systemd-inhibit --what=idle:sleep:handle-lid-switch --who="POS en paralelo" --why="Tareas del POS en curso" "$0" --carriles "$N" $([ $LIMITE_FIJO = 1 ] && echo "$LIMITE") $([ "$TAG" = "Dueño" ] && echo --tag-dueno)
fi

mkdir -p "$CTRL" "$COMUN/pos-candados"
exec 8>>"$COMUN/pos-candados/paralelo.lock"
flock -n 8 || { echo "Ya hay una corrida en paralelo." >&2; exit 1; }
for m in ${MOTORES//,/ }; do command -v "$m" >/dev/null || { echo "Falta el comando $m (motores: $MOTORES)." >&2; exit 1; }; done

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

El nivel de autonomía y el modo (backend, completo, frontend) se leen en cada iteración de \`.agents/config/autonomia.json\`.

## Decisiones del Dueño
- Valen también las de \`docs/tareas/AUTONOMO.md\` → «Decisiones del Dueño»; si chocan, mandan las de acá.

## Para el Dueño

## Bitácora
EOT
else
  poner Estado ACTIVO; poner Límite "$LIMITE"; poner Carriles "$N"; poner "Tag de etapa" "$TAG"
fi

# Temporales de iteraciones viejas (autonomo.sh borra los suyos; quedan los de una corrida cortada).
find "${POS_TMP_BASE:-$HOME/.cache/pos-tmp}" -mindepth 2 -maxdepth 2 -mtime +2 -exec rm -rf {} + 2>/dev/null || true
# Restos de agentes en rutas fijas de /tmp (de antes del freno de proteger_bash.py): solo nombres conocidos,
# tuyos y de más de 2 días.
find /tmp -mindepth 1 -maxdepth 1 -user "$(id -u)" -mtime +1 \
  \( -name 'mut*' -o -name 'audit*' -o -name 'cajero-*' -o -name 'maketest*' -o -name 'makelint*' \
     -o -name 'e2e-*' -o -name 'race-*' -o -name 't-pc*' -o -name 'v-pc*' -o -name 'pc[0-9]*' \) \
  -exec rm -rf {} + 2>/dev/null || true
git worktree prune 2>/dev/null || true

# Los carriles con claude usan la copia instalada del plugin, no la del repo. Si no se puede actualizar, la corrida sigue
# (settings.json frena lo destructivo igual), pero queda anotado.
[[ ",$MOTORES," != *,claude,* ]] || "$S/plugin-al-dia.sh" || python3 "$S/cola.py" nota "Para el Dueño" "El plugin pos instalado no es el del repo y no pude actualizarlo: corré scripts/agentes/plugin-al-dia.sh."

carriles=(); for i in $(seq 1 "$N"); do carriles+=("c$i"); done
for c in "${carriles[@]}"; do "$S/carril.sh" crear "$c"; done
log "Corrida hasta $LIMITE con ${#carriles[@]} carriles (tag de etapa: $TAG). $(python3 "$S/autonomia.py" breve)"

# Hora de corte (autonomia.json): la próxima vez que el reloj marque esa hora, PARAR.
corte_txt="" ; corte_seg=0
corte() {
  local h; h="$(au hora_corte)"
  if [ "$h" != "$corte_txt" ]; then
    corte_txt="$h"; corte_seg=0
    if [ -n "$h" ]; then
      corte_seg="$(date -d "today $h" +%s)"
      [ "$corte_seg" -le "$(date +%s)" ] && corte_seg="$(date -d "tomorrow $h" +%s)"
      log "Hora de corte: $h."
    fi
  fi
  [ "$corte_seg" -gt 0 ] && [ "$(date +%s)" -ge "$corte_seg" ]
}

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

# Sin notificaciones de escritorio (decisión del Dueño, 2026-12-15): todo se consulta con make autonomo-estado.
while :; do
  # Zonas de tareas que ya están tildadas en main (por ejemplo, una que hiciste en otra sesión).
  python3 "$S/reservar.py" listar --json | python3 -c 'import json,sys; print("\n".join(sorted({v["tarea"] for v in json.load(sys.stdin)["zonas"].values()})))' |
  while read -r id; do
    [ -n "$id" ] && git show main:docs/PLAN_IMPLEMENTACION.md | grep -qE "^- \[x\] \*\*$id " &&
      python3 "$S/reservar.py" liberar "$id" >/dev/null && log "$id tildada en main: libero sus zonas." || true
  done

  # La autonomía se puede cambiar con la corrida andando.
  if [ $LIMITE_FIJO = 0 ] && [ "$(au limite)" != "$LIMITE" ]; then
    LIMITE="$(au limite)"; poner Límite "$LIMITE"; log "Límite nuevo: $LIMITE."
  fi
  estado="$(campo "$CONTROL" Estado)"
  if [ "$estado" = "ACTIVO" ] && { corte || [ "$(regla corrida)" != "True" ]; }; then
    poner Estado PARAR; estado=PARAR
    python3 "$S/cola.py" nota "Bitácora" "PARAR: hora de corte o autonomía en nivel 1."
    log "PARAR: hora de corte o autonomía en nivel 1. Cada carril termina su fase."
  fi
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
