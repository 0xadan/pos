# Estado — T-NUE-161 Sorteo

| Campo | Valor |
| :--- | :--- |
| Fase actual | Cerrada salvo [Persona] — commit `T-NUE-161: sorteo con cupones` (sin push). Falta la prueba del cupón en la TM-T20 (`06-cierre.md`) |
| Próximo paso | 1) arreglar el registro del cupón en `hardware.go` para que `generar.py` corra; 2) correr `generar.py` y `--check`; 3) F5: `make test`, `make test-frontend`, `make lint`, e2e; 4) el Dueño mira las láminas y la propuesta 0197; 5) commit `T-NUE-161: sorteo con cupones` |
| Plan aprobado | sí, por delegación del Dueño (`docs/tareas/DELEGADO-20261231.md` filas 65 a 67; la fila 66 cambia la D8 del plan: elegir el ganador pide siempre PIN) |
| Commit base | `1f0b989d` (T-NUE-160 commiteada) |
| Etapa | POST (adelantada por orden del Dueño, 2026-12-31) |
| Marcas | [Persona]: probar el cupón en la TM-T20 real (lo hace el Dueño) |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-31): `P-Cupon-sorteo-{80mm,gratis-80mm,reimpresion-80mm}`, `P-Sorteo-{nuevo,en-marcha,elegir-ganador,ganador,suspender}-1920`, `P-Sorteos-{1920,vacio-1920}`; estados que faltan, por delegación |

Corrida delegada: decisiones en `docs/tareas/DELEGADO-20261231.md` (filas 46–50). Sin push.

## Bitácora
| Fecha | Quién | Fase | Qué |
| :--- | :--- | :--- | :--- |
| 2026-12-31 | analista-requisitos | F1 | `01-analisis.md` (adelantado); huecos decididos en el registro delegado, filas 46–50. |
| 2027-01-01 | orquestador | F2 | Se lanza el plan del arquitecto mientras T-NUE-160 está en F3. |
| 2027-01-01 | arquitecto | F2 | `02-plan.md` (170 líneas): en el módulo `ofertas`, migración `0151_sorteo.sql` (ocho tablas), números en la transacción de la venta y cupón por el outbox. Aprobado por delegación. |
| 2027-01-01 | disenador | F2 | 21 láminas nuevas (`gen_sorteo.py`, `laminas.md`). Aprobadas por delegación (filas 68 a 72); ajustes arriba del plan. |
| 2027-01-01 | qa-pruebas | F2 | «Plan de pruebas» en `02-plan.md`. Decisión 77 y ajuste 7 arriba del plan. |
| 2027-01-01 | orquestador | F3 | Empieza la implementación sobre el commit base `1f0b989d` (T-NUE-160 cerrada). |
| 2027-01-01 | dev-backend, dev-frontend | F3 | Partes A, B y C del servidor y tanda 3 de pantalla escritas; pruebas de la tanda 2b con 3 rojas (datos de las pruebas, según `03-implementacion.md`). |
| 2027-01-01 | documentador | F6 | Documentación: CHANGELOG, `docs/sistema/` (módulo `ofertas-sorteos.md`, flujo `sorteo.md` y enlaces), ADR 0157, propuesta 0197, `docs/ideas.md`, `06-cierre.md`. `generar.py` no corre por el registro del cupón en `hardware.go`: `generado/` sin regenerar. Sin F5 todavía. |
| 2027-01-01 | revisores, dev, qa | F4 | Ronda 1: `04-revision.md` (11 hallazgos, corregidos o aceptados). |
| 2027-01-01 | orquestador | F5, F7 | Suites completas en verde (`05-verificacion.md`); commit por delegación del Dueño. No se tilda en el plan: queda el paso [Persona] de la impresora. |
