---
name: pos-implementar
description: "Implementa una tarea con el plan ya aprobado, con pruebas primero, y la lleva por revisión y verificación hasta la parada de cierre. Se invoca a pedido: /pos-implementar (Antigravity), $pos-implementar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/implementar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Implementar <argumento>

1. Leé `docs/tareas/<argumento>/ESTADO.md` y `02-plan.md`. **Si el plan no figura como aprobado, pará** y pedí la aprobación (mostrá el resumen).
2. F3 por tandas (dominio → integración → pantalla, §5 F3), con un subagente nuevo en cada una y pasándole los archivos, secciones del plan e IDs exactos: `qa-pruebas` escribe las pruebas y comprueba que fallan; `dev-backend` y/o `dev-frontend` implementan hasta verde. En cadena y en paralelo (§3): qa de la tanda N+1 a la vez que dev de la N; backend y frontend a la vez. Bitácora en `03-implementacion.md`.
3. F4 revisión, F5 verificación y F6 documentación según `.agents/ORQUESTADOR.md`.
4. **🛑 F7: parada de cierre** (qué se hizo, evidencia, [Persona], commit propuesto, "¿Tildo y commiteo?").
