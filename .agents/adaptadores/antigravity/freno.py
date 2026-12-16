#!/usr/bin/env python3
"""Los frenos de los hooks de Claude Code, para un carril que corre con Antigravity (agy).

scripts/agentes/motores.sh copia hooks.json a .agents/hooks.json del worktree del carril antes de cada iteración
(ese archivo no se versiona: las sesiones de agy del Dueño no cambian). Las reglas son las mismas de
.agents/adaptadores/claude/hooks: acá solo se traduce el formato.

agy deja pasar la herramienta si el hook falla o responde mal. Por eso todo error de acá termina en «deny».
Contrato: https://antigravity.google/docs/hooks (probado con agy 1.5.31).
"""
import json
import os
import re
import sys
from pathlib import Path

AQUI = Path(__file__).resolve().parent
sys.path.insert(0, str(AQUI.parent / "claude" / "hooks"))

ESCRIBEN = {"write_file", "edit_file"}
TEXTO_LIBRE = {"invoke_subagent", "send_message", "finish"}  # prompts y respuestas: pueden nombrar un comando sin correrlo
FRENOS = re.compile(r"\.agents/(?:hooks\.json|adaptadores\b)")
ESCRITURA = re.compile(r">|\b(?:tee|rm|mv|cp|ln|chmod|truncate|install|dd|unlink)\b|\bsed\b[^|;&\n]*\s-\w*i|\bpython3?\b|\bperl\b")


def textos(valor) -> list[str]:
    if isinstance(valor, str):
        return [valor]
    if isinstance(valor, dict):
        return [t for v in valor.values() for t in textos(v)]
    if isinstance(valor, list):
        return [t for v in valor for t in textos(v)]
    return []


def motivo(entrada: dict) -> str | None:
    import proteger_bash
    from _puente import motivo_edicion, raiz_proyecto, ruta_relativa

    llamada = entrada["toolCall"]
    nombre, args = llamada["name"], llamada.get("args") or {}
    raiz = raiz_proyecto({"cwd": str(AQUI)})
    if raiz is None:
        return "No encuentro el repositorio del kit."
    if nombre in ESCRIBEN:
        ruta = args.get("Path")
        if not ruta:
            return "La edición no dice qué archivo toca."
        rel = ruta_relativa(raiz, ruta)
        if rel is None:
            tmp = os.environ.get("TMPDIR")
            if tmp and Path(ruta).resolve().is_relative_to(Path(tmp).resolve()):
                return None
            return f"{ruta} está fuera del worktree del carril: escribí acá adentro o en $TMPDIR."
        if FRENOS.match(rel):
            return "Un carril no cambia sus propios frenos."
        return motivo_edicion(raiz, rel, True)
    if nombre == "invoke_subagent" and args.get("Workspace", "inherit") not in ("", "inherit"):
        return "Los subagentes trabajan en este mismo worktree (Workspace: inherit); en otro no están los frenos."
    if nombre in TEXTO_LIBRE:
        return None
    for t in textos(args):
        m = proteger_bash.motivo(t, True)
        if m:
            return m
        if nombre == "run_command" and FRENOS.search(t) and ESCRITURA.search(t):
            return "Un carril no cambia sus propios frenos."
    return None


def revisar(entrada: dict) -> str | None:
    """Guardarraíles sobre lo recién escrito: el detalle reemplaza el resultado que ve el agente."""
    from _puente import cargar_guardarrailes, raiz_proyecto, ruta_relativa

    raiz = raiz_proyecto({"cwd": str(AQUI)})
    rel = ruta_relativa(raiz, (entrada["toolCall"].get("args") or {}).get("Path") or "") if raiz else None
    if not rel or entrada.get("error"):
        return None
    guardarrailes, cfg = cargar_guardarrailes(raiz)
    archivo = raiz / rel
    if not archivo.is_file() or not rel.endswith(guardarrailes.EXT_TEXTO):
        return None
    hallazgos = guardarrailes.revisar_contenido(rel, archivo.read_text(encoding="utf-8"), cfg)
    if not any(h.nivel == "ERROR" for h in hallazgos):
        return None
    return "El archivo se guardó, pero los guardarraíles del POS piden corregirlo antes de seguir:\n" + "\n".join(map(str, hallazgos))


def main() -> None:
    previo = True
    try:
        entrada = json.load(sys.stdin)
        previo = entrada.get("hookEventName") != "PostToolUse"
        marca = os.environ.get("POS_FRENO_MARCA")
        if marca:
            Path(marca).touch()  # autonomo.sh comprueba que el freno corrió de verdad
        if previo:
            m = motivo(entrada)
            salida = {"decision": "deny", "reason": f"Bloqueado por el kit del POS. {m}"} if m else {"decision": "allow"}
        else:
            r = revisar(entrada)
            salida = {"overwriteResult": r} if r else {}
    except Exception as e:  # noqa: BLE001 — ante la duda, frena
        salida = {"decision": "deny", "reason": f"Falló el freno del kit del POS ({type(e).__name__}: {e})."} if previo else {}
    print(json.dumps(salida, ensure_ascii=False))


if __name__ == "__main__":
    main()
