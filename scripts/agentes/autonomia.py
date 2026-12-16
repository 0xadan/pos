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
                                        # motores claude,agy,agy (uno por carril; uno solo = todos; «no» = claude)
                                        # modelo.agy gemini-4-neon-high · esfuerzo.agy high (o «no»)
  autonomia.py motor <carril> [modelo|esfuerzo]   # qué agente CLI usa c1, c2… (POS_MOTORES pisa al archivo)
  autonomia.py motores                  # los de cada carril, separados por comas
"""
from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

DEFECTO = {"nivel": 3, "limite": "PC-4", "modo": "backend", "carriles": 3, "hora_corte": "", "fuera_de_backend": ["T-PC4-06", "T-PC6-08"],
           "motores": [], "opciones_motor": {}, "solo_claude": []}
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
# Los motores son los que tienen «correr_<motor>» en motores.sh: sumar uno se hace ahí y en ningún otro lado.
MOTORES = tuple(re.findall(r"^correr_(\w+)\(\)", (Path(__file__).resolve().parent / "motores.sh").read_text(encoding="utf-8"), re.M))
OPCIONES = ("modelo", "esfuerzo")
ESFUERZOS = ("none", "low", "medium", "high", "xhigh", "max")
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


def leer_motores(texto: str) -> list[str]:
    """«claude,agy,agy» → lista validada. Vacío o «no» = sin configurar (todos claude)."""
    if texto.strip().lower() in ("", "no"):
        return []
    lista = [m.strip().lower() for m in texto.split(",")]
    malos = [m or "(vacío)" for m in lista if m not in MOTORES]
    if malos or len(lista) > 4:
        sys.exit(f"Motores inválidos: {texto}. Va uno por carril (hasta 4), separados por comas: {', '.join(MOTORES)}.")
    return lista


def motores(datos: dict | None = None) -> list[str]:
    """El motor de c1…cN. Un solo motor vale para todos; un carril sin motor usa claude."""
    d = datos or cargar()
    fijos = os.environ.get("POS_MOTORES", "")
    lista = leer_motores(fijos if fijos.strip() else ",".join(d.get("motores") or []))
    n = int(os.environ.get("POS_CARRILES") or d["carriles"])
    if len(lista) == 1:
        return lista * n
    return (lista + ["claude"] * n)[:n]


def motor_de(carril: str, datos: dict | None = None) -> str:
    m = re.match(r"^c([1-4])$", carril)
    lista = motores(datos)
    return lista[int(m.group(1)) - 1] if m and int(m.group(1)) <= len(lista) else "claude"


def opcion_motor(motor: str, campo: str, datos: dict | None = None) -> str:
    return str(((datos or cargar()).get("opciones_motor") or {}).get(motor, {}).get(campo, ""))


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
    elif campo == "motores":
        crudo["motores"] = leer_motores(valor)
    elif (m := re.match(r"^(modelo|esfuerzo)\.(\w+)$", campo)) and m.group(2) in MOTORES:
        opcion, motor = m.groups()
        quitar = valor.lower() == "no"
        if not quitar and not (valor in ESFUERZOS if opcion == "esfuerzo" else re.match(r"^[A-Za-z0-9][\w.:\[\]-]*$", valor)):
            sys.exit(f"No entiendo «{campo} {valor}».")
        propias = crudo.setdefault("opciones_motor", {}).setdefault(motor, {})
        propias.pop(opcion, None) if quitar else propias.update({opcion: valor})
        ruta.write_text(json.dumps(crudo, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        return f"Listo: {campo} = {'el que trae el motor' if quitar else valor}."
    else:
        sys.exit(f"No entiendo «{campo} {valor}». Mirá: python3 scripts/agentes/autonomia.py (sin argumentos).")
    ruta.write_text(json.dumps(crudo, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    if campo == "motores":
        return f"Listo: motores = {', '.join(crudo[campo]) or 'claude en todos los carriles'}."
    return f"Listo: {campo} = {crudo[campo] or 'sin hora de corte'}."


def texto_motores(d: dict) -> str:
    def uno(m: str) -> str:
        extra = " ".join(v for v in (opcion_motor(m, o, d) for o in OPCIONES) if v)
        return f"{m} ({extra})" if extra else m

    t = " · ".join(f"c{i} {uno(m)}" for i, m in enumerate(motores(d), 1))
    return t + (f". Solo claude: {', '.join(d['solo_claude'])} y lo que resulte de riesgo alto" if d.get("solo_claude") else "")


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
        print(f"  Motores: {texto_motores(d)}")
        print(f"  Decide solo: {DECIDE[n]}.")
        print(f"  Frena y te espera: {FRENA[n]}.")
        print(f"  Nunca decide solo: {NUNCA}.")
        print("  Cambiar: python3 scripts/agentes/autonomia.py poner nivel|limite|modo|carriles|hora_corte|motores <valor>")
    elif a[:1] == ["breve"]:
        print(f"Autonomía: nivel {d['nivel']} ({NOMBRES[d['nivel']]}) · límite {d['limite']} · modo {d['modo']} · {d['carriles']} carril(es): {', '.join(motores(d))}.")
    elif a[:1] == ["valor"] and len(a) == 2 and a[1] in d:
        v = d[a[1]]
        print(" ".join(v) if isinstance(v, list) else v)
    elif a[:1] == ["motores"]:
        print(",".join(motores(d)))
    elif a[:1] == ["motor"] and len(a) == 2:
        print(motor_de(a[1], d))
    elif a[:1] == ["motor"] and len(a) == 3 and a[2] in OPCIONES:
        print(opcion_motor(motor_de(a[1], d), a[2], d))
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
