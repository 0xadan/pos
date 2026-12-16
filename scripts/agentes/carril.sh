#!/usr/bin/env bash
# Carriles: trabajadores del modo autónomo en paralelo, cada uno en su worktree (../pos-<carril>).
# No eligen tareas: se las da la cola compartida (scripts/agentes/cola.py). Normalmente no se usa
# directo: lo maneja scripts/agentes/paralelo.sh. Protocolo: .agents/ORQUESTADOR.md §11.
#
#   scripts/agentes/carril.sh estado                        qué hace cada carril, cola, zonas y preguntas
#   scripts/agentes/carril.sh parar                         todos terminan la fase en curso y no siguen
#   scripts/agentes/carril.sh crear <carril>                (paralelo.sh) worktree ../pos-<carril>
#   scripts/agentes/carril.sh lanzar <carril>               (paralelo.sh) autónomo del carril en segundo plano
#   scripts/agentes/carril.sh integrar <rama> "<mensaje>"   (el agente) merge --no-ff a main, de a uno
#   scripts/agentes/carril.sh borrar <carril>               quita el worktree (si está limpio)
set -euo pipefail

COMUN="$(git rev-parse --path-format=absolute --git-common-dir)"
CTRL_DIR="$COMUN/pos-carriles"
CONTROL="$CTRL_DIR/CONTROL.md"
mkdir -p "$CTRL_DIR"
PRINCIPAL="$(git worktree list --porcelain | sed -n '1s/^worktree //p')"
SCRIPTS="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

uso() { sed -n '2,12p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 2; }
campo() { { grep -m1 -E "^\| *$2 *\|" "$1" 2>/dev/null || true; } | awk -F'|' '{gsub(/^ +| +$/, "", $3); print $3}'; }
validar() { [[ "$1" =~ ^[a-z0-9][a-z0-9-]{0,30}$ ]] || { echo "Nombre de carril inválido: $1." >&2; exit 2; }; }
ruta() { echo "$(dirname "$PRINCIPAL")/pos-$1"; }
corriendo() { local pid; pid="$(cat "$CTRL_DIR/$1.pid" 2>/dev/null || true)"; [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; }
carriles() { for f in "$CTRL_DIR"/*.pid; do [ -e "$f" ] && basename "$f" .pid; done; }

cmd_crear() {
  local n="${1:?Falta el carril}"; validar "$n"
  local r; r="$(ruta "$n")"
  if [ ! -d "$r" ]; then
    git -C "$PRINCIPAL" worktree add --detach "$r" main >/dev/null
    make -C "$r" --no-print-directory frontend-deps >/dev/null
    echo "Carril $n: worktree $r"
  fi
  touch "$CTRL_DIR/$n.pid"
}

cmd_lanzar() {
  local n="${1:?Falta el carril}"; validar "$n"
  [ -f "$CONTROL" ] || { echo "Falta el control: lanzá con scripts/agentes/paralelo.sh." >&2; exit 1; }
  corriendo "$n" && return 0
  local r; r="$(ruta "$n")"
  mkdir -p "$r/.dev-data/autonomo"
  rm -f "$CTRL_DIR/$n.cupo"
  cd "$r"
  # Un carril quieto (sin rama de tarea y limpio) arranca desde el main actual: así corre los scripts al día.
  if [ -z "$(git symbolic-ref --short -q HEAD)" ] && [ -z "$(git status --porcelain)" ]; then
    git switch --detach -q main
  fi
  POS_CARRIL="$n" POS_CONTROL="$CONTROL" \
    nohup "$r/scripts/agentes/autonomo.sh" 40 "carril-$n" \
    >>"$r/.dev-data/autonomo/carril-$n.log" 2>&1 </dev/null &
  echo $! >"$CTRL_DIR/$n.pid"
}

cmd_estado() {
  if [ ! -f "$CONTROL" ]; then python3 "$SCRIPTS/autonomia.py" breve; echo "No hay una corrida. Empezala con: make autonomo"; return 0; fi
  python3 "$SCRIPTS/autonomia.py" breve
  echo "Corrida: $(campo "$CONTROL" Estado) · límite $(campo "$CONTROL" Límite) · tag de etapa: $(campo "$CONTROL" 'Tag de etapa')"
  local n rama motor que hasta
  for n in $(carriles); do
    rama="$(git -C "$(ruta "$n")" symbolic-ref --short -q HEAD 2>/dev/null || echo 'sin tarea')"
    if corriendo "$n"; then
      motor="$(cat "$CTRL_DIR/$n.motor" 2>/dev/null || echo '?')"; que=corriendo
      hasta="$(cat "$CTRL_DIR/$n.cupo" 2>/dev/null || true)"
      [ -z "$hasta" ] || que="sin cupo hasta $(date -d "@$hasta" '+%d/%m %H:%M')"
    else
      motor="$(python3 "$SCRIPTS/autonomia.py" motor "$n")"; que=detenido
    fi
    printf '  • %-4s %-9s %-10s %s\n' "$n" "[$motor]" "$que" "$rama"
  done
  python3 "$SCRIPTS/cola.py" estado | sed 's/^/  /'
  python3 "$SCRIPTS/reservar.py" listar | sed 's/^/  /'
  awk '/^## Para el Dueño/{f=1;print;next} /^## /{f=0} f && NF' "$CONTROL"
}

cmd_parar() {
  [ -f "$CONTROL" ] || { echo "No hay corrida."; return 0; }
  sed -i -E "s/^(\| *Estado *\|).*/\1 PARAR |/" "$CONTROL"
  echo "PARAR: cada carril termina la fase en curso y no arranca otra iteración."
}

# Sube main a GitHub después de integrar (autorizado por el Dueño el 2026-12-15). Es el único push de la corrida:
# solo main, nunca forzado. Si falla (sin red, main remoto adelantado) avisa y la corrida sigue.
subir_main() {
  git -C "$PRINCIPAL" remote get-url origin >/dev/null 2>&1 || return 0
  if GIT_TERMINAL_PROMPT=0 timeout 120 git -C "$PRINCIPAL" push --quiet origin refs/heads/main:refs/heads/main; then
    echo "main subida a GitHub."
  else
    echo "No se pudo subir main a GitHub; se reintenta en la próxima integración." >&2
    [ ! -f "$CONTROL" ] || python3 "$SCRIPTS/cola.py" nota "Para el Dueño" "main no se pudo subir a GitHub; se reintenta en la próxima integración." || true
  fi
}

# Integra <rama> (checkout en ESTE worktree) en main, de a un carril por vez:
# 0) una tarea que cambia código necesita su revisión F4 (revision.py);
# 1) trae main a la rama y le da a las migraciones nuevas el número que sigue en main (migraciones.py);
#    si main se movió o cambió un número, corre make test acá antes de integrar;
# 2) merge --no-ff en el worktree principal (git nunca pisa cambios sin commitear: si chocan, falla sin tocar nada);
# 3) deja este worktree en main (detached), borra la rama, sube main a GitHub, libera reservas y avisa a la cola.
# Salidas: 0 ok · 4 conflicto con main · 5 make test rojo tras traer main · 6 el principal no puede mergear ·
#          7 falta la revisión · 8 no se pudo renumerar una migración.
cmd_integrar() {
  local rama="${1:?Falta la rama}" mensaje="${2:?Falta el mensaje del merge}"
  [ "$(git symbolic-ref --short -q HEAD)" = "$rama" ] || { echo "Este worktree no está en $rama." >&2; exit 2; }
  [ -z "$(git status --porcelain)" ] || { echo "Hay cambios sin commitear en $rama." >&2; exit 2; }
  [ "$(git -C "$PRINCIPAL" symbolic-ref --short -q HEAD)" = "main" ] || { echo "El worktree principal ($PRINCIPAL) no está en main." >&2; exit 6; }
  local id; id="$(grep -oE 'T-(PC[1-6]|AND[1-3]|DIS)-[0-9]{2}' <<<"$rama" | head -1 || true)"
  if [[ "$rama" == tarea/* ]] && [ -n "$id" ]; then python3 "$SCRIPTS/revision.py" "$id" || exit 7; fi
  POS_SCRIPTS="$SCRIPTS" POS_RAMA="$rama" POS_MSJ="$mensaje" POS_PRINCIPAL="$PRINCIPAL" \
    bash "$SCRIPTS/candado.sh" main bash -euo pipefail -c '
      probar=0
      if ! git merge-base --is-ancestor main HEAD; then
        echo "main avanzó: lo traigo a $POS_RAMA y corro make test antes de integrar."
        git merge --no-edit main || { git merge --abort; echo "Conflicto con main." >&2; exit 4; }
        probar=1
      fi
      numeros="$(python3 "$POS_SCRIPTS/migraciones.py" renumerar)" || exit 8
      if [ -n "$numeros" ]; then echo "Migraciones renumeradas al integrar: $numeros."; probar=1; fi
      if [ $probar = 1 ]; then
        ${POS_INTEGRAR_PRUEBA:-make --no-print-directory test} >/dev/null 2>&1 || { echo "make test en rojo con main adentro (quedó el merge en $POS_RAMA para corregir)." >&2; exit 5; }
      fi
      git -C "$POS_PRINCIPAL" merge --no-ff "$POS_RAMA" -m "$POS_MSJ" || { git -C "$POS_PRINCIPAL" merge --abort 2>/dev/null || true; echo "El worktree principal no pudo mergear (cambios sin commitear que chocan)." >&2; exit 6; }
    '
  git switch --detach main
  git branch -d "$rama"
  subir_main
  if [ -n "$id" ]; then
    python3 "$SCRIPTS/reservar.py" liberar "$id" >/dev/null
    python3 "$SCRIPTS/cola.py" terminar "$id" >/dev/null
  fi
  echo "Integrada $rama en main."
}

cmd_borrar() {
  local n="${1:?Falta el carril}"; validar "$n"
  corriendo "$n" && { echo "El carril $n está corriendo: pará la corrida primero." >&2; exit 1; }
  local r; r="$(ruta "$n")"
  [ -d "$r" ] && git -C "$PRINCIPAL" worktree remove "$r"
  rm -f "$CTRL_DIR/$n.pid" "$CTRL_DIR/$n.senal" "$CTRL_DIR/$n.motor" "$CTRL_DIR/$n.cupo"
  echo "Carril $n borrado (las ramas tarea/* que hayan quedado siguen en git)."
}

case "${1:-}" in
  crear) shift; cmd_crear "$@" ;;
  lanzar) shift; cmd_lanzar "$@" ;;
  estado) cmd_estado ;;
  parar) cmd_parar ;;
  integrar) shift; cmd_integrar "$@" ;;
  borrar) shift; cmd_borrar "$@" ;;
  *) uso ;;
esac
