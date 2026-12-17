# Comparación lado a lado (F4) — T-PC4-04 Resumen diario y avisos de salud

Referencia: `../pos-rediseno/almacen/render/<Nombre>.png` (fuente `almacen/project/<Nombre>.dc.html`). App: capturas de la iteración 1 (`salud-capturas/<Nombre>.png`), 1366×768 y las dos `…1920` a 1920×1080. Se miraron los 13 pares enteros y ampliados (banda, botón «Ver los N», ✕, filas, tildes, pies), con muestreo de colores y medición de bordes píxel a píxel. No se miró el código.

**Veredicto: CAMBIOS REQUERIDOS** (5 correcciones menores y 1 punto a decidir).

## Tabla por artboard

| Artboard | Resultado | Detalle |
| :--- | :--- | :--- |
| `CajaAvisoAdvertencia` | **Diferencias** | Banda idéntica: y 154–207, x 16–785, fondo `#FCEFD9`, borde `#E8A33D`, círculo `#B26A00` con «!», texto `#7A4200`. Texto e ícono a ±1 px. Corrección 2 (✕). |
| `CajaAvisoAdvertencia1920` | **Diferencias** | Banda 192–258, mismos colores. Corrección 2 (✕). |
| `CajaAvisoGrave` | **Diferencias** | Fondo `#FBE7E5`, borde `#E3A39E`, círculo `#A4231C` con «✕», texto `#7E1A15`: iguales. Corrección 2 (✕). |
| `CajaAvisosVarios` | **Diferencias** | «Ver los 2» de 44 de alto (aceptado). Correcciones 1 (posición y ancho) y 2. |
| `CajaAvisosVarios1920` | **Diferencias** | Corrección 1: «Ver los 2» mide 55 de alto, tiene que medir 49. Corrección 2. |
| `AvisosLista` | Coincide | Marco 640×460 (363–1002, 154–613), filas 248–301 y 312–365, colores, íconos y textos iguales (±1 px). |
| `AvisosListaZ` | Coincide | Tres filas (248–301, 312–365, 376–429), abre encima del cierre. |
| `CierreZAvisos` | **Diferencias** | Línea de avisos idéntica (148–197, «Ver los 3» x 1051–1139, y 151–194). Punto 6: renglón «Abrió…» y tarjetas más bajas. Campo de la frase: deliberada 2. |
| `CierreZCerrado` | **Diferencias** | Marco 760×520, panel 217–534, círculo 64 `#0E6B4F`, título, pie y botones iguales. Corrección 3: tilde. |
| `CierresEnviarResumen` | **Diferencias** | Título «Cierres», filas, insignias y botones en su lugar (±2 px). Corrección 5: marco de la fila elegida. |
| `Resumen` | **Diferencias** | Marco 640×600, recuadro 177–574 `#F3EEE3`, «Copiar» 664–756, «Abrir WhatsApp» `#123F33` de 60: iguales. Corrección 4: números del texto. |
| `ResumenCopiado` | **Diferencias** | Fondo `#E3F2EA`, borde `#8CC8AE`, texto `#0A5640`: iguales. Correcciones 3 (tilde) y 4. |
| `ResumenError` | Coincide | Círculo rojo con ✕ de 14×14, título, «Reintentar» (627–739) y los dos botones del pie apagados (`#EDE6D8`): iguales a ±1 px. |

## Diferencias a corregir

1. **Botón «Ver los N» de la banda de la caja** (`CajaAvisosVarios`, `…1920`).
   - A 1920×1080 mide 55 de alto (y 198–252) y 111 de ancho (x 989–1099); en el dibujo, 49 de alto (y 201–249) y 108 de ancho (x 1001–1108). El dibujo usa `height: 2.75em` sobre letra `0.875em`: tiene que ser «el mayor entre 44 px y 2,75em del propio botón» (44 a 1366, 49 a 1920). Hoy parece tomar el `em` de la banda y no el suyo. Es la misma regla que se pidió para «Hecha» / «Ver las N» en T-PC4-08.
   - A 1366 queda 7 a 9 px corrido a la izquierda y 2 px más ancho: x 621–709 (89) contra 630–716 (87). El relleno lateral del dibujo es `0 0.9em` (unos 13 px; en la app, unos 15) y la separación con la ✕ es `0.75em` (12 px).
   - Probable: el componente de la banda de avisos de salud en `frontend/src/components/caja/`.
2. **✕ de cerrar la banda** (los cinco `Caja…`). Más grande y corrida a la izquierda: a 1366 mide 8×8 con centro en x 749,5 (dibujo 7×8, centro 752); a 1920, 11×10 con centro en x 1149 (dibujo 9×9, centro 1153). En el dibujo es el carácter «✕» a `1.1em`, en un botón de `2.75em` de lado, con `0.5em` de margen derecho de la banda. Revisar el ancho del área de la ✕ (que siga «el mayor entre 44 px y 2,75em») y el tamaño del glifo. Probable: el mismo componente de la banda.
3. **Tildes «✓» más chicos.**
   - `CierreZCerrado`: el tilde del círculo mide 16×15 (x 675–690); en el dibujo, 21×17 (x 673–693): «✓» a 30 px, peso 900.
   - `ResumenCopiado`: el tilde mide 8 de ancho (dibujo 10–11), y por eso el botón «✓ Copiado» queda de 121 (x 636–756) contra 126 (x 632–757).
   - Mismo problema que la insignia de las notas hechas en T-PC4-08: conviene la misma solución en los tres lugares. Probable: el paso «cerrado» del modal de cierre y el modal «Enviar resumen» en `frontend/src/components/`.
4. **Texto del resumen sin números de ancho fijo** (`Resumen`, `ResumenCopiado`). El primer renglón («Resumen del cierre Z del 12/12/2026 21:05») mide 324 px en la app y 333 en el dibujo; los renglones sin números coinciden (133 contra 134). El dibujo lleva la clase `num` (`font-variant-numeric: tabular-nums`) en el recuadro; en la app los números salen proporcionales. Probable: el recuadro del texto en el modal «Enviar resumen».
5. **Marco de la fila elegida en «Cierres»** (`CierresEnviarResumen`). En la app el marco azul ocupa y 260–341 (82) y sobresale 1 px a cada lado (x 316); en el dibujo, y 261–340 (80, x 317): borde de 2 px **hacia adentro** (`box-sizing: border-box`, alto 80), sin mover el contenido. Las otras filas (350–427, 438–515) coinciden. Probable: la fila de la lista de cierres (el modal que antes se llamaba «Reimprimir cierre»).
6. **Previa del Z: renglón «Abrió 17/12/2026, 11:54 · Hasta … · Dueño»** (`CierreZAvisos`). No está en el dibujo (termina en «Cerrar el turno no se puede deshacer.»). Para hacerle lugar, la app achica el resto: tarjetas de 235 de alto (214–448) contra 260 (214–473), renglones cada 30,5 px contra 32, títulos 2 px más arriba, y «Declarado» / «Diferencia» de 79 (464–542) contra 83 (489–571). **A decidir:** sacar el renglón (y volver a las medidas del dibujo) o dejarlo como diferencia deliberada, si viene de una decisión anterior del Cierre Z. La recomendación por defecto es «como el diseño».

## Diferencias deliberadas para el Dueño (no son fallas)

1. Botón «Ver los N» de 44 px de alto a 1366 (mínimo táctil) contra 39 del dibujo.
2. Campo «Frase del dueño para crear el backup» en el pie de la previa del Z: el dibujo no lo tiene; lo saca T-PC6-14 (fuera de esta tarea).
3. Datos de la caja: sin «2 sin facturar» en la cabecera, «Dueño pide PIN» en vez de «Ana Cajero», ticket vacío ($0, Cobrar y Factura apagados), 6 productos en vez de 9, sin «Pagos que no pasaron por la caja», y la tarjeta «Oferta» sale celeste (crema en el dibujo): es el producto de prueba, no esta tarea.
4. Datos de los cierres: «Cierre Z Nº 24» en vez de 214, importes de la previa, y la tercera fila dice «11/12/2026, 20:58» (dibujo «10/12/2026»).
5. Letra: el dibujo se renderiza con «Adwaita Sans» antes que Inter; los textos difieren 1 a 2 % de ancho (aviso de la banda 249 contra 252; título de la fila de cierres 326 contra 319) y ±1 px de alto. No es un cambio de tamaño ni de peso.
6. Fondo de los modales: en el dibujo es un gris liso; en la app se ve debajo del velo la caja, el cierre (en «Avisos» y «Enviar resumen») o la pantalla desde la que se abrió «Cierres».
7. Con un modal abierto la cabecera de la caja no muestra «ESCANEO» (modo Modal): comportamiento de la caja, no de esta tarea.

## Ronda 1 (correcciones)
- 1 y 2: «Ver los N» = `max(44px, 2.75em)` (108×49 en 1001–1108 a 1920; 630–716 a 1366) y ✕ 8×8 en 751,5 (1366) y 10×10 en 1153,5 (1920): iguales al dibujo.
- 3: **deliberada**. El «✓» del dibujo sale de Adwaita Sans, que es de la PC de desarrollo y no está en la del local; ADR 0076 fija Inter. Se probó una letra para el tilde y se sacó.
- 4: el recuadro ya lleva `tabular-nums`; los 9 px que quedan son el ancho de los dígitos de la letra del dibujo. Deliberada.
- 5: fila elegida 80 de alto (261–340), borde de 2 px hacia adentro: igual.
- 6: deliberada (renglón «Abrió…», anterior a esta tarea).
