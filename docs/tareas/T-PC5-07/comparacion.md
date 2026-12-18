# Comparación lado a lado — T-PC5-07 Mermas y consumo

> Actualización F4: las correcciones del comparador están hechas (ver ESTADO.md «Diferencias con el lienzo»); el veredicto de abajo es el de la primera pasada.

## disenador — T-PC5-07
Veredicto: CAMBIOS REQUERIDOS

Referencia: `../pos-rediseno/almacen/render/<Nombre>.png` (render del 2026-12-16, mismo `.dc.html` de `almacen/project/`). App: `cap/<Nombre>.png` de la iteración 9, 1366×768. Medidas tomadas por píxel sobre los PNG. Los datos de ejemplo (productos, fechas, importes) difieren en todos los pares y no se cuentan como diferencia. Diferencias de 1 a 3 px en el ancho de los textos (letra del render vs. Inter de la app) tampoco.

| Estado | Diferencia | Gravedad |
| :--- | :--- | :--- |
| MermaBaja, MermaBajaPesable, MermaBajaBuscar, MermaBajaErrorProducto, MermaBajaErrorMotivo | **Teclado numérico aplastado.** Dibujo: la grilla de 3×4 ocupa todo el alto de la columna (y 158 a 595), teclas de 82×102 (82×87 con el aviso rojo). App: teclas de 82×42 pegadas arriba (y 158 a 357) y 250 px vacíos debajo. Además quedan por debajo del mínimo táctil (44/56 px, CONTEXTO §4). Propuesta: `grid-auto-rows: 1fr` con la grilla estirada al alto de la columna. | IMPORTANTE |
| MermaBajaBuscar (y todo estado con el botón apagado) | **Botón «Dar de baja» apagado.** Dibujo: fondo `#EDE6D8` (superficie-2) y texto `#656B61` (tinta-3). App: fondo verde lavado `#6E887E` (marca con opacidad) y texto blanco: parece activo. | IMPORTANTE |
| Mermas, MermasPorProducto, MermasEstimado, MermasBajaHecha | **Alto de fila.** Dibujo: 61 px por fila (52 + 8 de relleno abajo + borde); texto centrado a 26 px del borde superior y barra a 52 px: entran 4 filas. App: 53 px por fila; texto a 22 px y barra a 44 px (el renglón queda pegado a la barra), entran 4 filas y media y la quinta se ve cortada. | IMPORTANTE |
| MermasEstimado | Consecuencia de lo anterior: en la fila con «Estimado» el importe queda a 3 px del borde superior de la fila (dibujo: 12 px de aire). | MENOR |
| Mermas, MermasPorProducto, MermasEstimado, MermasBajaHecha | Color de la barra de costo: dibujo `#0F7F5C`; app `#0E6B4F` (`exito`). Alto (5 px) y pista (`#F3EEE3`) iguales. | MENOR |
| Mermas, MermasPorProducto, MermasEstimado, MermasBajaHecha | Ancho de la barra redondeado de a 5 % (ya anotado como provisoria en `ESTADO.md`). | MENOR (deliberada) |
| Mermas y demás del listado | Encabezados de la tabla con algo más de espaciado entre letras que el dibujo (0,04em): «USUARIO» mide 66 px contra 63. | MENOR |
| MermaBaja, MermaBajaPesable, MermaBajaErrorProducto, MermaBajaErrorMotivo | **Campo de cantidad / gramos.** Dibujo: 72 px de alto y borde de 1 px `#CFC4AE` sin foco. App: 76 px de alto y borde de 2 px. Todo lo de abajo («Motivo», píldoras, campo de «Otro» y su error) queda 4 px más abajo que en el dibujo. | MENOR |
| MermaBaja y demás del formulario | Tecla de borrar: dibujo con el ícono en contorno (26×18); app con el ícono relleno (22×17). | MENOR |
| MermaBajaErrorProducto | Aviso rojo: dibujo con relleno lateral de 16 px y texto de 16 px/700 (246 px de ancho); app con relleno de 12 px (círculo y texto 4 px más a la izquierda) y texto más chico (231 px de ancho, unos 15 px). Colores, alto (52) y borde iguales. | MENOR |
| MermaBajaErrorMotivo | El par no está en el mismo estado. Dibujo: «Consumo interno», 1 unidad, «Otro» vacío con marcador «Escribí el motivo» y error «✕ Escribí el motivo.». App: «Merma», 3 unidades, motivo de más de 120 caracteres y error «✕ El motivo puede tener hasta 120 caracteres.». Si el vacío no puede llegar al servidor (botón apagado sin motivo), anotarlo como diferencia deliberada. | MENOR (para el Dueño) |
| MermaBajaErrorMotivo | Texto del error bajo el campo: dibujo `#A4231C` (error); app `#7E1A15` (`error-texto`). Borde del campo igual (`#A4231C`, 2 px). | MENOR |
| MermaBajaPesable | Campo de «Otro» con foco: dibujo con borde azul y halo de 4 px `#C9D8F2`; app con borde azul sin halo (o la captura no tiene el foco ahí). El texto arranca 2 px más a la izquierda (relleno 12 contra 14). | MENOR |
| MermasBajaHecha | Insignia «✓ Baja registrada»: en la app el tilde queda pegado al texto (sin el espacio del dibujo) y la insignia mide 4 px menos de ancho. Colores iguales. | MENOR |
| MermaBajaBuscar | Código en los resultados: en la app ocupa 115 px contra 108 del dibujo para 13 dígitos (más espaciado o un punto más de letra). Texto del buscador 2 px más a la izquierda. | MENOR |
| MermaBajaBuscar | Bajo el desplegable se ve el rótulo «MOTIVO» y el borde del campo de cantidad; en el dibujo no. Depende de la cantidad de resultados (3 contra 4) y de los 4 px del campo: no es un defecto propio. | MENOR (dato) |
| Los 5 del formulario | Detrás de «Dar de baja» se ve el listado atenuado (modal sobre modal); el dibujo muestra el formulario solo sobre el fondo. Es el comportamiento aprobado (vuelve al listado). | MENOR (deliberada) |

Verificado sin hallazgos: marco de los dos modales (1160×700 y 860×640, radio, cabecera de 72, pie de 88, botón de cerrar); segmentados «Bajas | Por producto» y «Merma | Consumo interno»; píldoras de período y «Otro rango»; tres tarjetas de totales y su «—» en error; insignia «Costo estimado»; columnas y alineación de las dos tablas; «Estimado» (13/600, `#50564D`); fila destacada `#FFF1C2`; estado vacío; estado de error con «Reintentar»; tarjeta del producto elegido con «Cambiar»; píldoras de motivo y la elegida; botón primario con la cantidad («Dar de baja 3 unidades», «Dar de baja 1,250 kg»); desplegable de resultados (alto de fila, primero resaltado, código solo si viene).
