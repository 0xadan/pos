# Propuesta 0169 — El lote de tarjeta resta también la devolución de una parte

- Estado: aprobada por delegación del Dueño (2026-12-30, lista de decisiones para la corrida nocturna); aplicada al maestro (v3.63, 2026-12-31)
- Detectada en: revisión de M6, FIX-20261228-simulacion
- Sección del documento maestro: RN-22
- Solo importa con «Controlar lotes de tarjeta» prendido (viene apagado).

## Motivo
Se cobran $10.000 con tarjeta a mano en el lote 10 y el cliente devuelve $3.000. La terminal liquida $7.000, pero el
sistema sigue esperando $10.000 y el lote queda con una diferencia que no es un error. Si la venta se anula entera, el
lote ya la resta; si se devuelve una parte, no. RN-22 no dice nada de ninguno de los dos casos.

## Cambio propuesto en RN-22

**Texto actual:** «la tarjeta Manual se concilia por lote al Cierre Z, registrando monto declarado y diferencia por
`(cuenta, lote)` en `CONCILIACION_LOTE`».

**Se agrega después de esa oración:** «Lo devuelto en la tarjeta de una venta, entera o en parte, resta del lote donde se
cobró, en el turno en que se devuelve. Si la venta se cobró con tarjetas de más de un lote y se devuelve solo una parte,
no resta de ninguno: se controla a mano.»

## Límites
- **Devolver otro día.** La terminal puede descontar la devolución del lote de ese día y no del original. El sistema no lo
  puede saber. Antes de programarlo conviene mirar una liquidación real con una devolución.
- **Dos tarjetas de lotes distintos.** El sistema no guarda a cuál se le devolvió la parte. Por eso no resta, hasta que se devuelve toda la tarjeta: ahí sale cada pago de su
  lote. Lo mismo si uno de los pagos no tiene lote.

## Impacto
- Código: `anuladoDeLote` (`backend/internal/contabilidad/adaptadores/sqlite/control_lote.go`) y sus pruebas. Sin
  migración. En la ficha del lote, «Turno con cobros anulados» pasa a «Anulado o devuelto en otro turno».
- Los cierres ya hechos no cambian. El control de un lote viejo sí se recalcula: si tenía una devolución de una parte,
  puede volver a la lista. Hoy no afecta a nadie, porque el sistema no está instalado.
- El efectivo esperado no cambia.
