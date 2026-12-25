# 0123 — Cuotas con el Point: las elegidas viajan en la orden, las paga el local y se comparan al aprobarse

- Estado: aceptada (2026-12-25, Dueño: propuesta 0127, opción A), backend. Falta validar con una terminal real
- Tarea: T-NUE-131. Extiende el ADR 0034
- Requisitos: RF-53, RN-08, RN-14, RN-21, RN-26, CU-05, CP-22, CP-85

## Contexto
La orden del Point llevaba solo el monto: las cuotas elegidas en la caja no viajaban y nadie las comparaba con las pagadas. La API de Orders permite fijarlas en `config.payment_method`, pero solo si se acepta únicamente crédito, y exige decir quién paga el costo.

## Decisión
1. **Pedido.** Con 2 cuotas o más, `config.payment_method` lleva `default_type: "credit_card"`, `default_installments` (entero) e `installments_cost: "seller"`. Con 1 cuota no se manda el objeto, para no dejar afuera al débito. Lo arma el adaptador a partir de `PedidoTerminalCobro.Cuotas`; por eso la recuperación de CP-22 manda el mismo cuerpo.
2. **Cuotas pagadas.** Salen de `payment_method.installments`. `debit_card` cuenta siempre como 1. Si no vienen (0), no se compara y el pago guarda las elegidas.
3. **Comparación.** Dentro de la transacción que aprueba el tramo (`resolverPago`), también en un cobro en partes: si difieren, se marca `cuotas_distintas` en `intento_cobro.respuesta_json` y se audita `CUOTAS_DISTINTAS`. Una segunda entrega encuentra el intento cerrado y no repite nada. La venta, el recargo, el ticket y la factura no cambian; `pago.cuotas` guarda las pagadas.
4. **Aviso.** Usa lo que ya había para los pagos sin venta: `visto_en` y `POST …/cobro-qr/entendido`. Va en una lista aparte (`avisos_cuotas`) y en el mensaje de `/ws` `cobro_point_cuotas`. Sobrevive a recargar la pantalla y a reiniciar. Sin migración. Si esa parte se devuelve (ADR 0094), el aviso se cierra solo en la misma transacción, porque el recargo ya no está cobrado; la auditoría queda.
5. **Orden rechazada con 2 cuotas o más.** Mismo código (`mp_orden_rechazada`) y un texto que dice qué hacer, sin afirmar que la causa sean las cuotas: el mismo código llega por otros datos de la orden. No se cobra y el ticket vuelve sin recargo. Si el rechazo llega con la espera abierta (429 en el primer envío), el cobro lleva `cuotas_rechazadas` y la pantalla no habla de la tarjeta.
6. **Qué no se compara.** Un Point pasado a mano y vinculado después: esa venta ya se cerró con las cuotas y el recargo que cargó el cajero.

## Opciones descartadas
- **Que pague el cliente (`buyer`), solo avisar, o no confirmar la venta:** ver la propuesta 0127.
- **Deducir el aviso comparando lo guardado, sin marca:** los cobros de antes de esta versión aparecerían de golpe como avisos nuevos.

## Consecuencias
- Mercado Pago tiene que habilitar la preconfiguración de cuotas y la cuenta, tener el plan a cargo del local. El Point sigue apagado hasta los pasos [Persona] de `docs/tareas/PARA-EL-DUENO.md`.
- El formato sale de la documentación de Mercado Pago («Integrar el procesamiento de pagos», leída el 2026-12-25); no se probó contra la API real.
- La terminal falsa informa otras cuotas con el token `TEST-point-cuotas-<n>-…` o con `PagarEnCuotas(n)`.

## Cómo se revierte
Apagar `mp_point`, o revertir el commit. Las claves de más en `respuesta_json` no molestan a la versión anterior.
