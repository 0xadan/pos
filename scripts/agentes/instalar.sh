#!/bin/sh
# Instala el kit multiagente del POS en este repositorio.
#   sh scripts/agentes/instalar.sh            # todo: genera adaptadores + hooks de git
#   sh scripts/agentes/instalar.sh --sin-hooks
set -e
RAIZ="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$RAIZ"

echo "== Kit multiagente del POS =="

command -v python3 >/dev/null 2>&1 || { echo "✗ Falta python3 (sudo apt install python3)"; exit 1; }
[ -f CLAUDE.md ] || echo "⚠ No encontré CLAUDE.md en la raíz: AGENTS.md va a salir sin reglas."
[ -f docs/PLAN_IMPLEMENTACION.md ] || echo "⚠ No encontré docs/PLAN_IMPLEMENTACION.md."
[ -f docs/analisis-funcional.md ] || echo "⚠ No encontré docs/analisis-funcional.md (el documento maestro)."

mkdir -p docs/tareas docs/propuestas docs/decisiones

python3 scripts/agentes/generar.py

if [ "$1" != "--sin-hooks" ] && git rev-parse --git-dir >/dev/null 2>&1; then
  sh scripts/agentes/instalar-hooks.sh
fi

chmod +x scripts/agentes/*.py 2>/dev/null || true

cat <<'EOF'

Listo. Próximos pasos según la herramienta:

  Claude Code   claude            → /plugin marketplace add ./   y   /plugin install pos@pos-local
                (o para probar sin instalar: claude --plugin-dir ./plugins/pos)
                Después: /pos:siguiente  o  /pos:tarea T-PC1-01

  Antigravity   abrí la carpeta   → toma AGENTS.md, .agents/rules, .agents/skills y .agents/agents solo.
                Después: /pos-siguiente  o  /pos-tarea T-PC1-01

  Codex CLI     codex             → toma AGENTS.md, .agents/skills y .codex/agents solo.
                Después: $pos-tarea T-PC1-01

  Gemini CLI    gemini            → toma AGENTS.md (vía .gemini/settings.json), .gemini/commands y .gemini/agents.
                Después: /pos:tarea T-PC1-01

  Otra          pedile: "Leé AGENTS.md y seguí .agents/flujos/tarea.md con T-PC1-01"

Guía completa: docs/agentes/GUIA.md
EOF
