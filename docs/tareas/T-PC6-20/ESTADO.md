# Estado — T-PC6-20 Costo con impuestos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 1 (dominio) |
| Próximo paso | Tandas 1–3 (backend); luego diseño al delegado; tanda 4 pantallas (zonas pantalla-productos y pantalla-compras) |
| Plan aprobado | sí (Dueño delegado, 2026-12-18, con cambios: alta rápida fuera; ver 02-plan.md) |
| Commit base | 50753838fd23bc9b6eb3d438a2076f169e4f8441 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend (nivel 4); tarea nueva: backend + pantalla (como `completo`) |
| Riesgo | alto (dinero + migración) |
| Diseño | aprobado (Dueño delegado, 2026-12-18): 20 dibujos; alta rápida fuera. Condiciones: una sola pieza de selector con medidas del canon; Guardar del proveedor queda activo con error; mensaje «Los otros impuestos van de 0 a 100 %.» (diseno.md, respuestas 1-5) |
| Revisores previstos | alcance, dinero, datos, caja, pruebas |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Motor del carril c2: claude.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code (carril c2) | F0 | Inicio; CI de main corriendo (salida 3) |
