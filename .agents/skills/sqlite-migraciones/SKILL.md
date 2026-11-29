---
name: sqlite-migraciones
description: Cómo usar SQLite en el POS — modernc.org/sqlite sin CGO, WAL y PRAGMAs, una conexión de escritura y un pool de lectura, migraciones SQL numeradas embebidas con runner propio y checksum, tablas de solo agregado protegidas con triggers, índices únicos parciales, fechas UTC y pruebas con archivos temporales. Usala al crear tablas, migraciones, repositorios o transacciones.
---

# SQLite y migraciones

Fuentes: `CLAUDE.md` (Stack, Convenciones), documento maestro 7.2, 10.1, RNF-14, T-PC1-03.

## Conexiones

```go
import _ "modernc.org/sqlite" // driver "sqlite"

const pragmas = "_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)" +
	"&_pragma=synchronous(FULL)&_pragma=busy_timeout(5000)"

escritura, _ := sql.Open("sqlite", "file:"+ruta+"?"+pragmas+"&_txlock=immediate")
escritura.SetMaxOpenConns(1) // UNA conexión de escritura

lectura, _ := sql.Open("sqlite", "file:"+ruta+"?"+pragmas+"&mode=ro")
lectura.SetMaxOpenConns(4)
```
- Verificá al arrancar que los PRAGMA quedaron aplicados (`PRAGMA journal_mode;` → `wal`) y hacé fallar el arranque si no.
- `_txlock=immediate`: la transacción de escritura toma el lock al empezar (evita `SQLITE_BUSY` al promover).
- Transacciones cortas. **Nunca** red, impresora ni ARCA dentro de una transacción.
- Repositorios reciben un `Tx`/`Ejecutor` para poder componer en la misma transacción (venta + pagos + intento + outbox).

## Migraciones

- Archivos `backend/migrations/0001_inicial.sql`, `0002_…` (4 dígitos, minúsculas, `_`).
- Embebidas: un `embed.go` **dentro** de `backend/migrations/` (embed no sube directorios):
  ```go
  package migrations
  import "embed"
  //go:embed *.sql
  var Archivos embed.FS
  ```
- Runner propio al arrancar: tabla `schema_migraciones(version INTEGER PRIMARY KEY, nombre TEXT, checksum TEXT, aplicada_en TEXT)`. Cada migración en su transacción. Si el checksum de una aplicada cambió → **error y no arranca** (detecta migraciones editadas).
- Solo hacia adelante. La vuelta atrás de una actualización restaura el backup previo (RF-74).
- Antes de migrar en producción, el comando de actualización hace backup (T-PC1-26).

## Diseño de tablas

- Nombres iguales a 7.2 en minúsculas (`item_venta`, `intento_cobro`, `log_auditoria`).
- Sugerido: tablas `STRICT` (SQLite ≥ 3.37) para que un `TEXT` no entre en una columna `INTEGER`.
- Importes `INTEGER NOT NULL`; booleanos `INTEGER NOT NULL CHECK (x IN (0,1))`.
- Maestros: `created_at`, `updated_at`, `deleted_at` (borrado lógico, para sincronizar el snapshot de la PWA).
- Registros (venta, ítems, pagos, intentos, devoluciones, comprobantes, movimientos, historial, outbox, auditoría): `created_at`; cambian de estado, **nunca se borran**.

### Solo agregado, en la base

```sql
CREATE TRIGGER log_auditoria_sin_delete BEFORE DELETE ON log_auditoria
BEGIN SELECT RAISE(ABORT, 'log_auditoria es de solo agregado'); END;
CREATE TRIGGER log_auditoria_sin_update BEFORE UPDATE ON log_auditoria
BEGIN SELECT RAISE(ABORT, 'log_auditoria es de solo agregado'); END;
```
- `DELETE` bloqueado en todas las tablas de registro; `UPDATE` bloqueado también en `log_auditoria` e `historial_precio`.
- La prueba de T-PC1-03 intenta borrar/modificar y espera el error.

### Unicidad (7.2, notas del modelo)

```sql
CREATE UNIQUE INDEX pago_id_externo ON pago(id_externo) WHERE id_externo IS NOT NULL;
CREATE UNIQUE INDEX pago_cupon_manual ON pago(cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL;
CREATE UNIQUE INDEX producto_referencia_activo ON producto(referencia) WHERE activo = 1 AND deleted_at IS NULL;
CREATE UNIQUE INDEX producto_generico_activo ON producto(codigo_generico) WHERE codigo_generico IS NOT NULL AND activo = 1 AND deleted_at IS NULL;
CREATE UNIQUE INDEX producto_plu_activo ON producto(plu) WHERE plu IS NOT NULL AND activo = 1 AND deleted_at IS NULL;
```
`intento_cobro.idempotency_key` y `external_reference` `UNIQUE`; `codigo_barra.codigo` `PRIMARY KEY`.

## Estados con control de concurrencia

```sql
UPDATE venta SET estado = 'Confirmada' WHERE id = ? AND estado = 'EnCurso';
```
Filas afectadas ≠ 1 → error de dominio (otro proceso cambió el estado).

## Fechas

UTC, un solo formato para toda la base (propuesta: `TEXT` RFC 3339 con `Z`, ej. `2026-11-27T12:00:00.000Z`, ordenable). Decidirlo en T-PC1-03 con ADR. La hora viene del puerto `Reloj` (falso en pruebas).

## Pruebas

- Archivo temporal (`filepath.Join(t.TempDir(), "pos.db")`), no `:memory:` cuando se prueba WAL, reinicio o dos conexiones.
- Prueba de "reinicio a mitad": cerrar las conexiones sin terminar el proceso del worker y reabrir.
