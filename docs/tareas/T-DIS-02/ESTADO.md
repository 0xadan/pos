# Estado — T-DIS-02 Diseño «Mostrador»: caja y ticket

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación (tanda 0) |
| Próximo paso | Tanda 0: tokens `@theme` en `frontend/src/app.css`, sin cambio visible, y línea base de capturas |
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
