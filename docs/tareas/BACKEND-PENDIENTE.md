# Pendientes de backend y de pantalla

Solo lo que falta. Los contratos ya hechos y conectados del rediseño están en `historial/BACKEND-PENDIENTE-2026-12.md` y las pantallas ya programadas, en `historial/FRONTEND-PENDIENTE-2026-12.md`.

Antes de programar uno, mirá si toca el documento maestro: en ese caso primero va la propuesta (`/pos:proponer-cambio`). Al terminarlo, borralo de acá.

## Listas y compras: «Caja de N» o «Pack de N» (Q-Listas, fidelidad)
- **Falta el backend.** La pantalla dice siempre «Pack de N»: solo se guarda `unidades_por_pack`, no cómo viene, y las láminas usan «Pack de 6» y «Caja de 12» según el producto.
- `GET /api/compras/listas/comparar` (y las líneas de lista) suman `"presentacion": "PACK"|"CAJA"|null` (`null` = «Pack»), leída de la lista del corredor y corregible en la revisión. Cajero no accede, como hoy. Errores: `400 datos_invalidos` con otro valor.

## Lista de productos: «Cambió hoy» después de importar (auditoría 2026-12-26, U-014)
- **Falta el backend.** Después de importar el catálogo, todos los productos dicen «Cambió hoy». La pantalla no puede distinguirlo: el producto no trae de dónde vino su último cambio de precio (`precio_actualizado_en` es igual a `created_at` también en un alta a mano).
- Lo que haría falta: en `GET /api/productos`, un dato del origen del último cambio de precio (por ejemplo `precio_origen: "importacion"`), que ya está en el historial de precios. Con eso la lista no marca lo que cambió por la importación.

## Cobro: sacar el documento del cliente bajo el tope (propuesta 0157, opción A)
- **Falta el backend.** La pantalla ya deja corregir el documento con «Cambiar» mientras no se cobró ninguna parte. No puede **sacarlo** (que la factura salga a Consumidor Final): al abrir el cobro, «no mandar documento» significa «dejar el guardado» (ADR 0137, punto 4).
- Lo que haría falta: que la apertura del cobro acepte «sin documento» de forma explícita (por ejemplo `"receptor": null` distinto de no mandar el campo), solo bajo el tope de RN-09 y solo sin partes cobradas; sobre el tope sigue siendo obligatorio. Con prueba en `pos/servicio` y enmienda del ADR 0137.

## Afuera a propósito (no programar sin que lo pida el Dueño)

- Cartel A4 «Fiestas»; teclas «−» y «+» del renglón (necesitan propuesta, RN-15); color por rubro; y «+ Guardar este» de WhatsApp, que tiene backend (ADR 0089) y ninguna pantalla lo usa.
