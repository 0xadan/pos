#!/usr/bin/env bash
# Corre un comando con los temporales en memoria (/dev/shm): las pruebas con SQLite tardan varias veces menos.
# Uso: tmp-rapido.sh <comando> [args…]
# Si no hay /dev/shm con 2 GB libres, o en CI, corre igual con los temporales de siempre. POS_TMP_DISCO=1 lo apaga.
# Van las dos variables: en esta versión de Go, t.TempDir() sale de GOTMPDIR y no de TMPDIR.
set -uo pipefail
[ $# -gt 0 ] || { echo "Uso: tmp-rapido.sh <comando> [args…]" >&2; exit 2; }
base="${POS_TMP_MEMORIA:-/dev/shm}"
libre="$(df -Pk "$base" 2>/dev/null | awk 'NR==2{print $4}')"
if [ -n "${CI:-}" ] || [ -n "${POS_TMP_DISCO:-}" ] || [ ! -w "$base" ] || [ "${libre:-0}" -lt 2097152 ]; then
  exec "$@"
fi
propio="$(mktemp -d "$base/pos-test.XXXXXX")" || exec "$@"
trap 'chmod -R u+w "$propio" 2>/dev/null; rm -rf "$propio"' EXIT
trap 'exit 130' INT TERM
TMPDIR="$propio" GOTMPDIR="$propio" "$@"
