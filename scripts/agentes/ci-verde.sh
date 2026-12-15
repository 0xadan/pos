#!/usr/bin/env bash
# ¿El CI de GitHub está en verde para un commit de main? Se exige antes de poner el tag de una etapa.
# Uso: ci-verde.sh [<commit>] [<minutos de espera>]     (por defecto, main y 9 minutos)
# Salidas: 0 verde · 1 rojo · 3 todavía corre (volvé a llamarlo) · 4 no se pudo consultar o no hay corrida.
set -uo pipefail
sha="$(git rev-parse --verify -q "${1:-main}^{commit}")" || { echo "No existe el commit ${1:-main}." >&2; exit 4; }
fin=$((SECONDS + ${2:-9} * 60))
while :; do
  r="$(gh run list --workflow CI --commit "$sha" --limit 1 --json status,conclusion,url \
        --jq '.[0] | select(. != null) | "\(.status) \(.conclusion) \(.url)"' 2>&1)" || { echo "No pude consultar GitHub: $r" >&2; exit 4; }
  case "$r" in
    "completed success "*) echo "CI en verde: ${r##* }"; exit 0 ;;
    "completed "*) echo "CI en rojo: $r"; exit 1 ;;
  esac
  if [ $SECONDS -ge $fin ]; then
    [ -n "$r" ] || { echo "No hay corrida de CI para ${sha:0:7}: ¿se subió main?"; exit 4; }
    echo "El CI de ${sha:0:7} todavía corre: ${r##* }"; exit 3
  fi
  sleep 20
done
