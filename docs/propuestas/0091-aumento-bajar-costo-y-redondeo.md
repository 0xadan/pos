# Propuesta 0091 — Aumentar precios: elegir el redondeo, aumentar el costo y bajar precios

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lámina P-Aumento (T-NUE-29)
- Secciones del documento maestro: RF-13, RF-40

## Motivo

La lámina permite elegir el redondeo, «Aumentar también el costo» y números negativos para bajar precios.

## RF-13

Actual (primera oración):

> Aumento masivo (% o $) por categoría, rubro, marca o proveedor, enviando las etiquetas afectadas a la cola de impresión.

Propuesto:

> Aumento masivo (% o $) por categoría, rubro, marca o proveedor, enviando las etiquetas afectadas a la cola de impresión. Un valor negativo baja los precios (hasta -99,99 %; ningún producto puede quedar sin precio). Al aplicarlo se puede elegir el redondeo y aumentar también el costo en la misma proporción o importe.

## RF-40

Actual:

> Un precio que ya es múltiplo no cambia; un precio escrito a mano o un aumento en `$` no se redondean; vale también para el precio por kg de los pesables.

Propuesto:

> Un precio que ya es múltiplo no cambia; un precio escrito a mano no se redondea, y un aumento en `$` solo si en la pantalla se elige un redondeo; vale también para el precio por kg de los pesables. En el aumento masivo se puede elegir otro múltiplo para esa vez (siempre hacia arriba); al bajar precios, el redondeo nunca deja un precio más alto que el anterior. El costo nunca se redondea al múltiplo.
