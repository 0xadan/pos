# Estado — T-NUE-160 Descuento por monto

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA — cerrada con commit `T-NUE-160: descuento por monto` (sin push) |
| Próximo paso | verificador: `make test`, `make test-frontend`, `make lint` y e2e de la caja, sobre el árbol con los arreglos de pantalla (hallazgos 2 y 8 de `04-revision.md`); después el Dueño aprueba láminas y propuesta 0196 |
| Plan aprobado | sí, por delegación del Dueño (`docs/tareas/DELEGADO-20261231.md` fila 63) |
| Commit base | c123461e (T-NUE-159) |
| Etapa | POST (adelantada por orden del Dueño, 2026-12-31) |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | base aprobada (Dueño, 2026-12-31): `P-Oferta-monto-1920`, `C-Venta-descuento-por-monto-1920`, `C-Venta-falta-para-descuento-1920`. Las 22 láminas nuevas: aprobadas por delegación (fila 64), pero `laminas.md` dice que falta que las mire el Dueño; se pide confirmar (ver `06-cierre.md`) |
| Documentación | `CHANGELOG.md`, `docs/sistema/` (módulo `ofertas-monto.md` y enlaces), ADR 0156, propuesta 0196, `docs/ideas.md`: escritos (F6) |

Corrida delegada: decisiones en `docs/tareas/DELEGADO-20261231.md` (filas 31–37, 63, 64, 73–76). Sin push.

## Bitácora
| Fecha | Quién | Fase | Qué |
| :--- | :--- | :--- | :--- |
| 2026-12-31 | analista-requisitos | F1 | `01-analisis.md` (adelantado); huecos decididos en el registro delegado, filas 31–37. |
| 2027-01-01 | orquestador | F2 | Se lanza el plan del arquitecto mientras T-NUE-159 espera la e2e. |
| 2027-01-01 | arquitecto | F2 | `02-plan.md` (183 líneas): `AplicarMonto` como paso final, migración 0150, ruta de previa de devolución, cinco tandas. Aprobado por delegación (fila 63). |
| 2027-01-01 | disenador | F2 | 22 láminas nuevas (`gen_monto.py`, `laminas.md`) y la tanda 23 del celular (`docs/diseno/android/04w-pantallas.html`, sin subir a Claude Design); aprobadas por delegación (fila 64). Cinco ajustes al contrato, anotados arriba del plan. |
| 2027-01-01 | qa, dev-backend, dev-frontend | F3 | Tandas 1 a 4 (dominio, integración, pantalla, cartel y celular): pruebas primero, después el código. Detalle en `03-implementacion.md`. |
| 2027-01-01 | revisores | F4 | Ronda 1 (10 hallazgos): 6 corregidos (1, 3 a 7); los 2 y 8 quedan para la ronda de pantalla; el 9 (mutaciones) lo cubren pruebas nuevas de qa; el 10 es F6. Detalle en `04-revision.md`. |
| 2027-01-01 | documentador | F6 | CHANGELOG, `docs/sistema/` (módulo nuevo y enlaces en ofertas, ticket, devolución, flujos y datos), ADR 0156, propuesta 0196, `docs/ideas.md`, `06-cierre.md`. Solo documentación; no se tocó código ni pruebas ni `docs/analisis-funcional.md`. |
| 2027-01-01 | dev-frontend, qa | F4 | Hallazgos 2 y 8 corregidos (`montoRev.test.ts`); 16 pruebas `MontoRev` por las mutaciones. |
| 2027-01-01 | orquestador | F5, F7 | `make test`, `make lint` y e2e entera (1.215) en verde; `05-verificacion.md`. Tildada en el plan y commiteada por delegación del Dueño. |
