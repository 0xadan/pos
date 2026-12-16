# Diseño — T-PC5-07 Mermas y consumo interno

Bocetos en `../pos-rediseno/bocetos/T-PC5-07/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-07/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-07 PANTALLAS="Mermas MermasPorProducto MermasEstimado MermasVacia MermasError MermasBajaHecha MermaBajaBuscar MermaBaja MermaBajaPesable MermaBajaErrorProducto MermaBajaErrorMotivo"`. **Aprobado por el Dueño el 2026-12-16** con las respuestas de abajo.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `Mermas` | Mes en curso, vista «Bajas», 7 bajas | `Control` (T-PC4-05) + `Informe` | 2.3, 3.2, 3.4 |
| `MermasPorProducto` | Mismo mes, vista «Por producto» (`por_producto`) | ídem | 3.4 |
| `MermasEstimado` | `costo_estimado`: insignia en el total y «Estimado» en las filas con `costo_real=false` | ídem + insignia «Costo estimado» de `Ofertas` | 3.8 |
| `MermasVacia` | Período sin bajas | `ControlVacio` | 3.10 |
| `MermasError` | No cargó el listado | `ControlError` | 3.10 |
| `MermasBajaHecha` | Recién dada de baja: fila nueva arriba y destacada, totales al día | `Control` + último ítem del ticket (`Main`) | 3.8 |
| `MermaBajaBuscar` | Formulario, paso 1: buscar el producto | `Movimiento` + resultados de `CajaBusqueda` | 3.5, 3.6 |
| `MermaBaja` | Formulario, producto por unidad | `Movimiento` + elegido con «Cambiar» (`CobroFiado`) | 3.2, 3.5, 3.6 |
| `MermaBajaPesable` | Pesable en gramos, motivo «Otro» escrito | ídem + `Pesable` (campo «Gramos») | 3.5 |
| `MermaBajaErrorProducto` | 409 del contrato sobre el producto | ídem + aviso rojo de una línea | 3.9 |
| `MermaBajaErrorMotivo` | 400 del contrato sobre un campo | ídem + campo inválido | 3.5 |

## Decisiones
1. **Modal «Mermas y consumo»** de 1160×700 (7 columnas no entran en 960), con la estructura de `Control`: segmentado «Bajas | Por producto», chips «Este mes · Mes pasado» + «Otro rango», tres tarjetas («Costo total», «Mermas», «Consumo interno») y tabla. Se abre desde «Caja y cierres», junto a los informes; solo lo ve el Dueño; sin tecla. El menú no se dibujó.
2. **Tabla:** Fecha · Producto · Tipo · Cantidad · Costo · Motivo · Usuario, más nueva primero (como viene). Tipo en texto, sin insignia. Filas de 52: entran 4 y el resto se desplaza.
3. **Costo estimado sin aviso que empuje la tabla:** insignia neutra «Costo estimado» en la tarjeta del total y «Estimado» (13/600) bajo el costo de cada fila estimada. «Por producto» no marca filas (el contrato no trae el dato ahí).
4. **«Dar de baja»** es un modal aparte de 860×640 (primaria «+ Dar de baja» en el pie del listado): producto, segmentado «Merma | Consumo interno» (por defecto Merma), cantidad con teclado numérico y motivo. El botón dice cuánto: «Dar de baja 3 unidades», «Dar de baja 1,250 kg»; apagado hasta tener producto, cantidad y motivo.
5. **Motivo con chips** («Vencido», «Roto», «En mal estado», «Uso del local», «Otro») para cargar parado y sin teclado; el chip manda su texto como `motivo`; «Otro» abre un campo de texto (hasta 120).
6. **Pesables en gramos** (campo «Gramos» con «g», como `Pesable`); la tabla los muestra en kg («0,350 kg»). Por unidad, entero: el teclado no tiene coma.
7. **Lector (RN-15):** el modal tiene campo de código, así que una lectura llena el buscador y elige el producto, también si ya hay uno elegido (lo cambia). En el listado se ignora con sonido de error.
8. **Éxito:** vuelve al listado con la fila nueva destacada (`destacado`) y «✓ Baja registrada» en el pie un momento; no hay aviso que empuje la tabla (mismo criterio que «✓ Descargado» de T-PC4-05).
9. **Errores del contrato, textuales:** los del producto (404, 409) como aviso rojo arriba del formulario; los de cantidad y motivo, bajo su campo. Falla sin mensaje: aviso rojo «No se pudo dar de baja.» (no dibujado). **Cargando** no se dibujó (es local): tarjetas con «—».
10. Combinaciones nuevas: tarjeta «elegido con Cambiar» sin círculo de iniciales (es un producto); marca de éxito en el pie.

## Decisiones del Dueño (2026-12-16)
1. Los cinco motivos rápidos quedan fijos en la pantalla.
2. Después de dar de baja vuelve al listado.
3. Una etiqueta de balanza en el formulario carga el producto y el peso, que queda editable.
4. El buscador deja afuera los de precio libre y los dados de baja (el 409 queda de respaldo).
5. Va la vista «Por producto».
6. El 400 del período no se muestra.
7. El código en los resultados de búsqueda, solo si la búsqueda lo devuelve; si no, solo el nombre.
8. El dato `pesable` en `mermas` y `por_producto` va como corrección de backend (la anota el coordinador); la tabla lo necesita para mostrar «kg».
