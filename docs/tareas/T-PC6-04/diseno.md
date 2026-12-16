# Diseño — T-PC6-04 Stock opcional

Bocetos en `../pos-rediseno/bocetos/T-PC6-04/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-04/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-04 PANTALLAS="…"`. **Para aprobar: la caja (`CajaBusqueda*`, `AyudaStock`) la aprueba solo el Dueño.**

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `CajaBusquedaStockDisponible` · `CajaBusquedaStock` · `CajaBusquedaStockKg` · `CajaBusquedaStockNegativo` · `CajaBusquedaSinStock` | Búsqueda: botón «Stock» sin apretar; stock en unidades; en kg; negativo; el elegido no controla | `CajaBusqueda` | 2.2, 3.8 |
| `AyudaStock` | Ayuda `H` con `Alt+S` habilitada | `Ayuda` | 3.11 |
| `ProductoStock` · `ProductoStockSinControl` · `ProductoStockCategoria` · `ProductoStockNegativo` · `ProductoStockCajero` | Ficha: controla; no controla; lo controla la categoría (pesable); negativo; vista del Cajero | `ProductoFoto` | 2.1, 3.2, 3.5 |
| `AjustarStock` · `AjustarStockListo` · `AjustarStockErrorMotivo` · `AjustarStockErrorIgual` · `AjustarStockCambio` · `AjustarStockKg` | Modal: vacío; listo; falta el motivo; igual al actual; 409 `stock_cambio`; pesable con stock negativo | `MermaBaja*` (teclado numérico) | 2.3, 3.5, 3.6, 3.9 |
| `CategoriasStock` · `CategoriasStockEditar` | Alta y edición de categoría con la casilla | `ProductosCategorias` (t-dis-06) | 3.2, 3.4 |
| `ConfigOpcionesStock` · `ConfigOpcionesStockPin` · `ConfigOpcionesStockGuardado` | Opciones con la casilla marcada; PIN; guardado | `ConfigOpcionesBusqueda`, `ComisionesPin` | §9, 3.7, 3.9 |
| `MapaProductosInmovilizado` · `MapaProductosInmovilizadoSinStock` | Inmovilizado con «Capital parado» (importe, «≈», «—»); sin control de stock | `MapaProductos` (T-PC5-06) | 3.4 |

## Decisiones
1. **Caja:** en el pie de la lista de resultados aparece el botón «Stock» (44 px, `Alt+S` con Alt) solo si el elegido tiene `controla_stock_efectivo`. Al apretarlo queda hundido y el elegido muestra una insignia neutra «Stock 12 unidades» / «Stock 3,250 kg» entre el nombre y el precio; sigue al elegido hasta cerrar la búsqueda. Negativo: la misma insignia neutra con «−». Sin control: la búsqueda queda igual a `CajaBusqueda`.
2. **Con el control global apagado no aparece nada de stock** en ficha, categorías ni mapa (hoy no cambia nada). El producto de precio libre nunca muestra la fila.
3. **Ficha:** una fila antes de «Códigos»: casilla «Controlar stock», a la derecha «Stock 12 unidades» y botón chico «Ajustar stock». La casilla se guarda con «Guardar»; el stock aparece recién guardado. Si controla por la categoría: casilla sin marcar + «Lo controla la categoría.». Sin aviso de éxito tras ajustar: el modal se cierra y la ficha muestra el stock nuevo.
4. **Cajero y Dueño sin verificar:** solo «Stock 12 unidades» (sin casilla ni botón); sin control, nada. En categorías ven la tabla y el alta sin la casilla.
5. **Ajustar:** modal 860×600 «Ajustar stock · <producto>»: recuadro «Stock actual», «Stock nuevo» (campo de 72 con teclado numérico; pesable en gramos como `MermaBajaPesable`), «Motivo» (una línea, tope 200). Principal «Ajustar a 24 unidades», apagada («Ajustar stock») hasta escribir el stock. Solo de 0 para arriba (el teclado no tiene «−»).
6. **Errores del ajuste:** los del stock y el motivo, bajo su campo; el resto (`stock_cambio`, `padre_inactivo`, `stock_no_controlado`, `solicitud_repetida`, `no_existe`, 403), aviso rojo arriba del cuerpo. En `stock_cambio` la pantalla vuelve a leer el producto, muestra el stock actual nuevo y espera que el Dueño apriete otra vez (clave de solicitud nueva).
7. **Categorías:** columna «Stock» (Sí/No) y casilla «Controlar stock» en el pie; los botones bajan a esa segunda línea (la primera queda Rubro · Nombre · Margen).
8. **Configuración:** «Control de stock» pasa de «Solo lectura» a una casilla de «Se pueden cambiar» (mismo patrón aprobado, no un interruptor nuevo); «Guardar · PIN», PIN con «Guardar los cambios» y aviso «Guardado.».
9. **Mapa:** columna «Capital parado» solo en Inmovilizado y solo si alguna fila trae importe; «≈» delante si `capital_estimado`; «—» si es `null`. Sin total (el contrato no lo da).
10. **Ayuda:** la fila pasa a «Stock» habilitada. El resto del artboard es el del lienzo (la fila «Cambiar usuario · PC-4» está vieja).

## Textos
- Del contrato, tal cual: «Escribí el motivo del ajuste.», «El stock nuevo es igual al actual.», «El stock cambió mientras lo editabas. Revisalo y probá de nuevo.». De la entrada: «Controlar stock», «Ajustar stock», «Control de stock», «Capital parado». Del lienzo: lo demás de cada base («Guardado.», «≈ Estimada»…).
- Míos: «Stock», «Stock 12 unidades», «Stock actual», «Stock nuevo», «Stock nuevo en gramos», «Motivo», «Ajustar a 24 unidades», «Lo controla la categoría.», «Guardar los cambios», «Sí»/«No».

## Preguntas
1. Con el control apagado, ¿se esconde todo lo de stock (decisión 2) o las casillas se ven igual para ir marcando? Sugerencia: esconder.
2. Caja: ¿el stock se ve al apretar «Stock»/`Alt+S` (como dice el maestro) o siempre en el elegido? Sugerencia: al apretar.
3. Stock negativo: ¿insignia neutra o ámbar? Sugerencia: neutra (la entrada pide «sin alarma»).
4. ¿El consultor de precios (`V`) también muestra el stock? El contrato trae el dato; el maestro solo lo pide en la búsqueda. Sugerencia: no.
5. Leyenda del mapa: hoy dice «≈ Estimada» (por la neta); el capital es «estimado». Sugerencia: dejarla.
6. ¿Ajustar a un stock negativo desde la pantalla? El contrato lo admite. Sugerencia: no.
