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

## Ronda 1 (revisión F4)

- Hallazgo 5: `ComprobantesVenta` recibe `errorCarga` y `alReintentar`; si falla `listar` muestra "No pudimos traer las facturas. Revisá la conexión y probá de nuevo." con botón Reintentar (el bloque ya no se oculta).
- Hallazgo 6: `lib/vigencia.ts` (token por pedido). `seleccionarVenta` limpia `comprobantes`, `telefono`, `detalle` y el temporizador, y descarta respuestas de ventas anteriores (detalle y facturas). El `setTimeout` de 1,5 s se limpia al cambiar de venta y en `onDestroy`, y solo consulta si sigue la misma venta.
- Hallazgo 7: etiqueta "Enviada" pasó a "Abierta en WhatsApp".
- Menores de caja: "Sin teléfono" solo cuando el enlace falla por teléfono (si falta fecha/vencimiento/QR dice "Enviar por WhatsApp"); candado `registrandoEntrega` (también deshabilita los botones); `urlWhatsAppFactura` devuelve null con importe <= 0; la razón social ya iba con `trim` (sin cambio).
- Cambio de prueba existente (único permitido): texto "Enviada" -> "Abierta en WhatsApp" en `ComprobantesVenta.test.ts` y `e2e/consultar-ventas-factura.spec.ts`. Se dejó "Entregada: —" como estaba.
- Pruebas nuevas: `lib/vigencia.test.ts`, `ComprobantesVenta.test.ts` (error con Reintentar; sin QR no dice "Sin teléfono"), `whatsapp.test.ts` (importe <= 0), e2e `factura: si falla la carga de facturas avisa y deja reintentar`. La carrera entre ventas (6) se cubre con la prueba unitaria de vigencia; sin e2e propio.

## Ronda 3 (revisión F4, pruebas r2 y caja r2)

- Caja menor 1 y 2: `seleccionarVenta` no cambia de venta con una impresión o una entrega en vuelo (`pidiendoFactura`, `registrandoEntrega`), así el aviso "enviada a imprimir" no cae sobre otra venta; `imprimirFactura` también mira `registrandoEntrega`. Sin cambios de texto ni teclas.
- Pruebas (importante 3): e2e `consultar-ventas-factura.spec.ts` con `page.route` demorado (comprobante con CAE simulado por venta): respuesta vieja descartada (M3), comprobantes y teléfono limpios al cambiar de venta (M7), "No la quiere" sin doble PUT (M4, M6), cambio de venta bloqueado en vuelo, un solo temporizador al imprimir dos veces (M5) y temporizador cancelado al cambiar de venta. `vigencia.test.ts` suma dos casos de orden inverso y desmontaje, citando RF-55.
- Menor 9: `ComprobantesVenta.test.ts` con `fechaCbte` o `caeVto` nulos no dice "Sin teléfono".
- Menor 8 (clic de Reintentar en Vitest): no se hizo; Vitest corre en `node` sin DOM (ni jsdom ni happy-dom, y agregar una dependencia necesita aprobación). El clic sigue cubierto por el e2e `si falla la carga de facturas avisa y deja reintentar`.
- No se encontró ningún bug nuevo en el componente más allá del menor de caja.
