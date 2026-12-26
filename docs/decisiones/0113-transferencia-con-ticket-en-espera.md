# 0113 — Transferencia que llega mientras el ticket está en espera

- Estado: aceptada (2026-12-24; el Dueño aprobó la solución)
- Tarea: T-NUE-103. Propuesta 0118
- Requisitos: RF-08, RF-80, RN-03, RN-23
- Cambia: la ventana de ADR 0032; la sección 5 del 0084 y la 1 del 0085 en ventas (el límite «en una venta, si transfirió fuera de la ventana salen dos facturas»); lo que clasifica el poller de 0033

## Decisión
1. **Ventana de una venta:** desde que se creó el ticket (`venta.created_at`), con un tope de 12 h antes de abrir o anotar el cobro (`transferencia_ventana.ticket_max_horas`, opcional, 1 a 24) y **nunca más corta** que la de RN-03: un ticket recién creado sigue mirando 3 minutos antes. Se eligieron horas y no «el turno» porque un turno puede quedar abierto varios días y los montos se repiten.
2. **Unión sola:** como antes, solo en la ventana de RN-03, y además solo si desde que se creó el ticket no hay otro candidato. Más atrás se pregunta (`transferencia_a_elegir`) cuando alguno ya está facturado, por facturarse o frenado por un ticket.
3. **Cobro frenado:** el poller, con el monto igual al total de un ticket `Pausada`, `EnCurso` o `EsperandoPago` creado antes del pago (y dentro del tope), no pide factura: lo pasa a `ARevisar` y anota los tickets en `cobro_ticket_espera` (migración 0106, solo agregado). El motivo `ticket_en_espera` sale de esa tabla; **no hay estados nuevos**. No se frena si la caja o la cuenta ya esperan esa transferencia. Vale con la facturación automática prendida o apagada. El total es el del momento en que llega.
4. Un cobro frenado se une solo únicamente a la venta del único ticket por el que se frenó; con dos o con otro, se pregunta.
5. **Caja:** al abrir el cobro por transferencia se ofrecen de entrada los cobros ya guardados (también sin internet) y se le pide a Mercado Pago **una sola vez** lo anterior a la ventana de RN-03; después, cada 2 s, la ventana corta. Los cobros guardados cubren lo que la búsqueda corte (150 pagos).
6. El nombre corto (ADR 0100) va en las respuestas HTTP; nunca en `/ws`, en `respuesta_json` ni en logs.

## Consecuencias
- **Riesgo:** un cobro frenado y olvidado queda sin facturar. Cuenta en «A revisar» y en Hoy. Si el ticket se descarta, se cobra por otro medio o se cierra la caja, sigue así hasta «Facturar» o «No es venta».
- Un monto que coincide por casualidad con un ticket en espera también frena la factura de ese cobro.
- **No cubre:** monto distinto del total (redondeo del cliente, o el ticket cambió antes de que llegara), pago en partes (se compara el total del ticket, no lo que falta), y el cobro que el poller lee antes de que el total llegue a ese monto: ese se factura solo y la venta después pregunta. Tampoco un ticket recuperado o rehecho (su creación es la nueva).
- Con `ver_cobros` apagado no hay cobros guardados ni aviso: queda la búsqueda con la ventana larga.
- Los cobros de cuenta no cambian (7 días, ADR 0085).

## Actualización
ADR 0114 (2026-12-24): la factura automática ya no sale al llegar sino al Cierre Z, y al anotar un pago se miran los cobros facturados de 7 días y de cualquier cuenta.
