#!/usr/bin/env python3
"""Exige la revisión de los agentes especialistas (F4) antes de integrar una tarea a main.

Uso: revision.py <ID>      # en el worktree de la rama; salida 7 si falta

Vale para las ramas tarea/<ID> que cambian código (backend/, frontend/ o config/). Pide
docs/tareas/<ID>/04-revision.md commiteado, con una línea «Revisores: alcance, datos, …» que nombre a los que
revisaron de verdad: «alcance» siempre, «datos» si hay migraciones y los de POR_RUTA cuando cambia código de
dinero, pagos, fiscal o seguridad (.agents/ORQUESTADOR.md §6).
T-PC5-05, 07, 08 y 11 entraron sin F4 el 2026-12-15 y en la 08 el Cajero podía bajar DNI y CUIT de clientes.
"""
from __future__ import annotations

import re
import subprocess
import sys

ROLES = {"alcance", "caja", "datos", "dinero", "fiscal", "pagos", "pruebas", "rendimiento", "seguridad"}
# Segunda mirada obligatoria donde un error cuesta plata o abre datos. Las pruebas (_test.go) no cuentan.
POR_RUTA = [
    (re.compile(r"backend/internal/shared/dinero/"), {"dinero", "pruebas"}),
    (re.compile(r"backend/internal/pagos/"), {"pagos", "pruebas"}),
    (re.compile(r"backend/internal/fiscal/"), {"fiscal", "pruebas"}),
    (re.compile(r"backend/internal/shared/(cifrado|permisos|usuarios|sesion)/"), {"seguridad"}),
]
RE_REVISORES = re.compile(r"^[\s*_>|-]*Revisores\b[^:|\n]*[:|](.*)$", re.I | re.M)


def faltan(archivos: list[str], texto: str) -> set[str] | None:
    """Revisores que faltan; None si la rama no cambia código y no hace falta revisión."""
    if not any(a.startswith(("backend/", "frontend/", "config/")) for a in archivos):
        return None
    pedidos = {"alcance"} | ({"datos"} if any(re.match(r"backend/migrations/\d{4}_.+\.sql$", a) for a in archivos) else set())
    for a in archivos:
        if not a.endswith("_test.go"):
            for ruta, roles in POR_RUTA:
                if ruta.match(a):
                    pedidos |= roles
    nombrados = {r for linea in RE_REVISORES.findall(texto) for r in re.findall(r"[a-z]+", linea.lower()) if r in ROLES}
    return pedidos - nombrados


def main() -> int:
    if len(sys.argv) != 2:
        print(__doc__)
        return 2
    id_ = sys.argv[1]
    ruta = f"docs/tareas/{id_}/04-revision.md"
    archivos = subprocess.run(["git", "diff", "--name-only", "main...HEAD"], capture_output=True, text=True, check=True).stdout.splitlines()
    r = subprocess.run(["git", "show", f"HEAD:{ruta}"], capture_output=True, text=True)
    sin = faltan(archivos, r.stdout if r.returncode == 0 else "")
    if not sin:
        return 0
    print(f"{id_} no se puede integrar sin revisión: en {ruta} falta(n) {', '.join(sorted(sin))}.\n"
          "Corré F4 (.agents/ORQUESTADOR.md §6) con subagentes revisores, corregí lo que marquen y dejá en el archivo la línea "
          "«Revisores: alcance, …» con los que revisaron de verdad. No la escribas sin haberlos lanzado.", file=sys.stderr)
    return 7


if __name__ == "__main__":
    sys.exit(main())
