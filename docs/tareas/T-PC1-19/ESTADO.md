# Estado — T-PC1-19 Ajustes, devoluciones y anulaciones

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | (ninguno — lista para T-PC1-20) |
| Plan aprobado | sí |
| Commit base | `1ca7f391e0bc620bf23b4a1f6e324be271bf2d18` |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-dinero, revisor-datos, revisor-pagos, revisor-seguridad, revisor-caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- **Acceso devoluciones (`Alt+T`):** Modal mínimo en `Alt+T` (últimas ventas / buscar por ticket + botón Devolver); T-PC1-22 lo amplía después.
- **Señas y envases (`RF-35`):** Botones rápidos en caja que agregan líneas `SENA`/`ENVASE` al ticket (solo o mixto); se devuelven por `Alt+T` o con un botón rápido de devolución de seña/envase si no hay ticket.
- **`E`/`D` (`RN-08`):** Selector Total / Ítem en el modal, bloquear `total <= 0`, y al borrar un ítem con `Supr` borrar también su ajuste vinculado (`item_ajustado_id`).
- **Devoluciones (`RF-33`, `RN-22`):** Prorratear ajuste total con `shared/dinero.Prorratear`, imputar devolución en efectivo al turno abierto actual (aunque la venta sea de un turno cerrado) y abrir cajón (`ESC p`) si sale efectivo.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-06 | Antigravity / orquestador | F0 | Inicio. T-PC1-01..18 tildadas. Sin bloqueos ni [Persona]. Untracked locales existentes en git status (no se tocan). |
| 2026-12-06 | Antigravity / analista-requisitos | F1 | `01-analisis.md` generado. 4 definiciones confirmadas por el Dueño. |
| 2026-12-06 | Antigravity / arquitecto | F2 | Diseño técnico escrito en `02-plan.md`. |
| 2026-12-06 | Antigravity / qa-pruebas | F2 | Plan de pruebas por tandas incorporado a `02-plan.md`. Plan aprobado por el Dueño. |
| 2026-12-06 | Antigravity / qa-pruebas + dev-backend | F3-T1 | Dominio Go (`ajustes`, `devolucion`, `ticket`) en verde; `make test` OK. |
| 2026-12-06 | Antigravity / qa-pruebas + dev-backend | F3-T2 | Migración 0009, servicios, SQLite, HTTP y `TestRN21_TablaCompletaPC1_19` en verde; `make test`, `go vet`, `staticcheck` OK. |
| 2026-12-06 | Antigravity / qa-pruebas + dev-frontend | F3-T3 | Teclado, 4 modales, `CajaPC.svelte`, Vitest (1195/1195) y Playwright (101/101) en verde; `make lint` OK. |
| 2026-12-06 | Antigravity / revisores (6) | F4 | Ronda 1: 3 IMPORTANTE + 2 MENOR; Ronda 2: 6/6 APROBADOS (`04-revision.md`). |
| 2026-12-06 | Antigravity / verificador | F5 | LISTO PARA F6: `make test`, `make lint`, `make test-e2e` (101/101), `guardarrailes.py` (0/0), `trazabilidad.py` (7/7). |
| 2026-12-06 | Antigravity / documentador | F6 | `CHANGELOG.md`, ADR `0020`, propuesta `0011` y `06-cierre.md` escritos. |
| 2026-12-06 | Antigravity / orquestador | F7 | Aprobado por el Dueño. Tildada en `PLAN_IMPLEMENTACION.md` y commiteada. |
