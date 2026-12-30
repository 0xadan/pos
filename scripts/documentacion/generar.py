#!/usr/bin/env python3
"""Genera docs/sistema/generado/ desde el código y controla la documentación del sistema.

Uso:
  python3 scripts/documentacion/generar.py           # escribe las listas
  python3 scripts/documentacion/generar.py --check   # no escribe: sale con 1 si algo quedó viejo

Las listas tienen un dato por línea, para consultarlas con grep: rutas.md, tablas.md, columnas.md, eventos.md y
configuracion.md. Todo sale de leer archivos del repo; no compila, no abre la base del local y no sale a la red. El
esquema se arma aplicando las migraciones en una base en memoria.

--check falla si:
  - una lista no coincide con el código, falta o sobra;
  - un documento de docs/sistema/ o de .claude/rules/, o CLAUDE.md, nombra una ruta del repo que no existe o tiene un
    enlace relativo roto;
  - un documento pasa su tamaño máximo (ver limite).

Si el código cambia de forma y el lector no lo entiende, corta con un mensaje (ErrorLectura): es mejor que una lista
incompleta. Solo usa la biblioteca estándar. Necesita Python 3.9 y SQLite 3.37 (tablas STRICT).
"""
from __future__ import annotations

import fnmatch
import json
import posixpath
import re
import sqlite3
import subprocess
import sys
from contextlib import closing
from pathlib import Path

SALIDA = "docs/sistema/generado"
COMANDO = "python3 scripts/documentacion/generar.py"
SQLITE_MINIMO = (3, 37, 0)

PERMISOS = "backend/internal/shared/permisos/rutas.go"
SESION = "backend/internal/shared/sesion/http.go"
CELULAR = "backend/internal/shared/permisos/celular.go"
AVISOS = "backend/internal/shared/tiemporeal/avisos.go"
DUENOS = "backend/internal/cruces_tablas_test.go"
CONFIG_GO = "backend/internal/shared/config/config.go"


class ErrorLectura(Exception):
    """El código cambió de forma y el script no lo sabe leer."""


# ---------------------------------------------------------------------------
# Archivos y Go
# ---------------------------------------------------------------------------


class Repo:
    """Archivos del repo, con su texto leído una sola vez."""

    def __init__(self, raiz: Path, archivos: list[str]):
        self.raiz = raiz
        self.archivos = sorted(archivos)
        self._textos: dict[str, str] = {}

    @classmethod
    def de_git(cls, raiz: Path) -> "Repo":
        """Los seguidos por git y los nuevos sin ignorar, si siguen en el disco."""
        r = subprocess.run(["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"],
                           cwd=raiz, capture_output=True, text=True, check=True)
        return cls(raiz, sorted({a for a in r.stdout.split("\0") if a and (raiz / a).is_file()}))

    def texto(self, archivo: str) -> str:
        if archivo not in self._textos:
            if not (self.raiz / archivo).is_file():
                raise ErrorLectura(f"falta {archivo}")
            self._textos[archivo] = (self.raiz / archivo).read_text(encoding="utf-8")
        return self._textos[archivo]

    def go(self, *carpetas: str) -> list[str]:
        """Los .go sin pruebas."""
        carpetas = carpetas or ("backend/",)
        return [a for a in self.archivos
                if a.endswith(".go") and not a.endswith("_test.go") and a.startswith(carpetas)]


def funcion_que_contiene(texto: str, posicion: int) -> tuple[str, str]:
    """(nombre, tipo del receptor) de la función de primer nivel que contiene la posición. gofmt deja `func` en la columna 0."""
    ultima = None
    for m in re.finditer(r"^func (?:\((?:\w+ )?\*?(\w+)[^)]*\) )?(\w+)", texto, re.M):
        if m.start() > posicion:
            break
        ultima = m
    return (ultima[2], ultima[1] or "") if ultima else ("", "")


def linea_comentada(texto: str, posicion: int) -> bool:
    inicio = texto.rfind("\n", 0, posicion) + 1
    return texto[inicio:posicion].lstrip().startswith("//")


def modulo_de(archivo: str) -> str:
    """El módulo de internal/ o cmd."""
    m = re.match(r"backend/internal/(\w+)/", archivo)
    return m[1] if m else "cmd"


# ---------------------------------------------------------------------------
# rutas.md
# ---------------------------------------------------------------------------

RE_REGISTRO = re.compile(r'mux\.Handle(?:Func)?\(\s*"([^"]*)"(?:\s*\+\s*(\w+))?\s*,\s*(func\(|[\w.]+)')
RE_CONST_RUTA = re.compile(r'(\w+)\s*=\s*"(/[^"]*)"')


def leer_permisos(repo: Repo) -> dict[str, str]:
    """Patrón del mux → quién puede usarlo."""
    texto = repo.texto(PERMISOS)
    permisos: dict[str, str] = {}
    for mapa, quien in (("Vedadas", "solo Dueño"), ("Permitidas", "Cajero y Dueño")):
        m = re.search(r"^var " + mapa + r" = map\[string\]bool\{\n(.*?)^\}", texto, re.M | re.S)
        if not m:
            raise ErrorLectura(f"no encontré el mapa {mapa} en {PERMISOS}")
        for patron in re.findall(r'^\s*"([^"]+)":\s*true', m[1], re.M):
            permisos[patron] = quien
    return permisos


# Los accesos de permisos.Acceso, como se muestran.
ACCESOS = {"Publica": "sin vincular", "Vinculado": "vinculado", "ConOperador": "con operador", "SoloDueno": "solo Dueño",
           "DuenoOEncargado": "Dueño o Encargado"}


def cuerpo_de_mapa(repo: Repo, archivo: str, nombre: str, tipo: str) -> list[str]:
    """Las entradas, una por renglón y sin comentarios, de un mapa declarado al principio de un renglón."""
    m = re.search(r"^var " + nombre + r" = " + re.escape(tipo) + r"\{(?:\}|\n(.*?)^\})", repo.texto(archivo), re.M | re.S)
    if not m:
        raise ErrorLectura(f"no encontré el mapa {nombre} en {archivo}")
    renglones = (re.sub(r"\s*//.*$", "", x).strip() for x in (m[1] or "").splitlines())
    return [x for x in renglones if x]


def leer_celular(repo: Repo) -> dict[str, str]:
    """Patrón del mux → qué se le pide a un celular. Lo que no está no se le atiende."""
    accesos = {}
    for renglon in cuerpo_de_mapa(repo, CELULAR, "Celular", "map[string]Acceso"):
        m = re.fullmatch(r'"([^"]+)":\s*(\w+),', renglon)
        if not m or m[2] not in ACCESOS:
            raise ErrorLectura(f"{CELULAR}: no entendí el acceso de: {renglon}")
        accesos[m[1]] = ACCESOS[m[2]]
    return accesos


def sin_sesion(repo: Repo) -> set[str]:
    """Las rutas de /api que sesion.Exigir deja pasar sin sesión (función protegida)."""
    texto = repo.texto(SESION)
    consts = dict(RE_CONST_RUTA.findall(texto))
    m = re.search(r"^func protegida\(.*?^\}", texto, re.M | re.S)
    pares = re.findall(r"http\.Method(\w+) && \(?((?:p == \w+(?: \|\| )?)+)", m[0]) if m else []
    libres = {f"{metodo.upper()} {consts[c]}" for metodo, cond in pares for c in re.findall(r"p == (\w+)", cond)}
    if not libres:
        raise ErrorLectura(f"no pude leer qué rutas van sin sesión en {SESION} (protegida)")
    return libres


def donde_esta_el_manejador(repo: Repo, archivo: str, expresion: str, posicion: int) -> str:
    """Archivo y función del manejador; si va escrito en el registro, el archivo del registro."""
    if expresion == "func(":
        nombre, _ = funcion_que_contiene(repo.texto(archivo), posicion)
        return f"{archivo} {nombre} (en el registro)"
    nombre = expresion.split(".")[-1]
    carpeta = posixpath.dirname(archivo)
    hermanos = [a for a in repo.go(carpeta + "/") if posixpath.dirname(a) == carpeta]
    con = [a for a in [archivo, *hermanos] if re.search(rf"^func (?:\([^)]*\) )?{nombre}\(", repo.texto(a), re.M)]
    if not con:
        raise ErrorLectura(f"no encontré la función {nombre} que registra {archivo}")
    return f"{con[0]} {nombre}"


def lista_rutas(repo: Repo) -> str:
    permisos, libres, celular = leer_permisos(repo), sin_sesion(repo), leer_celular(repo)
    filas, vistas = [], set()
    for archivo in repo.go("backend/internal/", "backend/cmd/server/"):
        texto = repo.texto(archivo)
        consts = dict(RE_CONST_RUTA.findall(texto))
        for m in RE_REGISTRO.finditer(texto):
            if linea_comentada(texto, m.start()):
                continue
            if m[2] and m[2] not in consts:
                raise ErrorLectura(f"{archivo}: no pude resolver la constante {m[2]} de una ruta")
            patron = m[1] + (consts[m[2]] if m[2] else "")
            metodo, _, ruta = patron.partition(" ")
            if patron in vistas:
                raise ErrorLectura(f"{archivo}: la ruta {patron} está registrada dos veces")
            vistas.add(patron)
            protegida = re.match(r"/(api|ws)(/|$)", ruta) and patron not in libres
            quien = permisos.get(patron, "SIN CLASIFICAR") if protegida else "sin sesión"
            filas.append((ruta, metodo, quien, celular.get(patron, "-"), modulo_de(archivo), donde_esta_el_manejador(repo, archivo, m[3], m.start())))
    sobran = sorted(set(permisos) - vistas)
    if sobran:
        raise ErrorLectura(f"{PERMISOS} clasifica rutas que no encontré registradas: {', '.join(sobran)}")
    sobran = sorted(set(celular) - vistas)
    if sobran:
        raise ErrorLectura(f"{CELULAR} abre rutas que no encontré registradas: {', '.join(sobran)}")
    return documento(
        "Rutas del servidor",
        [f"{len(filas)} rutas, ordenadas por ruta. Ejemplo: `grep '/api/clientes' {SALIDA}/rutas.md`.",
         f"«Quién» sale de `{PERMISOS}` y de `{SESION}`. «Sin sesión» es que no pide pantalla emparejada.",
         f"«Celular» sale de `{CELULAR}`: qué se le pide a un celular; con «-» no se le atiende.",
         "No dice si además se pide el PIN: eso lo decide cada manejador o su servicio."],
        [("", ["Ruta", "Método", "Quién", "Celular", "Módulo", "Manejador (archivo y función)"], sorted(filas))])


# ---------------------------------------------------------------------------
# tablas.md y columnas.md
# ---------------------------------------------------------------------------


def migrar(repo: Repo, con: sqlite3.Connection) -> dict[str, tuple[str, str]]:
    """Aplica todas las migraciones. Por tabla o vista, en cuál se creó y cuál le cambió la forma por última vez."""
    if sqlite3.sqlite_version_info < SQLITE_MINIMO:
        raise ErrorLectura(f"SQLite {sqlite3.sqlite_version} es viejo para las migraciones; hace falta 3.37 o más")
    # Los mismos PRAGMA que cambian el resultado en la conexión de escritura (backend/internal/shared/db/base.go).
    con.execute("PRAGMA foreign_keys = ON")
    con.execute("PRAGMA recursive_triggers = ON")
    creada: dict[str, tuple[str, str]] = {}
    forma: dict[str, str] = {}
    migraciones = [a for a in repo.archivos if re.fullmatch(r"backend/migrations/\d{4}_\w+\.sql", a)]
    if not migraciones:
        raise ErrorLectura("no hay migraciones en backend/migrations")
    for archivo in migraciones:
        try:
            con.executescript("BEGIN IMMEDIATE;\n" + repo.texto(archivo) + "\n;COMMIT;")
        except sqlite3.Error as e:
            raise ErrorLectura(f"no pude aplicar {archivo}: {e}") from e
        numero = posixpath.basename(archivo)[:4]
        ahora = {n: sql_plano(s) for n, s in con.execute(
            "SELECT name, sql FROM sqlite_master WHERE type IN ('table', 'view') AND sql IS NOT NULL")}
        creada = {n: creada[n] if forma.get(n) == s else (creada.get(n, (numero,))[0], numero) for n, s in ahora.items()}
        forma = ahora
    return {n: v for n, v in creada.items() if not n.startswith("sqlite_")}


def leer_duenos(repo: Repo) -> dict[str, str]:
    m = re.search(r"^var duenoDeTabla = map\[string\]\[\]string\{\n(.*?)^\}", repo.texto(DUENOS), re.M | re.S)
    if not m:
        raise ErrorLectura(f"no encontré duenoDeTabla en {DUENOS}")
    cuerpo = re.sub(r"//[^\n]*", "", m[1])
    return {t: mod for mod, tablas in re.findall(r'"(\w+)":\s*\{([^}]*)\}', cuerpo) for t in re.findall(r'"(\w+)"', tablas)}


def sql_plano(sql: str) -> str:
    return re.sub(r"\s+", " ", re.sub(r"--[^\n]*", "", sql)).strip()


def leer_trigger(sql: str) -> dict:
    """Momento, evento, si tiene condición y qué hace."""
    sql = sql_plano(sql)
    m = re.match(r"CREATE TRIGGER (?:IF NOT EXISTS )?\S+ (?:(BEFORE|AFTER|INSTEAD OF) )?(INSERT|UPDATE|DELETE)"
                 r"(?: OF (.+?))? ON \S+(?: FOR EACH ROW)?( WHEN .+?)? BEGIN (.*) END;?$", sql, re.I)
    if not m:
        raise ErrorLectura(f"no entendí el trigger: {sql[:120]}")
    cuerpo = m[5]
    mensajes = re.findall(r"RAISE\s*\(\s*(?:ABORT|FAIL|ROLLBACK)\s*,\s*'((?:[^']|'')*)'", cuerpo, re.I)
    escribe = sorted(set(re.findall(r"\b(?:INSERT (?:OR \w+ )?INTO|UPDATE(?: OR \w+)?|DELETE FROM) (\w+)", cuerpo, re.I)))
    # Un SELECT RAISE con su propio WHERE o CASE también es una condición.
    condicional = bool(m[4]) or not re.match(r"SELECT RAISE\s*\([^()]*\);?$", cuerpo.strip(), re.I)
    return {"momento": (m[1] or "BEFORE").upper(), "evento": m[2].upper(), "columnas": m[3] or "",
            "condicional": condicional, "impide": mensajes, "escribe": escribe}


def que_se_puede(triggers: list[dict]) -> tuple[str, str, str]:
    """(modificar, borrar, resumen) de una tabla según sus triggers que impiden."""
    def estado(evento: str) -> str:
        frenan = [t for t in triggers if t["evento"] == evento and t["impide"]]
        if any(not t["condicional"] and not t["columnas"] for t in frenan):
            return "nunca"
        return "con límites" if frenan else "sí"
    modificar, borrar = estado("UPDATE"), estado("DELETE")
    if modificar == borrar == "nunca":
        return modificar, borrar, "solo agregado"
    return modificar, borrar, "no se borra" if borrar == "nunca" else "-"


def listas_esquema(repo: Repo) -> tuple[str, str]:
    with closing(sqlite3.connect(":memory:", isolation_level=None)) as con:
        return armar_esquema(repo, con)


def armar_esquema(repo: Repo, con: sqlite3.Connection) -> tuple[str, str]:
    creada = migrar(repo, con)
    duenos = leer_duenos(repo)
    if set(creada) != set(duenos):
        raise ErrorLectura(f"{DUENOS} y las migraciones no coinciden: {', '.join(sorted(set(creada) ^ set(duenos)))}")
    maestro = con.execute("SELECT type, name, tbl_name, sql FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY name").fetchall()
    tipo = {n: t for t, n, _, _ in maestro if t in ("table", "view")}
    sql_tabla = {n: s for t, n, _, s in maestro if t == "table"}
    triggers = [(n, t, leer_trigger(s)) for ty, n, t, s in maestro if ty == "trigger"]

    tablas = []
    for nombre in sorted(creada):
        propios = [d for _, t, d in triggers if t == nombre]
        if tipo[nombre] == "view":
            modificar = borrar = "-"
            resumen = "vista"
        else:
            modificar, borrar, resumen = que_se_puede(propios)
        tablas.append((nombre, duenos[nombre], resumen, modificar, borrar, *creada[nombre], str(len(propios))))

    filas_trigger = []
    for nombre, tabla, d in triggers:
        cuando = f"{d['momento']} {d['evento']}" + (f" OF {d['columnas']}" if d["columnas"] else "")
        hace = []
        if d["impide"]:
            hace.append(("impide a veces: " if d["condicional"] else "impide siempre: ") + "; ".join(dict.fromkeys(d["impide"])))
        if d["escribe"]:
            hace.append("escribe en " + ", ".join(d["escribe"]))
        filas_trigger.append((tabla, nombre, cuando, ". ".join(hace) or "-"))

    unicos = []
    for tabla in sorted(sql_tabla):
        for _, indice, unico, origen, parcial in con.execute(f'PRAGMA index_list("{tabla}")').fetchall():
            if not unico or origen == "pk":
                continue
            columnas = [c or "(expresión)" for (_, _, c) in con.execute(f'PRAGMA index_info("{indice}")')]
            condicion = "-"
            if parcial:
                sql = sql_plano(con.execute("SELECT sql FROM sqlite_master WHERE name = ?", (indice,)).fetchone()[0])
                condicion = re.split(r" WHERE ", sql, maxsplit=1, flags=re.I)[1]
            unicos.append((tabla, ", ".join(columnas), condicion, "en la tabla" if origen == "u" else indice))

    vistas = sum(1 for t in tipo.values() if t == "view")
    doc_tablas = documento(
        "Tablas, triggers e índices únicos",
        [f"{len(tablas) - vistas} tablas y {vistas} vistas, tal como quedan con todas las migraciones aplicadas.",
         f"Ejemplo: `grep '| pago |' {SALIDA}/tablas.md` da la tabla, sus triggers y sus índices únicos.",
         f"El módulo dueño sale de `{DUENOS}` (`duenoDeTabla`).",
         "«Solo agregado» y «no se borra» se deducen de los triggers que lo impiden siempre. «Con límites» es que un trigger",
         "lo impide en algunos casos: el detalle está en la segunda lista. «Creada en» y «Último cambio» (de la definición) son números de migración."],
        [("Tablas y vistas", ["Tabla", "Módulo dueño", "Regla", "¿Se modifica?", "¿Se borra?", "Creada en", "Último cambio", "Triggers"], tablas),
         ("Triggers", ["Tabla", "Trigger", "Cuándo", "Qué hace"], sorted(filas_trigger)),
         ("Índices únicos", ["Tabla", "Columnas", "Solo si", "Índice"], sorted(unicos))])

    columnas = []
    for nombre in sorted(creada):
        referencias = {}
        for fila in con.execute(f'PRAGMA foreign_key_list("{nombre}")'):
            referencias[fila[3]] = f"{fila[2]}.{fila[4] or 'id'}"
        for _, col, tipo_col, obligatorio, defecto, pk, oculta in con.execute(f'PRAGMA table_xinfo("{nombre}")'):
            notas = []
            if pk:
                notas.append("clave primaria")
            elif obligatorio:
                notas.append("obligatoria")
            if oculta in (2, 3):
                notas.append("calculada")
            if defecto is not None:
                notas.append(f"por defecto {defecto}")
            columnas.append((f"{nombre}.{col}", tipo_col or "-", ", ".join(notas) or "-", referencias.get(col, "-")))
    doc_columnas = documento(
        "Columnas",
        [f"{len(columnas)} columnas de tablas y vistas, tal como quedan con todas las migraciones aplicadas.",
         f"Ejemplos: `grep '^| pago\\.' {SALIDA}/columnas.md` (una tabla) y `grep '| pago.id |' {SALIDA}/columnas.md`",
         "(quién la referencia). Los valores permitidos (`CHECK`) están en las migraciones: `tablas.md` dice cuáles."],
        [("", ["Columna", "Tipo", "Notas", "Referencia a"], columnas)])
    return doc_tablas, doc_columnas


# ---------------------------------------------------------------------------
# eventos.md
# ---------------------------------------------------------------------------

RE_EVENTO = re.compile(r'\b(Evento\w+)\s*(?:string\s*)?=\s*"(\w+)"')
RE_PUBLICA = re.compile(r"\.Publicar(?:SiNoHayPendiente)?\(\s*ctx,\s*tx,\s*(?:\w+\.)?(Evento\w+)")
RE_REGISTRA = re.compile(r"\.Registrar\(\s*(?:\w+\.)?(Evento\w+),\s*(.+?),\s*([\w.]+(?:\{[^}\n]*\})?)\)\s*(?://.*)?$", re.M)


def quien_publica(repo: Repo, archivo: str, posicion: int, vistos: frozenset = frozenset()) -> set[str]:
    """La función que publica. Si es una ayuda («publicarX»), las del mismo paquete que la llaman."""
    nombre, _ = funcion_que_contiene(repo.texto(archivo), posicion)
    if not nombre.startswith("publicar"):
        return {f"{archivo} {nombre}"}
    if nombre in vistos:
        return set()
    carpeta = posixpath.dirname(archivo) + "/"
    out: set[str] = set()
    for otro in repo.go(carpeta):
        for m in re.finditer(rf"(?<!func )(?<!\) ){nombre}\(", repo.texto(otro)):
            if not linea_comentada(repo.texto(otro), m.start()):
                out |= quien_publica(repo, otro, m.start(), vistos | {nombre})
    return out


def politica(repo: Repo, archivo: str, expresion: str) -> str:
    """El texto outbox.Politica{…}, siguiendo la variable si hace falta."""
    if "{" in expresion:
        return expresion
    nombre = expresion.split(".")[-1]
    for a in [archivo, *repo.go("backend/internal/")]:
        m = re.search(rf"\b{nombre}\s*:?=\s*(outbox\.Politica\{{[^}}]*\}})", repo.texto(a))
        if m:
            return m[1]
    raise ErrorLectura(f"{archivo}: no encontré la política {expresion}")


def donde_se_maneja(repo: Repo, archivo: str, posicion: int, expresion: str) -> str:
    """Archivo del manejador, a partir de lo que se le pasa a Registrar."""
    if re.fullmatch(r"\w+", expresion):  # el propio receptor: func (m *Manejador…) Registrar
        nombre = funcion_que_contiene(repo.texto(archivo), posicion)[1]
        patron = rf"^func \(\w* ?\*?{nombre}\) Manejar\("
    else:
        nombre = expresion.split("(")[0].split(".")[-1]
        patron = rf"^func (?:\([^)]*\) )?{nombre}\([^\n]*(?:Manejador|\*\w+) \{{"
    con = [a for a in repo.go("backend/internal/") if re.search(patron, repo.texto(a), re.M)]
    if len(con) != 1:
        raise ErrorLectura(f"{archivo}: no pude ubicar el manejador {nombre} ({len(con)} candidatos)")
    return f"{con[0]} {nombre}"


def lista_avisos(repo: Repo, archivos: list[str]) -> set[tuple]:
    """Los .Publicar(tipo, datos) del WebSocket; los del outbox llevan el contexto primero."""
    avisos = set()
    for a in archivos:
        texto = repo.texto(a)
        vecinos = [b for b in archivos if posixpath.dirname(b) == posixpath.dirname(a)]

        def anotar(nombre: str, archivo: str, pos: int) -> None:
            v = [x for b in vecinos for x in re.findall(rf'\b{nombre}\s*=\s*"(\w+)"', repo.texto(b))]
            if not v:
                raise ErrorLectura(f"{archivo}: no pude resolver el aviso {nombre}")
            avisos.add((v[0], modulo_de(archivo), f"{archivo} {funcion_que_contiene(repo.texto(archivo), pos)[0]}"))

        for m in re.finditer(r"\.Publicar\((?!ctx\b)([\w.]+),", texto):
            if m[1] != "tipo":
                anotar(m[1], a, m.start())
                continue
            # Una función que solo reenvía el tipo que recibe: cuentan los que la llaman.
            puente = funcion_que_contiene(texto, m.start())[0]
            llamadas = [(b, c) for b in vecinos for c in re.finditer(rf"\.{puente}\((\w+),", repo.texto(b))]
            if not llamadas:
                raise ErrorLectura(f"{a}: nadie llama a {puente}, que manda avisos")
            for b, c in llamadas:
                anotar(c[1], b, c.start())
    return avisos


def destinos_de_avisos(repo: Repo, enviados: set[str]) -> dict[str, str]:
    """Aviso → quién lo recibe. Cada aviso que se manda tiene que estar decidido en uno solo de los dos mapas."""
    caja = set()
    for renglon in cuerpo_de_mapa(repo, AVISOS, "AvisosSoloCaja", "map[string]bool"):
        m = re.fullmatch(r'"(\w+)":\s*true,', renglon)
        if not m:
            raise ErrorLectura(f"{AVISOS}: no entendí en AvisosSoloCaja: {renglon}")
        caja.add(m[1])
    celular = {}
    for renglon in cuerpo_de_mapa(repo, AVISOS, "avisosCelular", "map[string][]string"):
        m = re.fullmatch(r'"(\w+)":\s*\{([^}]+)\},', renglon)
        if not m:
            raise ErrorLectura(f"{AVISOS}: no entendí en avisosCelular (cada aviso lleva sus roles): {renglon}")
        # El rol va escrito ("DUENO") o como constante (operador.RolDueno).
        roles = [x.strip().strip('"').split(".")[-1].removeprefix("Rol").upper() for x in m[2].split(",") if x.strip()]
        celular[m[1]] = f"caja y celular ({', '.join(roles)})"
    for que, avisos in (("sin destino decidido", enviados - caja - set(celular)),
                        ("en los dos mapas", caja & set(celular)),
                        ("con destino pero que nadie manda", (caja | set(celular)) - enviados)):
        if avisos:
            raise ErrorLectura(f"{AVISOS}: avisos {que}: {', '.join(sorted(avisos))}")
    return {**dict.fromkeys(caja, "caja"), **celular}


def lista_eventos(repo: Repo) -> str:
    archivos = repo.go("backend/internal/", "backend/cmd/server/")
    valores = {n: v for a in archivos for n, v in RE_EVENTO.findall(repo.texto(a))}
    publican: dict[str, set[str]] = {}
    manejan: dict[str, tuple[str, str, str]] = {}
    for a in archivos:
        texto = repo.texto(a)
        for m in RE_PUBLICA.finditer(texto):
            publican.setdefault(valores[m[1]], set()).update(quien_publica(repo, a, m.start()))
        for m in RE_REGISTRA.finditer(texto):
            pol = politica(repo, a, m[3])
            tope = re.search(r"MaxIntentos: (?:\w+\.)?(\w+)", pol)
            manejan[valores[m[1]]] = (donde_se_maneja(repo, a, m.start(), m[2]),
                                      "fiscal" if "CarrilFiscal" in pol else "caja",
                                      tope[1] if tope else "MaxIntentosPorDefecto")
    if set(publican) != set(manejan):
        raise ErrorLectura(f"eventos sin quien los publique o los maneje: {', '.join(sorted(set(publican) ^ set(manejan)))}")
    if not manejan:
        raise ErrorLectura("no encontré eventos del outbox")
    eventos = [(e, *manejan[e]) for e in sorted(manejan)]
    emisores = sorted((e, modulo_de(x), x) for e, xs in publican.items() for x in xs)

    avisos = lista_avisos(repo, archivos)
    destinos = destinos_de_avisos(repo, {a[0] for a in avisos})
    return documento(
        "Eventos del outbox y avisos por WebSocket",
        [f"{len(eventos)} eventos. Ejemplo: `grep VentaConfirmada {SALIDA}/eventos.md`.",
         "El outbox es la cola de efectos que se guarda en la misma transacción que el dato; los carriles y los reintentos se",
         "explican en `docs/sistema/arquitectura/segundo-plano.md`. «Intentos» es el nombre de la constante del tope.",
         "Los avisos son mensajes a la pantalla: no se guardan y, si nadie escucha, se pierden. Falta en la lista `hola`, el",
         "saludo que manda `backend/internal/shared/tiemporeal/ws.go` al conectar.",
         f"«Destino» sale de `{AVISOS}`: «caja» es la PC y su visor; un celular solo recibe lo que dice su rol."],
        [("Eventos", ["Evento", "Lo maneja (archivo y función o tipo)", "Carril", "Intentos"], eventos),
         ("Quién publica cada evento", ["Evento", "Módulo", "Archivo y función"], emisores),
         ("Avisos por WebSocket", ["Tipo", "Destino", "Módulo", "Archivo y función que lo manda"],
          [(t, destinos[t], m, f) for t, m, f in sorted(avisos)])])


# ---------------------------------------------------------------------------
# configuracion.md
# ---------------------------------------------------------------------------

RE_VARIABLE = re.compile(r"\bPOS_[A-Z0-9_]*[A-Z0-9]\b")
# comercio.json tiene los datos del local: la lista nombra las claves, no los valores.
SIN_VALORES = {"comercio.json"}


def valor_por_defecto(texto: str, expresion: str) -> str:
    """El segundo argumento de leer(…): un literal, una constante o una carpeta dentro de otra."""
    expresion = expresion.strip()
    if m := re.fullmatch(r'"([^"]*)"', expresion):
        return m[1]
    if m := re.fullmatch(r'filepath\.Join\(c\.(\w+), "(\w+)"\)', expresion):
        base = re.search(rf'\b{m[1]}[:\s]*=?\s*leer\("(\w+)"', texto)
        return f"${base[1]}/{m[2]}" if base else expresion
    if m := re.search(rf'\b{re.escape(expresion)}\s*=\s*"([^"]*)"', texto):
        return m[1]
    raise ErrorLectura(f"{CONFIG_GO}: no entendí el valor por defecto {expresion}")


def variables_backend(repo: Repo) -> list[tuple]:
    texto = repo.texto(CONFIG_GO)
    defecto = {v: valor_por_defecto(texto, d) for v, d in re.findall(r'leer\("(\w+)", ((?:[^()\n]|\([^()]*\))+?)\)', texto)}
    lectores: dict[str, set[str]] = {}
    valores: dict[str, str] = {}
    for a in repo.go():
        t = repo.texto(a)
        for v in re.findall(r'(?:[gG]etenv|leer|LookupEnv)\("(\w+)"', t):
            lectores.setdefault(v, set()).add(a)
        # Sin definir vale una constante del mismo archivo: modo := getenv("V"); if modo == "" { return constante, nil }
        for v, c in re.findall(r'getenv\("(\w+)"\)\n\s*if \w+ == "" \{\n\s*return (\w+), nil', t):
            defecto[v] = valor_por_defecto(t, c)
        for v, op in re.findall(r'"(POS_\w+) desconocido: %q \(([^)]*)\)', t):
            valores[v] = op
    if not defecto:
        raise ErrorLectura(f"{CONFIG_GO}: no encontré variables")
    return sorted((v, defecto.get(v, "-"), valores.get(v, "-"), ", ".join(sorted(a))) for v, a in lectores.items())


def es_guion(archivo: str) -> bool:
    """Lo que se corre o arma el entorno fuera del backend, sin cada prueba suelta."""
    if re.search(r"_test\.|\.(spec|test)\.ts$|\.md$", archivo) or archivo.startswith(("backend/", "docs/", "testdata/", "scripts/documentacion/")):
        return False
    return (archivo == "Makefile" or archivo.startswith(("scripts/", "frontend/e2e/", "frontend/diseno/", ".github/", ".agents/", "plugins/"))
            or re.fullmatch(r"frontend/[^/]+\.config\.\w+", archivo) is not None)


def variables_guiones(repo: Repo) -> list[tuple]:
    filas = []
    for a in filter(es_guion, repo.archivos):
        try:
            crudo = repo.texto(a)
        except UnicodeDecodeError:
            continue
        if "POS_" not in crudo:
            continue
        texto = re.sub(r"^\s*(#|//).*$", "", crudo, flags=re.M)
        for v in sorted(set(RE_VARIABLE.findall(texto))):
            # ${V:-x}, ${V:=x} y ${V-x}; un $(…) o ${…} adentro queda tal cual.
            por_defecto = re.search(r"\$\{" + v + r":?[-=]((?:\$\{[^{}]*\}|\$\([^()]*\)|[^{}])*)\}", texto)
            lee = por_defecto or re.search(r"\$\{?" + v + r"\b|env\.(?:" + v + r"\b)|(?:environ(?:\.get)?|getenv|var|var_os)[(\[]\s*['\"]" + v, texto)
            fija = re.search(r"(?<![\w$])" + v + r"['\"]?\s*(?:=(?!=)|:(?![-=?+]))", texto)
            uso = " y ".join(x for x, si in (("la lee", lee), ("la fija", fija)) if si) or "la nombra"
            filas.append((v, a, uso, por_defecto[1] if por_defecto and por_defecto[1] else "-"))
    return sorted(filas)


def aplanar(valor, prefijo: str = "") -> list[tuple[str, str]]:
    if isinstance(valor, dict) and valor:
        return [par for k, v in valor.items() for par in aplanar(v, f"{prefijo}.{k}" if prefijo else k)]
    return [(prefijo, json.dumps(valor, ensure_ascii=False))]


def lista_configuracion(repo: Repo) -> str:
    go = repo.go("backend/internal/", "backend/cmd/server/")
    lectores: dict[str, set[str]] = {}
    for a in go:
        for n in re.findall(r'"([a-z][a-z0-9_]*\.json)"', repo.texto(a)):
            lectores.setdefault(n, set()).add(a)
    propios = {posixpath.basename(a): a for a in repo.archivos if re.fullmatch(r"config/[^/]+\.json", a)}
    archivos, claves = [], []
    for n in sorted(set(propios) | set(lectores)):
        origen = propios[n] if n in propios else "no está en el repo: lo crea la pantalla de Configuración"
        archivos.append((n, origen, ", ".join(sorted(lectores.get(n, {"nadie"})))))
        if n in propios:
            for clave, valor in aplanar(json.loads(repo.texto(propios[n]))):
                claves.append((n, clave, "(dato del local)" if n in SIN_VALORES else valor))
    return documento(
        "Variables de entorno y archivos de configuración",
        [f"Ejemplos: `grep POS_MP {SALIDA}/configuracion.md` y `grep '| features.json |' {SALIDA}/configuracion.md`.",
         "La segunda lista no incluye las variables que usa una sola prueba (`*.spec.ts`, `*_test.sh`).",
         "«Valor en el repo» es el de `config/`, que se copia al instalar; en la PC del local rige `/var/lib/pos/config/`.",
         "Si falta un archivo o una clave, vale lo que diga el código que lo lee."],
        [("Variables que lee el backend", ["Variable", "Por defecto", "Valores", "La lee"], variables_backend(repo)),
         ("Variables en los guiones, el Makefile y el CI", ["Variable", "Archivo", "Uso", "Por defecto ahí"], variables_guiones(repo)),
         ("Archivos de config/", ["Archivo", "Dónde está", "Quién lo nombra en el backend"], archivos),
         ("Claves de config/", ["Archivo", "Clave", "Valor en el repo"], claves)])


# ---------------------------------------------------------------------------
# Salida
# ---------------------------------------------------------------------------


def documento(titulo: str, intro: list[str], listas: list[tuple[str, list[str], list[tuple]]]) -> str:
    out = [f"# {titulo}", "", f"GENERADO, no editar a mano. Se regenera con `{COMANDO}`.", *intro]
    for nombre, encabezado, filas in listas:
        out += [""] + ([f"## {nombre}", ""] if nombre else [])
        out += ["| " + " | ".join(encabezado) + " |", "|" + " :--- |" * len(encabezado)]
        out += ["| " + " | ".join(re.sub(r"\s+", " ", str(c)).replace("|", "\\|") for c in f) + " |" for f in filas]
    return "\n".join(out) + "\n"


def generar(repo: Repo) -> dict[str, str]:
    tablas, columnas = listas_esquema(repo)
    return {"rutas.md": lista_rutas(repo), "tablas.md": tablas, "columnas.md": columnas,
            "eventos.md": lista_eventos(repo), "configuracion.md": lista_configuracion(repo)}


# ---------------------------------------------------------------------------
# Control
# ---------------------------------------------------------------------------


def es_documento(archivo: str) -> bool:
    return archivo == "CLAUDE.md" or (archivo.endswith(".md") and archivo.startswith(("docs/sistema/", ".claude/rules/")))


def limite(archivo: str) -> tuple[int, int] | None:
    """(líneas, bytes) como máximo; None si no tiene. 0 bytes es sin tope."""
    if archivo == "CLAUDE.md":
        return 200, 12 * 1024
    if archivo == "docs/sistema/README.md":
        return 100, 0
    if (not archivo.startswith("docs/sistema/") or archivo.startswith(SALIDA + "/")
            or archivo in ("docs/sistema/HALLAZGOS.md", "docs/sistema/AVANCE.md")):
        return None
    return 200, 0


def sin_bloques(texto: str) -> str:
    """Vacía los bloques ``` (diagramas y comandos) sin correr las líneas."""
    return re.sub(r"^```.*?^```", lambda m: "\n" * m[0].count("\n"), texto, flags=re.M | re.S)


def ancla(titulo: str) -> str:
    """El ancla que arma GitHub para un título."""
    limpio = re.sub(r"[`*]|\[([^\]]*)\]\([^)]*\)", r"\1", titulo).strip().lower()
    return re.sub(r"[^\w\- ]", "", limpio).replace(" ", "-")


# Los documentos nombran archivos desde la raíz o desde estas carpetas (`pos/servicio/cobro.go`, `shared/dinero`).
BASES = ("", "backend/", "backend/internal/", "frontend/", "frontend/src/")


RE_EXTENSION = re.compile(r"\.(?:go|ts|svelte|sql|sh|py|rs)$")


class Control:
    def __init__(self, repo: Repo):
        self.repo = repo
        self.archivos = set(repo.archivos)
        self.carpetas = {""}
        for a in repo.archivos:
            while a := posixpath.dirname(a):
                self.carpetas.add(a)
        self.todo = self.archivos | self.carpetas

    def ignorado(self, ruta: str) -> bool:
        """Lo que git ignora (dist/, .dev-data/) puede no estar."""
        return subprocess.run(["git", "check-ignore", "-q", "--no-index", ruta], cwd=self.repo.raiz,
                              capture_output=True).returncode == 0

    def faltan(self, texto: str) -> list[str]:
        """Las palabras de un `texto` entre comillas de código que parecen una ruta del repo y no existen."""
        return [p for p in texto.split() if self.falta(p)]

    def falta(self, nombre: str) -> bool:
        """Ante la duda, no avisa."""
        if not re.fullmatch(r"[\w.*@-]+(?:/[\w.*@-]+)+/?", nombre):
            return False  # sin carpeta, absoluta, con <marcador>, {id}, espacios, ~ o $
        nombre = nombre.rstrip("/")
        primera = nombre.split("/")[0]
        bases = [b for b in BASES if (b + primera) in self.carpetas]
        if not bases:
            # No empieza en una carpeta del repo. Con extensión de código es una carpeta renombrada; sin ella puede ser
            # application/json, dist/ o golang.org/x/…
            return bool(RE_EXTENSION.search(nombre)) and "*" not in nombre and not self.ignorado(nombre)
        # `fiscal/servicio.PlazoEmision` y `shared/dinero.Redondear` nombran algo de un paquete.
        sin_identificador = re.sub(r"\.[A-Z]\w*$", "", nombre)
        for b in bases:
            for n in {nombre, sin_identificador}:
                if "*" in n:
                    if any(fnmatch.fnmatchcase(x, b + n) for x in self.todo):
                        return False
                elif b + n in self.todo or (n == nombre and self.ignorado(b + n)):
                    return False
        return True

    def enlace_roto(self, archivo: str, destino: str) -> bool:
        if re.match(r"[a-z][a-z0-9+.-]*:|/", destino, re.I) or "<" in destino:
            return False
        ruta, _, titulo = destino.partition("#")
        final = posixpath.normpath(posixpath.join(posixpath.dirname(archivo), ruta)) if ruta else archivo
        if final not in self.todo:
            return True
        if not titulo or not final.endswith(".md"):
            return False
        titulos = re.findall(r"^#+ (.+)$", sin_bloques(self.repo.texto(final)), re.M)
        return titulo.lower() not in {ancla(t) for t in titulos}

    def revisar_documento(self, archivo: str) -> list[str]:
        crudo = self.repo.texto(archivo)
        errores = []
        tope = limite(archivo)
        if tope:
            lineas, peso = len(crudo.splitlines()), len(crudo.encode("utf-8"))
            if lineas > tope[0]:
                errores.append(f"{archivo}: tiene {lineas} líneas; el máximo es {tope[0]}")
            if tope[1] and peso > tope[1]:
                errores.append(f"{archivo}: pesa {peso} bytes; el máximo es {tope[1]}")
        if archivo.startswith(SALIDA + "/"):
            return errores  # sale del código: alcanza con comparar la lista
        for n, linea in enumerate(sin_bloques(crudo).splitlines(), 1):
            for codigo in re.findall(r"`([^`]+)`", linea):
                errores += [f"{archivo}:{n}: nombra `{x}`, que no existe en el repo" for x in self.faltan(codigo)]
            for destino in re.findall(r"\]\(([^)\s]+)\)", re.sub(r"`[^`]*`", "", linea)):
                if self.enlace_roto(archivo, destino):
                    errores.append(f"{archivo}:{n}: el enlace {destino} no lleva a nada")
        return errores


def controlar(repo: Repo, listas: dict[str, str]) -> list[str]:
    errores = []
    for nombre, esperado in listas.items():
        ruta = f"{SALIDA}/{nombre}"
        if ruta not in repo.archivos:
            errores.append(f"{ruta}: falta. Corré {COMANDO}")
        elif repo.texto(ruta) != esperado:
            errores.append(f"{ruta}: quedó vieja. Corré {COMANDO}")
    for a in repo.archivos:
        if a.startswith(SALIDA + "/") and a[len(SALIDA) + 1:] not in listas:
            errores.append(f"{a}: no lo genera el script; borralo")
    control = Control(repo)
    for a in filter(es_documento, repo.archivos):
        errores += control.revisar_documento(a)
    return errores


def main(args: list[str]) -> int:
    if args not in ([], ["--check"]):
        print(__doc__, file=sys.stderr)
        return 2
    raiz = Path(__file__).resolve().parents[2]
    try:
        repo = Repo.de_git(raiz)
        listas = generar(repo)
    except ErrorLectura as e:
        print(f"No se pudieron armar las listas: {e}", file=sys.stderr)
        return 1
    if args:
        errores = controlar(repo, listas)
        for e in errores:
            print(e, file=sys.stderr)
        print("Documentación al día." if not errores else f"{len(errores)} problemas en la documentación.")
        return 1 if errores else 0
    (raiz / SALIDA).mkdir(parents=True, exist_ok=True)
    for nombre, texto in listas.items():
        (raiz / SALIDA / nombre).write_text(texto, encoding="utf-8")
        print(f"{SALIDA}/{nombre}: {len(texto.splitlines())} líneas")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
