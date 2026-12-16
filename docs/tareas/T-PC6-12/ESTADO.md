# Estado — T-PC6-12 Diagnóstico para la puesta en marcha

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno (integrada a main) |
| Plan aprobado | sí (Dueño delegado, ronda 1 con 3 cambios aplicados, 2026-12-16) |
| Commit base | a463c9bd5da98d3873c95ac1650aa2883194bc86 |
| Etapa | PC-6 |
| Marcas | ninguna (el diagnóstico en la PC real lo corre el Dueño al instalar, T-PC6-08) |
| Modo | backend (nivel 4; carril c4, motor claude) |
| Riesgo | normal (no toca dinero, cobros, fiscal, estados, outbox, migraciones ni cripto) |
| Diseño | no aplica (comando de consola) |
| Revisores | alcance, seguridad |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Reservas: ADR 0070.
- (Dueño delegado, Parada 1) Umbrales sin cifra en el maestro: escritura 1 MiB+fsync < 250 ms, libre ≥ 5 GiB y ≥ 10 %, backup ⚠ > 48 h; UPS y `POS_ARCA=falso` = ⚠; «solo lee» = no toca nada existente ni deja restos (ADR 0070). A validar en T-PC6-08.
- Sin pantalla ni API: la tarea se tilda al cerrar (no va a `FRONTEND-PENDIENTE.md`).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (carril c4, motor claude, autónomo) | F0 | Inicio en `tarea/T-PC6-12` desde `main` (`a463c9b`). Tags `backend-pc-4` y `backend-pc-5` presentes. |
| 2026-12-16 | analista-requisitos (claude) | F1 | `01-analisis.md`: 12 chequeos, solo backend (consola, sin pantalla ni API), 10 huecos con opción conservadora. |
| 2026-12-16 | arquitecto (claude) | F2 | `02-plan.md`: subcomando `diagnostico [imprimir]`, paquete `shared/diagnostico` con puertos `Sistema` y `Carga`, 13 chequeos, plan de pruebas completo, riesgo normal. |
| 2026-12-16 | Dueño delegado (fable) | F2 | Parada 1: `CAMBIOS` (UPS ⚠, `POS_ARCA=falso` ⚠, cuatro rutas `POS_DIR_*` en la carga) aplicados en `02-plan.md`; con eso, aprobado. ADR 0070 reservado. |
| 2026-12-16 | qa-pruebas ×2 + dev-backend ×2 (claude) | F3 | Tanda A (chequeos, 18 pruebas) y B (subcomando + carga real, 6 pruebas, ~21 s) en verde; vet/staticcheck/gofmt limpios. |
| 2026-12-16 | revisor-alcance, revisor-seguridad, dev-backend, documentador (claude) | F4/F6 | Ronda 1: 1 importante y 8 menores corregidos (`04-revision.md`). CHANGELOG, ADR 0070, CLAUDE.md, `06-cierre.md`. |
| 2026-12-16 | Claude Code (carril c4, motor claude, autónomo) | F5 | Reverificación sobre HEAD: make test y make lint EXIT 0, guardarraíles 0 errores. |
| 2026-12-16 | Dueño delegado (fable) + Claude Code (carril c4, motor claude) | F7 | Parada 2: APROBADO (comprobó go test de diagnostico y cmd/server). Tilde en el plan, bitácora y cierre. |
