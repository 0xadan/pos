# Estado — T-PC6-12 Diagnóstico para la puesta en marcha

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan |
| Próximo paso | arquitecto + qa-pruebas → `02-plan.md` |
| Plan aprobado | no |
| Commit base | a463c9bd5da98d3873c95ac1650aa2883194bc86 |
| Etapa | PC-6 |
| Marcas | ninguna (el diagnóstico en la PC real lo corre el Dueño al instalar, T-PC6-08) |
| Modo | backend (nivel 4; carril c4, motor claude) |
| Riesgo | (se anota al terminar F2) |
| Diseño | no aplica (comando de consola) |
| Revisores previstos | alcance, seguridad, datos, pruebas, rendimiento |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (carril c4, motor claude, autónomo) | F0 | Inicio en `tarea/T-PC6-12` desde `main` (`a463c9b`). Tags `backend-pc-4` y `backend-pc-5` presentes. |
| 2026-12-16 | analista-requisitos (claude) | F1 | `01-analisis.md`: 12 chequeos, solo backend (consola, sin pantalla ni API), 10 huecos con opción conservadora. |
| 2026-12-16 | arquitecto (claude) | F2 | `02-plan.md`: subcomando `diagnostico [imprimir]`, paquete `shared/diagnostico` con puertos `Sistema` y `Carga`, 13 chequeos, plan de pruebas completo, riesgo normal. |
