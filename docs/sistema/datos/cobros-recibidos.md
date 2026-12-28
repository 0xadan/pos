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

- **`cobro_recibido`** nace solo de la consulta periódica, cuando ve un pago que no es de la caja. El monto, la
  fecha, el tipo y el nombre de quien pagó no cambian más.
- **`cobro_retencion`** guarda por qué un cobro no se facturó solo, y **`cobro_ticket_espera`** con qué tickets
  coincidía. Se anotan porque la causa puede desaparecer: el ticket se cobra o se cancela, y sin esto nadie
  sabría por qué quedó a revisar. **Un `ARevisar` puede no tener ninguna de las dos**: unir con `LEFT JOIN`.
- **`cobro_recibido_consulta`** es hasta dónde se consultó cada cuenta. Cada vuelta pisa el estado y el último
  intento; `ultima_consulta_en` avanza solo si salió bien.
- **`transferencia_a_elegir`** es el caso inverso: un pago **anotado a mano** que puede ser alguno de varios
  cobros ya facturados. Mientras no se elige, su factura espera. Vale también para QR y tarjeta a mano, pese al
  nombre. La fila no se borra: sigue pendiente solo si `ninguna_en` está vacío y el pago no tiene `id_externo`.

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

**¿Este cobro no tiene venta?** Se responde con `pago_id IS NULL`, **no con el estado**. Unido a un pago con QR
o Point conserva el estado que tenía; unido a uno anotado a mano pasa a `ARevisar`, salvo que ya esté en
`AFacturar`. Por eso hay `Recibido` y `ARevisar` que ya son de una venta o de un cobro de cuenta.

Y antes de decidir que un pago de Mercado Pago no es del POS, hay que buscarlo en los tres lugares:
`pago.id_externo`, `intento_cobro` e `intento_cobro_cc`. Uno que llegó tarde a un cobro de deuda está solo en el
último.

## Cómo se corrige

- Marcado «No es venta» por error: vuelve a `ARevisar`.
- Facturado y no correspondía: nota de crédito. El cobro sigue en `AFacturar`.
- Unido a un pago: no se desune. `pago_id` se pone una sola vez.
- Devuelto en Mercado Pago: sube `monto_devuelto_centavos`, que nunca baja.

## Índices únicos que son reglas

- `id_externo`: el mismo pago visto dos veces es una sola fila. Cada consulta relee los últimos minutos a
  propósito.
- Un pago del POS se une a un solo cobro recibido.
- Una factura por cobro recibido, sin contar las descartadas. A diferencia de las ventas, **una anulada con nota
  de crédito sí cuenta**: ese cobro no se factura de nuevo.

## Trampas

- `nombre_pagador` es un dato personal. No va a logs, a avisos por WebSocket ni a la IA.
- Lo que se factura es el monto menos lo devuelto, no `monto_centavos`.
- `comision_real_centavos` es de este cobro. La de los pagos de la caja está en `comision_informada`.
- El motivo de `cobro_retencion` es el primero que hubo. Las dudas de hoy se vuelven a calcular.

## Dónde se escribe

`backend/internal/pagos/adaptadores/sqlite/cobros_recibidos.go` y `tickets_espera.go`. Al facturar, el estado lo
cambia `backend/internal/fiscal/servicio/facturacion_cobro.go`.
