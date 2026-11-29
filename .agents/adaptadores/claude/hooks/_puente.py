"""Puente entre los hooks del plugin de Claude Code y los scripts del repositorio.

Los hooks reciben JSON por stdin. Este módulo ubica el repositorio (CLAUDE_PROJECT_DIR o cwd)
e importa scripts/agentes/guardarrailes.py. Si el repositorio no tiene el kit, los hooks no hacen nada.
"""
from __future__ import annotations

import json
import os
import sys
from pathlib import Path


def leer_entrada() -> dict:
    try:
        return json.load(sys.stdin)
    except (json.JSONDecodeError, ValueError):
        return {}


def raiz_proyecto(entrada: dict) -> Path | None:
    candidatos = [os.environ.get("CLAUDE_PROJECT_DIR"), entrada.get("cwd"), os.getcwd()]
    for c in candidatos:
        if not c:
            continue
        p = Path(c).resolve()
        for carpeta in [p, *p.parents]:
            if (carpeta / "scripts" / "agentes" / "guardarrailes.py").exists() and (carpeta / ".agents").is_dir():
                return carpeta
    return None


def cargar_guardarrailes(raiz: Path):
    sys.path.insert(0, str(raiz / "scripts" / "agentes"))
    os.environ.setdefault("POS_REPO", str(raiz))
    import guardarrailes  # noqa: E402
    from _comun import cargar_config  # noqa: E402

    return guardarrailes, cargar_config(raiz)


def ruta_relativa(raiz: Path, ruta: str) -> str | None:
    if not ruta:
        return None
    p = Path(ruta)
    if not p.is_absolute():
        p = (raiz / p).resolve()
    try:
        return p.resolve().relative_to(raiz).as_posix()
    except ValueError:
        return None
