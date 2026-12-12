# T-PC3-06: revisión de caja (frontend)

Sin teclas nuevas; `H` y `config/atajos.json` sin cambios. Teléfono: campo propio con `restaurarSiRafaga`, y `P` no se dispara dentro de campos. Capa visual separada (`ComprobantesVenta.svelte` solo vista, lógica en `lib/`). Sin envío automático: el enlace `wa.me` solo abre el chat. Botón "Sin teléfono" deshabilitado presente.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
1. `ModalConsultarVentas.svelte:309-318` y `:265-270`: si falla `listar` (sin conexión o error), `cargarComprobantes` traga el error y deja `[]`. Como el bloque solo se muestra con `comprobantes.length > 0`, la sección desaparece sin aviso. El cajero cree que no hay facturas. Mostrar un aviso corto ("No pudimos traer las facturas.") y no ocultar el bloque.
2. `ModalConsultarVentas.svelte:305-318`: `seleccionarVenta` no limpia `comprobantes`, `telefono` ni `detalle` antes de pedir el detalle, y no descarta respuestas viejas. Al cambiar de venta se ve un instante el teléfono y las facturas de la anterior, y un clic rápido en "Imprimir" o "No la quiere" cae sobre la venta equivocada. Limpiar al empezar y comparar el id al volver (como mínimo `comprobantes = []` al seleccionar).
3. `ComprobantesVenta.svelte:87-97`: `onclick` del enlace de WhatsApp registra la entrega `DIGITAL` ("Enviada") al abrir el chat, no al enviar. Si el cajero cierra WhatsApp sin mandar, queda "Enviada". Es lo único posible sin API, pero la etiqueta es engañosa. Usar "Abierta en WhatsApp" o confirmar en el texto de estado.

## MENOR
1. `ComprobantesVenta.svelte:99-101`: "Sin teléfono" sale también cuando falta `fechaCbte`, `caeVto` o `urlQr` (`enlace()` devuelve null). El texto miente en ese caso. Separar los dos motivos.
2. `ComprobantesVenta.svelte:100`: con `ocupado` el botón dice "Enviar por WhatsApp" deshabilitado y el teléfono puede estar vacío. Aceptable, pero el cambio de texto entre estados puede confundir.
3. `ModalConsultarVentas.svelte:277`: `setTimeout(..., 1500)` sin limpiar al desmontar ni al cambiar de venta. Hace una consulta de más a la venta nueva. Guardar el id o limpiar en `onDestroy`.
4. `ModalConsultarVentas.svelte:271-282`: ya pasaron `pidiendoFactura` y `enviando`, pero `registrarEntrega` no tiene candado. Un doble toque manda dos `PUT`. Es idempotente por estado, pero conviene el mismo candado.
5. `ComprobantesVenta.svelte:70-73`: "Entregada: —" cuando no hubo entrega es seco. Mejor "Sin entregar".
6. `ComprobantesVenta.svelte:58`: botones con `py-3`, cómodos al toque. `tabindex="-1"` coincide con el resto del modal (el foco se queda en las filas). No hay problema.
7. Mensaje de éxito `Factura del ticket Nº N enviada a imprimir.` correcto y corto. El texto de error de la impresora depende del backend (no revisado acá).

## Offline
Imprimir y entrega usan solo el backend local; `wa.me` abre afuera y no bloquea. Sin CDNs ni fuentes nuevas.
