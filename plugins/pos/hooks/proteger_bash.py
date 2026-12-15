#!/usr/bin/env python3
"""PreToolUse (Bash): frena comandos que una corrida sin el Dueño no puede correr.

- Siempre: esperas con pgrep -f / pkill -f (se encuentran a sí mismas y quedan colgadas).
- En un carril (POS_CARRIL): git push, reset --hard, clean, rebase, branch -D, filter-branch,
  checkout --, restore, sudo, rutas fijas en /tmp y rm -rf (salvo adentro de $TMPDIR, la carpeta de
  la iteración que autonomo.sh crea y borra). Los carriles corren sin pedir permiso: este freno no depende
  del modo de permisos. En una sesión con el Dueño manda la lista deny de .claude/settings.json.
Salida 2 = bloquear; el motivo va por stderr y Claude lo ve.
"""
import os
import re
import shlex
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
    (re.compile(r"(^|[;&|]\s*)sudo\b"), "sudo: nunca en una corrida sin el Dueño."),
    # Rutas fijas en /tmp: quedan para siempre y llenan el disco (/tmp/mut-pc3-11-r2, 4,3 GB). La carpeta
    # de la iteración ($TMPDIR) la borra autonomo.sh al terminar. /tmp/claude-<uid> es de Claude Code.
    (re.compile(r"(?<![\w$}/.~-])/tmp/(?!claude-\d)[\w.*-]"), "Nada en rutas fijas de /tmp: usá \"$TMPDIR/<nombre>\" (es de la iteración y se borra sola)."),
]
RE_RM_RF = re.compile(r"\brm\b[^|;&\n]*\s-(?:\w*r\w*f|\w*f\w*r)\w*\b")
MSJ_RM_RF = ("rm -rf: operación destructiva (motivo F). Solo se permite dentro de la carpeta de la iteración: "
             "rm -rf \"$TMPDIR/<algo>\".")
RE_HEREDOC = re.compile(r"<<-?\s*['\"]?(\w+)['\"]?[^\n]*\n.*?\n\s*\1\b", re.S)
RE_COMILLAS = re.compile(r"'[^']*'|\"(?:[^\"\\]|\\.)*\"")
RE_SEGMENTO = re.compile(r"&&|\|\||[;&|\n]")


def limpio(comando: str) -> str:
    """Saca heredocs y textos entre comillas: un mensaje de commit que nombra «git push» no es un push."""
    return RE_COMILLAS.sub("''", RE_HEREDOC.sub("", comando))


def dentro_de_tmpdir(arg: str, tmpdir: str | None) -> bool:
    """True si arg es una ruta adentro (no igual) de la carpeta de la iteración, sin «..» ni otras variables."""
    if not tmpdir or ".." in arg:
        return False
    for base in ("$TMPDIR/", "${TMPDIR}/", tmpdir.rstrip("/") + "/"):
        if arg.startswith(base):
            resto = arg[len(base):]
            return bool(resto.strip("/")) and "$" not in resto and "`" not in resto and not resto.startswith("/")
    return False


def rm_rf_permitido(segmento: str, tmpdir: str | None) -> bool:
    """rm -rf con todas sus rutas adentro de $TMPDIR."""
    try:
        args = shlex.split(segmento)
    except ValueError:
        return False
    if "rm" not in args:
        return False
    rutas = [a for a in args[args.index("rm") + 1:] if not a.startswith("-")]
    return bool(rutas) and all(dentro_de_tmpdir(a, tmpdir) for a in rutas)


def motivo(comando: str, en_carril: bool, tmpdir: str | None = None) -> str | None:
    sin_heredoc = RE_HEREDOC.sub("", comando)
    c = limpio(comando)
    for patron, m in SIEMPRE + (CARRIL if en_carril else []):
        if patron.search(c):
            return m
    if en_carril:
        for seg in RE_SEGMENTO.split(sin_heredoc):
            if RE_RM_RF.search(limpio(seg)) and not rm_rf_permitido(seg, tmpdir):
                return MSJ_RM_RF
    return None


if __name__ == "__main__":
    entrada = leer_entrada()
    if raiz_proyecto(entrada) is None:
        sys.exit(0)
    m = motivo((entrada.get("tool_input", {}) or {}).get("command") or "", bool(os.environ.get("POS_CARRIL")),
               os.environ.get("TMPDIR"))
    if m:
        print(f"Bloqueado por el kit del POS. {m}", file=sys.stderr)
        sys.exit(2)
    sys.exit(0)
