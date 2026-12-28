#!/usr/bin/env python3
"""PreToolUse (Bash): frena las esperas con pgrep -f y pkill -f, que se encuentran a sí mismas y quedan colgadas.

Lo destructivo (git push, reset --hard, rm -rf, sudo…) lo frena la lista deny de .claude/settings.json.
Salida 2 = bloquear; el motivo va por stderr y Claude lo ve.
"""
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from _puente import leer_entrada, raiz_proyecto  # noqa: E402

SIEMPRE = [
    (re.compile(r"\bpkill\b[^|;&\n]*\s-\w*f"), "pkill -f mata de más (una vez mató la shell del orquestador): usá kill <pid> puntual."),
    (re.compile(r"\b(until|while)\b[^\n]*\bpgrep\b[^\n]*\s-\w*f"), "Una espera con pgrep -f se encuentra a sí misma y no termina nunca: corré el comando en primer plano con timeout."),
]
RE_HEREDOC = re.compile(r"<<-?\s*['\"]?(\w+)['\"]?[^\n]*\n.*?\n\s*\1\b", re.S)
RE_COMILLAS = re.compile(r"'[^']*'|\"(?:[^\"\\]|\\.)*\"")


def limpio(comando: str) -> str:
    """Saca heredocs y textos entre comillas: un mensaje de commit que nombra «git push» no es un push."""
    return RE_COMILLAS.sub("''", RE_HEREDOC.sub("", comando))


def motivo(comando: str) -> str | None:
    c = limpio(comando)
    for patron, m in SIEMPRE:
        if patron.search(c):
            return m
    return None


if __name__ == "__main__":
    entrada = leer_entrada()
    if raiz_proyecto(entrada) is None:
        sys.exit(0)
    m = motivo((entrada.get("tool_input", {}) or {}).get("command") or "")
    if m:
        print(f"Bloqueado por el kit del POS. {m}", file=sys.stderr)
        sys.exit(2)
    sys.exit(0)
