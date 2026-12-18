# 0051 — Backup a Google Drive: device flow con `drive.file`, cola propia y reintentos

- Estado: aceptada (2026-12-12), parte (a) backend; la pantalla de Configuración ya está programada (parte b, T-PC4-03)
- Tarea: T-PC4-03
- Requisitos: RF-25, RN-07, RNF-04, RN-21, RF-75 (aviso de backup fallido, en la parte b), CP-19, HU-06 `@PC-4`

## Contexto
RF-25 y RN-07 piden que el backup cifrado del Cierre Z también se suba a Google Drive (alcance `drive.file`), y que sin internet quede en cola hasta volver. El backup local (`VACUUM INTO` cifrado con la frase del Dueño) ya existe desde PC-1. El Dueño no tiene una PC con navegador en el mostrador ni quiere pegar tokens a mano, así que la conexión tiene que hacerse desde el celular, con un código. El documento maestro no dice cómo se autoriza, cómo se guarda el token ni cómo se reintenta: eso se decide acá.

Restricciones que vienen de `CLAUDE.md`: el cierre no llama a servicios externos dentro de una transacción; el outbox entrega al menos una vez y se usa para efectos de `VentaConfirmada`; los secretos van cifrados con AAD; las tablas de registro son de solo agregado; las migraciones son solo hacia adelante.

## Opciones
### Autorización
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. OAuth device flow (cliente «TVs and Limited Input devices»), scope `drive.file` | Sin navegador ni redirección local; el Dueño confirma con el celular; `drive.file` solo ve los archivos que crea la app | Hay que sondear a Google hasta que autorice; el código vence |
| B. Redirección a un puerto local con navegador | Flujo clásico | El backend escucha solo en `127.0.0.1` y la PC del local no tiene navegador a mano; más piezas |
| C. Pegar un refresh token a mano | Nada que implementar | Tokens en el portapapeles y en el historial; viola «secretos nunca en logs ni en el repositorio» |

### Cola de subidas
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Cola propia `backup_subida`, un proceso que la drena | Estado por archivo (PENDIENTE, SUBIENDO, SUBIDO, ERROR), espera por intento, ID remoto guardado, orden de la más nueva | Un worker más |
| B. Outbox | Ya existe y entrega al menos una vez | Nace de `VentaConfirmada` y el Z no es una venta; no guarda ID remoto ni espera por intento; mezclaría la política de reintentos de ARCA |

## Decisión
1. **Device flow.** Cliente OAuth tipo «TVs and Limited Input devices» (el que habilita el device flow de Google), scope `drive.file`. Sin SDK: `net/http` contra `oauth2.googleapis.com` (`/device/code`, `/token`, `/revoke`) y `www.googleapis.com` (API v3 y subida). Cliente sin redirecciones, User-Agent `POS-Almacen/<versión>`, 10 s por pedido, 2 min por trozo y lectura acotada a 1 MiB. La `verification_url` debe ser `https` con host `google.com` o `*.google.com` y puerto vacío o 443; si no, se rechaza.
2. **Secretos.** `client_id`, `client_secret` y `refresh_token` van cifrados con la clave de datos (AES-256-GCM) y AAD `drive.client_id`, `drive.client_secret` y `drive.refresh_token`: copiar una fila a otra no la descifra (RNF-04). Los tipos que los llevan usan `registro.Secreto` y redactan en `String`, `GoString` y `LogValue`. La API nunca devuelve secretos. El access token vive solo en memoria y se renueva 60 s antes de vencer.
3. **PIN.** `Conectar` y `Desconectar` piden el PIN del Dueño (configuración, RN-21). El sondeo, el completado y el refresco del token no lo piden. **Decisión a revisar:** el PIN se valida al empezar `Conectar`, así que la ventana para terminar en Google dura lo que dura el código del device flow (`expires_in`, suele ser 30 min). Si el Dueño quiere PIN también al completar, hay que cambiar `sondearCurso`.
4. **Reintentar sin PIN.** `POST /api/backups/{id}/reintentar` pasa ERROR a PENDIENTE sin PIN: no cambia configuración ni datos, y vuelve a subir el mismo archivo. RN-21 no lo lista.
5. **Cola propia, no outbox.** `backup_subida` tiene una fila por backup `CREADO` (el trigger rechaza otros). La subida corre de a una (candado de pasada), la más nueva primero, con espera por intento. Ver opciones.
6. **ID remoto antes de subir.** Se pide con `files.generateIds` y se guarda en `backup_subida.drive_file_id` antes de iniciar la subida. Un reintento o un reinicio usa ese mismo ID. Migración 0034: el `drive_file_id` solo vuelve a NULL en PENDIENTE o ERROR, nunca con una subida en SUBIENDO. Si Drive responde «ya existe» (409), se confirma por tamaño y sha256 en vez de volver a subir.
7. **Subida resumable en trozos de 8 MiB** (`dominio.TamanoTrozo`). La URL de sesión tiene que estar en el host de `APIURL`. Si un trozo no avanza (`Recibido <= desde`), la subida termina en ERROR `rechazado`. Se confirma SUBIDO solo si el tamaño y el sha256 coinciden con el backup local (`archivo_alterado` si no; `archivo_faltante` si el archivo no está).
8. **Backoff.** `EsperaSubida(n) = 30 s × 2^(n−1)`, tope 30 min, jitter ±20 % en enteros; `Retry-After` acotado a 1 h. Clasificación: `sin_red`, `limite` (429) y `servidor` (5xx) se reintentan; `drive_lleno` y `rechazado` (y todo error no tipado) van a ERROR; un 401 refresca el token una vez y, si vuelve a fallar, pasa a REAUTORIZAR. **No hay tope de intentos:** un reintentable sigue en la cola hasta subir o hasta desconectar. Se anota en `docs/ideas.md`.
9. **REAUTORIZAR.** `drive_conexion` pasa a REAUTORIZAR, el subidor se detiene sin gastar intentos y las filas PENDIENTE quedan. Volver a conectar (con PIN) las retoma con el mismo ID y la misma carpeta.
10. **Carpeta «POS Backups» fuera de la transacción de conexión.** Crearla necesita el token, y no se llama a Google dentro de una tx. Si falla al conectar, la conexión queda CONECTADA y el subidor la reintenta antes de subir. Un 404 al iniciar significa carpeta borrada: se crea otra una vez. Un 404 al subir o consultar significa sesión perdida: se recomienza con el mismo ID.
11. **`Deps.InvalidarToken`.** Hook opcional del servicio que descarta el access token cacheado al conectar, al desconectar y ante REAUTORIZAR. El servicio no conoce el adaptador.
12. **Cambio de cliente.** Si al conectar cambia el `client_id`, se limpian los IDs de las filas PENDIENTE o ERROR, las sesiones y el token. Se toma la pasada antes de limpiar, así una subida en vuelo no deja una fila trabada.
13. **Cierre Z.** `RegistrarBackup` inserta el `backup` en la transacción del cierre y, si Drive está CONECTADA o REAUTORIZAR, también la fila de la cola. **Con Drive DESCONECTADA no se crea fila de subida.** Nunca llama a Drive. Al reconectar, esos backups **no** se reencolan: **decisión a revisar**. Hoy no hay forma de subirlos desde la pantalla (`Reintentar` busca una fila de subida que no existe). Ver `docs/ideas.md`.
14. **Migraciones.** `0033_backup_drive.sql` (commit 453ca2e) crea `backup`, `backup_subida` y `drive_conexion`. `0034_backup_id_inmutable.sql` (commit 1db97a7) reemplaza el trigger `backup_subida_id_inmutable` hacia adelante: 0033 ya estaba commiteada y no se edita.
15. **Tablas que el maestro 7.2 no tiene.** El documento no modela el registro de cada backup ni la cola; RF-25 y RN-07 solo lo mencionan. `backup` es un registro de solo agregado (`UNIQUE(turno_id)`, sin reemplazo), `backup_subida` es la cola técnica y `drive_conexion` es configuración de fila única. **Se propone en `docs/propuestas/0036-modelo-backup-drive.md`** y no se edita el maestro. El código sigue la propuesta hasta que el Dueño decida (mismo criterio que 0035).
16. **`backup_subida` no es una quinta máquina de estados.** Sus cuatro estados son una columna, con sus transiciones en `dominio/subida.go`, igual que `PEDIDO_PROVEEDOR` y `NOTA_TURNO` (7.2). Como `CLAUDE.md` pide actualizar el diagrama para agregar estados, la propuesta 0036 también lo aclara en 7.4.
17. **Modo falso.** `POS_DRIVE=google` (por defecto) o `falso`; cualquier otro valor corta el arranque. `make dev` y e2e usan `falso` (`internal/backups/adaptadores/falso`, determinista, con fallas inyectables). Las pruebas de `google` usan `httptest`; ninguna prueba toca Google real.

## Consecuencias
- Cambios en `CLAUDE.md`: sí. Stack/Backend (Drive, sin SDK, AAD), Red (qué host y cuándo), Pruebas (nunca Google real) y `make dev` (`POS_DRIVE=falso`). Hay que regenerar con `python3 scripts/agentes/generar.py`.
- El documento maestro sigue sin las tablas de backup hasta que se apruebe la propuesta 0036.
- Sin teclas nuevas en esta parte. La pantalla de Configuración y el aviso de RF-75 llegan en la parte (b).
- **Nota para T-PC4-04:** un Z con Drive desconectada no crea fila de subida. La pantalla tiene que distinguir «sin Drive» (estado de la conexión) de «pendiente» (fila PENDIENTE); no puede inferir el estado de Drive a partir de la subida.
- Sin tope de intentos: un backup que nunca sube sigue en la cola con espera de hasta 30 min.

## Cómo se revierte
- Quitar el cableado de `cmd/server/drive.go` y los endpoints `/api/backups/drive*`. Las tablas quedan (solo agregado, RF-74): no se borran con una migración hacia atrás.
- Para cambiar el flujo de autorización, reemplazar `adaptadores/google/oauth.go` sin tocar el puerto `AutorizacionDrive`.
- Para cambiar el modelo de cola, nueva migración hacia adelante; nunca editar 0033 ni 0034.
