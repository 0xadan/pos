# Estado — T-PC5-08 Exportación mensual por CUIT y conciliación del mes

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno |
| Commit base (pantalla) | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan aprobado | backend: sí (carril c3); pantalla: sí (Dueño delegado, 2026-12-17, CAMBIOS menores aplicados; ver 02-plan.md «Aprobación del plan») |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c4, motor claude); backend antes en carril c3 |
| Riesgo | medio (cruza dinero, pero solo lectura: sin migración ni escrituras) |
| Diseño | aprobado (Dueño, 2026-12-16) — 16 dibujos Almacén en ../pos-rediseno/almacen/project/Conciliacion*; + 8 estados sin dibujo (Plegada, PlegadaAbierta, NCEnTramite, SinTope, 4 vacíos) aprobados por el Dueño delegado 2026-12-17 (Cuentas vacía sin ícono; `tope: null` = «—» suelto) |
| Revisores | alcance, dinero, pruebas, caja, disenador, fiscal (ver 04-revision.md) |

## Decisiones tomadas (Dueño delegado, conservadoras) — ver ADR 0056
- Solo CSV (con marca UTF-8, `;`), no `.xlsx`: sin dependencia nueva. Paquete = ZIP determinista.
- Una inconsistencia por pago o cobro (prioridad: sin comprobante/descartado, rechazado, pendiente > 24 h, monto distinto).
- Un cobro recibido con factura `AnuladaConNC` se toma como resuelto. Sin período de gracia para pagos recién cobrados.
- Rutas vedadas al Cajero, sin PIN (no cambian nada).

## Honesto (cierre del backend, 2026-12-16; la pantalla sí tuvo revisores y Dueño delegado, ver 04-revision.md)
El backend se cerró sin revisores ni Dueño delegado como subagente. Si el Dueño quiere revisión, correr `/pos:revisar` (sobre todo `revisor-dinero` y `revisor-datos`). 

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F2 | Retomada en modo frontend; CI verde; zonas pantalla-conciliacion y pantalla-cobros-recibidos tomadas; caja la tiene T-PC5-01 (tanda 3 espera). Plan de pantalla (arquitecto) aprobado por el Dueño delegado con 4 cambios menores aplicados |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Tanda 0 (backend: `nota_credito_estado`, `venta_numero`; 5dc167d6): go test fiscal verde, vet y staticcheck limpios. Bocetos Almacén de 8 estados sin dibujo (disenador) aprobados por el delegado con 1 cambio |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Tanda 1 (57da5e2b, 5d41a4c8): pantalla; test-frontend 4111/4111, e2e 16/16. Tanda 2 (1eaefed8): Cobros recibidos abre el cobro pedido; test-frontend 4112, e2e 10/10 (conciliacion + cobros-recibidos*) |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F3 | Comparación (disenador, fable) de 24 pares: 6 correcciones aplicadas (e8f0d783; e2e 16/16). Para el Dueño (piezas compartidas, sin tocar): `.boton-gestion-primario` en tinta y no `marca`, insignia ✓ 1 px más alta, `AvisoGestion` 15 px vs 16 negrita, marco de gestión en Mostrador; chips de CUIT no aparecen si la primera carga falla; contadores del mock distintos del dibujo (solo datos). Zona caja la tiene T-PC5-01: tanda 3 espera |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F4–F7 | Tanda 3 (Alt+T con la venta, ítem de menú, pedido con vigencia de 10 s); revisores alcance, caja, dinero, pruebas; e2e de gestión 140+; cierre |
| 2026-12-17 | Claude Code (carril c4, motor claude) | F7 | Cierre: Dueño delegado VEREDICTO APROBADO (comprobó test-frontend 4567, fiscal, specs). Guardarraíles 0 errores. Integrando |
