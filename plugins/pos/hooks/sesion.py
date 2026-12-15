#!/usr/bin/env python3
"""SessionStart: agrega al contexto el estado del plan y el recordatorio del protocolo."""
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _puente import leer_entrada, raiz_proyecto  # noqa: E402

entrada = leer_entrada()
raiz = raiz_proyecto(entrada)
if raiz is None:
    sys.exit(0)
try:
    r = subprocess.run(
        [sys.executable, str(raiz / "scripts" / "agentes" / "estado.py"), "--breve"],
        cwd=raiz, capture_output=True, text=True, timeout=15,
    )
    if r.stdout.strip():
        print(r.stdout.strip())
except (OSError, subprocess.TimeoutExpired):
    pass
try:
    r = subprocess.run(
        [sys.executable, str(raiz / "scripts" / "agentes" / "autonomia.py"), "breve"],
        cwd=raiz, capture_output=True, text=True, timeout=10,
    )
    if r.stdout.strip():
        print(r.stdout.strip() + " Cambiar: /pos:autonomia.")
except (OSError, subprocess.TimeoutExpired):
    pass
print("Recordá: una tarea por sesión, paradas en el plan y en el cierre, nunca editar docs/analisis-funcional.md.")
sys.exit(0)
