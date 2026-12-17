#!/usr/bin/env python3
"""Qué specs de Playwright corre la verificación (F5) de una tarea de pantalla.

Uso: specs_afectadas.py <commit-base> [<ID de tarea>]

Imprime `TODAS` (hay que correr la suite entera) o las specs, separadas por
espacios, listas para `make test-e2e SPEC="…"`. Decisión del Dueño (2026-12-17):
en una pantalla la suite entera ya no se corre en F5; la corre el CI en cada
main que sube `carril.sh integrar` y el cierre de etapa.

Suma:
  - las specs que el diff cambia;
  - las que nombran `02-plan.md` y `03-implementacion.md` de la tarea;
  - las de la misma familia que cada archivo cambiado (por palabra del nombre:
    `components/clientes/Lista.svelte` → `caja-clientes`, `clientes-vencido`).
Da `TODAS` si el diff toca algo compartido por toda la interfaz (teclado,
marco, cliente de la API, estilos, configuración, ayudas de e2e, backend) o un
archivo de la interfaz que no tiene ninguna spec de su familia.
"""
import re
import subprocess
import sys
from pathlib import Path

# El árbol donde se corre (el worktree del carril), no donde vive el script.
RAIZ = Path(subprocess.run(["git", "rev-parse", "--show-toplevel"], capture_output=True, text=True).stdout.strip() or ".")
E2E = "frontend/e2e"

# Compartido por toda la interfaz: si cambia, la suite entera.
NUCLEO = (
    "frontend/src/teclado/",
    "frontend/src/components/marco/",
    "frontend/src/App.svelte",
    "frontend/src/main.ts",
    "frontend/src/app.css",
    "frontend/src/lib/api.ts",
    "frontend/src/stores/conexion.",
    "frontend/src/stores/ruta.",
    "frontend/package.json",
    "frontend/pnpm-lock.yaml",
    "frontend/vite.config.ts",
    "frontend/playwright.config.ts",
    "frontend/index.html",
    "config/",
    "backend/",
)
# Palabras que no dicen de qué pantalla es un archivo.
GENERICAS = {"frontend", "src", "components", "views", "lib", "stores", "svelte", "test",
             "modal", "panel", "aviso", "indicador", "index", "tipos", "util", "utils", "e2e"}
SIN_EFECTO = re.compile(r"(\.test\.ts|\.md|\.png|\.json)$")


def palabras(ruta: str) -> set[str]:
    partes = re.split(r"[/._\-]+", re.sub(r"([a-z])([A-Z])", r"\1 \2", ruta).replace(" ", "-"))
    return {p.lower() for p in partes if len(p) >= 4 and p.lower() not in GENERICAS}


def de_la_familia(archivo: str, specs: list[str]) -> list[str]:
    ps = palabras(archivo)
    out = []
    for s in specs:
        trozos = Path(s).name.removesuffix(".spec.ts").split("-")
        if any(t.startswith(p) or p.startswith(t) and len(t) >= 4 for p in ps for t in trozos):
            out.append(s)
    return out


def calcular(cambiados: list[str], todas: list[str], textos_plan: str,
             solo_agrega: set[str] = frozenset(), importadores=lambda a: []) -> str | list[str]:
    """`solo_agrega`: archivos del diff sin líneas borradas ni cambiadas.
    `importadores(a)`: archivos de frontend/src que importan a `a`."""
    elegidas: set[str] = set()
    for a in cambiados:
        if a.startswith(E2E + "/"):
            if a.endswith(".spec.ts"):
                if a in todas:
                    elegidas.add(a)
                continue
            if a.endswith(".ts") and a in solo_agrega:
                continue  # ayuda nueva: la usan las specs del diff, que ya están
            return "TODAS"  # ayudas cambiadas, servidor.sh, paralelo.sh: las usan todas
        if a.startswith("backend/") and a.endswith("_test.go"):
            continue
        if any(a.startswith(n) for n in NUCLEO):
            return "TODAS"
        if not a.startswith("frontend/src/") or SIN_EFECTO.search(a):
            continue
        fam = de_la_familia(a, todas)
        if not fam:
            # Sin familia propia (lib/whatsapp.ts): la de quien lo importa, un nivel.
            for imp in importadores(a):
                if any(imp.startswith(n) for n in NUCLEO):
                    return "TODAS"
                fam += de_la_familia(imp, todas)
        if not fam:
            return "TODAS"
        elegidas.update(fam)
    for m in re.findall(r"e2e/([\w.-]+\.spec\.ts)", textos_plan):
        s = f"{E2E}/{m}"
        if s in todas:
            elegidas.add(s)
    return sorted(elegidas)


def main(argv: list[str]) -> int:
    if len(argv) not in (2, 3):
        print(__doc__.strip().splitlines()[2], file=sys.stderr)
        return 2
    base = argv[1]
    r = subprocess.run(["git", "diff", "--name-only", base], cwd=RAIZ, capture_output=True, text=True)
    if r.returncode != 0:
        print(r.stderr.strip(), file=sys.stderr)
        return 2
    cambiados = [l for l in r.stdout.splitlines() if l]
    todas = sorted(f"{E2E}/{p.name}" for p in (RAIZ / E2E).glob("*.spec.ts"))
    r2 = subprocess.run(["git", "diff", "--numstat", base], cwd=RAIZ, capture_output=True, text=True)
    solo_agrega = {c[2] for c in (l.split("\t") for l in r2.stdout.splitlines()) if len(c) == 3 and c[1] == "0"}

    def importadores(a: str) -> list[str]:
        nombre = Path(a).name.split(".")[0]
        patron = re.compile(r"""from\s+['"][^'"]*/""" + re.escape(nombre) + r"""(\.svelte)?(\.ts|\.js)?['"]""")
        out = []
        for p in (RAIZ / "frontend/src").rglob("*"):
            if p.suffix in (".ts", ".svelte") and not p.name.endswith(".test.ts"):
                rel = p.relative_to(RAIZ).as_posix()
                if rel != a and patron.search(p.read_text(encoding="utf-8", errors="replace")):
                    out.append(rel)
        return out

    textos = ""
    if len(argv) == 3:
        for n in ("02-plan.md", "03-implementacion.md"):
            p = RAIZ / "docs/tareas" / argv[2] / n
            if p.exists():
                textos += p.read_text(encoding="utf-8")
    res = calcular(cambiados, todas, textos, solo_agrega, importadores)
    if res == "TODAS":
        print("TODAS")
    else:
        # Sin specs (cambio solo de documentación o de pruebas unitarias): nada que correr.
        print(" ".join(Path(s).relative_to("frontend").as_posix() for s in res))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
