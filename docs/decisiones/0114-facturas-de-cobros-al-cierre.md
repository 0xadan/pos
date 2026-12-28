# 0114 — La factura automática de un cobro recibido sale al Cierre Z

- Estado: aceptada (2026-12-24; pedido del Dueño)
- Tarea: T-NUE-104. Propuestas 0119 y 0120
- Requisitos: RF-20, RF-81, RN-02, RN-16, RN-21, RN-23
- Cambia: ADR 0047 (el poller publicaba el pedido al llegar el cobro; el evento iba en el carril de la caja) y ADR 0111 (su margen de monto ahora vale también para la automática y para el motivo de la lista)

## Contexto
Con «Facturarlos solos», el cobro se facturaba al llegar. Si esa plata era de una venta que se anotaba después (ticket en espera, otro monto, otra cuenta, QR o tarjeta a mano), salían dos facturas.

## Decisión
1. **Al llegar no se pide nada.** El poller solo aparta (ARevisar) lo que ya apartaba: un pago anotado a mano, la caja esperando esa transferencia o un ticket en espera.
2. **El Cierre Z pide las facturas**, dentro de su transacción y antes de cancelar los tickets en espera: un `CobroRecibidoFacturacionPedida` por cobro limpio (`manual: false`). No llama a ARCA ni a Mercado Pago.
3. **Qué entra:** todo cobro `Recibido`, sin `pago_id`, sin comprobante y sin un pedido pendiente, de cualquier día, de una cuenta con la llave prendida y con `fecha_pago >= facturar_desde`. Con la llave apagada o anterior a la activación no se toca: se informa aparte y sigue `Recibido`. Pausar y reanudar sigue sin recoger lo anterior.
4. **Dudas** (una sola función, `dudaDe`, para el cierre, la vista previa, el worker y la lista): devuelto; ya usado por una venta o cobro de cuenta; pago anotado a mano (criterio de ADR 0111, incluye la espera de `transferencia_a_elegir`); cualquier ticket sin cobrar cuyo total o saldo sea el monto; la caja esperando esa transferencia; una o varias ventas por otro monto a esa hora (el número de ticket, solo si es una). Además las reglas de siempre: tipo, tope de RN-09, 5 días y rubro. Con duda pasa a `ARevisar` (nunca se factura solo después) y el motivo queda en `cobro_retencion` (migración 0108, solo agregado).
5. **Sin estados nuevos** (7.4): hasta el cierre el cobro está `Recibido`; con el pedido hecho sigue `Recibido` hasta que el worker crea el comprobante.
6. **El worker vuelve a controlar** la factura automática: pregunta a Mercado Pago si el cobro tiene devolución (`GET /v1/payments/search`, ventana de ±1 s, fuera de toda transacción, con la espera compartida ante 429) y, dentro de la transacción, repite `dudaDe`. Sin respuesta, espera; pasados 5 días queda `ARevisar`. Por eso el evento pasó al carril fiscal. Sin punto de venta no se consulta. Si la búsqueda de aprobados no lo trae como acreditado, queda `ARevisar` con motivo `no_figura`, **sin** anotar devolución (una respuesta vacía no prueba nada).
7. **Devoluciones:** se guarda `monto_devuelto_centavos` (solo crece). Un pago `partially_refunded` antes no se guardaba; ahora entra `ARevisar`.
8. **Sin PIN en el cierre.** La llave «Facturarlos solos» ya pide PIN y es la autorización del Dueño; el Cierre Z no lo pide y lo puede hacer el Cajero. `CIERRE_Z` guarda los ids pedidos y retenidos.
9. **Contra dos facturas del mismo cobro:** escritor único (cierre y «Facturar» se serializan), no se pide de nuevo lo pendiente, el worker omite si ya hay comprobante y el índice único `comprobante_fiscal_cobro_vigente`.

## Ampliación tras la revisión fiscal y de pagos
- **Sin respuesta de Mercado Pago:** espera creciente por cuenta (4, 8, 16, 30, 60, 120 s), aparte de la de 429 para no frenar el cobro de la caja. Mientras dura, los demás pedidos de esa cuenta esperan sin salir a la red: con Mercado Pago colgado, el carril fiscal se ocupa una vez por cuenta y por ventana.
- **«Facturar» a mano** usa la misma función (`dudasDe`) en su transacción: 409 `pago_anotado` con `motivos[]`, solo sigue con `confirmar` y PIN. Todo devuelto (`cobro_devuelto`) y usado por un cobro integrado o una venta no se pueden confirmar.
- **Recuperar una copia:** un cobro con `fecha_pago` anterior al último `RESTAURAR_BACKUP` o `VOLVER_ATRAS` de la auditoría pide confirmar (`restaurado`). Sin migración nueva.
- **Camino inverso:** al anotar una transferencia (cualquier cuenta), QR o tarjeta a mano, un cobro sin venta del mismo monto, de los 7 días anteriores, con factura vigente o pedida retiene la factura del pago en `transferencia_a_elegir`. No se emparejan solos el QR ni la tarjeta.
- **Cobro elegido de otra cuenta** (auditoría 2026-12-25, I26): si el cobro unido al pago todavía no tiene factura, la del pago sale con el CUIT de la cuenta de ese cobro, no con el de la anotada (RN-16, RN-23.5), y espera si a ese CUIT le falta el punto de venta. La conciliación suma y compara con esa misma cuenta, también al devolver. Si una venta tiene dos pagos del mismo medio anotados en la misma cuenta y solo uno se unió a un cobro de otra, la devolución se resta en la cuenta de ese cobro. El cierre de caja sigue mostrando la cuenta anotada.
- **Los que esperan elección** compiten por los cobros de su ventana ancha: un pago nuevo no se une solo a uno de ellos.
- **Cierre con `cobros_vistos`:** pide solo esos; los dudosos se apartan igual, porque el cierre cancela los tickets que los delatan.
- **NC sobre la factura del cobro (ADR 0109):** anulada entera (`AnuladaConNC`), la venta unida a ese cobro vuelve a facturarse. Con NC parcial no cambia: la factura sigue vigente y la venta no factura ese pago; lo anulado se rehace a mano.
- Índice parcial `pago_anotado_a_mano` (migración 0109).
- **Lista de cobros (`GET /api/cobros-recibidos`):** sin `estado`, `limite` corta solo los resueltos; los pendientes (`Recibido` o `ARevisar` sin venta) vienen todos, los anteriores al final. De esos anteriores solo los 200 más nuevos llevan el motivo, como en la vista previa del cierre.

## Alternativas
- Estado nuevo «esperando cierre»: no hace falta; `Recibido` ya lo dice.
- Pedir todo al cierre sin preguntar a Mercado Pago por devoluciones: el poller solo vuelve a leer los últimos 5 minutos, así que una devolución posterior no se vería nunca.
- Un proceso aparte después del commit: un corte entre medio dejaría cobros sin pedir.

## Enmienda del 2026-12-26: «Facturar» a mano también pregunta por la devolución
Decisión del Dueño (auditoría 2026-12-26, B-007, opción a). Antes «Facturar» a mano solo miraba lo ya guardado: un cobro que quedó «A revisar» y días después se devolvió desde la app de Mercado Pago se podía facturar entero, porque el poller no vuelve a leer lo viejo.

- Después del PIN y **antes de la transacción**, «Facturar» a mano hace la misma consulta del punto 6 (`GET /v1/payments/search`, con el candado por cuenta y las esperas compartidas). Solo para un cobro que se puede facturar (`Recibido` o `ARevisar`, sin unir); los demás dan su error de siempre sin salir a la red.
- Lo que encuentra queda anotado en el cobro (`monto_devuelto_centavos`). Todo devuelto: `cobro_devuelto`, no se factura ni confirmando. Una parte: la duda `devuelto` con el monto. Mercado Pago ya no lo muestra como acreditado: la duda `no_figura`, también en un cobro que ya estaba «A revisar».
- Si no se pudo preguntar (sin internet, Mercado Pago no contesta o la cuenta está en espera), no se frena al Dueño: es una duda más del 409, `sin_comprobar` («No se pudo preguntar a Mercado Pago si este cobro se devolvió. Fijate en la cuenta antes de facturarlo.»), y sigue con `confirmar`. Ese motivo es solo de ese pedido: no se guarda ni cambia el estado del cobro.
- Con `POS_MP=falso` sin puerto de pagos no se consulta.
- **La consulta de la devolución va sin filtro de estado** (revisión de la Tanda 3). La búsqueda de siempre pide `status=approved`, y un pago devuelto entero pasa a `refunded`: dejaba de aparecer, quedaba como «no figura» y confirmando se facturaba. Ahora esta consulta (la del punto 6 y la de «Facturar» a mano) trae el pago en el estado que esté; `refunded` o `charged_back` cuentan como todo devuelto aunque Mercado Pago no informe el monto. Las demás búsquedas (transferencias en caja, cobros recibidos) siguen pidiendo solo aprobados.
- «Facturar» a mano vuelve a preguntar aunque el cobro ya tenga una parte devuelta anotada: después pueden haber devuelto el resto. El camino automático no: con algo devuelto ya no factura solo. Un cobro devuelto entero no consulta más.

## Consecuencias
- Sin Cierre Z no hay factura automática; a los 5 días el cobro queda `ARevisar` («vencido»).
- Tienen que estar ambos, ARCA y Mercado Pago, para que salga; el cierre no los espera.
- Se frenan más cobros que antes (montos que se repiten con pagos anotados a mano sin unir).
- Se preguntan más ventas: un monto que se repite con un cobro ya facturado en los 7 días pide elegir.

## Cómo se revierte
Revertir el commit. La migración 0108 queda (solo hacia adelante); la columna y la tabla no molestan.

## Enmienda del 2026-12-27: «Facturar igual» con devolución parcial factura lo que quedó
Decisión del Dueño (auditoría 2026-12-27, D20 y N-08). La enmienda del 2026-12-26 dejaba la duda `devuelto` con el monto, pero el importe facturado seguía siendo lo que había entrado: un cobro devuelto en parte salía por el total.
- **Por lo que quedó:** el monto a facturar es `monto - monto_devuelto_centavos` (`MontoAFacturar`), en «Facturar» a mano y en el worker. El tope de RN-09 (`ExigeIdentificacion`), la conciliación y «Facturación pendiente» usan ese mismo importe.
- **Con toda la plata devuelta** no se factura ni se reclama.
- **El aviso** de «Facturar igual» dice «Si lo facturás, sale por $X.» con el importe que queda; el 409 `pago_anotado` lo trae en `monto_a_facturar_centavos` dentro de `motivos`.
- **Lo que no cambia:** el camino automático sigue sin facturar solo un cobro con algo devuelto (queda `ARevisar`).
- La regla de los pagos que esperan elección (un pago nuevo no se une solo a uno de ellos) vale también para un candidato de otra cuenta y en la vuelta del poller: ver ADR 0084, enmienda del mismo día.
