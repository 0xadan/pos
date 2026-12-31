---
name: escpos-tm-t20
description: Impresión en la Epson TM-T20 por USB con ESC/POS crudo sobre /dev/epson-pos — inicialización, página de códigos PC858 para acentos y ñ, alineación, negrita, tamaños, corte, pulso de cajón ESC p, QR nativo GS ( k o imagen GS v 0, ancho de 42 o 48 columnas, contenido de tickets y etiquetas (11.1) y golden files con FakeImpresora. Usala al tocar el módulo hardware, tickets, etiquetas o el cajón.
---

# Impresora Epson TM-T20 y cajón

Fuentes: `.claude/rules/impresion.md`, RF-04, RF-39, RF-47, RNF-05, 11.1, 13, T-PC1-17. Modelo confirmado: TM-T20II.

## Dispositivo
- `/dev/epson-pos` (regla `udev` sobre `/dev/usb/lp0`, módulo `usblp`). Usuario `pos` en el grupo `lp`. **No** se da de alta en CUPS.
- `usblp.Enviar` escribe el documento entero con un límite de tiempo y devuelve `ErrNoEnviado` (no llegó ningún byte) o `ErrIncierto` (llegó una parte: el pulso no se reintenta). Los impresos de la venta van por el outbox y no la cortan (ADR 0018); la página de prueba y las etiquetas salen en el momento.
- Ruta configurable; en desarrollo y pruebas, `FakeImpresora` escribe a un archivo.

## Comandos (bytes)
| Acción | Bytes |
| :--- | :--- |
| Inicializar | `1B 40` |
| Página de códigos PC858 | `1B 74 13` (n = 19) |
| Alinear izq/centro/der | `1B 61 00/01/02` |
| Negrita on/off | `1B 45 01/00` |
| Tamaño (doble ancho+alto) | `1D 21 11`; normal `1D 21 00` |
| Avanzar n líneas | `1B 64 n` |
| Corte parcial con avance | `1D 56 42 00` |
| Pulso de cajón | pin 2: `1B 70 00 19 FA`; pin 5: `1B 70 01 19 FA` (`cajon_pin` en `config/impresora.json`) |
| Código de barras | EAN-13: `1D 6B 43 0D` + 13 dígitos; EAN-8: `1D 6B 44 08` + 8 dígitos |
| QR nativo | secuencia `1D 28 6B` (modelo 2, módulo 5, corrección M, guardar, imprimir; centrado). El QR de la factura sigue con `GS ( k` (ADR 0043) |
| Imagen raster | `1D 76 30 00 xL xH yL yH` + datos; solo para los carteles de ofertas y las etiquetas con modelo del Dueño (ADR 0077), 576 puntos de ancho y franjas de 128 filas (ADR 0068) |

## Texto y codificación
- Convertir UTF-8 → PC858 con `CodificarPC858` (tabla propia completa en `hardware/dominio`; lo que no existe sale `?`), sin dependencias nuevas.
- Ancho: 80 mm, fuente A = 42 o 48 columnas (`columnas` en `config/impresora.json`; 48 por defecto). Funciones `dosColumnas`, `recortar` y `partirPorPalabra`.
- Importes con la función de formato de `shared/dinero`; signo negativo "-" (U+2212 no existe en PC858).

## Cajón
Pulso **solo** cuando un cobro (de venta o de cuenta) incluye efectivo, en una devolución en efectivo, en un retiro `R`, ingreso `Alt+I` o pago a proveedor `Y`, con `G` y en la prueba del cajón (estos dos auditados; con PIN del Dueño, salvo Dueño verificado o, en `G`, cajero con el permiso). **Nunca desde un celular** (ADR 0144): ni el cobro, ni la deuda en efectivo, ni el visor. La impresora debe estar encendida aunque no se imprima ("No imprimir" igual abre el cajón).

## Contenido (11.1)
- **Ticket no fiscal:** nombre de fantasía, dirección y teléfono; fecha y hora (Buenos Aires); número de ticket; operador; ítems (descripción, cantidad o peso, unitario, importe); ajustes; total; pagos por medio y vuelto; cliente y saldo si es fiado; "Documento no válido como factura"; "Comprobante en trámite" si corresponde.
- **Factura C (PC-3):** además datos del emisor, `PV-número`, receptor y su condición IVA, "A CONSUMIDOR FINAL", CAE, vencimiento, QR de ARCA. **Papel único** (FIX-20261231-prueba-real): si un solo medio digital paga toda la venta, sin vuelto, y hay CAE, la Factura C sale sola en lugar del ticket, con los renglones, pagos, nota y pie (`factura_detalle.go`).
- **Etiqueta 80 mm:** nombre, precio grande, precio por kg y por 100 g en pesables, código de barras si tiene EAN, fecha de actualización.
- **Ticket interno** (retiro, ingreso, pago a proveedor): tipo, monto, concepto/proveedor, operador, fecha y hora.

## Golden files
- Un generador puro `Documento → []byte` y pruebas que comparan con `testdata/escpos/<caso>.bin`.
- Flag `-actualizar` para regenerar a conciencia (`go test ./internal/hardware/dominio -run <Prueba> -args -actualizar`); el diff de un golden se revisa como código.
- Para leer un golden: el `.txt` versionado al lado de cada `.bin`.
- Casos mínimos: ticket simple, con acentos y ñ, pesable, ajustes, pago mixto con vuelto, fiado con saldo, reimpresión, ticket interno, etiqueta.

## Nunca
La impresora real en `make test` (la prueba real es `[Persona]` en T-PC1-17), imprimir dentro de la transacción de la venta, abrir el cajón fuera de los casos de «Cajón».
