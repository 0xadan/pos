# Estado — T-NUE-159 Oferta por categoría

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Pendiente del Dueño: propuesta 0195 y las preguntas de `06-cierre.md` |
| Plan aprobado | sí, por delegación del Dueño (2026-12-31, `docs/tareas/DELEGADO-20261231.md` fila 42) |
| Commit base | 5d11671a (T-NUE-158) |
| Etapa | POST (adelantada por orden del Dueño, 2026-12-31) |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-31): `P-Oferta-categoria-1920`, `P-Cartel-categoria-80mm`, `P-Ofertas-tipos-nuevos-1920`; estados que faltan, por delegación |
| Revisores previstos | alcance, verificador, disenador, dinero, datos, caja, seguridad, pruebas |

## Bitácora
| Fecha | Quién | Fase | Qué |
| :--- | :--- | :--- | :--- |
| 2026-12-31 | analista-requisitos | F1 | `01-analisis.md` (adelantado durante T-NUE-157): 16 huecos, ninguno bloquea. |
| 2026-12-31 | orquestador | F1 | Huecos decididos por delegación: filas 26 a 30 de `docs/tareas/DELEGADO-20261231.md` (vale la recomendada en los 16). |
| 2026-12-31 | arquitecto | F2 | `02-plan.md` (139 líneas): migración 0149 (`oferta.categoria_id`, `oferta_participante` de solo agregado y su vista), puertos `Comisiones` y `AlCambiarComisiones`, tres rutas nuevas. |
| 2026-12-31 | orquestador | F2 | Plan aprobado por delegación, con un ajuste: no se edita `.claude/rules/dinero.md`. |
| 2026-12-31 | disenador | F2 | 24 láminas nuevas (`gen_categoria.py`, `laminas.md`), aprobadas por delegación; cinco ajustes al contrato anotados arriba del plan. |
| 2027-01-01 | qa-pruebas, dev-backend, dev-frontend | F3 | Tandas 1, 2a, 2b, 3 y 4 en verde (`03-implementacion.md`). e2e `oferta-categoria.spec.ts` pasó a la primera (`/tmp/pos-suites-1000/20270101-002806-…`). En el camino apareció FIX-20270101-pruebas-anio (pruebas viejas rotas por el cambio de año; commit aparte). |
| 2027-01-01 | orquestador | F4 | Ronda 1: alcance, dinero, datos, caja, seguridad, pruebas y diseñador, en paralelo. |
| 2027-01-01 | revisores, dev, qa, disenador | F4 | Dos rondas (`04-revision.md`): sin bloqueantes de código; corregidos M1, M2, B1, B3, G1, C1–C5, A1, D1–D6 y 10 pruebas nuevas por mutaciones. Decisiones 54–62 en el registro delegado. |
| 2027-01-01 | documentador | F6 | CHANGELOG, `docs/sistema/` (nuevo `modulos/ofertas-categoria.md`), ADR 0155, propuesta 0195, `06-cierre.md`. |
| 2027-01-01 | orquestador | F5 | `make test` OK a la tercera (01:33, `/tmp/pos-suites-1000/20270101-013339-make-test-3gg15q90.log`; las dos anteriores fallaron por pruebas, ver `04-revision.md`); `make lint` OK (01:37, `…013737-make-lint-tm1qf1c9.log`). |
| 2027-01-01 | orquestador | F5 y F7 | e2e entera OK a la segunda (1.212); `make lint` repetido OK; guardarraíles 0 errores (`05-verificacion.md`). Cierre aprobado por delegación; tarea tildada y commiteada, sin push. |
