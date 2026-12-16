# 0068 — Carteles de ofertas como imagen: un solo molde en la pantalla, salida por la Epson (`GS v 0`) y por PDF

- Estado: aceptada en principio (Dueño, 2026-12-16); se completa con el plan de T-PC6-18. Depende de la propuesta 0043.
- Tarea: T-PC6-18 (backend) y T-PC5-03 (pantalla)
- Requisitos: RF-16 (texto de la propuesta 0043), RF-15 (misma cola de impresión), RN-21 no aplica.

## Contexto
Los carteles del lienzo (`Cartel80Vertical`, `Cartel80Vertical2`, `Cartel80Horizontal2`, `Cartel80Tira`, `CartelA4*`, `CartelTipos`, `FiambreA4*`) llevan bloques negros, estrellas, letra condensada y números gigantes. Con las letras propias de la Epson no salen. ADR 0043 descartó `GS v 0` solo para el QR de la factura (alcanza `GS ( k`). ADR 0061 hizo un PDF de texto que no sigue el diseño.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Todo en el backend (Go dibuja la imagen y el PDF) | La pantalla solo pide | Librería de fuentes nueva (`golang.org/x/image`) y fuente TTF; cada modelo se escribe dos veces (vista previa y salida) y pueden no coincidir |
| B. Molde en la pantalla, datos y salida en el backend | Un modelo se escribe una vez; la vista previa es lo que sale; la plata se calcula en Go; sin dependencias en Go | La conversión a imagen depende del navegador (Tauri en Mint y, en AND-1, el celular): hay que probarla en los dos |
| C. Solo texto de la Epson (`CartelTermica`) | Lo más simple | No se parece al diseño; el Dueño lo descartó |

## Decisión
Opción B.
1. **Datos:** `GET /api/ofertas/{id}/cartel` devuelve las partes ya calculadas en Go con `shared/dinero`: banda, producto, presentación, antes, precio, ahorro, porcentaje (redondeado para abajo: nunca promete de más), condición, precio por kilo o litro y por 100 g, días y texto de vigencia, y los modelos que le sirven a ese tipo de oferta. La pantalla no hace cuentas de plata.
2. **Molde:** componentes de la pantalla en SVG, copiados de los artboards del lienzo. La letra condensada es un archivo OFL incluido en el frontend (sin internet), igual en la PC y en el celular.
3. **Imagen:** la pantalla convierte el cartel a una imagen de 1 bit: 576 puntos de ancho para la Epson (72 mm a 8 puntos/mm) y 300 dpi para A4. El código de barras EAN-13 se dibuja en la imagen.
4. **Epson:** `POST /api/carteles/imprimir` recibe la imagen PNG, valida el ancho exacto y un alto y peso máximos, la convierte a `GS v 0` por franjas en `hardware/dominio` y la manda por la cola de etiquetas (`Alt+E`): reintento, sin ventana corta, nunca dentro de una venta. Golden en `testdata/escpos/`.
5. **A4:** `POST /api/carteles/pdf` envuelve la imagen en un PDF con el escritor de ADR 0061 (imagen con `FlateDecode` de `compress/zlib`), una hoja con 1, 2 o 4 carteles. «Guardar PDF» lo guarda; «Imprimir» lo abre con el visor del sistema si la ventana no imprime.
6. **Sin dependencias nuevas en Go.** La letra OFL es un archivo nuevo del frontend y se anota en `CLAUDE.md` con su versión.

## Consecuencias
- `CLAUDE.md`, Hardware: «`GS v 0` (imagen) no se implementa» pasa a «`GS v 0` solo para los carteles de ofertas (ADR 0068); el QR de la factura sigue con `GS ( k`».
- El PDF de texto de ADR 0061 queda reemplazado; el escritor PDF se conserva y suma imágenes.
- Papel térmico: se borra con sol y calor; los bloques negros gastan papel y tardan un poco más. La primera impresión real la hace el Dueño ([Persona]).
- Las etiquetas de góndola (RF-15) pueden usar el mismo camino en una tarea aparte.

## Cómo se revierte
Volver a la opción C para 80 mm (`CartelTermica`) y al PDF de texto de ADR 0061. La API de partes se conserva.
