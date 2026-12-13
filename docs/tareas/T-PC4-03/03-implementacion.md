# Implementación — T-PC4-03 (parte a, backend)

Todas las pruebas citan `RF-25 RN-07 CP-19 @PC-4 HU-06`. SQLite en `t.TempDir()`, Drive falso, reloj falso, sin `Sleep`. Decisiones: `docs/decisiones/0051-backup-google-drive.md`.

## Tandas A a C2 (resumen)
- **A, dominio** (`backups/dominio`): `Clasificar` (un error no tipado = `rechazado`, no se reintenta a ciegas), `EsperaSubida` (30 s × 2^(n−1), tope 30 min, jitter ±20 %, `Retry-After` acotado a 1 h), `Transicion` (4 estados, `SUBIDO` final), `NombreRemoto` (fecha AR), 7 códigos de error cerrados.
- **B, adaptador `google`**: cliente sin redirecciones, 10 s por pedido, 2 min por trozo, lectura acotada a 1 MiB. Device flow con `drive.file`; `client_secret` solo en sondeo y refresco. Access token cacheado y renovado 60 s antes. Subida resumable de 8 MiB; la sesión debe estar en el host de `APIURL`. 401 = invalidar y reintentar una vez.
- **C1, base**: `0033_backup_drive.sql` (3 tablas STRICT, CHECK de fechas y estados, solo agregado), repositorios sin estado, secretos con AAD `drive.client_id|client_secret|refresh_token`, falso completo, `POS_DRIVE`.
- **C2, servicio y API**: `conexion.go` (Conectar con PIN, sondeo, completar en una tx, Desconectar con revocación best-effort), `subidor.go` (una subida a la vez, la más nueva primero, ID guardado antes de subir, confirmación por tamaño y sha256, backoff, `REAUTORIZAR` sin gastar intentos), 6 endpoints sin secretos, cableado en `cmd/server` (tick de 1 min), `POS_DRIVE=falso` en Makefile, e2e y CI.

### Desvíos del plan
1. Carpeta de Drive creada después de la tx de conexión (necesita el token). Si falla, queda conectada y el subidor la reintenta antes de subir.
2. `Deps.InvalidarToken` (nuevo, opcional): descarta el access token al conectar, desconectar y ante `REAUTORIZAR`.
3. Falso: `PerderSesion()` sin sesiones abiertas pierde la próxima que se abra (lo exige `TestSubidor_ReinicioANivelSubida`).
4. Pruebas preexistentes tocadas por error evidente: `config_test.go` (default `Drive: google`), `migrations/esquema_test.go` (3 tablas), `conexion_test.go`, `main_test.go` (`POS_DRIVE=falso`), `dominio/subida_test.go` (SA1024).
5. Un 401 persistente = `REAUTORIZAR`. Un 404 al iniciar = carpeta borrada (se crea otra, una vez); al subir o consultar = sesión perdida (se recomienza con el mismo ID).
6. Si un trozo devuelve `Recibido <= desde`, se corta con `rechazado`.

## Corrección de la revisión (04-revision.md, hallazgos 1 a 5 y 7 a 9)
Rojo primero con pruebas nuevas, después la corrección. El hallazgo 6 (PIN de ~30 min) queda documentado en ADR 0051, decisión 3. Los diferidos siguen en 04-revision.md.

| # | Qué se hizo | Prueba (rojo antes) |
| :-- | :-- | :-- |
| 1 | `completar` toma `s.pasada` antes de limpiar IDs, sesiones y token al cambiar de `client_id`. `LimpiarIDsPendientes` solo toca PENDIENTE y ERROR. Se agregó la migración `0034_backup_id_inmutable.sql` (0033 ya estaba commiteada, no se edita) que reemplaza el trigger `backup_subida_id_inmutable`: solo vuelve a NULL el `drive_file_id` en PENDIENTE o ERROR. | `TestConectar_OtroClientID_DuranteSubida_NoTrabaLaFila`, `TestSoloAgregar_Backup_ReplaceYSubiendo` |
| 2 | Los UPDATE de cierre exigen 1 fila afectada con el estado esperado en el WHERE; si no, `dominio.ErrSubidaCambio`. | `TestRepositorio_CierreExigeEstadoEsperado` |
| 3 | `resolver` reintenta el cierre una vez; `ProcesarSiguiente` barre las SUBIENDO viejas (`LimiteSubiendo` 10 min) y las vuelve a PENDIENTE con el ID. El error de `SoltarSinGastar` ya no se ignora. | `TestSubidor_FallaElCierre_BarridoDeSubiendoViejas`, `TestSubidor_FallaElCierreUnaVez_SeReintenta` |
| 4 | Drive que devuelve `Recibido` sin avanzar: ERROR `rechazado` con un solo `SubirTrozo`. | `TestSubidor_DriveNoAvanza_ErrorRechazado` |
| 5 | Secretos como `registro.Secreto`; tipos con `String`, `GoString` y `LogValue` redactados. | `TestCredenciales_NoSeFormatean` |
| 7 | `verification_url` con https y host `google.com` o `*.google.com`; si no, `ErrRechazado`. | `TestOAuth_PedirCodigo_URLDeVerificacionInvalida` |
| 8 | `context.Canceled` y `DeadlineExceeded` se evalúan antes que `errInterno`. REPLACE sobre `backup_subida` cubierto. | `TestSoloAgregar_Backup_ReplaceYSubiendo` |
| 9 | `rutas.go` (caso por defecto) loguea `motivo(err)`, no el texto del error. | `TestSecretos_NuncaEnLogsNiAPI` |

Desvío: `RecuperarSubiendoViejas` es un método nuevo del puerto `Repositorio`; el barrido usa 10 min por criterio propio.

## Ronda 2
- `completar` guarda secretos, CONECTADA y auditoría sin tomar la pasada; después, con la pasada, limpia IDs PENDIENTE/ERROR, sesiones y token, y asegura la carpeta. Prueba: `TestConectar_ConSubidaEnVuelo_GuardaSinEsperar`.
- `urlDeGoogle` exige puerto vacío o 443 (caso `:8443` en `TestOAuth_PedirCodigo_URLDeVerificacionInvalida`).
- `FuenteToken.token` es `registro.Secreto`; `vaciar` loguea `motivo(err)`.

## Pendiente de la parte (b)
Frontend (pantalla de Configuración y lista de backups), e2e de la pantalla y aviso de RF-75. Documentación de la parte (a) hecha: ADR 0051, propuesta 0036, `persona.md`, `CLAUDE.md`, CHANGELOG, `docs/ideas.md`.
