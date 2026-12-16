---
name: escpos-tm-t20
description: Impresión en la Epson TM-T20 por USB con ESC/POS crudo sobre /dev/epson-pos — inicialización, página de códigos PC858 para acentos y ñ, alineación, negrita, tamaños, corte, pulso de cajón ESC p solo con efectivo, QR nativo GS ( k o imagen GS v 0, ancho de 48 columnas, contenido de tickets y etiquetas (11.1) y golden files con FakeImpresora. Usala al tocar el módulo hardware, tickets, etiquetas o el cajón.
---

# Impresora Epson TM-T20 y cajón

Fuentes: `CLAUDE.md` (Hardware), RF-04, RF-39, RF-47, RNF-05, 11.1, 13, T-PC1-17. **Pendiente 7:** modelo exacto (II, III, IV, X) — cambia página de códigos, corte y QR nativo. Confirmarlo antes de cerrar la tarea.

## Dispositivo
- `/dev/epson-pos` (regla `udev` sobre `/dev/usb/lp0`, módulo `usblp`). Usuario `pos` en el grupo `lp`. **No** se da de alta en CUPS.
- Abrir `O_WRONLY`, escribir el documento entero, cerrar. Errores de escritura → error de dominio "La impresora no responde" (sin cortar la venta: la impresión va por el outbox).
- Ruta configurable; en desarrollo y pruebas, `FakeImpresora` escribe a un archivo.

## Comandos (bytes)
| Acción | Bytes |
| :--- | :--- |
| Inicializar | `1B 40` |
| Página de códigos PC858 | `1B 74 13` (n = 19) — verificar con el modelo |
| Alinear izq/centro/der | `1B 61 00/01/02` |
| Negrita on/off | `1B 45 01/00` |
| Tamaño (doble ancho+alto) | `1D 21 11`; normal `1D 21 00` |
| Avanzar n líneas | `1B 64 n` |
| Corte parcial con avance | `1D 56 42 00` |
| Pulso de cajón (pin 2) | `1B 70 00 19 FA` |
| Código de barras EAN-13 | `1D 6B 02` + 12/13 dígitos + `00` (o `1D 6B 43 0D` + datos) |
| QR nativo | secuencia `1D 28 6B` (modelo 2, módulo 5, corrección M, guardar, imprimir; centrado). El QR de la factura sigue con `GS ( k` (ADR 0043) |
| Imagen raster | `1D 76 30 00 xL xH yL yH` + datos; solo para los carteles de ofertas, 576 puntos de ancho y franjas de 128 filas (ADR 0068) |

## Texto y codificación
- Convertir UTF-8 → PC858 con una tabla propia para los caracteres que se usan (á é í ó ú Á É Í Ó Ú ñ Ñ ü Ü ¿ ¡ ° €) y reemplazo seguro para el resto (`?`). Evitar dependencias nuevas; si se elige `golang.org/x/text/encoding/charmap` (`CodePage858`), registrar el ADR.
- Ancho: 80 mm, fuente A = **48 columnas**. Funciones `Columnas(izq, der, ancho)` y recorte de descripciones.
- Importes con la función de formato de `shared/dinero`; signo negativo "-" (U+2212 no existe en PC858).

## Cajón
Pulso **solo** cuando el cobro incluye efectivo, o con `G` (PIN del Dueño, auditado). La impresora debe estar encendida aunque no se imprima ("No imprimir" igual abre el cajón).

## Contenido (11.1)
- **Ticket no fiscal:** nombre de fantasía, dirección y teléfono; fecha y hora (Buenos Aires); número de ticket; operador; ítems (descripción, cantidad o peso, unitario, importe); ajustes; total; pagos por medio y vuelto; cliente y saldo si es fiado; "Documento no válido como factura"; "Comprobante en trámite" si corresponde.
- **Factura C (PC-3):** además datos del emisor, `PV-número`, receptor y su condición IVA, "A CONSUMIDOR FINAL", CAE, vencimiento, QR de ARCA.
- **Etiqueta 80 mm:** nombre, precio grande, precio por kg y por 100 g en pesables, código de barras si tiene EAN, fecha de actualización.
- **Ticket interno** (retiro, ingreso, pago a proveedor): tipo, monto, concepto/proveedor, operador, fecha y hora.

## Golden files
- Un generador puro `Documento → []byte` y pruebas que comparan con `testdata/escpos/<caso>.bin`.
- Flag `-update` para regenerar a conciencia (`go test ./internal/hardware/... -update`); el diff de un golden se revisa como código.
- Para leer un golden: volcado hex + texto decodificado (helper de prueba).
- Casos mínimos: ticket simple, con acentos y ñ, pesable, ajustes, pago mixto con vuelto, fiado con saldo, reimpresión, ticket interno, etiqueta.

## Nunca
La impresora real en `make test` (la prueba real es `[Persona]` en T-PC1-17), imprimir dentro de la transacción de la venta, abrir el cajón sin efectivo.
