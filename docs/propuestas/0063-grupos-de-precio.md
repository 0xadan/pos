# Propuesta 0063 — Grupos de precio y ficha de producto más simple

- Estado: aprobada y aplicada (Dueño, 2026-12-19, v3.18: «el grupo de precios está perfecto» y «sí, las apruebo» sobre los bocetos de T-DIS-23; las preguntas abiertas se resolvieron con las respuestas por defecto mostradas en la galería)
- Detectada en: pedido del Dueño (2026-12-19: «necesito que los productos puedan pertenecer a grupos, por ejemplo la línea de Coca-Cola sale lo mismo y por lo tanto va a tener el mismo precio, o los yogures, que los distintos sabores tienen el mismo precio»; y «Productos sigue sin convencerme»: la ficha y el alta, lo lento de usar y el aspecto general)
- Secciones del documento maestro: RF-93 (nuevo), RF-13, 7.2 (`GRUPO_PRECIO`, `PRODUCTO.grupo_precio_id`), CP-77 a CP-79 (nuevos)

## Motivo
Hoy cada sabor o variante es un producto suelto: cuando sube la Coca-Cola 1,5 L hay que cambiar el precio de cada una (Original, Zero, Light…) o armar un aumento masivo por marca que se lleva productos que no van. El Dueño eligió que el grupo comparta **precio y costo** (respuesta del 2026-12-19); cada producto sigue con su código, nombre, foto y stock.

## Texto propuesto (RF-93, nuevo; PC-6, Should, OBJ-04)
> **Grupos de precio.** El Dueño puede juntar productos que se venden al mismo precio (por ejemplo, la línea Coca-Cola 1,5 L o los yogures de un mismo tamaño en todos sus sabores) en un **grupo de precio** con nombre. Los productos del grupo comparten **costo, margen y precio de venta**; cada uno conserva su código, nombre, marca, foto, categoría y stock. Cambiar el costo o el precio de cualquiera de ellos (en la ficha, en una compra, con una boleta leída por IA o con el aumento masivo) lo cambia en todos, deja una fila de historial por producto y manda las etiquetas de todos a la cola (motivo `PRECIO_MANUAL`, o el del cambio que lo originó). Al sumar un producto a un grupo toma el precio y el costo del grupo, avisando antes si el suyo era distinto. Un producto está en un grupo como máximo. Sacarlo del grupo le deja el último precio y costo. Solo productos de tipo Normal: los pesables y los genéricos de precio libre no se agrupan. Las ofertas siguen siendo por producto.

## Texto propuesto (agregado a RF-13)
> … Si el aumento alcanza a un producto de un grupo de precio (RF-93), alcanza al grupo entero, y la vista previa lo muestra.

## Modelo de datos (7.2)
- Tabla nueva `GRUPO_PRECIO` (`id`, `nombre` único, `costo_centavos`, `margen_pb`, `precio_centavos`, `costo_real`, `created_at`, `updated_at`).
- `PRODUCTO.grupo_precio_id` (nullable). Con grupo, el precio y el costo del producto se mantienen copiados del grupo en la misma transacción, así la caja, la búsqueda, las etiquetas y los informes siguen leyendo el producto como hoy.

## Pruebas nuevas
| ID | Caso | Dado | Resultado |
| :--- | :--- | :--- | :--- |
| CP-77 | Cambiar precio de uno cambia el grupo | Grupo «Coca 1,5 L» con 3 productos a $2.500 | Al poner $2.800 en uno, los 3 quedan en $2.800, con 3 filas de historial y 3 etiquetas en la cola. |
| CP-78 | Compra actualiza el costo del grupo | Grupo «Yogur 190 g» con 4 sabores | Cargar una compra solo del de frutilla cambia el costo de los 4 y quedan en «costo real». |
| CP-79 | Sumar con precio distinto | Producto a $2.400 y grupo a $2.500 | Al sumarlo se avisa la diferencia; confirmado, queda en $2.500 con su historial y su etiqueta encolada. |

## Precisiones aprobadas con los bocetos (2026-12-19)
- Un grupo sin productos no tiene precio y toma el del primero que se suma; solo se borra vacío.
- Se puede elegir el grupo en el alta. Pesables y precio libre no muestran la fila del grupo.
- En la ficha, guardar un precio o costo nuevo de un producto agrupado pide confirmar; en compras, boletas y aumento masivo alcanza con su vista previa. El aviso al sumar sale también si solo difiere el costo.
- El cajero ve el nombre del grupo sin poder cambiarlo. Las etiquetas del grupo van a la cola, sin opción de no encolar.

## Ficha de producto (sin cambio de requisitos)
El Dueño marcó que la ficha y el alta le resultan largas, lentas de usar y feas. Va como tarea de diseño (T-DIS-23) sin cambiar requisitos: el rol `disenador` dibuja en estilo Almacén una ficha más corta (arriba lo de todos los días: nombre, precio, costo y grupo; lo que se usa poco, como referencia, contenido neto, PLU y códigos extra, en un bloque «Más datos») y el Dueño la aprueba antes de programarla. En esa ficha entra el selector de grupo.

## Impacto
- Requisitos / CP: RF-93 y CP-77 a CP-79 nuevos; RF-13 amplía. CP-32 no cambia (sigue valiendo producto por producto).
- Tareas: T-DIS-23 (bocetos y ficha nueva) y T-PC6-xx (grupos de precio: migración, servicio, API y pantalla). Toca el único camino de actualización de precio y costo (`catalogo/servicio`), compras, boletas IA y aumento masivo.
- Riesgo: un cambio de precio en un grupo grande encola muchas etiquetas a la vez (una por producto, como ya pasa con el aumento masivo).
