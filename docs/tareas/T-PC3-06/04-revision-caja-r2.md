# T-PC3-06: revisión de caja, ronda 2 (frontend)

Diff revisado: `git diff 3e0e948..HEAD -- frontend/`. Sin teclas nuevas (`H` y `config/atajos.json` intactos). Sin CDNs ni fuentes.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
Ninguno.

## MENOR
1. `ModalConsultarVentas.svelte` `imprimirFactura`: `seleccionarVenta` no se bloquea con `pidiendoFactura`. Si el cajero cambia de venta mientras la impresión está en vuelo, el "enviada a imprimir" de la venta A puede aparecer sobre la B. La acción no cae sobre otra venta (el id se toma al empezar), solo el mensaje. Cortar con `if (enviando || pidiendoFactura) return` o comparar el id antes de mostrar el mensaje.
2. `imprimirFactura` no mira `registrandoEntrega` (la UI lo cubre porque `ocupado` deshabilita los botones). Opcional: agregarlo al guard.
3. Texto de entrega vacía sigue "Entregada: —" (menor 5 de la ronda 1, sin cambios; opcional).

## Resuelto (ronda 1)
- IMPORTANTE 1, aviso de error: `errorCarga` muestra "No pudimos traer las facturas…" con `Reintentar` (`role="alert"`). El bloque ya no desaparece (`comprobantes.length > 0 || errorFacturas`) y no dice "no tiene facturas". Hay prueba Vitest y e2e.
- IMPORTANTE 2, respuestas viejas: `lib/vigencia.ts` (con prueba). `seleccionarVenta` limpia `comprobantes`, `telefono`, `detalle` y el temporizador al empezar, y descarta respuestas viejas (detalle, facturas, error y `cargandoDetalle`). `registrarEntrega` y el temporizador comparan el id de venta. Imprimir y "No la quiere" ya no caen sobre otra venta. `onDestroy` invalida lo que está en vuelo.
- IMPORTANTE 3: etiqueta "Abierta en WhatsApp" (componente, pruebas y e2e).
- MENOR 1: "Sin teléfono" solo si hay CAE, fecha, vencimiento y QR (con prueba).
- MENOR 3: temporizador único, limpiado al cambiar de venta y al desmontar.
- MENOR 4: candado `registrandoEntrega` (también entra en `ocupado`).
- Extra: `urlWhatsAppFactura` devuelve null con importe <= 0 (con prueba).
