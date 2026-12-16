# Plan — T-PC6-14 Backup sin frase en el Cierre Z

Estado: **borrador**

## Resumen (lo que ve el Dueño)
Cargás la frase una vez (dos veces escrita, con tu PIN) y desde ahí cada Cierre Z hace su backup solo. La frase no se guarda: se guarda, cifrada con la clave de datos, la clave que sale de ella. Para restaurar se sigue pidiendo. Si no está cargada, el Z cierra igual y la respuesta dice que el backup no se hizo. Si la cambiás, los backups de antes se abren con la frase de antes.

## Archivos (`backend/`)
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `internal/shared/cifrado/clave_frase.go` | N | `ClaveFrase` (clave de 32 bytes, sal, parámetros; todo formato da `[REDACTADO]`), `NuevaClaveFrase(frase)` con sal nueva, `Cifrador.CifrarClaveFrase` / `DescifrarClaveFrase` (AAD `backup.clave_frase`) |
| `internal/backups/paquete.go` | M | `CrearConClave(ctx, cfg, clave, *ClaveFrase, turno)`; `Crear(…, frase, …)` queda y la llama. Formato `POS-BKP1` y `Restaurar` sin cambios |
| `internal/backups/dominio/frase.go` | N | `ValidarFrase` y sus errores |
| `internal/backups/servicio/frase.go` | N | `EstadoFrase`, `CargarFrase`, `GuardarClaveFrase` (transacción + auditoría, la usa también la consola), `BackupCierreZ` |
| `internal/backups/servicio/servicio.go` | M | puerto `AlmacenFrase` y `Deps.Frase`, `Deps.CrearPaquete` |
| `internal/backups/adaptadores/sqlite/frase.go` | N | fila `backup.clave_frase` de la tabla `secreto` |
| `internal/backups/adaptadores/http/rutas.go` | M | 2 rutas |
| `internal/shared/permisos/rutas.go` | M | las 2 rutas, vedadas al Cajero |
| `internal/contabilidad/{dominio/cierre,servicio/cierres}.go`, `adaptadores/http/caja.go` | M | `backup` en la respuesta del Z |
| `cmd/server/main.go`, `cmd/server/crearbackup.go` | M | cableado; `crear-backup` guarda o usa la frase |

Sin migración (la tabla `secreto` ya existe), sin dependencias, sin estados ni outbox nuevos.

## Diseño
1. **Qué se guarda:** Argon2id(frase, sal, `ParametrosFrase`) + sal + parámetros, en `secreto` con AES-256-GCM (clave de datos) y AAD propio. Nunca la frase.
2. **Cada backup** lleva en su cabecera la sal y los parámetros de esa clave: `Restaurar` deriva desde la frase igual que hoy, en la misma PC o en otra. Nonces de 96 bits aleatorios nuevos por backup (2 por backup con la misma clave: lejos del límite de GCM).
3. **Cargar o cambiar:** valida (no vacía, coinciden, `ValidarFrase`) → PIN del Dueño → deriva con sal nueva → en una transacción guarda y audita `CONFIGURACION_CAMBIADA`, entidad `backup_frase`, detalle `{"ajuste": "cargada" | "cambiada"}`. La validación va antes del PIN: un error de tipeo no gasta intentos.
4. **Cierre Z** (después del commit, `BackupCierreZ`): clave guardada → la usa e ignora `frase_backup`; no hay → con `frase_backup`, como hoy; sin nada → `SIN_FRASE`; guardada pero ilegible → `FALLIDO` y log sin datos. Nunca devuelve error al Z.
5. **Cambiar la frase** no toca los backups existentes: cada uno se abre con la frase vigente cuando se hizo. Restaurar uno viejo también trae la clave de esa época.
6. **`crear-backup`:** PIN → si no hay frase cargada la pide dos veces, la guarda (auditado) y hace el backup; si hay, no la pide. Primero se guarda y después se copia, así el backup restaurado ya la trae.

## Contrato de la API
| Ruta | Pide | Devuelve | Errores | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `GET /api/backups/frase` | — | 200 `{"cargada": bool, "cargada_en": "…Z" \| null}` | 403 Cajero | Dueño |
| `POST /api/backups/frase` (cargar y cambiar) | `{"pin","frase","confirmacion"}` | 204 | 400 `frase_vacia` «Escribí la frase.» · 400 `frases_distintas` «Las dos frases no coinciden.» · 400 `frase_invalida` «La frase no puede empezar ni terminar con espacios, ni tener más de 200 caracteres.» · 400 `pin_formato` · 403 `pin_incorrecto` · 429 de PIN bloqueado (como las demás) | PIN del Dueño; 403 Cajero |
| `POST /api/caja/cierre-z` | igual; `frase_backup` opcional y **solo** sirve si no hay frase cargada | suma `"backup": {"estado","texto"}` de **ese** Z, con los estados del resumen diario (`LOCAL`, `PENDIENTE`, `SUBIDO`, `NO_SUBIDO`, `NO_CREADO`, `SIN_FRASE`, `SIN_DATO`) | sin cambios | sin cambios |

- WebSocket: nada nuevo. `GET /api/caja/avisos` (RF-75) ya muestra `BACKUP_NO_CREADO` después de un Z sin backup.

## Pantalla diferida
Configuración → «Frase del backup»; Cierre Z sin el campo de la frase y con el estado del backup. Cierre lo aprueba solo el Dueño.

## Plan de pruebas (Go)
| Tanda | Prueba | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| 1 | ida y vuelta cifrada; otra clave, otro AAD, texto alterado o parámetros fuera de rango fallan; sal distinta cada vez; ningún verbo, JSON ni slog muestra la clave | RNF-04 | `shared/cifrado/clave_frase_test.go` |
| 1 | `ValidarFrase` (tabla) | RNF-04 | `backups/dominio/frase_test.go` |
| 1 | paquete con clave guardada se restaura con la frase en carpeta nueva y no con otra; dos paquetes con la misma clave tienen nonces distintos; un `.posbkp` **fijo** hecho con el código anterior se sigue restaurando | CP-44, RNF-11 | `backups/paquete_test.go`, `testdata/` |
| 2 | cargar, cambiar (backup viejo abre con la vieja, nuevo con la nueva), distintas, vacía, PIN malo: nada guardado; auditoría exacta; frase y clave (cruda, hex, base64) ausentes de base, log y auditoría | RN-21, RNF-04 | `backups/servicio/frase_test.go` |
| 2 | `BackupCierreZ`: 5 caminos del punto 4 | RN-07 | ídem |
| 2 | rutas: códigos, mensajes, Cajero 403, sin secretos en respuestas | RNF-04, RN-21 | `backups/adaptadores/http/frase_test.go` |
| 2 | el Z devuelve `backup` de su turno | RN-07, RF-75 | `contabilidad/servicio`, `…/http` |
| 2 | servidor entero: cargar frase → vender → Z sin `frase_backup` → restaurar en carpeta nueva con la frase (CP-44) y fallar con otra; sin cargar: Z 200 con `SIN_FRASE` | *Acepta* | `cmd/server/frase_backup_test.go` |
| 2 | `crear-backup`: deja cargada, la segunda vez no pregunta | sección 13 | `cmd/server/actualizacion_test.go` |

## Verificación
`make test`, `make lint` y `make test-e2e` entera (cambia la respuesta del Z).

## Decisiones
ADR nuevo «Frase del backup: clave derivada guardada». CLAUDE.md → Secretos. Sin propuestas al maestro.

## Revisores previstos
alcance, seguridad, datos, pruebas. Riesgo: **alto** (cripto y secretos).

## Riesgos
- Quien tenga la PC prendida y la clave de datos puede abrir los backups hechos con esa clave: ya tiene la base entera, no gana datos. La frase en sí no queda. Va en el ADR.
- Si el Dueño pierde la frase, los backups no se abren aunque el Z siga haciéndolos: la pantalla tiene que decirlo al cargarla.
