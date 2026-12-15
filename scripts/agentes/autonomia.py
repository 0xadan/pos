#!/usr/bin/env python3
"""Autonomía: hasta dónde trabajan los agentes sin el Dueño (.agents/config/autonomia.json).

Se lee siempre del worktree principal, sin pasar por git: un cambio vale desde la próxima
vuelta de la corrida, sin commit ni reinicio. Protocolo: .agents/ORQUESTADOR.md §12.

Uso:
  autonomia.py ver                      # en criollo: nivel, límite, modo, qué decide y dónde frena
  autonomia.py breve                    # una línea (inicio de sesión)
  autonomia.py valor <campo>            # valor crudo (para scripts)
  autonomia.py reglas                   # JSON con lo que el nivel permite (para scripts y flujos)
  autonomia.py poner <campo> <valor>    # nivel 1-4 · limite T-PC5-03|PC-5 · modo backend|diseno|frontend|completo
                                        # carriles 1-4 · hora_corte 07:30 (o «no»)
"""
from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

DEFECTO = {"nivel": 3, "limite": "PC-4", "modo": "backend", "carriles": 3, "hora_corte": "", "fuera_de_backend": ["T-PC4-06", "T-PC6-08"]}
MODOS = ("backend", "diseno", "frontend", "completo")
NOMBRES = {1: "Con vos", 2: "Planes tuyos", 3: "Etapa sola", 4: "Hasta el límite"}
DECIDE = {
    1: "nada: no hay corrida desatendida",
    2: "implementa, revisa, cierra e integra las tareas con plan aprobado por vos; mientras, prepara los planes de las siguientes",
    3: "aprueba planes y cierres (Dueño delegado, más abogado del diablo en riesgo alto), elige la opción conservadora ante un hueco del maestro y corrige la auditoría",
    4: "todo lo del nivel 3 y además pone el tag de etapa, encadena etapas y adelanta tareas de la siguiente mientras se audita la anterior",
}
FRENA = {
    1: "en el plan y en el cierre de cada tarea (/pos:tarea)",
    2: "en cada plan (los aprobás juntos con /pos:aprobar) y en el cierre de etapa",
    3: "al terminar cada etapa: deja la auditoría hecha y espera tu tag para empezar la siguiente",
    4: "solo en el límite o a la hora de corte",
}
NUNCA = "aprobar el diseño de caja, cobro, ofertas o cierre, editar el documento maestro, git push a mano (main la sube sola carril.sh integrar), credenciales o servicios reales, pasos [Persona], dependencias fuera del stack, borrar datos o reescribir historia, sumar alcance"
RE_LIMITE = re.compile(r"^(T-(PC[1-6]|AND[1-3]|DIS)-\d{2}|PC-[1-6]|AND-[1-3])$")


def principal() -> Path:
    """Worktree principal (el que tiene main): ahí vive el archivo que manda."""
    fijo = os.environ.get("POS_AUTONOMIA_ARCHIVO")
    if fijo:
        return Path(fijo)
    r = subprocess.run(["git", "worktree", "list", "--porcelain"], capture_output=True, text=True)
    primera = next((l for l in r.stdout.splitlines() if l.startswith("worktree ")), "")
    raiz = Path(primera.removeprefix("worktree ")) if primera else Path(__file__).resolve().parents[2]
    return raiz / ".agents" / "config" / "autonomia.json"


def cargar() -> dict:
    datos = dict(DEFECTO)
    try:
        datos.update({k: v for k, v in json.loads(principal().read_text(encoding="utf-8")).items() if not k.startswith("_")})
    except (OSError, json.JSONDecodeError):
        pass
    datos["nivel"] = min(4, max(1, int(datos["nivel"])))
    datos["carriles"] = min(4, max(1, int(datos["carriles"])))
    datos["limite"] = str(datos["limite"]).upper()
    if datos["modo"] not in MODOS:
        datos["modo"] = "backend"
    return datos


def reglas(datos: dict | None = None) -> dict:
    """Lo que el nivel permite. Lo usan cola.py, paralelo.sh y el flujo autonomo."""
    d = datos or cargar()
    n = d["nivel"]
    return {
        "nivel": n,
        "modo": d["modo"],
        "limite": d["limite"],
        "corrida": n >= 2,                                  # ¿puede haber corrida desatendida?
        "plan": "delegado" if n >= 3 else "dueno",          # quién aprueba la Parada 1
        "cierre": "delegado" if n >= 2 else "dueno",        # quién aprueba la Parada 2
        "tag_etapa": "delegado" if n >= 4 else "dueno",     # quién pone el tag de la etapa
        "encadena_etapas": n >= 4,                          # ¿sigue con la etapa siguiente?
        "adelanta_etapa": n >= 4,                           # ¿toma tareas de la siguiente mientras se audita?
    }


def guardar(campo: str, valor: str) -> str:
    ruta = principal()
    crudo = json.loads(ruta.read_text(encoding="utf-8")) if ruta.exists() else dict(DEFECTO)
    if campo == "nivel" and valor in ("1", "2", "3", "4"):
        crudo["nivel"] = int(valor)
    elif campo == "carriles" and valor in ("1", "2", "3", "4"):
        crudo["carriles"] = int(valor)
    elif campo == "limite" and RE_LIMITE.match(valor.upper()):
        crudo["limite"] = valor.upper()
    elif campo == "modo" and valor in MODOS:
        crudo["modo"] = valor
    elif campo == "hora_corte" and (valor in ("", "no") or re.match(r"^([01]\d|2[0-3]):[0-5]\d$", valor)):
        crudo["hora_corte"] = "" if valor == "no" else valor
    else:
        sys.exit(f"No entiendo «{campo} {valor}». Mirá: python3 scripts/agentes/autonomia.py (sin argumentos).")
    ruta.write_text(json.dumps(crudo, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return f"Listo: {campo} = {crudo[campo] or 'sin hora de corte'}."


def texto_modo(m: str) -> str:
    return {
        "backend": "backend primero (Go y API; las pantallas se anotan en docs/tareas/FRONTEND-PENDIENTE.md)",
        "diseno": "diseño (el diseñador dibuja las pantallas pendientes en estilo Mostrador; no se programa nada con el diseño sin aprobar: vos con /pos:disenar; las secundarias, también el Dueño delegado)",
        "completo": "completo (backend y pantalla en la misma tarea)",
        "frontend": "frontend (se programan solo las pantallas con diseño aprobado)",
    }[m]


def main() -> int:
    a = sys.argv[1:]
    d = cargar()
    if a[:1] == ["ver"]:
        n = d["nivel"]
        print(f"Autonomía: nivel {n} · {NOMBRES[n]}")
        print(f"  Trabaja hasta: {d['limite']} · {d['carriles']} carril(es) · modo {texto_modo(d['modo'])}")
        print(f"  Hora de corte: {d['hora_corte'] or 'sin hora de corte'}")
        print(f"  Decide solo: {DECIDE[n]}.")
        print(f"  Frena y te espera: {FRENA[n]}.")
        print(f"  Nunca decide solo: {NUNCA}.")
        print("  Cambiar: python3 scripts/agentes/autonomia.py poner nivel|limite|modo|carriles|hora_corte <valor>")
    elif a[:1] == ["breve"]:
        print(f"Autonomía: nivel {d['nivel']} ({NOMBRES[d['nivel']]}) · límite {d['limite']} · modo {d['modo']} · {d['carriles']} carril(es).")
    elif a[:1] == ["valor"] and len(a) == 2 and a[1] in d:
        v = d[a[1]]
        print(" ".join(v) if isinstance(v, list) else v)
    elif a[:1] == ["reglas"]:
        print(json.dumps(reglas(d), ensure_ascii=False))
    elif a[:1] == ["poner"] and len(a) == 3:
        print(guardar(a[1], a[2]))
    else:
        print(__doc__)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
