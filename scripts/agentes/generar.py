#!/usr/bin/env python3
"""Genera los adaptadores de cada herramienta a partir del núcleo neutral (.agents/).

Fuentes (se editan a mano):
  CLAUDE.md                     reglas del proyecto
  .agents/ORQUESTADOR.md        protocolo
  .agents/roles/*.md            subagentes neutrales
  .agents/flujos/*.md           comandos neutrales
  .agents/skills/<skill>/       skills de dominio (formato Agent Skills)
  .agents/adaptadores/claude/   hooks del plugin de Claude Code
  .agents/config/agentes.json   mapeo de modelos y herramientas

Salidas (NO se editan: se regeneran):
  AGENTS.md                               Codex, Antigravity, Cursor, Gemini y otros
  .agents/agents/*.md                     subagentes de Antigravity
  .agents/skills/pos-<flujo>/SKILL.md     comandos como skills (Antigravity /pos-…, Codex $pos-…, Gemini)
  plugins/pos/…                           plugin de Claude Code (agentes, comandos, skills, hooks)
  .claude-plugin/marketplace.json         marketplace local para instalar el plugin
  .codex/agents/*.toml                    subagentes de Codex
  .gemini/agents/*.md, .gemini/commands/pos/*.toml, .gemini/settings.json

Uso:
  python3 scripts/agentes/generar.py            # genera / actualiza
  python3 scripts/agentes/generar.py --check    # solo verifica que esté al día (para pre-commit y CI)
  python3 scripts/agentes/generar.py --destinos claude,antigravity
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
AVISO_TOML = "# GENERADO por scripts/agentes/generar.py desde {fuente}. No editar a mano."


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


ORDEN_FLUJOS = ["tarea", "siguiente", "retomar", "analizar", "planificar", "implementar", "revisar", "verificar",
                "cerrar", "corregir", "migracion", "decision", "proponer-cambio", "persona", "trazabilidad", "estado", "cierre-etapa"]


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
    """Skills escritas a mano (todas las de .agents/skills que no empiezan con 'pos-')."""
    skills = []
    base = raiz / ".agents" / "skills"
    for carpeta in sorted(p for p in base.iterdir() if p.is_dir()):
        if carpeta.name.startswith("pos-"):
            continue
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
- Reglas del proyecto: `CLAUDE.md` (copia en `AGENTS.md`). Protocolo: `.agents/ORQUESTADOR.md`.
- Antes de trabajar, leé estas skills:
{skills}
- Registro de la tarea: `docs/tareas/<ID>/` (plantillas en `.agents/plantillas/`).
- {edita}
- Hallazgos de revisión con el formato de `.agents/ORQUESTADOR.md` §7.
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
    reglas = (raiz / cfg["rutas"]["reglas"]).read_text(encoding="utf-8") if (raiz / cfg["rutas"]["reglas"]).exists() else "(falta CLAUDE.md)\n"
    filas_flujos = "\n".join(
        f"| `{f['name']}` | {resumen(f['description'])} | `/pos-{f['name']}` | `$pos-{f['name']}` | `/pos:{f['name']}` |"
        for f in flujos
    )
    filas_roles = "\n".join(
        f"| `{r['name']}` | {'edita' if r['modo'] == 'edita' else 'solo lectura'} | {resumen(r['description'])} |" for r in roles
    )
    filas_skills = "\n".join(f"| `{s['name']}` | {resumen(s['description'])} |" for s in skills)
    contenido = f"""<!-- GENERADO por scripts/agentes/generar.py desde CLAUDE.md y .agents/. No editar a mano: editá las fuentes y regenerá. -->
# AGENTS.md — POS a medida

Instrucciones para **cualquier agente de código** (Codex, Antigravity, Cursor, Gemini CLI, Copilot, OpenCode…). Claude Code lee `CLAUDE.md` y el plugin `pos`. Las reglas son las mismas: la sección "Reglas del proyecto" de abajo es copia exacta de `CLAUDE.md`.

## Cómo se trabaja en este repositorio

1. **Una tarea del plan por sesión**, con el protocolo de `.agents/ORQUESTADOR.md` (leelo completo antes de empezar). Fases: contexto → análisis → plan (🛑 aprobación) → pruebas primero → implementación → revisión → verificación → documentación → cierre (🛑 aprobación).
2. **Comandos** (flujos). Cada uno está en `.agents/flujos/<nombre>.md`; también como skill `pos-<nombre>`:

| Flujo | Para qué | Antigravity | Codex | Claude Code |
| :--- | :--- | :--- | :--- | :--- |
{filas_flujos}

   En Gemini CLI: `/pos:<nombre>`. En cualquier otra herramienta: pedí "seguí `.agents/flujos/<nombre>.md` con <argumento>".
3. **Roles / subagentes** (`.agents/roles/`). Si tu herramienta tiene subagentes, delegá en ellos; si no, trabajá en modo secuencial (anunciando `▶ Rol: <rol>` y leyendo su archivo):

| Rol | Edita | Qué hace |
| :--- | :--- | :--- |
{filas_roles}

4. **Skills de dominio** (`.agents/skills/<skill>/SKILL.md`, formato Agent Skills). Leé las que apliquen antes de programar:

| Skill | Tema |
| :--- | :--- |
{filas_skills}

5. **Registro** de cada tarea en `docs/tareas/<ID>/` (`ESTADO.md` es el traspaso entre agentes y herramientas).
6. **Guardarraíles** antes de cerrar: `python3 scripts/agentes/guardarrailes.py --base <commit-base>`; trazabilidad: `python3 scripts/agentes/trazabilidad.py --tarea <ID>`; estado del plan: `python3 scripts/agentes/estado.py`.
7. **Nunca**: editar `docs/analisis-funcional.md` (se propone en `docs/propuestas/`), ampliar el alcance, saltear una parada, `git push` sin pedido, secretos en repo/logs.

---

## Reglas del proyecto (copia de `CLAUDE.md`)

<!-- inicio CLAUDE.md -->
{reglas.rstrip()}
<!-- fin CLAUDE.md -->
"""
    return {"AGENTS.md": contenido}


def gen_antigravity(raiz: Path, roles, flujos, skills, cfg) -> dict[str, str]:
    salida: dict[str, str] = {}
    ag = cfg["antigravity"]
    for r in roles:
        herramientas = list(ag["herramientas"][r["modo"]])
        if r["web"]:
            herramientas += [h for h in ag["herramientas"].get("web", []) if h not in herramientas]
        fm = [
            "---",
            f"name: {r['name']}",
            f"description: {yaml_escalar(r['description'])}",
            "tools:",
            *[f"  - {h}" for h in herramientas],
            f"mainAgent: {'true' if r['principal'] else 'false'}",
            f"subagent: {'false' if r['principal'] else 'true'}",
            f"model: {ag['modelos'][r['nivel']]}",
            f"commandExecutionPolicy: {ag['commandExecutionPolicy'][r['modo']]}",
        ]
        if r["skills"]:
            fm += ["skills:", *[f"  - skills/{s}" for s in r["skills"]]]
        fm.append("---")
        salida[f".agents/agents/{r['name']}.md"] = "\n".join(fm) + "\n" + AVISO_MD.format(fuente=r["fuente"]) + "\n\n" + r["cuerpo"] + pie_subagente(r)
    # Flujos como skills (sirven para Antigravity, Codex y Gemini, que leen .agents/skills)
    for f in flujos:
        nombre = f"pos-{f['name']}"
        desc = f"{f['description']} Se invoca a pedido: /{nombre} (Antigravity), ${nombre} (Codex)."
        if len(desc) > 1024:
            desc = desc[:1020] + "…"
        argumento = f["argumento"] or "(sin argumento)"
        cuerpo = cuerpo_flujo(f, "<argumento>")
        salida[f".agents/skills/{nombre}/SKILL.md"] = (
            f"---\nname: {nombre}\ndescription: {yaml_escalar(desc)}\n---\n"
            + AVISO_MD.format(fuente=f["fuente"])
            + f"\n\n> **Argumento:** {argumento}. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).\n\n"
            + cuerpo
        )
    return salida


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


def toml_cadena_multilinea(texto: str) -> str:
    if "'''" not in texto:
        return "'''\n" + texto + "'''"
    esc = texto.replace("\\", "\\\\").replace('"""', '\\"\\"\\"')
    return '"""\n' + esc + '"""'


def gen_codex(raiz: Path, roles, flujos, skills, cfg) -> dict[str, str]:
    salida = {}
    esfuerzo = cfg["codex"]["esfuerzo"]
    for r in roles:
        if r["principal"]:
            continue
        instrucciones = r["cuerpo"] + pie_subagente(r)
        salida[f".codex/agents/{r['name']}.toml"] = (
            AVISO_TOML.format(fuente=r["fuente"])
            + "\n"
            + f"name = {json.dumps(r['name'])}\n"
            + f"description = {json.dumps(r['description'], ensure_ascii=False)}\n"
            + f"model_reasoning_effort = {json.dumps(esfuerzo[r['nivel']])}\n"
            + f"developer_instructions = {toml_cadena_multilinea(instrucciones)}\n"
        )
    return salida


def gen_gemini(raiz: Path, roles, flujos, skills, cfg) -> dict[str, str]:
    salida = {}
    gm = cfg["gemini"]
    for r in roles:
        if r["principal"]:
            continue
        fm = "\n".join(
            [
                "---",
                f"name: {r['name']}",
                f"description: {yaml_escalar(r['description'])}",
                f"model: {gm['modelos'][r['nivel']]}",
                "---",
            ]
        )
        salida[f".gemini/agents/{r['name']}.md"] = fm + "\n" + AVISO_MD.format(fuente=r["fuente"]) + "\n\n" + r["cuerpo"] + pie_subagente(r)
    for f in flujos:
        prompt = cuerpo_flujo(f, "{{args}}")
        salida[f".gemini/commands/pos/{f['name']}.toml"] = (
            AVISO_TOML.format(fuente=f["fuente"])
            + "\n"
            + f"description = {json.dumps(f['description'], ensure_ascii=False)}\n"
            + f"prompt = {toml_cadena_multilinea(prompt)}\n"
        )
    # settings.json: que Gemini lea AGENTS.md (se fusiona con lo que ya exista)
    ruta = raiz / ".gemini" / "settings.json"
    actual = {}
    if ruta.exists():
        try:
            actual = json.loads(ruta.read_text(encoding="utf-8"))
        except json.JSONDecodeError:
            actual = {}
    ctx = actual.setdefault("context", {})
    nombres = ctx.get("fileName", [])
    if isinstance(nombres, str):
        nombres = [nombres]
    if "AGENTS.md" not in nombres:
        nombres = ["AGENTS.md", *nombres]
    ctx["fileName"] = nombres
    salida[".gemini/settings.json"] = json.dumps(actual, ensure_ascii=False, indent=2) + "\n"
    return salida


GENERADORES = {
    "claude": gen_claude,
    "antigravity": gen_antigravity,
    "codex": gen_codex,
    "gemini": gen_gemini,
}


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
    # Las skills pos-* las necesitan Antigravity, Codex y Gemini: se generan si hay alguno de ellos
    if any(d in destinos for d in ("antigravity", "codex", "gemini")):
        ag = gen_antigravity(raiz, roles, flujos, skills, cfg)
        if "antigravity" not in destinos:
            ag = {k: v for k, v in ag.items() if k.startswith(".agents/skills/")}
        salida.update(ag)
    for d in destinos:
        if d == "antigravity":
            continue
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
