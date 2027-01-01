# Verificación — T-NUE-161

Hecha por el orquestador el 2027-01-01, sobre el árbol que se commitea (base `1f0b989d`).

| Control | Resultado | Evidencia |
|---|---|---|
| `make test-e2e` (entera) | OK: 1.217 (381 + 157 + 425 + 254) | `/tmp/pos-suites-1000/20270101-055846-make-test-e2e-v4foph6o.log` |
| `make test` | OK: 139 paquetes de Go, 568 archivos y 8.921 pruebas Vitest | `/tmp/pos-suites-1000/20270101-061356-make-test-mj9ppdaj.log` |
| `make lint` | OK (incluye documentación al día) | `/tmp/pos-suites-1000/20270101-061755-make-lint-fghgnnye.log` |
| Archivos vedados | maestro, `CLAUDE.md`, `.claude/`, `config/atajos.json`, `go.mod`, `package.json` sin cambios; `config/features.json` suma `sorteos` y `sorteo_gratis_por_dia` (plan) | `git diff --stat 1f0b989d` |

Corridas que fallaron antes del verde:
- e2e entera (05:40): 4 de 1.215. `publicar.spec.ts` «el Cajero no ve Publicar» esperaba que `#/ofertas` devolviera al Cajero a la caja; ahora ve solo Sorteos (decisión 65): spec actualizada. `conectar-pantallas`, `configuracion-backup-drive` y `configuracion-frase-backup` fallaron con pruebas de Go corriendo a la par; solas, 29 de 29, y la e2e entera siguiente pasó completa sin nada más corriendo.
- `go test ./...` durante la implementación: tres pruebas nuevas con datos mal armados y tres que chocaban con la decisión 81; corregidas (detalle en `03-implementacion.md`).

Definición de terminado: CP-138 a CP-142, CP-148 y CP-149 con prueba; centavos `int64`; cupón por outbox idempotente, nunca dentro de la transacción de la venta; funciona sin internet; PIN y auditoría según RN-21 y las decisiones 66 y 81; CHANGELOG y `docs/sistema/` en el mismo commit; documento maestro sin editar (propuesta 0197).

Sin verificar: la impresora real (paso [Persona], `06-cierre.md`); en la e2e, ganador y retiro van con respuestas simuladas; la prueba de mutación no se repitió después de sumar las pruebas `SorteoRev`; los arreglos de componentes de la revisión se comprobaron leyendo el código.

La tarea no se tilda en el plan: queda cerrada salvo [Persona].
