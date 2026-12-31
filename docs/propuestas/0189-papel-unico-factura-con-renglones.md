# Propuesta 0189 — Papel único: la Factura C con los renglones cuando un solo medio digital paga toda la venta

- Estado: propuesta. El Dueño aprobó el cambio de comportamiento el 2026-12-31 («Perfecto, apruebo los cambios»), pero no vio este texto: falta aprobarlo para aplicarlo al maestro.
- Detectada en: FIX-20261231-prueba-real (prueba con la impresora real)
- Sección del documento maestro: RF-04 (línea 168), RF-55 (línea 210), 11.1 ticket (línea 3386) y 11.1 factura C (línea 3388)

## Motivo
Con una venta pagada por un solo medio digital, la impresora sacaba dos papeles: el ticket (sin valor de factura) y la Factura C (sin productos). El Dueño pidió un solo papel para ese caso: la Factura C con los renglones, el CAE y el QR. Los mixtos siguen como hoy. Sin CAE a tiempo, sale el ticket como hoy. El maestro no dice nada de esto, y RF-55 ni siquiera menciona la factura impresa (solo la entrega).

## Texto actual
RF-04 (línea 168):
> Imprimir tickets no fiscales y facturas en Epson 80mm (ESC/POS, página de códigos CP850/PC858). QR de factura con `GS ( k` si el modelo lo soporta; si no, como imagen rasterizada (`GS v 0`). Contenido mínimo del ticket no fiscal en 11.1.

RF-55 (línea 210):
> Registrar la entrega del comprobante facturado (`impreso`, `digital`, `rechazado`) y ofrecer entrega digital (QR en visor o envío `wa.me`).

11.1, ticket (línea 3386): el texto completo termina con
> …si algún comprobante quedó `PendienteCAE`, la leyenda "Comprobante en trámite". Si la venta tiene nota, sale al pie como «Nota: …». …

11.1, factura C (línea 3388):
> …CAE, vencimiento del CAE y QR de ARCA. Una factura por cada pago digital (RN-04); si la venta tiene varias, se imprimen seguidas.

## Texto propuesto
RF-04, agregar al final:
> Si un único medio digital paga toda la venta, sale una sola Factura C con los renglones, en lugar del ticket (RF-55, 11.1).

RF-55, agregar al final:
> Imprimir la factura: si un único medio digital (Transferencia, QR o Tarjeta) paga toda la venta, sin vuelto, y la factura tiene CAE, sale sola en lugar del ticket, con los renglones, los pagos, el total, el CAE y el QR. Con pagos mixtos, el ticket y una factura por pago, como antes.

11.1, ticket, agregar al principio del párrafo:
> Cuando vale lo de la Factura C de papel único, el ticket no sale: el papel es la factura.

11.1, factura C, agregar después de «se imprimen seguidas»:
> **Papel único:** si un único medio digital paga toda la venta, sin vuelto, y la factura tiene CAE, la Factura C sale en lugar del ticket. Lleva lo de arriba más: número de ticket, fecha y hora, operador, renglones con sus ofertas y ajustes, total, pagos, la nota y el mensaje al pie del comercio. No lleva «Documento no válido como factura». En una reimpresión (`P`), «REIMPRESIÓN» en el encabezado. En «Imprimir factura» (`Alt+T`), la misma marca si la factura ya figuraba entregada en papel.

## Impacto
- Requisitos / CP: RF-04, RF-55, 11.1 (ticket y factura C). El CP de factura impresa (CP-23 y CP-10, según ADR 0043) gana un caso: pago único digital.
- Tareas del plan: T-PC3-06 (ADR 0043); la enmienda del ADR 0043 ya está escrita.
- Código ya hecho: `backend/internal/hardware/dominio/factura_detalle.go` (`PapelUnico`, `ComponerFacturaConDetalle`), `manejadores.go` (`papelUnico`, `ventaDeFactura`, `bytesSoloFactura`), goldens `testdata/escpos/factura-c-detalle-*`, tests `papel_unico_test.go`.
- Reglas de `.claude/rules/impresion.md` y `docs/sistema/modulos/hardware.md`: ya actualizadas.

## Alternativas
- Dejar dos papeles y solo agregar una línea en el ticket «Factura en el papel siguiente». Descartada por el Dueño.
- Imprimir los renglones dentro de la factura común sin cambiar el ticket: duplica la impresión en los casos mixtos. No se eligió.
