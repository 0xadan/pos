# 0038 — ARCA: cliente WSFEv1 (Factura C y NC C) con net/http, incierto por defecto

- Estado: aceptada (2026-12-11). Pendiente de confirmar en T-PC3-10 (homologación real): los puntos de la sección Consecuencias marcados como "sin verificar".
- Tarea: T-PC3-02
- Requisitos: RN-10, RN-11, RN-19, RNF-04, RNF-13, CP-23 (CP-24 queda para T-PC3-03)

## Contexto
Para facturar hace falta pedir a WSFEv1 el número (`FECompUltimoAutorizado`), el CAE (`FECAESolicitar`), consultar un comprobante (`FECompConsultar`) y leer la lista de condiciones de IVA del receptor (`FEParamGetCondicionIvaReceptor`). La ARCA puede responder de tres maneras: aprobado (`A`), rechazado (`R`) o no responder. Si no responde, el comprobante puede haber quedado autorizado igual, y reenviar a ciegas duplicaría la numeración (RN-10). El manual v4.8 (RG 4291) exige `CondicionIVAReceptorId` desde la RG 5616: la falta rechaza con 10245/10246.

El stack de CLAUDE.md no incluye librería de ARCA. El WSAA ya está resuelto con `net/http` (ADR 0037).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Cliente SOAP 1.1 propio con `net/http` y `encoding/xml` (árbol genérico), una solicitud por llamada | Sin dependencias nuevas; mismo criterio que WSAA; el XML se controla al byte | Parser propio: hay que probarlo y reabrirlo si ARCA cambia el WSDL |
| B. Librería SOAP de terceros | Menos código propio | Dependencia nueva que exige aprobación del Dueño; mantenimiento ajeno |
| C. Generar el cliente desde el WSDL | Tipos fieles al contrato | Generador y código grande y difícil de revisar; el WSDL del manual tiene detalles (el nombre de `FEParamGetCondicionIvaReceptor`) que no cierran solos |

## Decisión
**Opción A.** Lo que se decide:

1. **Diseño del cliente.** Paquete `fiscal/adaptadores/wsfe`: `cliente.go` arma cada sobre con `net/http`, timeout de 30 s por defecto (configurable), sin redirecciones y una solicitud por llamada. Las URLs salen de `POS_ARCA`: homologación `https://wswhomo.afip.gov.ar/wsfev1/service.asmx`, producción `https://servicios1.afip.gov.ar/wsfev1/service.asmx`, y `falso` no llama a nadie. El puerto `dominio.WSFE` y las respuestas son tipos propios; el dominio no importa `net/http`.
2. **Incierto por defecto.** Si no se sabe si ARCA recibió o procesó el pedido, la respuesta es `ErrResultadoIncierto`, no un rechazo. Solo se considera "no salió nada" cuando `httptrace.GotConn` no vio conexión (`ErrWSFENoDisponible`). Un `A` válido exige CAE de 14 dígitos, vencimiento `yyyymmdd`, y que `PtoVta`, tipo y número coincidan con el pedido. Cualquier otra cosa contradictoria es incierta.
3. **`R` siempre es rechazo.** Si la respuesta corresponde al pedido, `R` devuelve `RechazoARCA` con las observaciones, aunque el código no esté en la lista cerrada de `EsRechazoSeguro`. La lista solo vale para `Errors` sin detalle. Así el comprobante pasa a `RechazadaARCA` y no queda en limbo.
4. **`Errors` con detalle es incierto**, salvo que venga sin detalle y el código esté en la lista cerrada (rechazo).
5. **Códigos de token.** 601 (CUIT no incluida en el TA) no invalida el TA: el TA está bien y la falla es de la cuenta. 600 (TA rechazado) pide un TA nuevo de forma conservadora: si WSAA no lo entrega, se conserva el guardado (`InvalidarTA` nunca borra). Un 600 en `SolicitarCAE` no reintenta esa solicitud: es un error de autenticación, no una respuesta sobre el comprobante, y el próximo intento usa el TA renovado.
6. **CP-23 es de tipo Homologación.** Las pruebas de `make test` usan `httptest` y el falso; ningún test contacta ARCA. La corrida contra la homologación real queda para T-PC3-10 [Persona], con certificados de homologación del Dueño que nunca entran al repositorio.
7. **Fecha como parámetro.** `NuevaFacturaC` y `SolicitarCAE` reciben la fecha (`time.Time`), no la leen del reloj. `FechaCbte` convierte a `yyyymmdd` en America/Argentina/Buenos_Aires (con `time/tzdata`, y si no carga, UTC-3 fijo). Así las pruebas fijan la fecha y el mismo código sirve para la fecha de la PC.
8. **Id de condición IVA sin verificar.** `CondicionIVAReceptorId` por defecto es 5 (Consumidor Final). El 6 (Responsable Monotributo) viene de conocimiento previo, no del manual, que no publica los Id. Se confirma en homologación con `FEParamGetCondicionIvaReceptor` (clase C) antes de usar cualquier otro valor.
9. **Código 10245 del falso a confirmar.** El falso devuelve `ErrFaltaCondicionIVA` sin condición (sin llamar a nadie) y solo con la perilla `Rechazar` simula el 10245 de ARCA. El código y su texto se confirman en homologación.

## Consecuencias
- Cambios en `CLAUDE.md`: sí. Stack (ARCA WSFEv1 con `net/http` sin SDK, URLs por `POS_ARCA`) y Red (WSFEv1 solo al facturar o consultar un comprobante). Se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.
- Sin dependencias nuevas en `go.mod` ni en el lock.
- **Riesgo `alreadyAuthenticated` (medio).** Si se pide un TA nuevo mientras WSAA tiene uno vigente, WSAA responde `alreadyAuthenticated` (`ErrTAYaEmitido`). Por ADR 0037 el TA guardado se usa hasta vencer. El riesgo es perder el TA guardado (base dañada) con un TA vigente en WSAA: hay que esperar al vencimiento. Se confirma en T-PC3-10.
- **Sin verificar (confirmar en homologación):** Id 5 y 6 de condición IVA; código 10245 y su texto; el orden de los elementos del XML (el manual advierte que el parser .asmx puede ser sensible al orden).
- Los XML de solicitud y respuesta se limpian de `Token` y `Sign` antes de salir del adaptador. Sin texto de ARCA en los errores (`ErrWSFENoDisponible`, `ErrResultadoIncierto`, `ErrTARechazado`, `ErrCUITNoIncluida`). `RechazoARCA.Error()` todavía incluye texto de ARCA: queda para mostrar un mensaje fijo al cablear la API (T-PC3-03).
- Fuera de esta decisión: la cola por CUIT y PV y la idempotencia con `FECompConsultar` (T-PC3-03, RN-10, CP-24); la política por pago (T-PC3-04); el cableado en `cmd/server` (T-PC3-03).

## Cómo se revierte
- Código: quitar `adaptadores/wsfe` y dejar el falso (el puerto `dominio.WSFE` no cambia).
- Si ARCA cambia el orden de los elementos o los Id: corregir `cliente.go` y los tests con la respuesta real de homologación; no se toca la base.
- Si una factura quedó incierta: se consulta con `FECompConsultar` antes de reintentar (T-PC3-03). Nunca se reenvía a ciegas.
