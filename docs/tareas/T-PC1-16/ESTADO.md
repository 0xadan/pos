# Estado — T-PC1-16 Cobro en efectivo y fiado; máquina de estados

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | (ninguno — tarea cerrada y commiteada) |
| Plan aprobado | sí (2026-12-05) |
| Commit base | `376e3697b07d81bf966e821b59dd9b82974799c4` |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- **Modal de cobro (`Espacio`):** arranca en selector de medios (`1` Efectivo, `5` Fiado; `2`/`3`/`4` deshabilitados). Pulsar `1` enfoca Efectivo (monto a cubrir = saldo pendiente; si se edita menor, se agrega el tramo y el resto va a `5` Fiado o viceversa). Al cubrir el total, `Enter`/`P` confirman.
- **Modos de impresión (`RF-47`) antes de `T-PC1-17`:** respetar los 3 modos (`preguntar`: `Enter` sin imprimir / `P` imprime; `siempre`: imprime; `nunca`: no imprime) y registrar solo la intención en el evento/respuesta sin aviso ni error hasta `T-PC1-17`.
- **Fiado (`5`) y PIN por límite superado (`CP-34`):** si no hay cliente asignado con `W`, `5` Fiado se ve deshabilitado y al pulsarlo avisa `"Asigná un cliente con W antes de cobrar fiado."`. Si hay cliente y la porción fiada excede el límite (`saldo + monto_fiado > limite`), avisa y pide el PIN del Dueño recién al confirmar (`Enter`/`P`).
- **ADR registrado:** `docs/decisiones/0017-cobro-efectivo-fiado.md`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-05 | Antigravity / orquestador | F0 | Inicio. T-PC1-01..T-PC1-15 tildadas. Sin `[Bloquea]` ni `[Persona]`. Commit base `376e3697b07d81bf966e821b59dd9b82974799c4`. |
| 2026-12-05 | Antigravity / analista-requisitos | F1 | Generado `01-analisis.md`. Detectadas 3 preguntas bloqueantes para el Dueño antes de pasar a F2. |
| 2026-12-05 | Antigravity / orquestador | F1 | Dueño respondió las 3 preguntas (opciones recomendadas a, a, a). Se avanza a F2 (`arquitecto`). |
| 2026-12-05 | Antigravity / arquitecto + qa-pruebas | F2 | Completado `02-plan.md` con diseño hexagonal, contratos HTTP/UI y plan de pruebas trazado. |
| 2026-12-05 | Antigravity / orquestador | F3 | Plan aprobado por el Dueño. Ejecutado TDD secuencial (backend rojo → verde; frontend rojo → verde). |
| 2026-12-06 | Antigravity / 6 revisores | F4 | Ronda 1: 5 APROBADO, `revisor-pagos` 1 IMPORTANTE + 4 MENOR totales. Corregidos todos; ronda 2 `revisor-pagos` APROBADO (6/6). |
| 2026-12-06 | Antigravity / verificador | F5 | `make test`, `make lint`, `make test-e2e` (81 passed), guardarraíles (0/0) y trazabilidad (12/12) en verde. Guardado `05-verificacion.md`. |
| 2026-12-06 | Antigravity / documentador | F6 | Actualizados `CHANGELOG.md`, `docs/decisiones/0017-cobro-efectivo-fiado.md`, `docs/decisiones/README.md` y `06-cierre.md`. Parada 2 pendiente. |
| 2026-12-06 | Antigravity / orquestador | F7 | Aprobado por el Dueño. Tildada en `docs/PLAN_IMPLEMENTACION.md` y commiteada (`T-PC1-16: cobra en efectivo y fiado y cancela tickets con F11`). |
