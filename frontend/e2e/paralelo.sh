#!/usr/bin/env bash
# make test-e2e en partes: reparte las specs de Playwright en N procesos
# (scripts/agentes/partes_e2e.py, por duración), cada uno con su backend, su puerto (7171, 7172, …) y su carpeta
# temporal. Dentro de cada parte todo sigue igual que siempre: un worker, sin
# paralelismo, specs en orden. La interfaz y el binario e2e se compilan una
# sola vez. Nunca toca /var/lib/pos ni .dev-data.
#
# Uso: e2e/paralelo.sh [N] [argumentos de playwright…]
#   N = cantidad de partes (por defecto 4; con 6 las specs del lector fallan
#   por la carga de la máquina). Con N=1 o con specs nombradas en
#   los argumentos conviene `pnpm exec playwright test …` directo.
#   POS_E2E_MEDIR=1 rehace e2e/duraciones.json si la corrida completa sale bien.
set -euo pipefail

raiz="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
partes="${1:-4}"
shift || true
if ! [[ "$partes" =~ ^[1-9][0-9]?$ ]]; then
  echo "Cantidad de partes inválida: $partes" >&2
  exit 2
fi

base="$(mktemp -d "${TMPDIR:-/tmp}/pos-e2e-partes.XXXXXX")"
pids=()
limpiar() {
  for p in "${pids[@]:-}"; do
    [[ -n "$p" ]] && kill -TERM "$p" 2>/dev/null || true
  done
  wait 2>/dev/null || true
  rm -rf "$base"
}
trap limpiar EXIT
trap 'exit 130' INT TERM

echo "e2e: compilando la interfaz y el binario (una vez para las $partes partes)…"
cd "$raiz/frontend"
pnpm run --silent build >/dev/null
./scripts/copiar-interfaz.sh
cd "$raiz/backend"
CGO_ENABLED=0 go build -tags e2e -o "$base/pos-server-e2e" ./cmd/server

cd "$raiz/frontend"
# Antes de arrancar nada: si el reparto falla, no corre ninguna parte.
specs=()
for i in $(seq 1 "$partes"); do
  specs+=("$(python3 -B "$raiz/scripts/agentes/partes_e2e.py" "$partes" "$i")")
done
inicio=$SECONDS
for i in $(seq 1 "$partes"); do
  mkdir -p "$base/parte-$i"
  # servidor.sh borra POS_E2E_TMP al terminar; las specs leen ahí la base y
  # la impresora falsa de su propia parte.
  # shellcheck disable=SC2086 # la lista de specs va separada por espacios
  POS_E2E_TMP="$base/parte-$i/tmp" \
  POS_E2E_PUERTO=$((7170 + i)) \
  POS_E2E_BINARIO="$base/pos-server-e2e" \
    pnpm exec playwright test ${specs[$((i - 1))]} \
      --output="test-results/parte-$i" "$@" \
      >"$base/parte-$i/salida.log" 2>&1 &
  pids+=("$!")
done

fallo=0
for i in $(seq 1 "$partes"); do
  if wait "${pids[$((i - 1))]}"; then
    echo "e2e parte $i/$partes: OK — $(grep -E '^\s+[0-9]+ passed' "$base/parte-$i/salida.log" | tail -1 | xargs)"
  else
    fallo=1
    echo "e2e parte $i/$partes: FALLÓ — salida completa:"
    cat "$base/parte-$i/salida.log"
  fi
done
pids=()

echo "e2e: $((SECONDS - inicio)) s en $partes partes."
if [[ "$fallo" -eq 0 && -n "${POS_E2E_MEDIR:-}" ]]; then
  python3 -B "$raiz/scripts/agentes/partes_e2e.py" --medir "$base"/parte-*/salida.log
fi
if [[ "$fallo" -ne 0 ]]; then
  echo "e2e: hubo fallas. Para repetir una sola spec: make test-e2e SPEC=e2e/<archivo>.spec.ts" >&2
fi
exit "$fallo"
