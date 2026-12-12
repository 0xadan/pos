# Implementación frontend (F3, dev-frontend) — T-PC3-06

Solo `frontend/`. Sin teclas nuevas; sin tocar backend ni el documento maestro.

## Hecho
- `lib/comprobantesApi.ts`: `crearClienteComprobantes(api)` con `listar`, `imprimir` y `registrarEntrega` (solo `DIGITAL` y `RECHAZADO`; ids inválidos no llaman a la red). Mapea a camelCase con `null` donde falta y no expone `doc_nro`.
- `lib/whatsapp.ts`: `DatosFacturaWhatsApp` y `urlWhatsAppFactura` (devuelve `null` sin teléfono válido; texto con tipo, PV-número, fecha, monto sin float, CAE, vencimiento y enlace del QR; nunca envía solo, S9).
- `components/ComprobantesVenta.svelte`: solo vista. Fila "Factura C 00002-00000123 · $… · Autorizada · Entregada: —"; botones grandes Imprimir factura, Enviar por WhatsApp (enlace `<a target="_blank">`; "Sin teléfono" deshabilitado) y No la quiere; todo deshabilitado sin CAE o con `ocupado`.
- `components/ModalConsultarVentas.svelte`: al elegir una venta carga sus comprobantes (si el pedido falla, lista vacía y sin error); si hay facturas muestra el campo "Teléfono" (precargado con el del cliente de la venta, incluido en el snapshot anti-ráfaga del lector) y `ComprobantesVenta`. Imprimir → POST y mensaje; clic en WhatsApp → PUT `DIGITAL`; No la quiere → PUT `RECHAZADO`; después recarga la lista.

## Resultados
- Vitest de los 3 archivos de la tanda: 27 en verde. `make lint` verde. `make test` verde (Go, Vitest 1801, medir-ram, instalación).
- `make test-e2e` completo: 197 pasaron (12,8 min), incluido `consultar-ventas-factura.spec.ts` (2 pruebas). La semilla alcanza: no hizo falta fixture nuevo.

## Desvíos
1. Prueba `ComprobantesVenta.test.ts`: sin cambios, pero el componente evita la clase `disabled:` de Tailwind (usa `[&:disabled]:`) porque la regex `\sdisabled` de la prueba coincide con ese texto dentro de `class`. Además `data-testid="comprobante-{id}"` va en el `<p>` de la fila (no en el contenedor) porque el helper `texto` corta en el primer cierre de etiqueta.
2. El clic de WhatsApp no pone `ocupado` (el enlace se reemplazaría por un botón antes de abrirse la pestaña); el PUT de `DIGITAL` corre sin bloquear la UI.
3. La sección de facturas y el campo Teléfono solo aparecen si la venta tiene comprobantes (efectivo sin facturas queda como antes).
4. Tras "Imprimir factura" la lista se recarga a los 1,5 s (la entrega `IMPRESO` la marca el worker del outbox).

## Pendientes (no son de esta tanda)
ADR 0043, `CHANGELOG.md`, `CLAUDE.md` (Hardware), notas de AUTONOMO.md.
