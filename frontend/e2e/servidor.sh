#!/usr/bin/env bash
# Backend para Playwright (make test-e2e). Compila la interfaz y el binario
# con -tags e2e, arma datos en una carpeta temporal nueva, fija el PIN del
# Dueño con `e2e-semilla` (POS_E2E_PIN) y arranca en 127.0.0.1:7171 con
# adaptadores falsos. Al terminar borra la carpeta temporal. Nunca toca
# /var/lib/pos ni .dev-data. T-PC1-08 (a).
set -euo pipefail

raiz="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
# POS_E2E_TMP la crea playwright.config.ts (las specs leen ahí la impresora
# falsa, T-PC1-17); sin ella, una carpeta nueva.
tmp="${POS_E2E_TMP:-}"
if [[ -z "$tmp" ]]; then
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/pos-e2e.XXXXXX")"
fi
pid=""

limpiar() {
  if [[ -n "$pid" ]]; then
    kill -TERM "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$tmp"
}
trap limpiar EXIT
trap 'exit 0' INT TERM

# POS_E2E_BINARIO: binario e2e ya compilado (lo arma e2e/paralelo.sh una sola
# vez para todas las partes). Sin ella, se compila acá.
binario="${POS_E2E_BINARIO:-}"
if [[ -z "$binario" ]]; then
  cd "$raiz/frontend"
  pnpm run --silent build >/dev/null
  ./scripts/copiar-interfaz.sh

  cd "$raiz/backend"
  binario="$tmp/pos-server-e2e"
  CGO_ENABLED=0 go build -tags e2e -o "$binario" ./cmd/server
fi
cd "$raiz/backend"

# e2e-semilla exige que el último segmento de POS_DIR_DATOS empiece con pos-e2e.
mkdir -p -m 0700 "$tmp/pos-e2e-datos/secretos"
export POS_DIR_DATOS="$tmp/pos-e2e-datos"
# Copia de config/: lo que se guarde desde la pantalla no toca el repo. Las
# specs de precios suponen que no hay redondeo (RF-40).
mkdir -p "$tmp/config"
cp "$raiz"/config/*.json "$tmp/config/"
sed -i 's/\("redondeo_precio_multiplo_centavos": *\)[0-9]*/\10/' "$tmp/config/features.json"
grep -q '"redondeo_precio_multiplo_centavos": *0\b' "$tmp/config/features.json"
# T-PC2-05: ventana corta (0 min antes, 1 después) para que la spec de RN-03 espere
# a que termine sin tocar el archivo de configuración real.
sed -i 's/"transferencia_ventana": *{[^}]*}/"transferencia_ventana": { "antes_min": 0, "despues_min": 1 }/' "$tmp/config/features.json"
grep -q '"despues_min": 1 }' "$tmp/config/features.json"
# T-PC5-05: visor del cliente encendido (el flag no se edita desde la pantalla); la spec del apagado
# intercepta la respuesta 404 visor_apagado.
sed -i 's/\("visor_cliente_enabled": *\)false/\1true/' "$tmp/config/features.json"
grep -q '"visor_cliente_enabled": *true' "$tmp/config/features.json"
# T-PC5-10: asistente de consultas encendido (asistente_enabled es AplicaReinicio: no se puede
# prender por la API en plena corrida). La clave de la IA se carga por la API con un valor falso.
sed -i 's/\("asistente_enabled": *\)false/\1true/' "$tmp/config/features.json"
grep -q '"asistente_enabled": *true' "$tmp/config/features.json"
# T-NUE-142: las specs de tarjeta a mano y de lotes corren con el control prendido.
sed -i 's/\("controlar_lotes": *\)false/\1true/' "$tmp/config/features.json"
grep -q '"controlar_lotes": *true' "$tmp/config/features.json"
# T-PC4-04: el disco de la PC de desarrollo no tiene que sumar un aviso (umbral mínimo de salud.json).
sed -i 's/\("disco_libre_min_pb": *\)[0-9]*/\11/' "$tmp/config/salud.json"
grep -q '"disco_libre_min_pb": *1\b' "$tmp/config/salud.json"
export POS_DIR_CONFIG="$tmp/config"
export POS_DIRECCION="127.0.0.1:${POS_E2E_PUERTO:-7171}"
# T-AND1-01: la entrada de celulares, en otro puerto de la PC (sin Tailscale); cada parte de paralelo.sh, el suyo.
export POS_DIRECCION_REMOTA="127.0.0.1:$((${POS_E2E_PUERTO:-7171} + 100))"
export POS_ORIGEN_REMOTO="http://$POS_DIRECCION_REMOTA"
export POS_LOG_FORMATO=texto
export POS_LOG_NIVEL=warn
export POS_LLM=falso
export POS_IMPRESORA=falso
export POS_EAN=falso
export POS_MP=falso
export POS_DRIVE=falso
export POS_ARCA=falso
export POS_E2E_PIN="${POS_E2E_PIN:-7391}"

"$binario" e2e-semilla >/dev/null
unset POS_E2E_PIN

"$binario" &
pid=$!
wait "$pid"
