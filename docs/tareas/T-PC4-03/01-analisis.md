# Análisis — T-PC4-03 Backup a Google Drive

## Tarea (del plan)
> Subida con cola offline, alcance `drive.file` (RF-25). *Acepta:* CP-19 y escenario `@PC-4` de HU-06.

Marcas: ninguna declarada en el plan. Probable [Persona]: crear la app de Google Cloud (modo producción) y autorizar la cuenta de Drive (ver huecos 1-3).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-25 | Backup al cierre: copia local (PC-1, hecha) y Google Drive (PC-4); aviso mensual de restauración de prueba | Solo la subida a Drive (y su cola). El local y el aviso mensual ya existen (`backups.AvisoRestauracionPrueba`) |
| RN-07 | Al confirmar Z: `VACUUM INTO`, empaquetado, cifrado con la frase, copia local y, desde PC-4, subida a Drive (en cola sin internet) | Solo "subida a Drive en cola" |
| RNF-04 | Frase del Dueño solo para backups; secretos (tokens) cifrados con la clave de datos | El token de Drive se cifra con la clave de datos; nunca va en el repo ni en logs |
| RNF-08 | Drive es un adaptador (puerto + real + falso); outbox al menos una vez, manejadores idempotentes | Puerto `Drive`, adaptador real y falso, subida idempotente |
| CP-19 | Cierre Z + backup en Drive: cifrado local + Drive (en cola sin internet); "restauración de prueba exitosa" | Subida y cola. La restauración ya existe (T-PC1-25); falta probarla con un archivo bajado de Drive (hueco 9) |
| Riesgo (sec. 15) | El token de Drive vence a los 7 días | App de Google Cloud en modo producción, `drive.file`; el refresh token no debe vencer |

### Escenarios de la etapa en curso
- `@PC-4` HU-06 "Backup del Cierre Z en Drive": con internet al confirmar Z, el backup cifrado además se sube; sin internet queda en cola y se sube al volver.

### Casos de prueba del criterio *Acepta*
- CP-19: backup cifrado local + Drive (en cola si no hay internet); restauración de prueba exitosa.

### Reglas de CLAUDE.md que aplican
- Puerto con adaptador real y falso (Drive ya figura en la lista de puertos); variable tipo `POS_DRIVE=falso` para dev y pruebas (nunca Drive real en `make test`/`test-e2e`).
- Outbox: la subida va por outbox, nunca dentro de la transacción del Z; manejador idempotente (reintento no duplica archivos).
- Secretos: refresh token cifrado AES-256-GCM con la clave de datos, AAD propio (ej. `drive.token:...`); nunca en logs; `client_secret` tampoco al repo.
- Offline primero: sin internet el Z y el backup local siguen funcionando; la subida queda en cola.
- Auditoría RN-21 / PIN: conectar, cambiar o desconectar la cuenta de Drive es configuración sensible (hueco 5).
- Red: ver abajo. Mensajes en español rioplatense, cortos. CHANGELOG, ayuda `H` si hay tecla.
- Tablas de registro de solo agregado: la cola no puede borrar filas de registro.

### Red permitida: CLAUDE.md NO nombra Drive
La sección "Red" lista solo Open Food Facts, Mercado Pago y ARCA; el stack tampoco menciona Drive (ni su librería/SDK). Hay que agregar con una ADR (próxima 0051) y actualizar CLAUDE.md (red + stack + variable `POS_DRIVE`): hosts exactos (`oauth2.googleapis.com`, `www.googleapis.com` upload/files), cuándo se consulta (solo con subida pendiente o al conectar), token solo en `Authorization`, sin enviar nada que no sea el paquete cifrado. Además, pruebas de `cmd/server` con transporte solo-loopback (ADR 0049) deben cubrir el adaptador.

## Estado actual verificado (cómo se dispara el backup)
- `contabilidad/servicio/cierres.go` (`CerrarZConLotesFrase`): después del commit del Z, **si `frase != ""`** llama a `crearBackup`, **ignorando el error** (`_ =`), y luego `pub.Despertar()`. La frase llega en `frase_backup` del cuerpo HTTP de Z (`adaptadores/http/caja.go`).
- `cmd/server/main.go` (~l.308): `ConBackup` llama a `backups.Crear(...)` y **descarta la ruta** (`_ = ruta`). Solo registra log. Hoy no hay estado persistido de "backup hecho/subido".
- `backups.Crear` devuelve la ruta del archivo `POS-BKP/1` ya cifrado: para subir **no hace falta la frase**; la cola solo necesita ruta (o id) del archivo y turno.
- No hay código ni migración de Drive, ni tabla de cola de backups. Sí hay: outbox (`shared/outbox`: `Publicar`, `Registrar(tipo, manejador, política)`, `Despertar`, reintento con espera), tabla `secreto` (migración 0004, ADR 0009: clave LLM, `PUT /api/ia/clave` + CLI `llm-clave` con PIN y auditoría), `DirBackups` configurable (`POS_DIR_BACKUPS`).
- ADR 0026: "No se implementa Google Drive en esta tarea" (PC-1); no se tocó la cabecera para Drive.

## Fuera de alcance (y quién lo hace)
- Aviso "El último backup no se subió a Drive" en la caja y en el próximo Z; estado del backup en el resumen WhatsApp → T-PC4-04 (HU-19). Dato que esta tarea sí debe dejar: estado persistido por backup (`creado`/`pendiente`/`subido`/`fallido`, fecha del último intento y error corto).
- Usuarios Cajero y roles → T-PC4-02. Antigüedad de fiado → T-PC4-07.
- Restauración física en PC nueva y bajar desde Drive en la UI → validación final / T-PC4-06 (hueco 9).
- Rotación/retención de backups viejos en Drive (no pedida; hueco 8).

## Dependencias
- Usa: T-PC1-25 (formato `POS-BKP/1`, `backups.Crear/Restaurar`), T-PC1-03 (outbox), T-PC1-07/ADR 0006 (clave de datos, tabla `secreto`), T-PC1-26 (config/rutas).
- Deja preparado para: T-PC4-04 (estado y último intento de subida).
- Árbol con cambios de T-DIS-01 (frontend) sin commitear: no se tocan.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cómo autoriza el Dueño la cuenta en una PC kiosco (Tauri/Linux, `127.0.0.1`)? El documento solo dice `drive.file` y modo producción | a) OAuth "aplicación de escritorio" + loopback (`http://127.0.0.1:<puerto>` temporal) + PKCE, abriendo el navegador del sistema; b) Device flow (código en pantalla, se ingresa en el celular); c) Cuenta de servicio con carpeta compartida | b o a. El device flow (`drive.file` está permitido) no necesita navegador en la PC ni puerto; pero `drive.file` con device flow requiere cliente tipo "TV/dispositivo limitado" (verificar). c queda descartada: `drive.file` no ve archivos de otro dueño y sale del alcance del doc | **Sí** (necesita investigador-apis) |
| 2 | ¿Quién crea la app de Google Cloud y dónde van `client_id`/`client_secret`? (en apps de escritorio el secret no es confidencial, pero no debe ir al repo) | a) El Dueño crea su propia app y pega los datos en Configuración (cifrados); b) Se embebe un client_id del desarrollador en el binario/config | a por seguridad y por la verificación de Google (modo producción necesita pantalla de consentimiento; `drive.file` es alcance no sensible, sin revisión) | **Sí** ([Persona]) |
| 3 | ¿Dónde se guarda el refresh token? | Tabla `secreto` cifrada con la clave de datos (AAD `drive.token:...`), igual que la clave LLM | La tabla `secreto`; el access token solo en memoria | No |
| 4 | Con la app en modo "prueba" el refresh token vence a los 7 días (riesgo ya listado). ¿Se exige modo producción antes de dar la tarea por cerrada? | a) Sí, [Persona] lo verifica; b) Se maneja el vencimiento: error `invalid_grant` = estado "reautorizar" + aviso | a y b (el aviso lo muestra T-PC4-04) | No |
| 5 | ¿Conectar/desconectar Drive pide PIN del Dueño y se audita (RN-21)? El doc no lo dice | a) PIN + auditoría `CONFIGURACION_CAMBIADA` como `llm-clave`; b) sin PIN | a | No |
| 6 | Qué sube y dónde: nombre del archivo y carpeta en Drive (con `drive.file` la carpeta la crea la app) | Nombre `pos-AAAAMMDD-turno<N>.bkp` en carpeta `POS Backups` | La propuesta | No |
| 7 | Idempotencia de la subida: el reintento no debe duplicar | a) Guardar `fileId` en la cola tras crear y, si hay `fileId`, no recrear; b) buscar por nombre/`appProperties` antes de subir; c) subida reanudable con sesión guardada | a + b (con `appProperties` turno=N) | No |
| 8 | Retención en Drive | a) No se borra nada (solo agregado); b) conservar últimos N | a, anotado como idea en `docs/ideas.md`; el doc no la pide | No |
| 9 | CP-19 pide "restauración de prueba exitosa": ¿incluye bajar el archivo de Drive? | a) Prueba automática: subir con adaptador falso y restaurar el mismo archivo; b) Además la prueba manual del Dueño con Drive real [Persona] | a en `make test`; b fuera de `make test` | No |
| 10 | El backup local solo se crea si el Z trae `frase_backup` y el error se ignora (queda sin rastro). Si no hay backup, no hay qué subir. ¿La tarea persiste el resultado local para que la cola y T-PC4-04 lo sepan? | a) Sí: registro de backup (estado local + Drive) con migración nueva; b) Solo la cola | a (mínimo: id, turno, ruta, hash, estado, intentos, `drive_file_id`, error corto) | No |
| 11 | Si Z no trae frase (¿posible?), ¿se avisa? | Hoy silencioso | Anotarlo en estado `sin_backup`; el aviso es T-PC4-04 | No |
| 12 | Cómo se sube lo pendiente "al volver internet": ¿solo reintento con espera del outbox o también al arrancar? | Outbox con espera creciente + tope; al arrancar se re-despachan los pendientes | Ambos | No |
| 13 | ¿Se envía alguna etiqueta que identifique al comercio en el nombre/metadatos? Es privacidad (el paquete ya está cifrado) | Solo turno y fecha, sin CUIT ni nombres | Solo turno y fecha | No |

## Riesgos
- Cuota/permiso `drive.file`: solo ve lo que subió esta app; si el Dueño reautoriza con otro `client_id`, no ve los backups viejos.
- Subida de paquetes grandes (tope de 4 GB del formato) sobre HDD y red lenta: no bloquear el Z; usar subida reanudable y plazos acotados.
- El refresh token cifrado vive en la base que se respalda: la clave de datos va envuelta en el backup, así que restaurar en PC nueva trae el token (puede estar revocado; avisar para reautorizar).
- Sin librería aprobada para OAuth/Drive: se prefiere `net/http` sin SDK (como MP/ARCA); cualquier dependencia nueva requiere aprobación del Dueño.
