---
name: sqlite-migraciones
description: Cómo usar SQLite en el POS — modernc.org/sqlite sin CGO, WAL y PRAGMAs verificados por conexión, una conexión de escritura y cuatro de lectura, migraciones NNNN_nombre.sql embebidas con runner propio y checksum, tablas de solo agregado protegidas con triggers, fechas UTC con formato fijo y pruebas con archivos temporales. Usala al crear tablas, migraciones, repositorios o transacciones.
---

# SQLite y migraciones

Fuentes: `CLAUDE.md` (Stack, Convenciones), `.claude/rules/base-de-datos.md`, documento maestro 7.2, 10.1, RNF-14, RNF-15, T-PC1-03, `docs/decisiones/0005-base-outbox-auditoria.md`.

## Conexiones

Las abre `db.Abrir(ctx, ruta, migrations.Archivos)` en `backend/internal/shared/db/base.go`. No se arman DSN a mano en otro lado.

```go
import _ "modernc.org/sqlite" // driver "sqlite"

// Pragmas comunes a las dos: foreign_keys(ON) y busy_timeout(5000).
// Escritor: journal_mode(WAL), synchronous(FULL), recursive_triggers(ON), _txlock=immediate.
// Lector:   mode=ro, query_only(1).
dsnEscritor = "_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)" +
	"&_pragma=synchronous(FULL)&_pragma=recursive_triggers(ON)&_txlock=immediate"
dsnLector   = "mode=ro&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)&_pragma=query_only(1)"

// La ruta NUNCA se concatena cruda: se escapa como URI (uriArchivo),
// para que espacios, ?, # y % no se lean como parámetros del DSN.
escritor, _ := sql.Open("sqlite", uriArchivo(ruta)+"?"+dsnEscritor)
escritor.SetMaxOpenConns(1) // UNA conexión de escritura

lector, _ := sql.Open("sqlite", uriArchivo(ruta)+"?"+dsnLector)
lector.SetMaxOpenConns(4)   // CUATRO lectoras
```
- `Abrir` verifica los PRAGMA **en cada conexión** (la escritora y las cuatro lectoras): `journal_mode` tiene que dar `wal`, y los demás valores tienen que quedar como se pidieron. Si alguno falla, el arranque falla. No alcanza con verificar una sola conexión.
- `recursive_triggers(ON)` es obligatorio en el escritor: sin él, `INSERT OR REPLACE` no dispara los triggers de `DELETE` (ver «Solo agregado»).
- `_txlock=immediate`: la transacción de escritura toma el lock al empezar (evita `SQLITE_BUSY` al promover).
- Archivos: `pos.db` se crea con `0600` (`O_EXCL`). Si `pos.db`, `-wal` o `-shm` existen con permisos más abiertos, o la base no es un archivo común (enlace simbólico), **no se arranca**. También se verifican el dueño de esos archivos y, antes de abrir la base, el dueño y los permisos de las carpetas de datos y de secretos (ADR 0006).
- Transacciones cortas. **Nunca** red, impresora ni ARCA dentro de una transacción.
- Repositorios reciben un `db.Ejecutor` (lo cumplen `*sql.DB`, `*sql.Tx`) para componer en la misma transacción (venta + pagos + intento + outbox). Las transacciones se abren con `base.EnTransaccion(ctx, func(tx db.Ejecutor) error {...})`: commit si devuelve nil, rollback si devuelve error o hay pánico.

## Migraciones

- Archivos `backend/migrations/NNNN_nombre.sql`: 4 dígitos desde `0001`, sin huecos ni repetidas; el nombre solo tiene minúsculas, dígitos y `_` (sin `_` al final). Otro nombre → `ErrMigracionInvalida`.
- Embebidas con un `embed.go` **dentro** de `backend/migrations/` (embed no sube directorios):
  ```go
  package migrations
  import "embed"
  //go:embed *.sql
  var Archivos embed.FS
  ```
- Runner propio: `db.Migrar(ctx, escritor, migrations.Archivos)`, al arrancar, antes de escuchar. Tabla `schema_migraciones(version INTEGER PRIMARY KEY, nombre TEXT, checksum TEXT, aplicada_en TEXT)` (STRICT, `aplicada_en` con el formato de fecha de la base). `checksum` es el sha256 del contenido.
- Antes de aplicar nada, el runner valida:
  - cada migración aplicada tiene el mismo `nombre` y `checksum` → si no, `ErrMigracionAlterada` y no arranca (detecta migraciones editadas);
  - la base no tiene versiones que el programa no conoce → `ErrBaseMasNueva`;
  - `schema_migraciones` no tiene huecos de versión → `ErrMigracionAlterada`.
- Cada migración pendiente va en su propia transacción, junto con su fila en `schema_migraciones`.
- **Nunca editar una migración aplicada.** Un cambio es una migración nueva.
- Solo hacia adelante. La vuelta atrás de una actualización restaura el backup previo (RF-74).
- Antes de migrar en producción, el comando de actualización hace backup (T-PC1-26).
- **Limitación (ADR 0005):** `foreign_keys` no se puede apagar dentro de una transacción. Una migración que reconstruya una tabla padre (crear la nueva, copiar, borrar la vieja y renombrar) falla con FK si quedan hijas apuntando a la vieja. Se rehacen juntas: crear madre e hija nuevas, copiar, borrar primero la hija y después la madre, renombrar y volver a crear índices y triggers (ejemplo: 0074).

## Diseño de tablas

- Nombres iguales a 7.2 en minúsculas (`item_venta`, `intento_cobro`, `log_auditoria`).
- **Todas las tablas son `STRICT`** (SQLite ≥ 3.37): un `TEXT` no entra en una columna `INTEGER`.
- Importes `INTEGER NOT NULL` (centavos, ver `dinero-centavos`); booleanos `INTEGER NOT NULL CHECK (x IN (0,1))`.
- Fechas `TEXT NOT NULL` con `CHECK GLOB` del formato fijo (ver «Fechas»). Si la columna admite NULL, el CHECK deja pasar el NULL.
- Maestros: `created_at`, `updated_at`, `deleted_at` (borrado lógico, para sincronizar el snapshot de la PWA).
- Registros (venta, ítems, pagos, intentos, devoluciones, `devolucion_nc`, comprobantes, movimientos, historial, outbox, auditoría): `created_at`; cambian de estado, **nunca se borran**.
- `id INTEGER PRIMARY KEY CHECK (id > 0)` sin `AUTOINCREMENT`: en las tablas de registro no hay borrado, así que no se reusan ids. Va con `AUTOINCREMENT` solo si las filas se borran y el id no se puede reusar (0061, 0063).

### Solo agregado, en la base

Las tablas de registro se protegen en la base, no solo en el código:

```sql
CREATE TRIGGER log_auditoria_sin_delete BEFORE DELETE ON log_auditoria
BEGIN SELECT RAISE(ABORT, 'log_auditoria es de solo agregado'); END;
CREATE TRIGGER log_auditoria_sin_update BEFORE UPDATE ON log_auditoria
BEGIN SELECT RAISE(ABORT, 'log_auditoria es de solo agregado'); END;
-- Reemplazo: INSERT OR REPLACE sobre un id existente borra la fila; el trigger lo frena antes.
CREATE TRIGGER log_auditoria_sin_reemplazo BEFORE INSERT ON log_auditoria
WHEN EXISTS (SELECT 1 FROM log_auditoria WHERE id = NEW.id)
BEGIN SELECT RAISE(ABORT, 'log_auditoria es de solo agregado'); END;
```
- `DELETE` bloqueado en todas las tablas de registro.
- `UPDATE` bloqueado en `log_auditoria`, `historial_precio` y los demás registros que no cambian (`*_sin_update`: `devolucion`, `movimiento_caja`, `compra`, `movimiento_stock`, `control_lote`…). Donde cambia el estado (`venta`, `pago`, `intento_cobro`, `comprobante_fiscal`, `movimiento_cc`, `caja_turno`), `*_inmutable` fija las demás columnas. En `outbox` está permitido solo para el estado y los contadores, con `id`, `evento`, `payload_json` y `created_at` inmutables, y un evento `PROCESADO` no cambia más (`outbox_inmutable`, `outbox_procesado_final`).
- `*_sin_reemplazo` (`BEFORE INSERT ... WHEN EXISTS`) en cada tabla de registro. Va junto con `recursive_triggers(ON)`: el trigger de reemplazo cubre el caso aunque el PRAGMA falte, y el PRAGMA hace que los triggers de `DELETE` disparen también cuando el `REPLACE` borra.
- `INSERT OR IGNORE` sobre un `id` existente **da error** en las tablas de registro (no se descarta en silencio). El código usa `INSERT` simple.
- Las pruebas (`migrations/esquema_test.go`, `reemplazo_test.go`) intentan `DELETE`, `UPDATE`, `INSERT OR REPLACE` e `INSERT OR IGNORE` desde una conexión aparte y esperan el error.

### Unicidad (7.2, notas del modelo)

```sql
CREATE UNIQUE INDEX pago_id_externo ON pago(id_externo) WHERE id_externo IS NOT NULL;
-- Cupón manual: el índice no es único; lo controla el trigger pago_sin_reemplazo, sin contar cobros de cuenta anulados (0119, ADR 0126).
CREATE INDEX pago_cupon_manual ON pago(cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL;
CREATE UNIQUE INDEX producto_referencia_activo ON producto(referencia) WHERE referencia IS NOT NULL AND activo = 1;
CREATE UNIQUE INDEX producto_generico_activo ON producto(codigo_generico) WHERE codigo_generico IS NOT NULL AND activo = 1;
CREATE UNIQUE INDEX producto_plu_activo ON producto(plu) WHERE plu IS NOT NULL AND activo = 1;
```
`intento_cobro.idempotency_key` y `external_reference` `UNIQUE`; `codigo_barra.codigo` `PRIMARY KEY`.

## Estados con control de concurrencia

```sql
UPDATE venta SET estado = 'Confirmada' WHERE id = ? AND estado = 'EnCurso';
```
Filas afectadas ≠ 1 → error de dominio (otro proceso cambió el estado).

## Fechas

Decidido en ADR 0005. Un solo formato para toda la base:
- `TEXT` en UTC, `2006-01-02T15:04:05.000Z` (ejemplo `2026-11-27T12:00:00.000Z`), milisegundos truncados. El orden de texto coincide con el orden temporal.
- Se escribe con `db.Fecha(t)` y se lee con `db.LeerFecha(s)`, que rechaza cualquier otro formato.
- La hora viene del puerto `Reloj` (`reloj.Sistema` en producción, `reloj.Falso` en pruebas). Se muestra y se informa a ARCA en America/Argentina/Buenos_Aires (CLAUDE.md, Convenciones).
- Excepción documentada: las filas que carga una migración («Caja PC», los rubros iniciales, los modelos de cartel…) usan `strftime('%Y-%m-%dT%H:%M:%fZ','now')` en la migración (mismo formato, no pasa por `Reloj`).

## Pruebas

- La base se abre con `dbtest.Abrir(t.Context(), ruta)`, que copia una ya migrada; `db.Abrir` queda para probar las migraciones y el primer arranque (`.claude/rules/pruebas.md`).
- Archivo temporal (`filepath.Join(t.TempDir(), "pos.db")`), no `:memory:` cuando se prueba WAL, reinicio o dos conexiones.
- Reloj `reloj.Falso` con `Avanzar`; sin `sleep`.
- Prueba de "reinicio a mitad": cerrar las conexiones sin terminar el proceso del worker y reabrir.
- Cada prueba de esquema cita su requisito (`// RNF-14`, `// 7.2`, `// RN-21`), no solo el nombre de la tabla.
