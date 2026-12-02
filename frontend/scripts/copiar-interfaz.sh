#!/usr/bin/env bash
# Copia la interfaz compilada (frontend/dist/) a la carpeta que el backend
# embebe en el binario (backend/internal/shared/web/interfaz/), sin borrar
# .gitkeep. La usan make build y el servidor de Playwright. T-PC1-08 (a).
set -euo pipefail

raiz="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
origen="$raiz/frontend/dist"
destino="$raiz/backend/internal/shared/web/interfaz"

if [[ ! -f "$origen/index.html" ]]; then
  echo "Falta compilar la interfaz (frontend/dist/index.html)." >&2
  exit 1
fi

find "$destino" -mindepth 1 -maxdepth 1 ! -name .gitkeep -exec rm -rf {} +
cp -R "$origen/." "$destino/"
