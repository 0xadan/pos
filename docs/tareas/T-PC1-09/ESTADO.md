# Estado — T-PC1-09 Turno de caja: apertura

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Aparte, cuando el Dueño lo pida: aplicar la propuesta 0003 |
| Plan aprobado | sí, 2026-12-02 |
| Commit base | `ed2b5e78303d128b007140d4074aa1ef182f7ea7` |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, verificador, revisor-datos, revisor-dinero, revisor-seguridad, revisor-caja |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Ranking de "Más usados" (`RF-63`): se ordena por **cantidad de ventas (tickets) distintas** donde apareció el producto en los últimos 7 días (`COUNT(DISTINCT venta_id)`).
- Productos elegibles en "Más usados" (`RF-63`): opción C elegida por el Dueño — productos activos sin código de barras: genéricos (`PRECIO_LIBRE`), pesables (`PESABLE`) y productos `NORMAL` que no tengan ningún código de barras cargado en `codigo_barra` (ej. facturas por unidad, huevos sueltos, hielo). El completado si hay menos de 16 con ventas sigue `RF-63` (genéricos por código y luego pesables por PLU).

- Parada 1 (2026-12-02): plan aprobado. Apertura sin PIN y auditada; fondo $0 a $100.000.000 con campo vacío; sin turno se ofrece F sin abrir el modal; ventana móvil de 168 h. Aprobadas la propuesta 0003 (redactarla, sin editar el documento maestro) y las notas en T-PC1-10.

## Observaciones de contexto (F0)
- Todas las tareas previas (`T-PC1-01` a `T-PC1-08`) están tildadas en `docs/PLAN_IMPLEMENTACION.md`.
- `git status` sin cambios en archivos trackeados; hay 5 archivos untracked preexistentes (`backend/server`, `testdata/starpos/VENTAS_*.csv`) que no pertenecen a esta tarea y no deben agregarse al commit.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-01 | Antigravity / orquestador | F0 | Inicio de T-PC1-09, contexto verificado, commit base `ed2b5e78303d128b007140d4074aa1ef182f7ea7`. |
| 2026-12-01 | Antigravity / analista-requisitos | F1 | Análisis guardado en `01-analisis.md`. Parada motivo A por 2 definiciones faltantes en `RF-63`. |
| 2026-12-01 | Antigravity / orquestador | F1 | Retomada F1: Dueño confirmó ranking por tickets distintos (`COUNT(DISTINCT venta_id)`). Pendiente explicar y definir qué productos entran en Más usados. |
| 2026-12-01 | Antigravity / orquestador | F2 | Dueño eligió opción C para Más usados (genéricos, pesables y NORMAL sin código de barras). Pasando a F2 (`arquitecto`). |
| 2026-12-02 | Claude Code / orquestador | F2 | Retomada con /pos:retomar. Árbol coincide con el estado. Delegando plan técnico en `arquitecto`. |
| 2026-12-02 | Claude Code / arquitecto | F2 | Plan técnico en `02-plan.md`. Pendiente plan de pruebas (qa-pruebas). |
| 2026-12-02 | Claude Code / qa-pruebas + orquestador | F2 | Plan de pruebas completo; resueltos los huecos de diseño. Parada 1. |
| 2026-12-02 | Claude Code / orquestador | F3 | Plan aprobado por el Dueño. Inicio de F3. |
| 2026-12-02 | Claude Code / qa-pruebas, dev-backend, dev-frontend | F3 | Pruebas en rojo y luego en verde; `make test`, `make lint`, `make test-e2e` (17/17) según dev-frontend. A mostrar en Parada 2: texto nuevo «No se pudo saber si la caja está abierta.» + «Reintentar». |
| 2026-12-02 | Claude Code / revisores | F4 | Dos rondas; caja y datos corregidos y aprobados. |
| 2026-12-02 | Claude Code / verificador, documentador | F5–F6 | Pruebas, lint y e2e (20/20) en verde; documentación escrita. Parada 2. |
| 2026-12-02 | Claude Code / orquestador | F7 | El Dueño aprobó el cierre. Tarea tildada y commiteada. |
