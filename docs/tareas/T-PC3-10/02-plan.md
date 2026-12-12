# Plan — T-PC3-10 Homologación completa y paso a producción

Estado: **APROBADO** (Parada 1, vuelta 3, Dueño delegado; condiciones N1 y N2 del abogado del diablo para F3, al final)

## Resumen (lo que ve el Dueño)
- `make test` corre una prueba que emite 100 comprobantes (facturas y NC, dos CUIT) por el outbox real contra el WSFE falso, con cortes de red sembrados (semilla fija), y exige cero duplicados y «consultar antes de reintentar» por la secuencia de llamadas.
- Nuevo `pos-server homologacion --dir D --cert C.pem --clave K.pem --cuit N --pv P [--cantidad N] [--nc N] [--semilla S] [--condicion-invalida] [--conservar]`: corre la misma mezcla de cortes contra **homologación real** en una base propia y nueva dentro de `D`, con el certificado de **homologación** que el Dueño pasa por archivo. **Nunca abre la base del local**, no pide PIN y exige `POS_ARCA=homologacion` explícito. Termina con un informe sin secretos.
- Runbook para el certificado de producción, el PV exclusivo, `POS_ARCA=produccion` y la semana en producción. La corrida real y la semana son [Persona]: la tarea cierra `cerrada salvo [Persona]`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/fiscal/adaptadores/cortes/wsfe.go` | nuevo | Decorador de `dominio.WSFE`: cortes según `Plan` con semilla (`math/rand/v2`, PCG), contadores y **registro de llamadas** (op, CUIT, PV, tipo, nro, monto, resultado, si llegó al interno) |
| `backend/internal/fiscal/adaptadores/cortes/wsfe_test.go` | nuevo | Tabla de cortes; determinismo; registro fiel |
| `backend/internal/fiscal/servicio/homologacion.go` | nuevo | `Corrida`, `VerificarSeries` y `VerificarSecuencia` (puros sobre siembra + registro + base + WSFE), compartidos por la prueba y el subcomando |
| `backend/internal/fiscal/servicio/homologacion_test.go` | nuevo | `Corrida` sobre el falso; verificadores que detectan fallas sembradas |
| `backend/internal/fiscal/servicio/homologacion_cien_test.go` | nuevo | Los 100 por el outbox real, multi-CUIT, NC, reinicios |
| `backend/internal/fiscal/adaptadores/sqlite/homologacion.go` | nuevo | Siembra en la base de homologación (cuenta MANUAL + `cobro_recibido` + `comprobante_fiscal` `PendienteCAE`) que devuelve los **esperados**; lectura por serie; borrado de credencial y TA para `--conservar` |
| `backend/internal/fiscal/adaptadores/sqlite/homologacion_test.go` | nuevo | Siembra respeta CHECK; montos únicos; borrado de credencial |
| `backend/cmd/server/homologacion.go` | nuevo | Subcomando: guardas, directorio propio, clave efímera, credencial desde archivos, corrida, informe, limpieza con señales |
| `backend/cmd/server/homologacion_test.go` | nuevo | Guardas, punta a punta con puertos falsos, salida sin secretos, limpieza |
| `backend/cmd/server/main.go` | modif. | `case "homologacion"` (único lugar que arma `wsaaDe/wsfeDe(arcaHomologacion)` para el subcomando) y `txtUso` |
| `backend/cmd/server/sin_arca_real_test.go` | modif. | `TestMain` con transporte solo-loopback; prueba por AST del subcomando |
| `docs/decisiones/0049-subcomando-homologacion.md` | nuevo | ADR (ver Decisiones) |
| `docs/tareas/T-PC3-10/persona.md` | nuevo | [Persona]: guion de la corrida real, chequeos del informe, 10245 si quedó «no probado» |
| `docs/runbooks/produccion-arca.md` | nuevo | Certificado de producción, PV exclusivo, base limpia, `POS_ARCA=produccion`, semana en producción |
| `CHANGELOG.md` | modif. | Subcomando y prueba de 100 |
| `CLAUDE.md` | modif. | Secciones Red y Pruebas automáticas: el subcomando `homologacion` (WSAA y WSFEv1 de homologación solo al correrlo a mano; `FECompUltimoAutorizado`/`FEParamGetCondicionIvaReceptor` dentro de la corrida) y el transporte solo-loopback de `cmd/server` (ADR 0049) |
| `docs/ideas.md` | modif. | Idea: columna de entorno en `comprobante_fiscal` o guarda de arranque (no se hace: pide migración, alcance congelado) |

## Diseño
- Módulos: solo `fiscal` y `cmd/server`. Sin frontend, sin migraciones, sin dependencias nuevas, sin API (herramienta de consola).
- **Decorador** `cortes.WSFE{interno, plan, registro}` implementa `dominio.WSFE` (el dominio no lo conoce). Cortes:
  - `PerderRespuesta` (SolicitarCAE): llama al interno y descarta → `ErrResultadoIncierto` (CP-24).
  - `CortarAntes` (SolicitarCAE, UltimoAutorizado, ConsultarComprobante): no llama; mismo error que el cliente real sin conexión.
  - `Colgar` (SolicitarCAE): llama y espera `ctx.Done()` → plazo vencido (ADR 0043). Pruebas: `ConPlazo(50ms)`; real: 9 s.
  - `RechazarSinEnviar` (SolicitarCAE): no llama; `*RechazoARCA` sintético → libera el número (RN-19).
  - `TARechazado`: solo pruebas; el `Plan` del subcomando no lo admite (alreadyAuthenticated, ADR 0038).
  - El registro anota cada llamada y si llegó al interno; es la fuente de «autorizaciones» (SolicitarCAE con CAE del interno).
- **Siembra** devuelve `[]Esperado{ComprobanteID, CUIT, PV, Tipo, Monto, CobroRecibidoID | PagoID | AsociadoID}` con **monto único** por comprobante. Es la única fuente del esperado.
- **`VerificarSeries(ctx, base, cli, esperados, registro, inicioPorSerie)`** (mismo código para falso y real), por serie: `UltimoAutorizado` final − inicial = esperados de la serie; números `inicio+1..final` sin huecos ni repetidos; autorizaciones del registro = esperados (biyección por monto); exactamente un comprobante con CAE por `pago_id`/`cobro_recibido_id`/asociado; Σ montos con CAE por CUIT = Σ sembrado; `ConsultarComprobante` coincide en CAE, monto, `DocTipo/DocNro`, `CbteFch`, `CbtesAsoc`; `request_xml` con `CondicionIVAReceptorId` (5, CP-23); 0 `PendienteCAE`, 0 incidentes. Devuelve un `Informe` sin secretos.
- **`VerificarSecuencia(registro)`** (CP-24, ADR 0039): para cada nro con un SolicitarCAE incierto (o que llegó al interno sin respuesta), la **próxima** llamada sobre ese nro es `ConsultarComprobante`; nunca un segundo SolicitarCAE de un nro que ya llegó al interno con CAE o que la consulta encontró; un SolicitarCAE repetido solo tras una consulta que dijo «no existe». No depende del 10016 del falso.
- **`Corrida`** (subcomando; prueba propia): siembra N facturas + M NC por CUIT; `Emisor.Emitir` de a uno, reintentando el mismo tras incierto (pausa 1 s real / 0 en pruebas, tope de intentos); tras un incierto exige `ErrSerieOcupada` para el siguiente. Sin outbox (la espera de serie ocupada de 30 s con reloj real la haría de 15+ min); el outbox lo cubre la prueba de 100.
- **Arrastres** (solo lectura, en el informe): WSAA OK (firma sin `signingTime`, ADR 0037); `FEParamGetCondicionIvaReceptor` con la lista de ids; `FECompConsultar` de `último+1`; códigos de observación vistos; `alreadyAuthenticated` solo se observa.
- **10245 (`--condicion-invalida`, apagada por defecto)**: no se toca `Validar` ni se agrega atajo; nunca un `FECAESolicitar` sin `CondicionIVAReceptorId`. Se elige el menor id en 1..99 (acepta `Validar`) que **no** figure en la lista de `FEParamGetCondicionIvaReceptor` de esa corrida; si no hay, el informe dice «10245: no probado» y pasa a `persona.md`. Se siembra y emite **después** de `VerificarSeries` (fuera de los 100 y del verificador). Rechazo → el número se libera (RN-19); CAE → el informe lo marca como hallazgo para reabrir ADR 0038.
- **Subcomando** (`runHomologacion(ctx, args, getenv, stdout, stderr, p puertosHomologacion)`):
  1. `POS_ARCA` debe ser **exactamente** `homologacion`; vacío, `produccion`, `falso` u otro → error antes de tocar disco o red.
  2. `p.wsaa` o `p.wsfe` nil → error (sin valores por defecto).
  3. Flags obligatorios `--dir`, `--cert`, `--clave`, `--cuit`, `--pv`. `--dir` debe existir, ser `0700` del usuario (`cifrado.VerificarCarpetaPrivada`), no estar bajo la raíz prohibida de temporales (`os.TempDir()` en el binario; en pruebas, `puertosHomologacion.raizTemporalProhibida` inyectada, así `t.TempDir()` sirve sin aflojar la guarda del binario), y no ser ni contener las rutas **efectivas** de datos y secretos (variables `POS_DIR_DATOS`/`POS_DIR_SECRETOS` y, si están vacías, los valores por defecto de `config`: `/var/lib/pos` y `/var/lib/pos/secretos`) ni tener un `pos.db` propio (rutas con `EvalSymlinks`). Adentro crea `os.MkdirTemp(D, "homologacion-*")` (`0700`): siempre base nueva, nunca la del local.
  4. Clave de datos **efímera** (`cifrado.ClaveAleatoria`, solo en memoria); lee cert y clave (≤ 64 KiB, `registro.Secreto` para la clave), `dominio.ValidarParCertificado` contra `--cuit`, y los guarda cifrados en la base nueva con el repositorio (sin PIN: no es la base del local). Nunca los imprime.
  5. Migra solo la base nueva (`db.Abrir`), alta del CUIT con `--pv`, corre `Corrida` con `cortes.WSFE` sobre `p.wsfe`, luego `VerificarSeries` y `VerificarSecuencia`, luego el paso 10245 si se pidió. Informe a stdout.
  6. Limpieza: `signal.NotifyContext` (SIGINT, SIGTERM) + `defer` que borra la carpeta. Con `--conservar`, antes de salir borra las filas de credencial y TA de esa base, la deja y dice «Borrá la carpeta <ruta> cuando termines de revisarla». Un SIGKILL deja solo texto cifrado con una clave que ya no existe.
  - `ErrTAYaEmitido` (alreadyAuthenticated): el subcomando corta con un mensaje claro («ARCA ya entregó un permiso a este certificado; esperá a que venza o usá otro certificado de homologación») sin reintentar.
  - Sin PIN ni auditoría: no se abre la base del local, no hay acción de RN-21 (se justifica en el ADR 0049). Sin TA que devolver: el TA vive en la base nueva.
- **Costura**: `main.go` es el único que pasa `puertosHomologacion{wsaaDe(arcaHomologacion), wsfeDe(arcaHomologacion)}`; `homologacion.go` no importa `wsaa`/`wsfe` ni llama `wsaaDe/wsfeDe`.
- Estados (7.4): ninguno nuevo; ejercita `PendienteCAE → FacturadaCAE`, `→ RechazadaARCA`, NC → `ConNCParcial/AnuladaConNC`. Outbox: sin eventos nuevos (la prueba usa `VentaFacturacionPedida`, `ComprobanteEmisionPedida`, `RecuperarHuerfanos`).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCortes_TablaPorTipo` | tabla | llama o no al interno, error devuelto | `cortes/wsfe_test.go` |
| `TestCortes_MismaSemillaMismaSecuencia` / `_RegistroFiel` | tabla | reproducibilidad; registro marca «llegó al interno» | `cortes/wsfe_test.go` |
| `TestCortes_PlanSubcomandoSinTARechazado` | unidad | ADR 0038 | `cortes/wsfe_test.go` |
| `TestSiembraHomologacion_*` | integración | CHECK, NC con asociado, montos únicos, borrado de credencial y TA | `sqlite/homologacion_test.go` |
| `TestCien_CortesOutboxCeroDuplicados` | integración (reloj falso) | Criterio PC-3, RN-10, CP-24, RN-16 (CUIT A y B), RN-19, RF-38, CP-23: 100 con CAE, `VerificarSeries` y `VerificarSecuencia` en verde, 0 incidentes, cada corte ≥ 3 veces, 2 reinicios con `RecuperarHuerfanos`; < 20 s | `servicio/homologacion_cien_test.go` |
| `TestCien_SinCortesMismoResultado` | integración | control: misma siembra, misma numeración | `servicio/homologacion_cien_test.go` |
| `TestCorrida_FalsoConCortes` | integración | `Corrida` + informe OK; `ErrSerieOcupada` tras incierto | `servicio/homologacion_test.go` |
| `TestVerificarSeries_DetectaFallas` | tabla | duplicado (`EmitirPorFuera`), hueco, CAE distinto, monto cambiado, dos CAE por un pago, Σ por CUIT distinta, pendiente, sin condición IVA → rojo | `servicio/homologacion_test.go` |
| `TestVerificarSecuencia_DetectaReintentoACiegas` | tabla | registro con SolicitarCAE repetido sin consulta, o tras consulta que encontró → rojo; secuencia correcta → verde | `servicio/homologacion_test.go` |
| `TestCondicionInvalida_*` | integración | elige id fuera de la lista; lista completa → «no probado»; rechazo libera; CAE → hallazgo; fuera de los 100 | `servicio/homologacion_test.go` |
| `TestHomologacion_Guardas` | tabla | `POS_ARCA` vacío/produccion/falso/otro, puertos nil, `--dir` = datos/secretos/contenedor/con `pos.db`/bajo la raíz temporal prohibida/no `0700`, y `--dir` igual a la carpeta de secretos **por defecto** con las variables vacías, flags faltantes: error sin tocar disco ni puertos | `cmd/server/homologacion_test.go` |
| `TestHomologacion_PuntaAPunta` | integración | puertos falsos + `certprueba`; informe OK; un `POS_DIR_DATOS` sembrado queda byte a byte igual (no se abre); carpeta borrada al final | `cmd/server/homologacion_test.go` |
| `TestHomologacion_ConservarSinCredencial` / `_CanceladoLimpia` | integración | `--conservar` sin filas de credencial y TA y con el aviso; ctx cancelado borra la carpeta | `cmd/server/homologacion_test.go` |
| `TestHomologacion_SalidaSinSecretos` | integración | stdout/stderr/logs sin clave, token, sign ni PEM | `cmd/server/homologacion_test.go` |
| `TestSinARCAReal/subcomando_por_AST` | unidad | `homologacion.go` sin imports `wsaa`/`wsfe` ni llamadas `wsaaDe/wsfeDe`; esas llamadas solo en `main.go`/`arca.go` | `cmd/server/sin_arca_real_test.go` |
| `TestMain` (paquete `cmd/server`) | red | `http.DefaultTransport` reemplazado por uno que solo deja pasar `127.0.0.1`/`::1`/`localhost` y falla con todo otro host (los clientes `wsaa`/`wsfe` usan el transporte por defecto). Las pruebas que hoy usan `&http.Client{}` contra el servidor local siguen andando; se agrega una subprueba que verifica el rechazo a un host externo | `cmd/server/sin_arca_real_test.go` |

Cada prueba cita su ID (`// RN-10, CP-24`, `// Criterio PC-3`). Nada de hosts de ARCA en archivos `_test.go`.

## Tandas de F3
1. Decorador `cortes` con registro + pruebas.
2. Siembra sqlite (esperados) + `VerificarSeries` + `VerificarSecuencia` + pruebas de detección.
3. `homologacion_cien_test.go`; medir tiempo.
4. `Corrida` + 10245 + pruebas.
5. Subcomando + `TestMain` + AST + `main.go`.
6. ADR 0049, `persona.md`, runbook, CHANGELOG.

## Verificación
- Comandos: `make test`, `make lint`. Sin `make test-e2e` (no toca la caja).
- [Persona] (`persona.md`): `POS_ARCA=homologacion pos-server homologacion --dir ... --cert ... --clave ... --cuit ... --pv ...` con un certificado de homologación **exclusivo del subcomando** (distinto del que use la caja en homologación; si no, `alreadyAuthenticated`), un PV que la caja no use, y **todo en una sola invocación** (incluida `--condicion-invalida`): el TA vive en la carpeta que se borra y una segunda corrida dentro de la vigencia del TA recibe `alreadyAuthenticated`. Devolver el informe. Después: runbook y una semana con 0 incidentes. No se tilda.

## Decisiones
- ADR 0049 «Subcomando de homologación»: `POS_ARCA=homologacion` explícito; nunca abre la base del local (ni migra, ni crea clave o Dueño, ni escribe TA); credencial de homologación por archivo con clave efímera; directorio propio con limpieza y `--conservar` sin credencial; sin PIN ni auditoría (no hay acción de RN-21 sobre el local); cortes por decorador sin `TARechazado` real; `Corrida` sin outbox; 10245 opcional y fuera del verificador; transporte solo-loopback en pruebas.
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna (`math/rand/v2`, `os/signal`, `go/parser` son estándar).

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-seguridad, revisor-datos, revisor-pruebas. `Riesgo: alto`.

## Fuera de alcance
- Corrida real, certificado de producción, alta del PV, semana en producción → [Persona].
- Receptores 1/4/6 y CUIL en real: pasos manuales en `persona.md` por la caja en homologación.
- Forzar `alreadyAuthenticated` o un TA rechazado contra WSAA real.
- Marcar el entorno en `comprobante_fiscal` (pediría migración): queda como riesgo y runbook.

## Riesgos
- **Homologación y producción en la misma base** (índice `cuit, pv, tipo, numero` sin entorno; `FacturadoPorCuit` suma por CUIT sin mirar el PV, RF-11/RN-02): el subcomando no escribe en la base del local, pero la caja con `POS_ARCA=homologacion` sí deja CAE de homologación que contarían en el tope y serían reimprimibles. El runbook exige **base limpia, sin alternativa**, antes de `POS_ARCA=produccion` (instalación nueva o backup previo a toda prueba fiscal) con un chequeo de solo lectura: `SELECT COUNT(*) FROM comprobante_fiscal` = 0; si no, no se pasa a producción. Anotado en «Para el Dueño» de `AUTONOMO.md` y la idea de columna de entorno en `docs/ideas.md`.
- Serie de homologación compartida con la caja (mismo CUIT+PV): `VerificarSeries` lo marca en rojo (final − inicial ≠ esperados); `--pv` obligatorio y `persona.md` pide uno exclusivo.
- Prueba de 100 lenta en CI: un SQLite temporal, `Colgar` con 50 ms; si pasa de 20 s, menos `Colgar`, nunca menos de 100.
- El falso puede ser más laxo que ARCA: por eso el mismo verificador corre contra homologación real.

## Cambios de la Parada 1 (vuelta 1)
- (a) TA en la base real: ya no aplica; el subcomando nunca abre la base del local y la punta a punta exige que un `POS_DIR_DATOS` sembrado quede byte a byte igual.
- (b) `--condicion-invalida`: apagada por defecto, id aceptado por `Validar` y ausente de la lista de la corrida, «no probado» → `persona.md`, después de `VerificarSeries`, rechazo libera, CAE = hallazgo ADR 0038; sin tocar `Validar` ni atajos.
- Runbook `--conservar`: la salida pide borrar la carpeta; además se borran credencial y TA de esa base.
- 1: riesgo en Riesgos + runbook; sin migración.
- 2: `POS_ARCA` debe ser exactamente `homologacion` (vacío corta); el subcomando no lee la clave ni el TA del local.
- 3: sin base compartida no hay CAE ajeno que adoptar ni serie del local que trabar; la serie de homologación compartida la detecta el verificador y `--pv` es obligatorio.
- 4: no se llama a `inicializar`; solo se migra la base nueva del directorio propio.
- 5: `VerificarSecuencia` sobre el registro del decorador + prueba de mutante «reintento a ciegas».
- 6: esperados desde la siembra, monto único, un CAE por pago/cobro, Σ por CUIT, autorizaciones del registro propio.
- 7: puertos nil = error; AST de `homologacion.go`; `TestMain` con transporte solo-loopback (un transporte que falle siempre rompería las pruebas que usan `&http.Client{}` contra `127.0.0.1`).
- 8: clave efímera en memoria; carpeta propia `0700` dentro de `--dir` (no bajo TempDir); `defer` + señales; `--conservar` sin credencial ni TA.
- 9: sin PIN ni auditoría porque no se toca la base del local; justificado en ADR 0049.

## Cambios de la Parada 1 (vuelta 2)
- DD 1 / AD 2: base limpia obligatoria, sin la alternativa del PV nuevo (el tope suma por CUIT); chequeo `COUNT(*) FROM comprobante_fiscal` = 0 en el runbook.
- DD 2: aviso en «Para el Dueño» de `AUTONOMO.md` e idea en `docs/ideas.md` (en F6).
- DD 3 / AD 3: raíz temporal prohibida inyectada en `puertosHomologacion` para las pruebas; el binario usa `os.TempDir()`; `TestHomologacion_Guardas` cubre la guarda real.
- AD 1: `persona.md` exige certificado de homologación exclusivo del subcomando y una sola invocación; `ErrTAYaEmitido` corta con mensaje claro.
- AD 4: guarda de `--dir` contra rutas efectivas (variables o valores por defecto de `config`), con caso en `TestHomologacion_Guardas`.
- AD 5: `CLAUDE.md` (Red y Pruebas automáticas) en la tabla de archivos (F6, documentador).

## Condiciones para F3 (vuelta 3, abogado del diablo)
- N1: `raizTemporalProhibida` vacía = `os.TempDir()` dentro de `runHomologacion`; caso en `TestHomologacion_Guardas` con el campo vacío y `--dir` bajo `os.TempDir()` → error.
- N2: rutas efectivas con `config.Cargar(getenv)` (datos, secretos, config, backups); `--dir` igual, contenedor o contenido en cualquiera → error; caso con `<datos>/secretos` derivado (`POS_DIR_DATOS=/x`, secretos vacío).
