# Investigación: subida de backups cifrados a Google Drive (T-PC4-03)

Consultado el 2026-12-12. Solo documentación oficial de Google. Sin credenciales ni llamadas reales.

## Recomendación

1. **Flujo de autorización: device authorization** (`drive.file` está permitido). Es el que mejor calza con una PC kiosco: el Dueño ve un código en pantalla y lo ingresa desde el celular. No hace falta navegador local ni servidor loopback. Alternativa si Google cambiara la lista: loopback + PKCE (sección 1).
2. **Tipo de cliente**: "TVs and Limited Input devices". Su `client_secret` hay que mandarlo al sondear el device code. Google lo trata como no confidencial para este tipo de cliente, pero igual **no va al repo**: va cifrado en la clave de datos, como los demás secretos.
3. **Proyecto de Google Cloud en modo "Personal"** (autoriza solo a la cuenta que lo creó, sin verificación, sin tope de usuarios y sin vencimiento de 7 días). Si la consola no ofrece "Personal", usar External y **publicar a "In production"**. `drive.file` es no sensible, así que no exige verificación sensible.
4. **Subida**: resumable siempre (un archivo de backup cifrado supera los 5 MB), con ID de archivo generado por `files.generateIds` y guardado antes de subir. Un reintento que ya se había aplicado devuelve 409 y no duplica.
5. **Carpeta**: una carpeta creada por la app (`POS Backups`), con ID generado y guardado en la base.
6. **Reintentos**: 429, 5xx y 403 `rateLimitExceeded` / `userRateLimitExceeded` con backoff exponencial. 401 se resuelve refrescando el token. `invalid_grant` al refrescar significa "reautorizar", y la caja avisa sin trabarse.

## 1. ¿Device flow permite `drive.file`?

**Sí.** La página de dispositivos de entrada limitada dice que el flujo solo admite estos alcances: `email`, `openid`, `profile`, `drive.appdata`, `drive.file`, `youtube` y `youtube.readonly`.

- `drive.file` está clasificado como **no sensible** (el nivel más bajo). Da acceso solo a los archivos que la app creó o que el usuario le abrió.
- `drive.appdata` también se admite en este flujo, pero esconde los archivos en una carpeta oculta que el Dueño no ve. No sirve si queremos que pueda encontrar sus backups.

Alternativa (loopback + PKCE para app de escritorio):
- Autorizar en `https://accounts.google.com/o/oauth2/v2/auth` con `redirect_uri=http://127.0.0.1:<puerto>`, `response_type=code`, `scope`, `code_challenge`, `code_challenge_method=S256` y `state`.
- Canjear en `https://oauth2.googleapis.com/token`.
- Exige abrir un navegador en la misma PC y un servidor HTTP temporal. Es más incómodo en un kiosco.

## 2. Endpoints, parámetros y respuestas

**Device flow**

| Paso | Petición | Respuesta |
|---|---|---|
| Pedir código | `POST https://oauth2.googleapis.com/device/code` con `client_id` y `scope=https://www.googleapis.com/auth/drive.file` | `device_code`, `user_code`, `verification_url`, `expires_in`, `interval` |
| Sondear | `POST https://oauth2.googleapis.com/token` con `client_id`, `client_secret`, `device_code` y `grant_type=urn:ietf:params:oauth:grant-type:device_code` | OK: `access_token`, `expires_in`, `refresh_token`, `scope`, `token_type=Bearer` |

Errores al sondear:
- `authorization_pending` (HTTP 428): seguir esperando.
- `slow_down` (403): sondear más espaciado.
- `access_denied` (403): el usuario rechazó.
- `invalid_grant`, `invalid_client` (401), `unsupported_grant_type`, `admin_policy_enforced`, `org_internal`.
- En `device/code`, 403 `rate_limit_exceeded`: esperar y reintentar más tarde.

**Refrescar**: `POST https://oauth2.googleapis.com/token` con `client_id`, `grant_type=refresh_token`, `refresh_token` y opcionalmente `client_secret`. Devuelve un `access_token` nuevo y `expires_in`. El `refresh_token` no cambia. Los tokens de acceso duran alrededor de 1 hora (dato conocido, la página no lo repite).

**Revocar**: `POST https://oauth2.googleapis.com/revoke` con `token` (de acceso o de refresco). 200 es éxito, 400 es error. Revocar un token de acceso revoca también su refresh token. Documentación: la revocación puede tardar en hacer efecto, y la página advierte que quita los alcances de todo el proyecto, no solo del cliente.

**Vencimientos del refresh token** (página de OAuth 2.0): el Dueño quitó el acceso, 6 meses sin usarlo, superar el tope de tokens vivos (100 por cuenta y cliente: crear uno nuevo anula el más viejo), restricción de un administrador, y 7 días si el proyecto está en "Testing" con pantalla externa.
- Un reinicio del tope se puede dar si se hace "Conectar" muchas veces: no reautorizar de más.
- Con backups diarios el token se usa todos los días y la inactividad de 6 meses no aplica.

## 3. Subida

Endpoint: `https://www.googleapis.com/upload/drive/v3/files?uploadType=...`

| Tipo | Tamaño | Cuándo |
|---|---|---|
| simple / multipart | hasta 5 MB | archivos chicos |
| resumable | más de 5 MB (sirve para cualquier tamaño, con un pedido extra) | archivos grandes o redes inestables |

Resumable:
1. `POST ...?uploadType=resumable` con los metadatos en JSON y, opcionalmente, `X-Upload-Content-Type` y `X-Upload-Content-Length`. El cuerpo de respuesta viene vacío y la URL de sesión llega en el encabezado `Location`. **Vence a la semana.**
2. `PUT` a esa URL con el archivo entero, o en trozos múltiplos de 256 KiB (salvo el último) con `Content-Range`. 308 = trozo recibido. 200/201 = terminó.
3. Para retomar: `PUT` vacío con `Content-Range: bytes */TOTAL`. Un 308 trae `Range` con lo recibido. 404 = la sesión venció y hay que empezar de nuevo. Otro 4xx = reiniciar. 5xx = reintentar o retomar.

Tamaño esperado: una base SQLite chica o mediana, comprimida y cifrada, debería quedar entre pocos MB y decenas de MB. Resumable en trozos de 8 MiB (múltiplo de 256 KiB) es razonable. La guía de subidas **no** confirmó en este pedido el máximo de 5 TB: no es relevante para el caso.

**Evitar duplicados al reintentar**

Opción A (recomendada): ID generado.
- `GET https://www.googleapis.com/drive/v3/files/generateIds?count=N` devuelve `ids[]`. Alcances admitidos: `drive`, `drive.appdata`, `drive.file`. Por defecto devuelve 10, máximo 1000.
- Se manda el ID en el campo `id` de los metadatos al crear. Según la guía de creación, si la creación con ese ID ya tuvo éxito, reintentarla devuelve `409 Conflict` y **no se crea un duplicado**. Eso hace los reintentos seguros.
- Las carpetas también admiten ID generado.
- Guardar el ID en la tabla de la cola de subidas antes del primer intento. Un 409 en un reintento se trata como "ya está subido": se confirma con `files.get` (id, size, appProperties).

Opción B (refuerzo): buscar antes de subir con `files.list` y `q = "'<carpeta>' in parents and name = '<nombre>' and trashed = false"`, o bien `appProperties has { key='backup_id' and value='<uuid>' }`. Las `appProperties` son privadas de la app y sirven para guardar el hash o el UUID del backup. Paginar con `nextPageToken`. Con `drive.file` la búsqueda solo ve archivos creados por la app, lo cual conviene.

Limitaciones a tener en cuenta:
- Un 409 no distingue entre "subida completa" y "creación parcial": confirmar siempre con `files.get`.
- Si Drive recibió el archivo pero la respuesta se perdió, la opción A cubre el caso sin buscar.

## 4. Testing vs In production

- **Testing** (pantalla de consentimiento externa): hasta 100 usuarios de prueba, y las autorizaciones y **refresh tokens vencen a los 7 días**. Las excepciones son solo los alcances de nombre/email/perfil/openid. **`drive.file` no está exento.** Un backup nocturno dejaría de andar a la semana.
- **In production**: sin vencimiento de 7 días. Para un alcance no sensible como `drive.file`, el Dueño puede ver la pantalla "app no verificada", y esa pantalla cuenta contra el tope de 100 usuarios nuevos solo cuando se piden alcances sensibles o restringidos sin verificar. Para `drive.file` no aplica. Para uso personal con una sola cuenta no hay problema práctico.
- **Modo Personal** (nuevo en la consola): limita la autorización a la cuenta que creó el proyecto, sin verificación, sin tope de usuarios, sin vencimiento de 7 días y sin pantalla de "no verificada". Se elige **al crear el proyecto** y no se puede cambiar después. Si el Dueño crea el proyecto con su cuenta, es la opción más limpia.
- Además hay vencimientos que no dependen del modo: revocación manual, 6 meses sin uso, tope de 100 tokens por cliente.

Implicancia para el POS: la pantalla de configuración tiene que mostrar el estado de la conexión («Conectada», «Hay que volver a conectar»), y un `invalid_grant` al refrescar marca la cuenta como "reautorizar" sin reintentar a ciegas. El resto del sistema (backup local) sigue andando sin internet.

## 5. ¿`client_secret` es obligatorio?

- **Device flow**: sí, la tabla de parámetros del sondeo lo exige. En refrescar es opcional.
- **Loopback + PKCE (escritorio)**: opcional en el canje y en refrescar. La página recomienda PKCE para todos los pedidos de código.
- Revocar: no lleva ni `client_id` ni secret, solo el token.
- Para clientes de dispositivos y escritorio, Google lo considera no confidencial, pero tratarlo como secreto: va cifrado con la clave de datos, nunca en el repo ni en logs.

## 6. Códigos de error y reintentos

| Código | Motivo | ¿Reintentar? |
|---|---|---|
| 403 | `rateLimitExceeded`, `userRateLimitExceeded` | Sí, con backoff exponencial |
| 429 | `rateLimitExceeded` | Sí, con backoff exponencial |
| 500, 502, 503, 504 | error del servidor | Sí, con backoff exponencial |
| 401 | `authError` | No con backoff: refrescar el access token; si falla, reautorizar |
| 403 | `storageQuotaExceeded` | No: avisar al Dueño (Drive lleno) |
| 404 | `notFound` | No: en subida resumable significa sesión vencida (empezar de nuevo); con un ID de carpeta guardado, revisar que no la hayan borrado |
| 409 | ID ya usado | No es error: la subida ya había sido aplicada, confirmar con `files.get` |

La guía no fija intervalos ni jitter ni máximo de intentos. Sugerencia propia (no oficial): 1 s, 2 s, 4 s … tope 60 s, con jitter, y un tope de tiempo total por backup; si se agota, queda pendiente en la cola para el próximo ciclo. Respetar `Retry-After` si viene.

## Diferencias con el documento maestro y las skills

No se leyó el documento maestro en este pedido (sin acceso a una sección específica de Drive en las skills de la lista). El CLAUDE.md lista Google Drive como puerto (con adaptador real y falso), sin detalle de flujo. Ninguna contradicción detectada.

## Impacto en la tarea

- Puerto `Drive` con adaptador real (`net/http`, sin SDK) y falso. Variable de entorno análoga a `POS_MP` (p. ej. `POS_DRIVE`: real o falso). El falso escribe en una carpeta temporal.
- Guardar cifrados con la clave de datos y AAD propio: `client_secret`, `refresh_token`, `drive.carpeta_id`. Nunca tokens en logs.
- Nueva dependencia de red saliente: `oauth2.googleapis.com`, `accounts.google.com` (solo si se usara loopback) y `www.googleapis.com`. Hay que anotarlo en la regla "Red" de CLAUDE.md y en un ADR, con aprobación del Dueño.
- El Dueño debe crear el proyecto de Google Cloud y el cliente OAuth. Es un paso manual **[Persona]**, y esas credenciales nunca entran al repositorio ni a `make test`. Las pruebas usan `httptest` y el adaptador falso.
- Cola de subida idempotente: tabla con `backup_id`, `drive_file_id` (de `generateIds`), estado y `session_uri` opcional. Primero se guarda el ID, después se sube, y un 409 se confirma con `files.get`.

## Fuentes

- [OAuth 2.0 for TV and Limited-Input Device Applications](https://developers.google.com/identity/protocols/oauth2/limited-input-device) — 2026-12-12
- [OAuth 2.0 for Mobile & Desktop Apps (loopback + PKCE)](https://developers.google.com/identity/protocols/oauth2/native-app) — 2026-12-12
- [Using OAuth 2.0 to Access Google APIs (vencimiento de refresh tokens)](https://developers.google.com/identity/protocols/oauth2#expiration) — 2026-12-12
- [Choose Google Drive API scopes](https://developers.google.com/workspace/drive/api/guides/api-specific-auth) — 2026-12-12
- [Manage file uploads (simple, multipart, resumable)](https://developers.google.com/workspace/drive/api/guides/manage-uploads) — 2026-12-12
- [files.generateIds](https://developers.google.com/workspace/drive/api/reference/rest/v3/files/generateIds) — 2026-12-12
- [Create files and folders (IDs propios y 409)](https://developers.google.com/workspace/drive/api/guides/create-file) — 2026-12-12
- [Search for files and folders (sintaxis de q)](https://developers.google.com/workspace/drive/api/guides/search-files) — 2026-12-12
- [Resolve errors](https://developers.google.com/workspace/drive/api/guides/handle-errors) — 2026-12-12
- [Manage App Audience (Testing, In production, Personal)](https://support.google.com/cloud/answer/15549945) — 2026-12-12
