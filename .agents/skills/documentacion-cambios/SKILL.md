---
name: documentacion-cambios
description: Cómo documentar en el POS — entradas de CHANGELOG.md en rioplatense para el Dueño, ADR numerados en docs/decisiones, propuestas de cambio al documento maestro en docs/propuestas (nunca editarlo), registro de tareas en docs/tareas, mensajes de commit en español imperativo con el ID de la tarea y regeneración de adaptadores cuando cambia CLAUDE.md. Usala en F6 y cada vez que haya que escribir documentación o un commit.
---

# Documentación y cambios

## CHANGELOG.md
```markdown
## [Sin publicar]
### Agregado
- T-PC1-14: los tickets en espera (`F3`) sobreviven a un corte de luz; se retoman con `Q`.
### Cambiado
### Corregido
```
Para el Dueño: qué puede hacer ahora, con las teclas. Sin nombres de funciones.

## ADR (`docs/decisiones/NNNN-titulo.md`)
Plantilla `.agents/plantillas/adr.md`. `0001-interfaz-pc.md` es de T-PC1-08 y `0002-deteccion-transferencias.md` de T-PC2-01 (nombres fijados por el plan). Si un ADR cambia algo de `CLAUDE.md`, se actualiza `CLAUDE.md` y se corre `python3 scripts/agentes/generar.py`.

## Propuestas (`docs/propuestas/NNNN-titulo.md`)
Plantilla `.agents/plantillas/propuesta-cambio.md`. El documento maestro **no se edita** sin aprobación del Dueño; el pre-commit lo bloquea salvo `POS_DOC_APROBADO=1`.

## Registro de tareas (`docs/tareas/<ID>/`)
Ver `.agents/ORQUESTADOR.md` §4. Sin secretos, sin salidas gigantes (resumir: "142 pruebas, 0 fallas").

## Commits
- Español, imperativo, con el ID: `T-PC1-10: agrupa escaneos iguales aunque no sean consecutivos`.
- Uno por tarea (o pocos y coherentes). Mensaje ≤ 72 caracteres en la primera línea; cuerpo opcional con el porqué.
- Cambios del kit de agentes: `Agentes: …`; documentación suelta: `Docs: …`.
- El hook `commit-msg` valida el formato (`scripts/agentes/git-hooks/commit-msg`).
- Nunca `git push` sin pedido explícito.
