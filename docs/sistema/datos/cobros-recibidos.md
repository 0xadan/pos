# Datos: cobros recibidos

La plata que entró a una cuenta de Mercado Pago y no salió de un ticket del POS. Leelo si vas a tocar la
pantalla de Cobros recibidos, la factura automática o la búsqueda de candidatos. Cuándo se consulta a Mercado
Pago está en [Trabajo en segundo plano](../arquitectura/segundo-plano.md).

```mermaid
erDiagram
  cuenta_cobro ||--o{ cobro_recibido : "entró en"
  cuenta_cobro ||--o| cobro_recibido_consulta : "última consulta"
  cobro_recibido |o--o| pago : "resultó ser"
  cobro_recibido ||--o| cobro_retencion : "por qué quedó a revisar"
  cobro_recibido ||--o{ cobro_ticket_espera : "coincide con"
  cobro_recibido |o--o{ comprobante_fiscal : "se facturó con"
  pago ||--o| transferencia_a_elegir : "espera que se elija"
```

## Qué es cada tabla

- **`cobro_recibido`** nace al consultar una cuenta con «Ver los cobros» prendido (cada tanto, o al tocar
  actualizar), cuando aparece un pago que no está registrado ni es de una orden de QR o Point del POS. Una
  transferencia que la caja todavía espera también entra, y se une al pago cuando se confirma. El monto, la
  fecha, el tipo y el nombre de quien pagó no cambian más.
- **`cobro_retencion`** guarda por qué un cobro no se facturó solo, y **`cobro_ticket_espera`** con qué tickets
  coincidía. Se anotan porque la causa puede desaparecer: el ticket se cobra o se cancela, y sin esto nadie
  sabría por qué quedó a revisar. **Un `ARevisar` puede no tener ninguna de las dos**: unir con `LEFT JOIN`.
- **`cobro_recibido_consulta`** es hasta dónde se consultó cada cuenta. Cada vuelta pisa el estado y el último
  intento, salvo si Mercado Pago pidió esperar (429): ahí no escribe nada; `ultima_consulta_en` avanza solo si
  salió bien.
- **`transferencia_a_elegir`** es el caso inverso: un pago **anotado a mano** que puede ser un cobro recibido
  que ya está. Alcanza con un candidato: ya facturado, con la factura pedida o frenado por un ticket en espera;
  en un cobro de cuenta, cualquiera del mismo monto en los 7 días anteriores. Mientras no se elige, su factura
  espera. Vale también para QR y tarjeta a mano, pese al nombre. La fila no se borra: sigue pendiente solo si
  `ninguna_en` está vacío y el pago no tiene `id_externo`. `ninguna_en` lo llena el Dueño al decir que no es
  ninguno, o el sistema cuando ya no queda un candidato que lo haga esperar.

## Los estados

```mermaid
stateDiagram-v2
  [*] --> Recibido
  [*] --> ARevisar: otro tipo de ingreso, o ya devuelto en parte
  Recibido --> ARevisar: hay una duda
  Recibido --> AFacturar: se crea la factura
  Recibido --> NoEsVenta
  ARevisar --> AFacturar: se crea la factura
  ARevisar --> NoEsVenta: lo marca una persona
  NoEsVenta --> ARevisar: se arrepintió
```

`AFacturar` es final: no se vuelve atrás. **Con la factura ya pedida, el estado todavía no cambió**: el pedido
es un evento del outbox, y el cobro pasa a `AFacturar` recién cuando se crea el comprobante. Si ARCA la autorizó
se ve en `comprobante_fiscal`.

## La pregunta que más se equivoca

**¿Este cobro no tiene venta?** Se responde con `pago_id IS NULL`, **no con el estado**. Unido a una
transferencia que confirmó el POS, conserva el estado que tenía; unido a un pago anotado a mano (transferencia,
QR o tarjeta) pasa a `ARevisar`, salvo que ya esté en `AFacturar`. Por eso hay `Recibido` y `ARevisar` que ya
son de una venta o de un cobro de cuenta. El QR y el Point cobrados con una orden del POS no entran nunca en
esta tabla.

Y antes de decidir que un pago de Mercado Pago no es del POS hay que buscarlo en tres lugares, con dos
funciones: está en las trampas de [Cobros](cobros.md).

## Cómo se corrige

- Marcado «No es venta» por error: vuelve a `ARevisar`.
- Facturado y no correspondía: nota de crédito. El cobro sigue en `AFacturar`.
- Unido a un pago: no se desune. `pago_id` se pone una sola vez.
- Devuelto en Mercado Pago: sube `monto_devuelto_centavos`, que nunca baja. Se entera solo si la devolución cae
  en los minutos que relee la consulta, o al preguntar justo antes de facturar. **Un 0 no prueba que no se haya
  devuelto**: una devolución posterior a la factura no se detecta.

## Índices únicos que son reglas

- `id_externo`: el mismo pago visto dos veces es una sola fila. Cada consulta relee los últimos minutos a
  propósito.
- Un pago del POS se une a un solo cobro recibido.
- Una factura por cobro recibido. El índice no cuenta las descartadas, pero el programa sí: ese cobro no se
  factura de nuevo, ni con la factura descartada ni con la anulada. Si está unido al pago de una venta y la
  factura se anuló entera, esa plata se puede volver a facturar, pero por el `pago_id`.

## Trampas

- `nombre_pagador` es un dato personal. No va a logs, a avisos por WebSocket ni a la IA.
- Lo que se factura es el monto menos lo devuelto, no `monto_centavos`.
- `comision_real_centavos` es de este cobro. La de un pago de la caja está en `pago.comision_real_centavos`.
  `comision_informada` junta la de todos, también la de estos cobros, y sirve solo para comparar con la cargada:
  no sumarlas entre sí.
- El motivo de `cobro_retencion` es el primero que hubo. Las dudas de hoy se vuelven a calcular.

## Dónde se escribe

`backend/internal/pagos/adaptadores/sqlite/cobros_recibidos.go` y `tickets_espera.go`. Al facturar, el estado lo
cambia `backend/internal/fiscal/servicio/facturacion_cobro.go`.
