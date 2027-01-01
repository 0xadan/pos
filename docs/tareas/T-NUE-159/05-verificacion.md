# Verificación — T-NUE-159

Hecha por el orquestador el 2027-01-01, con el árbol final (después de las dos rondas de revisión).

| Control | Resultado | Evidencia |
| :--- | :--- | :--- |
| `make test` | OK a la tercera: 139 paquetes de Go, 554 archivos y 8.720 pruebas de Vitest | `/tmp/pos-suites-1000/20270101-013339-make-test-3gg15q90.log`. Las dos anteriores fallaron por pruebas, no por código (`04-revision.md`) |
| `make lint` | OK, repetido después de los últimos cambios de specs | `/tmp/pos-suites-1000/20270101-021631-make-lint-70awtvbi.log` |
| `make test-e2e` entera | OK a la segunda: 1.212 (381 + 157 + 413 + 261) | `/tmp/pos-suites-1000/20270101-020033-make-test-e2e-7cxhgtbf.log`. La primera dio 15 fallas, todas de specs viejas atadas a la fecha del 1 de enero (FIX-20270101-pruebas-anio) |
| Guardarraíles contra `5d11671a` | 586 archivos, 0 errores, 3 avisos (dos `toFixed` de medidas del cartel en `dibujoA4.ts`, no es plata; una prueba vieja sin ID) | `scripts/agentes/guardarrailes.py --base 5d11671a` |
| Documentación generada | Al día | `scripts/documentacion/generar.py --check` |
| Maestro, `CLAUDE.md`, `.claude/`, `config/`, `go.mod`, `package.json` | Sin cambios | `git diff 5d11671a --stat` |
| Migraciones | Solo la `0149` nueva; ninguna aplicada editada | revisor de datos |
| Requisitos con prueba | RF-14, RN-31, RN-18, RF-16, RN-30; CP-134, CP-135, CP-146, CP-147 | revisor de alcance y `grep` (`trazabilidad.py --tarea` no lee esta sección del plan) |
| Plata | 30.000 tickets sin categorías idénticos a `5d11671a`; 60.000 con categorías, ninguno más caro ni con descuento de más | revisor de dinero, ronda 2 |

Definición de terminado: escenarios cumplidos y pruebas en verde; centavos sin `float`; «Sumarlo» idempotente y auditado (`OFERTA_PRODUCTO_ACEPTADO`), sin PIN según la tabla de RN-21; funciona sin internet (no consulta nada afuera); sin teclas nuevas; CHANGELOG y `docs/sistema/` actualizados; cambios al maestro solo como propuesta 0195.

Pendiente del Dueño: propuesta 0195, preguntas de `laminas.md` y el pedido sobre `.claude/rules/dinero.md` (`06-cierre.md`). La lámina `P-Cartel-categoria-A4-de-a-2` la aprobó el 2027-01-01.
