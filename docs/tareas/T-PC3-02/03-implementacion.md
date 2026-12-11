
## Tanda 1 — dominio (qa-pruebas)
Archivo: `backend/internal/fiscal/dominio/wsfe_test.go`. Stubs sin lógica (los reemplaza dev-backend): `dominio/wsfe.go`, `dominio/wsfe_errores.go`.
Firmas elegidas (a respetar o ajustar con aviso): `NuevaFacturaC(ptoVta int, nro int64, fecha time.Time, docTipo int, docNro int64, importe dinero.Centavos, condicion int) SolicitudCAE` (condicion 0 → 5; CbteTipo 11, Concepto 1); `Validar()`, `FechaCbte(time.Time) string`, `EsRechazoSeguro([]int) bool` (lista cerrada; vacío → false), `Observacion{Codigo int; Mensaje string}`. Los `Err*` del stub llevan código `sin_definir`: dev-backend les pone `datos_invalidos`.
| Prueba | Cubre | Rojo por |
| :--- | :--- | :--- |
| `TestValidarSolicitudCAE_RN11_CP23` | RN-11, CP-23 | `Validar` devuelve nil donde corresponde error (7 casos); 7/15/99 pasan |
| `TestNuevaFacturaC_Condicion5_RN11` | RN-11 | stub devuelve struct vacía |
| `TestFechaCbte_BuenosAires` | RN-11 | stub devuelve "" |
| `TestRechazoARCA_ListaCerrada` | RN-10, RNF-13 | `Tiene`/`EsRechazoSeguro` en false |
Rojo verificado con `go test ./internal/fiscal/dominio/` (aserciones, compila; gofmt y vet limpios).

## Tanda 1 — dominio (dev-backend)
`wsfe.go` y `wsfe_errores.go` implementados; los `Err*` usan `CodigoDatosInvalidos` (`datos_invalidos`). `FechaCbte` usa `FixedZone` UTC-3 (Argentina sin horario de verano).
Validar: tipo != 11 → `ErrTipoNoSoportado`; condición 0 → `ErrFaltaCondicionIVA`; <0 o >99 → inválida; doc 99 con número o importe <=0 → inválida.
Sin desvíos del plan.

## Tanda 2 — adaptador real WSFE (qa-pruebas)
Archivo: `backend/internal/fiscal/adaptadores/wsfe/cliente_test.go` (httptest, sin ARCA). Stubs sin lógica: `adaptadores/wsfe/cliente.go`; agregados al dominio (tipos/puerto/errores, sin lógica): `AuthWSFE`, `RespuestaCAE`, `ComprobanteARCA`, `CondicionIVA`, `WSFE`, `ErrWSFENoDisponible`, `ErrResultadoIncierto`, `ErrTARechazado`, `ErrCUITNoIncluida` (mensajes provisorios). Fechas (`VenceCAE`, `CbteFch`) son texto yyyymmdd.
Pruebas: `TestFECAESolicitar_{XML_CP23,SinCondicion_NoSale_CP23,Respuestas (incl. R por fecha, RN-19),Incierto_RN10,NoCorresponde_Incierto,SinConexion}`, `TestFECompUltimoAutorizado`, `TestFECompConsultar`, `TestFEParamGetCondicionIvaReceptor`, `TestWSFE_SinTokenNiSign_RNF04`.
XML comparado por orden/valor de elementos (independiente de prefijo) y namespace FEV1. Lecturas: fallas -> `ErrWSFENoDisponible`, nunca incierto.
Rojo verificado: compila, gofmt/vet limpios; fallan todas por aserción (stub devuelve ceros y nil). Dominio sigue en verde.

## Tanda 2 — adaptador real WSFE (dev-backend)
`adaptadores/wsfe/cliente.go`: SOAP 1.1 con `net/http` + `encoding/xml` (árbol genérico por nombre local), una request por llamada, sin redirecciones (`ErrUseLastResponse`); `httptrace.GotConn` distingue "no salió nada" (`ErrWSFENoDisponible`) de incierto.
SolicitarCAE: incierto por defecto; solo A válido (CAE 14 dígitos, vencimiento yyyymmdd, PtoVta/tipo/número coinciden) o rechazo en lista cerrada. 600/601 -> `ErrTARechazado`/`ErrCUITNoIncluida`. Lecturas: toda falla -> `ErrWSFENoDisponible`; 602 solo en ConsultarComprobante = no existe.
Token/Sign: `RequestXML` se arma con `***`; `ResponseXML` y mensajes de observación se limpian (crudo y escapado); los errores no llevan texto de ARCA.
Mensajes de `ErrWSFENoDisponible`/`ErrResultadoIncierto`/`ErrTARechazado`/`ErrCUITNoIncluida` reemplazados. Sin desvíos del plan. Verde: `go test ./internal/fiscal/...`, go vet, gofmt.

## Tanda 3 — falso, servicio, menores (qa-pruebas)
Pruebas: `falso/wsfe_test.go` (Numeracion_RN11, Condicion_CP23, CAEDeterminista, RespuestaPerdida_RN10, Perillas), `servicio/wsfe_test.go` (ValidaAntesDeES, UsaTAyPuntoVenta, SinPuntoVenta, SinRedSinTA, CuitInactivo, 601_NoInvalida, TA600_Conservador, InvalidarTA_Conservador), `servicio/ta_test.go` (TAMemoriaHuella), `http/rutas_test.go` (CertVencido409), `cmd/server/sin_arca_real_test.go` (wsfeDe). RNF-04 del adaptador ya estaba en tanda 2; acá el check de logs va dentro de 601/600.
Stubs sin lógica: `falso/wsfe.go` (`NuevoWSFE`, `Rechazar`, `Llamadas`, `Solicitudes`, `Auths`), `servicio/wsfe.go` (`ClienteWSFE`, `InvalidarTA(ctx,cuit) (bool, error)`), `wsfeDe` en `cmd/server/arca.go`, `ErrSinPuntoVenta` y `ErrCertificadoGuardadoVencido` (código `certificado_vencido`) en el dominio.
Contrato fijado: `SolicitarCAE(ctx,cuit,s)` fija `PtoVta` con el del CUIT; 600 sin reemplazo devuelve `ErrTARechazado` (no el error de WSAA; el plan §Riesgos dice lo contrario, se siguió §Diseño).
Cambio a prueba existente: `TestTACertificadoVencidoNoLlama_RF09` espera ahora `ErrCertificadoGuardadoVencido` (menor 409).
Rojo: todas fallan por aserción (stubs devuelven ceros/nil); compila, gofmt y vet limpios.

## Tanda 3 (dev-backend)
Falso (`falso/wsfe.go`), `servicio/wsfe.go` (`ClienteWSFE`, `InvalidarTA` conservador) y `wsfeDe` implementados; URLs `wsfe.URLHomologacion/URLProduccion` (wswhomo / servicios1). Huella exigida también al TA en memoria; cert guardado vencido -> `ErrCertificadoGuardadoVencido` (409). Sin cablear el servicio en `cmd/server` (el plan no lo pide).
Corregido: `TestClienteWSFE_SinPuntoVenta_SinTA` ya usa `punto_venta = NULL` (el trigger de 0018 no admite 0); el servicio trata nil y <=0 como "sin punto de venta".

## Corrección F4 ronda 1 (dev-backend)
R con respuesta que corresponde al pedido es siempre `*RechazoARCA` (aunque el código no esté en la lista cerrada); la lista solo vale para `Errors` sin detalle. `Errors` junto con `FeDetResp` -> incierto. Pruebas nuevas: R 99999, Errors+detalle A, cabecera distinta del detalle, CAEFchVto 20261345, UltimoAutorizado con PtoVta/CbteTipo ajenos, ConsultarComprobante con CbteDesde/CbteHasta ajenos. `Validar()` exige Concepto 1, Nro>0 y DocTipo en {99,96,80,86} (tabla). `FechaCbte` usa America/Argentina/Buenos_Aires con `time/tzdata` (fallback UTC-3). `TestClienteWSFE_UsaTAyPuntoVenta_RF09` comprueba el PtoVta de la solicitud (3) y el `UltimoAutorizado` consulta la serie de ese punto de venta (si fuera otro, devolvería 0).

## Desvíos
- `adaptadores/wsfe/cliente.go` fusiona xml, respuesta y filtro (el plan los separaba).
- `ErrCertificadoGuardadoVencido` vive en `dominio/wsfe_errores.go`.
- `ConWSFE` no se cablea en `cmd/server/main.go`: lo cablea T-PC3-03 cuando haya consumidor.
