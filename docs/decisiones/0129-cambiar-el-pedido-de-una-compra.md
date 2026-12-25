# 0129 — Cambiar el pedido al que quedó unida una compra

- Estado: aceptada (2026-12-25, Dueño)
- Tarea: T-NUE-138 (propuesta 0136, auditoría D41)
- Requisitos: RF-90, RN-21, RNF-14, HU-14, CP-97
- Cambia: ADR 0069, punto 9 («el vínculo no se cambia después») y punto 10 (cierre del pedido)

## Contexto
`compra.pedido_id` se fija al cargar la compra y la tabla es de solo agregado. Elegir mal el pedido obligaba a anular la compra entera, y el pedido equivocado quedaba «Recibido» para siempre.

## Decisión
1. **Tabla propia de solo agregado**, `compra_pedido_cambio` (migración `0122`). La compra no se toca y vale el último cambio. Un `UPDATE` sobre `compra` perdería lo anterior y rompería RNF-14.
2. **Una sola definición de pedido vigente**: la vista `compra_pedido_vigente`. Toda lectura de «a qué pedido corresponde esta compra» sale de ahí. `compra.pedido_id` es el elegido al cargarla y se usa solo para reconocer la repetición del alta (ADR 0022): comparar con el vigente rechazaría un reintento legítimo.
3. **`RECIBIDO` → `ENVIADO`** solo si al pedido se le sacó una compra y le faltan productos. Lo decide el servicio con la misma comparación de la pantalla (`FALTA` o `DE_MENOS`) y lo repite el trigger `pedido_proveedor_transiciones`. Vale también para uno cerrado a mano con faltantes. `ANULADO` sigue siendo final y lo enviado no cambia.
4. **El pedido nuevo pasa solo a `RECIBIDO`** si no le falta nada. Lo hace el servidor en la misma transacción. Al cargar una compra completa, en cambio, lo sigue pidiendo la pantalla (`POST /api/pedidos/{id}/recibido`): eso no cambió.
5. **Sin `clave_solicitud`.** El pedido lleva el destino, no una suma: repetirlo encuentra la compra ya en ese pedido, responde 200 con `cambiado: false` y no anota ni audita de nuevo. Se mira antes de validar el pedido, que para entonces puede estar recibido.
6. **Solo el Dueño, sin PIN**, con `COMPRA_PEDIDO_CAMBIADO` en `LOG_AUDITORIA` (compra, pedido anterior y nuevo) en la misma transacción.

## Consecuencias
- Una consulta nueva que lea `compra.pedido_id` para saber el pedido de una compra está mal: va contra `compra_pedido_vigente`.
- Anular una compra sigue sin reabrir su pedido (afuera de la propuesta).
- No sale a la red ni toca costos, precios, stock, total ni pagos.

## Cómo se revierte
Quitar la ruta. La tabla y la vista quedan: explican los cambios ya hechos.
