# Estado — T-NUE-157 Oferta que se apaga sola bajo el costo

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (2026-12-31) |
| Próximo paso | ninguno. Queda para el Dueño: aprobar o cambiar la propuesta 0193 (punto c: ofertas forzadas por encima del costo) |
| Plan aprobado | sí, por delegación del Dueño (2026-12-31, `docs/tareas/DELEGADO-20261231.md` fila 8) |
| Commit base | 9fb176c1880fba14627b6d73409ae64faa214c77 |
| Etapa | POST (adelantada por orden del Dueño, 2026-12-31) |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-31): `P-Ofertas-tipos-nuevos-1920.dc.html` (aviso y estado de fila); estados que faltan, por delegación |
| Revisores previstos | alcance, verificador, disenador, dinero, datos, caja, pruebas |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-31 | Claude Code / orquestador | F0 | Inicio. `estado.py --tarea` no encuentra la sección «Después de la puesta en marcha»; la entrada se leyó del plan con grep. |
| 2026-12-31 | analista-requisitos | F1 | `01-analisis.md` listo, 14 huecos sin bloqueo; decisiones en `docs/tareas/DELEGADO-20261231.md` (#1 a #7). Lámina real del aviso: `P-Ofertas-tipos-nuevos-1920.dc.html`. |
| 2026-12-31 | arquitecto | F2 | `02-plan.md` listo y aprobado por delegación. Riesgo alto. ADR 0153 y propuesta 0193 previstos. |
| 2026-12-31 | qa-pruebas, dev-backend, dev-frontend, disenador | F3 | Tres tandas hechas (`03-implementacion.md`). e2e `oferta-apagada.spec.ts` 3/3. Corrección de `MarcarPublicada` en curso. |
| 2026-12-31 | revisores | F4 | Dos rondas, sin bloqueantes; 5 importantes corregidos (`04-revision.md`). |
| 2026-12-31 | documentador | F6 | CHANGELOG, `docs/sistema/`, ADR 0153, propuesta 0193, `06-cierre.md`. |
| 2026-12-31 | orquestador | F5 | `make test` OK (138 paquetes Go, 8580 Vitest) y `make lint` OK; e2e entera en curso. |
| 2026-12-31 | verificador, orquestador | F5 | `05-verificacion.md`. e2e entera: 1.ª corrida con 4 fallas por carga; 2.ª con 1 falla (`cierre-cobros`, carrera de la prueba anterior a la tarea, corregida en la spec); 3.ª limpia: 1.207 pasaron (`/tmp/pos-suites-1000/20261231-215341-make-test-e2e-o9q6mmjc.log`). `make test` y `make lint` OK. |
| 2026-12-31 | orquestador | F7 | Cierre por delegación del Dueño: tarea tildada y commit. Sin push. |
