#!/usr/bin/env python3
"""PreToolUse (Bash): frena comandos que una corrida sin el Dueño no puede correr.

- Siempre: esperas con pgrep -f / pkill -f (se encuentran a sí mismas y quedan colgadas).
- En un carril (POS_CARRIL): git push, reset --hard, clean, rebase, branch -D, filter-branch,
  checkout --, restore, rm -rf y sudo. Los carriles corren sin pedir permiso: este freno no depende
  del modo de permisos. En una sesión con el Dueño manda la lista deny de .claude/settings.json.
Salida 2 = bloquear; el motivo va por stderr y Claude lo ve.
"""
import os
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _puente import leer_entrada, raiz_proyecto  # noqa: E402

G = r"\bgit\b(?:\s+-[cC]\s+\S+)*\s+"
SIEMPRE = [
    (re.compile(r"\bpkill\b[^|;&\n]*\s-\w*f"), "pkill -f mata de más (una vez mató la shell del orquestador): usá kill <pid> puntual."),
    (re.compile(r"\b(until|while)\b[^\n]*\bpgrep\b[^\n]*\s-\w*f"), "Una espera con pgrep -f se encuentra a sí misma y no termina nunca: corré el comando en primer plano con timeout."),
]
CARRIL = [
    (re.compile(G + r"push\b"), "git push: nunca sin el Dueño."),
    (re.compile(G + r"reset\b[^|;&\n]*--hard"), "git reset --hard pierde cambios (motivo F): bloqueá la tarea."),
    (re.compile(G + r"clean\b"), "git clean borra archivos sin seguimiento (motivo F)."),
    (re.compile(G + r"rebase\b"), "git rebase reescribe historia: integrá con scripts/agentes/carril.sh integrar."),
    (re.compile(G + r"branch\b[^|;&\n]*\s-D\b"), "git branch -D borra una rama sin mergear."),
    (re.compile(G + r"filter-branch\b"), "git filter-branch reescribe historia."),
    (re.compile(G + r"checkout\b[^|;&\n]*\s--\s"), "git checkout -- pierde cambios (motivo F)."),
    (re.compile(G + r"restore\b"), "git restore pierde cambios (motivo F)."),
    (re.compile(G + r"switch\s+main\b"), "En un carril nunca git switch main: usá git switch --detach main."),
    (re.compile(r"\brm\b[^|;&\n]*\s-(?:\w*r\w*f|\w*f\w*r)\w*\b"), "rm -rf: operación destructiva (motivo F)."),
    (re.compile(r"(^|[;&|]\s*)sudo\b"), "sudo: nunca en una corrida sin el Dueño."),
]
RE_HEREDOC = re.compile(r"<<-?\s*['\"]?(\w+)['\"]?[^\n]*\n.*?\n\s*\1\b", re.S)
RE_COMILLAS = re.compile(r"'[^']*'|\"(?:[^\"\\]|\\.)*\"")


def limpio(comando: str) -> str:
    """Saca heredocs y textos entre comillas: un mensaje de commit que nombra «git push» no es un push."""
    return RE_COMILLAS.sub("''", RE_HEREDOC.sub("", comando))


def motivo(comando: str, en_carril: bool) -> str | None:
    c = limpio(comando)
    for patron, m in SIEMPRE + (CARRIL if en_carril else []):
        if patron.search(c):
            return m
    return None


if __name__ == "__main__":
    entrada = leer_entrada()
    if raiz_proyecto(entrada) is None:
        sys.exit(0)
    m = motivo((entrada.get("tool_input", {}) or {}).get("command") or "", bool(os.environ.get("POS_CARRIL")))
    if m:
        print(f"Bloqueado por el kit del POS. {m}", file=sys.stderr)
        sys.exit(2)
    sys.exit(0)
