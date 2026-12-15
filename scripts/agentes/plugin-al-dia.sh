#!/usr/bin/env bash
# Deja la copia instalada del plugin «pos» igual a plugins/pos del repo. La corre paralelo.sh al arrancar.
#
# Claude Code trabaja con una copia (~/.claude/plugins/cache/…) y «claude plugin update» no la refresca si el
# número de versión no cambió: la del 29/11 quedó vieja hasta el 15/12 y los carriles corrieron sin
# proteger_bash.py. Por eso compara el contenido y, si difiere, desinstala e instala.
#
# Uso: scripts/agentes/plugin-al-dia.sh     (salida 0: al día o actualizado; 1: no se pudo)
set -euo pipefail
S="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FUENTE="$(cd "$S/../.." && pwd)/plugins/pos"
CFG="${CLAUDE_CONFIG_DIR:-$HOME/.claude}/plugins/installed_plugins.json"
ID="pos@pos-local"

instalado() {
  python3 - "$CFG" "$ID" <<'PY'
import json, sys
try:
    print(next((i["installPath"] for i in json.load(open(sys.argv[1]))["plugins"].get(sys.argv[2], []) if i.get("scope") == "user"), ""))
except (OSError, ValueError, KeyError):
    print("")
PY
}
igual() { local d; d="$(instalado)"; [ -n "$d" ] && [ -d "$d" ] && diff -rq -x __pycache__ "$FUENTE" "$d" >/dev/null 2>&1; }

if igual; then echo "Plugin pos al día."; exit 0; fi
echo "El plugin pos instalado no es el del repo: lo reinstalo."
claude plugin marketplace update pos-local </dev/null >/dev/null 2>&1 || true
claude plugin uninstall "$ID" </dev/null >/dev/null 2>&1 || true
claude plugin install "$ID" </dev/null >/dev/null 2>&1 || true
if igual; then echo "Plugin pos actualizado desde el repo."; exit 0; fi
echo "No pude actualizar el plugin pos. Corré: claude plugin marketplace add $(dirname "$(dirname "$FUENTE")") && claude plugin install $ID" >&2
exit 1
