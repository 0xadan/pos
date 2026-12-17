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

## Parte (b) — pantalla
- **Archivos:** `frontend/src/lib/backupsApi.ts` (+ test), `lib/backupDrive.ts` (+ test), `components/configuracion/BackupDrive.svelte`, `BackupEsperando.svelte`, `views/Configuracion.svelte` (montaje), `lib/gestion.ts` (ítem «Backup» antes de «Opciones»; «Usuarios» no está en esta rama y no se agregó), `e2e/configuracion-backup-drive.spec.ts`, `e2e/ayudas.ts` (13 secciones), `gestion.test.ts` (ambos) y `e2e/gestion-marco.spec.ts` (solo el texto 12 → 13).
- **Pruebas:** Vitest 55 nuevas (`backupDrive` 44, `backupsApi` 11), `make test-frontend` 3777 en verde, eslint y svelte-check sin avisos. Playwright: la spec nueva, 5/5 (4 de flujo + 1 de capturas con `CAPTURAS_BACKUP=<carpeta>`). `gestion-marco.spec.ts` recorre el menú (ahora 13): se corre en F5.
- **Diferencias deliberadas con el dibujo:** la barra lateral y el menú de secciones son los de la app (sin «Usuarios», que es de T-PC4-02); el PIN incorrecto sale «PIN incorrecto.» sin la ✕ (la pone la ventanita compartida, no se tocó); en las pruebas simuladas la hora sale de un reloj fijo, en la real «Vence» y «vuelve a probar» muestran la hora real; el campo del ID corta el texto sin «…» (input nativo); el vencido del código muestra el aviso rojo en el modal y saca «Esperando que autorices…» (no hay dibujo); el primario usa `bg-marca` sobre `.boton-gestion-primario` (que sigue en `tinta` en las otras secciones).
- **Desvío menor (e2e):** la frase del backup viaja en el pedido del Z (`frase_backup`, ADR 0063 punto 5) en vez de cargarse antes con `POST /api/backups/frase`.
- **Contrato distinto del plan:** `GET /api/backups` devuelve `{"backups":[…]}` (no un arreglo suelto); el 202 de `conectar` es la conexión sin envolver; desconectar borra también el ID y el secreto (`tiene_cliente` vuelve a `false`, así que reaparece el formulario); `datos_invalidos` («Pegá el client_id y el client_secret de Google.») se muestra bajo los campos igual que `cliente_rechazado`. La e2e manda la frase en el cuerpo del Z (`frase_backup`) en vez de cargarla con `POST /api/backups/frase`, para no dejar una frase guardada en el backend que comparten las specs (caja-cierre prueba el Z sin frase).
- `SIN_FRASE`: «✕ Sin backup» + «Turno N», sin motivo (pendiente de mirar por el Dueño). Un `ultimo_error` fuera de la lista cerrada se muestra como «Google lo rechazó».

### Ronda 1 de correcciones (F4)
- `datos_invalidos` ya no muestra «client_id»/«client_secret»: `textoErrorConectar` lo dice «Pegá el ID y el secreto de cliente de Google.», bajo los campos o en el aviso (datos guardados). `cliente_rechazado`, `sin_internet`, `limite` y `google_no_responde` quedan con el texto del contrato (sin jerga).
- El campo del secreto se vacía siempre (conectó, falló o se canceló el PIN). `backupsApi.test.ts` fija que conectar con datos guardados no manda `client_id` ni `client_secret`.
- Comparación (`04b-comparacion.md`): ID con «…», relleno 14 en los dos campos, borde rojo por dentro con `aria-invalid` (solo estos campos), «Cancelar» del modal con relleno 18 y el aviso de `BackupNoCarga` con «Reintentar» a 4 px del borde.
- En BackupDatosRechazados el secreto queda vacío tras el rechazo (corrección de seguridad de la ronda 1); el dibujo muestra los puntos.
