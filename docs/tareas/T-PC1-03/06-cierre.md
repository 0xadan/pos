# Cierre — T-PC1-03, parte (a) base

## Qué se hizo
- Dependencias: `modernc.org/sqlite` v1.63.0 y `modernc.org/libc` v1.80.1 (fijada), con las subidas indirectas de `golang.org/x/{tools,mod,sync}`.
- `shared/reloj`: puerto `Reloj` en UTC, con `Sistema` y `Falso`.
- `shared/db`: `Abrir`/`Cerrar` con WAL, un escritor y cuatro lectores; PRAGMA verificados en cada conexión; ruta escapada; `pos.db` con `0600`; rechaza permisos abiertos y archivos que no son comunes; `EnTransaccion`; `Fecha`/`LeerFecha` (formato fijo, UTC, ms); `Migrar` con checksum sha256, `ErrMigracionAlterada`, `ErrBaseMasNueva` y una transacción por migración.
- `migrations/0001_inicial.sql` completa (tablas STRICT): `usuario` (solo esquema), `dispositivo` con la fila «Caja PC», `outbox` y `log_auditoria` con triggers de solo agregado, `*_sin_reemplazo` y CHECK de fechas.
- `cmd/server`: abre y migra la base antes de escuchar, y la cierra después del servidor. Sigue en `127.0.0.1`.
- `make lint` compila con `CGO_ENABLED=0`.
- Docs: ADR 0005 (parte base, con las decisiones del outbox pendientes para (b)) e índice, versiones en `CLAUDE.md` (regenerado), skill `sqlite-migraciones` corregida (DSN escapado, pragmas por conexión, `recursive_triggers`, triggers de reemplazo, fechas decididas, limitación de FK), entrada en CHANGELOG.

Verificación (de `05-verificacion.md`): `make test` 83 pruebas y 414 subpruebas en verde; `go test -race ./...` en verde; `make lint` en verde; `guardarrailes.py --base 8fd825f` sin errores ni avisos. Prueba a mano: `pos.db` queda `-rw-------`, la fila «Caja PC» existe, y `DELETE` sobre `log_auditoria` responde "es de solo agregado".

## Qué quedó fuera
- Parte (b), con el mismo ID: `shared/outbox` (`Publicar`, `ProcesarUno`, worker, `Reintentar`, recuperación de huérfanos), `shared/auditoria`, redacción en `shared/registro`, el worker en `cmd/server`, la skill `outbox-idempotente` y la parte de outbox y auditoría del ADR 0005 (las decisiones ya están tomadas). El criterio *Acepta* (corte a mitad y entrega al menos dos veces con efecto una sola vez) se cumple en (b).
- Dueño, PIN, cifrado y Host/Origin: T-PC1-04.
- Verificar dueño del archivo y permisos de la carpeta de datos: T-PC1-04 o la instalación (lo marcó la revisión).
- La tarea no se tilda en el plan: se tilda al cerrar (b).

## Entrada de CHANGELOG
```markdown
- T-PC1-03 (primera parte): el programa ya guarda los datos en una base propia (`pos.db`) dentro de la carpeta de datos. La crea sola al arrancar, con permisos solo para tu usuario, y registra esta PC como «Caja PC». Si la base o sus archivos tienen permisos abiertos, el programa no arranca. Todavía no hay pantallas ni ventas que la usen: la cola de tareas pendientes y el registro de auditoría llegan en la segunda parte de esta tarea.
```

## Mensaje de commit propuesto
```text
T-PC1-03: base SQLite, migraciones y reloj (parte a)

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Para el Dueño
- Se agregó una validación que no estaba en el plan: el programa tampoco arranca si `pos.db-wal` o `pos.db-shm` tienen permisos abiertos, ni si la base es un enlace simbólico. Es más estricto que el plan. Lo marcó revisor-alcance (MENOR) y pidió que lo sepas: si preferís el comportamiento del plan, se cambia antes de cerrar (b).
- Las dependencias nuevas suben `golang.org/x/tools` (la usa staticcheck). staticcheck sigue en v0.8.2 y el lint pasa.
- Esta parte no tiene pasos [Persona]. La prueba a mano de la parte (a) la hizo el agente, no el Dueño.

## Pasos [Persona]
- (ninguno en la parte (a))

## Aprobación
- Dueño aprobó: sí (2026-11-29) · Commit: parte (a)
