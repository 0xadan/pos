#!/usr/bin/env python3
"""Trazabilidad: qué IDs del documento maestro (RF, RN, CP, HU…) citan las pruebas.

Busca IDs en *_test.go, *.test.ts, *.spec.ts, *.test.js, *.spec.js y *.feature.

Uso:
  trazabilidad.py                    # etapa en curso (la de la primera tarea sin tildar)
  trazabilidad.py --tarea T-PC1-16   # IDs que cita la tarea en el plan
  trazabilidad.py --etapa PC-1       # RF de la etapa + CP de las tareas de la etapa
  trazabilidad.py --id RF-63         # dónde se prueba un ID
  trazabilidad.py --estricto         # código de salida 1 si falta alguno
  trazabilidad.py --md               # salida en Markdown (para pegar en 05-verificacion.md)
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _comun import cargar_config, ids_en, leer_documento, leer_plan, raiz_repo, ruta_cfg, texto_de_id  # noqa: E402

PATRONES = ("*_test.go", "*.test.ts", "*.spec.ts", "*.test.js", "*.spec.js", "*.feature")
IGNORAR = ("node_modules", "dist", ".git", ".claude", "plugins", "vendor")


def indexar_pruebas(raiz: Path) -> dict[str, list[str]]:
    indice: dict[str, list[str]] = {}
    for patron in PATRONES:
        for p in raiz.rglob(patron):
            if any(parte in IGNORAR for parte in p.relative_to(raiz).parts):
                continue
            try:
                texto = p.read_text(encoding="utf-8")
            except (UnicodeDecodeError, OSError):
                continue
            rel = p.relative_to(raiz).as_posix()
            for i in ids_en(texto):
                indice.setdefault(i, [])
                if rel not in indice[i]:
                    indice[i].append(rel)
    return indice


def etapa_incluye(etapa_rf: str, etapa: str) -> bool:
    # "PC-1/PC-3" incluye PC-1 y PC-3; "PC-1/AND-1" incluye ambas
    partes = [x.strip() for x in etapa_rf.replace(",", "/").split("/")]
    return etapa in partes


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    grupo = ap.add_mutually_exclusive_group()
    grupo.add_argument("--tarea")
    grupo.add_argument("--etapa")
    grupo.add_argument("--id")
    ap.add_argument("--estricto", action="store_true")
    ap.add_argument("--md", action="store_true")
    args = ap.parse_args()

    raiz = raiz_repo()
    cfg = cargar_config(raiz)
    tareas = leer_plan(ruta_cfg(raiz, cfg, "plan"))
    doc = leer_documento(ruta_cfg(raiz, cfg, "documento_maestro"))
    indice = indexar_pruebas(raiz)

    if args.id:
        m = re.match(r"^(RNF|RF|RN|CP|HU|CU)-?(\d+)$", args.id.upper())
        if not m:
            print("ID inválido (ej.: RF-63, CP-40).")
            return 1
        i = f"{m.group(1)}-{int(m.group(2)):02d}"
        print(f"{i}: {texto_de_id(doc, i)}")
        en_tareas = [t["id"] for t in tareas if i in t["ids"]]
        print(f"Tareas que lo citan: {', '.join(en_tareas) or '(ninguna)'}")
        archivos = indice.get(i, [])
        print("Pruebas que lo citan:" + ("".join(f"\n  {a}" for a in archivos) if archivos else " (ninguna)"))
        return 0 if archivos or not args.estricto else 1

    if args.tarea:
        t = next((x for x in tareas if x["id"] == args.tarea.upper()), None)
        if not t:
            print(f"No existe la tarea {args.tarea}.")
            return 1
        titulo = f"Trazabilidad de {t['id']} — {t['titulo']}"
        ids = t["ids"]
    else:
        etapa = (args.etapa or next((x["etapa"] for x in tareas if not x["hecha"]), "PC-1")).upper()
        titulo = f"Trazabilidad de la etapa {etapa}"
        ids = [rf for rf, d in doc["RF"].items() if etapa_incluye(d["etapa"], etapa)]
        for t in tareas:
            if t["etapa"] == etapa:
                ids += [i for i in t["ids"] if i not in ids]
        ids = sorted(set(ids), key=lambda x: (x.split("-")[0], int(x.split("-")[1])))

    cubiertos = [i for i in ids if indice.get(i)]
    faltan = [i for i in ids if not indice.get(i)]

    if args.md:
        print(f"### {titulo}\n\n| ID | Qué es | Pruebas |\n| :--- | :--- | :--- |")
        for i in ids:
            archivos = indice.get(i, [])
            celda = "<br>".join(f"`{a}`" for a in archivos[:3]) + (" …" if len(archivos) > 3 else "") if archivos else "❌ ninguna"
            print(f"| {i} | {texto_de_id(doc, i).replace('|', '/')} | {celda} |")
        print(f"\n**Cubiertos:** {len(cubiertos)}/{len(ids)}")
    else:
        print(titulo)
        for i in ids:
            archivos = indice.get(i, [])
            marca = "✅" if archivos else "❌"
            detalle = f"{len(archivos)} archivo(s): {archivos[0]}{' …' if len(archivos) > 1 else ''}" if archivos else "sin pruebas"
            print(f"  {marca} {i:<7} {detalle}")
            print(f"           {texto_de_id(doc, i)}")
        print(f"\nCubiertos: {len(cubiertos)}/{len(ids)}" + (f" · Faltan: {', '.join(faltan)}" if faltan else ""))
    return 1 if (args.estricto and faltan) else 0


if __name__ == "__main__":
    sys.exit(main())
