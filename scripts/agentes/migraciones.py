#!/usr/bin/env python3
"""Número definitivo de las migraciones de una rama: se asigna al integrar, no al planificar.

Mientras se trabaja, cada rama usa el número que sigue en su propio árbol (`reservar.py numero migracion`),
aunque otro carril use el mismo: el runner no admite huecos y así `make test` funciona sin esperar a nadie.
`carril.sh integrar`, con main ya adentro de la rama y el candado `main` tomado, llama a este script: si las
migraciones nuevas de la rama no siguen a las de main, las renombra en orden y corrige sus citas. Las de main
no se tocan nunca.

Uso (en el worktree de la rama, limpio y con main adentro):
  migraciones.py renumerar      # renombra, corrige citas y commitea; imprime «0041 → 0043» (nada si no hacía falta)

Citas que corrige, solo en las líneas que agregó la rama:
  - el nombre del archivo sin extensión (0041_merma);
  - «migración 0041», en cualquier archivo;
  - "0041" y «version = 41», solo en backend/migrations/ (en otros lados "0042" puede ser un cupón).
"""
from __future__ import annotations

import os
import re
import subprocess
import sys
from pathlib import Path

CARPETA = "backend/migrations"
RE_MIG = re.compile(r"^(\d{4})_(.+)\.sql$")


def git(*args: str) -> str:
    return subprocess.run(["git", *args], capture_output=True, text=True, check=True).stdout


def en_main() -> list[str]:
    return [Path(n).name for n in git("ls-tree", "--name-only", "main", CARPETA + "/").splitlines() if RE_MIG.match(Path(n).name)]


def de_la_rama() -> list[str]:
    viejas = set(en_main())
    return sorted(n for n in (Path(x).name for x in git("ls-tree", "--name-only", "HEAD", CARPETA + "/").splitlines())
                  if RE_MIG.match(n) and n not in viejas)


def plan(main: list[str], rama: list[str]) -> dict[str, str]:
    """{nombre viejo: nombre nuevo} de las migraciones de la rama que no siguen a las de main."""
    ultimo = max((int(n[:4]) for n in main), default=0)
    nuevos = {n: f"{ultimo + i:04d}{n[4:]}" for i, n in enumerate(sorted(rama), 1)}
    return {v: n for v, n in nuevos.items() if v != n}


def corregir_linea(linea: str, cambios: dict[str, str], en_migraciones: bool) -> str:
    """Aplica todos los cambios a la vez (con 0041→0042 y 0042→0043 no se encadenan)."""
    nombres = {v[:-4]: n[:-4] for v, n in cambios.items()}
    numeros = {v[:4]: n[:4] for v, n in cambios.items()}
    alt = "|".join(numeros)
    linea = re.sub(r"(?<!\d)(?:" + "|".join(map(re.escape, nombres)) + r")(?![a-z0-9_])", lambda m: nombres[m.group(0)], linea)
    # (?!_): el nombre de archivo ya se corrigió arriba; no se toca dos veces.
    linea = re.sub(rf"(migraci[oó]n\s+(?:la\s+)?[`«\"']?)({alt})(?![\d_])", lambda m: m.group(1) + numeros[m.group(2)], linea, flags=re.I)
    if en_migraciones:
        linea = re.sub(rf"\"({alt})\"", lambda m: f'"{numeros[m.group(1)]}"', linea)
        cortos = {str(int(v)): str(int(n)) for v, n in numeros.items()}
        linea = re.sub(rf"(\bversion\s*(?:=|==|>=|<=|<|>)\s*)({'|'.join(cortos)})\b", lambda m: m.group(1) + cortos[m.group(2)], linea)
    return linea


def lineas_agregadas(ruta: str) -> set[int]:
    res: set[int] = set()
    for m in re.finditer(r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", git("diff", "-U0", "--no-renames", "main", "HEAD", "--", ruta), re.M):
        desde, cuantas = int(m.group(1)), int(m.group(2) or 1)
        res.update(range(desde, desde + cuantas))
    return res


def renumerar() -> int:
    os.chdir(git("rev-parse", "--show-toplevel").strip())
    if git("status", "--porcelain").strip():
        sys.exit("migraciones.py: hay cambios sin commitear.")
    cambios = plan(en_main(), de_la_rama())
    if not cambios:
        return 0
    raiz = Path.cwd()
    for ruta in git("diff", "--name-only", "--no-renames", "--diff-filter=AM", "-z", "main", "HEAD").split("\0"):
        if not ruta:
            continue
        try:
            texto = (raiz / ruta).read_bytes().decode("utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        propias = lineas_agregadas(ruta)
        lineas = texto.split("\n")
        nuevas = [corregir_linea(l, cambios, ruta.startswith(CARPETA + "/")) if i in propias else l for i, l in enumerate(lineas, 1)]
        if nuevas != lineas:
            (raiz / ruta).write_bytes("\n".join(nuevas).encode("utf-8"))
    # En dos pasos: con la misma descripción, 0003_x → 0002_x y 0004_x → 0003_x se pisarían según el orden.
    for viejo in cambios:
        git("mv", f"{CARPETA}/{viejo}", f"{CARPETA}/{viejo}.renumerar")
    for viejo, nuevo in cambios.items():
        git("mv", f"{CARPETA}/{viejo}.renumerar", f"{CARPETA}/{nuevo}")
    git("add", "-u")
    rama = git("rev-parse", "--abbrev-ref", "HEAD").strip()
    m = re.search(r"T-(?:PC[1-6]|AND[1-3]|DIS)-\d{2}", rama)
    resumen = ", ".join(f"{v[:4]} → {n[:4]}" for v, n in sorted(cambios.items()))
    r = subprocess.run(["git", "commit", "-q", "-m", f"{m.group(0) if m else 'Agentes'}: número de migración al integrar ({resumen})"],
                       cwd=raiz, capture_output=True, text=True, env=dict(os.environ, POS_RENUMERAR="1"))
    if r.returncode != 0:
        sys.exit(f"migraciones.py: no pude commitear la renumeración.\n{r.stdout}{r.stderr}")
    print(resumen)
    return 0


if __name__ == "__main__":
    if sys.argv[1:] != ["renumerar"]:
        print(__doc__)
        sys.exit(2)
    sys.exit(renumerar())
