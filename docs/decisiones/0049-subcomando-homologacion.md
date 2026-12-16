# 0049 — Subcomando de homologación (`pos-server homologacion`)

- Estado: aceptada (2026-12-12)
- Tarea: T-PC3-10
- Requisitos: RF-09, RF-10, RF-38, RN-04, RN-10, RN-11, RN-16, RN-19, RN-21; CP-23, CP-24; criterio de PC-3 (sección 9); ADR 0037, 0038, 0039, 0041, 0043, 0044

## Contexto
El criterio de cierre de PC-3 pide 100 comprobantes en homologación con cortes de red simulados y cero duplicados, y después una semana en producción. Hay arrastres que solo se confirman contra ARCA real: la firma CMS del WSAA sin `signingTime` (ADR 0037), los ids 5/6 de condición IVA y el código 10245 (ADR 0038), `FECompConsultar` de un número inexistente, la orden de `CbtesAsoc` y el QR (ADR 0043, 0044), y `alreadyAuthenticated`.

El Dueño no quiere que la base del local ni el contador real se toquen en una prueba. Hace falta un camino que use el mismo código de producción contra homologación, con base propia y descartable, y que no abra la base del local. Las pruebas automáticas no pueden tocar ARCA real (CLAUDE.md, Pruebas).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Subcomando `pos-server homologacion` que corre a mano | Usa el mismo código de producción (`wsaa`, `wsfe`, `fiscal/servicio`); se guardan los secretos cifrados en una base nueva; el Dueño lo corre con sus archivos | Un subcomando más en el binario; hay que cuidar que no se conecte a producción |
| B. Script de shell con `curl` | Sin código Go nuevo | Duplica la firma CMS y el SOAP; no prueba el código real; mucho más frágil |
| C. `go test` con tag de build (`homologacion`) | Reusa las pruebas | El Dueño tendría que compilar tests; mezcla pruebas con operación real; riesgo de correrlo en `make test` |

## Decisión
Se elige la **opción A**, con estas reglas:

1. **`POS_ARCA` debe ser exactamente `homologacion`.** Vacío, `produccion`, `falso` u otro valor corta antes de tocar disco o red.
2. **Nunca abre la base del local.** No migra, no crea clave ni Dueño, no escribe TA. Usa una base nueva dentro de una carpeta propia `--dir` (`os.MkdirTemp`, `0700`, nombre `homologacion-*`).
3. **`--dir` con guardas:** debe existir, ser `0700` del usuario, no estar bajo la raíz temporal del sistema (`os.TempDir()`), no ser ni contener las rutas efectivas de datos y secretos (se calculan con `config.Cargar`, incluidos los valores por defecto `/var/lib/pos` y `/var/lib/pos/secretos`), y no tener un `pos.db` propio. Rutas resueltas con `EvalSymlinks`.
4. **Credencial por archivo:** `--cert` y `--clave` (≤ 64 KiB). La clave de datos de la base nueva es **efímera** (solo en memoria), así que un SIGKILL deja texto cifrado sin clave. Se valida el par con `dominio.ValidarParCertificado` contra `--cuit`. Nunca se imprimen.
5. **Sin PIN ni auditoría.** No se abre la base del local, así que no hay acción de RN-21 sobre ella. Esta justificación queda registrada acá.
6. **Cortes por decorador** `cortes.WSFE` sobre `dominio.WSFE` (el dominio no lo conoce). Los cortes son `PerderRespuesta`, `CortarAntes`, `Colgar` y `RechazarSinEnviar`, con semilla fija. **No hay `TARechazado` real**: el plan del subcomando no lo admite (ADR 0038, `alreadyAuthenticated`).
7. **`Corrida` sin outbox.** Emite de a uno con `Emisor.Emitir`. Tras un incierto con número guardado exige `ErrSerieOcupada` para el siguiente. La prueba de 100 con outbox real queda en `make test`.
8. **Verificación de la serie y de la secuencia** (`VerificarSeries`, `VerificarSecuencia`) es la misma en el falso y en el real. Los esperados salen de la siembra, no del registro.
9. **10245 (`--condicion-invalida`) apagada por defecto.** No se toca `Validar` ni se agrega atajo. Se elige un id de 1 a 99 que `Validar` acepte y que no figure en la lista de `FEParamGetCondicionIvaReceptor`. Se emite después del verificador, fuera de los 100. Un rechazo libera el número (RN-19); un CAE es hallazgo para reabrir ADR 0038.
10. **Limpieza:** `signal.NotifyContext` (SIGINT, SIGTERM) y `defer` que borra la carpeta. Con `--conservar` se borran antes las filas de credencial y TA de esa base, y la salida pide borrar la carpeta a mano.
11. **`ErrTAYaEmitido`** (`alreadyAuthenticated`) corta con un mensaje claro y sin reintentar. Un certificado usado por la caja en homologación da ese error: el Dueño usa un certificado exclusivo del subcomando.
12. **Costura:** `main.go` es el único que arma `wsaaDe(arcaHomologacion)` y `wsfeDe(arcaHomologacion)`. `homologacion.go` no importa `wsaa` ni `wsfe` (lo verifica una prueba por AST).
13. **Pruebas:** `TestMain` de `cmd/server` reemplaza `http.DefaultTransport` por uno que solo deja pasar `127.0.0.1`, `::1` y `localhost`, y falla con cualquier otro host. Así `make test` no llega a ARCA aunque una prueba se equivoque.

No hay estados nuevos, migraciones ni dependencias nuevas (`math/rand/v2`, `os/signal` y `go/parser` son de la biblioteca estándar).

## Consecuencias
- El Dueño corre la corrida real en homologación a mano, con su propio certificado de homologación, según `docs/tareas/T-PC3-10/persona.md`.
- Riesgo que queda abierto: la base de la caja y la de homologación pueden compartir CUIT y PV. El tope suma por CUIT sin mirar el PV (RF-11, RN-02). Por eso el runbook de producción exige una **base limpia**, sin alternativa (`SELECT COUNT(*) FROM comprobante_fiscal` = 0). La columna de entorno en `comprobante_fiscal` queda como idea en `docs/ideas.md` (pide migración).
- La prueba de 100 con el falso puede ser más laxa que ARCA. El mismo verificador corre contra homologación real, pero no reemplaza esa corrida.
- Cambios en `CLAUDE.md`: secciones Red y Pruebas automáticas (una línea cada una). Regenerado con `scripts/agentes/generar.py`.

## Cómo se revierte
- Quitar `case "homologacion"` de `backend/cmd/server/main.go`, borrar `homologacion.go` y sus pruebas, y quitar `TestMain` y `sin_arca_real_test.go`, que solo cubren este subcomando.
- Quitar la línea de Red y Pruebas de `CLAUDE.md` y regenerar los adaptadores.
- Los paquetes `fiscal/adaptadores/cortes` y `fiscal/servicio/homologacion.go` pueden quedar como pruebas de los verificadores, o borrarse con el subcomando.

> Nota (T-PC6-16): riesgo cerrado por ADR 0066 (entorno de ARCA guardado en la base, con freno al arrancar).
