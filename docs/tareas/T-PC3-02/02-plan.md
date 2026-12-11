# Plan — T-PC3-02 Cliente WSFEv1 en homologación

Estado: **borrador (rev. 2: abogado del diablo + Dueño delegado)**

## Resumen (lo que ve el Dueño)
Queda listo el "teléfono" con ARCA para pedir facturas: último número, pedir CAE, consultar un comprobante y la lista de condiciones IVA. Toda factura lleva la condición IVA del cliente (5 = Consumidor Final si no se informa); sin ese dato el pedido ni sale (CP-23). Ante cualquier duda sobre si ARCA emitió (sin respuesta, respuesta rara o que no cuadra con lo pedido), el sistema no reintenta: avisa "resultado incierto" para consultar antes (lo usa T-PC3-03). No hay pantalla nueva; se prueba con un ARCA simulado. La homologación real es [Persona]/T-PC3-10.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/fiscal/dominio/wsfe.go` | nuevo | Puerto `WSFE`, `AuthWSFE`, `SolicitudCAE`, `RespuestaCAE`, `ComprobanteARCA`, `CondicionIVA`, `Validar()`, `NuevaFacturaC` (5 por defecto), `FechaCbte` (BA) |
| `backend/internal/fiscal/dominio/wsfe_errores.go` | nuevo | Errores tipados WSFE, `*RechazoARCA` (`Tiene(10016)`) y lista cerrada de códigos de rechazo seguro |
| `backend/internal/fiscal/dominio/errores.go` | modif. | `ErrCertificadoGuardadoVencido` (código `certificado_vencido`, 409) |
| `backend/internal/fiscal/adaptadores/wsfe/cliente.go` | nuevo | Transporte SOAP 1.1 `net/http`, `SOAPAction`, timeout, sin redirecciones, `httptrace` (¿salió algún byte?), límite 1 MiB |
| `backend/internal/fiscal/adaptadores/wsfe/xml.go` | nuevo | Armado del XML en el orden del manual (`encoding/xml`, namespace `http://ar.gov.afip.dif.FEV1/`) |
| `backend/internal/fiscal/adaptadores/wsfe/respuesta.go` | nuevo | Parseo tolerante, chequeo de correspondencia pedido/respuesta y clasificación (aprobado / rechazo / incierto) |
| `backend/internal/fiscal/adaptadores/wsfe/filtro.go` | nuevo | Un solo filtro que tacha `Token`/`Sign` en request, response, faults y mensajes de error |
| `backend/internal/fiscal/adaptadores/falso/wsfe.go` | nuevo | WSFE falso con las mismas reglas y perillas para T-PC3-03/04 |
| `backend/internal/fiscal/servicio/wsfe.go` | nuevo | `ClienteWSFE`: TA + CUIT/PV + llamada; política ante 600/601 |
| `backend/internal/fiscal/servicio/ta.go` | modif. | `InvalidarTA(ctx, cuit)` conservador (no borra); memoria con huella; 409 de certificado vencido |
| `backend/internal/fiscal/servicio/servicio.go` | modif. | `ConWSFE` |
| `backend/cmd/server/arca.go` | modif. | `wsfeDe(modo)`: falso / homologación / producción |
| `backend/cmd/server/main.go` | modif. | Armar `ClienteWSFE` y pasarlo al servicio fiscal (sin rutas nuevas) |
| `backend/cmd/server/sin_arca_real_test.go` | modif. | `wsfeDe("falso")` devuelve el falso |
| `docs/decisiones/0038-arca-wsfev1-cliente.md` | nuevo | ADR (ver Decisiones) |
| `CLAUDE.md` (+ `generar.py`), `CHANGELOG.md` | modif. | Stack y Red: WSFEv1; entrada de cambios |

## Diseño
- **Módulo:** solo `fiscal`. El dominio no importa adaptadores ni `net/http`.
- **Puerto** (`dominio.WSFE`), todas reciben `AuthWSFE{Token, Sign registro.Secreto; CUIT}`:
  - `UltimoAutorizado(ctx, auth, ptoVta, cbteTipo) (int64, error)`: con `Errors` siempre error, **nunca 0**; 0 solo si ARCA contesta `CbteNro=0` sin `Errors`.
  - `SolicitarCAE(ctx, auth, SolicitudCAE) (RespuestaCAE, error)`
  - `ConsultarComprobante(ctx, auth, ptoVta, cbteTipo, nro) (ComprobanteARCA, bool, error)`: `false` sin error **solo** si `Errors` trae exactamente el 602; `ResultGet` vacío, otro código o datos que no corresponden al número pedido → error.
  - `CondicionesIVAReceptor(ctx, auth, clase) ([]CondicionIVA, error)` (`ClaseCmp=C`; sin persistir, hueco 2)
- **`ComprobanteARCA`:** `PtoVta`, `CbteTipo`, `Nro`, `Resultado`, `CAE` (de `CodAutorizacion`), `VenceCAE` (de `FchVto`), `ImpTotalCentavos`, `DocTipo`, `DocNro`, `CbteFch`, `Observaciones`. T-PC3-03 los compara con lo guardado antes de dar por bueno un CAE.
- **`SolicitudCAE`:** `PtoVta`, `CbteTipo` (hoy solo 11; el 13 da `ErrTipoNoSoportado` hasta T-PC3-07), `Concepto`=1, `DocTipo` (99/96/80/86), `DocNro`, `Nro` (desde=hasta), `Fecha` (`time.Time` como parámetro, se informa `yyyymmdd` en BA; el adaptador no lee el reloj), `ImpTotalCentavos`, `CondicionIVAReceptorId int` (0 = falta). Factura C: `ImpNeto=ImpTotal`, `ImpTotConc/ImpOpEx/ImpTrib/ImpIVA=0`, sin `Iva`, `MonId=PES`, `MonCotiz=1`, `CantReg=1`.
- **CondicionIVAReceptorId (RN-11, CP-23):** `NuevaFacturaC(...)` pone 5 si no se indica. `Validar()`: 0 → `ErrFaltaCondicionIVA`; fuera de 1..99 → `ErrSolicitudInvalida` (solo forma: Int 2). **No** se fija lista cerrada de Ids (el manual no los trae, sin verificar en homologación); los inválidos para la clase los rechaza ARCA (10242/10243). Lo llaman el servicio **y** los dos adaptadores antes de cualquier E/S: un pedido sin el dato nunca sale.
- **Importes:** `dinero.FormatearPunto` (centavos → `"1500.00"`), sin `float`; parseo de `ImpTotal` de vuelta con el mismo paquete. `Validar` exige importe > 0 y `DocNro=0` si `DocTipo=99`.
- **Errores tipados** (`*dominio.Error`, como WSAA):
  - `ErrFaltaCondicionIVA`, `ErrSolicitudInvalida` (`datos_invalidos`): no salió nada.
  - `ErrWSFENoDisponible` (`arca_no_disponible`): falló sin que saliera **ningún byte** del pedido (DNS, conexión, TLS). Seguro.
  - `ErrResultadoIncierto` (`arca_incierto`), **solo en `SolicitarCAE` y es el valor por defecto**: todo lo que no sea un aprobado válido o un rechazo seguro. Incluye: cualquier byte enviado (`httptrace.WroteHeaderField`, primer encabezado) seguido de timeout o corte; **cualquier HTTP no-2xx** (4xx y 3xx incluidos); fault SOAP; respuesta ilegible o sin `FECAEDetResponse`; `Errors` con código fuera de la lista cerrada (500/501/502 y desconocidos); respuesta que no corresponde al pedido. El adaptador **no reintenta**; T-PC3-03 consulta con `FECompConsultar`. En las lecturas esos casos dan `ErrWSFENoDisponible`.
  - `*RechazoARCA` (`arca_rechazo`), solo dos vías: (a) `FECAEDetResponse.Resultado=R` (con la correspondencia validada), o (b) `Errors` cuyos códigos están **todos** en la lista cerrada de 10xxx de datos (10016, 10041, 10044–10047, 10056–10060, 10242–10246, 10238, 10247, 10249). Lleva `[]Observacion{Codigo, Mensaje}`.
  - `ErrTARechazado` (`ta_rechazado`): `Errors` 600. `ErrCUITNoIncluida` (`ta_cuit_no_incluida`): `Errors` 601. Ambos son "no emitido" (ARCA no procesó).
  - `Resultado=A` con `Observaciones` (10236, 10237) es aprobado: las observaciones vuelven en la respuesta.
- **Correspondencia (aprobado o R):** `FeCabResp.PtoVta`/`CbteTipo` iguales a los pedidos, `CbteDesde = CbteHasta = Nro`; en A, `CAE` de 14 dígitos y `CAEFchVto` `yyyymmdd` legible. Si algo falla → incierto. El CAE se toma de `FECAEDetResponse`, no de la cabecera.
- **`RespuestaCAE`:** `CAE`, `VenceCAE`, `Observaciones`, `RequestXML` y `ResponseXML` (ambos por el filtro), para que T-PC3-03 los guarde.
- **Filtro de secretos** (`filtro.go`): reemplaza el valor de `Token` y `Sign` (y cualquier aparición literal de sus valores) por `***` en `RequestXML`, `ResponseXML`, texto de faults y en el `Error()` de todo error que devuelva el adaptador (incluido lo envuelto). Logs: operación, CUIT, código; nunca XML.
- **Adaptador real** (`wsfe.Cliente`): URLs `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` y `https://servicios1.afip.gov.ar/wsfev1/service.asmx` (constantes, solo código no-test). `http.Client` con `CheckRedirect` que devuelve `http.ErrUseLastResponse` (nunca sigue un 3xx: no reenvía el pedido a otro host). Timeout 30 s para `FECAESolicitar`, 15 s el resto (`ConTimeout` para pruebas). Una request por llamada.
- **Adaptador falso** (`falso.WSFE`), mismas reglas: número por (CUIT, PV, tipo); `Nro ≠ último+1` → `RechazoARCA` 10016; `Fecha` anterior a la del último → 10016; sin condición → **10245** (el manual nombra 10245/10246 sin distinguirlos, ver `investigacion-wsfev1.md` §Códigos; **a confirmar en T-PC3-10**); CAE determinista de 14 dígitos, vence +10 días; `ConsultarComprobante` devuelve lo emitido y 602 si no existe. Perillas: `Err` (antes de emitir), `EmitirYPerderRespuesta` (emite y devuelve `ErrResultadoIncierto`: RN-10), `TARechazadoVeces`, `Rechazar(codigo)`; registro de solicitudes.
- **Servicio** (`servicio.ClienteWSFE`): lee CUIT activo y `punto_venta` (falta → `ErrSinPuntoVenta`, 409), pide el TA (`ProveedorTA.ObtenerTA`) y llama. No corre dentro de ninguna transacción. Sin TA y sin internet: el error de WSAA sale rápido.
  - **601:** no toca el TA (es CUIT/certificado mal asociado, renovar no lo arregla); devuelve el error.
  - **600 (opción conservadora):** `InvalidarTA` **no borra** `ta_cifrado` ni la copia válida: pide un TA nuevo a WSAA bajo el candado del CUIT y reemplaza (guardado normal) **solo si WSAA entrega uno**. Si WSAA contesta `alreadyAuthenticated` u otro error, se conserva el TA guardado y se devuelve `ErrTARechazado`. En lecturas, **un** reintento solo si hubo reemplazo; en `SolicitarCAE` nunca reintenta (hueco 6).
- **Menores de T-PC3-01 absorbidos:** 409 de certificado vencido (`ObtenerTA` → `ErrCertificadoGuardadoVencido`; la carga de un vencido sigue en 400); TA en memoria usado solo si su `Huella` coincide con la del certificado; re-anotado (no es de WSFE): error SQL de `LeerTA` tomado como TA ilegible. Ya no hace falta `BorrarTA`.
- **Datos:** sin migraciones ni SQL nuevo. **Estados (7.4):** ninguno (los cambia T-PC3-03). **Outbox:** no.
- **API:** sin endpoints nuevos (hueco 1): la emisión la expone T-PC3-04 y la prueba real T-PC3-10. **Frontend:** nada.

## Plan de pruebas
Todas con `httptest` o el falso; ninguna nombra hosts de ARCA (`TestSinARCAReal`).

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| **Tanda 1 — dominio** | | | |
| `TestValidarSolicitudCAE_RN11_CP23` | tabla | RN-11, CP-23: 0 → `ErrFaltaCondicionIVA`; 100 → inválida; 7/15 aceptados (sin lista cerrada); doc 99 con número; importe ≤ 0; tipo 13 | `dominio/wsfe_test.go` |
| `TestNuevaFacturaC_Condicion5_RN11` | tabla | RN-11 (5 por defecto; 1/4/6 se respetan) | idem |
| `TestFechaCbte_BuenosAires` | tabla | borde de medianoche UTC/BA | idem |
| `TestRechazoARCA_ListaCerrada` | tabla | `Tiene(10016)`; códigos de la lista → rechazo; 500, 999, 10999 → no | idem |
| **Tanda 2 — adaptador real con `httptest`** | | | |
| `TestFECAESolicitar_XML_CP23` | integración | CP-23, RN-11: `CondicionIVAReceptorId`=5 tras `MonCotiz`, orden, `SOAPAction`, sin `Iva`, `"1500.00"`, `CbteFch` de `Fecha` | `adaptadores/wsfe/cliente_test.go` |
| `TestFECAESolicitar_SinCondicion_NoSale_CP23` | integración | CP-23: 0 requests al servidor | idem |
| `TestFECAESolicitar_Respuestas` | tabla | A con CAE; A con Obs 10237; R 10016; `Errors` 10245 → rechazo; 600 → `ErrTARechazado`; 601 → `ErrCUITNoIncluida` | idem |
| `TestFECAESolicitar_Incierto_RN10` | tabla | RN-10, RNF-13: timeout tras enviar, corte a mitad del cuerpo, 5xx, 4xx, 302 (sin seguirlo: 1 sola request y ninguna al destino), fault, ilegible, `Errors` 500/desconocido → `ErrResultadoIncierto` | idem |
| `TestFECAESolicitar_NoCorresponde_Incierto` | tabla | PtoVta/CbteTipo/CbteDesde/Hasta distintos, CAE de 13 o con letras, `CAEFchVto` ilegible, A sin CAE → incierto | idem |
| `TestFECAESolicitar_SinConexion` | integración | servidor cerrado (0 bytes) → `ErrWSFENoDisponible` | idem |
| `TestFECompUltimoAutorizado` | tabla | CU-02 p. 3; `CbteNro=0` sin `Errors` → 0; con `Errors` (incl. 602) → error, nunca 0 | idem |
| `TestFECompConsultar` | tabla | `CodAutorizacion`/`FchVto`/`ImpTotal`/`DocTipo`/`DocNro`/`CbteFch`; solo 602 → no existe; `ResultGet` vacío, 602+otro, 500, número distinto → error | idem |
| `TestFEParamGetCondicionIvaReceptor` | tabla | `ClaseCmp=C`; lista parseada | idem |
| `TestWSFE_SinTokenNiSign_RNF04` | integración | `RequestXML`, `ResponseXML` con eco del token, fault con el token, `Error()` de errores envueltos y logs: sin `Token`/`Sign` | idem |
| **Tanda 3 — falso, servicio, menores** | | | |
| `TestWSFEFalso_Numeracion_RN11` | tabla | consecutivo, salto/repetido → 10016, fecha anterior, sin condición → 10245, condición registrada = 5 | `adaptadores/falso/wsfe_test.go` |
| `TestWSFEFalso_RespuestaPerdida_RN10` | integración | incierto y luego `Consultar` devuelve el CAE | idem |
| `TestClienteWSFE_TA600_Conservador` | tabla | lectura: renueva y reintenta 1 vez; WSAA `alreadyAuthenticated` → TA guardado intacto y sin reintento; `SolicitarCAE`: no reintenta | `servicio/wsfe_test.go` |
| `TestClienteWSFE_601_NoInvalida` | integración | 601: TA intacto, 0 pedidos a WSAA | idem |
| `TestClienteWSFE_SinPuntoVenta_SinTA` | integración | 409; sin red y sin TA falla rápido | idem |
| `TestTAMemoriaHuella_RF09` | integración | menor de huella | `servicio/ta_test.go` |
| `TestProbarConexion_CertVencido409_RF09` | integración | menor 409 | `adaptadores/http/rutas_test.go` |
| `TestSinARCAReal` (ampliada) | guardarraíl | `wsfeDe("falso")` | `cmd/server/sin_arca_real_test.go` |

## Verificación
- `make test`, `make lint`. Sin `make test-e2e` (no toca la caja).
- Criterio manual: ninguno (sin pantalla). [Persona]: homologación real en T-PC3-10.

## Decisiones
- ADR 0038 (con aprobación): cliente WSFEv1 `net/http` + `encoding/xml` sin SDK; URLs por `POS_ARCA`; incierto como valor por defecto en `SolicitarCAE`, lista cerrada de rechazos, sin redirecciones y sin reintento; `CondicionIVAReceptorId` validada antes de salir (solo forma); `Fecha` como parámetro; política 600 conservadora y 601 sin invalidar, con el **riesgo `alreadyAuthenticated`**; CP-23 se cumple en esta tarea con pruebas de tipo **Homologación simulada** (`httptest`/falso) y la **corrida real queda para T-PC3-10 [Persona]**; sin endpoint; Red en CLAUDE.md (WSFEv1 solo al facturar/consultar).
- Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-seguridad (`cmd/server`, filtro de token/sign, redirecciones), revisor-pruebas (riesgo alto), revisor-dinero (importes ida y vuelta).

## Fuera de alcance
- Cola por CUIT+PV, guardar el número antes de enviar, reintento con consulta y comparación con `ComprobanteARCA` (T-PC3-03); política por pago (T-PC3-04); NC y `CbtesAsoc` (T-PC3-07); cache de condiciones (T-PC3-05); error SQL de `LeerTA` (re-anotado).

## Riesgos
- XML y orden de campos sin probar contra el WSDL real: golden en pruebas; confirma T-PC3-10.
- Namespace por defecto en vez de prefijo `ar:`: válido en XML; si el .asmx lo rechaza, cambio chico en `xml.go`.
- `alreadyAuthenticated`: tras un 600 con TA vigente en ARCA, WSAA puede negar uno nuevo; por eso no se borra el guardado y el CUIT sigue con el TA anterior hasta que venza (se informa con el error de WSAA).
- Incierto por defecto: más consultas de las necesarias en casos raros (4xx, códigos nuevos); preferible a duplicar un CAE.
- Lista cerrada de rechazos y código 10245 del falso: armados desde el manual, a confirmar en T-PC3-10.
- Alternativas descartadas: SOAP 1.2 o SDK de terceros (dependencia sin ADR); borrar el TA ante 600 (puede dejar el CUIT sin TA); lista cerrada de Ids de condición IVA (no verificada).
