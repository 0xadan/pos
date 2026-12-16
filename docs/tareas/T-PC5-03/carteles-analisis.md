# Carteles de ofertas: análisis y recomendación (2026-12-16)

Pedido del Dueño: que estén todos los carteles del lienzo (Epson 80 mm vertical y horizontal, tiras, A4 y sus divisiones), implementados bien, pudiendo cambiar la interfaz de Ofertas.

## Qué hay en el lienzo
| Medio | Modelos dibujados |
| :--- | :--- |
| Epson 80 mm vertical (`Cartel80Vertical`, `Cartel80Vertical2`) | Precio gigante, Estrella, Antes y ahora, Escalera por cantidad, Cinta en la esquina, Oferta de la semana, Lista de ofertas, Producto nuevo |
| Epson 80 mm horizontal, 72 mm (`Cartel80Horizontal2`, `Etq80Horizontal`, `Etq80Lote`) | Precio gigante, Estrella, Antes y ahora, Escalera, Cinta, Oferta de la semana; etiquetas de góndola (RF-15) |
| Tira de estante 150×72 mm (`Cartel80Tira`, `Cartel80Horizontal2`) | Verdulería del día, 2x1 con círculo, Combo |
| A4 (`CartelA4V`, `CartelA4H`, `CartelA4x2`, `CartelA4x4`, `CartelTipos`, `FiambreA4`, `FiambreA4x2`) | Molde por tipo (precio, %, 2x1, 2ª al 50 %, pesable, solo hoy) y combos de fiambrería |
| Solo texto (`CartelTermica`, `EtiquetaGondola`) | Alternativa si no se imprime como imagen |

## El problema técnico
Los modelos de 80 mm tienen bloques negros, estrellas, letra gigante y condensada: con las letras de la Epson no salen. Hay que imprimirlos **como imagen** (`GS v 0`, que la TM-T20II soporta). Hoy `CLAUDE.md` dice «`GS v 0` no se implementa» (lo decidió ADR 0043 solo para el QR de la factura): hace falta un ADR nuevo.

## Recomendación: un solo molde, dos salidas
1. **El backend calcula las partes del cartel** (`GET /api/ofertas/{id}/cartel`, JSON): banda, producto, presentación, antes, precio, ahorro, %, condición («Llevás 2 y pagás $1.800», «Cada una sale $900»), precio por kilo o litro y por 100 g, días de vigencia y texto de vigencia. Así toda la cuenta de plata sigue en Go con `shared/dinero` (el % se redondea para abajo: nunca promete de más) y el celular (AND-1) recibe lo mismo.
2. **La pantalla dibuja el modelo** (componentes Svelte en SVG, copiados del lienzo). La vista previa es exactamente lo que sale.
3. **Para imprimir, la pantalla convierte la vista a imagen en blanco y negro**: 576 puntos de ancho para la Epson (72 mm a 8 puntos/mm) y 300 dpi para A4.
4. **El backend recibe la imagen** (`POST /api/carteles/imprimir` y `POST /api/carteles/pdf`), la valida (ancho exacto, tamaño máximo) y:
   - Epson: la pasa a `GS v 0` por franjas y la manda por la cola de etiquetas (`Alt+E`, reintento, sin ventana corta, nunca dentro de una venta);
   - A4: la envuelve en un PDF con el escritor propio de ADR 0061 (imagen con `FlateDecode` de `compress/zlib`, sin dependencias) para «Guardar PDF» o abrirlo con el visor de Mint e imprimir.
5. **Letra**: una condensada libre (licencia OFL) incluida en el frontend, sin internet, para que salga igual en la PC y en el celular. Es un archivo nuevo: pide aprobación.
6. **Código de barras** del producto en los modelos que lo llevan: se dibuja en la imagen (EAN-13 es una tabla chica, sin librería).

Por qué así y no todo en el backend: dibujar letra condensada, estrellas y bloques en Go necesita una librería de fuentes (`golang.org/x/image`) y escribir cada modelo dos veces (vista previa y salida). Con este camino el modelo se escribe una vez, la plata se calcula una vez y no entra ninguna dependencia en Go.

Riesgos: el papel térmico se borra con sol y calor (ofertas cortas, la guía ya lo dice); los bloques negros gastan papel y tardan un poco más; la primera impresión real la tiene que probar el Dueño en la TM-T20II ([Persona]).

## Qué datos faltan
| Dato | Lo usan | Hoy | Recomendación |
| :--- | :--- | :--- | :--- |
| Contenido neto del producto («1 kg», «1,5 L») | Precio por kilo o litro (Res. 4/2025), «Paquete de 1 kg» | No existe | Propuesta al maestro: campo opcional en el producto; sin él, el cartel no muestra esa línea |
| Precio normal, tipo, cantidad, pesable | Antes, ahorro, banda, condición, por 100 g | Está en la oferta | Solo exponerlo en el JSON |
| Varias escalas por cantidad («Llevando 1/2/3 o más») | Escalera | La oferta tiene una sola cantidad | No se ofrece el modelo; a ideas |
| Producto sin oferta | Producto nuevo | No es una oferta | Va con las etiquetas de góndola (RF-15), no acá; a ideas |
| Varias ofertas juntas | Lista de ofertas | Hay datos | Se puede: «Imprimir lista» desde la lista de Ofertas |

## Cambios en la interfaz de Ofertas
1. **Modal «Cartel»** en tres pasos en una sola pantalla: **dónde va** (Góndola: Epson horizontal; Mostrador o heladera: Epson vertical; Estante: tira; Vidriera: A4, de a 2 o de a 4) → **modelo** (galería con miniaturas ya armadas con los datos de la oferta; solo los que le sirven a ese tipo de oferta) → **Destacar** y **Copias**. Pie: «Guardar PDF» (solo A4) e «Imprimir».
2. **Recuerda la última elección** por tipo de oferta: la segunda vez es abrir e «Imprimir».
3. **Al guardar una oferta vigente**, el aviso «Oferta guardada.» trae «Imprimir cartel».
4. **Lista de Ofertas**: elegir varias y «Imprimir carteles» (en lote, por la cola) y «Lista de ofertas» (un ticket largo con todas las vigentes).
5. **Para más adelante (ideas)**: marcar qué ofertas tienen cartel colgado y avisar al terminar la oferta «Sacá el cartel de …»; precio por kilo de la cuenta del producto también en la etiqueta de góndola.

## Cómo seguir
1. Propuesta al maestro (una sola): RF-16 pasa a «Carteles de ofertas en A4/PDF y en la Epson 80 mm (vertical, horizontal y tira), con modelos del lienzo»; campo opcional «contenido neto» en el producto.
2. ADR nuevo: carteles como imagen (`GS v 0`) y PDF con imagen; un solo molde en el frontend; letra OFL incluida.
3. Una tarea nueva de backend (partes del cartel, imagen → ESC/POS, imagen → PDF, cola) que reemplaza la corrección anotada en FRONTEND-PENDIENTE, y el boceto de T-PC5-03 redibujado con el modal de arriba.
4. Etiquetas de góndola (RF-15, ya hechas en texto) con el mismo camino: tarea aparte, si el Dueño quiere el estilo de `Etq80Horizontal`.
