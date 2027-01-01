# Pendientes de backend y de pantalla

Solo lo que falta. Los contratos ya hechos y conectados del rediseño están en `historial/BACKEND-PENDIENTE-2026-12.md` y las pantallas ya programadas, en `historial/FRONTEND-PENDIENTE-2026-12.md`.

Antes de programar uno, mirá si toca el documento maestro: en ese caso primero va la propuesta (`/pos:proponer-cambio`). Al terminarlo, borralo de acá.

## Comprobantes: `pago_id` en la factura de un cobro recibido unido a la venta (F-041, revisor de caja)
- **Falta el backend.** `GET /api/fiscal/comprobantes` no manda `pago_id` en la factura de un cobro recibido que quedó unido a la venta. Sin ese dato, «Facturar de nuevo» no puede saber si ese pago ya se rehízo, y la pantalla no lo cubre todavía.
- Lo que haría falta: `pago_id` en cada comprobante de la respuesta, también en el de un cobro recibido unido a una venta, para que `refacturable_centavos` lo descuente.

## Listas y compras: «Caja de N» o «Pack de N» (Q-Listas, fidelidad)
- **Falta el backend.** La pantalla dice siempre «Pack de N»: solo se guarda `unidades_por_pack`, no cómo viene, y las láminas usan «Pack de 6» y «Caja de 12» según el producto.
- `GET /api/compras/listas/comparar` (y las líneas de lista) suman `"presentacion": "PACK"|"CAJA"|null` (`null` = «Pack»), leída de la lista del corredor y corregible en la revisión. Cajero no accede, como hoy. Errores: `400 datos_invalidos` con otro valor.

## Lista de productos: «Cambió hoy» después de importar (auditoría 2026-12-26, U-014)
- **Falta el backend.** Después de importar el catálogo, todos los productos dicen «Cambió hoy». La pantalla no puede distinguirlo: el producto no trae de dónde vino su último cambio de precio (`precio_actualizado_en` es igual a `created_at` también en un alta a mano).
- Lo que haría falta: en `GET /api/productos`, un dato del origen del último cambio de precio (por ejemplo `precio_origen: "importacion"`), que ya está en el historial de precios. Con eso la lista no marca lo que cambió por la importación.

## Cobro: sacar el documento del cliente bajo el tope (propuesta 0157, opción A)
- **Falta el backend.** La pantalla ya deja corregir el documento con «Cambiar» mientras no se cobró ninguna parte. No puede **sacarlo** (que la factura salga a Consumidor Final): al abrir el cobro, «no mandar documento» significa «dejar el guardado» (ADR 0137, punto 4).
- Lo que haría falta: que la apertura del cobro acepte «sin documento» de forma explícita (por ejemplo `"receptor": null` distinto de no mandar el campo), solo bajo el tope de RN-09 y solo sin partes cobradas; sobre el tope sigue siendo obligatorio. Con prueba en `pos/servicio` y enmienda del ADR 0137.

## Facturar un cobro recibido «A revisar»: la duda antes de confirmar (propuesta 0161, punto 12; U-141)
- **Falta el backend.** Hoy la duda llega recién con el rechazo: `POST /api/cobros-recibidos/{id}/facturar` responde 409 `pago_anotado` con `motivos` y `candidatos`, y la pantalla abre una segunda ventana. La lámina I-Facturar-o-no-es-venta dibuja una sola.
- Lo que haría falta: que la lista (`GET /api/cobros-recibidos`) o una lectura por cobro entregue los `motivos` y `candidatos` de un cobro «A revisar» sin pedir el PIN ni facturar nada (solo lectura, sin salida nueva a Mercado Pago: la consulta de devolución sigue yendo después del PIN, ADR 0114). Con eso la pantalla abre directo «Puede ser un pago que ya anotaste».

## Facturar un cobro recibido: el importe que sale en la lista (auditoría 2026-12-27, D20)
- **Falta el backend.** La primera ventana «¿Facturar este cobro?» muestra el total que entró aunque haya devolución parcial. `GET /api/cobros-recibidos` trae `monto_devuelto_centavos` pero no `monto_a_facturar_centavos` (que solo sale en los `motivos` del 409 `pago_anotado`).
- Lo que haría falta: sumar `monto_a_facturar_centavos` (monto menos devuelto, `MontoAFacturar` de `pagos/dominio`) a cada cobro de la lista, cuando hay devolución. Así la ventana dice lo que va a salir, antes de confirmar. Sin cambio de rutas ni de errores.

## Pantalla: cobro recibido unido a un cobro de deuda

- **Falta en pantalla.** `etiquetaVinculoCobro` (`frontend/src/lib/cobrosRecibidos.ts`) y `TablaCobros.svelte` dicen «una venta» cuando hay `pago_id` sin número de venta. Desde el ADR 0083 eso también es un cobro de deuda (`Alt+W`): el texto tiene que nombrar los dos casos.

## Afuera a propósito (no programar sin que lo pida el Dueño)

- Cartel A4 «Fiestas»; teclas «−» y «+» del renglón (necesitan propuesta, RN-15); color por rubro; y «+ Guardar este» de WhatsApp, que tiene backend (ADR 0089) y ninguna pantalla lo usa.
