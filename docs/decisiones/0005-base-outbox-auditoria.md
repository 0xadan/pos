# 0005 — Base SQLite, migraciones, outbox y auditoría

- Estado: aceptada (2026-11-29). Implementada en las dos partes de T-PC1-03: base (`shared/db`, `shared/reloj`, `0001_inicial.sql`) el 2026-11-29; outbox, auditoría y redacción (parte b) el 2026-11-30.
- Cambiado en parte por: ADR 0074 (hay un worker por carril, ya no uno solo)
- Tarea: T-PC1-03 (parte a, base; parte b, cola y auditoría)
- Requisitos: RNF-08 (entrega al menos una vez), RNF-14 (datos locales, base consistente), RNF-15 (hora en UTC), RN-21 (auditoría), RF-46 (registro de acciones), RF-74 (vuelta atrás por backup), documento maestro 7.2 (esquema) y 10.1 (rutas), `CLAUDE.md` (Stack, Arquitectura, Convenciones)

## Contexto
El POS necesita su base local (`pos.db`) antes de tener ventas, usuarios o colas. Hay que fijar cómo se abre la base, cómo se versiona el esquema, qué formato tienen las fechas y cómo se garantiza que los registros de solo agregado no se borren ni se reemplacen en silencio. El documento maestro fija las tablas (7.2) y las reglas de negocio, pero no el driver, los PRAGMA, el runner de migraciones ni el formato de fecha.

Esta tarea se dividió en dos partes con el Dueño. La parte (a) deja la base lista; la (b) agrega la cola (outbox) y el registro de auditoría en código. La migración `0001_inicial.sql` va completa en (a), con las tablas de outbox y auditoría y sus triggers, para no tener que editar una migración ya aplicada en (b).

## Opciones

**Driver de SQLite**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. `modernc.org/sqlite` v1.63.0 (sin CGO) | Compila con `CGO_ENABLED=0`, un solo binario sin dependencias de C (CLAUDE.md, Stack) | Trae un árbol grande de dependencias (`modernc.org/libc` y otras) |
| B. `mattn/go-sqlite3` (CGO) | Muy usado | Requiere compilador de C; rompe el binario único |

**Formato de fecha**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. `TEXT` UTC `2006-01-02T15:04:05.000Z`, milisegundos truncados | Ordena como texto igual que en el tiempo; legible en `sqlite3`; un solo formato | Pierde precisión menor a 1 ms |
| B. Entero (epoch en ms) | Compacto, aritmética simple | Ilegible al depurar; el ticket y ARCA necesitan convertir igual |
| C. RFC 3339 con zona local | Legible | Mezcla de zonas; el orden de texto deja de servir |

**Migraciones**

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Runner propio: `NNNN_nombre.sql` embebido, tabla `schema_migraciones` con checksum sha256; no arranca si cambió una aplicada | Sin dependencias; detecta ediciones de migraciones ya aplicadas | Hay que mantener el runner |
| B. Librería de migraciones (goose, golang-migrate) | Probada, con comandos listos | Dependencia nueva que hay que aprobar; más superficie |

## Decisión

**Driver y conexiones.** Se usa `modernc.org/sqlite` v1.63.0, con `modernc.org/libc` v1.80.1 fijada explícitamente (es la versión que pide sqlite v1.63.0; no se cambia sin decisión nueva). Se abren dos pools:

- Escritor (1 conexión): `journal_mode(WAL)`, `foreign_keys(ON)`, `synchronous(FULL)`, `busy_timeout(5000)`, `recursive_triggers(ON)` y `_txlock=immediate`. Se abre primero y es el único que migra.
- Lectores (4 conexiones): `mode=ro`, `foreign_keys(ON)`, `busy_timeout(5000)` y `query_only(1)`.

`Abrir` verifica los PRAGMA en cada conexión (las 5) y falla si alguno no quedó aplicado.

**Ruta y permisos.** La ruta se escapa como URI `file:` (los `%XX` se decodifican; así espacios, `?`, `#` y `%` no se leen como parámetros). `pos.db` se crea con `0600` usando `O_EXCL`. Si `pos.db`, `-wal` o `-shm` ya existen con permisos más abiertos que `0600`, o si la base no es un archivo común (por ejemplo, un enlace simbólico), no se arranca.

**Transacciones.** `db.EnTransaccion` da un `db.Ejecutor` para componer repositorios en la misma transacción. Ninguna transacción hace red, impresora ni ARCA (CLAUDE.md, Arquitectura).

**Migraciones.**
- Nombres `NNNN_nombre.sql` (4 dígitos, minúsculas, `_`), numeradas desde `0001` sin huecos ni repetidas. Si no, `ErrMigracionInvalida`.
- `schema_migraciones(version, nombre, checksum, aplicada_en)`, STRICT, con `aplicada_en` en el formato de fecha de la base.
- Cada migración aplicada se compara con su nombre y checksum sha256. Si cambió, `ErrMigracionAlterada` y no arranca. Si la base tiene migraciones que el programa no conoce, `ErrBaseMasNueva`.
- Una transacción por migración. Solo hacia adelante (RF-74: la vuelta atrás restaura el backup).
- Limitación conocida: `foreign_keys` no se puede apagar dentro de una transacción, así que una migración futura que reconstruya una tabla padre (crear, copiar, borrar y renombrar) va a fallar con FK. Si hace falta, se resuelve con un cambio al runner en su propio ADR, no editando esta migración.

**Esquema.** Todas las tablas son `STRICT`. Las fechas son `TEXT` con un `CHECK GLOB` que fija el formato, incluida `schema_migraciones`. Los importes van en `INTEGER` (CLAUDE.md, dinero). En esta parte, `0001_inicial.sql` crea:
- `usuario`: solo esquema (sin Dueño ni PIN, que llegan en T-PC1-04). Maestro con borrado lógico.
- `dispositivo`: inserta la fila «Caja PC» (tipo `CAJA`). La fecha de esa fila la calcula `strftime('%Y-%m-%dT%H:%M:%fZ','now')`, no el puerto `Reloj`, pero con el mismo formato.
- `outbox` y `log_auditoria`: esquema y triggers de solo agregado (ver abajo). El código que los usa está en la parte (b).

**Fechas.** `db.Fecha` formatea en UTC con milisegundos truncados. `db.LeerFecha` rechaza cualquier otro formato. `Migrar` no recibe el puerto `Reloj`: `aplicada_en` usa `reloj.Sistema{}` (el mismo formato). En pruebas, el reloj es `reloj.Falso`.

**Solo agregado, en la base.** Las tablas de registro no dependen de la disciplina del código:
- `DELETE` bloqueado con trigger en las tablas de registro.
- `UPDATE` bloqueado en `log_auditoria`. En `outbox` está permitido solo para el estado y los contadores, con `id`, `evento`, `payload_json` y `created_at` inmutables, y un evento `PROCESADO` no cambia más.
- `BEFORE INSERT ... WHEN EXISTS` (`*_sin_reemplazo`) bloquea `INSERT OR REPLACE` sobre un `id` ya existente. Esto va además de `recursive_triggers(ON)`, porque el `REPLACE` no dispara los triggers de `DELETE` si la opción está apagada. `id INTEGER PRIMARY KEY CHECK (id > 0)` en ambas tablas.
- `INSERT OR IGNORE` sobre un `id` existente da error (no se descarta en silencio) en `outbox` y `log_auditoria`.

Las ids son `INTEGER PRIMARY KEY` sin `AUTOINCREMENT`: en las tablas de registro no hay borrado, así que no se reusan.

**Pruebas.** Cada prueba corre contra un `pos.db` temporal (`t.TempDir()`), con `reloj.Falso` y sin `sleep`. Las pruebas de esquema (`migrations/esquema_test.go`, `reemplazo_test.go`) cubren los triggers, los CHECK de fecha y el `recursive_triggers` apagado. La parte (b) suma `outbox/outbox_test.go`, `reinicio_test.go` (criterio de aceptación), `worker_test.go`, `auditoria/auditoria_test.go`, `registro/registro_test.go` y las pruebas de revisión (`revision_test.go`, una por paquete), con `-race` y `-count` repetido en el reinicio y el worker.

### Outbox y auditoría (parte b, implementada el 2026-11-30)

Decisiones tomadas por el Dueño el 2026-11-29:

- **Tope de intentos:** 10 por defecto. Después, el evento pasa a `ERROR` definitivo y se reintenta a mano (`Reintentar`, sin pantalla todavía). Con las esperas de abajo, el tope por defecto dura unos 17 minutos.
- **Tope por tipo:** cada tipo de evento puede fijar el suyo (`Politica{MaxIntentos}`).
- **Sin tope:** la facturación (PC-3) reintenta sin tope (`SinTope`), porque un comprobante que no llegó a ARCA se tiene que emitir.
- **Esperas:** `min(2 s × 2^(n-1), 10 min)`, con la secuencia 2…512 s y después 600 s. Sin azar: hay un único worker.
- **Entrega:** al menos una vez. Cada manejador es idempotente y corre fuera de la transacción; el efecto local (`Aplicar`) va en una transacción corta junto con el cambio de estado.
- **Criterio de aceptación:** el corte a mitad de proceso (cierre de la base y contexto cancelado) entrega al menos dos veces y el efecto ocurre una sola vez (`outbox/reinicio_test.go`, `TestReinicio_AlMenosUnaVezEfectoUnaVez`, con efecto local y efecto externo idempotente). Se simula dentro de la prueba; no mata el proceso.
- **Auditoría:** `Registrar(ctx, tx, e)` dentro de la transacción de quien llama y `RegistrarSolo(ctx, e)`. Rechaza acciones fuera del catálogo (vacío por ahora; cada tarea suma las suyas). No tiene métodos para modificar ni borrar.
- **Redacción:** `ultimo_error` se redacta antes de recortar a 1000 bytes, sin cortar caracteres. `Publicar` rechaza (no redacta) un payload con claves sensibles, también anidadas.

Desvíos y precisiones de la implementación:

- `Publicar` es método de `*Outbox`, no función suelta: necesita el reloj para `created_at` y `proximo_intento`. Devuelve el id. No llama a `Despertar`; quien llama lo hace después del commit.
- Un pánico en `Manejar`, `Preparar` o `Aplicar` se convierte en error: rollback de la transacción y falla con espera. Un manejador roto no tira el worker.
- `SeguirEn` tiene piso de `EsperaBase` (2 s) para no girar en bucle, limpia `ultimo_error` (el evento avanzó) y usa una sola lectura del reloj por cierre. El intento no cuenta para el tope.
- **Falla al cerrar (Tx2).** Si el cierre falla con la base viva (y no es `ErrEstadoCambiado`), cuenta como falla con espera. Si tampoco se puede anotar la falla, queda en memoria (`Outbox.liberar`) y se anota al principio de la próxima `ProcesarUno`. Mientras la base no deje escribir, `ProcesarUno` devuelve el error y no entrega nada.
- **Corte por contexto cancelado (apagado).** No se usa `WithoutCancel`. Si el contexto se cancela durante `Manejar`, el cierre falla y el evento queda `EN_PROCESO` hasta `RecuperarHuerfanos` al arrancar. El intento ya se contó en la toma, así que **un corte por apagado cuenta como intento** para el tope.
- **Selección:** FIFO por `id` entre los `PENDIENTE` vencidos de tipos con manejador registrado. Un tipo sin manejador no se toma y se avisa en Warn al arrancar.
- **Logs:** una falla con reintento se registra en Warn; el paso a `ERROR`, en Error. Un error de base corta la pasada y se reintenta en el próximo tick. Si el contexto ya estaba cancelado, no se registra error (el apagado no deja líneas ERROR). `Correr` hace una pasada al arrancar.
- **`Reintentar(id)`:** solo sobre `ERROR`; un id inexistente o en otro estado da error. Pone `intentos` en 0 y llama a `Despertar` después del commit.
- **Auditoría:** `Detalle` nil o que serializa a `null` se guarda como `{}`; `Entidad` vacía o en blanco da error; la acción se compara exacta contra el catálogo; `fecha_hora` y `created_at` vienen del reloj; el detalle pasa por `RedactarJSON`. `RegistrarSolo` usa su propia transacción.
- **Redacción en `shared/registro`.** `EsSensible` tiene el mismo criterio que el filtro de `slog` y se amplió con `contraseña`, `pass`, `passwd`, `pwd`, `cookie`, `session`, `apikey` y el compuesto `private` + `key`; los segmentos también se cortan por espacios. `RedactarJSON` reemplaza el valor entero bajo una clave sensible por `"[REDACTADO]"` y no pierde precisión en enteros grandes. El filtro de `slog` pasa los valores de tipo `error` por `RedactarTexto`. `RedactarTexto` redacta la query de las URLs con esquema y la clave de `usuario:clave@`.
- **Clave idempotente fuera del payload.** `clave_idempotencia` cae como sensible (contiene `clave`), así que `Publicar` la rechaza. Esto no es un secreto en sí, pero la fuente de verdad es la fila del intento: el payload lleva `intento_id` y el manejador lee la clave (UUID del intento, `external_reference`) de `INTENTO_COBRO`. Así no hay dos copias de la clave.

Límites conocidos (anotados por la revisión, ronda 2 de la parte b):

- **`RedactarTexto` es una heurística.** No cubre con certeza `Cookie: a=…; b=…` (solo el primer par), `pin=[…]` con corchetes ni una comilla sin cerrar. Regla para las tareas siguientes: no poner secretos en texto libre (errores, mensajes de log).
- **Falla sin anotar con la base sin escribir:** no se entrega ningún evento hasta que la base vuelva a dejar escribir. Tenerlo en cuenta en PC-3.
- **Auditoría y solo agregado** protegen contra el código y las herramientas normales. No protegen contra quien edite el archivo de la base por fuera del programa. Eso no lo resuelve el código: depende de los permisos de la carpeta de datos (pendiente, ver abajo).

## Consecuencias
- Cambios en `CLAUDE.md`: versiones de `modernc.org/sqlite` v1.63.0 y `modernc.org/libc` v1.80.1 en el Stack, con referencia a este ADR. Hay que regenerar los adaptadores (`python3 scripts/agentes/generar.py`).
- Sumar `modernc` sube dependencias indirectas: `golang.org/x/tools` v0.51.0 → v0.52.0 (usada por staticcheck), `golang.org/x/mod` v0.41.0 → v0.42.0 y `golang.org/x/sync` v0.23.0 → v0.24.0. staticcheck sigue en v0.8.2 y `make lint` pasa.
- `make lint` compila con `CGO_ENABLED=0`: si alguien introduce CGO, el lint falla.
- Una migración aplicada no se edita nunca. Un cambio de esquema es una migración nueva, y las reconstrucciones de tablas padre necesitan un ADR propio (ver limitación arriba).
- Un `INSERT OR REPLACE` o `OR IGNORE` sobre una tabla de registro da error: el código tiene que usar `INSERT` simple.
- Pendientes que quedan fuera de T-PC1-03 y se anotan en el cierre:
  - Verificar dueño del archivo y permisos de la carpeta de datos: queda para T-PC1-04 o para la instalación.
  - Pantalla y ruta para reintentar `ERROR`, tablero y avisos: fuera de esta tarea. El plan no fija la tarea que los trae.
  - Cola fiscal con **orden estricto por CUIT + Punto de Venta**: queda para un ADR propio de PC-3. Hoy la cola es FIFO global, que no alcanza para facturar en orden.
  - Acciones de RN-21 y PIN del Dueño: cada tarea agrega las suyas al catálogo de auditoría.
  - `sesion` (en español) no está en la lista de claves sensibles: queda para T-PC1-08 si el token de sesión viaja con ese nombre.

## Cómo se revierte
- En desarrollo: borrar `pos.db`, `pos.db-wal` y `pos.db-shm` de la carpeta de datos de prueba y arrancar de nuevo. Nunca se borra una base de producción con datos.
- Parte (b): revertir el código no alcanza si ya hay filas en `outbox` o `log_auditoria`, porque son de solo agregado y no se borran. La vuelta atrás es restaurar el backup previo (RF-74).
- En producción, la vuelta atrás de una actualización restaura el backup previo (RF-74, T-PC1-26); no se revierten migraciones.
- Para volver a `modernc.org/sqlite` anterior, revertir `go.mod` y `go.sum` al commit previo a T-PC1-03 y actualizar esta sección de CLAUDE.md.

Actualización (T-PC1-04, parte a, 2026-11-30): queda cerrado el pendiente de verificar el dueño de los archivos. `db.Abrir` exige que `pos.db`, `-wal` y `-shm` pertenezcan al uid del proceso; revisa `-wal` y `-shm` antes de crear `pos.db`. El mensaje de `ErrPermisos` pasó a «permisos o dueño inseguros». Los permisos de la carpeta de datos y de `secretos/` se verifican en el primer arranque. Ver ADR 0006.
