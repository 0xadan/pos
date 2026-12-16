# Estado — T-PC6-04 Stock opcional

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan |
| Próximo paso | arquitecto → 02-plan.md; Parada 1 con Dueño delegado |
| Plan aprobado | no |
| Commit base | 2c4fe028235dafd919e4f6106a18465036e62a72 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c1, motor claude) |
| Riesgo | alto (migración y confirmación de la venta) |
| Diseño | no aplica (modo backend; pantalla diferida) |
| Revisores previstos | revisor-alcance, revisor-datos, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Huecos de 01-analisis §9 (Dueño delegado, 2026-12-16): (1) global = interruptor maestro; con global activo controla el producto con `controla_stock` o cuya categoría lo tenga. (2) No bloquea; stock negativo permitido. (3) Devolución repone y compra RF-65 suma, misma transacción, solo con control efectivo; RF-90/CP-71 no tocan stock. (4) Ajuste manual solo Dueño verificado, motivo obligatorio, sin PIN y sin LOG_AUDITORIA (RN-21 no lo lista); rastro en movimientos de solo agregado (usuario, dispositivo, motivo, anterior y nuevo); `AJUSTE_STOCK` con PIN → docs/ideas.md. (5) `stock_milesimas` y `controla_stock` efectivo en búsqueda y detalle, sin endpoint nuevo. (6) Delta = cantidad en milésimas del ítem sobre su producto real; sin producto no mueve; idempotente. (7) Capital parado en Inmovilizado: campo opcional en `FilaMapa`, stock×costo con shared/dinero, negativo = 0, marca costo estimado (RN-17). (8) Activar arranca como está; apagar conserva y deja de mover; sin recálculo.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor `claude`, carril c1, autónomo) | F0 | Inicio en rama `tarea/T-PC6-04` desde `main` (`2c4fe02`). |
| 2026-12-16 | analista-requisitos | F1 | 01-analisis.md: 8 huecos. |
| 2026-12-16 | Dueño delegado (fable) | F1 | Elegir: APROBADO, opciones conservadoras (ver Decisiones). |
| 2026-12-16 | arquitecto | F2 | 02-plan.md (migración 0052_stock_opcional provisoria, ADR 0071, propuesta 0046). Riesgo alto. |
