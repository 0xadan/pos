#!/usr/bin/env bash
# Corre un comando con un candado compartido entre TODOS los worktrees del repositorio
# (vive en el directorio común de git), para lo que no puede correr dos veces a la vez
# en la PC: la suite de Playwright (puertos 7171+ fijos y las specs del lector fallan con
# carga), make dev (7070 y 5173) y las capturas de diseño.
#
# Uso:  scripts/agentes/candado.sh <nombre> <comando> [argumentos…]
#       scripts/agentes/candado.sh e2e make test-e2e-directo
# Si el candado ya lo tiene este mismo proceso (POS_CANDADO_<nombre>=1), no espera.
set -euo pipefail

nombre="${1:?Uso: candado.sh <nombre> <comando…>}"
shift
[ $# -gt 0 ] || { echo "candado.sh: falta el comando." >&2; exit 2; }

var="POS_CANDADO_${nombre//[^A-Za-z0-9]/_}"
if [ "${!var:-}" = "1" ] || ! command -v flock >/dev/null; then
  exec "$@"
fi

comun="$(git rev-parse --path-format=absolute --git-common-dir 2>/dev/null || echo "${TMPDIR:-/tmp}")"
dir="$comun/pos-candados"
mkdir -p "$dir"
archivo="$dir/$nombre.lock"

exec 9>>"$archivo"
if ! flock -n 9; then
  echo "candado '$nombre': lo tiene otra corrida ($(cat "$archivo.quien" 2>/dev/null || echo '?')). Espero…" >&2
  flock 9
fi
echo "$(pwd) · pid $$ · $(date '+%F %T')" >"$archivo.quien"
export "$var=1"
"$@"
