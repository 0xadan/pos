# T-PC6-16 — Implementación

## Tanda 1 — dominio
- Rojo: `fiscal/dominio/entorno_test.go` (24 combinaciones virgen × guardado × actual, modo desconocido, 7 mensajes) falló por símbolos indefinidos.
- Verde: `fiscal/dominio/entorno.go` — `DecidirEntornoARCA`, `ErrEntornoARCA` (raíz), `ErrEntornoDesconocidoProduccion`, `*ErrEntornoDistinto`, `MensajeEntornoARCA`, constantes `Entorno*`.

## Tanda 2 — integración
- Rojo: `migrations/entorno_arca_test.go` (falta la migración), `fiscal/adaptadores/sqlite/entorno_test.go` (símbolos), `cmd/server/entorno_arca_test.go` (no existe la tabla al sembrar).
- Verde:
  - `migrations/0048_entorno_arca.sql`: tabla de una fila, STRICT, CHECK de entorno y fecha.
  - `fiscal/adaptadores/sqlite/entorno.go`: `VerificarEntornoARCA` en una `EnTransaccion` (lee, calcula virgen con `comprobante_fiscal` + 5 eventos no procesados, decide, upsert).
  - `cmd/server/arca.go` `verificarEntornoARCA` + llamada en `run()` después de `defer cerrarBase()` y antes del outbox → `errInicio` con el mensaje del dominio.
- Pruebas de la tarea: 78 subpruebas en verde (`-run Entorno|0046`).

## Desvíos
- Eventos como literales en el SQL (importar `pos/servicio` desde el adaptador fiscal crearía un ciclo); la prueba sqlite cubre los 5 nombres.
- `migrations/esquema_test.go`: se sumó `entorno_arca` a la lista de tablas STRICT (inevitable con una tabla nueva).
- `docs/runbooks/produccion-arca.md` paso 1: freno automático, límite del freno y segundo `SELECT` con `VentaConfirmada` y `ComprobanteEmisionPedida`.

## Cierre de F3
- `make test`: Go 99 paquetes ok, Vitest 122 archivos / 3669 pruebas, kit 71 pruebas OK. `make lint`: limpio.
