#!/usr/bin/env python3
"""Reservas compartidas entre carriles (worktrees) que trabajan tareas a la vez.

Dos tareas en paralelo no pueden tomar el mismo número de ADR o propuesta,
ni tocar a la vez una zona caliente (la pantalla de caja, el teclado, atajos.json).
Las reservas viven en el directorio común de git (lo comparten todos los worktrees,
no se versionan y no dan conflictos de merge).

Uso:
  reservar.py numero adr|propuesta <ID>             # imprime el número reservado (0031)
  reservar.py numero migracion <ID>                 # el que sigue en ESTE árbol, sin reservar: el definitivo
                                                    # lo pone carril.sh integrar (migraciones.py)
  reservar.py zona tomar <zona> <ID>                # exit 3 si la tiene otra tarea
  reservar.py zona soltar <zona> <ID>
  reservar.py liberar <ID>                          # suelta zonas y números sin usar de <ID>
  reservar.py listar [--json]

Zonas conocidas (ver .agents/ORQUESTADOR.md §11): caja, cobro, config-atajos, plan, pantalla-<nombre>.
"""
from __future__ import annotations

import argparse
import fcntl
import json
import re
import subprocess
import sys
from contextlib import contextmanager
from datetime import datetime
from pathlib import Path

CARPETAS = {
    "migracion": ("backend/migrations", re.compile(r"^(\d{4})_.+\.sql$")),
    "adr": ("docs/decisiones", re.compile(r"^(\d{4})-.+\.md$")),
    "propuesta": ("docs/propuestas", re.compile(r"^(\d{4})-.+\.md$")),
}


def git(*args: str, cwd: Path | None = None) -> str:
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True, check=True).stdout


def dir_comun() -> Path:
    return Path(git("rev-parse", "--path-format=absolute", "--git-common-dir").strip())


@contextmanager
def reservas():
    base = dir_comun()
    archivo = base / "pos-reservas.json"
    with open(base / "pos-reservas.lock", "a+") as candado:
        fcntl.flock(candado, fcntl.LOCK_EX)
        datos = json.loads(archivo.read_text()) if archivo.exists() else {}
        datos.setdefault("numeros", {k: {} for k in CARPETAS})
        datos.setdefault("zonas", {})
        yield datos
        tmp = archivo.with_suffix(".tmp")
        tmp.write_text(json.dumps(datos, ensure_ascii=False, indent=2))
        tmp.replace(archivo)


def numeros_usados(tipo: str) -> set[int]:
    """Números de <tipo> en todas las ramas locales y en los árboles de todos los worktrees."""
    carpeta, patron = CARPETAS[tipo]
    usados: set[int] = set()
    ramas = git("for-each-ref", "--format=%(refname)", "refs/heads").split()
    for rama in ramas:
        for linea in git("ls-tree", "--name-only", rama, carpeta + "/").splitlines():
            m = patron.match(Path(linea).name)
            if m:
                usados.add(int(m.group(1)))
    for bloque in git("worktree", "list", "--porcelain").split("\n\n"):
        m = re.match(r"worktree (.+)", bloque)
        if not m:
            continue
        d = Path(m.group(1)) / carpeta
        if d.is_dir():
            for p in d.iterdir():
                mm = patron.match(p.name)
                if mm:
                    usados.add(int(mm.group(1)))
    return usados


def siguiente_migracion(carpeta: Path) -> int:
    patron = CARPETAS["migracion"][1]
    return max((int(m.group(1)) for p in carpeta.iterdir() if (m := patron.match(p.name))), default=0) + 1


def cmd_numero(tipo: str, tarea: str) -> int:
    if tipo == "migracion":
        print(f"{siguiente_migracion(Path(git('rev-parse', '--show-toplevel').strip()) / CARPETAS[tipo][0]):04d}")
        return 0
    with reservas() as datos:
        res = datos["numeros"].setdefault(tipo, {})
        ocupados = numeros_usados(tipo) | {int(n) for n in res}
        n = max(ocupados, default=0) + 1
        res[f"{n:04d}"] = {"tarea": tarea, "fecha": datetime.now().isoformat(timespec="seconds")}
    print(f"{n:04d}")
    return 0


def cmd_zona(accion: str, zona: str, tarea: str) -> int:
    with reservas() as datos:
        actual = datos["zonas"].get(zona)
        if accion == "tomar":
            if actual and actual["tarea"] != tarea:
                print(f"La zona '{zona}' la tiene {actual['tarea']} desde {actual['fecha']}.", file=sys.stderr)
                return 3
            datos["zonas"][zona] = {"tarea": tarea, "fecha": datetime.now().isoformat(timespec="seconds")}
            print(f"Zona '{zona}' tomada por {tarea}.")
        else:
            if actual and actual["tarea"] == tarea:
                del datos["zonas"][zona]
                print(f"Zona '{zona}' liberada.")
    return 0


def cmd_liberar(tarea: str) -> int:
    with reservas() as datos:
        for zona in [z for z, v in datos["zonas"].items() if v["tarea"] == tarea]:
            del datos["zonas"][zona]
        # Un número ya usado queda tomado por su archivo en la rama; la reserva sobra.
        for res in datos["numeros"].values():
            for n in [n for n, v in res.items() if v["tarea"] == tarea]:
                del res[n]
    print(f"Reservas de {tarea} liberadas.")
    return 0


def cmd_listar(como_json: bool) -> int:
    with reservas() as datos:
        copia = json.loads(json.dumps(datos))
    if como_json:
        print(json.dumps(copia, ensure_ascii=False, indent=2))
        return 0
    zonas = copia["zonas"]
    print("Zonas: " + (", ".join(f"{z} → {v['tarea']}" for z, v in zonas.items()) or "libres"))
    for tipo, res in copia["numeros"].items():
        if res:
            print(f"{tipo}: " + ", ".join(f"{n} → {v['tarea']}" for n, v in sorted(res.items())))
    return 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = ap.add_subparsers(dest="cmd", required=True)
    p = sub.add_parser("numero")
    p.add_argument("tipo", choices=sorted(CARPETAS))
    p.add_argument("tarea")
    p = sub.add_parser("zona")
    p.add_argument("accion", choices=["tomar", "soltar"])
    p.add_argument("zona")
    p.add_argument("tarea")
    p = sub.add_parser("liberar")
    p.add_argument("tarea")
    p = sub.add_parser("listar")
    p.add_argument("--json", action="store_true")
    a = ap.parse_args()
    if a.cmd == "numero":
        return cmd_numero(a.tipo, a.tarea.upper())
    if a.cmd == "zona":
        return cmd_zona(a.accion, a.zona, a.tarea.upper())
    if a.cmd == "liberar":
        return cmd_liberar(a.tarea.upper())
    return cmd_listar(a.json)


if __name__ == "__main__":
    sys.exit(main())
