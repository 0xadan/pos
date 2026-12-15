#!/usr/bin/env bash
# Borra (recursivo) rutas que están adentro de la carpeta de la iteración ($TMPDIR, que autonomo.sh crea
# en $POS_TMP_BASE/<carril>/<iteración> y borra al terminar). En un carril es la única forma de borrar
# recursivo: «rm -rf» está en la lista deny de .claude/settings.json, que no mira la ruta.
#
# Uso: scripts/agentes/borrar-tmp.sh "$TMPDIR/mut" ["$TMPDIR/otra" …]
# Rechaza (salida 2) cualquier ruta fuera de $TMPDIR, la carpeta misma y los enlaces que salen de ella.
set -euo pipefail

base_iter="$(realpath -m -- "${POS_TMP_BASE:-$HOME/.cache/pos-tmp}")"
[ -n "${TMPDIR:-}" ] || { echo "Sin TMPDIR: este script es para la carpeta de la iteración de un carril." >&2; exit 2; }
base="$(realpath -m -- "$TMPDIR")"
case "$base" in
  "$base_iter"/?*/?*) ;;
  *) echo "TMPDIR ($base) no es una carpeta de iteración de $base_iter." >&2; exit 2 ;;
esac
[ $# -gt 0 ] || { echo "Uso: $0 \"\$TMPDIR/<algo>\" …" >&2; exit 2; }

for r in "$@"; do
  real="$(realpath -m -- "$r")"
  case "$real" in
    "$base"/?*) ;;
    *) echo "Fuera de \$TMPDIR, no lo borro: $r" >&2; exit 2 ;;
  esac
done
for r in "$@"; do
  chmod -R u+w -- "$r" 2>/dev/null || true   # el caché de módulos de Go queda de solo lectura
  rm -rf -- "$r"
done
