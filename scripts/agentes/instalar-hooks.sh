#!/bin/sh
# Activa los hooks de git del kit (pre-commit y commit-msg) para este repositorio.
set -e
RAIZ="$(git rev-parse --show-toplevel)"
cd "$RAIZ"
chmod +x scripts/agentes/git-hooks/pre-commit scripts/agentes/git-hooks/commit-msg
git config core.hooksPath scripts/agentes/git-hooks
echo "✓ Hooks de git activos (core.hooksPath = scripts/agentes/git-hooks)."
echo "  Para desactivarlos: git config --unset core.hooksPath"
