#!/usr/bin/env python3
"""Guardarraíles del POS: verificaciones estáticas de las reglas de CLAUDE.md.

Detecta (ERROR = bloquea; AVISO = revisar):
  ERROR  float32/float64 en el backend (dinero en centavos int64)
  ERROR  math.Round/Floor/Ceil/Trunc fuera de backend/internal/shared/dinero
  ERROR  servidor escuchando fuera de 127.0.0.1 (":puerto", 0.0.0.0)
  ERROR  paquete de dominio que importa infraestructura o adaptadores
  ERROR  DELETE sobre tablas de registro / UPDATE sobre log_auditoria e historial_precio (fuera de pruebas)
  ERROR  migración ya existente modificada, renombrada o borrada
  ERROR  documento maestro modificado (salvo POS_DOC_APROBADO=1)
  ERROR  archivos de secretos (.pem, .key, .p12, .pfx, .env, clave-datos) o claves privadas / tokens MP en el contenido
  ERROR  pruebas que usan ARCA producción, la impresora real o /var/lib/pos
  AVISO  external_reference de MP armada solo con el id de venta
  AVISO  logs con nombres de secretos
  AVISO  parseFloat / toFixed en el frontend
  AVISO  archivo de prueba sin IDs del documento (RF-xx, CP-xx…)
  AVISO  código en el commit sin entrada en CHANGELOG.md

Excepción puntual: agregá el comentario `guardarrailes:permitir <motivo>` en la misma línea.

Uso:
  guardarrailes.py --staged              # lo que está en el índice (pre-commit)
  guardarrailes.py --base <rev>          # cambios desde <rev> + sin seguimiento (verificación de la tarea)
  guardarrailes.py --archivos a.go b.ts  # archivos puntuales (hooks del editor)
  guardarrailes.py --todo                # todo el repositorio
"""
from __future__ import annotations

import argparse
import fnmatch
import os
import re
import sys
from dataclasses import dataclass
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _comun import cargar_config, es_repo_git, git, raiz_repo  # noqa: E402


@dataclass
class Hallazgo:
    nivel: str  # ERROR | AVISO
    ruta: str
    linea: int
    mensaje: str

    def __str__(self) -> str:
        donde = f"{self.ruta}:{self.linea}" if self.linea else self.ruta
        return f"[{self.nivel}] {donde} — {self.mensaje}"


IGNORAR_DIRS = ("node_modules/", "dist/", "vendor/", ".git/", "plugins/", ".agents/agents/", "build/", "target/")
EXT_TEXTO = (".go", ".ts", ".js", ".svelte", ".sql", ".json", ".toml", ".yaml", ".yml", ".md", ".sh", ".py", ".txt", ".csv", ".env", ".service", ".rules", ".html", ".css", ".mjs", ".cjs")
NOMBRES_SECRETOS = re.compile(r"(\.pem|\.key|\.p12|\.pfx|\.crt\.key|(^|/)\.env(\..+)?|(^|/)clave-datos[^/]*)$", re.I)
PERMITIR = "guardarrailes:permitir"

RE_CLAVE_PRIVADA = re.compile("-----BEGIN " + r"[A-Z ]*PRIVATE KEY-----")
RE_TOKEN_MP = re.compile(r"\b(APP_USR|TEST)-\d{6,}-[0-9a-f]{6,}", re.I)
RE_ARCA_PROD = re.compile(r"(?<!homo\.)\b(wsaa\.afip\.gov\.ar|servicios1\.afip\.gov\.ar|wsaa\.arca\.gob\.ar|servicios1\.arca\.gob\.ar)")
RE_IMPRESORA_REAL = re.compile(r"/dev/(epson-pos|usb/lp\d)")
RE_ID_DOC = re.compile(r"(?<![A-Za-z])(RNF|RF|RN|CP|HU|CU)-?\d{2,3}(?!\d)")


def es_prueba(ruta: str) -> bool:
    return ruta.endswith("_test.go") or ruta.endswith((".test.ts", ".spec.ts", ".test.js", ".spec.js")) or "/testdata/" in f"/{ruta}" or ruta.endswith(".feature")


def coincide(ruta: str, patrones) -> bool:
    return any(fnmatch.fnmatch(ruta, p + "*") or ruta.startswith(p) for p in patrones)


# ---------------------------------------------------------------------------
# Verificaciones por contenido
# ---------------------------------------------------------------------------


def revisar_contenido(ruta: str, texto: str, cfg: dict) -> list[Hallazgo]:
    g = cfg.get("guardarrailes", {})
    res: list[Hallazgo] = []
    lineas = texto.splitlines()
    prueba = es_prueba(ruta)
    en_docs = ruta.startswith(("docs/", ".agents/", "AGENTS.md", "CLAUDE.md", "CHANGELOG.md", "scripts/agentes/"))

    def agregar(nivel, n, msg):
        if n and PERMITIR in lineas[n - 1]:
            return
        res.append(Hallazgo(nivel, ruta, n, msg))

    # Secretos en cualquier archivo de texto
    for n, l in enumerate(lineas, 1):
        if RE_CLAVE_PRIVADA.search(l):
            agregar("ERROR", n, "clave privada en el repositorio (los secretos van cifrados en /var/lib/pos/secretos)")
        if RE_TOKEN_MP.search(l):
            agregar("ERROR", n, "parece un token real de Mercado Pago: nunca en el repositorio ni en pruebas")

    if en_docs:
        return res

    if ruta.endswith(".go") and ruta.startswith("backend/"):
        tabla_reg = "|".join(g.get("tablas_solo_agregado", []))
        tabla_inm = "|".join(g.get("tablas_inmutables", []))
        re_delete = re.compile(rf"\bDELETE\s+FROM\s+({tabla_reg})\b", re.I) if tabla_reg else None
        re_update = re.compile(rf"\bUPDATE\s+({tabla_inm})\b", re.I) if tabla_inm else None
        dinero_ok = coincide(ruta, g.get("dinero_permitido_en", []))
        dominio = coincide(ruta, g.get("paquetes_dominio", []))
        en_import = False
        for n, l in enumerate(lineas, 1):
            codigo = l.split("//", 1)[0]
            if not prueba and re.search(r"\bfloat(32|64)\b", codigo):
                agregar("ERROR", n, "float en el backend: importes en Centavos (int64), cantidades en Milesimas, porcentajes en PuntosBasicos")
            if not dinero_ok and not prueba and re.search(r"\bmath\.(Round|Floor|Ceil|Trunc|RoundToEven)\b", codigo):
                agregar("ERROR", n, "redondeo fuera de shared/dinero (el redondeo vive solo ahí)")
            if re.search(r"""(ListenAndServe\(\s*"|Addr:\s*"|net\.Listen\(\s*"tcp\d?",\s*")(:\d|0\.0\.0\.0)""", codigo) or '"0.0.0.0' in codigo:
                agregar("ERROR", n, "el backend escucha solo en 127.0.0.1 en la fase PC (RNF-04)")
            if not prueba and re_delete and re_delete.search(l):
                agregar("ERROR", n, "DELETE sobre una tabla de registro (solo agregado)")
            if not prueba and re_update and re_update.search(l):
                agregar("ERROR", n, "UPDATE sobre una tabla inmutable (log_auditoria / historial_precio)")
            if re.search(r'"venta-%[dv]"', l) or re.search(r'"venta-"\s*\+\s*\w+\s*[,)]', l):
                agregar("AVISO", n, "external_reference debe ser venta-{id}-{intento} (RN-03): ¿falta el intento?")
            if re.search(r"(?i)idempotency.{0,40}venta\.?(id|ID)\b", l):
                agregar("AVISO", n, "la clave idempotente es el UUID del intento, nunca el id de la venta")
            if re.search(r"\b(slog|log|logger)\.\w+\(", codigo) and re.search(r"(?i)\b(token|clave|secret|password|passwd|pin|frase|cert|privada|sign)\b", codigo):
                agregar("AVISO", n, "log que menciona un secreto: usá el tipo Secreto (redactado) y verificá con una prueba")
            # imports del dominio
            if dominio and not prueba:
                if codigo.strip().startswith("import ("):
                    en_import = True
                elif en_import and codigo.strip() == ")":
                    en_import = False
                m_imp = re.search(r'"([^"]+)"', codigo) if (en_import or codigo.strip().startswith("import ")) else None
                if m_imp:
                    paquete = m_imp.group(1)
                    for prohibido in g.get("imports_prohibidos_en_dominio", []):
                        if paquete == prohibido or paquete.startswith(prohibido + "/") or (prohibido.startswith("/") and prohibido in paquete):
                            agregar("ERROR", n, f"el dominio no importa infraestructura ni adaptadores ({paquete})")

    if ruta.endswith(".sql") and not prueba and ruta.startswith("backend/"):
        tabla_reg = "|".join(g.get("tablas_solo_agregado", []))
        for n, l in enumerate(lineas, 1):
            if tabla_reg and re.search(rf"^\s*DELETE\s+FROM\s+({tabla_reg})\b", l, re.I):
                agregar("ERROR", n, "DELETE sobre una tabla de registro (solo agregado)")
            if re.search(r"\bREAL\b|\bFLOAT\b|\bDOUBLE\b|\bNUMERIC\b|\bDECIMAL\b", l.split("--", 1)[0], re.I):
                agregar("AVISO", n, "tipo no entero: importes INTEGER en centavos")

    if ruta.startswith("frontend/") and ruta.endswith((".ts", ".svelte", ".js")) and not prueba:
        for n, l in enumerate(lineas, 1):
            if re.search(r"\bparseFloat\(|\.toFixed\(", l):
                agregar("AVISO", n, "parseFloat/toFixed: si es dinero, enteros en centavos y la función de formato común")

    if prueba:
        for n, l in enumerate(lineas, 1):
            if RE_ARCA_PROD.search(l):
                agregar("ERROR", n, "las pruebas nunca usan ARCA producción (solo homologación o adaptador falso)")
            if RE_IMPRESORA_REAL.search(l):
                agregar("ERROR", n, "las pruebas nunca usan la impresora real (FakeImpresora + golden files)")
            if "/var/lib/pos" in l:
                agregar("ERROR", n, "las pruebas usan carpetas temporales, nunca /var/lib/pos")
        if ruta.endswith(("_test.go", ".test.ts", ".spec.ts", ".feature")) and not RE_ID_DOC.search(texto):
            res.append(Hallazgo("AVISO", ruta, 0, "prueba sin IDs del documento (citá RF-xx / CP-xx / HU-xx)"))

    return res


def motivo_protegido(ruta: str, raiz: Path, cfg: dict) -> str | None:
    """Motivo por el que un agente no debería editar este archivo (para hooks del editor)."""
    if ruta == cfg["rutas"]["documento_maestro"] and os.environ.get("POS_DOC_APROBADO") != "1":
        return "El documento maestro no se edita: usá el flujo proponer-cambio y esperá la aprobación del Dueño."
    if NOMBRES_SECRETOS.search(ruta):
        return "Archivo de secretos: nunca en el repositorio (se cifran en /var/lib/pos/secretos)."
    if ruta.startswith("backend/migrations/") and ruta.endswith(".sql") and es_repo_git(raiz):
        if git(raiz, "ls-files", "--", ruta, check=False).strip() and git(raiz, "log", "-1", "--format=%H", "--", ruta, check=False).strip():
            return "Migración ya commiteada: nunca se edita. Creá una nueva con el próximo número."
    manifiesto = raiz / ".agents" / ".generado.json"
    if manifiesto.exists():
        import json

        if ruta in set(json.loads(manifiesto.read_text(encoding="utf-8"))):
            return "Archivo generado: editá la fuente en .agents/ (o CLAUDE.md) y corré python3 scripts/agentes/generar.py."
    return None


# ---------------------------------------------------------------------------
# Selección de archivos
# ---------------------------------------------------------------------------


def archivos_cambiados(raiz: Path, modo: str, base: str | None) -> list[tuple[str, str]]:
    """Lista (estado, ruta). Estado: A, M, D, R…"""
    if modo == "staged":
        salida = git(raiz, "diff", "--cached", "--name-status", "-M")
    elif modo == "base":
        salida = git(raiz, "diff", "--name-status", "-M", base)
        for r in git(raiz, "ls-files", "--others", "--exclude-standard").splitlines():
            salida += f"\nA\t{r}"
    else:
        salida = "\n".join(f"A\t{r}" for r in git(raiz, "ls-files").splitlines())
    res = []
    for linea in salida.splitlines():
        partes = linea.split("\t")
        if len(partes) < 2:
            continue
        estado = partes[0][0]
        ruta = partes[-1]
        if estado == "R":
            res.append(("R", partes[1]))  # la ruta vieja se "borró"
        res.append((estado, ruta))
    return res


def en_main(raiz: Path, ruta: str) -> bool:
    return bool(git(raiz, "ls-tree", "--name-only", "main", "--", ruta, check=False).strip())


def leer(raiz: Path, ruta: str, staged: bool) -> str | None:
    if staged:
        try:
            contenido = git(raiz, "show", f":{ruta}", check=False)
        except UnicodeDecodeError:
            return None
        return contenido if contenido else None
    p = raiz / ruta
    if not p.is_file():
        return None
    try:
        return p.read_text(encoding="utf-8")
    except (UnicodeDecodeError, OSError):
        return None


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    grupo = ap.add_mutually_exclusive_group()
    grupo.add_argument("--staged", action="store_true")
    grupo.add_argument("--base")
    grupo.add_argument("--archivos", nargs="+")
    grupo.add_argument("--todo", action="store_true")
    ap.add_argument("--estricto", action="store_true", help="los avisos también fallan")
    args = ap.parse_args()

    raiz = raiz_repo()
    cfg = cargar_config(raiz)
    hallazgos: list[Hallazgo] = []

    if args.archivos:
        cambios = [("M", Path(a).resolve().relative_to(raiz).as_posix() if Path(a).is_absolute() else a) for a in args.archivos]
        staged = False
    else:
        if not es_repo_git(raiz):
            print("guardarraíles: no es un repositorio git; usá --archivos.", file=sys.stderr)
            return 0
        modo = "staged" if args.staged else "base" if args.base else "todo" if args.todo else "base"
        base = args.base or ("HEAD" if modo == "base" else None)
        if modo == "base" and not git(raiz, "rev-parse", "--verify", "-q", base, check=False).strip():
            modo = "todo"  # repo sin commits todavía
        cambios = archivos_cambiados(raiz, modo, base)
        staged = modo == "staged"

    rutas_codigo = False
    changelog = False
    for estado, ruta in cambios:
        if ruta.startswith(IGNORAR_DIRS) or any(f"/{d}" in f"/{ruta}" for d in ("node_modules/", "dist/")):
            continue
        if ruta == "CHANGELOG.md":
            changelog = True
        if ruta.startswith(("backend/", "frontend/")) and estado != "D":
            rutas_codigo = True
        # Por estado
        # El renombre que hace migraciones.py al integrar vale: son migraciones de la rama, que main no tiene.
        if (ruta.startswith("backend/migrations/") and ruta.endswith(".sql") and estado in ("M", "D", "R")
                and not (os.environ.get("POS_RENUMERAR") == "1" and not en_main(raiz, ruta))):
            hallazgos.append(Hallazgo("ERROR", ruta, 0, "migración existente modificada/borrada/renombrada: solo hacia adelante, creá una nueva"))
        if ruta == cfg["rutas"]["documento_maestro"] and estado != "A" and os.environ.get("POS_DOC_APROBADO") != "1":
            hallazgos.append(Hallazgo("ERROR", ruta, 0, "documento maestro modificado sin aprobación (POS_DOC_APROBADO=1 solo con la propuesta aprobada)"))
        if NOMBRES_SECRETOS.search(ruta) and estado != "D":
            hallazgos.append(Hallazgo("ERROR", ruta, 0, "archivo de secretos: nunca en el repositorio"))
        if estado == "D" or not ruta.endswith(EXT_TEXTO):
            continue
        texto = leer(raiz, ruta, staged)
        if texto is None:
            continue
        hallazgos.extend(revisar_contenido(ruta, texto, cfg))

    if args.staged and rutas_codigo and not changelog:
        hallazgos.append(Hallazgo("AVISO", "CHANGELOG.md", 0, "hay código en el commit y CHANGELOG.md no cambió"))

    errores = [h for h in hallazgos if h.nivel == "ERROR"]
    avisos = [h for h in hallazgos if h.nivel == "AVISO"]
    for h in errores + avisos:
        print(h)
    revisados = len([c for c in cambios if c[0] != "D"])
    print(f"guardarraíles: {revisados} archivos · {len(errores)} errores · {len(avisos)} avisos")
    if errores or (args.estricto and avisos):
        print("Para una excepción justificada: comentario `guardarrailes:permitir <motivo>` en la línea.", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
