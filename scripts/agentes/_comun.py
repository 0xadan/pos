"""Utilidades compartidas por los scripts del kit de agentes del POS.

Sin dependencias externas: solo la biblioteca estándar de Python 3.8+.
"""
from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

# ---------------------------------------------------------------------------
# Repositorio y configuración
# ---------------------------------------------------------------------------


def raiz_repo(desde: Path | None = None) -> Path:
    """Devuelve la raíz del repositorio (donde está .agents/)."""
    env = os.environ.get("POS_REPO")
    if env:
        return Path(env).resolve()
    actual = (desde or Path.cwd()).resolve()
    for carpeta in [actual, *actual.parents]:
        if (carpeta / ".agents").is_dir():
            return carpeta
    # Respaldo: la carpeta dos niveles arriba de este script.
    return Path(__file__).resolve().parents[2]


def cargar_config(raiz: Path) -> dict:
    ruta = raiz / ".agents" / "config" / "agentes.json"
    with ruta.open(encoding="utf-8") as f:
        return json.load(f)


def ruta_cfg(raiz: Path, cfg: dict, clave: str) -> Path:
    return raiz / cfg["rutas"][clave]


def git(raiz: Path, *args: str, check: bool = True) -> str:
    """Corre git en la raíz y devuelve stdout (vacío si git no está o falla sin check)."""
    try:
        r = subprocess.run(
            ["git", *args], cwd=raiz, capture_output=True, text=True, check=check
        )
        return r.stdout
    except (FileNotFoundError, subprocess.CalledProcessError):
        if check:
            raise
        return ""


def es_repo_git(raiz: Path) -> bool:
    return git(raiz, "rev-parse", "--is-inside-work-tree", check=False).strip() == "true"


# ---------------------------------------------------------------------------
# Frontmatter YAML mínimo (escalares, listas en línea y listas en bloque)
# ---------------------------------------------------------------------------


def _valor_escalar(texto: str):
    t = texto.strip()
    if not t:
        return ""
    if (t[0] == t[-1]) and t[0] in "\"'" and len(t) >= 2:
        return t[1:-1]
    if t.lower() in ("true", "sí", "si", "yes"):
        return True
    if t.lower() in ("false", "no"):
        return False
    if re.fullmatch(r"-?\d+", t):
        return int(t)
    if t.startswith("[") and t.endswith("]"):
        interior = t[1:-1].strip()
        if not interior:
            return []
        return [_valor_escalar(x) for x in interior.split(",")]
    return t


def leer_frontmatter(texto: str) -> tuple[dict, str]:
    """Separa el frontmatter (--- … ---) del cuerpo. Devuelve (datos, cuerpo)."""
    if not texto.startswith("---"):
        return {}, texto
    lineas = texto.splitlines(keepends=True)
    fin = None
    for i in range(1, len(lineas)):
        if lineas[i].strip() == "---":
            fin = i
            break
    if fin is None:
        return {}, texto
    datos: dict = {}
    clave_lista = None
    for linea in lineas[1:fin]:
        if not linea.strip() or linea.lstrip().startswith("#"):
            continue
        m_item = re.match(r"^\s+-\s+(.*)$", linea)
        if m_item and clave_lista:
            datos[clave_lista].append(_valor_escalar(m_item.group(1)))
            continue
        m = re.match(r"^([A-Za-z_][\w-]*)\s*:\s*(.*)$", linea.rstrip("\n"))
        if m:
            clave, valor = m.group(1), m.group(2)
            # Quitar comentario al final si no está entre comillas
            if valor and valor[0] not in "\"'" and " #" in valor:
                valor = valor.split(" #", 1)[0]
            if valor.strip() == "":
                datos[clave] = []
                clave_lista = clave
            else:
                datos[clave] = _valor_escalar(valor)
                clave_lista = None
    cuerpo = "".join(lineas[fin + 1 :]).lstrip("\n")
    return datos, cuerpo


def yaml_escalar(valor) -> str:
    """Serializa un escalar a YAML de forma segura (siempre entre comillas si hace falta)."""
    if isinstance(valor, bool):
        return "true" if valor else "false"
    if isinstance(valor, int):
        return str(valor)
    s = str(valor)
    if s == "" or re.search(r"[:#\[\]{}&*!|>'\"%@`,]|^\s|\s$|^-", s):
        return json.dumps(s, ensure_ascii=False)
    return s


# ---------------------------------------------------------------------------
# Plan de implementación y documento maestro
# ---------------------------------------------------------------------------

RE_TAREA = re.compile(r"^- \[( |x|X)\] \*\*(T-(PC[1-6]|AND[1-3]|DIS)-\d{2})\s+(.+?)\*\*(.*)$")
RE_ID = re.compile(r"(?<![A-Za-z])(RNF|RF|RN|CP|HU|CU)-?(\d{1,3})(?!\d)")


def normalizar_id(prefijo: str, numero: str) -> str:
    return f"{prefijo}-{int(numero):02d}"


def ids_en(texto: str) -> list[str]:
    vistos: list[str] = []
    for m in RE_ID.finditer(texto):
        i = normalizar_id(m.group(1), m.group(2))
        if i not in vistos:
            vistos.append(i)
    return vistos


def etapa_de_tarea(id_tarea: str) -> str:
    m = re.match(r"T-(PC|AND)(\d)-", id_tarea)
    if m:
        return f"{m.group(1)}-{m.group(2)}"
    return "DIS" if id_tarea.startswith("T-DIS-") else "?"


def leer_plan(ruta: Path) -> list[dict]:
    """Devuelve las tareas del plan en orden, con su texto completo."""
    tareas: list[dict] = []
    if not ruta.exists():
        return tareas
    actual = None
    for linea in ruta.read_text(encoding="utf-8").splitlines():
        m = RE_TAREA.match(linea)
        if m:
            actual = {
                "id": m.group(2),
                "hecha": m.group(1).lower() == "x",
                "titulo": m.group(4).strip().rstrip("."),
                "descripcion": m.group(5).strip(),
                "acepta": "",
                "etapa": etapa_de_tarea(m.group(2)),
            }
            tareas.append(actual)
            continue
        if actual is not None and linea.startswith("  ") and linea.strip():
            texto = linea.strip()
            if texto.startswith("*Acepta:*"):
                actual["acepta"] = texto[len("*Acepta:*") :].strip()
            else:
                actual["descripcion"] += " " + texto
        else:
            actual = None
    for t in tareas:
        texto = t["descripcion"] + " " + t["acepta"]
        t["persona"] = "[Persona]" in texto
        bloq = re.search(r"\[Bloquea:\s*pendiente\s*(\d+)\]", texto)
        t["bloquea"] = int(bloq.group(1)) if bloq else None
        t["ids"] = ids_en(texto)
        t["secciones"] = sorted(set(re.findall(r"(?<![\d.$])(\d{1,2}\.\d)(?![\d.])", texto)))
    return tareas


def leer_documento(ruta: Path) -> dict:
    """Extrae del documento maestro: RF (con etapa), RN, RNF, CP, HU y pendientes 10.6."""
    doc = {"RF": {}, "RNF": {}, "RN": {}, "CP": {}, "HU": {}, "CU": {}, "pendientes": {}}
    if not ruta.exists():
        return doc
    texto = ruta.read_text(encoding="utf-8")
    for m in re.finditer(r"^\|\s*\*\*(RF-\d+)\*\*\s*\|\s*(.+?)\s*\|\s*(\w+)\s*\|\s*([^|]+?)\s*\|", texto, re.M):
        doc["RF"][m.group(1)] = {"texto": m.group(2), "prioridad": m.group(3), "etapa": m.group(4)}
    for m in re.finditer(r"^\|\s*\*\*(RNF-\d+)\*\*\s*\|\s*([^|]+?)\s*\|\s*(.+?)\s*\|\s*$", texto, re.M):
        doc["RNF"][m.group(1)] = {"texto": f"{m.group(2)}: {m.group(3)}"}
    for m in re.finditer(r"^\*\s+\*\*(RN-\d+)\s*\(([^)]*)\):\*\*\s*(.*)$", texto, re.M):
        doc["RN"][m.group(1)] = {"texto": f"({m.group(2)}) {m.group(3)}"}
    for m in re.finditer(r"^\|\s*\*\*(CP-\d+)\*\*\s*\|\s*(.+?)\s*\|\s*(.+?)\s*\|\s*(.+?)\s*\|\s*(\w+)\s*\|", texto, re.M):
        doc["CP"][m.group(1)] = {"texto": f"{m.group(2)} → {m.group(4)}", "tipo": m.group(5)}
    for m in re.finditer(r"^\*\s+\*\*(HU-\d+)\s+—\s+(.+?)\*\*", texto, re.M):
        doc["HU"][m.group(1)] = {"texto": m.group(2)}
    for m in re.finditer(r"^####\s+`(CU-\d+)`:\s*(.+)$", texto, re.M):
        doc["CU"][m.group(1)] = {"texto": m.group(2).strip()}
    sec = re.search(r"^###\s+10\.6.*?$(.*?)(?=^##|\Z)", texto, re.M | re.S)
    if sec:
        for m in re.finditer(r"^(\d+)\.\s+(.+)$", sec.group(1), re.M):
            doc["pendientes"][int(m.group(1))] = m.group(2).strip()
    return doc


def texto_de_id(doc: dict, id_: str) -> str:
    prefijo = id_.split("-")[0]
    item = doc.get(prefijo, {}).get(id_)
    if not item:
        return "(no encontrado en el documento maestro)"
    t = item["texto"]
    if prefijo == "RF":
        t = f"[{item['etapa']}] {t}"
    t = re.sub(r"\s+", " ", t)
    return t if len(t) <= 160 else t[:157] + "…"


def leer_estados_tareas(carpeta: Path) -> list[dict]:
    """Lee docs/tareas/*/ESTADO.md y devuelve id, fase y próximo paso."""
    res = []
    if not carpeta.is_dir():
        return res
    for estado in sorted(carpeta.glob("*/ESTADO.md")):
        txt = estado.read_text(encoding="utf-8")
        # Tres formatos: tabla (| Fase actual | … |), lista (- Fase: …) o renglón (Fase actual: …).
        fase = re.search(r"^\|\s*Fase actual\s*\|\s*(.+?)\s*\|", txt, re.M) or re.search(
            r"^(?:-\s*Fase|Fase actual):\s*(.+?)\s*$", txt, re.M
        )
        prox = re.search(r"^\|\s*Próximo paso\s*\|\s*(.+?)\s*\|", txt, re.M) or re.search(
            r"^-\s*Próximo paso:\s*(.+?)\s*$", txt, re.M
        )
        res.append(
            {
                "id": estado.parent.name,
                "fase": fase.group(1) if fase else "?",
                "proximo": prox.group(1) if prox else "?",
                # «cerrada», «F7 — cerrada», «cerrada salvo [Persona]»…
                "cerrada": bool(fase and re.match(r"(F7\s*[—-]\s*)?cerrada\b", fase.group(1), re.I)),
            }
        )
    return res


def tareas_sueltas(ruta: Path) -> list[tuple[bool, str, str]]:
    """Tareas del plan que no son de una etapa (T-NUE, T-CERO): (hecha, id, título). No cuentan para la próxima ni el avance."""
    texto = ruta.read_text(encoding="utf-8")
    filas = re.findall(r"^- \[([ xX])\] \*\*(T-[A-Z]+-\d+)\s+(.+?)\*\*", texto, re.M)
    return [(h != " ", i, t.rstrip(".")) for h, i, t in filas if etapa_de_tarea(i) == "?"]


RESUELTAS = ("aprobada", "aceptada", "decidida", "pedida", "aplicada", "reemplazada", "rechazada", "descartada")


def sin_resolver(carpeta: Path) -> list[tuple[str, str]]:
    """Propuestas o decisiones numeradas que esperan al Dueño: (archivo, estado). Un estado raro o ausente también se lista."""
    res = []
    for ruta in sorted(carpeta.glob("[0-9]*.md")):
        m = re.search(r"(?:^|[\s*.-])Estado\**:(.+)$", ruta.read_text(encoding="utf-8"), re.M)
        estado = m.group(1).replace("*", "").strip() if m else "sin renglón de estado"
        if not estado.lower().startswith(RESUELTAS):
            res.append((ruta.name, estado if len(estado) <= 100 else estado[:99] + "…"))
    return res


def salir(mensaje: str, codigo: int = 1) -> None:
    print(mensaje, file=sys.stderr)
    sys.exit(codigo)
