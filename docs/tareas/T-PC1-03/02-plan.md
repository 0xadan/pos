# Plan — T-PC1-03 Base de datos, outbox y auditoría

Estado: **aprobado por el Dueño** (2026-11-29), en dos partes

## Resumen
El POS pasa a tener su base local (`pos.db`): crea las tablas al arrancar y no arranca si cambió una migración aplicada. Queda la cola de tareas pendientes (outbox) y el registro de auditoría, que no se puede borrar ni modificar. Sin pantallas ni rutas nuevas.

## Archivos
- `backend/go.mod`, `go.sum`: `modernc.org/sqlite v1.63.0`, `modernc.org/libc v1.80.1` explícita.
- `backend/migrations/embed.go` (`var Archivos embed.FS`) y `0001_inicial.sql`.
- `backend/internal/shared/reloj/reloj.go`: puerto `Reloj` (UTC), `Sistema` y `Falso` (con `Avanzar`).
- `backend/internal/shared/db/`: `base.go` (`Abrir`, `Cerrar`), `transaccion.go` (`Ejecutor`, `EnTransaccion`), `fecha.go` (`Fecha`, `LeerFecha`), `migrar.go` (`Migrar(ctx, escritor, fs.FS)`).
- `backend/internal/shared/outbox/`: `outbox.go` (`Evento`, `Publicar`, `Reintentar`), `worker.go`.
- `backend/internal/shared/auditoria/auditoria.go`.
- `backend/internal/shared/registro/registro.go`: `EsSensible`, `RedactarJSON`, `RedactarTexto`.
- `backend/cmd/server/main.go` y `main_test.go`.
- Docs: ADR `0005-base-outbox-auditoria.md` e índice, `CLAUDE.md` (versiones), skills `sqlite-migraciones` y `outbox-idempotente` + regenerar, `Makefile` (build sin CGO en lint), `CHANGELOG.md`.

## Conexiones
- `<POS_DIR_DATOS>/pos.db`, creada con 0600; si existe con permisos más abiertos, no arranca.
- Escritor (1): `file:` con ruta escapada, `journal_mode(WAL)`, `foreign_keys(ON)`, `synchronous(FULL)`, `busy_timeout(5000)`, `recursive_triggers(ON)`, `_txlock=immediate`. Se abre primero y migra.
- Lector (4): `mode=ro`, `foreign_keys`, `busy_timeout`, `query_only`.
- `Abrir` verifica los PRAGMAs por conexión.

## Migraciones
Nombres `NNNN_nombre.sql` desde 0001 sin huecos. `schema_migraciones(version, nombre, checksum sha256, aplicada_en)`. No arranca si una aplicada cambió o la base es más nueva. Una transacción por migración.

## 0001_inicial.sql (tablas STRICT)
- `usuario` (solo esquema): id, nombre, rol CHECK(DUENO,CAJERO), pin_hash NULL, intentos_fallidos, bloqueado_hasta, activo, created_at, updated_at, deleted_at.
- `dispositivo`: id, nombre, tipo CHECK(CAJA,VISOR,PWA), token_hash (único parcial), ultimo_uso, activo, created_at, updated_at, deleted_at. Inserta `CAJA` "Caja PC".
- `outbox`: id, evento, payload_json (json_valid), estado CHECK(PENDIENTE,EN_PROCESO,PROCESADO,ERROR), intentos, proximo_intento, ultimo_error, procesado_en, created_at; CHECK PROCESADO ⇔ procesado_en. Índice parcial de pendientes. Triggers: sin DELETE; id/evento/payload/created_at inmutables; PROCESADO no cambia.
- `log_auditoria`: id, usuario_id NOT NULL FK, autorizado_por FK, dispositivo_id NOT NULL FK, accion, entidad, entidad_id, detalle_json (json_valid), fecha_hora, created_at. Triggers: sin UPDATE ni DELETE.
- Fechas TEXT `2006-01-02T15:04:05.000Z`.

## Outbox
```go
type Evento struct { ID int64; Tipo string; Payload json.RawMessage; Intento int }
type Resultado struct {
    Aplicar  func(ctx context.Context, tx db.Ejecutor) error // misma tx que el cierre
    SeguirEn time.Duration                                   // >0: sigue PENDIENTE sin ser error
}
type Manejador interface { Manejar(ctx context.Context, ev Evento) (Resultado, error) } // fuera de tx
type Preparador interface { Preparar(ctx context.Context, tx db.Ejecutor, ev Evento) error } // opcional, tx de toma
type Politica struct { MaxIntentos int } // 0 = por defecto (10); SinTope (-1) para facturación
```
- `Publicar(ctx, tx, evento, payload)` en la transacción de quien llama; rechaza claves sensibles en el payload.
- `ProcesarUno`: Tx1 toma (EN_PROCESO, intentos+1) solo tipos registrados + `Preparar`; `Manejar` fuera de tx; Tx2 `Aplicar` + PROCESADO, o reprograma, o ERROR al tope. Si `Aplicar` falla: rollback y Tx3 registra la falla.
- Espera `min(2s × 2^(n-1), 10 min)`.
- `ultimo_error` redactado y recortado a 1000 bytes.
- `RecuperarHuerfanos` al arrancar (EN_PROCESO → PENDIENTE) y aviso de pendientes sin manejador.
- `Correr` con tick de 1 s y `Despertar()`.
- `Reintentar(id)`: ERROR → PENDIENTE, intentos 0. Sin ruta HTTP ni pantalla en esta tarea.
- Cambios de estado con `WHERE id=? AND estado=?` (1 fila).

## Auditoría
`Entrada{UsuarioID, AutorizadoPor*, DispositivoID, Accion, Entidad, EntidadID*, Detalle}`; `NuevoServicio(reloj, base, acciones...)`; `Registrar(ctx, tx, e)` y `RegistrarSolo(ctx, e)`. Rechaza acciones fuera del catálogo (en producción vacío por ahora). Redacta claves sensibles. Sin métodos de modificar ni borrar.

## Arranque
config → logger → carpeta → flags → `db.Abrir` (migra) → `RecuperarHuerfanos` → worker → escuchar. Apagado: servidor → worker → base.

## Plan de pruebas
Integración con `pos.db` temporal y `reloj.Falso`, sin `sleep`. Cada prueba cita RF/RNF/sección (no hay CP ni Gherkin @PC-1).

| Archivo | Verifica | Cita |
| :--- | :--- | :--- |
| `reloj/reloj_test.go` | UTC; `Avanzar` | RNF-15 |
| `db/fecha_test.go` | formato fijo con ms truncados; orden de texto = temporal; rechaza mal formadas; ida y vuelta | RNF-15 |
| `db/base_test.go` | PRAGMAs en escritor y en las 4 conexiones lectoras; lector no escribe; 1 escritor; `_txlock`; ruta con espacio `? # %`; 0600 en db, `-wal` y `-shm`; rechaza 0644; tablas STRICT | 10.1, RNF-14 |
| `db/transaccion_test.go` | commit; rollback por error y por pánico | 10.1 |
| `db/migrar_test.go` | orden y una sola vez; rollback si falla; checksum cambiado; base más nueva; nombres inválidos; ignora no `.sql`; integridad de las embebidas | 10.1 |
| `migrations/esquema_test.go` | columnas 7.2; "Caja PC"; CHECKs y FKs; UPDATE, DELETE e `INSERT OR REPLACE` bloqueados en auditoría; outbox sin DELETE, campos inmutables, PROCESADO final | 7.2, RN-21, RF-46 |
| `registro/registro_test.go` (amplía) | `EsSensible`; `RedactarJSON` anidado; `RedactarTexto` | secretos |
| `outbox/outbox_test.go` | atomicidad dato+evento; rechaza claves sensibles anidadas; éxito; FIFO y solo vencidos; solo tipos registrados; `Manejar` fuera de tx; esperas 2…512, 600 s; tope 10, por tipo y sin tope; `SeguirEn`; fallo de `Aplicar` y `Preparar`; error redactado y recortado; cambio de estado concurrente; `Reintentar`; huérfanos y aviso | RNF-08, CU-02 |
| `outbox/reinicio_test.go` | **criterio Acepta**: corte a mitad (cierre de base y ctx cancelado): entregas ≥2, efecto una sola vez, PROCESADO | RNF-08 |
| `outbox/worker_test.go` | `Despertar`; tick inyectado; termina al cancelar | RNF-08 |
| `auditoria/auditoria_test.go` | en la tx de quien llama; acción fuera de catálogo; redacción; nulos; sin métodos de modificar o borrar | RN-21, RF-46 |
| `cmd/server/main_test.go` (amplía) | crea y migra `pos.db`; no arranca con checksum alterado o permisos abiertos; recupera huérfanos; apagado ordenado | 10.1 |
| control de dependencias | libc = v1.80.1; `make lint` compila con `CGO_ENABLED=0` | stack |

## Precisiones surgidas del plan de pruebas
- `SeguirEn` no cuenta para el tope (se descuenta el intento).
- Si falla `Preparar`, cuenta como falla con espera (en tx aparte).
- `Reintentar` fuera de ERROR devuelve error.
- El worker recibe el canal de tick inyectable.
- Sin azar en la espera (corregir la skill `outbox-idempotente`).
- Redactar antes de recortar, sin cortar caracteres; `Publicar` revisa claves anidadas.
- Fechas con ms truncados; aviso de pendientes sin manejador en nivel Warn.

## Verificación
`make test`, `make lint` (`test-e2e` no aplica). A mano: `make dev` crea `.dev-data/pos.db` `-rw-------`; editar `0001` y volver a arrancar falla; `sqlite3 .dev-data/pos.db "DELETE FROM log_auditoria"` (con una fila) responde "es de solo agregado".

## División en dos partes (pedida según recomendación)
Mismo ID de tarea, dos tramos con su commit; se tilda en el plan recién al cerrar (b).
- **(a) Base:** dependencias, `reloj`, `db` (conexiones, transacciones, fechas, migraciones), `0001_inicial.sql` completa (con sus triggers y pruebas de esquema), arranque de `cmd/server`, build sin CGO, versiones en `CLAUDE.md`, ADR 0005 (parte base), skill `sqlite-migraciones`.
- **(b) Cola y auditoría:** `outbox`, `auditoria`, redacción en `registro`, recuperación y worker en `cmd/server`, resto del ADR 0005, skill `outbox-idempotente`. El criterio *Acepta* del plan se cumple acá.

La migración va entera en (a) para no editar una ya aplicada.

## Revisores previstos
revisor-alcance, revisor-datos, revisor-seguridad, revisor-pagos, verificador.

## Fuera de alcance
Dueño, PIN, cifrado, Host/Origin (T-PC1-04); acciones de RN-21; VentaConfirmada (T-PC1-16); impresión (T-PC1-17); sesión y WebSocket (T-PC1-08); backup (T-PC1-25/26); pantalla/ruta para reintentar, tablero y avisos; colas por CUIT+PV.

## Riesgos
libc debe coincidir exacto (si no, parar); `RedactarTexto` es heurística; no hacer trabajo externo dentro de `Aplicar`; tarea grande: si no entra, partir en (a) base y esquema y (b) outbox y auditoría.
