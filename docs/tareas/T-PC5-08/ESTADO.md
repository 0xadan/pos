# Estado — T-PC5-08 Exportación mensual por CUIT y conciliación del mes

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] |
| Próximo paso | la pantalla de conciliación (FRONTEND-PENDIENTE) |
| Plan aprobado | sí (decisión conservadora del carril c3, sin subagentes; ver abajo) |
| Etapa | PC-5 |
| Modo | backend (nivel 4, carril c3) |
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
