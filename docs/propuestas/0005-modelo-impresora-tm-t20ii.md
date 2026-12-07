# Propuesta 0005 — La impresora es una Epson TM-T20II (no una TM-T20 genérica)

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-17 (análisis, pendiente 7 resuelto por el Dueño el 2026-12-05)
- Sección del documento maestro: 1.1 (descripción general), 1.3 (hardware local), RNF-05, 10.6 (pendiente 7) y 10.3 (registro de decisiones)

## Motivo
1. El documento habla de «Epson TM-T20» en varios lugares. El Dueño confirmó el modelo exacto: **TM-T20II**. Es el dato que el pendiente 7 pedía para fijar la página de códigos, el corte y si imprime QR nativo (RF-04).
2. La implementación de T-PC1-17 ya usa TM-T20II: página de códigos PC858 (`ESC t 19`), corte parcial, 48 columnas en fuente A y QR nativo soportado. Sin este cambio, el maestro queda desalineado del código.

## Texto actual
> RNF-05 | Hardware Linux | Epson TM-T20 por USB vía el módulo `usblp` (`/dev/usb/lp0`, ESC/POS crudo, sin driver ni CUPS); reglas `udev` con nombres persistentes (`/dev/epson-pos`, `/dev/balanza-pos`); usuario del servicio en los grupos `lp` y `dialout`.

> 10.3 (registro): | 27/11/2026 | Impresora: Epson TM-T20 por USB.

> 1.1: «impresora térmica **Epson TM-T20 (80 mm, USB)**». 1.3 (Hardware Local): «Epson 80mm (ESC/POS)».

## Texto propuesto
> RNF-05 | Hardware Linux | Epson **TM-T20II** por USB vía el módulo `usblp` (`/dev/usb/lp0`, ESC/POS crudo, sin driver ni CUPS); reglas `udev` con nombres persistentes (`/dev/epson-pos`, `/dev/balanza-pos`); usuario del servicio en los grupos `lp` y `dialout`.

> 10.3 (registro) — nueva fila: | 06/12/2026 | Impresora: Epson TM-T20II por USB (modelo confirmado; pendiente 7 de 10.6). |

> 1.1: «impresora térmica **Epson TM-T20II (80 mm, USB)**». 1.3: «Epson TM-T20II 80mm (ESC/POS)».

## Impacto
- Requisitos / CP: RNF-05, RF-04 (la nota del modelo queda resuelta). Ningún CP cambia.
- Tareas del plan: T-PC1-17 ya lo usa. T-PC1-26 (udev y CUPS) no cambia: la regla y la prohibición de CUPS valen igual para TM-T20II.
- Código ya hecho: `hardware/dominio` (PC858, corte, `ESC t 19`) y `CLAUDE.md`, sección Hardware.
- Documento maestro: no se edita en esta tarea; la aplicación va en un commit aparte con la aprobación del Dueño (`POS_DOC_APROBADO=1`).

## Alternativas
- Dejar «TM-T20» y aclarar solo en el pendiente 7. Descartada: el texto de RNF-05 y del encabezado seguiría dando un modelo que no es el comprado.
- Poner «TM-T20II» solo en el registro de decisiones. Descartada: el encabezado y el RNF-05 son los que el equipo lee.
