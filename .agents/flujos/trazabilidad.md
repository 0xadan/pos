---
name: trazabilidad
description: Informe de trazabilidad — qué RF, CP y escenarios del documento maestro tienen pruebas que los citan, por tarea o por etapa, y cuáles faltan.
argumento: "[<ID de tarea> | <etapa, ej. PC-1> | <ID de requisito, ej. RF-63>] (vacío = etapa en curso)"
---

# Trazabilidad {{ARGUMENTOS}}

1. Corré el script según el argumento:
   - Tarea: `python3 scripts/agentes/trazabilidad.py --tarea {{ARGUMENTOS}}`
   - Etapa: `python3 scripts/agentes/trazabilidad.py --etapa {{ARGUMENTOS}}`
   - Requisito: `python3 scripts/agentes/trazabilidad.py --id {{ARGUMENTOS}}`
   - Vacío: `python3 scripts/agentes/trazabilidad.py`
2. Resumí: cubiertos / faltantes. Para los faltantes de tareas ya tildadas, marcá el riesgo (una tarea cerrada sin prueba del requisito incumple la definición de terminado).
3. Ofrecé crear las pruebas faltantes con el flujo `corregir` (una por vez).
