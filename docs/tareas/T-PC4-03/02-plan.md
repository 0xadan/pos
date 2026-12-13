# Plan — T-PC4-03 Backup a Google Drive

Estado: **borrador**

## Resumen (lo que ve el Dueño)
- En Configuración → «Backup en Google Drive», el Dueño pega el `client_id` y el `client_secret` de su app de Google (tipo «TVs and Limited Input devices»), pone el PIN y ve un código para ingresar en `google.com/device` desde el celular. Al aceptar queda «Conectada»; también puede desconectar (PIN).
- Al confirmar el Z, el backup local cifrado (ya existe) se anota y, si Drive está conectado, entra en una cola que lo sube a la carpeta «POS Backups». Sin internet queda «Pendiente» y se sube al volver; la pantalla lista los últimos backups con su estado y un botón «Reintentar».
- Un Z sin frase o con backup local fallido deja rastro («Sin backup» / «Falló»).
- Se prueba con `make test` (adaptador falso + `httptest`) y `make test-e2e` (`POS_DRIVE=falso`). Drive real: [Persona].
- **Tamaño:** no entra en una sesión. Propuesta: **parte a** backend (migración, puertos, adaptadores, cola, API, ADR) y **parte b** pantalla, e2e, `CLAUDE.md` y `CHANGELOG`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0033_backup_drive.sql` | nuevo | Tablas `backup`, `backup_subida`, `drive_conexion` (ver Datos) |
| `backend/internal/backups/dominio/drive.go` | nuevo | Puertos `AutorizacionDrive` (`PedirCodigo`, `Sondear`, `Refrescar`, `Revocar`) y `ArchivosDrive` (`GenerarID`, `CrearCarpeta`, `Obtener`, `IniciarSubida`, `SubirTrozo`, `ConsultarSubida`); tipos `CodigoDispositivo`, `ArchivoDrive`; errores tipados (`ErrSinRed`, `ErrLimite{RetryAfter}`, `ErrServidor`, `ErrNoAutorizado`, `ErrReautorizar`, `ErrDriveLleno`, `ErrYaExiste`, `ErrNoExiste`, `ErrRechazado`) |
| `backend/internal/backups/dominio/subida.go` | nuevo | Estados de la cola y transiciones permitidas (tabla), `Clasificar(err) → acción`, `EsperaSubida(intento, retryAfter)`, nombre remoto `pos-backup-AAAAMMDD-turno<N>.posbkp` (fecha local AR) |
| `backend/internal/backups/servicio/servicio.go` | nuevo | `RegistrarBackup(turno, ruta, errCrear, sinFrase)` (sha256 y tamaño del archivo; inserta `backup` y, si Drive conectado, `backup_subida` en una tx), `Estado`, `Listar`, `Reintentar` |
| `backend/internal/backups/servicio/conexion.go` | nuevo | `Conectar(pin, cliente?)`: PIN, pide el código y lanza **un** sondeo en memoria (`device_code` nunca persiste; uno nuevo cancela el anterior); al obtener tokens, en una tx: secretos + `CONECTADA` + carpeta + auditoría. `Cancelar`, `Desconectar(pin)` |
| `backend/internal/backups/servicio/subidor.go` | nuevo | Worker propio `Correr(ctx, tick)` + `Despertar()` + `RecuperarSubiendo()` al arrancar. Una subida a la vez, la más nueva primero |
| `backend/internal/backups/adaptadores/google/{cliente,oauth,drive}.go` | nuevo | Real con `net/http`: URLs base configurables, sin redirecciones, `User-Agent: POS-Almacen/<versión>`, timeouts (10 s pedidos, 2 min por trozo de 8 MiB), token solo en `Authorization`; rechaza un `Location` de sesión fuera de `www.googleapis.com` |
| `backend/internal/backups/adaptadores/falso/drive.go` | nuevo | Falso determinista: código `FALS-OK12`, autoriza al 2.º sondeo, archivos en `<POS_DIR_DATOS>/drive-falso/`; fallas inyectables (sin red, 429, 401, `invalid_grant`, 409, 404 de sesión, Drive lleno) |
| `backend/internal/backups/adaptadores/sqlite/{repositorio,secretos}.go` | nuevo | Repo de las 3 tablas; secretos con `cifrado.Cifrador` en la tabla `secreto` |
| `backend/internal/backups/adaptadores/http/rutas.go` | nuevo | Endpoints (ver API) |
| `backend/internal/shared/config/config.go` | modif. | `POS_DRIVE`: `google` (por defecto) o `falso`; otro valor no arranca |
| `backend/internal/contabilidad/servicio/cierres.go` | modif. | Llamar al gancho de backup **también sin frase** (hoy solo si `frase != ""`); el gancho decide `SIN_FRASE` |
| `backend/cmd/server/main.go` | modif. | `driveDe(modo)`, armar servicio y rutas, gancho `ConBackup` → `Crear` + `RegistrarBackup` + `Despertar`, goroutine del subidor (tick 1 min), `RecuperarSubiendo` antes de escuchar |
| `Makefile`, `frontend/e2e/servidor.sh`, `.github/workflows/ci.yml` | modif. | `POS_DRIVE=falso` |
| `frontend/src/lib/backupsApi.ts` | nuevo | Cliente de la API (parte b) |
| `frontend/src/lib/backupDrive.ts` | nuevo | Lógica pura: textos de estado, validación de `client_id` (`*.apps.googleusercontent.com`), cuándo sondear |
| `frontend/src/components/configuracion/BackupDrive.svelte` | nuevo | Sección: estado, botones Conectar / Cancelar / Desconectar / Reintentar, código grande + URL, lista de últimos 10 backups; usa `ModalPIN` y `comun.ts` (mouse/táctil, ADR 0028). Campos del secreto sin `bind` (se leen y vacían, como `ConexionMP`) |
| `frontend/src/views/Configuracion.svelte` | modif. | Montar la sección. **No** se tocan `ModalCobro`, `components/cobro/`, `lib/tramosCobro`, `lib/fiscalCobro` (T-DIS-01) |
| `docs/decisiones/0051-backup-google-drive.md` | nuevo | ADR (ver Decisiones) |
| `docs/tareas/T-PC4-03/persona.md` | nuevo | Guía [Persona]: proyecto «Personal» (o External publicado «In production»), API de Drive, cliente TV, conectar, Z real, bajar y restaurar |
| `CLAUDE.md`, `CHANGELOG.md`, `docs/ideas.md` | modif. | Stack/Red/`make dev`; cambio visible; idea de retención en Drive |

## Diseño
- **Módulo:** todo en `backups` (doc 10.1: «VACUUM INTO, cifrado, Drive, restauración»). `paquete.go` no cambia. `contabilidad` no importa `backups`: sigue el gancho de `main.go`.
- **Puertos:** dos interfaces en `backups/dominio`, un adaptador real (`google`) y uno falso; `POS_DRIVE=falso` en `make dev`, e2e y CI. El `TestMain` de `cmd/server` (ADR 0049) ya corta todo host no loopback.
- **Autorización:** device flow con alcance `drive.file` únicamente. `client_secret` se manda solo al sondear y refrescar. Access token solo en memoria (renueva 60 s antes de vencer; un 401 refresca una vez). `invalid_grant` → `drive_conexion = REAUTORIZAR`, el subidor se detiene sin gastar intentos.
- **Secretos** (tabla `secreto`, AES-256-GCM, clave de datos, AAD = propósito): `drive.client_id`, `drive.client_secret`, `drive.refresh_token`. Se escriben juntos solo al completar la conexión (nunca a medias). Nunca en API, logs, auditoría ni payloads.
- **Datos (`0033_backup_drive.sql`, STRICT, fechas con CHECK GLOB; requiere ADR: 7.2 no tiene tablas de backup):**
  - `backup` (registro, inmutable, sin DELETE ni UPDATE): `id`, `turno_id` → `caja_turno`, `origen` ('CIERRE_Z'), `estado` ('CREADO','FALLIDO','SIN_FRASE'), `archivo` (nombre base), `tamano_bytes`, `sha256` (hex), `error` (código corto), `created_at`. CHECK: `CREADO` ⇔ archivo, tamaño y sha256. `UNIQUE(turno_id)` para `CIERRE_Z`.
  - `backup_subida` (cola, sin DELETE): `backup_id` PK → `backup` (solo `CREADO`, por trigger), `estado` ('PENDIENTE','SUBIENDO','SUBIDO','ERROR'), `drive_file_id`, `intentos`, `proximo_intento`, `ultimo_intento_en`, `ultimo_error` (lista cerrada: `sin_red`, `limite`, `servidor`, `drive_lleno`, `archivo_faltante`, `archivo_alterado`, `rechazado`), `subido_en`, `created_at`, `updated_at`. CHECK `SUBIDO` ⇔ `subido_en` y `drive_file_id`. Triggers: `SUBIDO` es final; `drive_file_id` no cambia una vez puesto salvo volver a NULL fuera de `SUBIDO`. Índice parcial `(proximo_intento) WHERE estado = 'PENDIENTE'`.
  - `drive_conexion` (configuración, fila única `id = 1`, insertada `DESCONECTADA`): `estado` ('DESCONECTADA','CONECTADA','REAUTORIZAR'), `carpeta_id`, `conectada_en`, `updated_at`.
  - Es el registro que necesita T-PC4-04 (último backup, estado, último intento y error corto). Un Z sin fila de `backup` (corte entre el commit y el registro) se detecta con `caja_turno` LEFT JOIN `backup`.
- **Cola e idempotencia (sin outbox):** el outbox tiene un único worker y una subida de minutos trabaría impresión (120 s) y `EsperaCAE` (10 s). El backup ya se crea después del commit del Z, así que no hay transacción que compartir. Pasos de una subida:
  1. Verificar tamaño y sha256 del archivo local; si falta o cambió → `ERROR` (`archivo_faltante` / `archivo_alterado`).
  2. Sin `drive_file_id` → `files.generateIds?count=1` y **guardar el ID antes de subir** (tx propia).
  3. Asegurar la carpeta: `carpeta_id` guardado antes de crearla; un 409 se confirma con `files.get`; un 404 crea otra.
  4. Subida resumable con `id`, `parents`, `name` y `appProperties{turno, sha256}`, en trozos de 8 MiB. La URL de sesión vive **solo en memoria**: tras un reinicio se pide otra con el mismo ID (archivos de pocos MB). Un 404 de sesión vuelve a empezar.
  5. Al terminar (200/201) o ante un **409** → `files.get(id, size, sha256Checksum)`. Si coincide → `SUBIDO`; si no → `ERROR rechazado`.
- **Reintentos:** `sin_red`, `limite`, `servidor` → `PENDIENTE` con `EsperaSubida`: 30 s × 2^(n−1), tope 30 min, ±20 % de azar, `Retry-After` respetado (tope 1 h). Sin tope de intentos: la cola espera a que vuelva internet. `drive_lleno`, archivo y `rechazado` → `ERROR` hasta «Reintentar». Al arrancar: `SUBIENDO` → `PENDIENTE`. Se despierta tras el Z, al conectar y al reintentar.
- **Conectar/desconectar:**
  - PIN al iniciar `Conectar`; `PIN_RECHAZADO` como hoy. Auditoría `CONFIGURACION_CAMBIADA` en la tx que guarda los tokens: `drive_conectado` (y `drive_cliente_reemplazado` si cambió el `client_id`).
  - Con otro `client_id`, en la misma tx se limpian `drive_file_id` y `carpeta_id` de lo pendiente (otra app no ve esos IDs).
  - `Desconectar(pin)`: revoca el token si hay red (si no, sigue igual), borra los 3 secretos, pasa a `DESCONECTADA` y audita `drive_desconectado`. Lo pendiente queda `PENDIENTE` y sale al reconectar.
  - Sin Drive conectado al Z no se crea `backup_subida`.
- **Estados 7.4:** ninguno. `backup_subida` es una cola técnica (como `outbox`), no una de las cuatro máquinas; se documenta en el ADR.
- **API** (JSON, bajo `ProtegerOrigen`):
  - `GET /api/backups/drive`: estado, `tiene_cliente` y conexión en curso (`codigo_usuario`, `url_verificacion`, `vence_en`).
  - `POST /api/backups/drive/conectar {pin, client_id?, client_secret?}` → 202 con el código. Los datos del cliente son obligatorios si no hay guardados.
  - `POST /api/backups/drive/conectar/cancelar` → 204.
  - `POST /api/backups/drive/desconectar {pin}` → 204.
  - `GET /api/backups?limite=10`: backups con su subida.
  - `POST /api/backups/{id}/reintentar` → 204, solo desde `ERROR` (sin PIN: no cambia configuración).
- **Frontend:** sin teclas nuevas (ayuda `H` sin cambios). La sección consulta `GET /api/backups/drive` cada 3 s solo mientras se muestra el código. Mensajes cortos: «Conectada», «Hay que volver a conectar», «Pendiente: se sube al volver internet», «Drive lleno».
- **Red (CLAUDE.md):**
  - `oauth2.googleapis.com` (`/device/code`, `/token`, `/revoke`): solo al conectar, refrescar o desconectar.
  - `www.googleapis.com` (`/drive/v3/files…`, `/upload/drive/v3/files…`): solo con una subida pendiente vencida o al conectar (carpeta).
  - Se envía solo el paquete cifrado, el nombre (fecha y turno) y `appProperties` (turno y sha256).

## Plan de pruebas
Todo con adaptador falso o `httptest` (hosts base configurables); nunca Google real. Reloj falso (`Reloj`), sin `time.Sleep`, carpetas en `t.TempDir()`. Cada prueba cita `// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive"` más su ID propio. Datos: turno 7, fecha 2026-12-12, paquete de 3 MiB + 10 bytes (para forzar trozos de 8 MiB y 256 KiB).

### Tanda A — dominio (tabla Go, sin base)
| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| `TestClasificar_ErroresDrive` (sin_red, 429, 5xx, 403 rate/userRate → reintento; 401 → refrescar; `invalid_grant` → reautorizar; `storageQuotaExceeded` → `drive_lleno`; 409 → confirmar; 404 de sesión → reiniciar; otro 4xx → rechazado) | RF-25, riesgo sec. 15 | `backend/internal/backups/dominio/subida_test.go` |
| `TestEsperaSubida` (30 s × 2^(n−1), tope 30 min, ±20 % con azar inyectado, `Retry-After` respetado y tope 1 h, `Retry-After` menor que el backoff) | backoff y Retry-After | ídem |
| `TestTransicionesSubida` (tabla de permitidas; `SUBIDO` final; `ERROR` solo sale por Reintentar) | integridad de la cola | ídem |
| `TestNombreRemoto` (`pos-backup-20261212-turno7.posbkp`; fecha local AR: 23:30 AR del 12 = 02:30 UTC del 13 sigue siendo 20261212; sin CUIT ni nombres) | hueco 6 y 13 | ídem |
| `TestErroresCortos_ListaCerrada` (`ultimo_error` solo valores de la lista) | privacidad | ídem |

### Tanda B — adaptador `google` con `httptest` (sin servicio ni base)
| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| `TestOAuth_PedirCodigoYSondear` (`authorization_pending` 428, `slow_down` 403, `access_denied`, éxito; scope solo `drive.file`) | autorización | `backend/internal/backups/adaptadores/google/oauth_test.go` |
| `TestOAuth_Refrescar_InvalidGrant` → `ErrReautorizar`; `TestOAuth_RefrescarAntesDeVencer` (60 s) y 401 refresca una sola vez | `invalid_grant` | ídem |
| `TestDrive_GenerarID_Y_Crear409` (409 → `ErrYaExiste`, sin crear otro) | idempotencia | `.../google/drive_test.go` |
| `TestDrive_ResumableEnTrozos` (trozos de 8 MiB múltiplos de 256 KiB, `Content-Range`, 308 intermedios, 200/201 final) | reanudación | ídem |
| `TestDrive_Reanudar_ConsultaRango` (PUT `bytes */TOTAL`, 308 con `Range`; 404 de sesión → `ErrNoExiste`) | reanudación | ídem |
| `TestDrive_Errores` (429 con `Retry-After` → `ErrLimite{RetryAfter}`; 503; 403 `storageQuotaExceeded` → `ErrDriveLleno`; 401 → `ErrNoAutorizado`) | backoff, cuota | ídem |
| `TestDrive_LocationAjeno_Rechazado` (sesión fuera de `www.googleapis.com`; redirecciones no se siguen) | seguridad | ídem |
| `TestCliente_TokenSoloEnAuthorization` (ni en URL, ni en cuerpo, ni en `User-Agent`; `User-Agent: POS-Almacen/…`; `client_secret` solo en sondeo/refresco) | RNF-04, Red | `.../google/cliente_test.go` |
| `TestCliente_SinRed_ErrSinRed` (servidor cerrado → `ErrSinRed`) | offline | ídem |

### Tanda C — integración (SQLite temporal + `falso`)
| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| `TestMigracion0033_TablasYTriggers` (3 tablas STRICT; `drive_conexion` fila única `DESCONECTADA`; CHECK `CREADO` ⇔ archivo/tamaño/sha256; CHECK `SUBIDO` ⇔ `subido_en` + `drive_file_id`; `UNIQUE(turno_id)`) | migración | `backend/internal/backups/adaptadores/sqlite/migracion_test.go` |
| `TestSoloAgregar_Backup` (`UPDATE` y `DELETE` en `backup` fallan; `DELETE` en `backup_subida` falla; `SUBIDO` final; `drive_file_id` inmutable salvo NULL fuera de `SUBIDO`; `backup_subida` solo para `CREADO`) | tablas de registro | ídem |
| `TestRegistrarBackup_ConDrive_CreaCola` / `_SinDrive_NoCreaCola` / `_Fallido_Rastro` / `_SinFrase_SIN_FRASE` (Z sin `frase_backup` deja `SIN_FRASE`, sin cola, Z confirmado igual) | RN-07, Z sin frase | `backend/internal/backups/servicio/servicio_test.go` |
| `TestRegistrarBackup_SHA256YTamano` (coincide con el archivo real) | integridad | ídem |
| `TestZ_SinInternet_Offline_CP19` (falso en `ErrSinRed`: Z confirma, backup local existe y se registra, subida `PENDIENTE` con `proximo_intento`; el cierre no espera a la subida) | CP-19, offline | `.../servicio/subidor_test.go` |
| `TestSubidor_VuelveInternet_Sube_CP19` (reloj avanza, falso responde: `PENDIENTE` → `SUBIENDO` → `SUBIDO`, carpeta «POS Backups», `appProperties{turno,sha256}`) | CP-19, cola | ídem |
| `TestSubidor_IDGuardadoAntesDeSubir` (falla inyectada tras `generateIds`: el ID ya está en la base; el reintento no pide otro) | idempotencia | ídem |
| `TestSubidor_409_ConfirmaConFilesGet` (coincide tamaño/sha → `SUBIDO`; no coincide → `ERROR rechazado`; sin duplicados en `drive-falso/`) | idempotencia | ídem |
| `TestSubidor_ReinicioANivelSubida` (`RecuperarSubiendo`: `SUBIENDO` → `PENDIENTE`; pide sesión nueva con el mismo ID; 404 de sesión recomienza) | reanudación, proceso | ídem |
| `TestSubidor_Backoff_RetryAfter` (429 con `Retry-After: 120`: `proximo_intento` ≥ 120 s; `intentos` crece; sin tope de intentos; 5xx igual) | backoff | ídem |
| `TestSubidor_InvalidGrant_Reautorizar` (`drive_conexion = REAUTORIZAR`, el subidor se detiene sin gastar intentos; backups quedan `PENDIENTE`) | invalid_grant | ídem |
| `TestSubidor_DriveLleno_ErrorHastaReintentar` (`ERROR drive_lleno`, no reintenta solo; `Reintentar` lo vuelve `PENDIENTE`; `Reintentar` fuera de `ERROR` falla) | `storageQuotaExceeded` | ídem |
| `TestSubidor_ArchivoFaltanteOAlterado` (`archivo_faltante`, `archivo_alterado`) | integridad | ídem |
| `TestSubidor_UnaSubidaALaVez_MasNuevaPrimero` | cola | ídem |
| `TestConectar_PinMalo_PIN_RECHAZADO` (sin llamar a Google, sin auditoría, sin secretos) | PIN | `.../servicio/conexion_test.go` |
| `TestConectar_OK_SecretosCifradosConAAD` (en la tabla `secreto` no aparece el texto plano de `client_id`, `client_secret`, `refresh_token`; AAD `drive.client_id` etc.: descifrar con otro AAD falla; se guardan juntos o ninguno; carpeta creada y guardada) | RNF-04 | ídem |
| `TestConectar_Audita_CONFIGURACION_CAMBIADA` (`drive_conectado`; `drive_cliente_reemplazado` si cambió `client_id`; sin secretos en el detalle) | RN-21 | ídem |
| `TestConectar_OtroClientID_LimpiaIDsPendientes` | riesgo IDs | ídem |
| `TestConectar_Cancelar_Y_NuevoCancelaAnterior` (`device_code` no persiste en la base) | autorización | ídem |
| `TestDesconectar_Pin_Revoca_BorraSecretos_Audita` (sin red: igual desconecta; pendientes quedan `PENDIENTE`) | PIN, RN-21 | ídem |
| `TestSecretos_NuncaEnLogsNiAPI` (captura de `slog` en todo el flujo y cuerpo de cada endpoint: no contiene `client_secret`, `refresh_token`, `access_token`, `device_code`, URL de sesión) | RNF-04 | `backend/internal/backups/adaptadores/http/rutas_test.go` |
| `TestAPI_Estado_Conectar_Cancelar_Desconectar_Listar_Reintentar` (códigos 202/204/400/403; `GET /api/backups?limite=10`; `ProtegerOrigen`) | API | ídem |
| `TestRestauracionDePrueba_ConArchivoDelFalso_CP19` (Z real → backup → subida al falso → leer el archivo de `drive-falso/` → `backups.Restaurar` con la frase → base idéntica; con frase equivocada falla) | CP-19 «restauración de prueba exitosa» | `backend/internal/backups/servicio/restauracion_test.go` |
| `TestAvisoMensual_RestauracionDePrueba_SigueAndando` (regresión de `AvisoRestauracionPrueba`) | RF-25 | ídem |
| `TestCerrarZ_SinFrase_LlamaAlGancho` y `TestCerrarZ_ErrorDeBackup_NoRompeElZ` | RN-07 | `backend/internal/contabilidad/servicio/cierres_backup_test.go` |
| `TestConfig_POS_DRIVE` (`google` por defecto, `falso`, otro valor corta el arranque) | config | `backend/internal/shared/config/config_test.go` |
| `TestServidor_Drive_SoloLoopback` (ADR 0049: el adaptador `google` en `cmd/server` no sale a hosts no loopback) | Red | `backend/cmd/server/drive_test.go` |
| `TestFalso_FallasInyectables` (determinista: código `FALS-OK12`, autoriza al 2.º sondeo) | adaptador falso | `backend/internal/backups/adaptadores/falso/drive_test.go` |

### Tanda D — frontend
| Prueba | Cubre | Archivo |
| :--- | :--- | :--- |
| Vitest `backupDrive`: textos de estado («Conectada», «Hay que volver a conectar», «Pendiente: se sube al volver internet», «Drive lleno»); validación de `client_id` (`*.apps.googleusercontent.com`); cuándo sondear (solo con código vigente); `vence_en` | mensajes cortos | `frontend/src/lib/backupDrive.test.ts` |
| Vitest `backupsApi`: URL, método y cuerpo; el PIN y el secreto no quedan en estado ni en `localStorage` | API | `frontend/src/lib/backupsApi.test.ts` |
| Playwright `configuracion-backup-drive.spec.ts` (`POS_DRIVE=falso`): conectar con PIN → se ve `FALS-OK12` y la URL → «Conectada»; Z con frase → backup «Subido» en la lista; Z con el falso sin red (inyección) → «Pendiente», luego «Subido»; Reintentar tras «Drive lleno»; Desconectar con PIN. Todo con mouse (ADR 0028), PIN malo muestra el rechazo | RF-25, CP-19, escenario @PC-4 | `frontend/e2e/configuracion-backup-drive.spec.ts` |

### Cobertura
| ID | Pruebas |
| :--- | :--- |
| RF-25 | A (todas), C subidor y API, D e2e |
| RN-07 | `TestRegistrarBackup_*`, `TestCerrarZ_*`, `TestZ_SinInternet_Offline_CP19` |
| RNF-04 | `TestConectar_OK_SecretosCifradosConAAD`, `TestSecretos_NuncaEnLogsNiAPI`, `TestCliente_TokenSoloEnAuthorization` |
| CP-19 | `TestZ_SinInternet_Offline_CP19`, `TestSubidor_VuelveInternet_Sube_CP19`, `TestRestauracionDePrueba_ConArchivoDelFalso_CP19`, e2e |
| @PC-4 «Backup del Cierre Z en Drive» | las tres anteriores y el e2e (con y sin internet) |

### Tandas y rojo esperado
- Orden: **A** (dominio) → **B** (adaptador google) → **C** (migración, servicio, API) → **D** (frontend, parte b).
- Deben fallar primero, por función o tipo inexistente (el motivo correcto en F3 es compilación contra stubs mínimos, avisados): `TestClasificar_ErroresDrive`, `TestEsperaSubida`, `TestTransicionesSubida` (A), y `TestMigracion0033_TablasYTriggers` y `TestSoloAgregar_Backup` (no existe `0033`). Con stub, rojo por aserción: `TestSubidor_IDGuardadoAntesDeSubir`, `TestSubidor_409_ConfirmaConFilesGet`, `TestSecretos_NuncaEnLogsNiAPI`, `TestZ_SinInternet_Offline_CP19`.
- Rojo ya hoy sin stubs: `TestCerrarZ_SinFrase_LlamaAlGancho` (el Z solo llama al gancho si `frase != ""`) y `TestConfig_POS_DRIVE`.
- Nunca deben quedar verdes por accidente: `TestRestauracionDePrueba_ConArchivoDelFalso_CP19` (con frase mala debe fallar) y `TestSecretos_NuncaEnLogsNiAPI` (con un secreto sembrado que sí debe detectar).

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e` (parte b).
- Criterio manual para el Dueño: [Persona] según `persona.md`: crear el proyecto y el cliente TV, conectar, hacer un Z con internet y otro sin internet, ver «Subido» después, bajar el archivo de Drive y restaurarlo con `restaurar-backup`.

## Decisiones
- **ADR 0051:** device flow + cliente TV; credenciales del Dueño cifradas; `POS_DRIVE`; las 3 tablas; worker propio en lugar del outbox; IDs con `generateIds` y sesión en memoria; política de reintentos; PIN y auditoría; Z sin frase con rastro; hosts.
- **`CLAUDE.md`:** Stack (Drive con `net/http`, sin SDK, `POS_DRIVE`), Red (los dos hosts y cuándo), `make dev` con `POS_DRIVE=falso`, Arquitectura (la cola de Drive no usa el outbox).
- Propuestas al documento maestro: ninguna (RF-25, RN-07 y HU-06 alcanzan).
- Dependencias nuevas: ninguna (`math/rand/v2` para el azar).

## Revisores previstos
revisor-alcance, revisor-seguridad, revisor-datos, revisor-pruebas (riesgo alto: migración, secretos), revisor-caja (sección de Configuración y mensajes), verificador.

## Fuera de alcance
- Aviso «El último backup no se subió a Drive», salud y WhatsApp (T-PC4-04).
- Retención o borrado en Drive (va a `docs/ideas.md`).
- Bajar desde Drive en la interfaz (T-PC4-06 / validación final).
- Subir los backups de `crear-backup` y de RF-74.

## Riesgos
- `sha256Checksum` en `files.get` es un supuesto sin probar contra Drive real. Si no viene, se compara con `size` y `appProperties.sha256`.
- Un ID de `generateIds` usado con otro cliente: se cubre limpiando los IDs al cambiar de `client_id`.
- Una base restaurada en otra PC trae filas con archivos que no existen ahí → `archivo_faltante`. T-PC4-04 no debe alarmar por backups de antes de la restauración.
- Tope de 100 refresh tokens por cliente: «Conectar» estando conectado pide confirmación.
- Modo «Testing» = token de 7 días: `persona.md` exige «Personal» o «In production», y `invalid_grant` se ve como «Hay que volver a conectar».
- `Configuracion.svelte` puede chocar con tandas futuras de T-DIS-01: el cambio es una línea de montaje.
- Descartadas:
  - manejador en el outbox (traba el worker único);
  - loopback + PKCE (pide navegador y puerto en el kiosco);
  - SDK de Google (dependencia nueva);
  - guardar la URL de sesión (es una credencial de subida y vence a la semana);
  - subida simple o multipart (sin reanudar).
