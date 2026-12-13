# Implementación — T-PC4-03 (parte a, backend)

Todas las pruebas citan `RF-25 RN-07 CP-19 @PC-4 HU-06`. SQLite en `t.TempDir()`, Drive falso, reloj falso, sin `Sleep`.

## Tandas A a C2 (resumen)
- **A, dominio** (`backups/dominio`): `Clasificar` (errores envueltos; un error no tipado = fallar con `rechazado`, no se reintenta a ciegas), `EsperaSubida` (30 s × 2^(n−1), tope 30 min, jitter ±20 % en enteros, `Retry-After` acotado a 1 h), `Transicion` (4 estados, `SUBIDO` final, `ERROR` solo por reintento manual), `NombreRemoto` (fecha AR con `FixedZone(-3h)`), lista cerrada de 7 códigos de error.
- **B, adaptador `google`**: cliente sin redirecciones (User-Agent `POS-Almacen/<versión>`, 10 s por pedido, 2 min por trozo, lectura acotada a 1 MiB; una falla de red nunca envuelve el error original porque trae la URL de sesión). OAuth device flow con scope `drive.file`; `client_secret` solo en sondeo y refresco. `FuenteToken` cachea el access token y lo renueva 60 s antes. Subida resumable en trozos de 8 MiB; la sesión debe estar en el host de `APIURL`. 401 = invalidar y reintentar una vez; 403 por motivo.
- **C1, base**: migración `0033_backup_drive.sql` (3 tablas STRICT, CHECK de fechas y de estados, triggers de solo agregado, `backup_sin_reemplazo`), repositorios sin estado, secretos con AAD `drive.client_id|client_secret|refresh_token`, falso completo, `POS_DRIVE` (`google` o `falso`), gancho del Z también con frase vacía.
- **C2, servicio y API**: `conexion.go` (Conectar con PIN, sondeo, completar en una tx, Desconectar con revocación best-effort), `subidor.go` (una subida a la vez, la más nueva primero, ID guardado antes de subir, confirmación por tamaño y sha256, backoff, `REAUTORIZAR` sin gastar intentos), 6 endpoints que nunca devuelven secretos, cableado en `cmd/server` (tick de 1 min, parada ordenada), `POS_DRIVE=falso` en Makefile, e2e y CI.

### Desvíos del plan (tandas A a C2)
1. Carpeta de Drive creada después de la tx de conexión (necesita el token; no se llama a Google dentro de una tx). Si falla, queda conectada y el subidor reintenta antes de subir.
2. `Deps.InvalidarToken` (nuevo, opcional): descarta el access token cacheado al conectar, desconectar y ante `REAUTORIZAR`.
3. Falso: `PerderSesion()` sin sesiones abiertas pierde la próxima que se abra (lo exige `TestSubidor_ReinicioANivelSubida`).
4. Pruebas preexistentes tocadas por error evidente: `config_test.go` (default `Drive: google`), `migrations/esquema_test.go` (3 tablas), `conexion_test.go` (`SinRed(false)` antes de reconectar), `main_test.go` (`POS_DRIVE=falso`), `dominio/subida_test.go` (SA1024).
5. Un 401 persistente = `REAUTORIZAR`. Un 404 al iniciar = carpeta borrada (se crea otra, una vez); al subir o consultar = sesión perdida (se recomienza con el mismo ID).
6. Si un trozo devuelve `Recibido <= desde`, se corta con `rechazado`.

## Corrección de la revisión (04-revision.md, hallazgos 1 a 5 y 7 a 9)
Rojo primero con pruebas nuevas, después la corrección. Los hallazgos 6, 10 y los diferidos quedan fuera (ADR en la parte b).

| # | Qué se hizo | Prueba (rojo antes) |
| :-- | :-- | :-- |
| 1 | `completar` toma `s.pasada` antes de la tx (espera a que termine una subida en vuelo), limpia `s.sesiones` y el token al cambiar de `client_id`. `LimpiarIDsPendientes` solo toca PENDIENTE y ERROR. Migración 0033 editada (no está mergeada ni en uso): el trigger `backup_subida_id_inmutable` solo deja volver a NULL el `drive_file_id` en PENDIENTE o ERROR. | `TestConectar_OtroClientID_DuranteSubida_NoTrabaLaFila` (CHECK de `SUBIDO` al cerrar) y `TestSoloAgregar_Backup_ReplaceYSubiendo` |
| 2 | Los UPDATE de cierre (`MarcarSubido`, `ProgramarReintento`, `MarcarError`, `SoltarSinGastar`, `GuardarDriveFileID`) exigen 1 fila afectada con el estado esperado en el WHERE; si no, `dominio.ErrSubidaCambio`. | `TestRepositorio_CierreExigeEstadoEsperado` |
| 3 | `resolver` reintenta el cierre una vez; `ProcesarSiguiente` barre al empezar las SUBIENDO con `ultimo_intento_en` anterior a `LimiteSubiendo` (10 min; con la pasada tomada, toda SUBIENDO vieja es huérfana) y las vuelve a PENDIENTE (el ID se conserva, el 409 confirma). El error de `SoltarSinGastar` ya no se ignora. | `TestSubidor_FallaElCierre_BarridoDeSubiendoViejas`, `TestSubidor_FallaElCierreUnaVez_SeReintenta` |
| 4 | Prueba con un Drive que devuelve `Recibido` sin avanzar: termina en ERROR `rechazado` con un solo `SubirTrozo`. | `TestSubidor_DriveNoAvanza_ErrorRechazado` (ya pasaba: la guarda existía; la prueba mata la mutación que la quitaba) |
| 5 | `ClientSecret`, `DeviceCode`, `AccessToken`, `RefreshToken` y `enCurso.deviceCode` pasan a `registro.Secreto`; `ClienteOAuth`, `CodigoDispositivo`, `TokensDrive`, `AccesoDrive` y `enCurso` tienen `String`, `GoString` y `LogValue` redactados. | `TestCredenciales_NoSeFormatean` |
| 7 | Validación de `verification_url`: https y host `google.com` o `*.google.com`, si no `ErrRechazado`. Ver 1 para el cambio de `client_id`. | `TestOAuth_PedirCodigo_URLDeVerificacionInvalida` |
| 8 | En `resolver`, `context.Canceled` y `DeadlineExceeded` se evalúan antes que `errInterno`. REPLACE sobre `backup_subida`: ya lo corta `recursive_triggers` (PRAGMA del escritor); queda con prueba. | `TestSoloAgregar_Backup_ReplaceYSubiendo` |
| 9 | `rutas.go` (caso por defecto) loguea `motivo(err)` y no el texto del error. | sin prueba propia (cubierto por `TestSecretos_NuncaEnLogsNiAPI`) |

Pruebas existentes tocadas solo por el cambio de tipo: `falso/drive_test.go` (conversiones `string(c.DeviceCode)`).
Desvío: `RecuperarSubiendoViejas` es un método nuevo del puerto `Repositorio`. El barrido usa 10 min por criterio propio (el encargo no fijaba el valor).

Resultado: `cd backend && go test ./... && go vet ./... && go tool staticcheck ./...` (ver el cierre del encargo). Pendiente de la parte (b): frontend, ADR 0051, `persona.md`, `CLAUDE.md`, `CHANGELOG`, `docs/ideas.md`.

## Ronda 2
- `completar` guarda secretos + CONECTADA + auditoría sin tomar la pasada; después, con la pasada, limpia IDs PENDIENTE/ERROR, sesiones y token, y asegura la carpeta. Prueba: `TestConectar_ConSubidaEnVuelo_GuardaSinEsperar`.
- `urlDeGoogle` exige puerto vacío o 443 (caso `:8443` en `TestOAuth_PedirCodigo_URLDeVerificacionInvalida`).
- `FuenteToken.token` es `registro.Secreto`.
- `vaciar` loguea `motivo(err)`; comentario en `resolver` sobre `ErrSubidaCambio` en `MarcarSubido`.
- `Correr`: con `context.Canceled`, `resolver` suelta sin gastar intento y devuelve nil; `vaciar` corta por `ctx.Err()`. Sin cambios.
