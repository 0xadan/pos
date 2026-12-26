# Propuesta 0139 — Un pago QR que llega tarde y ya se le anotó a otro cliente

- Estado: el botón lo pidió el Dueño (2026-12-25, «sumá el botón») y está programado; el texto del documento maestro **espera su OK**
- Detectada en: control final del 2026-12-25 (T-NUE-140); tarea T-NUE-141
- Sección del documento maestro: RN-03, RN-21, HU-07 y CP-91
- Decisión técnica: ADR 0128

## Motivo

Se abre un cobro con QR a Pérez, Mercado Pago no contesta y se pasa a mano. En realidad pagó Gómez, y se le anota a Gómez. Después llega el pago, a nombre de Pérez. Hoy RN-03 solo une cobros del mismo cliente: las dos salidas («Anotarlo en su cuenta» y «Lo devolví en Mercado Pago») son falsas en este caso, y la primera baja una deuda de más y saca otra factura por la misma plata.

## Texto propuesto

1. En RN-03, después de «queda un aviso hasta que una persona lo anota en la cuenta o marca que lo devolvió desde Mercado Pago», se agrega:

> Si otros clientes tienen un cobro igual anotado a mano después de ese pase (misma cuenta, medio y monto, sin anular ni unir), el aviso los nombra y una persona puede elegir cuál es: el pago se une a ese cobro, sin agregar otro `PAGO`, sin cambiar ninguna deuda y sin otra factura. Nunca se une solo.

2. En RN-21, la fila de `PAGO_CC_TARDIO_RESUELTO` dice «anotarlo en la cuenta, **unirlo al cobro ya anotado a otro cliente** o marcarlo devuelto desde Mercado Pago».

3. En HU-07, un escenario más:

```gherkin
  @PC-3
  Escenario: El pago que llega tarde ya se le anotó a otro cliente
    Dado que pasé a modo Manual un cobro de cuenta de Pérez sin respuesta y se lo anoté a Gómez
    Cuando Mercado Pago informa que se pagó
    Entonces el aviso nombra a Gómez
    Y al elegir "Es el cobro de Gómez" no cambia ninguna deuda ni sale otra factura
```

4. En CP-91, al resultado se agrega: «Anotado a mano a otro cliente: el aviso lo nombra y, al elegirlo, se une, con un solo `PAGO` y una sola factura.»

## Impacto

Migración 0126: el pago de un `INTENTO_COBRO_CC` puede ser de otro cliente solo al resolver un pago tardío y si se anotó a mano. Ruta nueva `POST /api/clientes/{id}/cobro-integrado/{iid}/unir` con `pago_id` y, con un Cajero, `pin`. En la caja, un botón «Es el cobro de …» por cada cliente posible. La auditoría guarda a qué cliente pertenecía el cobro.
