# Estado — T-PC5-08 Exportación mensual por CUIT y conciliación del mes

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — pantalla (modo frontend): tanda 0 |
| Próximo paso | tanda 0 (backend: nota_credito_estado y venta_numero), bocetos Almacén de los estados sin dibujo, tandas 1-2; tanda 3 espera zona caja |
| Commit base (pantalla) | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan aprobado | backend: sí (carril c3); pantalla: sí (Dueño delegado, 2026-12-17, CAMBIOS menores aplicados; ver 02-plan.md «Aprobación del plan») |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c4, motor claude); backend antes en carril c3 |
| Riesgo | medio (cruza dinero, pero solo lectura: sin migración ni escrituras) |
| Diseño | aprobado (Dueño, 2026-12-16) — 14 artboards, ../pos-rediseno/bocetos/T-PC5-08/ |
| Revisores | ninguno (sin subagentes: pruebas de servicio, dominio y HTTP, `make lint`, `make test`); después: revisión tardía H3 de PC-5: revisor-dinero, -fiscal, -seguridad, -datos, -pruebas (ver AUDITORIA-PC-5 «Revisión H3»; H15 y H16 importantes) |

## Decisiones tomadas (Dueño delegado, conservadoras) — ver ADR 0056
- Solo CSV (con marca UTF-8, `;`), no `.xlsx`: sin dependencia nueva. Paquete = ZIP determinista.
- Una inconsistencia por pago o cobro (prioridad: sin comprobante/descartado, rechazado, pendiente > 24 h, monto distinto).
- Un cobro recibido con factura `AnuladaConNC` se toma como resuelto. Sin período de gracia para pagos recién cobrados.
- Rutas vedadas al Cajero, sin PIN (no cambian nada).

## Honesto
No hubo revisores ni Dueño delegado como subagente. Si el Dueño quiere revisión, correr `/pos:revisar` (sobre todo `revisor-dinero` y `revisor-datos`). Sin pantalla: HU-12 `@PC-5` y CP-68/CP-69 están cubiertos por pruebas de Go, no de Playwright.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F2 | Retomada en modo frontend; CI verde; zonas pantalla-conciliacion y pantalla-cobros-recibidos tomadas; caja la tiene T-PC5-01 (tanda 3 espera). Plan de pantalla (arquitecto) aprobado por el Dueño delegado con 4 cambios menores aplicados |
