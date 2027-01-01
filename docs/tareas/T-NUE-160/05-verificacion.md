# Verificación — T-NUE-160

Hecha por el orquestador el 2027-01-01, sobre el árbol que se commitea (base `c123461e`).

| Control | Resultado | Evidencia |
|---|---|---|
| `make test` | OK: 139 paquetes de Go, 561 archivos y 8.812 pruebas Vitest | `/tmp/pos-suites-1000/20270101-034527-make-test-bmyr1br6.log` |
| `make lint` | OK | `/tmp/pos-suites-1000/20270101-034937-make-lint-g8a_p59h.log` |
| `make test-e2e` (entera) | OK: 1.215 (381 + 157 + 418 + 259) | `/tmp/pos-suites-1000/20270101-035118-make-test-e2e-3h6yrg0p.log` |
| Guardarraíles `--base c123461e` | 573 archivos, 0 errores, 2 avisos (`toFixed` de medidas en `dibujoA4.ts:223-224`, no es plata) | corrida del orquestador |
| Documentación al día | `generar.py --check`: al día | dentro de `make lint` |
| Archivos vedados | maestro, `CLAUDE.md`, `.claude/`, `config/atajos.json`, `go.mod`, `package.json` sin cambios; `config/features.json` suma `oferta_monto_aviso_pb` (plan) | `git diff --stat c123461e` |

Corridas que fallaron antes del verde:
- `make test` (03:41): falló `TestServicio_PollerCobros_IntervaloYDespertar` (`pagos/servicio`, módulo que la tarea no toca). Sola, 10 de 10; la corrida siguiente de `make test` pasó entera. Prueba frágil con la máquina cargada: queda listada para el Dueño.
- `make lint` (03:49): `staticcheck` marcó un campo sin uso en `monto_caja_test.go`; se quitó (solo ese campo de una estructura de prueba, después del `make test` en verde; `make lint` lo volvió a compilar con `go vet`).
- e2e `oferta-monto.spec.ts`, primera corrida: datos de la spec mal (PLU fuera de rango); corregida, 3/3.

Definición de terminado: CP-136, CP-137, CP-144 y CP-145 con prueba por dominio, API y e2e; centavos `int64` y truncado por unidad; devolución con `clave_solicitud`; offline (no usa red); PIN y auditoría sin cambios salvo el tope de la devolución (decisión 76); CHANGELOG y `docs/sistema/` en el mismo commit; documento maestro sin editar (propuesta 0196).

Sin verificar: la prueba de mutación no se repitió después de sumar las 16 pruebas `MontoRev`; el selector de factura en la devolución con dos facturas se comprobó por lectura y por la API, no con una prueba de componente. Pasos [Persona]: ninguno.
