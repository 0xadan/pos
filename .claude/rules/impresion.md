---
paths:
  - "backend/internal/hardware/**"
  - "backend/internal/shared/{pdf,raster}/**"
  - "backend/internal/**/adaptadores/impresora/**"
  - "backend/internal/catalogo/**/*{etiqueta,cartel,balanza}*"
  - "backend/internal/ofertas/**/*cartel*"
  - "backend/cmd/server/{balanza,pruebaimpresora}*.go"
  - "backend/internal/pos/**/{eventos,cajon,ticket_impreso,reimpresion,balanza}*.go"
  - "backend/internal/fiscal/**/{qr,entrega}*.go"
  - "backend/internal/catalogo/adaptadores/balanza/**"
  - "scripts/mint/*.rules"
  - "frontend/src/components/{etiquetas,carteles}/**"
  - "frontend/src/lib/*{artel,tiqueta,mpresora,alanza}*.ts"
  - "config/{impresora,comercio,balanza}.json"
---
# Impresora, cajón, etiquetas y balanza

Se carga sola al leer o editar un archivo de este tema: todo lo que sale por la impresora, el cajón y la balanza. Índice de reglas: `docs/sistema/README.md`.

## Hardware

- Impresora Epson TM-T20II por USB: `POS_IMPRESORA` (ruta absoluta; por defecto `/dev/epson-pos`, regla udev sobre `/dev/usb/lp0`, o `falso` para desarrollo y pruebas), ESC/POS crudo, página de códigos PC858 para acentos y ñ (tabla propia en `hardware/dominio`; lo que no existe sale `?`). No se da de alta en CUPS. El cajón se abre con `ESC p` a través de la impresora cuando el cobro incluye efectivo, al registrar un retiro (`R`), ingreso (`Alt+I`) o pago a proveedor (`Y`) (propuesta 0009, ADR 0019), o con `G`.
- Desde un celular no se abre el cajón ni se imprime solo (ADR 0144): el cobro, la deuda en efectivo y el visor no lo piden. El ticket sale con `POST /api/celular/ventas/{id}/imprimir`; el primer pedido del ticket de la venta sale sin «REIMPRESIÓN» ni auditoría, y los siguientes, con la marca y `TICKET_REIMPRESO` (igual que en la PC).
- Ancho y pin del cajón en `config/impresora.json` (`columnas` 42/48, `cajon_pin` 2/5). Datos del encabezado en `config/comercio.json`; en producción, las copias vigentes están en `/var/lib/pos/config/`. Un dato faltante no imprime su línea.
- Ventana corta ante falla (RF-39, RN-13, ADR 0018): el pulso del cajón se reintenta solo si no llegó ningún byte y se descarta a los 60 s de la confirmación; el ticket se reintenta hasta 120 s desde la confirmación y después se descarta. La venta no se toca: la caja avisa y se reimprime con `Alt+P` (RF-47, propuesta 0059). Una escritura parcial no reintenta el pulso.
- Prueba de hardware: `pos-server prueba-impresora` imprime la página de prueba (encabezado, acentos, regla y corte, sin pulso); `pos-server prueba-impresora cajon` solo envía el pulso, pide el PIN del Dueño sin eco y audita `CAJON_ABIERTO` (RN-21, ADR 0018). La página de prueba no pide PIN. Las dos se pueden hacer también desde la pantalla, en el momento y nunca por el outbox; el cajón pide PIN salvo con el Dueño verificado (ADR 0088, ADR 0133).
- Factura impresa (RF-55, ADR 0043): si un único medio digital (Transferencia, QR o Tarjeta) paga toda la venta, sin vuelto, y la factura tiene CAE, sale solo una Factura C con los renglones, los pagos, el total, el CAE y el QR, en lugar del ticket (papel único, `hardware/dominio/factura_detalle.go`). Si no, tras el ticket, una Factura C por cada pago digital con CAE, cada una con su corte; sin pulso de cajón. El ticket (o el papel único) espera el CAE hasta `EsperaCAE` = 10 s desde la confirmación (`pos/servicio`); si no llega, sale con la leyenda «Comprobante en trámite» y la factura se saca después desde `Alt+T`. La reimpresión (`Alt+P`, `Alt+T`) incluye las facturas sin espera. `entrega` (`IMPRESO`, `DIGITAL`, `RECHAZADO`): la impresión automática y `Alt+P` solo marcan `IMPRESO` si la entrega está vacía; los botones de `Alt+T` y la API sobrescriben. Dato del emisor faltante: se omite la línea.
- QR de la factura con `GS ( k` nativo (modelo 2, módulo 5, corrección M) y la URL de ARCA (`https://www.arca.gob.ar/fe/qr/?p=` + base64 del JSON v1). La TM-T20II lo soporta de forma nativa. `GS v 0` (imagen) se usa para los carteles de ofertas (ADR 0068) y para las etiquetas con modelo del Dueño (SVG revisado con lista blanca y rasterizado en la pantalla, ADR 0077); el QR de la factura sigue con `GS ( k`.
- En desarrollo, `FakeImpresora` escribe los bytes a `<POS_DIR_DATOS>/impresora-falsa.bin`; las pruebas comparan contra archivos "golden" en `testdata/escpos/`. Ninguna prueba usa la impresora real.
- Etiquetas de góndola (RF-15, ADR 0021): se imprimen con la misma `POS_IMPRESORA` en 80 mm (columnas 42/48), un corte por etiqueta, sin ventana corta; si falla, la etiqueta queda pendiente en la cola (`Alt+E`) y se reimprime. Los pesables llevan `$/kg` y `$/100 g`.
- Balanza (PC-4): lectura de etiquetas EAN-13 (formato en `config/features.json` → `balanza_ean`; el Dueño lo elige también en Configuración, con PIN y auditoría, ADR 0103) y exportación de PLU a archivo para el software del fabricante (formato `generico-1` y carpeta en `config/balanza.json`; ver `docs/decisiones/0050-balanza-etiquetas-plu.md`). No hay peso en vivo por puerto serie en la fase PC.

## Carteles

- Carteles PDF (RF-16, ADR 0061): escritor PDF 1.4 propio en `shared/pdf` con la biblioteca estándar (Helvetica base-14, WinAnsi), sin dependencias nuevas. Carteles de ofertas como imagen (ADR 0068): PNG de 1 bit con `image/png` y `compress/zlib` (`FlateDecode`) de la biblioteca estándar, sin dependencias nuevas.
