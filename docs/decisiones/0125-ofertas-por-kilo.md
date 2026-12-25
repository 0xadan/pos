# 0125 — Ofertas por kilo en la caja y en el cartel

- Estado: aceptada (2026-12-25, Dueño: propuesta 0130)
- Tarea: T-NUE-135 (tarea 1: oferta, caja y cartel; la lista de la balanza queda para la tarea 2)
- Requisitos: RF-14, RF-16, RF-30, RF-63, RN-06, RN-18, RN-25, HU-11, CP-88, CP-89

## Contexto
Una oferta de precio no aceptaba productos por peso. Al aceptarlos, una línea por importe o de una etiqueta con importe vale lo que dice y no puede recibir otro descuento (RN-06). Pero cuando dos ofertas se pisan, la caja descuenta con `AJUSTE` y lo recalcula en cada cambio del ticket; una línea guardada por peso no dice si se cargó por gramos o por importe.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Descontar siempre con `AJUSTE` | Un solo camino | Una etiqueta con importe cobraría menos que lo impreso |
| B. Deducir «por importe» comparando importe y gramos | Sin columna nueva | Falla cuando la cuenta da justa |
| C. Guardarlo en la línea (`item_venta.por_importe`) | Exacto, también en espera y al recuperar un ticket | Una columna más, que 7.2 todavía no nombra |

## Decisión
Opción C.
1. **Tipo:** es la oferta `PRECIO` de siempre, con el precio por kilo y la cantidad fija en 1 kg. El margen mínimo se mira por kilo. En `CANTIDAD` y `COMBO` los productos por peso siguen sin entrar.
2. **Por gramos,** igual que por unidad: una sola oferta va en el precio de la línea; si dos se pisan, la línea va a precio normal y el descuento sale en `AJUSTE` con la que más conviene.
3. **Por importe o etiqueta con importe:** la línea toma la oferta por kilo más barata, aunque otras se pisen. El importe no cambia, los gramos salen con ese precio y ninguna oferta de precio le agrega un `AJUSTE`, ni siquiera si empieza después.
4. **Al terminar la oferta** lo cargado conserva su precio, también en espera. Una pesada nueva va a precio normal aunque la oferta terminada siga en el ticket.
5. **Las consultas de la caja** (panel, búsqueda, código y consultor) dan el precio normal donde siempre y suman `precio_oferta_centavos` y `oferta_id`, por unidad y por kilo. La línea suma `oferta_tipo`, que se lee de la oferta y no se guarda.
6. **Devolución:** el descuento por kilo es por gramo, así que cada pesada se devuelve sola, entera o en parte, por lo que se pagó, también si dos ofertas se pisan. En las ofertas por unidad, por cantidad, combos y ventas cruzadas sigue como estaba: con `AJUSTE`, se devuelve todo lo de la oferta junto.
7. **Cartel:** el servidor dice qué va en grande (`destacar`): los 100 g si el rubro es Fiambrería y el kilo en los demás. En los modelos que sube el Dueño, `precio`, `precio_antes` y `ahorro` son siempre los del kilo: el modelo puede no llevar la unidad, y los 100 g tienen su marca (`precio_100g`). El mensaje y la imagen de WhatsApp siguen al cartel: en fiambrería suman los 100 g (`precio_100g_centavos`).
8. **«Necesitás vender»** se redondea al gramo en una oferta por kilo y a la unidad en las demás.

## Consecuencias
- Migración 0120, que agrega `por_importe` (0 en lo anterior; no cambia después de guardada).
- Una línea por importe de un producto que no tiene oferta por kilo pero sí venta cruzada recibe el descuento de la cruzada, como hasta ahora.
- Los precios de oferta se calculan al consultar: una pantalla que guarda el panel tiene que volver a pedirlo para ver una oferta que empieza o termina.
