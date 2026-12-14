#!/usr/bin/env bash
# Carriles: varias tareas del plan a la vez, cada una en su worktree, con el modo autónomo.
# Protocolo: .agents/ORQUESTADOR.md §11 y .agents/flujos/autonomo.md («Modo carril»).
#
#   scripts/agentes/carril.sh crear <nombre> <ID> [<ID>…]   worktree ../pos-<nombre> + control con esas tareas
#   scripts/agentes/carril.sh lanzar <nombre> [máx iter]    autónomo en segundo plano dentro del carril
#   scripts/agentes/carril.sh estado                        carriles, tarea en curso, zonas y números reservados
#   scripts/agentes/carril.sh parar <nombre>                termina el carril al empezar la próxima iteración
#   scripts/agentes/carril.sh integrar <rama> "<mensaje>"   (lo usa el agente) merge --no-ff a main con candado
#   scripts/agentes/carril.sh borrar <nombre>               quita el worktree (si está limpio) y su control
#
# El control de cada carril vive fuera del repositorio, en <git común>/pos-carriles/<nombre>.md:
# así dos carriles nunca chocan al mergear. Lo que el Dueño tiene que ver queda además en el
# ESTADO.md de cada tarea (versionado) y en la bitácora de docs/tareas/AUTONOMO.md.
set -euo pipefail

RAIZ="$(git rev-parse --show-toplevel)"
COMUN="$(git rev-parse --path-format=absolute --git-common-dir)"
CTRL_DIR="$COMUN/pos-carriles"
mkdir -p "$CTRL_DIR"
PRINCIPAL="$(git worktree list --porcelain | sed -n '1s/^worktree //p')"
SCRIPTS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

uso() { sed -n '2,10p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 2; }
control() { echo "$CTRL_DIR/$1.md"; }
campo() { grep -m1 -E "^\| *$2 *\|" "$1" 2>/dev/null | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
validar_nombre() { [[ "$1" =~ ^[a-z0-9][a-z0-9-]{0,30}$ ]] || { echo "Nombre de carril inválido: $1 (minúsculas, números y guiones)." >&2; exit 2; }; }
ruta_carril() { campo "$(control "$1")" Worktree; }
corriendo() { local pid; pid="$(cat "$CTRL_DIR/$1.pid" 2>/dev/null || true)"; [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; }

cmd_crear() {
  local nombre="${1:?Falta el nombre}"; shift
  validar_nombre "$nombre"
  [ $# -gt 0 ] || { echo "Falta al menos una tarea (ej. T-PC4-07)." >&2; exit 2; }
  local ctl; ctl="$(control "$nombre")"
  [ -e "$ctl" ] && { echo "El carril $nombre ya existe ($ctl)." >&2; exit 1; }
  local ruta; ruta="$(dirname "$PRINCIPAL")/pos-$nombre"
  local tareas=() t
  for t in "$@"; do
    t="${t^^}"
    grep -qE "^- \[[ x]\] \*\*$t " "$PRINCIPAL/docs/PLAN_IMPLEMENTACION.md" || { echo "No existe $t en el plan." >&2; exit 1; }
    tareas+=("$t")
  done
  git worktree add --detach "$ruta" main
  echo "Instalando dependencias del frontend en $ruta (pnpm usa el almacén compartido)…"
  make -C "$ruta" --no-print-directory frontend-deps >/dev/null
  local lista; lista="$(IFS=,; echo "${tareas[*]}" | sed 's/,/, /g')"
  cat >"$ctl" <<EOF
# Carril $nombre — control del modo autónomo

Lo lee \`.agents/flujos/autonomo.md\` («Modo carril») en cada iteración. Lo edita el Dueño o \`carril.sh\`.

| Campo | Valor |
| :--- | :--- |
| Estado | ACTIVO |
| Límite | ${tareas[-1]} |
| Tareas | $lista |
| Worktree | $ruta |

- **Tareas:** solo estas, en este orden. El carril no toma otras del plan.
- **Estado:** \`ACTIVO\` sigue; \`PARAR\` termina al empezar la próxima iteración; el loop pone \`TERMINADO\`.

## Para el Dueño

## Bloqueadas
| Tarea | Motivo | Rama |
| :--- | :--- | :--- |

## Bitácora
| Fecha | Tarea | Resultado | Commit | Tiempo |
| :--- | :--- | :--- | :--- | :--- |
EOF
  echo "Carril $nombre listo: $ruta · tareas $lista"
  echo "Lanzalo con: scripts/agentes/carril.sh lanzar $nombre"
}

cmd_lanzar() {
  local nombre="${1:?Falta el nombre}" max="${2:-40}"
  local ctl; ctl="$(control "$nombre")"
  [ -f "$ctl" ] || { echo "No existe el carril $nombre." >&2; exit 1; }
  local ruta; ruta="$(ruta_carril "$nombre")"
  [ -d "$ruta" ] || { echo "No encuentro el worktree $ruta." >&2; exit 1; }
  if corriendo "$nombre"; then
    echo "El carril $nombre ya está corriendo." >&2; exit 1
  fi
  sed -i -E "s/^(\| *Estado *\|).*/\1 ACTIVO |/" "$ctl"
  mkdir -p "$ruta/.dev-data/autonomo"
  local log; log="$ruta/.dev-data/autonomo/carril-$nombre.log"
  local limite; limite="$(campo "$ctl" Límite)"
  cd "$ruta"
  POS_CARRIL="$nombre" POS_CONTROL="$ctl" \
    nohup "$ruta/scripts/agentes/autonomo.sh" "$limite" "$max" "carril-$nombre" >>"$log" 2>&1 </dev/null &
  echo $! >"$CTRL_DIR/$nombre.pid"
  echo "Carril $nombre lanzado en segundo plano. Log: $log"
}

cmd_estado() {
  local ctl n ruta rama hay=0
  for ctl in "$CTRL_DIR"/*.md; do
    [ -e "$ctl" ] || continue
    hay=1
    n="$(basename "$ctl" .md)"
    ruta="$(campo "$ctl" Worktree)"
    rama="$(git -C "$ruta" symbolic-ref --short -q HEAD 2>/dev/null || echo 'sin tarea (main)')"
    local corre="detenido"
    corriendo "$n" && corre="corriendo"
    printf '• %-12s %-10s %-10s rama: %-22s tareas: %s\n' "$n" "$(campo "$ctl" Estado)" "$corre" "$rama" "$(campo "$ctl" Tareas)"
    awk '/^## Para el Dueño/{f=1;next} /^## /{f=0} f && NF' "$ctl" | sed 's/^/    /'
    awk '/^## Bloqueadas/{f=1;next} /^## /{f=0} f && /^\| T-/' "$ctl" | sed 's/^/    bloqueada: /'
  done
  [ $hay = 1 ] || echo "No hay carriles. Crealos con: scripts/agentes/carril.sh crear <nombre> <ID>…"
  python3 "$SCRIPTS/reservar.py" listar
  local q
  for q in "$COMUN"/pos-candados/*.quien; do [ -e "$q" ] && echo "Último en usar $(basename "$q" .lock.quien): $(cat "$q")"; done
  return 0
}

cmd_parar() {
  local ctl; ctl="$(control "${1:?Falta el nombre}")"
  [ -f "$ctl" ] || { echo "No existe el carril $1." >&2; exit 1; }
  sed -i -E "s/^(\| *Estado *\|).*/\1 PARAR |/" "$ctl"
  echo "Carril $1: PARAR. Termina la fase en curso y no arranca otra iteración."
}

# Integra <rama> (checkout en ESTE worktree) en main, de a un carril por vez:
# 1) trae main a la rama; si main se movió, corre make test acá antes de integrar;
# 2) merge --no-ff en el worktree principal (git nunca pisa cambios sin commitear: si chocan, falla sin tocar nada);
# 3) deja este worktree en main (detached), borra la rama y libera las reservas de la tarea.
# Salidas: 0 ok · 4 conflicto con main · 5 make test rojo tras traer main · 6 el principal no puede mergear.
cmd_integrar() {
  local rama="${1:?Falta la rama}" mensaje="${2:?Falta el mensaje del merge}"
  [ "$(git symbolic-ref --short -q HEAD)" = "$rama" ] || { echo "Este worktree no está en $rama." >&2; exit 2; }
  [ -z "$(git status --porcelain)" ] || { echo "Hay cambios sin commitear en $rama." >&2; exit 2; }
  [ "$(git -C "$PRINCIPAL" symbolic-ref --short -q HEAD)" = "main" ] || { echo "El worktree principal ($PRINCIPAL) no está en main." >&2; exit 6; }
  local id; id="$(grep -oE 'T-(PC[1-6]|AND[1-3]|DIS)-[0-9]{2}' <<<"$rama" | head -1 || true)"
  POS_RAMA="$rama" POS_MSJ="$mensaje" POS_PRINCIPAL="$PRINCIPAL" \
    bash "$SCRIPTS/candado.sh" main bash -euo pipefail -c '
      if ! git merge-base --is-ancestor main HEAD; then
        echo "main avanzó: lo traigo a $POS_RAMA y corro make test antes de integrar."
        git merge --no-edit main || { git merge --abort; echo "Conflicto con main." >&2; exit 4; }
        make --no-print-directory test >/dev/null 2>&1 || { echo "make test en rojo con main adentro (quedó el merge en $POS_RAMA para corregir)." >&2; exit 5; }
      fi
      git -C "$POS_PRINCIPAL" merge --no-ff "$POS_RAMA" -m "$POS_MSJ" || { git -C "$POS_PRINCIPAL" merge --abort 2>/dev/null || true; echo "El worktree principal no pudo mergear (cambios sin commitear que chocan)." >&2; exit 6; }
    '
  git switch --detach main
  git branch -d "$rama"
  [ -n "$id" ] && python3 "$SCRIPTS/reservar.py" liberar "$id" >/dev/null
  echo "Integrada $rama en main."
}

cmd_borrar() {
  local nombre="${1:?Falta el nombre}"
  local ctl; ctl="$(control "$nombre")"
  local ruta; ruta="$(ruta_carril "$nombre")"
  corriendo "$nombre" && { echo "El carril $nombre está corriendo: paralo primero." >&2; exit 1; }
  [ -n "$ruta" ] && [ -d "$ruta" ] && git worktree remove "$ruta"
  rm -f "$ctl" "$CTRL_DIR/$nombre.pid"
  echo "Carril $nombre borrado (las ramas tarea/* que hayan quedado siguen en git)."
}

case "${1:-}" in
  crear) shift; cmd_crear "$@" ;;
  lanzar) shift; cmd_lanzar "$@" ;;
  estado) cmd_estado ;;
  parar) shift; cmd_parar "$@" ;;
  integrar) shift; cmd_integrar "$@" ;;
  borrar) shift; cmd_borrar "$@" ;;
  *) uso ;;
esac
