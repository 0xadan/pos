# Propuesta 0100 — Nombre de quien pagó y motivo «monto distinto» en Cobros recibidos

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero», lámina I-Cobros-recibidos (T-NUE-54)
- Secciones del documento maestro: RF-80 y RN-23

## Motivo

El lienzo muestra «Transferencia de Juan P.», «Pago con QR de Laura M.» y «Para revisar: el monto no es el de la venta 1.279».

## Cambios

### RF-80

Texto actual:

```text
| **RF-80** | Pantalla **Cobros recibidos** y **panel en la pantalla principal**: transferencias que entran a las cuentas MP que el Dueño marque, con fecha, hora, monto, número de operación y estado. No muestra quién pagó cuando MP no lo informa. Sin internet muestra lo ya traído y la hora de la última consulta. El panel de la pantalla principal muestra los últimos cobros recibidos de **todas** las cuentas marcadas, con el nombre de la cuenta de origen bien visible. Cuando entra un cobro nuevo se resalta y suena un aviso. El aviso no tapa el ticket y no suena ni interrumpe con un modal de cobro abierto (queda en el panel). Para cada cuenta el Dueño elige si el aviso **suena** o si solo se resalta en el panel. El panel tiene un filtro por cuenta. Un botón abre la pantalla completa. El panel se actualiza por WebSocket. El backend consulta cada 30 s (ajustable entre 30 y 60 s) mientras la PC está prendida y espera cuando MP responde HTTP 429. | Should | PC-2 | OBJ-02 |
```

Texto propuesto:

```text
| **RF-80** | Pantalla **Cobros recibidos** y **panel en la pantalla principal**: transferencias que entran a las cuentas MP que el Dueño marque, con fecha, hora, monto, número de operación y estado. Cuando Mercado Pago lo informa, muestra quién pagó (nombre e inicial del apellido, «Juan P.») y si fue con QR o con Point; si no, queda solo el medio. De quien paga se guarda únicamente ese nombre corto: nunca documento ni correo, y no va a los registros ni al asistente de IA. Sin internet muestra lo ya traído y la hora de la última consulta. El panel de la pantalla principal muestra los últimos cobros recibidos de **todas** las cuentas marcadas, con el nombre de la cuenta de origen bien visible. Cuando entra un cobro nuevo se resalta y suena un aviso. El aviso no tapa el ticket y no suena ni interrumpe con un modal de cobro abierto (queda en el panel). Para cada cuenta el Dueño elige si el aviso **suena** o si solo se resalta en el panel. El panel tiene un filtro por cuenta. Un botón abre la pantalla completa. El panel se actualiza por WebSocket. El backend consulta cada 30 s (ajustable entre 30 y 60 s) mientras la PC está prendida y espera cuando MP responde HTTP 429. | Should | PC-2 | OBJ-02 |
```

### RN-23 (punto nuevo, después del 4)

Texto actual:

```text
  4. Quedan **A revisar** los montos desde el tope de RN-09 (no hay a quién pedirle el DNI) y los cobros de más de 5 días (RN-19).
```

Texto propuesto:

```text
  4. Quedan **A revisar** los montos desde el tope de RN-09 (no hay a quién pedirle el DNI) y los cobros de más de 5 días (RN-19). Si en la misma cuenta y con 10 minutos de diferencia hay una sola venta cobrada a mano por otro monto, el cobro a revisar dice «el monto no es el de la venta N». Es solo una explicación: no cambia qué se factura.
```

## Qué no cambia

- No hay estados nuevos ni cambia qué se factura solo.
- **Límite:** en las transferencias al CVU, Mercado Pago no informa quién envió (ADR 0002): ahí queda solo el medio.
