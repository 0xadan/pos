# Propuesta 0043 — Carteles de ofertas en Epson 80 mm y contenido neto del producto

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.12, CP-73)
- Detectada en: diseño de T-PC5-03 (`docs/tareas/T-PC5-03/carteles-analisis.md`)
- Sección del documento maestro: RF-16, 7.2 (PRODUCTO), 9 (PC-6), historial de decisiones

## Motivo
El Dueño diseñó en Claude Design carteles de ofertas para la Epson 80 mm (vertical, horizontal y tira de estante) y para A4 (hoja, de a 2 y de a 4), con varios modelos. RF-16 solo habla de A4/PDF, y el PDF que se hizo en T-PC5-03 es texto centrado que no sigue esos diseños. Además, la ley (Res. 4/2025, citada en `CartelGuia` del lienzo) pide el precio por kilo o litro en letra más chica, y para los productos envasados el sistema no sabe cuánto contienen.

## Texto actual (RF-16)
> Carteles A4/PDF generados desde las Ofertas. | Should | PC-5 | OBJ-06

## Texto propuesto (RF-16)
> Carteles de ofertas generados desde las Ofertas, con los modelos del diseño del Dueño: en la Epson 80 mm (vertical, horizontal y tira de estante, impresos como imagen) y en A4/PDF (hoja entera, de a 2 y de a 4). El cartel muestra el precio por kilo o litro cuando el producto tiene contenido neto o es pesable. Se pueden imprimir varias ofertas en lote y una «Lista de ofertas» vigentes en un ticket. | Should | PC-5/PC-6 | OBJ-06

## Otros cambios
- **7.2, PRODUCTO:** agregar `int contenido_milesimas "opcional; contenido neto en g, ml o unidades de medida"` y `string unidad_contenido "G | ML | opcional"`. Se carga en la ficha del producto; vacío no muestra la línea del precio por unidad.
- **Sección 9, PC-6:** agregar «RF-16 (Epson 80 mm y modelos del diseño)».
- **Historial de decisiones:** una fila con esta decisión.

## Impacto
- Plan: tarea nueva T-PC6-18 (backend: partes del cartel, imagen a ESC/POS y a PDF, cola de impresión, contenido neto) y T-PC5-03 redibujada con el modal nuevo.
- ADR nuevo 0068: carteles como imagen (`GS v 0`), un solo molde en el frontend y letra condensada OFL incluida. Cambia la línea de `CLAUDE.md` «`GS v 0` (imagen) no se implementa», que queda solo para el QR de la factura.
- Migración nueva (columnas opcionales en `producto`), sin tocar las existentes.
- Pruebas: CP nuevo propuesto: «Cartel 80 mm de una oferta por cantidad: la imagen sale por la cola con `GS v 0`, el ahorro y el % coinciden al centavo con la oferta y el % se redondea para abajo». Ninguna prueba usa la impresora real.
- Fuera: escalera por cantidad (la oferta tiene un solo escalón) y «Producto nuevo» (no es una oferta): a `docs/ideas.md`.

## Alternativas
- Carteles de 80 mm solo con las letras de la Epson (`CartelTermica`): sin dependencias de imagen, pero no se parecen al diseño. Descartada por el Dueño.
- Dibujar los carteles en el backend: pide una librería de fuentes en Go y escribir cada modelo dos veces. Descartada (ver ADR 0068).
