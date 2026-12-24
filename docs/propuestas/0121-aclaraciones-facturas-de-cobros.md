# Propuesta 0121 — Aclaraciones de las facturas de cobros recibidos

- Estado: aprobada por delegación del Dueño (2026-12-24); aplicada al maestro (v3.27)
- Requisitos: RF-81, RN-23, HU-08, CP-48, sección 7.4
- Decisión técnica: ADR 0111, 0113 y 0114 (sin decisiones nuevas)

## Motivo
Las propuestas 0116, 0118, 0119 y 0120 tocaron el mismo párrafo de RN-23 y dejaron dos redacciones de la misma regla (el pago anotado a mano, el ticket sin cobrar), una oración vieja y dos puntos que se pisaban (5 días y pausa). Esta propuesta no cambia el comportamiento: deja una sola redacción, la de lo que el sistema ya hace y tiene probado.

## Cambio en RN-23, punto 2 (5 días y pausa)
**Texto actual:** «La factura automática se pide al Cierre Z y abarca los cobros sin resolver de cualquier día desde que se activó.»

**Texto nuevo:** «La factura automática se pide al Cierre Z y abarca los cobros sin resolver, también los de días anteriores, hasta el plazo de 5 días del punto 4, de las cuentas que al cerrar tienen la facturación prendida, y solo los que entraron desde la última vez que se activó o se reanudó. Por eso, después de una pausa tampoco se factura solo un cobro que entró antes de pausar y no llegó a un Cierre Z. Con la facturación apagada al cerrar, el cobro no se toca y el cierre lo informa aparte.»

## Cambio en RN-23, punto 3
### La oración de la «ventana de RN-03»
**Texto actual:** «Si todavía no apareció y se confirma a mano, el cobro que llegue después con ese monto en la ventana de RN-03 queda **A revisar**.»

**Texto nuevo:** «Si todavía no apareció y se confirma a mano, el cobro que llegue después con ese monto no se factura solo: se une a ese pago si cumple RN-03 y, si no, queda **A revisar** por la duda del pago anotado (más abajo).»

### Una sola definición de las dudas
**Texto actual:** desde «"Facturar" a mano un cobro pide el PIN del Dueño. Si en los 7 días anteriores al cobro, o después, …» hasta «La elección no pide PIN y queda auditada (`TRANSFERENCIA_ELEGIDA`).» (los agregados de 0116, 0118, 0119 y 0120).

**Texto nuevo:** «**Dudas:** facturar un cobro puede repetir una factura cuando (a) puede ser un **pago anotado a mano**: un pago de una venta o de un cobro de cuenta por Transferencia, QR o tarjeta, de cualquier cuenta, aprobado a mano y sin unir a ningún cobro, anotado desde 7 días antes del cobro en adelante, por el mismo monto, o por un monto cercano si se anotó el mismo día del cobro (cercano es una diferencia de hasta el 10 % del cobro o $ 500, lo que sea mayor: `monto_cercano_pb` y `monto_cercano_centavos` de `config/cobros_recibidos.json`); (b) su monto es el total, o lo que falta pagar, de un **ticket sin cobrar** (en espera o abierto en la caja), creado antes o después del cobro; (c) es la transferencia que la caja o un cobro de cuenta están **esperando** en esa cuenta; (d) en la misma cuenta hay ventas cobradas a mano por **otro monto** con hasta 10 minutos de diferencia; o (e) Mercado Pago **devolvió** plata de ese cobro o **no lo muestra**. **Al Cierre Z**, un cobro con cualquiera de esas dudas no se factura solo: queda **A revisar** con su motivo, pasa al día siguiente y nunca se factura solo después. **«Facturar» a mano** pide el PIN del Dueño; con cualquiera de esas dudas, o si el cobro es anterior a la última recuperación de una copia, muestra los motivos (y los pagos anotados que pueden ser) y pide una confirmación. Con toda la plata devuelta, o si el cobro ya quedó unido a una venta o a un cobro de cuenta, no se factura. Queda auditado con `COBRO_FACTURADO_MANUAL`, que guarda los motivos confirmados y los pagos posibles: la confirmación no tiene un código aparte. **Al llegar**, un cobro cuyo monto es el total de un ticket en espera (o del abierto en la caja) creado antes del cobro, dentro del tope de RN-03, se frena en ese momento, salvo que la caja ya esté esperando esa transferencia: queda **A revisar** y la caja avisa con la hora de cada ticket que coincide (sin el nombre de quien pagó). Si ese ticket se descarta, se cobra de otra forma o se cierra la caja, sigue A revisar hasta que una persona toca «Facturar» o «No es venta». En una venta, los cobros del mismo monto se buscan desde que se creó el ticket (con el tope de RN-03): si alguno ya se facturó o quedó frenado por un ticket en espera y no se unió solo, la factura de la venta **espera** y se elige. Elegir un cobro (también uno ya facturado) o «Ninguna de estas» no pide PIN y queda auditado con `TRANSFERENCIA_ELEGIDA`; el cobro ya facturado no tiene un código aparte.»

Qué resuelve:
- **Pago anotado:** una sola ventana (desde 7 días antes del cobro en adelante) y una sola palabra, «cercano», con su definición; vale igual para el cierre y para «Facturar».
- **Ticket sin cobrar:** al cierre y en «Facturar» cuenta el total o lo que falta pagar de cualquier ticket en espera o abierto; al llegar, solo el total de uno creado antes del cobro.
- **Auditoría:** no hay códigos nuevos. La confirmación de un aviso queda dentro de `COBRO_FACTURADO_MANUAL` y la elección de un cobro, facturado o no, en `TRANSFERENCIA_ELEGIDA`. El Cierre Z guarda en su registro los cobros pedidos y los retenidos.

## Cambio en RN-23, punto 4
**Texto actual:** «y los cobros de más de 5 días (RN-19) sin Cierre Z que los facture. Si en la misma cuenta y con 10 minutos de diferencia hay una sola venta cobrada a mano por otro monto, el cobro a revisar dice «el monto no es el de la venta N». Es solo una explicación: no cambia qué se factura.»

**Texto nuevo:** «y los cobros de más de 5 días (RN-19): si pasaron más de 5 días desde el pago sin un Cierre Z que lo facture, el cierre siguiente ya no lo factura y lo deja A revisar. Si en la misma cuenta y con 10 minutos de diferencia hay una sola venta cobrada a mano por otro monto, el cobro a revisar dice «el monto no es el de la venta N»; con una o con varias, es la duda (d) del punto 3.»

La frase «Es solo una explicación: no cambia qué se factura» dejó de ser cierta con el ADR 0114: una venta por otro monto a esa hora frena la factura automática (ya lo decía la propuesta 0120).

## Diagrama 7.4 (cobro recibido)
Sin estados nuevos. La flecha «ARevisar --> AFacturar» pasa a llevar la etiqueta «Facturar a mano».

## Cambio en CP-48
**Texto actual:** «Una sola factura, aunque se consulte varias veces o se reinicie.»

**Texto nuevo:** «Al llegar no se factura; al confirmar el Cierre Z sale una sola factura, aunque se consulte varias veces, se repita el cierre o se reinicie.»

## Cambio en HU-08
Suma RF-81 y RN-23 a los requisitos que cita y agrega al final:
```gherkin
  @PC-3
  Escenario: La factura de un cobro recibido sale al Cierre Z
    Dado que una cuenta de Mercado Pago tiene la facturación automática activa
    Y que entraron tres transferencias sin venta
    Cuando miro el Cierre Z antes de confirmarlo
    Entonces ninguna tiene factura todavía y el cierre muestra que se van a facturar las tres
    Y al confirmar el Cierre Z sale una Factura C a Consumidor Final por cada una, con el CUIT de la cuenta

  @PC-3
  Escenario: Un cobro con dudas queda A revisar al cierre
    Dado que una cuenta de Mercado Pago tiene la facturación automática activa
    Y que entró una transferencia de $4.000 sin venta
    Y que hay un ticket en espera con un total de $4.000
    Cuando confirmo el Cierre Z
    Entonces ese cobro no se factura y queda "A revisar" con su motivo
    Y el cierre siguiente tampoco lo factura solo
```

## Impacto
- Código: ninguno. Describe lo ya programado en T-NUE-101, T-NUE-103 y T-NUE-104.
- Pruebas que ya lo cubren: `TestCierreZ_FacturaLosCobrosLimpios_RN23`, `TestCierreZ_NoFacturaLoDudoso_RN23`, `TestCierreZ_PausaVinculoYLlaveApagada` y `TestCierreZ_RepetidoYEventoDoble` (`backend/internal/pagos/servicio/facturas_cierre_test.go`).

## Queda afuera
- Si un cobro anterior a la última recuperación de una copia también se frena al Cierre Z: el ADR 0114 solo habla de «Facturar».
