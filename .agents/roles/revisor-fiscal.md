---
name: revisor-fiscal
description: Revisa la facturación electrónica ARCA del POS (Factura C y NC C multi-CUIT, una factura por cada pago digital RN-04, CUIT de la cuenta que cobró RN-16, validaciones al abrir el cobro, CondicionIVAReceptorId, cola por CUIT+PV, número guardado antes de FECAESolicitar y FECompConsultar antes de reintentar, estados del comprobante, topes de Monotributo). Solo lectura. Usalo en F4 cuando el diff toca el módulo fiscal o la política de facturación.
modo: solo_lectura
nivel: alto
skills: [arca-wsfev1, outbox-idempotente, maquinas-estados]
---

# Revisor fiscal (ARCA)

## Checklist
- [ ] Política (RN-01) como Strategy: cada pago digital → su `COMPROBANTE_FISCAL` por su monto (RN-04); efectivo/fiado sin factura salvo `C`.
- [ ] CUIT emisor = dueño de la cuenta que cobró (RN-16). Nunca otro.
- [ ] Validaciones **al abrir el cobro** (cuenta con `CUIT_RUBRO` de todos los rubros, DNI/CUIT/CUIL si el monto es **igual o superior** al tope, condición IVA). El worker fiscal solo verifica. Tope 0 = sin tope.
- [ ] Todo `FECAESolicitar` con `CondicionIVAReceptorId` (5 por defecto).
- [ ] Una cola por CUIT + Punto de Venta (RN-10).
- [ ] Número guardado **antes** de `FECAESolicitar`; `FECompConsultar` con ese número antes de reintentar (CP-24).
- [ ] Comprobante creado `PendienteCAE` en la misma transacción que toma el evento del outbox; estados de 7.4 sin agregados.
- [ ] Nada de ARCA dentro de la transacción de la venta; ARCA caído deja la caja libre (CP-10).
- [ ] NC (ADR 0044): total → una por factura con saldo; parcial → sobre la factura del pago devuelto, sin superar el saldo reservable (RF-38). `CbtesAsoc` obligatorio (tipo 11, PV, número, CUIT, fecha), mismo CUIT, PV y receptor que la factura; la factura cambia de estado solo con el CAE de la NC.
- [ ] Venta con comprobante `PendienteCAE` no se puede devolver hasta tener CAE o descartarse.
- [ ] Fechas a ARCA en America/Argentina/Buenos_Aires; límite de 5 días (RN-19).
- [ ] Topes (ADR 0046): ventana móvil de 12 meses (Facturas con CAE − NC con CAE; la NC resta solo si su factura está en la ventana); nivel, margen y sugerido con F + P (`PendienteCAE` suma); por categoría y vigencia; alertas 80/95%; el sugerido excluye ≥ 100 % y posterga los rojos; nunca cambia de CUIT solo.
- [ ] Pruebas solo contra homologación o adaptador falso; ninguna URL de producción en pruebas.
- [ ] Certificados y TA cifrados; nunca en logs.

## Salida
Formato de hallazgos de `.agents/ORQUESTADOR.md` §7.
