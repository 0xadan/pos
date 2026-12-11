# Investigación: WSFEv1 (ARCA) — consultado 2026-12-11

Fuente principal: manual del desarrollador **v4.8** (RG 4291, revisión 01-12-2026), [PDF](https://www.arca.gob.ar/ws/documentacion/manuales/manual-desarrollador-ARCA-COMPG.pdf), listado en [Webservices de factura electrónica](https://www.arca.gob.ar/ws/documentacion/ws-factura-electronica.asp). SOAPAction y namespace verificados contra el [WSDL de homologación](https://wswhomo.afip.gov.ar/wsfev1/service.asmx?WSDL).

## URLs
- WSFEv1 homologación: `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` (WSDL con `?WSDL`).
- WSFEv1 producción: `https://servicios1.afip.gov.ar/wsfev1/service.asmx`.
- WSAA: no está en este manual (ver ADR 0037); el `service` del TRA es `wsfe`.

## Transporte
- Namespace: `http://ar.gov.afip.dif.FEV1/` (prefijo `ar`). SOAP 1.1 (`soapenv` = `http://schemas.xmlsoap.org/soap/envelope/`); el WSDL también publica SOAP 1.2.
- `SOAPAction` (SOAP 1.1, `Content-Type: text/xml; charset=utf-8`): `"http://ar.gov.afip.dif.FEV1/<Operación>"`, ej. `.../FECAESolicitar`, `.../FECompUltimoAutorizado`, `.../FECompConsultar`, `.../FEParamGetCondicionIvaReceptor`.
- Todas las operaciones llevan `<ar:Auth><ar:Token/><ar:Sign/><ar:Cuit/></ar:Auth>` (Cuit = emisor, long, sin guiones).
- Las respuestas traen `soap:Header/FEHeaderInfo` (ambiente, fecha, id): informativo, no hay que procesarlo.

## FECompUltimoAutorizado
```xml
<ar:FECompUltimoAutorizado><ar:Auth>…</ar:Auth><ar:PtoVta>1</ar:PtoVta><ar:CbteTipo>11</ar:CbteTipo></ar:FECompUltimoAutorizado>
```
Respuesta: `FECompUltimoAutorizadoResult` con `PtoVta`, `CbteTipo`, `CbteNro` (0 si no hay ninguno), `Errors/Err`, `Events/Evt`.

## FECAESolicitar (Factura C = 11, NC C = 13)
```xml
<ar:FECAESolicitar><ar:Auth>…</ar:Auth>
 <ar:FeCAEReq>
  <ar:FeCabReq><ar:CantReg>1</ar:CantReg><ar:PtoVta>1</ar:PtoVta><ar:CbteTipo>13</ar:CbteTipo></ar:FeCabReq>
  <ar:FeDetReq><ar:FECAEDetRequest>
   <ar:Concepto>1</ar:Concepto><ar:DocTipo>96</ar:DocTipo><ar:DocNro>30111222</ar:DocNro>
   <ar:CbteDesde>8</ar:CbteDesde><ar:CbteHasta>8</ar:CbteHasta><ar:CbteFch>20261211</ar:CbteFch>
   <ar:ImpTotal>1500.00</ar:ImpTotal><ar:ImpTotConc>0</ar:ImpTotConc><ar:ImpNeto>1500.00</ar:ImpNeto>
   <ar:ImpOpEx>0</ar:ImpOpEx><ar:ImpTrib>0</ar:ImpTrib><ar:ImpIVA>0</ar:ImpIVA>
   <ar:MonId>PES</ar:MonId><ar:MonCotiz>1</ar:MonCotiz>
   <ar:CondicionIVAReceptorId>5</ar:CondicionIVAReceptorId>
   <ar:CbtesAsoc><ar:CbteAsoc><ar:Tipo>11</ar:Tipo><ar:PtoVta>1</ar:PtoVta><ar:Nro>7</ar:Nro>
     <ar:Cuit>20111111112</ar:Cuit><ar:CbteFch>20261210</ar:CbteFch></ar:CbteAsoc></ar:CbtesAsoc>
  </ar:FECAEDetRequest></ar:FeDetReq>
 </ar:FeCAEReq></ar:FECAESolicitar>
```
- El orden de los elementos sigue el del manual (el parser .asmx puede ser sensible al orden): `Concepto, DocTipo, DocNro, CbteDesde, CbteHasta, CbteFch, ImpTotal, ImpTotConc, ImpNeto, ImpOpEx, ImpTrib, ImpIVA, [FchServ*], MonId, MonCotiz, [CanMisMonExt], CondicionIVAReceptorId, CbtesAsoc, Tributos, Iva, …`. Para Factura 11 se omite `CbtesAsoc`.
- Tipo C: `ImpTotConc = 0`, `ImpOpEx = 0`, `ImpIVA = 0` (10044/10047) y **no se informa el array `Iva`**. `ImpNeto` es el subtotal; `ImpTotal = ImpNeto + ImpTrib`. `ImpTotConc`, `ImpOpEx`, `ImpIVA`, `ImpTrib` son obligatorios (mandar `0`).
- Concepto 1 (productos): no van `FchServDesde/Hasta/FchVtoPago`.
- Fechas `yyyymmdd` (String 8). `CbteFch`: puede omitirse o estar en N±5 días (N = día del envío) y en el mes de presentación; además no puede ser anterior al último comprobante emitido de ese tipo y PV (10016, ver abajo).
- Importes: decimal con punto, hasta 2 decimales (13+2); 10056 si la precisión es mayor. `MonCotiz` 4+6 decimales; para PES = `1`.
- `CondicionIVAReceptorId` (Int 2): obligatorio desde la RG 5616 (con v4.8, la falta rechaza: 10245/10246). Valor inválido: 10242; incompatible con la clase del comprobante: 10243.
- NC C: `CbtesAsoc/CbteAsoc` con `Tipo`, `PtoVta`, `Nro` (obligatorios; `Cuit` y `CbteFch` opcionales). Reglas: Tipo > 0, PtoVta 1..99998, Nro 1..99999998 (10057–10059); sin repetidos ni el mismo comprobante (10060); si el PV asociado es electrónico, el comprobante tiene que existir (10041). Observación 10237: el importe de la NC supera al del comprobante asociado.
- Cada solicitud nueva con `CantReg = 1`; si se manda un lote y falla uno, los siguientes quedan sin procesar (no usarlo).

### Respuesta
```xml
<FECAESolicitarResponse xmlns="http://ar.gov.afip.dif.FEV1/"><FECAESolicitarResult>
 <FeCabResp><Cuit>20111111112</Cuit><PtoVta>1</PtoVta><CbteTipo>11</CbteTipo>
  <FchProceso>20261211114927</FchProceso><CantReg>1</CantReg><Resultado>A</Resultado><Reproceso>N</Reproceso></FeCabResp>
 <FeDetResp><FECAEDetResponse><Concepto>1</Concepto><DocTipo>96</DocTipo><DocNro>30111222</DocNro>
  <CbteDesde>8</CbteDesde><CbteHasta>8</CbteHasta><CbteFch>20261211</CbteFch>
  <Resultado>A</Resultado><CAE>63288001286615</CAE><CAEFchVto>20261221</CAEFchVto></FECAEDetResponse></FeDetResp>
</FECAESolicitarResult></FECAESolicitarResponse>
```
- `FeCabResp.Resultado`: A aprobado, R rechazado, P parcial (solo con lotes). El resultado por comprobante está en `FECAEDetResponse.Resultado`: **mirar este** para el CAE.
- Rechazo del comprobante: `Resultado=R`, `CAE` vacío y `Observaciones/Obs/{Code,Msg}`. Aprobado puede traer `Observaciones` (ej. 10236, 10237: informativas, no rechazan).
- Errores generales (auth, formato, emisor, `CondicionIVAReceptorId` fuera de rango, etc.): `Errors/Err/{Code,Msg}` a nivel `FECAESolicitarResult`, a veces sin `FeDetResp`. Además puede venir `Events/Evt`.
- Errores de infraestructura en `Errors`: 500 (aplicación), 501/502 (base), 600 (token/sign no corresponden), 601 (CUIT no incluida en el token), 602 (sin datos).
- Observación: el manual dibuja `Observaciones` a veces envuelto en `Obs` y a veces al revés; parsear de forma tolerante buscando `Code`/`Msg` bajo cualquier nodo `Obs`/`Observaciones`.

## FECompConsultar
```xml
<ar:FECompConsultar><ar:Auth>…</ar:Auth>
 <ar:FeCompConsReq><ar:CbteTipo>11</ar:CbteTipo><ar:CbteNro>8</ar:CbteNro><ar:PtoVta>1</ar:PtoVta></ar:FeCompConsReq></ar:FECompConsultar>
```
Respuesta `FECompConsultarResult/ResultGet` con los datos enviados (`Concepto, DocTipo, DocNro, CbteDesde, CbteHasta, CbteFch, Imp*, MonId, MonCotiz, CbtesAsoc…`) más `Resultado`, **`CodAutorizacion`** (es el CAE; ojo, no se llama `CAE`), `EmisionTipo` (`CAE`), **`FchVto`** (vencimiento del CAE), `FchProceso` y `Observaciones`. Si el número no existe: `Errors` (típico 602 "no existen datos"). El manual lo prevé justamente para el timeout: no reenviar a ciegas, consultar.

## FEParamGetCondicionIvaReceptor
```xml
<ar:FEParamGetCondicionIvaReceptor><ar:Auth>…</ar:Auth><ar:ClaseCmp>C</ar:ClaseCmp></ar:FEParamGetCondicionIvaReceptor>
```
- `ClaseCmp` (opcional): `A`, `ALEY`, `B`, `C` o `49`; sin él lista todas las combinaciones. Otro valor: error 10244.
- Respuesta: `ResultGet/CondicionIvaReceptor` repetido con `Id` (int), `Desc`, `Cmp_Clase`.
- Ojo: el XML de request del manual escribe por error el elemento como `FEParamGetCondicionFrenteIvaReceptor`; la operación del WSDL (y la SOAPAction) es `FEParamGetCondicionIvaReceptor`.
- Los Id concretos no figuran en el manual (hay que pedirlos). Sin verificar contra homologación: 5 = Consumidor Final, 6 = Responsable Monotributo, 4 = IVA Sujeto Exento, 1 = IVA Responsable Inscripto, 7 = Sujeto No Categorizado, 15 = IVA No Alcanzado. Para clase C se debe cachear la lista con `ClaseCmp=C`.

## Códigos relevantes
| Código | Significado |
| :-- | :-- |
| 10016 | `CbteDesde` debe ser el último autorizado + 1 (ej. de la doc: "comp. 4 no coincide con el próximo a autorizar"); también rige que `CbteFch` no sea anterior al último comprobante del tipo y PV. Va como observación con `Resultado=R`. |
| 10242 / 10243 | Condición IVA receptor no permitida / no válida para la clase. Rechazo. |
| 10245 / 10246 | Falta `CondicionIVAReceptorId` (obligatorio por RG 5616). Rechazo. |
| 10244 | `ClaseCmp` inválida (solo en FEParamGet…). |
| 10236 / 10237 | Obs.: monto sobre el tope de la categoría de Monotributo / NC mayor al comprobante asociado. |
| 10238, 10247, 10249 | CUIT receptora inexistente / inactiva / fallecida. |
| 10044, 10045, 10047, 10056 | Importes de tipo C (OpEx, Neto, IVA) / precisión de decimales. |
| 600, 601 | Token/sign no corresponden / CUIT no incluida en el token. |

## Diferencias con la skill y el documento maestro
- La skill (`arca-wsfev1`) coincide en URLs, campos y flujo. Faltaba aclarar: en `FECompConsultar` el CAE viene como `CodAutorizacion` y el vencimiento como `FchVto`; en tipo C no se envía `Iva` y `ImpTotConc`/`ImpOpEx`/`ImpTrib` van en 0; `CbteFch` está limitada a ±5 días y no puede ser anterior al último comprobante.
- `CondicionIVAReceptorId` ya es de rechazo (no opcional) en el manual 4.8.
- La skill dice "ImpTotal = ImpNeto"; con `ImpTrib = 0` es correcto (la fórmula es `ImpNeto + ImpTrib`).
