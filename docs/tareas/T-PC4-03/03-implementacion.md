# Implementación — T-PC4-03 (parte a, backend)

## Tanda A — pruebas del dominio (rojo)
Archivo: `backend/internal/backups/dominio/subida_test.go`. Todas citan `RF-25 RN-07 CP-19 @PC-4 HU-06`.

| Prueba | Cubre | Rojo por |
| :--- | :--- | :--- |
| `TestClasificar_ErroresDrive` | 11 casos (sin red, 429/403, 5xx, 401, invalid_grant, cuota, 409, 404, otro 4xx, errores envueltos) | aserción (stub devuelve vacío) |
| `TestEsperaSubida` | 30 s × 2^(n−1), tope 30 min, jitter ±20 % con azar inyectado, Retry-After (mayor, menor, tope 1 h), intento 0 | aserción |
| `TestTransicionesSubida` | producto cartesiano 4 estados × 6 eventos; `SUBIDO` final; `ERROR` solo por `EventoReintentar` | aserción |
| `TestNombreRemoto` | fecha local AR (23:30 AR = 02:30 UTC del 13 → 20261212), sin datos personales | aserción |
| `TestErroresCortos_ListaCerrada` | lista exacta de 7 códigos; rechaza textos libres y mayúsculas; códigos de `Clasificar` dentro de la lista | aserción |

Stubs (avisados, cuerpos vacíos; los reemplaza la implementación): `dominio/drive.go` (errores tipados, `ErrLimite{RetryAfter}`) y `dominio/subida.go` (`EstadoSubida`, `EventoSubida`, `Accion`, `Resultado`, `Clasificar`, `ErroresCortos`, `ErrorCortoValido`, `EsperaSubida`, `Transicion`, `NombreRemoto`). Los puertos `AutorizacionDrive`/`ArchivosDrive` quedan para la tanda B.

Resultado: `cd backend && go test ./internal/backups/dominio/...` -> FAIL en las 5 pruebas, por aserción (compila, `go vet` limpio).

Decisiones de firma que el plan no fijaba (el implementador debe respetarlas o avisar):
- `EsperaSubida(intento int, retryAfter time.Duration, azar float64)`, azar en [0,1]: factor 0,8 + 0,4·azar; el tope de 30 min se aplica al backoff base, antes del jitter; resultado = max(backoff con jitter, retryAfter acotado a 1 h); intento < 1 vale 1.
- `Clasificar(err) Resultado{Accion, Codigo}` con `errors.Is/As` (acepta errores envueltos). Un error no tipado no está probado.
- `Transicion(desde, evento) (EstadoSubida, bool)` con eventos `Iniciar/Terminar/Reintentable/Fallar/Recuperar/Reintentar`.
- `NombreRemoto(turnoID int64, cuando time.Time)`.

## Tanda A — implementación del dominio (verde)
`dominio/subida.go` implementado y `drive.go` sin stub (solo se ajustó el comentario). Pruebas sin cambios.
- `go test ./internal/backups/...` y `go vet ./internal/backups/...`: verde.
- Desvíos/decisiones: `NombreRemoto` usa `time.FixedZone(-3h)` (Argentina no tiene horario de verano) para no depender de tzdata. `Clasificar` trata un error no tipado como `AccionFallar` / `rechazado` (no se reintenta a ciegas). El jitter se calcula en enteros (permil = 800 + 400·azar) para evitar error de flotante.

## Tanda B — pruebas del adaptador `google` (rojo)
Archivos: `backend/internal/backups/adaptadores/google/{cliente,oauth,drive}_test.go` (paquete `google_test`, `httptest`, reloj falso, sin `Sleep`). Citan `RF-25 CP-19 @PC-4 HU-06`.

| Prueba | Cubre |
| :--- | :--- |
| `TestOAuth_PedirCodigoYSondear` | scope solo `drive.file`; 428 pendiente, 403 `slow_down`/`access_denied`, `invalid_grant`, `invalid_client`, 503, éxito; 403 al pedir código = `ErrLimite` |
| `TestOAuth_Refrescar_InvalidGrant` | `ErrReautorizar` (también desde `FuenteToken`); form de refresco |
| `TestOAuth_RefrescarAntesDeVencer` | cache en memoria: a 61 s no refresca, a 59 s sí |
| `TestOAuth_401RefrescaUnaSolaVez` | 401 → `Invalidar` + 1 refresco + 1 reintento; si sigue 401 → `ErrNoAutorizado` (2 pedidos, 2 refrescos) |
| `TestDrive_GenerarID_Y_Crear409` / `_Obtener` | `generateIds?count=1`; 409 → `ErrYaExiste` sin reintento; `files.get` con `size`, `sha256Checksum`, `appProperties` |
| `TestDrive_ResumableEnTrozos` | 2 trozos de 8 MiB + 10 bytes: `Content-Range`, múltiplos de 256 KiB, 308 intermedios, 201 final, metadatos (`id`, `name`, `parents`, `appProperties`) |
| `TestDrive_Reanudar_ConsultaRango` | `bytes */TOTAL`, 308 con y sin `Range`, ya terminada, 404 → `ErrNoExiste` |
| `TestDrive_Errores` | 429 + `Retry-After`, 403 rate/userRate, 5xx, `storageQuotaExceeded`, 401, 400 |
| `TestDrive_LocationAjeno_Rechazado` | `Location` o sesión en otro host → `ErrRechazado` sin tocar ese host; redirecciones no se siguen |
| `TestCliente_TokenSoloEnAuthorization` | token no en URL/cuerpo/UA; `User-Agent: POS-Almacen/<Version>`; `client_secret` solo en 2 pedidos a `/token`; refresh token solo en `/token` y `/revoke` |
| `TestCliente_SinRed_ErrSinRed` | los 10 métodos con servidor cerrado → `ErrSinRed` |

### Firmas elegidas (puertos en `dominio/drive.go`)
- `AutorizacionDrive`: `PedirCodigo(ctx, clientID)`, `Sondear(ctx, ClienteOAuth, deviceCode) (TokensDrive, error)`, `Refrescar(ctx, ClienteOAuth, refresh) (AccesoDrive, error)`, `Revocar(ctx, token)`. Sondeo pendiente: `ErrAutorizacionPendiente`, `ErrSondearMasLento`, `ErrAccesoDenegado` (nuevos).
- `FuenteToken` (`Token(ctx)`, `Invalidar()`): el adaptador de archivos **no recibe el token**, lo pide a la fuente y reintenta una vez tras 401. `google.NuevaFuenteToken(auth, CredencialesFn, reloj)` lee los secretos de forma perezosa (el servicio la arma una vez; no hace falta recrear el adaptador al reconectar).
- `ArchivosDrive`: `GenerarID`, `CrearCarpeta(id, nombre)`, `Obtener(id)`, `IniciarSubida(MetaSubida) (sesión)`, `SubirTrozo(sesión, desde, datos, total) (ProgresoSubida)`, `ConsultarSubida(sesión, total)`. `ProgresoSubida{Recibido, Archivo *ArchivoDrive}`: `Archivo != nil` solo al terminar. El servicio parte en trozos de `dominio.TamanoTrozo` (8 MiB).
- `google.Config{OAuthURL, APIURL, Version, HTTP}`; constructores `NuevaAutorizacion`, `NuevoArchivos`. Host permitido para la sesión = host de `APIURL`.
- Decisión a validar: en `Obtener` se pide `fields=id,name,size,sha256Checksum,parents,appProperties`.

Stubs (avisados): `adaptadores/google/{cliente,oauth,drive}.go` devuelven `errNoImplementado`.

Resultado: `go test ./internal/backups/adaptadores/google/...` -> FAIL en las 12 pruebas raíz, por aserción (compila; 41 líneas con «no implementado»). `go vet ./internal/backups/...` limpio; `dominio` y `backups` siguen verdes.

## Tanda B — implementación del adaptador `google` (verde)
`adaptadores/google/{cliente,oauth,drive}.go` implementados (stubs fuera). Pruebas sin cambios; `go test ./internal/backups/...` y `go vet` verdes.
- `cliente.go`: cliente común sin redirecciones (copia del `HTTP` recibido con `CheckRedirect` propio), User-Agent `POS-Almacen/<Version>`, 10 s por pedido y 2 min por trozo (contexto con plazo), lectura de respuesta acotada a 1 MiB. Falla de red o plazo vencido = `ErrSinRed` sin envolver el error original (trae la URL de sesión, que es una credencial); si el contexto del llamador se cancela, se devuelve ese error. No hay logs.
- `oauth.go`: `device/code`, sondeo (428/`authorization_pending`, `slow_down`, `access_denied`, `invalid_grant` = `ErrReautorizar`, `invalid_client` = `ErrRechazado`, 429/`rate_limit_exceeded` = `ErrLimite`, 5xx = `ErrServidor`), refresco y revocación. `client_secret` solo en sondeo y refresco. `FuenteToken` cachea en memoria y renueva 60 s antes de vencer; mutex durante el refresco.
- `drive.go`: token siempre de la fuente; un 401 invalida y reintenta una sola vez. 403 por motivo (`rateLimitExceeded`/`userRateLimitExceeded` = `ErrLimite`, `storageQuotaExceeded` = `ErrDriveLleno`, otro = `ErrRechazado`). `Retry-After` en segundos o fecha. La sesión (`Location` y las URL de `SubirTrozo`/`ConsultarSubida`) debe tener host y esquema de `APIURL`, si no `ErrRechazado` sin enviar nada. Cualquier 3xx (salvo el 308 de la sesión) = `ErrRechazado`.
- Decisiones menores: `generateIds?count=1&space=drive`; `IniciarSubida` pide `fields` con los mismos campos que `Obtener`, así el 200/201 final trae `size` y `sha256Checksum`; `SubirTrozo` con datos vacíos = `ErrRechazado`; `Retry-After` de fecha usa `time.Now()` (el adaptador no recibe reloj).

## Tanda C — pruebas de integración (rojo)
Todas citan `RF-25 RN-07 CP-19 @PC-4 HU-06`. SQLite en `t.TempDir()`, Drive falso, reloj falso, sin `Sleep`.

| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `adaptadores/sqlite/migracion_test.go` | `TestMigracion0033_TablasYTriggers`, `TestSoloAgregar_Backup` | no existe 0033 (`no such table`) |
| `servicio/servicio_test.go` | `TestRegistrarBackup_{ConDrive_CreaCola,SinDrive_NoCreaCola,Fallido_Rastro,SinFrase_SIN_FRASE,Reautorizar_IgualEncola,SHA256YTamano,ArchivoInexistente_Fallido}`, `TestListar_UltimosPrimero_ConSubida` | stub «no implementado» |
| `servicio/subidor_test.go` | `TestZ_SinInternet_Offline_CP19`, `TestSubidor_{VuelveInternet_Sube_CP19,IDGuardadoAntesDeSubir,409_ConfirmaConFilesGet,ReinicioANivelSubida,Backoff_RetryAfter,InvalidGrant_Reautorizar,DriveLleno_ErrorHastaReintentar,ArchivoFaltanteOAlterado,UnaSubidaALaVez_MasNuevaPrimero}` | stub |
| `servicio/conexion_test.go` | `TestConectar_{PinMalo,SinCliente,OK_SecretosCifradosConAAD,AccesoDenegado,Audita,OtroClientID,Cancelar}…`, `TestDesconectar_Pin_Revoca_BorraSecretos_Audita` | stub |
| `servicio/restauracion_test.go` | `TestRestauracionDePrueba_ConArchivoDelFalso_CP19` (frase mala → `ErrFrase`, no instala), `TestAvisoMensual_…` | stub |
| `adaptadores/http/rutas_test.go` | `TestAPI_Estado_Conectar_Cancelar_Desconectar_Listar_Reintentar`, `TestSecretos_NuncaEnLogsNiAPI` (detector probado con secreto sembrado; Drive devuelve errores con secretos adentro) | 404 (sin rutas) |
| `adaptadores/falso/drive_test.go` | `TestFalso_{Autorizacion_Determinista,Archivos_SubidaPorTrozos,FallasInyectables}` | stub |
| `contabilidad/servicio/cierres_backup_test.go` | `TestCerrarZ_SinFrase_LlamaAlGancho`, `_ErrorDeBackup_NoRompeElZ` (rojo real); `_ConFrase_`, `_QueNoSeConfirma_` (verdes: regresión) | gancho 0 veces |
| `shared/config/config_test.go` | `TestConfig_POS_DRIVE` | aserción (`Drive` vacío) |

Resultado: `go test ./internal/backups/... ./internal/contabilidad/... ./internal/shared/config/...` → rojo solo en lo nuevo; `go vet ./...` limpio. `staticcheck` marca `dominio/subida_test.go:144` (SA1024, de la tanda A, no tocado).
**No escrito** (necesita el cableado de `main.go`): `TestServidor_Drive_SoloLoopback` (`cmd/server/drive_test.go`).

Stubs avisados (código de producción): `adaptadores/falso/drive.go` (API completa, métodos vacíos), `adaptadores/sqlite/repositorio.go` (`Repositorio`, `Secretos`), `servicio/servicio.go` (todo `errNoImplementado`; `Repositorio` y `AlmacenSecretos` son `interface{}` que la implementación define), `adaptadores/http/rutas.go` (sin rutas; contrato en el comentario), `shared/config/config.go` (`Config.Drive`, `DriveGoogle`, `DriveFalso`, sin leer la variable).

Firmas que fija la tanda (plan no las daba):
- `servicio.Deps{Base, Reloj, Auditoria, Autorizador, Repo, Secretos, Auth, Archivos, DirBackups, DuenoID, Logger, AzarPermil func() int, SondeoAutomatico}` (`AzarPermil` entero: el hook de float; 500 = sin jitter).
- `RegistrarBackup(ctx, turnoID, ruta, errCrear, sinFrase) error` (nil aun con FALLIDO/SIN_FRASE); `Estado`, `Listar(ctx, limite)`, `Reintentar(ctx, id)` (`ErrNoReintentable`, `ErrNoExiste`), `Conectar(ctx, pin, *ClienteOAuth)` (`ErrSinCliente`), `Sondear(ctx) (bool, error)` (`ErrSinConexion`; `dominio.ErrAccesoDenegado` cierra la conexión), `Cancelar()`, `Desconectar(ctx, pin)`, `ProcesarSiguiente(ctx) (bool, error)` (una pasada, sin goroutine), `RecuperarSubiendo`, `Correr`, `Despertar`.
- `backup.error`: `fallo_crear` / `sin_frase`; el texto del error original no se guarda. Con `REAUTORIZAR` el backup igual entra en la cola.
- Auditoría: una fila `CONFIGURACION_CAMBIADA` por hecho, `{"ajuste":"drive_conectado"|"drive_cliente_reemplazado"|"drive_desconectado"}`; el reemplazo va después de `drive_conectado`.
- API: `GET /api/backups/drive`, `POST …/conectar` (202), `…/conectar/cancelar` y `…/desconectar` (204), `GET /api/backups?limite=`, `POST /api/backups/{id}/reintentar` (204; 409 `no_reintentable`; 404 `no_existe`; 400 `datos_invalidos`/`pin_formato`; 403 `pin_incorrecto`).
- Falso: `CodigoUsuario`, `DeviceCodePrefijo+n`, `RefreshToken`, `AccessToken`, `URLSesion`, `NombreCarpeta`; `Op*` y `OpTodas`; `SinRed`, `FallarProxima`, `FallarSiempre`, `Reparar`, `PerderSesion`, `GanchoSubirTrozo`, `PrecargarArchivo`, `Llamadas`, `ReiniciarLlamadas`, `Archivo`, `CantidadArchivos`, `Carpetas`, `Revocados`, `UltimoDeviceCode`; código `FALS-OK12`, expira en 30 min, autoriza al 2.º sondeo de cada código (código viejo → `ErrRechazado`).
- Los servicios nunca deben copiar el texto de un error de Drive al log ni a la base (`TestSecretos_NuncaEnLogsNiAPI`): se loguea el código corto.

## Tanda C1 — implementación (migración, repositorio, secretos, falso, servicio base, config, Z)
Pruebas de la tanda sin cambios. Dos pruebas **preexistentes** se actualizaron por error evidente de consecuencia (no son de la tanda C): `shared/config/config_test.go` (el default ahora trae `Drive: google`) y `migrations/esquema_test.go` (lista de tablas STRICT: `backup`, `backup_subida`, `drive_conexion`).
- `migrations/0033_backup_drive.sql` (0032 era la última): 3 tablas STRICT, fechas con CHECK GLOB, CHECK `CREADO` ⇔ archivo/tamaño/sha256 y `SUBIDO` ⇔ `subido_en`+`drive_file_id`, `ultimo_error` en lista cerrada, índice parcial `(proximo_intento) WHERE estado='PENDIENTE'`, triggers de solo agregado. `backup_sin_reemplazo` (BEFORE INSERT) corta `INSERT OR REPLACE` porque REPLACE no dispara los triggers de DELETE. `drive_conexion` nace `DESCONECTADA`.
- `dominio/registro.go` (nuevo): `Backup`, `Subida`, `Conexion`; `servicio.Backup`/`Subida` son alias.
- `adaptadores/sqlite/repositorio.go` y `secretos.go`: repos sin estado (reciben `db.Ejecutor`). Secretos: `Guardar` (los 3 con la misma tx), `Cliente`, `RefreshToken`, `Borrar`; AAD `drive.client_id|client_secret|refresh_token`. `ObtenerSubida` devuelve `sql.ErrNoRows` (el servicio no importa el adaptador).
- `adaptadores/falso/drive.go`: falso completo (IDs `id-falso-N`, sesiones `URLSesion-N`, archivos también en `<dirDatos>/drive-falso/<id>.posbkp`, el gancho se llama sin el candado).
- `servicio.go`: `Repositorio` y `AlmacenSecretos` ahora son interfaces reales; `RegistrarBackup` (estado según sinFrase/errCrear/lectura del archivo; encola si Drive no está `DESCONECTADA`; en una tx; no llama a Drive; solo códigos cortos al log), `Estado` (usa `s.curso`, que fija `Conectar` en C2), `Listar` (1–100, 10 por defecto), `Reintentar` (`Transicion` + UPDATE guardado por `estado='ERROR'`). `Despertar()` sigue siendo no-op hasta C2.
- `shared/config`: `POS_DRIVE` (`google` por defecto, `falso`; otro valor corta el arranque).
- `contabilidad/servicio/cierres.go`: el gancho se llama también con frase vacía.

Resultado: `go build ./...` y `go vet ./...` limpios. Verde: `dominio`, `backups`, `google`, `falso`, `sqlite` (migración + solo agregar), `contabilidad/*`, `shared/*` (incl. `TestConfig_POS_DRIVE`, `TestCerrarZ_*`), `migrations`. Verificado además con una prueba temporal (borrada) que `RegistrarBackup`/`Listar`/`Estado`/`Reintentar` andan con la conexión puesta por SQL.
**Rojo que queda (todo por stubs de C2):** `servicio`: `TestConectar_*`, `TestDesconectar_*`, `TestSubidor_*`, `TestZ_SinInternet_*`, `TestRestauracionDePrueba_*`, `TestAvisoMensual_*` y `TestRegistrarBackup_{ConDrive,Fallido,SinFrase,Reautorizar}`/`TestListar_*` (usan `e.conectar()`); `adaptadores/http`: `TestAPI_*`, `TestSecretos_NuncaEnLogsNiAPI` (sin rutas).
**Para C2:** `cmd/server/main.go:308` ya recibe el gancho también con frase vacía: tiene que pasar `sinFrase = frase == ""` a `RegistrarBackup` y no llamar a `Crear` sin frase.

## Tanda C2 — implementación (conexión, subidor, API, cableado)
Pruebas de la tanda sin cambios, salvo dos por error evidente (abajo). Nuevo: `cmd/server/drive_test.go` (`TestServidor_Drive_SoloLoopback`).
- `servicio/conexion.go`: `Conectar` (cliente → PIN → `PedirCodigo`; un solo `enCurso` en memoria, el nuevo cancela al anterior; `device_code` nunca persiste), `Sondear` (pendiente / `slow_down` +5 s / denegado cierra la conexión), `completar` (una tx: 3 secretos + `CONECTADA` + limpieza de IDs si cambió el `client_id` + auditoría `drive_conectado` y `drive_cliente_reemplazado`), `Cancelar`, `Desconectar` (PIN, tx de borrado + `DESCONECTADA` + auditoría, y revocación best-effort después del commit). Con `SondeoAutomatico` lanza una goroutine que sondea cada `intervalo`.
- `servicio/subidor.go`: `ProcesarSiguiente` (una pasada, mutex: una subida a la vez, la más nueva primero), `subir` (verifica tamaño y sha256 locales → carpeta → `GenerarID` guardado antes de subir → sesión resumable en trozos de 8 MiB → confirma tamaño y sha256 con lo que informa Drive; 409 → `files.get`), `resolver` (backoff con `AzarPermil` entero y `Retry-After`; `invalid_grant`/401 persistente → `REAUTORIZAR` sin gastar intentos; `drive_lleno`, archivo y `rechazado` → `ERROR`; contexto cancelado → suelta sin gastar), `RecuperarSubiendo` (vuelve a `PENDIENTE` y vencida ya), `Correr`/`Despertar`. Sin tope de intentos. Solo códigos cortos al log.
- `sqlite/repositorio.go`: 13 métodos nuevos para la cola y la conexión (`Repositorio` del servicio los exige).
- `http/rutas.go`: los 6 endpoints; nunca devuelve secretos; errores de Google traducidos a mensajes propios (`sin_internet` 503, `limite` 429, `cliente_rechazado` 400, `google_no_responde` 502).
- `cmd/server/drive.go` (nuevo) y `main.go`: `driveDe(modo, ...)`, servicio, rutas, gancho del Z (`sinFrase = frase == ""`, sin llamar a `Crear`; `RegistrarBackup` con `WithoutCancel`), `RecuperarSubiendo` antes de escuchar, subidor con tick de 1 min y parada ordenada antes del worker del outbox. `POS_DRIVE=falso` en `Makefile` (`dev-backend`), `frontend/e2e/servidor.sh` y `.github/workflows/ci.yml`.
- `dominio/subida_test.go:144`: SA1024 arreglado (cutset con caracteres repetidos) con una regexp equivalente y más estricta.

### Desvíos del plan y decisiones
1. **Carpeta fuera de la tx de conexión.** El plan la pone en la misma tx. Crear la carpeta necesita el access token, que el adaptador saca de los secretos ya guardados, y llamar a Google dentro de una tx es lo que las reglas evitan. Se guardan secretos + `CONECTADA` + auditoría en la tx y, apenas commitea, `asegurarCarpeta` la crea (ID guardado antes de crearla; 409 = ya existe). Si falla (sin red) queda conectada y el subidor la reintenta antes de subir. Una vez por vida del proceso se vuelve a llamar a `CrearCarpeta` (409 inofensivo) porque no hay columna que diga «ya creada».
2. **`Deps.InvalidarToken`** (nuevo, opcional): el servicio descarta el access token cacheado de `FuenteToken` al conectar, desconectar y ante `REAUTORIZAR`; sin esto, reconectar con otro cliente usaría el token viejo. `main.go` pasa `fuente.Invalidar`.
3. **Falso:** `PerderSesion()` sin sesiones abiertas pierde la próxima que se abra. `TestSubidor_ReinicioANivelSubida/404` lo llama antes de que exista sesión y espera 2 `IniciarSubida`; con la semántica anterior era imposible (código de producción del falso, no de la prueba; su prueba propia sigue verde).
4. **Prueba corregida por error evidente:** `conexion_test.go` (`verificarDesconexion`) reconectaba con el falso todavía en `SinRed(true)` (el caso «sin red igual desconecta») y `Conectar` fallaba con «sin red». Se agregó `e.drv.SinRed(false)` (vuelve internet) antes de reconectar. Nada más cambió.
5. **Ayuda de prueba:** `main_test.go` `entorno()` ahora fija `POS_DRIVE=falso` por defecto, como `POS_EAN`/`POS_MP`/`POS_ARCA`.
6. Un 401 que persiste tras el refresco único del adaptador se trata como `REAUTORIZAR` (no como reintento): el token no sirve.
7. Un 404 en `IniciarSubida` se interpreta como carpeta borrada: se limpia `carpeta_id`, se crea otra y se recomienza una vez en la misma pasada. Un 404 al subir un trozo o consultar, como sesión perdida: se recomienza una vez con el mismo ID.
8. Aviso mensual de restauración de prueba: no hizo falta código; `TestAvisoMensual_...` y `TestRestauracionDePrueba_...` pasan con `backups.AvisoRestauracionPrueba` ya existente.
9. Si un trozo devuelve `Recibido <= desde` sin terminar, se corta con `rechazado` (evita un bucle infinito).

Resultado: `cd backend && go test ./... && go vet ./... && go tool staticcheck ./...` limpio (todo verde, sin salida de staticcheck ni vet). `gofmt -l` vacío.
Pendiente de parte (b) y fuera de esta tanda: frontend, ADR 0051, `persona.md`, `CLAUDE.md`, `CHANGELOG`, `docs/ideas.md`.
