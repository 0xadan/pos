# Diseño — T-PC5-11 Sinónimos de búsqueda

Bocetos en `../pos-rediseno/bocetos/T-PC5-11/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC5-11/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py` (`python3 -I gen.py`). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC5-11 PANTALLAS="…"`. **Aprobado por el Dueño el 2026-12-16** con las respuestas de abajo, ya aplicadas.

| Artboard | Estado |
| :--- | :--- |
| `Sinonimos` | Lista con palabra, sentido (↔ / →), equivalente o categoría, estado y botón |
| `SinonimosVacia` | Sin sinónimos |
| `SinonimosAltaPalabra` · `SinonimosAltaUnSentido` | Alta «cloro» ↔ «lavandina» (foco) · «birra» → «cerveza» |
| `SinonimosAltaCategoria` | Alta «fiambre» → Fiambrería |
| `SinonimosErrorRepetido` · `SinonimosErrorDosPalabras` | 409 `sinonimo_repetido` · 400 `datos_invalidos` |
| `SinonimosErrorCategoriaBaja` · `SinonimosErrorNoExiste` | 409 `padre_inactivo` · 404 `no_existe` |
| `SinonimosInactivo` | Dos filas desactivadas («Inactivo» + «Activar») |
| `SinonimosError` | No cargó la lista |
| `SinonimosApagada` | Con `busqueda.tolerante` apagada (aviso ámbar) |
| `ConfigOpcionesBusqueda` · `…Reinicio` · `…Error` | Opciones con `busqueda`: normal · guardado · días fuera de 1–365 |

Base: `ProductosCategorias` de T-DIS-06 (subpágina de Productos con tabla y alta en pie `suave`), `Ofertas`/`OfertasVacia`/`OfertasError` (navegación, vacío, error de carga), `ConfigOpcionesPlazo` (copia + dos opciones) y `ConfigOpciones` de T-DIS-06 (aviso de reinicio). Guía: 2.1, 3.1 (chico, secundario), 3.2 (segmentado, casilla), 3.4, 3.5 (campo, foco, inválido), 3.8, 3.9, 3.10, §7 «Desplegable» y «Subpágina de gestión».

## Decisiones
1. **Va en Productos**, como subpágina «Productos › Sinónimos de búsqueda»: el maestro (sección de pantallas) la lista en Productos, y usa las categorías que se cargan ahí. Se entra por «Más» de la cabecera de Productos, al lado de «Categorías y rubros».
2. Sin interruptor (el lienzo no tiene): insignia «✓ Activo» / «Inactivo» + botón chico «Desactivar» / «Activar». La fila inactiva va en `tinta-2`.
3. El sentido es una columna angosta entre las dos palabras (↔ / →, con nombre accesible). La categoría lleva la insignia neutra «Categoría».
4. Alta en el pie de la tabla, con las columnas alineadas a la lista: segmentado «Otra palabra | Una categoría» (cambia los campos), casilla «En los dos sentidos» marcada por defecto y el símbolo del medio cambia con la casilla. Categoría: desplegable, siempre →.
5. Errores debajo de los campos (14/600 rojo); el campo culpable con borde rojo. Textos nuevos aprobados (corrección de backend pendiente).
6. Sin filtro ni buscador (lista corta), sin PIN (el contrato no lo pide), sin «cargando» (es local; como `Control`).
7. Opciones: campo «Búsqueda: más vendidos (días)» en la celda libre junto al plazo del fiado y casilla «Búsqueda tolerante». Al guardar, el aviso que ya existe: «Se aplica al reiniciar el programa.».
8. Navegación: Sinónimos como `Ofertas`; Opciones queda como `ConfigOpcionesPlazo` (sin tocar).
9. Combinación nueva: segmentado dentro del pie de alta (la guía lo trae en modales).

## Decisiones del Dueño (2026-12-16)
1. Mensajes nuevos (el backend se corrige): «Va una sola palabra.», «Esa categoría está dada de baja.», «Esa categoría ya no existe.». «Ese sinónimo ya está cargado.» queda.
2. Va el aviso de `SinonimosApagada`.
3. La casilla es «Búsqueda tolerante».
4. Las palabras se muestran como se guardan («maiz»).
5. Rótulos aprobados: «Otra palabra | Una categoría», «En los dos sentidos», «Agregar sinónimo», «Equivale a», «Todavía no hay sinónimos.» y «Tiene que estar entre 1 y 365 días.».
