# 0134 — Oferta de todo un grupo de precio

- Estado: aceptada (2026-12-26, Dueño)
- Tarea: T-NUE-147
- Requisitos: RF-14, RF-93, RN-18, RN-25; propuesta 0144
- Amplía: ADR 0081

## Decisión

1. `oferta.grupo_precio_id` marca la oferta de todo un grupo. Solo PRECIO y CANTIDAD (`CHECK`). Sin clave foránea: borrar un grupo vacío no tiene que tocar una oferta terminada.
2. `oferta_item` sigue teniendo un renglón por producto. Así la caja, los avisos de ofertas que se pisan, los informes y las devoluciones usan lo mismo que antes.
3. Dos triggers sobre `producto.grupo_precio_id` mantienen esos renglones igual al grupo mientras la oferta no esté terminada, aunque ya tenga ventas. La terminada conserva los que tuvo. El último producto que sale se queda, para que la oferta no quede vacía.
4. `Oferta.ComoUno()` la reduce a un producto con el nombre del grupo para evaluar el margen, armar el cartel y publicar. Los productos del grupo comparten precio y costo. Si el costo es estimado, se usa el más alto.
5. En la caja, `OfertaTicket.Mezcla` hace que una por cantidad cuente juntas las unidades de todos sus productos. El descuento se reparte entre las líneas como siempre.
6. El ritmo de venta suma lo vendido de todo el grupo.
7. En pantalla y en el ticket impreso, las líneas de una misma oferta CANTIDAD o COMBO van juntas y el descuento una sola vez, sumado, con «(N veces)» si entró más de una (`RenglonesConOfertas` y `ordenarTicket`, mismo orden). Los `AJUSTE` siguen guardados por línea. N sale del descuento total sobre el de un juego; si no da exacto, no se muestra.

## Descartado

- Resolver los productos del grupo en cada lectura, sin `oferta_item`: había que tocar todas las consultas y una oferta terminada cambiaría con el grupo.
- Una oferta por producto creadas juntas: no permite mezclar y repite carteles.
