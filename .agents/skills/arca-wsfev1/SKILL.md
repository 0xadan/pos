---
name: arca-wsfev1
description: Facturación electrónica ARCA para monotributistas del POS — WSAA (TRA firmado, TA cacheado), WSFEv1 (FECompUltimoAutorizado, FECAESolicitar con CondicionIVAReceptorId, FECompConsultar, FEParamGetCondicionIvaReceptor), Factura C 11 y NC C 13, cola por CUIT+PV+tipo, idempotencia por número guardado, QR de ARCA, contingencia y topes de Monotributo. Usala en todo el módulo fiscal (etapa PC-3) y cuando se planifique algo que dependa de él.
---

# ARCA: WSAA + WSFEv1

Fuentes: documento maestro CU-02, RF-09/10/11/38/54/55/70, RN-01/02/04/09/10/11/16/19, 7.3, 7.4. **Verificar con `investigador-apis` lo vigente antes de implementar** (ARCA cambia normas y URLs).

## Entornos
| Servicio | Homologación (pruebas) | Producción |
| :--- | :--- | :--- |
| WSAA | `https://wsaahomo.afip.gov.ar/ws/services/LoginCms` | `https://wsaa.afip.gov.ar/ws/services/LoginCms` |
| WSFEv1 | `https://wswhomo.afip.gov.ar/wsfev1/service.asmx` | `https://servicios1.afip.gov.ar/wsfev1/service.asmx` |
`make test` usa el **adaptador falso** (y un transporte solo-loopback en `cmd/server`); ninguna prueba automática llega a ARCA. La homologación real sale por dos caminos: `pos-server homologacion` a mano, con `POS_ARCA=homologacion`, en una base propia que nunca es la del local (ADR 0049); o la caja con `POS_ARCA=homologacion`, cuya base queda registrada con ese entorno (ADR 0066). Una base con comprobantes de homologación no arranca con `POS_ARCA=produccion`. El paso a producción está en `docs/runbooks/produccion-arca.md`. Producción **nunca** en pruebas (guardarraíles lo bloquea).

## WSAA
- TRA (XML con `uniqueId`, `generationTime`, `expirationTime`, `service=wsfe`) firmado CMS/PKCS#7 con el certificado y la clave del CUIT → `loginCms` → TA (`token`, `sign`, vence ~12 h).
- Firma CMS propia con `crypto` y `encoding/asn1` de la biblioteca estándar, sin dependencias nuevas (ADR 0037).
- TA cacheado **cifrado** en disco (`ta_cifrado`) y reutilizado hasta vencer (criterio de T-PC3-01). WSAA rechaza horas desfasadas: NTP activo (RNF-15).

## WSFEv1 — Factura C (11) / NC C (13)
1. `FECompUltimoAutorizado(PtoVta, CbteTipo)` → `n`.
2. **Guardar `n+1` en el comprobante** (estado `PendienteCAE`) antes de enviar.
3. `FECAESolicitar` con: `CantReg 1`, `CbteTipo`, `Concepto 1` (productos), `DocTipo` (99 sin identificar / 96 DNI / 80 CUIT / 86 CUIL) y `DocNro` (0 si 99), `CbteDesde = CbteHasta = n+1`, `CbteFch` (aaaammdd, hora de Buenos Aires), `ImpTotal = ImpNeto` (C sin IVA discriminado), `ImpIVA 0`, `ImpTrib 0`, `ImpOpEx 0`, `MonId PES`, `MonCotiz 1`, **`CondicionIVAReceptorId`** (5 = Consumidor Final por defecto, RN-11), y en NC `CbtesAsoc` obligatorio con la factura original (`Tipo` 11, `PtoVta`, `Nro`, `Cuit` y `CbteFch`; va después de `CondicionIVAReceptorId`; ADR 0044).
4. Respuesta `A` → CAE + `CAEFchVto` → `FacturadaCAE`. `R` → `RechazadaARCA` y libera número y fecha, solo si no hubo envío previo sin consultar; con envío previo se consulta antes (ADR 0039). El mensaje de ARCA no va a logs ni a `ultimo_error`.
5. **Respuesta perdida / error de red** → `FECompConsultar(CbteTipo, PtoVta, n+1)` antes de reintentar (RN-10, CP-24, ADR 0039): mismo contenido → adoptar el CAE; otro contenido → `CONFLICTO_CAE` (incidente, no adopta); no existe y el último autorizado es n → reenviar el mismo número; cualquier otro caso → incierto (conserva el número).
- Valores de condición IVA desde `FEParamGetCondicionIvaReceptor` (cacheados).
- Importes como string con 2 decimales **desde centavos sin float**.

## Cola y orden
Una cola por **CUIT + Punto de Venta + tipo de comprobante** (ADR 0039; una NC no espera a la factura de su PV), procesada de a un comprobante (la numeración es secuencial). Varias colas en paralelo están bien. Un número en vuelo por CUIT + PV + tipo, con índice único en la base como red (ADR 0039). Un incidente (`CONFLICTO_CAE`, `PV_CAMBIADO`) bloquea su serie hasta que una persona la destrabe con PIN y motivo (ADR 0045).

## Nota de Crédito (tipo 13, ADR 0044)
- La devolución crea la NC en su transacción y pide su emisión por outbox (`ComprobanteEmisionPedida`); ARCA nunca corre dentro de esa transacción. Su saldo queda reservado al insertarse: la suma de NC en `PendienteCAE` o `FacturadaCAE` no supera el monto de la factura (trigger `comprobante_fiscal_nc_alta`, vigente en la migración 0103).
- Copia CUIT, PV, `doc_tipo`, `doc_nro` y `condicion_iva_receptor` de la factura asociada. Serie propia CUIT + PV + 13 (ADR 0039).
- La factura pasa a `ConNCParcial` o `AnuladaConNC` solo con el CAE de la NC, en la misma transacción. Una NC rechazada libera su saldo y no revierte la devolución; se reenvía desde Facturación pendiente y no se descarta (ADR 0045).
- Sin `CbtesAsoc` no hay NC. El monto es el del tramo devuelto, sin detalle de ítems.
- También hay NC sin devolución, en su propia transacción, con motivo y PIN, hasta el saldo de la factura: de una venta (ADR 0093), de un cobro recibido (ADR 0048) y de un cobro de cuenta (ADR 0109). Corrige solo la factura: no mueve plata, stock ni cuenta corriente. Anulada entera la factura de un pago digital, se puede facturar de nuevo con PIN, por el mismo monto y CUIT; una sola vigente por pago (ADR 0124).

## Política (Strategy, RN-01 / RN-04 / RN-16)
- Cada pago digital (Transferencia, QR, Tarjeta) → su comprobante, por su monto, con el CUIT **de la cuenta que cobró** (si el pago se unió a un cobro recibido de otra cuenta, el de la cuenta de ese cobro; ADR 0114).
- Efectivo y fiado → ticket no fiscal; con `C`, comprobante aparte (`pago_id` NULL) con el CUIT elegido (`cuit_factura`, el único apto si hay uno), una sola `C` vigente por venta (índice `comprobante_fiscal_c_venta`: anulada con Nota de Crédito, se puede volver a emitir por lo anulado, ADR 0109). Receptor: el que se cargó en la venta, también bajo el tope (ADR 0137); si no hay, 99 / `"0"` / 5.
- `Alt+W` digital, o en efectivo con «Hacer factura por este pago» (ADR 0096): imputación FIFO a cargos en `imputacion_cc` (solo agregado) y factura la parte imputada a cargos no facturados, más el sobrante a favor una sola vez (ADR 0040, 0097). Lo imputado que cuenta se lee de `imputacion_cc_vigente` y si un cargo está facturado, de `cargo_cc_facturacion`, nunca de `movimiento_cc.facturado` (ADR 0126). Receptor: el de `movimiento_cc.receptor_*` (ADR 0042); bajo el tope, si no se manda, se guarda el documento de la ficha del cliente (ADR 0104); sin receptor y bajo el tope, o en evento sin `tope_centavos`, 99 / `"0"` / 5; sobre el tope sin receptor el evento se cierra como `omitido_receptor` (no es falla; se avisa en Facturación pendiente, ADR 0045).
- Un `VentaConfirmada` sin `politica` no factura nunca. Sin PV en un CUIT, el evento espera 5 min y crea solo los comprobantes de los CUIT que sí tienen PV (ADR 0040).
- Validaciones con el cliente presente **al abrir el cobro** (`CUIT_RUBRO`, DNI desde el tope **igual o superior**, condición IVA). El worker solo verifica.

## QR de ARCA (en la factura impresa)
`https://www.arca.gob.ar/fe/qr/?p=` + base64 de un JSON `{ver, fecha, cuit, ptoVta, tipoCmp, nroCmp, importe, moneda, ctz, tipoDocRec, nroDocRec, tipoCodAut:"E", codAut}`. Implementado en `fiscal/dominio/qr.go` (T-PC3-06, ADR 0043): `ver`, `cuit`, `nroCmp`, `codAut` van como número; `importe` > 0 y CAE distinto de "0", o no hay QR. Verificar el formato vigente contra ARCA en T-PC3-10.

## Contingencia y topes
- Plazos (ADR 0043): `FECAESolicitar` corta a los 8 s y `Emitir` completo a los 9 s (incluye el TA de WSAA). Vencido con número guardado = incierto; se consulta `FECompConsultar` antes de reintentar. Nunca reenviar a ciegas.
- `PendienteCAE` → alerta a las 24 h; ARCA no acepta comprobantes con más de 5 días corridos (RN-19). Más de 5 días: marca «Vencido» derivada (no es un estado nuevo), `Emitir` no reenvía el número, la serie queda trabada hasta el destrabe, y el reenvío toma número y fecha nuevos (ADR 0045). Corregir y reenviar una factura rechazada es solo del Dueño (ADR 0045). Un conflicto de número también se cierra con el número que dio ARCA, si coinciden los datos (ADR 0099).
- Tope anual (ADR 0046): por CUIT, Facturas con CAE − NC con CAE de los últimos 12 meses (la NC resta solo si su factura está en la ventana), más lo que el Dueño cargó como facturado fuera del sistema, por CUIT y mes (ADR 0112). Nivel, margen y sugerido usan además las facturas `PendienteCAE` (F + P); el número mostrado es solo F. Alertas 80/95%; topes por categoría con vigencia; proyección (mes = 30 días); recordatorio en enero y julio. El sugerido excluye al CUIT ≥ 100 % y posterga a los rojos; nunca cambia de CUIT solo.

## Secretos
Certificado, clave privada y TA cifrados con la clave de datos; nunca en logs, en la API ni en el repositorio. Request/response XML guardados sin `token`/`sign`.
