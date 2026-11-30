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

---

# Cierre — T-PC1-03, parte (b) cola y auditoría (cierra la tarea)

## Qué se hizo
- `shared/outbox`: `Publicar` (método de `*Outbox`, en la transacción de quien llama, rechaza payloads con claves sensibles), `ProcesarUno` (toma en una transacción, `Manejar` fuera de toda transacción, cierre con `Aplicar` y el cambio de estado), `RecuperarHuerfanos` al arrancar, `Reintentar` (solo desde `ERROR`), `Espera` (`min(2 s × 2^(n-1), 10 min)`), tope por defecto 10, por tipo, o `SinTope`, y `SeguirEn` con piso de 2 s.
- Worker (`Correr`/`Despertar`) con tick de 1 s, una pasada al arrancar y terminación con el contexto.
- Recuperación de fallas: un pánico en `Manejar`, `Preparar` o `Aplicar` cuenta como falla con espera; si el cierre o la anotación de la falla fallan con la base viva, el evento no queda trabado en `EN_PROCESO`.
- `shared/auditoria`: `Registrar` (en la transacción de quien llama) y `RegistrarSolo`; catálogo de acciones exacto (vacío por ahora); `Detalle` nil o `null` se guarda como `{}`; `Entidad` obligatoria; detalle redactado; sin métodos para modificar ni borrar.
- `shared/registro`: `EsSensible` (criterio ampliado), `RedactarJSON` (el valor entero bajo una clave sensible, sin perder precisión en enteros), `RedactarTexto` (heurística para texto libre, URLs y `Bearer`), `TieneClaveSensible`. El filtro de `slog` redacta también los errores.
- `cmd/server`: `RecuperarHuerfanos` después de abrir y migrar la base y antes de escuchar; worker con su contexto; apagado en orden servidor → worker ("worker del outbox detenido") → base. Todavía sin manejadores registrados.
- Skill `outbox-idempotente` corregida y adaptadores regenerados (`generar.py`, `--check` al día).
- ADR 0005 cerrado con lo implementado (desvíos, límites y pendientes) e índice actualizado.
- CHANGELOG: entrada de la segunda parte; la de la primera ya no dice que la cola «llega después».

Verificación (de `05-verificacion.md`, parte b): `make test` OK (132 pruebas y 489 subpruebas en `-v`, 0 fallas); `go test -race ./...` OK; `-race -count=20` del outbox OK; `make lint` OK (vet, staticcheck, build sin CGO, gofmt); `make agentes-check` OK; `guardarrailes.py --base 5fe6a04` sin errores ni avisos. `make test-e2e` no aplica (sin frontend hasta T-PC1-08). Criterio *Acepta*: cumplido por `outbox/reinicio_test.go`. Veredicto de `05-verificacion.md`: LISTO PARA CERRAR, con F6 hecho antes del commit.

## Qué quedó fuera
- Cola fiscal con orden estricto por CUIT + Punto de Venta: va en un ADR propio de PC-3. Hoy la cola es FIFO global (lo anota el ADR 0005).
- Pantalla y ruta para reintentar `ERROR`, tablero y avisos: fuera de esta tarea; el plan no fija la tarea que los trae.
- Dueño, PIN, cifrado y Host/Origin: T-PC1-04. Acciones de RN-21 y PIN: cada tarea suma las suyas al catálogo.
- Verificar dueño del archivo y permisos de la carpeta de datos: T-PC1-04 o la instalación.
- Límites de la redacción por heurística (`Cookie: a=…; b=…`, `pin=[…]`, comilla sin cerrar) y falla sin anotar con la base sin escribir: anotados en el ADR 0005, a tener en cuenta en PC-3 y en las tareas que loguean datos externos.
- Registro: `ESTADO.md` y el tilde de T-PC1-03 en el plan quedan para el orquestador, con la aprobación del Dueño.

## Entrada de CHANGELOG
```markdown
- T-PC1-03 (segunda parte): el programa ya tiene una cola de tareas pendientes y un registro de auditoría. La cola guarda lo que hay que hacer después de cada operación (por ejemplo, imprimir o facturar) en la misma operación que la origina. Si se corta la luz o se cierra el programa en medio, al volver a arrancar retoma lo pendiente solo, y ninguna tarea se pierde. Si una tarea falla, se reintenta con esperas cada vez más largas, y después de unos 17 minutos queda marcada para que la revises a mano (todavía sin pantalla para eso). El registro de auditoría no se puede editar ni borrar: la base rechaza cualquier intento. Las claves, tokens y contraseñas se ocultan en los errores y en los registros (la protección se basa en los nombres de los datos, así que no es infalible). Todavía no hay pantallas ni ventas que usen la cola: esta parte prepara lo que viene.
```

## Mensaje de commit propuesto
```text
T-PC1-03: outbox y auditoría (parte b)

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Para el Dueño
- La cola de facturas va a tener un orden estricto por CUIT y punto de venta. Eso se decide en un ADR de PC-3, no acá. Hoy la cola sale en orden de llegada, sin separar por CUIT.
- Se puede hacer una prueba a mano opcional, sin nada de [Persona]: los pasos están en `05-verificacion.md` (criterio *Acepta*, con `sqlite3`, en una carpeta nueva). Sirve para ver que un evento cortado a mitad vuelve a pendiente al arrancar y que el registro de auditoría no se deja borrar ni editar.
- Límites que conviene conocer (ADR 0005): la protección de datos sensibles en texto libre es una heurística, no una garantía; si la base no deja escribir, no se entrega ninguna tarea hasta que vuelva a escribir; un corte por apagado cuenta como un intento.
- La auditoría no evita que alguien con acceso a la carpeta de datos edite el archivo `pos.db` por fuera del programa. Eso depende de los permisos de la carpeta, pendiente para T-PC1-04 o la instalación.
- El catálogo de acciones de auditoría está vacío: cada tarea que tenga acciones de RN-21 las agrega.
- Esta parte no tiene pasos [Persona].

## Pasos [Persona]
- (ninguno en la parte (b))

## Aprobación
- Dueño aprobó: sí (2026-11-30) · Commit: parte (b)
