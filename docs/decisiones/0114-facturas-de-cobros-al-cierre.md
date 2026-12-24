# 0114 — La factura automática de un cobro recibido sale al Cierre Z

- Estado: aceptada (2026-12-24; pedido del Dueño)
- Tarea: T-NUE-104. Propuesta 0119
- Requisitos: RF-20, RF-81, RN-02, RN-16, RN-21, RN-23
- Cambia: ADR 0047 (el poller publicaba el pedido al llegar el cobro; el evento iba en el carril de la caja) y ADR 0111 (su margen de monto ahora vale también para la automática y para el motivo de la lista)

## Contexto
Con «Facturarlos solos», el cobro se facturaba al llegar. Si esa plata era de una venta que se anotaba después (ticket en espera, otro monto, otra cuenta, QR o tarjeta a mano), salían dos facturas.

## Decisión
1. **Al llegar no se pide nada.** El poller solo aparta (ARevisar) lo que ya apartaba: un pago anotado a mano, la caja esperando esa transferencia o un ticket en espera.
2. **El Cierre Z pide las facturas**, dentro de su transacción y antes de cancelar los tickets en espera: un `CobroRecibidoFacturacionPedida` por cobro limpio (`manual: false`). No llama a ARCA ni a Mercado Pago.
3. **Qué entra:** todo cobro `Recibido`, sin `pago_id`, sin comprobante y sin un pedido pendiente, de cualquier día, de una cuenta con la llave prendida y con `fecha_pago >= facturar_desde`. Con la llave apagada o anterior a la activación no se toca: se informa aparte y sigue `Recibido`. Pausar y reanudar sigue sin recoger lo anterior.
4. **Dudas** (una sola función, `dudaDe`, para el cierre, la vista previa, el worker y la lista): devuelto; ya usado por una venta o cobro de cuenta; pago anotado a mano (criterio de ADR 0111, incluye la espera de `transferencia_a_elegir`); cualquier ticket sin cobrar cuyo total o saldo sea el monto; la caja esperando esa transferencia; venta por otro monto a esa hora. Además las reglas de siempre: tipo, tope de RN-09, 5 días y rubro. Con duda pasa a `ARevisar` (nunca se factura solo después) y el motivo queda en `cobro_retencion` (migración 0108, solo agregado).
5. **Sin estados nuevos** (7.4): hasta el cierre el cobro está `Recibido`; con el pedido hecho sigue `Recibido` hasta que el worker crea el comprobante.
6. **El worker vuelve a controlar** la factura automática: pregunta a Mercado Pago si el cobro tiene devolución (`GET /v1/payments/search`, ventana de ±1 s, fuera de toda transacción, con la espera compartida ante 429) y, dentro de la transacción, repite `dudaDe`. Sin respuesta, espera; pasados 5 días queda `ARevisar`. Por eso el evento pasó al carril fiscal. Si la búsqueda de aprobados ya no lo trae, cuenta como devuelto entero.
7. **Devoluciones:** se guarda `monto_devuelto_centavos` (solo crece). Un pago `partially_refunded` antes no se guardaba; ahora entra `ARevisar`.
8. **Sin PIN en el cierre.** La llave «Facturarlos solos» ya pide PIN y es la autorización del Dueño; el Cierre Z no lo pide y lo puede hacer el Cajero. `CIERRE_Z` guarda los ids pedidos y retenidos.
9. **Contra dos facturas del mismo cobro:** escritor único (cierre y «Facturar» se serializan), no se pide de nuevo lo pendiente, el worker omite si ya hay comprobante y el índice único `comprobante_fiscal_cobro_vigente`.

## Alternativas
- Estado nuevo «esperando cierre»: no hace falta; `Recibido` ya lo dice.
- Pedir todo al cierre sin preguntar a Mercado Pago por devoluciones: el poller solo vuelve a leer los últimos 5 minutos, así que una devolución posterior no se vería nunca.
- Un proceso aparte después del commit: un corte entre medio dejaría cobros sin pedir.

## Consecuencias
- Sin Cierre Z no hay factura automática; a los 5 días el cobro queda `ARevisar` («vencido»).
- Tienen que estar ambos, ARCA y Mercado Pago, para que salga; el cierre no los espera.
- Se frenan más cobros que antes (montos que se repiten con pagos anotados a mano sin unir).

## Cómo se revierte
Revertir el commit. La migración 0108 queda (solo hacia adelante); la columna y la tabla no molestan.
