# Propuesta 0049 — La etiqueta de un producto nuevo va sola a la cola

- Estado: aprobada y aplicada (Dueño, 2026-12-16, v3.14)
- Detectada en: pedido del Dueño (2026-12-16, revisión del estilo Almacén)
- Secciones del documento maestro: RF-13, 7.2 (`COLA_ETIQUETA`)

## Motivo
Hoy un cambio de precio encola la etiqueta, pero un alta no: el producto nuevo llega a la góndola sin precio si nadie se acuerda de pedirla.

## Texto actual (RF-13)
> Un cambio manual del precio de venta o del precio por kg de un producto también envía su etiqueta a la cola (motivo `PRECIO_MANUAL`). Como máximo hay una etiqueta pendiente por producto.

## Texto propuesto (RF-13)
> Un cambio manual del precio de venta o del precio por kg de un producto también envía su etiqueta a la cola (motivo `PRECIO_MANUAL`), y el alta de un producto con precio, también la rápida desde la caja, envía la suya (motivo `PRODUCTO_NUEVO`). La importación inicial del catálogo y los genéricos de precio libre no encolan. Como máximo hay una etiqueta pendiente por producto.

En 7.2, `COLA_ETIQUETA.motivo`: `"AUMENTO_MASIVO | PRECIO_MANUAL | PRODUCTO_NUEVO | MANUAL"`.

## Impacto
- Migración nueva: el `CHECK` de `motivo` está en la 0010, que no se edita.
- Código: alta de producto y alta rápida encolan en la misma transacción; la pantalla `Alt+E` muestra «Precio nuevo» o «Producto nuevo».
- Pruebas: alta, alta rápida, importación (no encola) y una sola pendiente por producto.

## Alternativas
- Preguntar «¿Imprimir etiqueta?» en cada alta: suma un paso; en la cola se puede quitar. Descartada.
