#!/usr/bin/env python3
"""Cola compartida de tareas para trabajar el plan en paralelo (scripts/agentes/paralelo.sh).

Cada carril le pide a la cola su próxima unidad de trabajo. La cola respeta el orden del
plan, las dependencias escritas en el plan («Depende de …», «Va después de …», «Va antes
de …»), la regla de oro (no se empieza una etapa hasta que la anterior tenga su tag
`etapa-…`, o `backend-…` en modo backend; PC-1 cuenta como cerrada y las T-DIS no tienen
etapa que cerrar) y que una tarea o un cierre de etapa los hace un solo carril. El nivel de
autonomía y el modo salen de .agents/config/autonomia.json (scripts/agentes/autonomia.py):
en modo backend una tarea «cerrada salvo [Frontend]» cuenta como hecha y no entran las de
«fuera_de_backend» ni la fase Android; en nivel 4 se adelantan tareas de la etapa siguiente
mientras se audita la anterior. Con carriles de otro motor (agy…), lo de «solo_claude» y lo que un carril
encuentre de riesgo alto (`solo-claude`) se ofrece solo a los de claude. El estado vive en el directorio común
de git (lo comparten todos los worktrees) y se lee el plan de la rama main.

Uso:
  cola.py tomar <carril> <límite>        # imprime: <ID> | CIERRE-<etapa> | ESPERAR <motivo> | FIN <motivo>
  cola.py esperar-zona <carril> <ID> <zona>
  cola.py bloquear <ID> <motivo>         # la tarea sale de la cola hasta que el Dueño la destrabe
                                         # (motivo «plan para aprobar» = espera /pos:aprobar, nivel 2;
                                         #  motivo «espera la migración NNNN …» = se destraba sola cuando NNNN está en main;
                                         #  motivo «espera T-XXX-NN: …» o «motivo B: … T-XXX-NN …» = se destraba sola
                                         #  cuando esas tareas están hechas o integradas; <ID> puede ser CIERRE-<etapa>)
  cola.py desbloquear <ID>
  cola.py solo-claude <ID>               # resultó de riesgo alto: la suelta y la deja para un carril con claude
  cola.py terminar <ID|CIERRE-etapa>     # integrada en main (o cierre hecho)
  cola.py global <límite>                # como tomar, sin tomar nada: ¿queda trabajo?
  cola.py nota <sección> <texto>         # agrega una línea al control compartido (no repite una igual)
  cola.py nota-hecha <texto>             # pasa a «Bitácora» las notas de «Para el Dueño» que contienen <texto>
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
import autonomia  # noqa: E402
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


def leer_plan(texto: str | None = None) -> list[dict]:
    tareas: list[dict] = []
    for linea in (git("show", "main:docs/PLAN_IMPLEMENTACION.md") if texto is None else texto).splitlines():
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


def marca_salvo(id_: str) -> str | None:
    """«frontend» o «persona» si el registro de la tarea en main dice «cerrada salvo […]»."""
    txt = git("show", f"main:docs/tareas/{id_}/ESTADO.md")
    m = re.search(r"^(?:\|\s*Fase actual\s*\||-\s*Fase:)(.*)$", txt, re.M)
    if not m or not re.search(r"cerrada salvo", m.group(1), re.I):
        return None
    return "frontend" if re.search(r"\[frontend\]", m.group(1), re.I) else "persona"


def diseno_de(id_: str) -> str:
    """Estado del diseño de la pantalla de una tarea (fila «Diseño» de su ESTADO.md en main):
    «aprobado», «para aprobar» o «» (sin diseño o con cambios pedidos). Lo aprueba el Dueño (/pos:disenar) o,
    en una pantalla secundaria, el Dueño delegado (.agents/ORQUESTADOR.md §12.3)."""
    m = re.search(r"^\|\s*Diseño\s*\|(.*)$", git("show", f"main:docs/tareas/{id_}/ESTADO.md"), re.M)
    v = m.group(1).lower() if m else ""
    return "aprobado" if re.search(r"\baprobado\b", v) else "para aprobar" if "para aprobar" in v else ""


def tags() -> set[str]:
    return set(git("tag", "-l", "etapa-*", "backend-*").split())


RE_MERGE = re.compile(r"^Merge (T-(?:PC[1-6]|AND[1-3]|DIS)-\d{2})\b(.*)$")


def integradas() -> set[str]:
    """Tareas cuyo merge de cierre ya está en main («Merge T-PC4-02: …», lo que deja carril.sh integrar).
    No cuentan los merges de diseño ni los de main hacia una rama."""
    res = set()
    for linea in git("log", "main", "--first-parent", "--merges", "--format=%s").splitlines():
        m = RE_MERGE.match(linea)
        if m and "diseño" not in m.group(2).lower():
            res.add(m.group(1))
    return res


def migraciones() -> set[str]:
    """Números (NNNN) de las migraciones que ya están en main."""
    return {m.group(1) for n in git("ls-tree", "--name-only", "main", "backend/migrations/").splitlines()
            if (m := re.match(r"(\d{4})_", Path(n).name))}


def contexto() -> dict:
    """Todo lo que la decisión lee de afuera (plan, tags, registros, autonomía): las pruebas lo reemplazan."""
    return {"tareas": leer_plan(), "tags": tags(), "salvo": marca_salvo, "diseno": diseno_de, "reglas": autonomia.reglas(),
            "fuera": set(autonomia.cargar()["fuera_de_backend"]), "integradas": integradas(), "migraciones": migraciones(),
            "motores": autonomia.motores(), "motor": autonomia.motor_de, "solo": set(autonomia.cargar()["solo_claude"])}


RE_ESPERA_MIGRACION = re.compile(r"^\s*espera\s+(?:la\s+)?migraci[oó]n\s+(\d{4})", re.I)


def destrabar_migraciones(c: dict, en_main: set[str]) -> list[str]:
    """Levanta los bloqueos «espera (la) migración NNNN …» cuando esa migración ya está en main."""
    listas = [i for i, m in c["bloqueadas"].items() if (x := RE_ESPERA_MIGRACION.match(m)) and x.group(1) in en_main]
    for i in listas:
        del c["bloqueadas"][i]
    return listas


# Esperar a otra tarea (motivo B): «espera T-PC5-01: …» o «motivo B: … de T-PC5-01 …». Se levanta sola
# cuando todas las tareas que nombra están hechas o integradas en main. Las preguntas al Dueño
# (motivos C, D, F, G, «plan para aprobar») no empiezan así y siguen esperándolo.
RE_ESPERA_TAREA = re.compile(r"^\s*(?:espera\b(?!\s+(?:la\s+)?migraci)|(?:motivo\s+)?B\b)", re.I)


def destrabar_tareas(c: dict, lista: "callable[[str], bool]") -> list[str]:
    """Levanta los bloqueos «espera <ID>» o de motivo B cuando las tareas que nombran ya están en main."""
    listas = []
    for i, m in c["bloqueadas"].items():
        if not RE_ESPERA_TAREA.match(m):
            continue
        otras = [x for x in ids_de(m) if x != i]
        if otras and all(lista(x) for x in otras):
            listas.append(i)
    for i in listas:
        del c["bloqueadas"][i]
    return listas


def nombre_tag(e: str, backend: bool) -> str:
    return f"{'backend' if backend else 'etapa'}-{e.lower()}"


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
    for k in ("tomadas", "bloqueadas", "cierres", "solo"):
        c.setdefault(k, {})
    return c


def decidir(carril: str | None, limite: str, datos: dict, ctx: dict | None = None) -> str:
    ctx = ctx or contexto()
    c = cola_de(datos)
    destrabar_migraciones(c, ctx.get("migraciones", set()))
    tareas, t_tags, r = ctx["tareas"], ctx["tags"], ctx["reglas"]
    backend = r["modo"] == "backend"
    modo = r["modo"]
    diseno = ctx.get("diseno") or (lambda i: "")
    idx = indice_limite(tareas, limite)
    ahora = datetime.now().isoformat(timespec="seconds")

    # Modo backend: no entran las tareas que son solo pantalla o solo del Dueño, ni la fase Android (PWA).
    fuera = {t["id"] for t in tareas if backend and (t["id"] in ctx["fuera"] or t["etapa"].startswith("AND"))}

    integ = ctx.get("integradas", set())

    def lista(t: dict) -> bool:
        if t["id"] in fuera:
            return True
        marca = ctx["salvo"](t["id"])
        if t["hecha"]:
            # Una tarea tildada por error con la pantalla pendiente (H2 de PC-5) sigue ofreciendo su pantalla.
            if not (marca == "frontend" and not backend):
                return True
        elif backend and t["id"] in integ:
            return True  # su merge de cierre ya está en main, aunque su ESTADO.md no lo diga todavía
        if modo == "diseno":
            # Solo hay trabajo en las pantallas pendientes que todavía no tienen diseño (o tienen cambios pedidos).
            return not (marca == "frontend" and diseno(t["id"]) == "")
        return marca == "persona" or (marca == "frontend" and backend)

    hecha = {t["id"]: lista(t) for t in tareas}
    destrabar_tareas(c, lambda x: hecha.get(x, False) or x in integ)
    bloq = set(c["bloqueadas"])

    def cerrada(e: str) -> bool:
        return e == "PC-1" or f"etapa-{e.lower()}" in t_tags or (backend and f"backend-{e.lower()}" in t_tags)

    def previas_listas(e: str) -> bool:
        """Regla de oro. Con «adelanta_etapa» (nivel 4) alcanza con que las etapas anteriores tengan todas sus tareas cerradas."""
        previas = ORDEN[: ORDEN.index(e)]
        if modo == "diseno":
            return True  # dibujar no depende del orden de las etapas
        if r["adelanta_etapa"]:
            return all(hecha[t["id"]] for t in tareas if t["etapa"] in previas)
        return all(cerrada(p) for p in previas)

    # Lo que ya integró el carril (o el Dueño a mano) se limpia solo.
    for i in [i for i in c["tomadas"] if hecha.get(i)]:
        del c["tomadas"][i]

    # Lo de riesgo alto, solo con claude. Sin carril (global): alcanza con que alguno de los carriles lo use.
    solo = ctx.get("solo", set()) | set(c["solo"])
    con_claude = "claude" in ctx.get("motores", ["claude"]) if carril is None else ctx.get("motor", lambda x: "claude")(carril) == "claude"

    def permitida(u: str) -> bool:
        return con_claude or not (u in solo or ("CIERRE" in solo and u.startswith("CIERRE-")))

    if carril:
        for u in [i for i, v in c["tomadas"].items() if v["carril"] == carril] + [
                f"CIERRE-{e}" for e, v in c["cierres"].items() if v.get("carril") == carril and v.get("estado") == "activa"]:
            if not permitida(u) and u not in bloq:
                return f"ESPERAR {u} es solo para claude y la tiene este carril: volvé a ponerle claude"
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
            if v.get("carril") == carril and v.get("estado") == "activa" and f"CIERRE-{e}" not in bloq:
                return f"CIERRE-{e}"

    sin_claude: list[str] = []
    # Cierre de etapa: todas sus tareas hechas, sin tag, la etapa entera dentro del límite y nadie haciéndolo.
    for e in ORDEN:
        de_e = [i for i, t in enumerate(tareas) if t["etapa"] == e]
        if modo == "diseno" or not de_e or cerrada(e) or max(de_e) > idx or all(tareas[i]["id"] in fuera for i in de_e):
            continue
        if all(hecha[tareas[i]["id"]] for i in de_e) and all(cerrada(p) for p in ORDEN[: ORDEN.index(e)]):
            if f"CIERRE-{e}" in bloq:
                continue  # espera una migración u otra tarea: no se lo da a nadie mientras tanto
            v = c["cierres"].get(e)
            if v and v.get("estado") == "hecho":
                continue  # hecho, falta el tag
            if not v:
                if not permitida(f"CIERRE-{e}"):
                    sin_claude.append(f"CIERRE-{e}")
                    continue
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
        if modo == "diseno":
            return True
        if not all(hecha.get(d, True) for d in t["deps"]):
            return False
        # Compuerta del Dueño: una pantalla pendiente no se programa sin su diseño aprobado.
        if modo in ("frontend", "completo") and ctx["salvo"](t["id"]) == "frontend" and diseno(t["id"]) != "aprobado":
            return False
        return t["etapa"] == "DIS" or previas_listas(t["etapa"])

    for t in pendientes:
        if elegible(t):
            if not permitida(t["id"]):
                sin_claude.append(t["id"])
                continue
            if carril:
                c["tomadas"][t["id"]] = {"carril": carril, "estado": "activa", "fecha": ahora}
            return t["id"]

    cierre_activo = any(v.get("estado") == "activa" and f"CIERRE-{e}" not in bloq for e, v in c["cierres"].items())
    falta_tag = [e for e, v in c["cierres"].items() if v.get("estado") == "hecho" and not cerrada(e)]
    por_aprobar = [t["id"] for t in tareas[: idx + 1] if ctx["salvo"](t["id"]) == "frontend" and diseno(t["id"]) == "para aprobar"]
    if modo == "diseno" and not pendientes:
        return "FIN " + (f"diseños para aprobar (/pos:disenar): {', '.join(por_aprobar[:8])}" if por_aprobar else "no hay pantallas sin diseño")
    if sin_claude and (carril or not (c["tomadas"] or cierre_activo)):
        return ("ESPERAR" if carril else "FIN") + f" falta un carril con claude para: {', '.join(sin_claude[:6])}"
    if not pendientes and not cierre_activo:
        return "FIN " + (f"falta tu tag {', '.join(nombre_tag(e, backend) for e in falta_tag)}" if falta_tag else "límite alcanzado")

    # ¿Hay algo que se va a destrabar solo (otra tarea en curso, un cierre en curso, una zona)?
    en_curso = bool(c["tomadas"]) or bool(externas & {t["id"] for t in pendientes}) or cierre_activo
    if en_curso:
        return "ESPERAR otras tareas o un cierre en curso"
    planes = [i for i, m in c["bloqueadas"].items() if m.lower().startswith("plan")]
    trabadas = [t["id"] for t in pendientes if t["id"] in bloqueadas or any(d in bloqueadas for d in t["deps"])]
    trabadas += [i for i in bloqueadas if i.startswith("CIERRE-")]
    deps_de = {t["id"]: t["deps"] for t in tareas}
    if trabadas and all(i in planes or any(d in planes for d in deps_de.get(i, ())) for i in trabadas):
        return f"FIN planes para aprobar (/pos:aprobar): {', '.join(planes[:6])}"
    sin_diseno = [t["id"] for t in pendientes if modo in ("frontend", "completo") and ctx["salvo"](t["id"]) == "frontend" and diseno(t["id"]) != "aprobado"]
    if sin_diseno and not trabadas:
        return f"FIN pantallas sin diseño aprobado (modo diseno y /pos:disenar): {', '.join(sin_diseno[:8])}"
    if trabadas:
        return f"FIN bloqueadas para el Dueño: {', '.join(trabadas[:6])}"
    if falta_tag:
        return f"FIN falta tu tag {', '.join(nombre_tag(e, backend) for e in falta_tag)}"
    sin_tag = [e for e in ORDEN if not cerrada(e) and any(t["etapa"] == e for t in tareas[: idx + 1])]
    return f"FIN la etapa {sin_tag[0]} espera su tag ({nombre_tag(sin_tag[0], backend)})" if sin_tag else "FIN nada elegible"


def agregar_nota(txt: str, seccion: str, texto: str, cuando: str) -> str:
    """Agrega «- (cuando) texto» al principio de la sección, salvo que ya haya una nota con el mismo texto."""
    marca = f"## {seccion}\n"
    texto = " ".join(texto.split())
    inicio = txt.find(marca)
    if inicio >= 0:
        fin = txt.find("\n## ", inicio + len(marca))
        cuerpo = txt[inicio : fin if fin >= 0 else len(txt)]
        if any(re.sub(r"^- \([^)]*\) ", "", l.strip()) == texto for l in cuerpo.splitlines()):
            return txt
    linea = f"- ({cuando}) {texto}\n"
    return txt.replace(marca, marca + linea, 1) if inicio >= 0 else txt + f"\n{marca}{linea}"


def nota_hecha(txt: str, buscar: str, cuando: str) -> tuple[str, int]:
    """Pasa de «Para el Dueño» a «Bitácora» las notas que contienen <buscar>, marcadas como resueltas."""
    lineas = txt.splitlines(keepends=True)
    sec, quedan, movidas = "", [], []
    for l in lineas:
        if l.startswith("## "):
            sec = l[3:].strip()
        if sec == "Para el Dueño" and l.startswith("- ") and buscar in l:
            movidas.append(l.rstrip("\n"))
        else:
            quedan.append(l)
    txt = "".join(quedan)
    for l in movidas:
        txt = agregar_nota(txt, "Bitácora", f"(resuelta {cuando}) {re.sub(r'^- \([^)]*\) ', '', l)}", cuando)
    return txt, len(movidas)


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
        elif cmd == "solo-claude" and len(a) == 2:
            c["tomadas"].pop(a[1].upper(), None)
            c["solo"][a[1].upper()] = True
            print(f"{a[1]} queda para un carril con claude.")
        elif cmd == "terminar" and len(a) == 2:
            x = a[1].upper()
            if x.startswith("CIERRE-"):
                c["cierres"].setdefault(x.removeprefix("CIERRE-"), {})["estado"] = "hecho"
            else:
                c["tomadas"].pop(x, None)
            print(f"{x} terminada.")
        elif cmd == "nota" and len(a) >= 3:
            p = control()
            p.write_text(agregar_nota(p.read_text(encoding="utf-8"), a[1], " ".join(a[2:]), f"{datetime.now():%Y-%m-%d %H:%M}"), encoding="utf-8")
        elif cmd == "nota-hecha" and len(a) >= 2:
            p = control()
            txt, n = nota_hecha(p.read_text(encoding="utf-8"), " ".join(a[1:]), f"{datetime.now():%Y-%m-%d %H:%M}")
            p.write_text(txt, encoding="utf-8")
            print(f"{n} nota(s) resuelta(s).")
        elif cmd == "estado":
            for i, v in sorted(c["tomadas"].items()):
                print(f"en curso: {i} ({v['carril']}, {v['estado']})")
            for e, v in c["cierres"].items():
                print(f"cierre {e}: {v.get('estado')} ({v.get('carril', '?')})")
            for i in c["solo"]:
                print(f"solo claude: {i} (riesgo alto)")
            for i, m in c["bloqueadas"].items():
                print(f"bloqueada: {i} — {m}")
        else:
            print(__doc__)
            return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
