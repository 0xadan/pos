#!/usr/bin/env python3
"""Estado del plan de implementación y de las tareas en curso.

Uso:
  estado.py                    # próxima tarea, avance de la etapa y tareas abiertas
  estado.py --tarea T-PC1-05   # detalle de una tarea: IDs que cita con su texto, marcas, pendiente, registro
  estado.py --etapa PC-1       # tareas de una etapa
  estado.py --completo         # tablero: etapas incompletas, tareas abiertas, próxima y propuestas sin resolver
  estado.py --todas            # la lista entera: todas las etapas, con lo ya hecho
  estado.py --breve            # 3 líneas (para el inicio de sesión)
  estado.py --json             # salida en JSON
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _comun import cargar_config, leer_documento, leer_estados_tareas, leer_plan, raiz_repo, ruta_cfg, sin_resolver, tareas_sueltas, texto_de_id  # noqa: E402

ORDEN_ETAPAS = ["PC-1", "PC-2", "PC-3", "DIS", "PC-4", "PC-5", "PC-6", "AND-1", "AND-2", "AND-3"]


def avance(tareas: list[dict]) -> dict[str, tuple[int, int]]:
    res: dict[str, tuple[int, int]] = {}
    for e in ORDEN_ETAPAS:
        de_etapa = [t for t in tareas if t["etapa"] == e]
        if de_etapa:
            res[e] = (sum(t["hecha"] for t in de_etapa), len(de_etapa))
    return res


def marcas(t: dict) -> str:
    m = []
    if t["persona"]:
        m.append("[Persona]")
    if t["bloquea"]:
        m.append(f"[Bloquea: pendiente {t['bloquea']}]")
    return " ".join(m)


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--tarea")
    ap.add_argument("--etapa")
    ap.add_argument("--completo", action="store_true")
    ap.add_argument("--todas", action="store_true")
    ap.add_argument("--breve", action="store_true")
    ap.add_argument("--json", action="store_true")
    args = ap.parse_args()

    raiz = raiz_repo()
    cfg = cargar_config(raiz)
    tareas = leer_plan(ruta_cfg(raiz, cfg, "plan"))
    if not tareas:
        print(f"No encontré tareas en {cfg['rutas']['plan']}.")
        return 1
    doc = leer_documento(ruta_cfg(raiz, cfg, "documento_maestro"))
    estados = leer_estados_tareas(ruta_cfg(raiz, cfg, "registro_tareas"))
    abiertas = [e for e in estados if not e["cerrada"]]
    # «cerrada salvo [Frontend]» o «[Persona]»: sin tildar, pero no es la próxima tarea a trabajar.
    salvo = {e["id"]: e["fase"] for e in estados if re.search(r"cerrada salvo", e["fase"], re.I)}
    pantalla = [i for i, f in salvo.items() if re.search(r"\[frontend\]", f, re.I)]
    proxima = next((t for t in tareas if not t["hecha"] and t["id"] not in salvo), None)
    etapa_actual = proxima["etapa"] if proxima else "terminado"
    av = avance(tareas)

    if args.json:
        print(json.dumps({"proxima": proxima, "etapa_actual": etapa_actual, "avance": av, "abiertas": abiertas, "tareas": tareas}, ensure_ascii=False, indent=2))
        return 0

    if args.breve:
        hechas, total = av.get(etapa_actual, (0, 0))
        print(f"POS — etapa {etapa_actual}: {hechas}/{total} tareas.", end=" ")
        if abiertas:
            print("Abiertas: " + ", ".join(f"{a['id']} ({a['fase']})" for a in abiertas) + ".", end=" ")
        if proxima:
            print(f"Próxima: {proxima['id']} {proxima['titulo']} {marcas(proxima)}".rstrip() + ".")
        else:
            print()
        if pantalla:
            print(f"Backend listo, falta la pantalla: {', '.join(pantalla)} (docs/tareas/FRONTEND-PENDIENTE.md).")
        print("Protocolo multiagente: .agents/ORQUESTADOR.md · Comandos: /pos:tarea <ID>, /pos:estado, /pos:retomar <ID>.")
        return 0

    if args.tarea:
        t = next((x for x in tareas if x["id"] == args.tarea.upper()), None)
        if not t:
            print(f"No existe la tarea {args.tarea} en el plan.")
            return 1
        idx = tareas.index(t)
        previas_sin_hacer = [x["id"] for x in tareas[:idx] if not x["hecha"]]
        print(f"{t['id']} — {t['titulo']}  ({'✅ hecha' if t['hecha'] else '⬜ pendiente'}, etapa {t['etapa']})")
        print(f"\nDescripción: {t['descripcion']}")
        print(f"Acepta: {t['acepta'] or '(sin criterio explícito)'}")
        if marcas(t):
            print(f"Marcas: {marcas(t)}")
        if t["bloquea"]:
            print(f"  Pendiente {t['bloquea']} (doc 10.6): {doc['pendientes'].get(t['bloquea'], '(no encontrado)')}")
        if previas_sin_hacer:
            print(f"⚠️  Tareas anteriores sin tildar: {', '.join(previas_sin_hacer[:10])}{'…' if len(previas_sin_hacer) > 10 else ''}")
        if t["ids"]:
            print("\nIDs citados:")
            for i in t["ids"]:
                print(f"  {i}: {texto_de_id(doc, i)}")
        if t["secciones"]:
            print(f"Secciones del documento citadas: {', '.join(t['secciones'])}")
        registro = ruta_cfg(raiz, cfg, "registro_tareas") / t["id"]
        if registro.is_dir():
            archivos = sorted(p.name for p in registro.iterdir())
            est = next((e for e in leer_estados_tareas(ruta_cfg(raiz, cfg, "registro_tareas")) if e["id"] == t["id"]), None)
            print(f"\nRegistro: {registro.relative_to(raiz)}/ → {', '.join(archivos)}")
            if est:
                print(f"  Fase: {est['fase']} · Próximo paso: {est['proximo']}")
        else:
            print("\nRegistro: todavía no existe (se crea en F0).")
        return 0

    if args.etapa:
        etapas = [args.etapa.upper()]
    elif args.todas:
        etapas = ORDEN_ETAPAS
    elif args.completo:
        etapas = [e for e, (h, n) in av.items() if h < n]
    else:
        etapas = [etapa_actual]
    for e in etapas:
        if e not in av:
            continue
        hechas, total = av[e]
        print(f"\n## {e}: {hechas}/{total}")
        for t in [x for x in tareas if x["etapa"] == e]:
            if args.todas or args.etapa or not t["hecha"] or t is proxima:
                flecha = "→" if t is proxima else " "
                print(f" {flecha} [{'x' if t['hecha'] else ' '}] {t['id']} {t['titulo']} {marcas(t)}".rstrip())
    if (args.completo or args.todas) and not args.etapa:
        sueltas = [s for s in tareas_sueltas(ruta_cfg(raiz, cfg, "plan")) if args.todas or not s[0]]
        if sueltas:
            print("\n## Sueltas, fuera de las etapas")
            for hecha, i, titulo in sueltas:
                print(f"   [{'x' if hecha else ' '}] {i} {titulo}")
    if args.completo and not args.todas and not args.etapa:
        print("\nEtapas completas: " + (", ".join(e for e in av if e not in etapas) or "ninguna") + ". Lista entera: --todas")
    elif not args.etapa:
        print("\nAvance: " + " · ".join(f"{e} {h}/{n}" for e, (h, n) in av.items()))
    if abiertas:
        print("\nTareas con registro abierto:")
        for a in abiertas:
            print(f"  {a['id']}: {a['fase']} — próximo: {a['proximo']}")
    if proxima and not args.etapa:
        print(f"\nPróxima: {proxima['id']} — {proxima['titulo']}")
        print(f"  Acepta: {proxima['acepta']}")
        if marcas(proxima):
            print(f"  Marcas: {marcas(proxima)}")
        if proxima["bloquea"]:
            print(f"  Pendiente {proxima['bloquea']}: {doc['pendientes'].get(proxima['bloquea'], '?')}")
    if args.completo and not args.etapa:
        esperan = [(c, n, e) for c in ("propuestas", "decisiones") for n, e in sin_resolver(ruta_cfg(raiz, cfg, c))]
        print("\nPropuestas y decisiones sin resolver:" + ("" if esperan else " ninguna"))
        for c, n, e in esperan:
            print(f"  {cfg['rutas'][c]}/{n}: {e}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
