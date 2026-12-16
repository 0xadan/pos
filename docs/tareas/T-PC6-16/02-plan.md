# T-PC6-16 — Plan

## Contrato de la API
- **Sin rutas nuevas ni cambios de contrato.** Lo único visible es el arranque del servicio: si no coincide el entorno, `pos-server` sale con error y deja en el registro `no arranca` con `motivo` (texto abajo). Sin WebSocket.

## Diseño
- Tabla `entorno_arca` de **una sola fila** (`id = 1`): `entorno TEXT NOT NULL CHECK (entorno IN ('homologacion','produccion','falso'))`, `actualizado_en TEXT NOT NULL` (UTC, mismo GLOB que el resto), `STRICT`. No es tabla de registro (es configuración que se fija sola); la migración no toca `comprobante_fiscal` ni `outbox`.
- **Base virgen** = `SELECT count(*) FROM comprobante_fiscal` = 0 **y** ningún `outbox` con `evento IN ('VentaConfirmada','VentaFacturacionPedida','CobroCCFacturacionPedida','CobroRecibidoFacturacionPedida','ComprobanteEmisionPedida') AND estado <> 'PROCESADO'`. `VentaConfirmada` entra entero (con o sin política: lo más simple y conservador), porque el repartidor publica `VentaFacturacionPedida` al procesarlo (abogado del diablo, ronda 1).
- **Regla (dominio, función pura)** `dominio.DecidirEntornoARCA(guardado string, virgen bool, actual string) (registrar bool, err error)`:
  | virgen | guardado | actual | resultado |
  | :--- | :--- | :--- | :--- |
  | sí | cualquiera | cualquiera | arranca; registra `actual` si difiere |
  | no | = actual | — | arranca, sin escribir |
  | no | "" (base vieja) | `produccion` | **no arranca** (`ErrEntornoDesconocidoProduccion`) |
  | no | "" | `homologacion`/`falso` | arranca y registra `actual` |
  | no | ≠ actual | — | **no arranca** (`ErrEntornoDistinto`, con guardado y actual) |
- **Puerto/adaptador:** `fiscal/adaptadores/sqlite/entorno.go`: `VerificarEntornoARCA(ctx, b *db.Base, actual string, ahora time.Time) (Resultado, error)`; lee guardado + virgen y escribe **en una sola transacción de escritura** (`EnTransaccion`), aplicando la regla del dominio.
- **Arranque:** `cmd/server/arca.go` → `verificarEntornoARCA(ctx, base, modoARCA, logger)` llamado en `run()` justo después de `inicializar` (antes del outbox, workers y `Listen`). Error → `registrarNoArranca` con `errInicio{mensaje, causa}`; base cerrada por el `defer` existente. Si registra, `logger.Info("entorno de ARCA fijado", "entorno", actual)`.
- **Mensajes** (rioplatense, en `motivo`):
  - guardado `homologacion`/`falso` (o desconocido) y actual `produccion`: «La base tiene comprobantes de prueba de ARCA (<guardado|de antes de esta versión>) y no se puede usar en producción. Usá una instalación nueva o un backup de antes de toda prueba fiscal (docs/runbooks/produccion-arca.md, paso 1).»
  - guardado `produccion`, actual otro: «La base tiene comprobantes de producción de ARCA y POS_ARCA=<actual>. Arrancá con POS_ARCA=produccion; para probar usá otra carpeta de datos o pos-server homologacion.»
  - guardado `homologacion` ↔ `falso`: «La base tiene comprobantes emitidos con POS_ARCA=<guardado> y ahora es <actual>. Volvé a arrancar con POS_ARCA=<guardado> o usá otra carpeta de datos.»

## Archivos
| Archivo | Qué |
| :--- | :--- |
| `backend/migrations/0048_entorno_arca.sql` | Tabla nueva (número provisorio; lo fija `carril.sh integrar`) |
| `backend/migrations/entorno_arca_test.go` | La migración: CHECK de entorno, una sola fila, no toca comprobantes |
| `backend/internal/fiscal/dominio/entorno.go` (+ `_test.go`) | Regla pura y errores con mensaje |
| `backend/internal/fiscal/adaptadores/sqlite/entorno.go` (+ `_test.go`) | Virgen, lectura/escritura en una transacción |
| `backend/cmd/server/arca.go`, `main.go` | Llamada en el arranque |
| `backend/cmd/server/entorno_arca_test.go` | `run()` de punta a punta |
| `docs/runbooks/produccion-arca.md` | Paso 1 al día: el segundo `SELECT` suma `VentaConfirmada` y `ComprobanteEmisionPedida` (igual que el chequeo automático) |

## Pruebas (tandas)
**Tanda 1 — dominio** (`entorno_test.go`, tabla, cita RF-09/RF-10/RF-11 y T-PC6-16): las 5 filas de la regla con los 3 modos (9 combinaciones virgen × guardado no vacío + vacío); que cada error nombre el guardado, el actual y el paso del runbook; modo desconocido → error.
**Tanda 2 — integración:**
- migración: inserta `homologacion`; rechaza `id = 2`, `entorno = 'otro'` y fecha sin formato; `comprobante_fiscal` y `outbox` sin cambios de esquema.
- sqlite: base vacía registra; base con 1 `comprobante_fiscal` → no virgen; cada uno de los 5 eventos en `PENDIENTE`, `EN_PROCESO` y `ERROR` → no virgen; `PROCESADO` → virgen; otro evento (`TicketImpresionPedida`) pendiente → virgen; virgen con guardado distinto lo reescribe; base vieja + `produccion` → error y **no escribe**; error de mismatch **no escribe**.
- `cmd/server` (`run()`, adaptadores falsos y transporte solo-loopback): A1 base con comprobante sembrado y `entorno_arca=homologacion`, `POS_ARCA=produccion` → `run` devuelve error, stderr contiene `no arranca` y `runbooks/produccion-arca.md`, no escucha; A3 igual con solo un evento `VentaFacturacionPedida` pendiente; A3b igual con solo un `VentaConfirmada` pendiente con política; A4 `produccion` guardado + `POS_ARCA=homologacion` (caso literal del *Acepta*; corta antes de cualquier red) y + `falso` → no arranca; en los que no arrancan, el evento sembrado sigue `PENDIENTE` con `intentos = 0` (no corrió el worker); A2 base nueva con `POS_ARCA=falso` arranca y queda `falso` guardado. (Arrancar de verdad con `produccion` se prueba en la capa sqlite, para no armar clientes reales en `run`.)
- Que las pruebas existentes de `cmd/server` sigan en verde (todas con `falso`).

## Comandos
`go test ./backend/internal/fiscal/... ./backend/migrations/... ./backend/cmd/server/...`, `make test`, `make lint`. e2e: no aplica (modo backend, sin cambio de contrato; las e2e arrancan con `falso` y base nueva).

## ADR y documentación
- ADR nuevo (número reservado al aprobar): «Entorno de ARCA guardado en la base» (regla de virgen, base vieja, coincidencia exacta). Cierra el riesgo abierto del ADR 0049. Dice explícito: una base vieja con comprobantes no tiene salida a producción (hoy no hay ninguna en producción) y una base vieja arrancada en `homologacion` adopta ese modo aunque sus comprobantes fueran de `falso` (inocuo: nunca llega a producción).
- `CLAUDE.md`: una línea en ARCA/WSAA (el arranque compara `POS_ARCA` con el entorno de la base). CHANGELOG.

## Revisores F4
alcance, datos (migración), fiscal, seguridad (`cmd/server`, arranque), pruebas (riesgo alto).

## Fuera de alcance
Columna de entorno por comprobante; instalador (T-PC6-17); pantalla.
