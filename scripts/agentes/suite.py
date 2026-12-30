#!/usr/bin/env python3
"""Corre una suite, guarda toda la salida en un archivo y muestra solo el resumen y las fallas.

Uso:
  suite.py <comando> [args…]
  suite.py make test
  suite.py make test-e2e SPEC="e2e/caja-cobro.spec.ts"

Sale con el mismo código que el comando. El archivo queda en la carpeta temporal del sistema (pos-suites-<usuario>/).
"""
from __future__ import annotations

import os
import re
import signal
import subprocess
import sys
import tempfile
import time
from pathlib import Path

MAX_RENGLONES = 120  # tope de lo que se muestra de las fallas
DETALLE = 12  # renglones que siguen a cada falla
FINAL = 40  # final de la salida si no se reconoce ninguna falla
COLA = 10  # final de la salida que se muestra siempre que falla: puede haber algo que no se reconoce

ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]")
# Go, Vitest, Playwright, eslint, svelte-check, unittest, compiladores y los guiones del repo.
FALLA = re.compile(
    r"^\s*--- FAIL|^FAIL\s|^panic:|^fatal error:|WARNING: DATA RACE"
    r"|^\s*(FAIL|×|✗|✘)\s"
    r"|^\s+\d+\) .*›"
    r"|^\s*\d+:\d+\s+error\s|^\S+:\d+:\d+:? .*|^(Error|ERROR|FAIL|Warn):|^\d+ (ERROR|WARNING)\b"
    r"|FALLÓ|^\s*FALLA\b|^✖|^Archivos sin gofmt"
)
SOLO_RUTA = re.compile(r"^\S*/\S+$")  # eslint y svelte-check ponen el archivo en un renglón anterior al error
RESUMEN = re.compile(
    r"^\s*(Test Files|Tests)\s+\d|^\s+\d+ (passed|failed|flaky|skipped|did not run)\b|^Ran \d+ tests?|^(OK|FAILED)\b.*$"
    r"|^svelte-check found|^e2e( parte \d+/\d+)?:|^✖ \d+ problems?"
)


def carpeta() -> Path:
    d = Path(tempfile.gettempdir()) / f"pos-suites-{os.getuid()}"
    d.mkdir(mode=0o700, exist_ok=True)
    if d.is_symlink() or d.stat().st_uid != os.getuid():
        raise SystemExit(f"suite.py: {d} no es tuya; no guardo ahí.")
    return d


def correr(cmd: list[str], salida) -> int:
    try:
        p = subprocess.Popen(cmd, stdin=subprocess.DEVNULL, stdout=salida, stderr=subprocess.STDOUT)
    except OSError as e:
        salida.write(f"No se pudo correr {cmd[0]}: {e.strerror}\n".encode())
        return 127 if isinstance(e, FileNotFoundError) else 126
    # Si cortan este guion, se corta la suite: no queda corriendo sola.
    for s in (signal.SIGTERM, signal.SIGINT, signal.SIGHUP):
        signal.signal(s, lambda n, _: p.send_signal(n))
    codigo = p.wait()
    return 128 - codigo if codigo < 0 else codigo


def fallas(lineas: list[str]) -> list[str]:
    """Cada falla con los renglones que le siguen; un «ok» o un «✓» de otra prueba corta el detalle."""
    elegidas: list[str] = []
    quedan = 0
    ruta = ""  # el último archivo nombrado y todavía sin mostrar
    for linea in lineas:
        if FALLA.search(linea):
            quedan = DETALLE
            if ruta:
                elegidas.append(ruta)
                ruta = ""
            elegidas.append(linea)
        elif SOLO_RUTA.match(linea):
            if quedan:
                quedan -= 1
                elegidas.append(linea)
            else:
                ruta = linea
        elif re.match(r"ok\s|\?\s|\s*✓", linea):
            quedan = 0
        elif not linea.strip():
            ruta = ""
            quedan = max(quedan - 1, 0)
        elif quedan:
            quedan -= 1
            elegidas.append(linea)
    return elegidas


def main() -> int:
    cmd = sys.argv[1:]
    if not cmd or cmd[0] in ("-h", "--help"):
        print(__doc__.strip(), file=sys.stdout if cmd else sys.stderr)
        return 0 if cmd else 2
    nombre = re.sub(r"[^\w.-]+", "-", "-".join(cmd))[:50].strip("-")
    descriptor, ruta = tempfile.mkstemp(prefix=time.strftime("%Y%m%d-%H%M%S-") + nombre + "-", suffix=".log", dir=carpeta())
    inicio = time.monotonic()
    with os.fdopen(descriptor, "wb") as salida:
        codigo = correr(cmd, salida)
    segundos = round(time.monotonic() - inicio)
    lineas = ANSI.sub("", Path(ruta).read_text(encoding="utf-8", errors="replace")).splitlines()

    print(f"{'OK' if codigo == 0 else f'FALLÓ (código {codigo})'} · {' '.join(cmd)} · {segundos} s")
    paquetes = sum(bool(re.match(r"ok\s+\S+", x)) for x in lineas)
    if paquetes:
        print(f"  ok en {paquetes} paquetes de Go")
    for x in [x for x in lineas if RESUMEN.search(x)][-20:]:
        print("  " + x.strip()[:300])
    if codigo:
        vistas = fallas(lineas)
        titulo = "Fallas" if vistas else f"No reconocí la falla; últimos {FINAL} renglones"
        print(f"\n{titulo}:")
        vistas = vistas or lineas[-FINAL:]
        for x in vistas[:MAX_RENGLONES]:
            print(x[:300])
        if len(vistas) > MAX_RENGLONES:
            print(f"… y {len(vistas) - MAX_RENGLONES} renglones más en el archivo.")
        cola = [x for x in lineas[-COLA:] if x.strip() and x not in vistas[:MAX_RENGLONES] and not re.match(r"ok\s|\?\s|\s*✓", x)]
        if cola:
            print("\nFinal de la salida:")
            print("\n".join(x[:300] for x in cola))
    print(f"Salida completa: {ruta}")
    return codigo


if __name__ == "__main__":
    sys.exit(main())
