# Estado — T-PC2-01 Prueba de concepto de transferencias y preparación de cuentas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno; próxima tarea del plan: `T-PC2-02` |
| Plan aprobado | sí |
| Commit base | `aeaaeca9205ef8ed696918709ff28c5af600988f` |
| Etapa | PC-2 |
| Marcas | `[Persona]`: prueba manual con cuenta real de MP (transferencias chicas al CVU + crear sucursal y caja por cuenta), fuera de `make test` y sin guardar tokens en el repo |
| Revisores previstos | `revisor-alcance`, `revisor-seguridad`, `revisor-pagos` |

## Preguntas abiertas
- (ninguna por ahora)

## Decisiones tomadas en la tarea
- ADR `0002` aceptada (2026-12-08): `/v1/payments/search` devuelve transferencias al CVU en segundos (`account_fund` / `bank_transfer` / `cvu`); `T-PC2-05` continúa.
- El Dueño posterga el alta de sucursal y caja v2 en las cuentas definitivas del local (Paso 3 de `persona.md`) para cuando se carguen en `T-PC2-02`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-08 | Antigravity / orquestador | F0 | Inicio; PC-1 28/28 completa, `git status` limpio. |
| 2026-12-08 | Antigravity / orquestador | F1 | Lanzados `analista-requisitos` e `investigador-apis` en paralelo. |
| 2026-12-08 | Antigravity / orquestador | F2 | Creados `01-analisis.md`, `02-plan.md` y guía `persona.md`. Parada 1. |
| 2026-12-08 | Antigravity / orquestador | F3 | Recibido resultado PoC del Dueño (2 transferencias al CVU OK); redactado ADR `0002` y actualizado `README.md` y `persona.md`. |
| 2026-12-08 | Antigravity / orquestador | F4 | Revisión en paralelo (`alcance`, `seguridad`, `pagos`); resueltos 2 importantes y 2 sugerencias de `revisor-pagos` en `0002` y `persona.md`. |
| 2026-12-08 | Antigravity / orquestador | F5 | `verificador` en verde (`make test`, `make lint`, `guardarrailes.py` 0 errores); guardado `05-verificacion.md`. |
| 2026-12-08 | Antigravity / orquestador | F6 | `documentador` actualizó `CHANGELOG.md` y creó `06-cierre.md`. Parada 2 (aprobación de cierre). |
| 2026-12-08 | Antigravity / orquestador | F7 | Verificado `bank_info.payer` vacío / `e2e_id` disponible; actualizados `0002` y `persona.md`; tildada en el plan y commiteada con aprobación del Dueño. |
