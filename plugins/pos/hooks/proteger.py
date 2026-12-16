#!/usr/bin/env python3
"""PreToolUse (Edit/Write): bloquea ediciones prohibidas.

- Documento maestro (salvo POS_DOC_APROBADO=1)
- Migraciones ya commiteadas
- Archivos de secretos
- Archivos generados por scripts/agentes/generar.py
- frontend/ cuando la corrida es un carril (POS_CARRIL) y el modo es «backend» (autonomia.json)
Salida 2 = bloquear; el motivo va por stderr y Claude lo ve.
"""
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _puente import leer_entrada, motivo_edicion, raiz_proyecto, ruta_relativa  # noqa: E402

entrada = leer_entrada()
raiz = raiz_proyecto(entrada)
if raiz is None:
    sys.exit(0)
datos = entrada.get("tool_input", {}) or {}
rel = ruta_relativa(raiz, datos.get("file_path") or datos.get("notebook_path") or "")
if not rel:
    sys.exit(0)
try:
    motivo = motivo_edicion(raiz, rel, bool(os.environ.get("POS_CARRIL")))
except Exception as e:  # nunca romper la sesión por un error del hook
    print(f"(hook proteger: {e})", file=sys.stderr)
    sys.exit(0)
if motivo:
    print(f"Bloqueado por el kit del POS: {rel}. {motivo}", file=sys.stderr)
    sys.exit(2)
sys.exit(0)
