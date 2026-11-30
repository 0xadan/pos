# Implementación — T-PC1-03

## Parte (a): base

| Fecha | Agente | Nota |
| :--- | :--- | :--- |
| 2026-11-29 | qa-pruebas | Pruebas de reloj, db, migrations/esquema y cmd/server, con esqueletos solo de firmas. Rojo: reloj y db fallan ("sin implementar"); migrations y cmd/server no compilan por falta del paquete `migrations`. Validadas contra un prototipo descartable. |
| 2026-11-29 | qa-pruebas | `TestRunNoCreaCarpetas` ajustada para aceptar `pos.db`, `-wal`, `-shm`. |

Firmas fijadas por las pruebas (internas): `db.Abrir(ctx, ruta, fs.FS)`, `Base.Escritor/Lector/Cerrar/EnTransaccion`, `db.Migrar`, errores `ErrPermisos`, `ErrMigracionInvalida`, `ErrMigracionAlterada`, `ErrBaseMasNueva`. `schema_migraciones.nombre` es el nombre del archivo; `Cerrar` no deja `-wal`; `activo` con CHECK (0,1).

Aviso: sumar modernc puede subir `golang.org/x/tools` (dependencia de staticcheck).

### dev-backend, parte (a) — 2026-11-29

Hecho: `reloj` (Sistema, Falso con mutex), `db` (Abrir/Cerrar, PRAGMAs verificados en el escritor y en las 4 lectoras, ruta escapada como URI `file:` con `%XX`, 0600 con `O_EXCL`, `EnTransaccion`, `Fecha`/`LeerFecha`, `Migrar`), `migrations/embed.go` y `0001_inicial.sql` completa, apertura de la base en `cmd/server` antes de escuchar y cierre después del servidor, `CGO_ENABLED=0 go build ./...` en `make lint`. Sin outbox, auditoría ni worker (parte b).

Dependencias: `modernc.org/sqlite v1.63.0` (directa) y `modernc.org/libc v1.80.1` (indirecta, la que pide sqlite v1.63.0). Las exige libc v1.80.1 (MVS): `golang.org/x/tools` v0.51.0 → v0.52.0, `golang.org/x/mod` v0.41.0 → v0.42.0, `golang.org/x/sync` v0.23.0 → v0.24.0; nuevas `golang.org/x/sys v0.49.0`, `modernc.org/mathutil v1.7.1`, `modernc.org/memory v1.12.1`, `github.com/dustin/go-humanize v1.1.0`, `github.com/google/uuid v1.6.0`, `github.com/mattn/go-isatty v0.0.24`, `github.com/ncruces/go-strftime v1.1.0`, `github.com/remyoudompheng/bigfft` (pseudo-versión). staticcheck sigue en v0.8.2 y `make lint` pasa.

Desvíos y precisiones:
- `Migrar` no recibe `Reloj` (firma fijada por las pruebas): `aplicada_en` usa `reloj.Sistema{}`. La fila "Caja PC" usa `strftime('%Y-%m-%dT%H:%M:%fZ','now')` (UTC, mismo formato).
- `prepararArchivo` también exige 0600 en `-wal` y `-shm` si ya existen (el plan pedía solo `pos.db`), y rechaza que la base no sea un archivo común (enlace simbólico).
- `log_auditoria.entidad` y `detalle_json` quedaron `NOT NULL` (`detalle_json` con `DEFAULT '{}'`); `intentos` e `intentos_fallidos` con `CHECK (>= 0)`.
- `schema_migraciones` también es STRICT.
- Si `schema_migraciones` tiene huecos de versión se trata como `ErrMigracionAlterada`.
- Las ids son `INTEGER PRIMARY KEY` sin `AUTOINCREMENT`: en las tablas de registro no hay borrado, así que no se reusan.

Pruebas: `make test` y `go test -race` en verde (reloj 4, db 27 + 31 subpruebas, migrations 9 + 41, cmd/server 7 + 9). `make lint` en verde. A mano: arranque crea `pos.db` `-rw-------` y `sqlite3 pos.db "DELETE FROM log_auditoria"` responde "log_auditoria es de solo agregado". No se tocó ninguna prueba.
