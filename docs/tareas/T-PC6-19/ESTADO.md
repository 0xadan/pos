# Estado — T-PC6-19 Etiqueta automática del producto nuevo

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno (integrada a main) |
| Plan aprobado | sí (plan chico y sin riesgo; el Dueño delegado aprueba plan y cierre juntos) |
| Commit base | 427d430000e21e6133c24db8d89e66c038607e66 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend (la tarea es de backend y suma una línea al cliente de etiquetas; sin pantalla nueva) |
| Riesgo | normal (migración que rearma una tabla de registro; revisor de datos) |
| Diseño | no aplica |
| Revisores | alcance, datos |
| Motor | claude (carril c1) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Un cambio de precio sobre una etiqueta `PRODUCTO_NUEVO` pendiente sigue la regla ya vigente: queda una sola y su motivo pasa a `PRECIO_MANUAL`/`AUMENTO_MASIVO` (CP-74: «no agrega otra»).
- La alta de un `PRECIO_LIBRE` no encola (no tiene precio fijo; RF-13).
- El cliente de etiquetas del frontend rechazaba motivos desconocidos y habría roto la lista de `Alt+E`: se suma `PRODUCTO_NUEVO` («Producto nuevo»). Es lo mínimo; sin pantalla nueva.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code (c1) | F0–F3 | Migración 0057 (rearma cola_etiqueta), alta y alta rápida encolan en su transacción, pruebas |
| 2026-12-18 | Claude Code (c1) | F4–F7 | Revisores alcance y datos sin importantes; lint y test-frontend verdes; cierre |
