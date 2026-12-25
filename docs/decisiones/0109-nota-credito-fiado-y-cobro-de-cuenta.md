# 0109 — Nota de Crédito de fiados y cobros de cuenta, y qué vuelve a ser facturable

- Estado: aceptada (2026-12-23; el Dueño delegó las decisiones)
- Origen: propuesta 0114
- Requisitos: RF-38, RF-21, RN-01, RN-04
- Cambia: ADR 0093 (la «C» de una venta ya no es única para siempre) y ADR 0097 (se quita su límite conocido)

## Decisión
- **Fiado anulado con NC sin devolución.** Con la Nota de Crédito autorizada (CAE), el cargo vuelve a ser facturable por lo anulado: el pago posterior (digital, o efectivo con «Hacer factura») lo factura. No se toca ninguna fila: la vista `venta_refacturable` calcula lo disponible y `imputacion_cc_refacturada` anota cuánto de cada imputación lo usó.
- **«C» de nuevo.** `POST /api/ventas/{id}/factura-de-nuevo` (PIN) emite una «C» por lo anulado y no usado por un pago. No va si la venta tiene devoluciones. Repetirla devuelve la misma. El índice de una «C» por venta ignora las descartadas y las que tienen NC.
- **Con qué receptor y CUIT sale la «C» de nuevo** (2026-12-25, auditoría I31). Sin corregir nada, con los de la **última** «C» de la venta (no la primera). El POST acepta `receptor`, validado como en «Reenviar» (forma del documento y tope de RN-09 congelado en la venta), y `cuit`, validado como al cobrar con `C` (CUIT listo para facturar y rubros de la venta; si le falta alguno, 409 `rubro_no_habilitado_c` salvo `rubro_confirmado`, que deja `RUBRO_CONFIRMADO`). `GET` en la misma ruta dice cómo saldría, con el documento enmascarado, y los CUIT para elegir. La auditoría guarda el CUIT y si se corrigió algo, nunca el documento.
- **Factura de un cobro de cuenta.** `POST /api/fiscal/comprobantes/{id}/nota-credito` (PIN, `clave_solicitud`): total o parcial, con el mismo CUIT, PV y receptor; la NC lleva el `pago_id`.
- **Devolver un fiado ya facturado.** El ajuste hereda lo facturado (`ajuste_cc_facturado`). Si solo una parte estaba facturada, al cubrir un fiado nuevo salen dos imputaciones del mismo par, una facturable y otra no (`UNIQUE(abono, cargo, facturable)`, migración 0110); si las dos son del mismo tipo, van juntas en una.
- El motivo de la NC enmascara los números de documento antes de guardarse.
- Migraciones 0103 y 0110.

- La factura de un pago digital se vuelve a hacer por la misma ruta, con `pago_id` (ADR 0124).

## Límite
Una NC **parcial** de la factura de un cobro de cuenta no devuelve el cargo a «sin facturar»: el excedente de ese cobro sigue contando como facturado.
