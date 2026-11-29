---
name: cierre-etapa
description: Verifica si una etapa (PC-1…PC-6, AND-1…AND-3) cumple su criterio de cierre de la sección 9 del documento maestro antes de empezar la siguiente — tareas tildadas, escenarios de la etapa en verde, trazabilidad y pasos [Persona].
argumento: "<etapa, ej. PC-1>"
---

# Cierre de la etapa {{ARGUMENTOS}}

Regla de oro: **no empezar una etapa hasta cerrar el criterio de la anterior.**

1. Leé el criterio de cierre de {{ARGUMENTOS}} en la sección 9 del documento maestro y la lista de RF de la etapa.
2. `python3 scripts/agentes/estado.py --etapa {{ARGUMENTOS}}`: ¿todas las tareas tildadas? ¿alguna `cerrada salvo [Persona]`?
3. `python3 scripts/agentes/trazabilidad.py --etapa {{ARGUMENTOS}}`: RF y CP de la etapa sin prueba.
4. `make test`, `make lint`, `make test-e2e`.
5. Separá lo que se verifica con pruebas de lo que solo puede verificar el Dueño (por ejemplo, "una semana registrando todas las ventas").
6. Escribí `docs/tareas/CIERRE-{{ARGUMENTOS}}.md` con el resultado y mostrá: ✅ cumplido / ❌ falta, con la lista.
7. Si todo está ✅ salvo lo del Dueño, preguntale por eso. No declares cerrada la etapa sin su confirmación.
