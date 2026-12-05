# Estado — T-PC1-15 Clientes y cuenta corriente

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | (ninguno — tarea cerrada) |
| Plan aprobado | sí |
| Commit base | b6f8fdf44129529ed3af1e7837a361575a8eea55 |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-datos, revisor-dinero, revisor-pagos, revisor-seguridad, revisor-caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- **Acceso a pantalla Clientes (1a):** Vista dedicada `#/clientes` desde la barra superior de la caja + botón de acceso en modales `W` y `Alt+W`, sin modificar `config/atajos.json`.
- **Cobro `Alt+W` (2a):** Tope en la deuda actual (`> $0` y `<= saldo_actual`), con campo opcional "Efectivo recibido" para calcular vuelto (`vuelto_centavos` en `PAGO`); el neto abonado impacta en saldo y efectivo esperado (`RN-22`).
- **Lista semanal de deudores y `wa.me` (3a):** Todos los clientes activos con `saldo > $0` ordenados por mayor deuda, con filtro opcional `≥ 7 días`; `telefono` opcional en el alta y botón `wa.me` deshabilitado si falta teléfono.
- **Asignar cliente `W` (4a):** Permitido incluso con ticket vacío (`0` ítems) teniendo turno abierto; aviso de deuda destacado no bloqueante en caja (amarillo dentro del límite, rojo si lo alcanzó/superó).
- **Saldo inicial y baja lógica (5a):** Campo opcional "Saldo inicial" solo al crear cliente (genera `SALDO_INICIAL` inmutable en `MOVIMIENTO_CC` en la misma transacción); impedir baja lógica si `saldo ≠ $0`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-05 | Antigravity | F0 | Inicio. Precondiciones OK (T-PC1-01 a T-PC1-14 tildadas, sin bloqueos ni [Persona]). Commit base `b6f8fdf44129529ed3af1e7837a361575a8eea55`. Hay archivos sin seguimiento preexistentes (`backend/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*.csv`) que no se tocan. |
| 2026-12-05 | Antigravity (`analista-requisitos`) | F1 | Análisis completo en `01-analisis.md`. Parada motivo A por 5 definiciones de comportamiento visible no especificadas en el documento maestro. |
| 2026-12-05 | Antigravity | F1→F2 | El Dueño aprobó las 5 opciones recomendadas (1a–5a). Se delega diseño del plan técnico en `arquitecto`. |
| 2026-12-05 | Antigravity (`arquitecto` + `qa-pruebas`) | F2 | Plan técnico y plan de pruebas completos en `02-plan.md`. Parada 1 presentada al Dueño para aprobación. |
| 2026-12-05 | Antigravity | F2→F3 | Plan aprobado por el Dueño. `qa-pruebas` escribió pruebas en rojo; `dev-backend` y `dev-frontend` implementaron hasta verde (Go 37 pkgs, Vitest 996, Playwright 74, lint 0). |
| 2026-12-05 | Antigravity (`revisor-*`) | F4 | Ronda 1: 5 aprobados + `revisor-datos` (1 bloqueante, 2 importantes). Corregidos con `dev-backend` y 2 menores de `revisor-caja` con `dev-frontend`. Ronda 2: `revisor-datos` APROBADO. 6/6 aprobados en `04-revision.md`. |
| 2026-12-05 | Antigravity (`verificador`) | F5 | Verificación completa en verde (`make test`, `make lint`, `make test-e2e` 74 passed, `guardarrailes.py` 0 errores, `trazabilidad.py` 3/3). Guardado en `05-verificacion.md`. |
| 2026-12-05 | Antigravity (`documentador`) | F6 | Actualizado `CHANGELOG.md`, creado ADR `0016-clientes-cuenta-corriente.md` (+ índice `README.md`) y `06-cierre.md`. `guardarrailes.py` 63 archivos · 0 errores. Parada 2 presentada al Dueño. |
| 2026-12-05 | Antigravity | F7 | Aprobado por el Dueño. Tildada `T-PC1-15` en `docs/PLAN_IMPLEMENTACION.md` y commit realizado. |
