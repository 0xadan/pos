#!/usr/bin/env python3
"""Cola compartida de tareas para trabajar el plan en paralelo (scripts/agentes/paralelo.sh).

Cada carril le pide a la cola su próxima unidad de trabajo. La cola respeta el orden del
plan, las dependencias escritas en el plan («Depende de …», «Va después de …», «Va antes
de …»), la regla de oro (no se empieza una etapa hasta que la anterior tenga su tag
`etapa-…`; PC-1 cuenta como cerrada y las T-DIS no tienen etapa que cerrar) y que una
tarea o un cierre de etapa los hace un solo carril. El estado vive en el directorio común
de git (lo comparten todos los worktrees) y se lee el plan de la rama main.

Uso:
  cola.py tomar <carril> <límite>        # imprime: <ID> | CIERRE-<etapa> | ESPERAR <motivo> | FIN <motivo>
  cola.py esperar-zona <carril> <ID> <zona>
  cola.py bloquear <ID> <motivo>         # la tarea sale de la cola hasta que el Dueño la destrabe
  cola.py desbloquear <ID>
  cola.py terminar <ID|CIERRE-etapa>     # integrada en main (o cierre hecho)
  cola.py global <límite>                # como tomar, sin tomar nada: ¿queda trabajo?
  cola.py nota <sección> <texto>         # agrega una línea al control compartido
  cola.py estado

<límite> es un ID (T-PC4-06) o una etapa (PC-4 = hasta su última tarea y su cierre).
"""
from __future__ import annotations

import re
import subprocess
import sys
from datetime import datetime
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from reservar import dir_comun, reservas  # noqa: E402

ORDEN = ["PC-1", "PC-2", "PC-3", "PC-4", "PC-5", "PC-6", "AND-1", "AND-2", "AND-3"]
RE_TAREA = re.compile(r"^- \[( |x|X)\] \*\*(T-(PC[1-6]|AND[1-3]|DIS)-\d{2})\s+(.+?)\*\*(.*)$")


def git(*args: str) -> str:
    r = subprocess.run(["git", *args], capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def etapa(id_: str) -> str:
    m = re.match(r"T-(PC|AND)(\d)-", id_)
    return f"{m.group(1)}-{m.group(2)}" if m else "DIS"


RE_CLAVE = re.compile(r"(\bno\s+)?(depende de|va después de|va antes de)", re.I)


def clausulas(texto: str) -> list[tuple[bool, str, str]]:
    """(negada, 'antes'|'despues', frase) por cada «depende de / va después de / va antes de»."""
    res = []
    marcas = list(RE_CLAVE.finditer(texto))
    for k, m in enumerate(marcas):
        fin = marcas[k + 1].start() if k + 1 < len(marcas) else len(texto)
        frase = re.split(r"[.;]", texto[m.end() : fin], maxsplit=1)[0]
        res.append((bool(m.group(1)), "antes" if "antes" in m.group(2).lower() else "despues", frase))
    return res


def ids_de(frase: str) -> list[str]:
    """IDs de una frase, con rangos: «T-PC5-01 a 03» = 01, 02 y 03."""
    res = []
    for m in re.finditer(r"(T-(?:PC[1-6]|AND[1-3]|DIS)-)(\d{2})(?:\s+a\s+(\d{2}))?", frase):
        desde, hasta = int(m.group(2)), int(m.group(3) or m.group(2))
        res += [f"{m.group(1)}{n:02d}" for n in range(desde, hasta + 1)]
    return res


def leer_plan() -> list[dict]:
    tareas: list[dict] = []
    for linea in git("show", "main:docs/PLAN_IMPLEMENTACION.md").splitlines():
        m = RE_TAREA.match(linea)
        if m:
            tareas.append({"id": m.group(2), "hecha": m.group(1) != " ", "etapa": etapa(m.group(2)), "texto": m.group(5), "deps": set()})
    ids = {t["id"] for t in tareas}
    por_id = {t["id"]: t for t in tareas}
    for t in tareas:
        for neg, clave, frase in clausulas(t["texto"]):
            if neg:
                continue  # «no depende de …»
            for otro in [i for i in ids_de(frase) if i in ids and i != t["id"]]:
                if clave == "antes":
                    por_id[otro]["deps"].add(t["id"])
                else:
                    t["deps"].add(otro)
    return tareas


def salvo_persona(id_: str) -> bool:
    txt = git("show", f"main:docs/tareas/{id_}/ESTADO.md")
    m = re.search(r"^(?:\|\s*Fase actual\s*\||-\s*Fase:)(.*)$", txt, re.M)
    return bool(m and re.search(r"cerrada salvo", m.group(1), re.I))


def tags() -> set[str]:
    return set(git("tag", "-l", "etapa-*").split())


def cerrada(e: str, t: set[str]) -> bool:
    return e == "PC-1" or f"etapa-{e.lower()}" in t


def indice_limite(tareas: list[dict], limite: str) -> int:
    """Índice de la última tarea incluida (un ID o una etapa entera)."""
    limite = limite.upper()
    if limite in ORDEN:
        return max((i for i, t in enumerate(tareas) if t["etapa"] == limite), default=-1)
    idx = next((i for i, t in enumerate(tareas) if t["id"] == limite), None)
    if idx is None:
        sys.exit(f"No existe {limite} en el plan.")
    return idx


def cola_de(datos: dict) -> dict:
    c = datos.setdefault("cola", {})
    for k in ("tomadas", "bloqueadas", "cierres"):
        c.setdefault(k, {})
    return c


def decidir(carril: str | None, limite: str, datos: dict) -> str:
    c = cola_de(datos)
    tareas = leer_plan()
    t_tags = tags()
    idx = indice_limite(tareas, limite)
    hecha = {t["id"]: t["hecha"] or salvo_persona(t["id"]) for t in tareas}
    ahora = datetime.now().isoformat(timespec="seconds")

    # Lo que ya integró el carril (o el Dueño a mano) se limpia solo.
    for i in [i for i in c["tomadas"] if hecha.get(i)]:
        del c["tomadas"][i]

    if carril:
        mias = {i: v for i, v in c["tomadas"].items() if v["carril"] == carril}
        for i, v in mias.items():
            if v["estado"] == "activa":
                return i
        for i, v in mias.items():
            zona = v["estado"].removeprefix("zona:")
            duenio = datos.get("zonas", {}).get(zona)
            if not duenio or duenio["tarea"] == i:
                v["estado"] = "activa"
                return i
        for e, v in c["cierres"].items():
            if v.get("carril") == carril and v.get("estado") == "activa":
                return f"CIERRE-{e}"

    # Cierre de etapa: todas sus tareas hechas, sin tag, la etapa entera dentro del límite y nadie haciéndolo.
    for e in ORDEN:
        de_e = [i for i, t in enumerate(tareas) if t["etapa"] == e]
        if not de_e or cerrada(e, t_tags) or max(de_e) > idx:
            continue
        if all(hecha[tareas[i]["id"]] for i in de_e) and all(cerrada(p, t_tags) for p in ORDEN[: ORDEN.index(e)]):
            v = c["cierres"].get(e)
            if v and v.get("estado") == "hecho":
                continue  # hecho, falta el tag
            if not v:
                if carril:
                    c["cierres"][e] = {"carril": carril, "estado": "activa", "fecha": ahora}
                return f"CIERRE-{e}"

    pendientes = [t for t in tareas[: idx + 1] if not hecha[t["id"]]]
    bloqueadas = set(c["bloqueadas"])
    # Una tarea que tiene una zona tomada sin estar en la cola la hace otra sesión (por ejemplo, el Dueño).
    externas = {v["tarea"] for v in datos.get("zonas", {}).values()} - set(c["tomadas"])

    def elegible(t: dict) -> bool:
        if t["id"] in c["tomadas"] or t["id"] in bloqueadas or t["id"] in externas:
            return False
        if not all(hecha.get(d, True) for d in t["deps"]):
            return False
        if t["etapa"] != "DIS":
            if not all(cerrada(p, t_tags) for p in ORDEN[: ORDEN.index(t["etapa"])]):
                return False
        return True

    for t in pendientes:
        if elegible(t):
            if carril:
                c["tomadas"][t["id"]] = {"carril": carril, "estado": "activa", "fecha": ahora}
            return t["id"]

    if not pendientes and not any(v.get("estado") == "activa" for v in c["cierres"].values()):
        falta_tag = [e for e, v in c["cierres"].items() if v.get("estado") == "hecho" and not cerrada(e, t_tags)]
        return "FIN " + (f"falta tu tag de {', '.join(falta_tag)}" if falta_tag else "límite alcanzado")

    # ¿Hay algo que se va a destrabar solo (otra tarea en curso, un cierre en curso, una zona)?
    en_curso = bool(c["tomadas"]) or bool(externas & {t["id"] for t in pendientes}) or any(v.get("estado") == "activa" for v in c["cierres"].values())
    if en_curso:
        return "ESPERAR otras tareas o un cierre en curso"
    trabadas = [t["id"] for t in pendientes if t["id"] in bloqueadas or any(d in bloqueadas for d in t["deps"])]
    if trabadas:
        return f"FIN bloqueadas para el Dueño: {', '.join(trabadas[:6])}"
    sin_tag = [e for e in ORDEN if not cerrada(e, t_tags) and any(t["etapa"] == e for t in tareas[: idx + 1])]
    return f"FIN la etapa {sin_tag[0]} espera su tag" if sin_tag else "FIN nada elegible"


def control() -> Path:
    return dir_comun() / "pos-carriles" / "CONTROL.md"


def main() -> int:
    a = sys.argv[1:]
    if not a:
        print(__doc__)
        return 2
    cmd = a[0]
    with reservas() as datos:
        c = cola_de(datos)
        if cmd == "tomar" and len(a) == 3:
            print(decidir(a[1], a[2], datos))
        elif cmd == "global" and len(a) == 2:
            print(decidir(None, a[1], datos))
        elif cmd == "esperar-zona" and len(a) == 4:
            c["tomadas"][a[2].upper()] = {"carril": a[1], "estado": f"zona:{a[3]}", "fecha": datetime.now().isoformat(timespec="seconds")}
            print(f"{a[2]} espera la zona {a[3]}.")
        elif cmd == "bloquear" and len(a) >= 3:
            c["tomadas"].pop(a[1].upper(), None)
            c["bloqueadas"][a[1].upper()] = " ".join(a[2:])
            print(f"{a[1]} bloqueada.")
        elif cmd == "desbloquear" and len(a) == 2:
            c["bloqueadas"].pop(a[1].upper(), None)
            print(f"{a[1]} vuelve a la cola.")
        elif cmd == "terminar" and len(a) == 2:
            x = a[1].upper()
            if x.startswith("CIERRE-"):
                c["cierres"].setdefault(x.removeprefix("CIERRE-"), {})["estado"] = "hecho"
            else:
                c["tomadas"].pop(x, None)
            print(f"{x} terminada.")
        elif cmd == "nota" and len(a) >= 3:
            p = control()
            txt = p.read_text(encoding="utf-8")
            marca = f"## {a[1]}\n"
            linea = f"- ({datetime.now():%Y-%m-%d %H:%M}) {' '.join(a[2:])}\n"
            txt = txt.replace(marca, marca + linea, 1) if marca in txt else txt + f"\n{marca}{linea}"
            p.write_text(txt, encoding="utf-8")
        elif cmd == "estado":
            for i, v in sorted(c["tomadas"].items()):
                print(f"en curso: {i} ({v['carril']}, {v['estado']})")
            for e, v in c["cierres"].items():
                print(f"cierre {e}: {v.get('estado')} ({v.get('carril', '?')})")
            for i, m in c["bloqueadas"].items():
                print(f"bloqueada: {i} — {m}")
        else:
            print(__doc__)
            return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
