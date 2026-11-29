---
description: "Informe de trazabilidad — qué RF, CP y escenarios del documento maestro tienen pruebas que los citan, por tarea o por etapa, y cuáles faltan."
argument-hint: "[<ID de tarea> | <etapa, ej. PC-1> | <ID de requisito, ej. RF-63>] (vacío = etapa en curso)"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/trazabilidad.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Trazabilidad $ARGUMENTS

1. Corré el script según el argumento:
   - Tarea: `python3 scripts/agentes/trazabilidad.py --tarea $ARGUMENTS`
   - Etapa: `python3 scripts/agentes/trazabilidad.py --etapa $ARGUMENTS`
   - Requisito: `python3 scripts/agentes/trazabilidad.py --id $ARGUMENTS`
   - Vacío: `python3 scripts/agentes/trazabilidad.py`
2. Resumí: cubiertos / faltantes. Para los faltantes de tareas ya tildadas, marcá el riesgo (una tarea cerrada sin prueba del requisito incumple la definición de terminado).
3. Ofrecé crear las pruebas faltantes con el flujo `corregir` (una por vez).
