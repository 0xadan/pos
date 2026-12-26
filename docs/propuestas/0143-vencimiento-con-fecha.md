# Propuesta 0143 — El vencimiento del producto es una fecha

- Estado: pedida por el Dueño (2026-12-26: «quisiera que en productos tengamos la fecha de vencimiento en tipo fecha no como nota»; y «si hace las seis, y 7 dias esta bien» para la compra, Hoy y la caja); programada; aplicada al maestro (v3.31)
- Tarea: T-NUE-146
- Secciones del documento maestro: RF-36, HU-14 y modelo 7.2 (`PRODUCTO`)

## Motivo

La nota era texto libre: el sistema no podía saber qué está por vencer ni avisar.

## Texto propuesto

1. **RF-36:** «Fecha de vencimiento opcional del producto. La puede cambiar también el Cajero, sin PIN. Productos muestra «Para revisar»: vence pronto (vencido o vence en 7 días o menos), sin costo, con el precio sin cambiar hace más de `precio_desactualizado_dias` días (RF-45) y sin foto. La lista muestra «Venció el…» o «Vence el…» en esos productos. La ficha muestra lo vendido en el mes y la última compra.»
   - «Al cargar una compra, a mano o desde una boleta leída, se puede poner el vencimiento de cada producto. Con la compra ya guardada pasa a la ficha; si falla, avisa y la compra no se toca.»
   - «Hoy muestra cuántos productos vencieron y cuántos vencen en 7 días, y permite armar una oferta con uno que todavía no venció, hasta el día que vence.»
   - «La caja avisa al agregar un producto vencido y lo marca en el renglón. No frena la venta.»
2. **7.2, `PRODUCTO`:** `string nota_vencimiento` pasa a `date vence_el`.

## Impacto

- Migración `0127_producto_vence_el.sql`. La columna vieja queda en la base sin uso; las notas no se convierten, porque son texto libre.
- API: `PUT /api/productos/{id}/vencimiento` con `{"vence_el": "AAAA-MM-DD" | null}` reemplaza a `…/nota-vencimiento`.
- Es **una fecha por producto**, no por partida: va la que vence primero. Al poner una más lejana en la compra se ofrece dejar la que rige.
- La compra no guarda la fecha: la pantalla llama a `PUT …/vencimiento` por cada producto después de registrarla. El ítem del ticket suma `vence_el` (solo lectura) en la API.
- Los 7 días son fijos en el código (`dominio.DiasPorVencer`).
