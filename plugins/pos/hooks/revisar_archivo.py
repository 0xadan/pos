#!/usr/bin/env python3
"""PostToolUse (Edit/Write): corre los guardarraíles sobre el archivo recién escrito.

ERROR → salida 2 (Claude recibe el detalle y lo corrige).
AVISO → contexto adicional, sin bloquear.
"""
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _puente import cargar_guardarrailes, leer_entrada, raiz_proyecto, ruta_relativa  # noqa: E402

entrada = leer_entrada()
raiz = raiz_proyecto(entrada)
if raiz is None:
    sys.exit(0)
datos = entrada.get("tool_input", {}) or {}
rel = ruta_relativa(raiz, datos.get("file_path") or "")
if not rel:
    sys.exit(0)
archivo = raiz / rel
try:
    guardarrailes, cfg = cargar_guardarrailes(raiz)
    if not archivo.is_file() or not rel.endswith(guardarrailes.EXT_TEXTO):
        sys.exit(0)
    hallazgos = guardarrailes.revisar_contenido(rel, archivo.read_text(encoding="utf-8"), cfg)
except Exception as e:
    print(f"(hook revisar_archivo: {e})", file=sys.stderr)
    sys.exit(0)

errores = [str(h) for h in hallazgos if h.nivel == "ERROR"]
avisos = [str(h) for h in hallazgos if h.nivel == "AVISO"]
if errores:
    print("Guardarraíles del POS — corregí antes de seguir:\n" + "\n".join(errores + avisos), file=sys.stderr)
    sys.exit(2)
if avisos:
    print(json.dumps({
        "hookSpecificOutput": {
            "hookEventName": "PostToolUse",
            "additionalContext": "Avisos de guardarraíles del POS (revisá si aplican):\n" + "\n".join(avisos),
        }
    }, ensure_ascii=False))
sys.exit(0)
