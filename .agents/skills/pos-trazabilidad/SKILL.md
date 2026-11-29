---
name: pos-trazabilidad
description: "Informe de trazabilidad — qué RF, CP y escenarios del documento maestro tienen pruebas que los citan, por tarea o por etapa, y cuáles faltan. Se invoca a pedido: /pos-trazabilidad (Antigravity), $pos-trazabilidad (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/trazabilidad.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** [<ID de tarea> | <etapa, ej. PC-1> | <ID de requisito, ej. RF-63>] (vacío = etapa en curso). Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Trazabilidad <argumento>

1. Corré el script según el argumento:
   - Tarea: `python3 scripts/agentes/trazabilidad.py --tarea <argumento>`
   - Etapa: `python3 scripts/agentes/trazabilidad.py --etapa <argumento>`
   - Requisito: `python3 scripts/agentes/trazabilidad.py --id <argumento>`
   - Vacío: `python3 scripts/agentes/trazabilidad.py`
2. Resumí: cubiertos / faltantes. Para los faltantes de tareas ya tildadas, marcá el riesgo (una tarea cerrada sin prueba del requisito incumple la definición de terminado).
3. Ofrecé crear las pruebas faltantes con el flujo `corregir` (una por vez).
