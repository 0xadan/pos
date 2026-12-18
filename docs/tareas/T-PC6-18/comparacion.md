# Comparación lado a lado — T-PC6-18 (pantalla)

Rol diseñador, trabajo C, 2026-12-18. **Veredicto: CAMBIOS REQUERIDOS** (9 a corregir, 3 para el Dueño).

- **Referencia:** los dibujos del mismo nombre ya en Almacén, `../pos-rediseno/almacen/render/` (la skill los pone por encima del boceto Mostrador de `bocetos/T-PC6-18/render/`; solo cambian los colores, salvo `EtiquetasCartelesEtiquetas`, ver D1).
- **App:** 1366×768, backend e2e. Cola: `make test-e2e SPEC="e2e/carteles-cola.spec.ts"` con `CAPTURAS_DIR` (9 pruebas en verde). Ficha: guion de Playwright temporal, fuera del repositorio, con el mismo backend y el candado e2e (la spec de la ficha no saca capturas).
- **Pares:** `../pos-rediseno/T-PC6-18/dibujo/` y `…/app/`. Medidas en píxeles, tomadas sobre los PNG.
- Sin comparar: 1920×1080, cargando y la ficha del Cajero (no tienen dibujo); los `Cartel*` del modal «Cartel» (el plan no los toca).

## A corregir

| # | Estado | Diferencia (dibujo → app) |
| :--- | :--- | :--- |
| C1 | Los 8 de la pestaña Carteles | El dibujo no tiene pie: el panel de la lista llega hasta y=673. La app deja una franja crema vacía de 89 px con su línea arriba (y=605–694) y el panel termina en y=585. Decisión 2 de `diseno.md`: «sin casillas ni pie». |
| C2 | Desactualizado, NoImprimible | Rojo del mensaje de la fila: (164,35,28) → (126,26,21), más oscuro. En la ficha el mismo tipo de mensaje sale con el rojo correcto. |
| C3 | Impresos, Descartados | Alto de fila: 76 → 60. Las filas sin botones quedan más apretadas que las del dibujo (título y=328 → 321). |
| C4 | Impresos | Insignia «✓ Impreso»: 90×25 con ícono de tilde y separación → 84×20 con el tilde como letra, chico y pegado al texto. «Descartado»: 99×25 → 96×24. |
| C5 | SinImpresora | Aviso ámbar: 52 de alto → 68; texto más grande (15 → ~17 px); la ✕ fina en x≈1042 → gruesa en x≈1030. La lista arranca en y=381 en vez de 365. |
| C6 | Error | «Reintentar» del aviso: 101×44 a 4 px del borde → 97×38 a 12 px (queda bajo el mínimo táctil de 44). Ícono ✕: 28 → 22 de diámetro. Texto 15 → ~17 px. |
| C7 | Carteles, SinImpresora, Desactualizado, NoImprimible | Botones de la fila: «Reintentar» 119 de ancho → 123, «Descartar» 115 → 119, separación 12 → 8. La fila con línea ámbar o roja mide 79 → 77 (las dos líneas chicas van 2 px más juntas). |
| C8 | Vacia | Ícono del tilde 24 → 20 y texto ~18 → ~17 px. (Su centrado vertical se arregla con C1.) |
| C9 | ProductoContenidoNeto, Ml, Vacio | «Para el precio por kilo del cartel.» queda 23 px debajo del campo; en el dibujo, 16 (igual que el mensaje de error). En la app la ayuda y el error no comparten lugar: al aparecer el error, «Calcular con el margen…» sube 7 px; en el dibujo se mueve 1. |

## Para el Dueño (ni corregidas ni aprobadas)

| # | Estado | Diferencia | Recomendación |
| :--- | :--- | :--- | :--- |
| D1 | EtiquetasCartelesEtiquetas | El dibujo de Almacén es otro modal: 860×650, con fila «Modelo» + botón «Modelos», insignias «Precio nuevo / Producto nuevo» y sin el texto «Productos con precio nuevo…». La app sigue el boceto aprobado (820×620, con ese texto) y no tiene modelos de etiqueta. Además la app trae el campo «Sumar: escaneá el código», que parte el texto en dos renglones y no está en ninguno de los dos dibujos (existía antes de la tarea). | Dejar como está: los modelos de etiqueta son de otra tarea y la decisión 1 de `diseno.md` fija 620 de alto. Falta decidir si el campo «Sumar» se dibuja o sale del modal. |
| D2 | EtiquetasCartelesEtiquetas | El e2e no tiene etiquetas pendientes: se compararon marco, título y pestañas, no las filas ni el pie con datos. «Etiquetas» sale sin « · N» cuando no hay ninguna (igual que «Carteles» en el dibujo `Vacia`). | Aceptar; las filas son las de siempre. |
| D3 | ProductoContenidoNeto* | El resto de la ficha no es el del dibujo y es previo a esta tarea: códigos arriba con «+ Agregar código», campo «Rubro», «Precio de venta» en vez de «Precio», Costo y Precio alineados a la izquierda (el contenido neto va a la derecha, como en el dibujo), «Imprimir etiqueta» en vez de «Agregar etiqueta a la cola», «Dar de baja» abajo, un solo botón «Calcular con el margen de la categoría». | Fuera del alcance; va con el rediseño de la ficha. |

## Deliberadas (no se tocan)

| Estado | Diferencia | Motivo |
| :--- | :--- | :--- |
| Todos los de `Alt+E` | Detrás del modal se ve la caja; el dibujo trae fondo liso. | El modal se abre sobre la caja. |
| Todos | Descripciones, cantidades y horas («Carteles · 2», «hoy 00:13», dos filas en vez de tres, categoría «General», sin historial de precios). | Datos de la prueba, no diseño. |
| Error | La captura tiene elegido «Impresos»; el dibujo, «Pendientes». | Así llega la spec al error; el aviso es el mismo. |
| Impresos, Descartados | La spec llega con 3 y 2 filas después de reintentar y descartar. | Datos de la prueba. |

## Sin diferencias

Marco (820×620, y=74), cabecera, título, ✕ de cerrar, segmentado, chips de estado y su elegido en azul, borde y radio del panel, textos de todos los estados, colores del aviso ámbar y del rojo, línea ámbar «! Puede haber salido…» (color (122,66,0)), fila que queda solo con «Descartar», botones de 56 de alto. Ficha: campo de 128 + desplegable de 92 en la tercera columna, rótulo «Contenido neto (opcional)», «g»/«ml», foco azul en `Vacio`, borde y mensaje rojos en `Error` («✕ El contenido neto no es válido.», 14 px, seminegrita).

## Ronda de corrección (2026-12-18)
Corregidos: 1 (sin pie en «Carteles»: el pie de «Etiquetas» ya no se dibuja), 2 (rojo del mensaje de la fila = `text-error`), 3 (filas de Impresos y Descartados de 76), 4 (insignias «✓ Impreso» con tilde separada y «Descartado»), 5 y 6 (texto de los avisos a 15 px y «Reintentar» del aviso de error de 44 de alto), 7 (separación de 12 entre botones). Sin corregir, por menores: 8 (ícono del vacío) y 9 (la ayuda de «Contenido neto» queda a 23 px del campo: `CampoGestion` es común a otras pantallas y no se toca). D1 a D3 siguen para el Dueño.
