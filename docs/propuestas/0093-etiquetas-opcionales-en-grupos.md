# Propuesta 0093 — Cambiar precios de un grupo sin mandar etiquetas

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: láminas P-Grupo-nuevo, P-Grupo-precio-distinto y P-Cambiar-precio-del-grupo (T-NUE-31)
- Sección del documento maestro: RF-13

## Motivo

Las ventanas de grupos tienen la casilla «Mandar las etiquetas a la cola»; hoy van siempre.

## RF-13

Actual:

> Un cambio manual del precio de venta o del precio por kg de un producto también envía su etiqueta a la cola (motivo `PRECIO_MANUAL`)

Propuesto:

> Un cambio manual del precio de venta o del precio por kg de un producto también envía su etiqueta a la cola (motivo `PRECIO_MANUAL`; al armar o cambiar un grupo de precio, o un producto suyo, se puede destildar)
