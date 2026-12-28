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

## Alta de producto y baja de merma: clave de solicitud (auditoría 2026-12-26, F-043 y F-044)
- **Falta el backend.** `POST /api/productos` y `POST /api/mermas` no aceptan `clave_solicitud`. Con la respuesta perdida, la pantalla evita repetir mirando si ya quedó (mismo nombre, tipo y precio y sin códigos; misma merma), solo mientras no se salga del formulario.
- Lo que haría falta: `clave_solicitud` única en las dos rutas, como el ajuste de stock (repetirla devuelve lo primero; con otros datos, 409). El alta de oferta (F-045) tiene el mismo hueco y hoy compara título, tipo, productos y fechas.

## Copias de seguridad: marcar las que ya se borraron (auditoría 2026-12-27, D13)
- **Falta el backend.** `GET /api/backups` (`backups/adaptadores/http/rutas.go`, `backupJSON`) trae `archivo` aunque el recorte de D13 ya haya borrado el archivo: la fila queda y la lista la muestra como una copia normal. La pantalla no puede distinguirla.
- Lo que haría falta: un campo que diga si el archivo sigue en la PC (por ejemplo `en_disco: bool`, con `os.Lstat` sobre `DirBackups`). Con eso la pantalla marca «Ya no está en la PC» y no ofrece restaurarla desde ahí (sigue disponible si subió a Drive).

## Copias de seguridad: `pos-server crear-backup` no recorta (auditoría 2026-12-27, D13)
- **Falta el backend.** La copia por terminal (`cmd/server/crearbackup.go`, `backups.CrearConClave`) no llama a `recortarCopias`: no borra las viejas, y la de la pantalla o la del turno las cuenta en el próximo recorte. Con las últimas 30 de D13, una copia por terminal puede dejar una más de la cuenta hasta la siguiente copia desde la app.
- Lo que haría falta: decidir si la copia por terminal también aplica el tope de 30 (`CopiasLocalesAConservar`), con la misma regla de `SePuedeBorrarLocal`. Si no, dejarlo escrito en el ADR de copias.

## Facturar un cobro recibido: el importe que sale en la lista (auditoría 2026-12-27, D20)
- **Falta el backend.** La primera ventana «¿Facturar este cobro?» muestra el total que entró aunque haya devolución parcial. `GET /api/cobros-recibidos` trae `monto_devuelto_centavos` pero no `monto_a_facturar_centavos` (que solo sale en los `motivos` del 409 `pago_anotado`).
- Lo que haría falta: sumar `monto_a_facturar_centavos` (monto menos devuelto, `MontoAFacturar` de `pagos/dominio`) a cada cobro de la lista, cuando hay devolución. Así la ventana dice lo que va a salir, antes de confirmar. Sin cambio de rutas ni de errores.

## Cierre Z: la vista previa del tope suma el monto entero de un cobro devuelto en parte (auditoría 2026-12-27, D20)
- **Falta el backend.** `VistaPreviaCierre` (`pagos/servicio/facturas_cierre.go`) suma `e.cobro.Monto` al tope de cada CUIT. Con un cobro devuelto en parte, la proyección cuenta lo que ya se devolvió y se muestra más de lo que va a salir.
- Lo que haría falta: sumar `MontoAFacturar()` en esa proyección (y en el monto de las facturas pedidas), igual que el worker. Con prueba que compare la vista previa con lo que el cierre pide.

## Pantalla: cobro recibido unido a un cobro de deuda

- **Falta en pantalla.** `etiquetaVinculoCobro` (`frontend/src/lib/cobrosRecibidos.ts`) y `TablaCobros.svelte` dicen «una venta» cuando hay `pago_id` sin número de venta. Desde el ADR 0083 eso también es un cobro de deuda (`Alt+W`): el texto tiene que nombrar los dos casos.

## Afuera a propósito (no programar sin que lo pida el Dueño)

- Cartel A4 «Fiestas»; teclas «−» y «+» del renglón (necesitan propuesta, RN-15); color por rubro; y «+ Guardar este» de WhatsApp, que tiene backend (ADR 0089) y ninguna pantalla lo usa.
