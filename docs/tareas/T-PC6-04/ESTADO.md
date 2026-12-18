# Estado — T-PC6-04 Stock opcional

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno (propuesta 0046 para el Dueño) |
| Plan aprobado | sí (Dueño delegado, vuelta 2, con cambios del abogado del diablo) |
| Commit base | 2c4fe028235dafd919e4f6106a18465036e62a72 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (carril c1) y frontend (nivel 4, carril c4, motor claude) |
| Riesgo | alto (migración y confirmación de la venta) |
| Diseño | aprobado (Dueño, 2026-12-16) — 24 artboards, ../pos-rediseno/bocetos/T-PC6-04/ |
| Revisores | backend: alcance, datos, pruebas, dinero, pagos, seguridad; pantalla: alcance, caja, seguridad, pruebas; Dueño delegado |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Huecos de 01-analisis §9 (Dueño delegado, 2026-12-16): (1) global = interruptor maestro; con global activo controla el producto con `controla_stock` o cuya categoría lo tenga. (2) No bloquea; stock negativo permitido. (3) Devolución repone y compra RF-65 suma, misma transacción, solo con control efectivo; RF-90/CP-71 no tocan stock. (4) Ajuste manual solo Dueño verificado, motivo obligatorio, sin PIN y sin LOG_AUDITORIA (RN-21 no lo lista); rastro en movimientos de solo agregado (usuario, dispositivo, motivo, anterior y nuevo); `AJUSTE_STOCK` con PIN → docs/ideas.md. (5) `stock_milesimas` y `controla_stock` efectivo en búsqueda y detalle, sin endpoint nuevo. (6) Delta = cantidad en milésimas del ítem sobre su producto real; sin producto no mueve; idempotente. (7) Capital parado en Inmovilizado: campo opcional en `FilaMapa`, stock×costo con shared/dinero, negativo = 0, marca costo estimado (RN-17). (8) Activar arranca como está; apagar conserva y deja de mover; sin recálculo.
- Parada 1 (Dueño delegado, vuelta 2) revisa los huecos 3, 8 y la edición: la devolución repone si existe el movimiento `VENTA` del ítem aunque hoy el control esté apagado; `controla_stock` de producto y categoría lo cambia solo el Dueño verificado (sin PIN; Cajero con valor distinto → 403); la compra suma `Cantidad` tal cual (ya viene packs × unidades); saldos encadenados por producto en la transacción; venta, devolución y compra nunca fallan por stock (línea que desborda se saltea con `Warn`); capital parado con desborde = `null`.
- Reservas: migración provisoria 0054_stock_opcional, ADR 0071, propuesta 0046 (0072 y 0047 reservados de más; se liberan al integrar), zona `cobro`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor `claude`, carril c1, autónomo) | F0 | Inicio en rama `tarea/T-PC6-04` desde `main` (`2c4fe02`). |
| 2026-12-16 | analista-requisitos | F1 | 01-analisis.md: 8 huecos. |
| 2026-12-16 | Dueño delegado (fable) | F1 | Elegir: APROBADO, opciones conservadoras (ver Decisiones). |
| 2026-12-16 | arquitecto | F2 | 02-plan.md (migración 0054_stock_opcional provisoria, ADR 0071, propuesta 0046). Riesgo alto. |
| 2026-12-16 | Dueño delegado (fable) + abogado del diablo (fable) | F2 | Parada 1: vuelta 1 APROBADO / abogado CAMBIOS (7); vuelta 2 APROBADO. |
| 2026-12-16 | qa-pruebas + dev-backend | F3 | Tandas 1–2 en verde (dominio, migración 0054_stock_opcional, flag editable). Pruebas de tandas 3–4 en rojo. |
| 2026-12-16 | Claude Code (motor `claude`, carril c1, retoma) | F3 | Tandas 3–4 en verde (go test ./... y make lint); ajustadas TestCatalogo_Columnas y TestEsquema_TablasStrict a la migración 0054_stock_opcional. |
| 2026-12-16 | revisores F4 (alcance, datos, pruebas, dinero, pagos, seguridad) | F4 | Ronda 1 sin bloqueantes; 4 importantes resueltos (sin Dueño no frena la venta; pack con precio propio en integración). 04-revision.md. |
| 2026-12-16 | documentador | F6 | ADR 0071, propuesta 0046, ideas, CHANGELOG, FRONTEND-PENDIENTE, 06-cierre.md. |
| 2026-12-16 | verificador | F5 | make test y lint OK; e2e: gestion-diseno-c en rojo (flag ya no es de solo lectura) → spec ajustada al contrato (usa balanza_serie_enabled); 4 specs intermitentes pasan solas. |
| 2026-12-16 | verificador (2.ª vuelta, propia) | F5 | e2e entera: 459 passed, 3 intermitentes que pasan solas (21/21); 05-verificacion.md LISTO. |
| 2026-12-16 | Dueño delegado (fable) | F7 | Parada 2: APROBADO. Cierre salvo [Frontend]. |
| 2026-12-18 | Claude Code (motor `claude`, carril c4, autónomo) | F0–F7 pantalla | Rama `tarea/T-PC6-04-pantalla`: plan (delegado CAMBIOS→aplicado), tandas 1–5, revisión 1 ronda, e2e entera, cierre. |
