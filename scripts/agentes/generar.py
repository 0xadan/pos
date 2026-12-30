#!/usr/bin/env python3
"""Genera los adaptadores de cada herramienta a partir del núcleo neutral (.agents/).

Fuentes (se editan a mano):
  CLAUDE.md                     reglas del proyecto
  .agents/ORQUESTADOR.md        protocolo (índice)
  .agents/fases/*.md            una fase por archivo
  .agents/roles/*.md            subagentes neutrales
  .agents/flujos/*.md           comandos neutrales
  .agents/skills/<skill>/       skills de dominio (formato Agent Skills)
  .agents/adaptadores/claude/   hooks del plugin de Claude Code
  .agents/config/agentes.json   mapeo de modelos y herramientas

Salidas (NO se editan: se regeneran):
  AGENTS.md                               para cualquier otra herramienta (Cursor, Copilot…)
  plugins/pos/…                           plugin de Claude Code (agentes, comandos, skills, hooks)
  .claude-plugin/marketplace.json         marketplace local para instalar el plugin

Uso:
  python3 scripts/agentes/generar.py            # genera / actualiza
  python3 scripts/agentes/generar.py --check    # solo verifica que esté al día (para pre-commit y CI)
"""
from __future__ import annotations

import argparse
import json
import os
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _comun import cargar_config, leer_frontmatter, raiz_repo, yaml_escalar  # noqa: E402

MANIFIESTO = ".agents/.generado.json"
AVISO_MD = "<!-- GENERADO por scripts/agentes/generar.py desde {fuente}. No editar a mano: editá la fuente y regenerá. -->"


# ---------------------------------------------------------------------------
# Lectura de fuentes
# ---------------------------------------------------------------------------


def leer_roles(raiz: Path) -> list[dict]:
    roles = []
    for ruta in sorted((raiz / ".agents" / "roles").glob("*.md")):
        datos, cuerpo = leer_frontmatter(ruta.read_text(encoding="utf-8"))
        for campo in ("name", "description", "modo", "nivel"):
            if campo not in datos:
                raise SystemExit(f"{ruta}: falta '{campo}' en el frontmatter")
        if datos["name"] != ruta.stem:
            raise SystemExit(f"{ruta}: name '{datos['name']}' debe coincidir con el archivo")
        datos.setdefault("skills", [])
        datos.setdefault("web", False)
        datos.setdefault("principal", False)
        datos["cuerpo"] = cuerpo.rstrip() + "\n"
        datos["fuente"] = ruta.relative_to(raiz).as_posix()
        roles.append(datos)
    return roles


ORDEN_FLUJOS = ["tarea", "estado", "retomar", "corregir", "auditar", "migracion", "disenar", "decision", "proponer-cambio", "persona", "cierre-etapa"]


def leer_flujos(raiz: Path) -> list[dict]:
    flujos = []
    for ruta in sorted((raiz / ".agents" / "flujos").glob("*.md")):
        datos, cuerpo = leer_frontmatter(ruta.read_text(encoding="utf-8"))
        for campo in ("name", "description"):
            if campo not in datos:
                raise SystemExit(f"{ruta}: falta '{campo}' en el frontmatter")
        datos.setdefault("argumento", "")
        datos["cuerpo"] = cuerpo.rstrip() + "\n"
        datos["fuente"] = ruta.relative_to(raiz).as_posix()
        flujos.append(datos)
    flujos.sort(key=lambda f: (ORDEN_FLUJOS.index(f["name"]) if f["name"] in ORDEN_FLUJOS else 99, f["name"]))
    return flujos


def leer_skills_dominio(raiz: Path) -> list[dict]:
    """Skills de dominio: cada carpeta de .agents/skills."""
    skills = []
    base = raiz / ".agents" / "skills"
    for carpeta in sorted(p for p in base.iterdir() if p.is_dir()):
        skill_md = carpeta / "SKILL.md"
        if not skill_md.exists():
            raise SystemExit(f"{carpeta}: falta SKILL.md")
        datos, _ = leer_frontmatter(skill_md.read_text(encoding="utf-8"))
        if datos.get("name") != carpeta.name:
            raise SystemExit(f"{skill_md}: name debe ser '{carpeta.name}'")
        if not datos.get("description"):
            raise SystemExit(f"{skill_md}: falta description")
        if len(str(datos["description"])) > 1024:
            raise SystemExit(f"{skill_md}: description supera 1024 caracteres")
        archivos = sorted(p for p in carpeta.rglob("*") if p.is_file() and "__pycache__" not in p.parts)
        skills.append({"name": carpeta.name, "description": datos["description"], "carpeta": carpeta, "archivos": archivos})
    return skills


# ---------------------------------------------------------------------------
# Piezas comunes
# ---------------------------------------------------------------------------


def pie_subagente(rol: dict) -> str:
    skills = "\n".join(f"  - `.agents/skills/{s}/SKILL.md`" for s in rol["skills"]) or "  - (ninguna en particular)"
    edita = "Podés editar archivos dentro de tu responsabilidad." if rol["modo"] == "edita" else "**Solo lectura: no modifiques archivos** (salvo tu archivo de salida en `docs/tareas/<ID>/` si el orquestador te lo pide)."
    return f"""
---

## Contexto común (para cualquier herramienta)
- Reglas del proyecto: `CLAUDE.md` (en Claude Code ya viene cargado, no lo releas) y el detalle por tema en `.claude/rules/` (en Claude Code se carga solo al leer un archivo del tema; si no, leé el que corresponda). Buscá con `grep` y leé solo el tramo que hace falta; no leas enteros los archivos grandes.
- Leé **solo** las skills de esta lista que apliquen a los archivos de tu encargo (no leas las que no correspondan):
{skills}
- Además, la externa especializada de esa área según «Skills por área» de `CLAUDE.md` (`.claude/skills/<nombre>/SKILL.md`). Si contradice al proyecto, gana el proyecto.
- Registro de la tarea: `docs/tareas/<ID>/` (plantillas en `.agents/plantillas/`, respetando el presupuesto de tamaño del protocolo).
- {edita}
- Hallazgos de revisión con el formato de `.agents/plantillas/hallazgos.md`.
- Respondé en español rioplatense, corto y concreto. Nunca pegues secretos.
"""


def resumen(texto) -> str:
    """Primera frase de una descripción, apta para una celda de tabla."""
    t = re.split(r"\s—\s|\.\s", str(texto).strip(), maxsplit=1)[0].rstrip(".")
    return t.replace("|", "/")


def cuerpo_flujo(flujo: dict, marcador: str) -> str:
    return flujo["cuerpo"].replace("{{ARGUMENTOS}}", marcador)


# ---------------------------------------------------------------------------
# Generadores por destino
# ---------------------------------------------------------------------------


def gen_agents_md(raiz: Path, roles, flujos, skills, cfg) -> dict[str, str]:
    lista_flujos = ", ".join(f"`{f['name']}`" for f in flujos)
    roles_edita = ", ".join(f"`{r['name']}`" for r in roles if r["modo"] == "edita")
    roles_lectura = ", ".join(f"`{r['name']}`" for r in roles if r["modo"] != "edita")
    lista_skills = ", ".join(f"`{s['name']}`" for s in skills)
    contenido = f"""<!-- GENERADO por scripts/agentes/generar.py desde CLAUDE.md y .agents/. No editar a mano: editá las fuentes y regenerá. -->
# AGENTS.md — POS a medida

Instrucciones para **cualquier agente de código** (Cursor, Copilot, OpenCode…). Claude Code lee `CLAUDE.md` y el plugin `pos`. **Antes de tocar nada, leé `CLAUDE.md` (las reglas del proyecto), `docs/sistema/README.md` (cómo está hecho) y el archivo de `.claude/rules/` del tema que vas a tocar: valen para cualquier agente.** Claude Code carga esas reglas solo; con otra herramienta hay que leerlas a mano. Acá no se copian, para que haya una sola versión.

## Cómo se trabaja en este repositorio

1. **Una tarea del plan por sesión**, siguiendo `.agents/ORQUESTADOR.md` y, en cada fase, su archivo de `.agents/fases/` (contexto → análisis → plan 🛑 → pruebas primero → implementación → revisión → verificación → documentación → cierre 🛑).
2. **Flujos** (`.agents/flujos/<nombre>.md`; en Claude Code, `/pos:<nombre>`): {lista_flujos}.
3. **Roles** (`.agents/roles/<rol>.md`; delegar en subagentes si hay, si no modo secuencial `▶ Rol: <rol>`):
   - Editan (de a uno): {roles_edita}.
   - Solo lectura: {roles_lectura}.
4. **Skills de dominio** (`.agents/skills/<skill>/SKILL.md`; leer solo las que apliquen a la tarea): {lista_skills}.
5. **Registro** en `docs/tareas/<ID>/` (`ESTADO.md` es el traspaso entre agentes y herramientas).
6. **Scripts**: `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `trazabilidad.py --tarea <ID>`, `estado.py`, `suite.py <comando>` (corre una suite y muestra solo resumen y fallas).
7. **Nunca**: editar `docs/analisis-funcional.md` (proponer en `docs/propuestas/`), ampliar alcance, saltear paradas, `git push` sin pedido, secretos en repo/logs.
"""
    return {"AGENTS.md": contenido}


def gen_claude(raiz: Path, roles, flujos, skills, cfg) -> dict[str, str | bytes]:
    cl = cfg["claude"]
    plugin = cl["plugin"]
    base = f"plugins/{plugin}"
    salida: dict[str, str | bytes] = {}
    salida[f"{base}/.claude-plugin/plugin.json"] = json.dumps(
        {
            "name": plugin,
            "version": cl["version"],
            "description": "POS a medida: orquestador multiagente, subagentes especialistas, comandos por tarea, skills de dominio y guardarraíles. Generado desde .agents/.",
            "author": {"name": "Dueño del POS"},
        },
        ensure_ascii=False,
        indent=2,
    ) + "\n"
    salida[".claude-plugin/marketplace.json"] = json.dumps(
        {
            "name": "pos-local",
            "owner": {"name": "Dueño del POS"},
            "plugins": [{"name": plugin, "source": f"./{base}", "description": "Kit multiagente del POS a medida"}],
        },
        ensure_ascii=False,
        indent=2,
    ) + "\n"
    for r in roles:
        if r["principal"]:
            continue  # En Claude Code el orquestador es la sesión principal (comandos /pos:…)
        herramientas = list(cl["herramientas"][r["modo"]])
        if r["web"]:
            herramientas += cl["herramientas"].get("web", [])
        fm = "\n".join(
            [
                "---",
                f"name: {r['name']}",
                f"description: {yaml_escalar(r['description'])}",
                f"tools: {', '.join(herramientas)}",
                f"model: {cl['modelos'][r['nivel']]}",
                "---",
            ]
        )
        salida[f"{base}/agents/{r['name']}.md"] = fm + "\n" + AVISO_MD.format(fuente=r["fuente"]) + "\n\n" + r["cuerpo"] + pie_subagente(r)
    orquestador = next((r for r in roles if r["principal"]), None)
    for f in flujos:
        fm = ["---", f"description: {yaml_escalar(f['description'])}"]
        if f["argumento"] and not f["argumento"].startswith("(sin"):
            fm.append(f"argument-hint: {yaml_escalar(f['argumento'])}")
        fm.append("---")
        nota = ""
        if orquestador:
            nota = (
                "\n> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). "
                "Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, "
                "dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; "
                "los revisores de F4 pueden ir en paralelo.\n"
            )
        salida[f"{base}/commands/{f['name']}.md"] = "\n".join(fm) + "\n" + AVISO_MD.format(fuente=f["fuente"]) + "\n" + nota + "\n" + cuerpo_flujo(f, "$ARGUMENTS")
    for s in skills:
        for archivo in s["archivos"]:
            rel = archivo.relative_to(s["carpeta"]).as_posix()
            salida[f"{base}/skills/{s['name']}/{rel}"] = archivo.read_bytes()
    hooks_src = raiz / ".agents" / "adaptadores" / "claude" / "hooks"
    if hooks_src.is_dir():
        for archivo in sorted(p for p in hooks_src.rglob("*") if p.is_file() and "__pycache__" not in p.parts and p.suffix != ".pyc"):
            rel = archivo.relative_to(hooks_src).as_posix()
            salida[f"{base}/hooks/{rel}"] = archivo.read_bytes()
    return salida


GENERADORES = {"claude": gen_claude}


# ---------------------------------------------------------------------------
# Escritura / verificación
# ---------------------------------------------------------------------------


def a_bytes(v) -> bytes:
    return v if isinstance(v, bytes) else v.encode("utf-8")


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--check", action="store_true", help="no escribe; falla si algo está desactualizado")
    ap.add_argument("--destinos", help="lista separada por comas (por defecto, la de agentes.json)")
    args = ap.parse_args()

    raiz = raiz_repo()
    cfg = cargar_config(raiz)
    destinos = args.destinos.split(",") if args.destinos else cfg["destinos"]
    for d in destinos:
        if d not in GENERADORES:
            raise SystemExit(f"Destino desconocido: {d}. Opciones: {', '.join(GENERADORES)}")

    roles, flujos, skills = leer_roles(raiz), leer_flujos(raiz), leer_skills_dominio(raiz)
    salida: dict[str, str | bytes] = {}
    salida.update(gen_agents_md(raiz, roles, flujos, skills, cfg))
    for d in destinos:
        salida.update(GENERADORES[d](raiz, roles, flujos, skills, cfg))

    ruta_manifiesto = raiz / MANIFIESTO
    previos = set(json.loads(ruta_manifiesto.read_text(encoding="utf-8"))) if ruta_manifiesto.exists() else set()
    nuevos = set(salida)
    sobrantes = sorted(p for p in previos - nuevos if (raiz / p).exists())

    distintos = [p for p, c in sorted(salida.items()) if not (raiz / p).exists() or (raiz / p).read_bytes() != a_bytes(c)]

    if args.check:
        if distintos or sobrantes:
            print("✗ Adaptadores desactualizados. Corré: python3 scripts/agentes/generar.py", file=sys.stderr)
            for p in distintos[:30]:
                print(f"  distinto: {p}", file=sys.stderr)
            for p in sobrantes[:30]:
                print(f"  sobrante: {p}", file=sys.stderr)
            return 1
        print(f"✓ Adaptadores al día ({len(salida)} archivos, destinos: {', '.join(destinos)}).")
        return 0

    for p in distintos:
        destino = raiz / p
        destino.parent.mkdir(parents=True, exist_ok=True)
        destino.write_bytes(a_bytes(salida[p]))
        if p.endswith((".sh", ".py")) and "/hooks/" in p:
            destino.chmod(0o755)
    for p in sobrantes:
        (raiz / p).unlink()
        carpeta = (raiz / p).parent
        while carpeta != raiz and carpeta.is_dir() and not any(carpeta.iterdir()):
            carpeta.rmdir()
            carpeta = carpeta.parent
    ruta_manifiesto.write_text(json.dumps(sorted(nuevos), ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    print(f"✓ Generados {len(salida)} archivos ({len(distintos)} actualizados, {len(sobrantes)} eliminados). Destinos: {', '.join(destinos)}.")
    print(f"  Roles: {len(roles)} · Flujos: {len(flujos)} · Skills de dominio: {len(skills)}")
    return 0


if __name__ == "__main__":
    os.umask(0o022)
    sys.exit(main())
