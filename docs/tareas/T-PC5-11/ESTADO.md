# Estado — T-PC5-11 Búsqueda tolerante y sinónimos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F6 — hecha; espera la migración 0041 en main para integrar (luego F7) |
| Próximo paso | cuando 0039, 0040 y 0041 estén en main: `git switch tarea/T-PC5-11`, `git merge main`, `make test` y `make lint`, `scripts/agentes/carril.sh integrar tarea/T-PC5-11 "Merge T-PC5-11: búsqueda tolerante y sinónimos"`, bitácora |
| Plan aprobado | sí (decisión conservadora del carril, sin subagentes; ver `02-plan.md`) |
| Etapa | PC-5 |
| Modo | backend (nivel 4, carril c3) |
| Riesgo | medio (migración nueva, orden de resultados de la caja; sin dinero) |
| Diseño | no aplica (modo backend; pantalla diferida) |
| Revisores | ninguno (sin subagentes; pruebas propias y lint). Si el Dueño quiere revisión: `/pos:revisar` |

## Qué quedó
- Código y pruebas listos; `make lint` verde; `make test` corrido con la migración numerada 0039 (ver bitácora de `AUTONOMO.md`).
- La migración se renombró a **`0042_sinonimo.sql`** (número reservado con `reservar.py`). El runner no admite huecos: la rama no arranca hasta que lleguen a main 0039 (T-PC5-01), 0040 (CIERRE-PC-4-H4) y 0041 (T-PC5-06). Por eso la tarea está bloqueada con «espera la migración 0041 de T-PC5-06».
- Al integrar: revisar que ningún test cuente migraciones por número; el contenido de la 0042 no depende de las otras.

## Decisiones (Dueño delegado, conservadoras)
- Sin PUT de sinónimos ni auditoría RN-21; `busqueda` es clave opcional de `features.json` (si falta: tolerante y 30 días) para no romper instalaciones ni fixtures.
- Los tests de RF-01 sobre ARTICULOS1.csv se fijaron con `tolerante: false` (con la tolerancia «jamon» trae «jabón», por diseño).
- Los más vendidos se recalculan cuando cambia el turno (al abrir la caja); sin turno (consultor) se usa lo calculado.
