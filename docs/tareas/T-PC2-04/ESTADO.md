# Estado — T-PC2-04 Poller central y eventos por WebSocket

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno (tarea cerrada) |
| Plan aprobado | sí (2026-12-09) |
| Commit base | bbb879e595ae41b376e4627e6e2480a571dd9001 |
| Etapa | PC-2 |
| Marcas | ninguna (depende de T-PC2-03, cerrada) |
| Revisores previstos | revisor-alcance, revisor-pagos, revisor-datos, revisor-caja, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Visor: solo mensajes WS, sin pantalla (PC-5).
- 429 no cuenta como sin conexión; espera con Retry-After o creciente hasta 30 s; Manual se ofrece igual pasado un tiempo (a fijar en el plan).
- Entran M3 (lock por intento) y R2-1 (Timeout sin orden pasado vence_en); F-D1 queda para T-PC2-06.

- Pruebas: el índice único intento_abierto_cuenta (0015) hoy impide 2 intentos por cuenta; la prueba del criterio Acepta usa un PagosQR falso. Todo 429 (incluido el del POST inicial) arma la espera de la cuenta y devuelve CobroQR con Limitado.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-09 | Claude Code | F0 | Inicio |
| 2026-12-09 | Claude Code / analista-requisitos | F1 | 01-analisis.md listo; 2 preguntas al Dueño |
| 2026-12-09 | Claude Code / arquitecto + qa-pruebas | F2 | 02-plan.md completo; esperando aprobación |
| 2026-12-09 | Claude Code | F2→F3 | Plan aprobado por el Dueño. Propuesta 0021 (panel cobros recibidos, para T-PC2-09) aprobada, sin aplicar al doc maestro |
| 2026-12-09 | qa-pruebas | F3 t1-2 | Pruebas Go rojas escritas (no compilan por API faltante) |
| 2026-12-09 | dev-backend | F3 t1-2 | Backend en verde (build, vet, test, race). Falta cobro_visor y tandas 3-4 |
| 2026-12-09 | qa-pruebas + dev-backend | F3 t3 | Pruebas WS/front rojas; backend WS en verde (cobro_visor, aviso a los 60 s exactos). Corregí el orden de claves en TestWS_CobroVisor_SoloCamposPermitidos (error de la prueba) |
| 2026-12-09 | dev-frontend | F3 t4 | Frontend verde (Vitest, svelte-check, eslint, e2e cobro-qr 13/13). F3 completa; arranca F4 |
| 2026-12-09 | revisores | F4 | Ronda 1: 0 bloqueantes, I1 a corregir, I2 documentar, I3 en F6. 04-revision.md |
| 2026-12-09 | dev-backend + dev-frontend | F4 | Ronda 1 de correcciones hecha (I1, M1-M6); I2 y I3 pendientes de documentar en F6 |
| 2026-12-09 | verificador | F5 | make test, lint y test-e2e (151) en verde; solo falta documentación de F6 |
| 2026-12-09 | documentador | F6 | ADR 0031, CLAUDE.md/AGENTS.md, CHANGELOG, 06-cierre.md |
| 2026-12-09 | Claude Code | F7 | Dueño aprobó el cierre; commit de la tarea sin propuesta 0021 y propuesta 0021 en commit aparte |
