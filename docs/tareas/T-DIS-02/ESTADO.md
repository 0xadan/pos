# Estado — T-DIS-02 Diseño «Mostrador»: caja y ticket

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — revisión |
| Próximo paso | Capturas antes/después, revisores de F4 y cierre (aprobación del Dueño) |
| Plan aprobado | sí (Dueño, 2026-12-13) con las 6 recomendaciones |
| Commit base | bd7e266 |
| Etapa | Rediseño |
| Marcas | solo capa visual; sin cambio de comportamiento; no entra en una sesión (tandas 0-3) |

## Decisiones del Dueño (2026-12-13, «aprobá todo con tus recomendaciones»)
1. Resumen del turno: dato chico en la cabecera («Abrió Dueño · 00:54»).
2. Pesables: nombre y gramos grandes (text-3xl) aunque el resto sea más chico.
3. Seña, Envase y Devolver seña/envase: en el menú «Más» junto a Recargo, Descuento y Cancelar ticket.
4. Conexión: no dice nada cuando anda bien; avisa «Sin conexión con el sistema» cuando falla. «Sin internet» queda para otra tarea.
5. Cobros recibidos sin venta: un botón con contador que abre una ventana con la lista y sus acciones (Facturar, No es venta).
6. Etiqueta MODAL: se saca del todo; los atajos en los botones se ven solo con Alt o con «Teclas».

## Bitácora
| Fecha | Quién | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-13 | Claude Code | F1-F2 | Análisis y plan escritos; aprobados con las 6 recomendaciones |
| 2026-12-13 | Claude Code | F3 | Tanda 0 verde (tokens en app.css, capturas idénticas) y commiteada |
| 2026-12-13 | Claude Code | F3 | Tanda 1 verde (make test, lint, e2e 336) y commiteada. Fondo fijo y pantalla del resumen quedaron en sr-only. Pendiente: comparar la cabecera con el lienzo |
| 2026-12-13 | Claude Code | F3 | Tanda 2 verde (make test, lint, e2e; el único fallo, facturacion-pendiente, era un alto táctil < 44 px de la cabecera y se corrigió con min-h-[44px]) y commiteada |
| 2026-12-13 | Claude Code | F3 | Tanda 3 verde (make test 3074, lint, e2e 353) y commiteada |
