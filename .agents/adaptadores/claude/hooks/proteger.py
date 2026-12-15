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
from _puente import cargar_guardarrailes, leer_entrada, raiz_proyecto, ruta_relativa  # noqa: E402

entrada = leer_entrada()
raiz = raiz_proyecto(entrada)
if raiz is None:
    sys.exit(0)
datos = entrada.get("tool_input", {}) or {}
rel = ruta_relativa(raiz, datos.get("file_path") or datos.get("notebook_path") or "")
if not rel:
    sys.exit(0)
try:
    guardarrailes, cfg = cargar_guardarrailes(raiz)
    motivo = guardarrailes.motivo_protegido(rel, raiz, cfg)
    if not motivo and os.environ.get("POS_CARRIL") and rel.startswith("frontend/") and not rel.startswith("frontend/e2e/"):
        import autonomia  # scripts/agentes/autonomia.py (lo deja en el path cargar_guardarrailes)

        modo = autonomia.cargar()["modo"]
        if modo == "diseno":
            motivo = "Modo diseño: no se programa ninguna pantalla hasta que el Dueño apruebe su diseño (/pos:disenar)."
        elif modo == "backend":
            motivo = "Modo backend primero: los carriles no tocan frontend/ (salvo frontend/e2e/ si una spec existente cambió por el contrato). Anotá la pantalla en docs/tareas/FRONTEND-PENDIENTE.md."
except Exception as e:  # nunca romper la sesión por un error del hook
    print(f"(hook proteger: {e})", file=sys.stderr)
    sys.exit(0)
if motivo:
    print(f"Bloqueado por el kit del POS: {rel}. {motivo}", file=sys.stderr)
    sys.exit(2)
sys.exit(0)
