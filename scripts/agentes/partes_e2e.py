#!/usr/bin/env python3
"""Reparte las specs de Playwright en partes que tardan parecido.

`--shard` de Playwright corta por cantidad de pruebas y una parte tardaba 8 minutos más que otra. Acá se corta por lo que
tardó cada spec (frontend/e2e/duraciones.json), en tramos seguidos: dentro de una parte el orden es el de siempre.
Las specs salen de la carpeta, no del archivo: una nueva entra igual, con la duración del medio.

Uso:
  partes_e2e.py <N> <i>                 specs de la parte i de N, separadas por espacios (rutas desde frontend/)
  partes_e2e.py --medir <salida>…       rehace duraciones.json con las salidas «list» de una corrida completa
"""
from __future__ import annotations

import json
import re
import statistics
import sys
from pathlib import Path

E2E = Path(__file__).resolve().parents[2] / "frontend" / "e2e"
DURACIONES = E2E / "duraciones.json"
SEGUNDOS = {"ms": 0.001, "s": 1, "m": 60}
PRUEBA = re.compile(r"^\s+\S+\s+\d+ \[\w+\] › (e2e/[\w.-]+\.spec\.ts):\d+:\d+ › .*\((\d+(?:\.\d+)?)(ms|s|m)\)\s*$")


# Lo que Playwright toma como prueba, y los nombres que sirven tal cual como filtro (es una expresión regular).
ES_PRUEBA = re.compile(r"\.(spec|test)\.[cm]?[jt]sx?$")
NOMBRE = re.compile(r"^e2e/[\w/-][\w./-]*\.spec\.ts$")


def specs(carpeta: Path = E2E) -> list[str]:
    todas = sorted(f"e2e/{p.relative_to(carpeta).as_posix()}" for p in carpeta.rglob("*") if ES_PRUEBA.search(p.name))
    if raras := [s for s in todas if not NOMBRE.match(s)]:
        raise ValueError(f"usá letras, números, guiones y .spec.ts en el nombre, o quedan sin correr: {', '.join(raras)}")
    return todas


def repartir(todas: list[str], duraciones: dict[str, float], partes: int) -> list[list[str]]:
    """Corta la lista en `partes` tramos seguidos, ninguno vacío, con el más largo lo más corto posible."""
    if not 1 <= partes <= len(todas):
        raise ValueError(f"no se pueden armar {partes} partes con {len(todas)} specs")
    conocidas = [duraciones[s] for s in todas if s in duraciones]
    medio = statistics.median(conocidas) if conocidas else 1
    acumulado = [0.0]
    for s in todas:
        acumulado.append(acumulado[-1] + duraciones.get(s, medio))
    n = len(todas)
    # mejor[j]: (duración del tramo más largo, cortes) al partir las primeras j specs en k tramos.
    mejor = {j: (acumulado[j], [j]) for j in range(1, n + 1)}
    for k in range(2, partes + 1):
        mejor = {
            j: min((max(mejor[i][0], acumulado[j] - acumulado[i]), mejor[i][1] + [j]) for i in range(k - 1, j))
            for j in range(k, n + 1)
        }
    cortes = [0, *mejor[n][1]]
    return [todas[a:b] for a, b in zip(cortes, cortes[1:])]


def medir(salidas: list[str]) -> dict[str, float]:
    total: dict[str, float] = {}
    for texto in salidas:
        for renglon in texto.splitlines():
            if m := PRUEBA.match(renglon):
                total[m[1]] = total.get(m[1], 0) + float(m[2]) * SEGUNDOS[m[3]]
    return {s: round(t, 1) for s, t in sorted(total.items())}


def main(args: list[str]) -> int:
    if len(args) > 1 and args[0] == "--medir":
        d = medir([Path(a).read_text(encoding="utf-8") for a in args[1:]])
        if not d:
            print("partes_e2e: esas salidas no tienen pruebas con su duración.", file=sys.stderr)
            return 1
        DURACIONES.write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        print(f"{DURACIONES.name}: {len(d)} specs, {sum(d.values()):.0f} s en total")
        return 0
    if len(args) != 2 or not all(a.isdigit() for a in args) or not 1 <= int(args[1]) <= int(args[0]):
        print(__doc__, file=sys.stderr)
        return 2
    try:
        partes = repartir(specs(), json.loads(DURACIONES.read_text(encoding="utf-8")), int(args[0]))
    except ValueError as e:
        print(f"partes_e2e: {e}", file=sys.stderr)
        return 1
    print(" ".join(partes[int(args[1]) - 1]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
