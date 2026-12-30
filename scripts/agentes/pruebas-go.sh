#!/usr/bin/env bash
# Las pruebas de Go de make test: todos los paquetes con un solo `go test`, y a la vez cmd/server repartido en N procesos.
# cmd/server levanta el servidor entero en cada prueba y corre de a una (usa umask, variables de entorno y el registro
# global): solo, tardaba más que todo el resto junto. En procesos separados no comparte nada y corren todas igual.
#
# Uso (desde backend/): pruebas-go.sh [N] [opciones de go test…]
#   N = partes de cmd/server (4 por defecto)
set -euo pipefail

partes="${1:-4}"
shift || true
if ! [[ "$partes" =~ ^[1-9][0-9]?$ ]]; then
  echo "Cantidad de partes inválida: $partes" >&2
  exit 2
fi

base="$(mktemp -d "${TMPDIR:-/tmp}/pos-go-partes.XXXXXX")"
pids=()
limpiar() {
  for p in "${pids[@]:-}"; do
    [[ -n "$p" ]] && kill -TERM "$p" 2>/dev/null || true
  done
  wait 2>/dev/null || true
  rm -rf "$base"
}
trap limpiar EXIT
trap 'exit 130' INT TERM HUP

# Los nombres salen del propio paquete: una prueba nueva entra sola en alguna parte.
go test "$@" -list . ./cmd/server >"$base/lista" || { cat "$base/lista"; exit 1; }
mapfile -t pruebas < <(grep -E '^(Test|Example|Fuzz)' "$base/lista")
if ((${#pruebas[@]} < partes)); then
  echo "pruebas-go: ./cmd/server lista ${#pruebas[@]} pruebas; no alcanza para $partes partes." >&2
  exit 1
fi
go list ./... >"$base/paquetes"
mapfile -t otros < <(grep -v '/cmd/server$' "$base/paquetes")

nombres=("los demás paquetes")
go test "$@" "${otros[@]}" >"$base/0.log" 2>&1 &
pids+=("$!")
for ((i = 1; i <= partes; i++)); do
  regla=""
  for ((j = i - 1; j < ${#pruebas[@]}; j += partes)); do
    regla+="${regla:+|}${pruebas[j]}"
  done
  mkdir "$base/tmp-$i"
  nombres+=("cmd/server, parte $i de $partes")
  # Las dos variables, como en tmp-rapido.sh: t.TempDir() sale de GOTMPDIR.
  TMPDIR="$base/tmp-$i" GOTMPDIR="$base/tmp-$i" go test "$@" -run "^($regla)\$" ./cmd/server >"$base/$i.log" 2>&1 &
  pids+=("$!")
done

fallo=0
for i in "${!nombres[@]}"; do
  estado=0
  wait "${pids[i]}" || estado=$?
  pids[i]=""
  echo "== Go: ${nombres[i]}"
  cat "$base/$i.log"
  ((estado == 0)) || fallo=1
done
exit "$fallo"
