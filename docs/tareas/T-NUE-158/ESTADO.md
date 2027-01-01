# Estado — T-NUE-158 Oferta por escalera

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (2026-12-31) |
| Próximo paso | ninguno. Queda para el Dueño: aprobar o cambiar la propuesta 0194 y sus tres preguntas |
| Plan aprobado | sí, por delegación del Dueño (2026-12-31, `docs/tareas/DELEGADO-20261231.md` fila 21) |
| Commit base | 3c650074 (T-NUE-157) |
| Etapa | POST (adelantada por orden del Dueño, 2026-12-31) |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-31): `P-Oferta-escalera-1920`, `P-Oferta-escalera-bajo-margen-1920`, `P-Ofertas-tipos-nuevos-1920`; estados que faltan, por delegación |
| Revisores previstos | alcance, verificador, disenador, dinero, datos, caja, seguridad, pruebas |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Ver `docs/tareas/DELEGADO-20261231.md`, filas 15 a 20.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-31 | analista-requisitos | F1 | `01-analisis.md` (adelantado en paralelo con la 157); 11 huecos sin bloqueo, decididos por delegación. |
| 2026-12-31 | arquitecto | F2 | `02-plan.md` aprobado por delegación. Migración 0148, ADR 0154 y propuesta 0194 previstos. |
| 2026-12-31 | disenador | F2 | 22 láminas de PC y 1 del celular, aprobadas por delegación (`laminas.md`). |
| 2026-12-31 | qa-pruebas, dev-backend, dev-frontend | F3 | Tandas 1, 2a, 2b, 3 y 4 en verde (`03-implementacion.md`). e2e `oferta-escalera.spec.ts`: 2 de 2 (la spec pedía un PIN que el Dueño verificado no ve: corregida). |
| 2026-12-31 | orquestador | F4 | Ronda 1: alcance, dinero, datos, caja, seguridad, pruebas y diseñador, en paralelo. |
| 2026-12-31 | revisores, qa-pruebas, dev-backend, dev-frontend | F4 | Dos rondas (`04-revision.md`): sin bloqueantes; corregidos A1, A2, C1 a C3, D1, D2, S1, S2, S5, S7, S8; 7 pruebas nuevas por mutaciones. |
| 2026-12-31 | documentador | F6 | CHANGELOG, `docs/sistema/`, ADR 0154, propuesta 0194, `docs/ideas.md`, `06-cierre.md`. |
| 2026-12-31 | orquestador | F5 | `make test` OK (`/tmp/pos-suites-1000/20261231-230…`, 138 paquetes Go, 8.643 Vitest; la 1.ª corrida falló solo `TestAplicarOfertas_GrupoEnormeEsRapido` por carga: 105 ms contra un tope de 100; sola tarda 22 ms). `make lint` OK (`20261231-230801-make-lint-1_dlxxv2.log`). |
| 2026-12-31 | verificador, orquestador | F5 | `05-verificacion.md`: listo para cerrar. e2e entera OK en la 2.ª corrida (1.209). |
| 2026-12-31 | orquestador | F7 | Cierre por delegación del Dueño: tarea tildada y commit. Sin push. |
