# 0126 — Anular un cobro de cuenta corriente

- Estado: aceptada (2026-12-25, Dueño)
- Tarea: T-NUE-123 (propuesta 0122, auditoría I13)
- Requisitos: RF-21, RF-86, RF-89, RN-01, RN-12, RN-21, RN-22, RN-23, RN-26, HU-07, CP-80
- Completa: ADR 0062 (cobro de cuenta), ADR 0109 (volver a facturar lo anulado), ADR 0114 y 0122 (cobros recibidos)

## Contexto
Un cobro de cuenta cargado al cliente o por el monto equivocado no se podía deshacer. Las tablas son de solo agregado: no se puede borrar el cobro, ni sus imputaciones, ni volver a 0 la marca `movimiento_cc.facturado` de las compras que pagó.

## Decisión
1. **Registro propio, no un `PAGO` negativo.** `anulacion_cobro_cc` (una por cobro) con un `AJUSTE` positivo por el mismo monto, siempre entero. `imputacion_cc_anulada` marca las imputaciones que dejan de contar (migración `0119`).
2. **Lo que cuenta se lee de vistas.** `imputacion_cc_vigente` (sin lo anulado), `movimiento_cc_anulado` (el cobro y su `AJUSTE`: no se imputan ni entran en la antigüedad), `cobro_cc_facturable` (lo que factura un cobro; 0 si se anuló) y `cargo_cc_facturacion` (si una compra está facturada y cuánto se puede volver a facturar). **Nadie lee `movimiento_cc.facturado` para decidir**: esa marca no vuelve atrás; `cargo_cc_facturacion.facturado` sí.
3. **`imputacion_cc` sin `UNIQUE`.** Una deuda que se vuelve a abrir puede recibir otra parte del mismo abono. La unicidad pasa al trigger, que solo se afloja si esa deuda tuvo una imputación anulada. La tabla se rehízo copiando las filas tal cual.
4. **Saldo a favor.** Al reabrirse deudas, lo que el cliente tenía a favor las cubre en el momento: primero cada ajuste en la suya (la compra devuelta, la deuda inicial corregida del ADR 0120), después de la más vieja a la más nueva. Si un sobrante que ya salió en la factura de otro cobro fuera a parar a una compra que ya tiene su «C», no se anula (`saldo_ya_facturado`): esa plata quedaría facturada dos veces (RN-04, ADR 0097). Se anula primero ese otro cobro. El documento maestro no nombra este caso: **falta que el Dueño lo confirme**.
5. **Factura primero.** No se anula con factura vigente (`requiere_nota_credito`), Nota de Crédito sin autorizar (`nota_credito_en_tramite`, `nota_credito_rechazada`), factura en trámite o todavía en la cola (`factura_en_tramite`), rechazada (`factura_rechazada`) o a la espera de elegir la transferencia (`transferencia_a_elegir`). Cuenta la propia y la del cobro recibido unido; la Nota de Crédito de las dos se pide desde la ficha (`POST /api/fiscal/comprobantes/{id}/nota-credito`). No sale a la red.
6. **Caja (RN-22).** Resta en el turno abierto al anular, por medio y cuenta, y por lote en tarjeta Manual; un cierre hecho no cambia. Un lote en cero o menos no entra en la conciliación por lote. En el impreso, lo anulado en efectivo va debajo de «Cobros cuenta corriente» y lo de cada cuenta en un bloque aparte: no es plata del cajón.
7. **PIN y auditoría.** PIN del Dueño, salvo que ya esté verificado en la pantalla (ADR 0052); el permiso de devoluciones de un cajero no alcanza. `COBRO_CC_ANULADO` se guarda siempre.
8. **Idempotencia.** `clave_solicitud` obligatoria y única en `anulacion_cobro_cc`: repetirla devuelve la primera anulación (200); con otro cobro o motivo, 409 `clave_repetida`.
9. **Cupón (RN-12).** El de un cobro anulado se puede volver a cargar. Un índice único no puede mirar otra tabla: `pago_cupon_manual` queda solo para buscar y el control vive en `pago_sin_reemplazo`. El ID externo sigue siendo único siempre.
10. **Conciliación (RF-89).** Resta en el mes en que se anuló y no pide factura. Si Mercado Pago había confirmado la plata, va aparte en `cobros_anulados`.
11. **Pantalla.** «Anular» en cada cobro de la ficha del cliente (`ModalAnularCobro`); con factura ofrece la Nota de Crédito que ya existe. Al terminar, «Cobrar de nuevo a X» y «Cobrarle a otro cliente» abren el cobro de cuenta de siempre (`ModalCobroCC`) con el monto anterior. El cierre suma «Cobros de cuenta anulados» y la conciliación la pestaña «Cobros anulados», las dos solo si hubo.

## Consecuencias
- Toda consulta nueva que sume imputaciones lee `imputacion_cc_vigente`, y la que pregunte si un fiado está facturado, `cargo_cc_facturacion`.
- La «C» de una venta sigue sin llevar lo que un cobro anulado ya había facturado cuando nació: lo vuelve a facturar el cobro correcto.
- «Facturar de nuevo» una «C» suma ese adelanto solo si cubría **parte** del fiado. Si lo cubría entero, el fiado lo factura siempre el cobro correcto y la «C» sale por lo que llevaba la anulada (T-NUE-140, migración `0125`): si no, la misma plata se facturaba dos veces en una venta mixta.
- Anular no devuelve plata ni desarma la unión con el pago de Mercado Pago.

## Cómo se revierte
Quitar la ruta y la acción. Las tablas y las vistas quedan: explican anulaciones ya hechas.
