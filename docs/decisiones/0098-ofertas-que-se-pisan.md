# 0098. Ofertas que se pisan: se guardan y la caja elige la más conveniente

Fecha: 2026-12-23. Estado: aceptada (delegación del Dueño). Tarea: T-NUE-33.

## Contexto
Hasta acá una oferta ACTIVA no se podía guardar si un producto suyo estaba en otra en las mismas fechas (409 `oferta_solapada`), y el ticket elegía «la más reciente» en el borde. El lienzo pide guardarlas y aplicar la que más le conviene al cliente.

## Decisión
- Se guarda siempre; la API devuelve `se_pisa_con`. `oferta_solapada` queda solo al aceptar un combo sugerido y en los borradores del asistente (guardas contra duplicados).
- Un producto que está en dos o más ofertas entra al ticket a precio normal y sin oferta en la línea (`item_venta` no deja cambiar oferta ni precio). Todo su descuento sale en líneas AJUSTE, que se recalculan en cada cambio del ticket.
- Por cada grupo de ofertas que comparten productos se prueban todos los órdenes (hasta 6 ofertas, las más recientes de las que alcanzan con lo que hay en el ticket); cada una toma los juegos que puede de lo que quedó libre y gana el orden que más descuenta. Cada unidad (incluidos los disparadores de una venta cruzada) entra en una sola oferta. En un empate, la más reciente. Reparto exacto al centavo con `dinero.Prorratear` (RN-08); ninguna línea queda en $0.
- Con más de 6 que alcanzan, las que sobran no se descartan: se prueban al final de cada orden, sobre lo que quedó libre, y además cada una se prueba primera. Así el cliente nunca paga más que con la mejor de ellas sola (T-NUE-118, 2026-12-25: antes las que sobraban no se aplicaban, aunque las otras fueran de productos que no estaban en el ticket).
- Sin ofertas que se pisen, el cálculo es el de antes.

## Consecuencias
- En una oferta de precio que se pisa, el ticket muestra el precio normal y el descuento aparte.
- Devolver a medias algo que entró en un AJUSTE de oferta pide devolver todo lo de esa oferta, también si es de precio.
- Si una línea se reparte entre dos ofertas, «vendido» cuenta sus unidades en las dos.
- El piso de margen (RN-25) se sigue controlando oferta por oferta; como no se acumulan, ninguna venta junta dos descuentos sobre la misma unidad.

## Enmienda del 2026-12-29: también se prueba usar menos juegos
Origen: FIX-20261229-simulacion-3, M2 (T-PC6-15). Probar los órdenes no alcanzaba: cada oferta tomaba todos los juegos que podía. Con «2 por» y «3 por» sobre el mismo producto, 7 unidades salían más caras que combinando las dos.

- Después de los órdenes se prueba, para cada oferta, usar desde todos los juegos posibles hasta ninguno. Reemplaza al reparto anterior **solo si descuenta más**; en un empate queda el de antes.
- La búsqueda se corta en `maxPruebas` para no demorar la caja. Pasado ese tope puede no llegar a la mejor combinación, pero nunca cobra más que antes de esta enmienda.
- Una prueba compara miles de carritos al azar contra todas las combinaciones posibles.
- En una oferta de grupo se prueba además de qué producto salen las unidades: el total no depende del orden de escaneo.
- Una venta cruzada terminada compite solo con el descuento que ya tenía puesto.
