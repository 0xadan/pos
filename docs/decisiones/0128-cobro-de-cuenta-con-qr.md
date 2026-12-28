# 0128 — Cobro de cuenta con el QR de la caja

- Estado: aceptada (2026-12-25, Dueño)
- Tarea: T-NUE-124 (propuesta 0131, auditoría D29). Solo QR, servidor y pantalla; el Point va aparte
- Requisitos: RF-08, RF-20, RF-21, RN-03, RN-04, RN-09, RN-12, RN-21, RN-23, RNF-08, HU-07
- Completa: ADR 0030 y 0031 (cobro con QR y poller), ADR 0062 y 0102 (cobro de cuenta), ADR 0114 (cobros recibidos)

## Contexto
Una deuda se cobraba con QR solo a mano: el cajero miraba el teléfono y anotaba. `intento_cobro` cuelga de una venta y es de solo agregado, así que no sirve para una deuda sin rehacerla.

## Decisión
1. **Tabla propia, `intento_cobro_cc`** (migración 0123), con la misma máquina 7.4 y dueña en `contabilidad`. `external_reference = cuenta-{id}` (nunca choca con `venta-{id}-{intento}`) y `X-Idempotency-Key` = UUID del intento. `medio` ya admite `POINT`: el Point usa la misma tabla, el mismo servicio y el mismo puerto (`CobrosIntegrados`); hoy responde `no_disponible`.
2. **Un cobro abierto por cuenta de cobro, contando ventas y deudas.** Lo garantizan un índice único y dos triggers cruzados; el servicio contesta antes con `cobro_en_curso`. Un cliente tampoco puede tener otro cobro ni una espera de transferencia mientras tanto.
3. **Todo se valida al abrir** (turno, deuda, cuenta, receptor), con el cliente presente, y el tope de RN-09 queda congelado. Al llegar el pago no se valida de nuevo: la plata ya entró. Si la deuda bajó, el sobrante queda a favor (ADR 0097).
4. **Las defensas de la venta, iguales:** el intento se guarda antes de salir a la red, sin respuesta se repite el mismo pedido con la misma clave, siempre se consulta después de cancelar, monto distinto o pago ya usado no se registra (`pago_no_coincide`), y se comparten candado por cuenta y espera ante 429. Los candados se toman **antes** de la transacción, nunca adentro.
5. **El pago aprobado se registra con el camino de siempre** (`cobrarEnTx`), en la misma transacción que cierra el intento: pago con `id_externo`, movimiento, imputación, una factura y el comprobante. Sin PIN ni cajón. Se audita `COBRO_CC_INTEGRADO`.
6. **La plata cuenta una sola vez.** `PagoDeIntentoCaja`, `PagoExternoUsado`, los candidatos de unión y el control del worker fiscal miran las dos tablas: ese pago no entra en Cobros recibidos ni se factura por ahí.
7. **Pasar a mano** solo si Mercado Pago no responde (`mp_responde` si contesta), con auditoría `COBRO_CC_PASADO_MANUAL`. El sistema sigue preguntando. Si el pago aparece, se une al cobro anotado **después** del pase con el mismo cliente, cuenta, medio y monto, que no esté anulado (ADR 0126) ni unido a otro. Vale en los dos órdenes: si el pago llegó primero, el cobro que se anota después se une en su misma transacción y el aviso se va (`PAGO_CC_TARDIO_RESUELTO` con `unido`).
8. **Pago tardío sin anotar** (`tardio = PENDIENTE`): no se registra ni se factura hasta que alguien elija «Anotarlo en su cuenta» o «Lo devolví en Mercado Pago» (`PAGO_CC_TARDIO_RESUELTO`; con un Cajero, PIN). También cae acá el pago que llega con la caja cerrada.
9. **Cierre Z:** no cierra con un cobro de cuenta esperando (`cobro_cuenta_en_curso`); uno pasado a mano no lo frena. Tampoco se restaura una copia con uno abierto, ni se cambia el modo de ARCA. Al restaurar una copia con pagos tardíos sin anotar se avisa que antes de anotarlos se mire en ARCA.
10. **`visto_en`** es una columna más que las de 7.2: guarda el «Entendido» de un cobro que no se pudo confirmar, igual que en `intento_cobro`.

## Consecuencias
- **El Point queda en pausa** hasta que el Dueño tenga la terminal (decisión del 2026-12-25). La tabla y los pasos ya lo admiten; mientras tanto se anota a mano.
- Con un pago tardío, si otro cliente tiene un cobro a mano igual (cuenta, medio y monto, después del pase, sin anular ni unir), la respuesta los trae en `anotados_a` (`pago_id` y nombre, uno por cliente) y el aviso los nombra antes de anotar (T-NUE-140). Nunca se une solo. Con «Es el cobro de …» (`POST …/unir` con `pago_id`; con un Cajero, PIN; botón aprobado por el Dueño el 2026-12-25, propuesta 0139, T-NUE-141) el pago se une a ese cobro: no agrega un `PAGO`, no toca deudas ni factura. Se vuelve a comprobar que coincida (`pago_no_coincide`), la auditoría guarda `cliente_del_pago_id` y la migración 0126 admite un pago de otro cliente solo en ese paso y si se anotó a mano. El último cobro del primer cliente no muestra ese resultado.
- Toda consulta nueva que pregunte «¿este pago es de la caja?» o «¿la cuenta está ocupada?» mira `intento_cobro` e `intento_cobro_cc`.
- Para saber si un pago de cuenta fue con Point se mira `intento_cobro_cc.pago_id`: `pago.intento_cobro_id` es solo de ventas.
- La comisión real queda vacía, como en el QR de una venta: la orden no la trae. La que informa Mercado Pago se anota en `comision_informada` como QR, sin `intento_cobro_id`, que es solo de ventas (ADR 0127).

## Cómo se revierte
Con `mp_integracion_enabled` apagado no se abren cobros nuevos y los abiertos se terminan de seguir. La tabla queda: explica cobros ya hechos.
