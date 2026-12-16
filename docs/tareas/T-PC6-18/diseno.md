# Diseño — T-PC6-18 Carteles: lo que T-PC5-03 no dibujó

18 bocetos en `../pos-rediseno/bocetos/T-PC6-18/project/<Nombre>.dc.html`; PNG en `…/render/` (1366×768). Generador: `gen/gen.py` (ejecuta los de T-PC5-03 y T-PC5-04 sin que guarden nada y reusa sus piezas). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-18 PANTALLAS="…"`. **Aprobado por el Dueño (2026-12-16) con los ajustes de abajo, ya aplicados.** El modal «Cartel», sus modelos, el lote y la «Lista de ofertas» son los de T-PC5-03, sin cambios.

| Artboard | Estado |
| :--- | :--- |
| `EtiquetasCartelesEtiquetas` | `Alt+E` del Dueño, pestaña Etiquetas (contenido del lienzo sin tocar) |
| `EtiquetasCarteles` | Pestaña Carteles, pendientes; uno con `puede_haber_salido` |
| `EtiquetasCartelesSinImpresora` | Reintento con la impresora sin responder (`mensaje` del contrato) |
| `EtiquetasCartelesDesactualizado` · `…NoImprimible` | 409 al reintentar: las dos filas quedan solo con «Descartar» |
| `EtiquetasCartelesVacia` · `…Error` | Cola vacía · no cargó la lista |
| `EtiquetasCartelesImpresos` · `…Descartados` | `?estado=IMPRESA` · `DESCARTADA` |
| `CartelDesactualizado` · `CartelNoImprimible` · `CartelSinPermiso` · `CartelColaLlena` | Errores en el pie del modal «Cartel» |
| `CartelCopiasTope` | 10 copias: «+» apagado |
| `ProductoContenidoNeto` · `…Ml` · `…Vacio` · `…Error` | Ficha por unidad: 400 g · 2.250 ml · sin dato · 400 del contrato |

Base: `Etiquetas` del lienzo (marco, filas, pie), `Espera` (fila con botones de 56), `CartelEnCola` de T-PC5-03 (estado en el pie), `ProductoFotoVacia` de T-PC5-04 (ficha con los campos reales). Guía: 2.3, 3.1 (deshabilitado), 3.2 (segmentado, chips), 3.5 (campo inválido), 3.8, 3.9, 3.10, §7 «Desplegable».

## Textos
- Contrato, tal cual: «Esa oferta no está activa o ya venció.», «Esto lo puede hacer solo el Dueño.», «Hay 20 carteles en la cola. Imprimí o descartá alguno.», «La impresora no responde. El cartel quedó en la cola.», «El contenido neto no es válido.». Lienzo: «Productos con precio nuevo. Elegí cuáles imprimir para la góndola.», «Quitar de la lista», «Imprimir 3 etiquetas». El maestro no dicta textos de pantalla.
- Cambiado respecto del contrato (decisión del Dueño): 409 `cartel_desactualizado` se muestra «La oferta cambió. Revisá el cartel.» (el contrato dice «La oferta cambió. Armá el cartel de nuevo.»); la pantalla lo pone por `codigo`.
- Propios: «Etiquetas y carteles», «Etiquetas · 4», «Carteles · 3», «Pendientes · 3», «Impresos», «Descartados», «Reintentar», «Descartar», «2 copias · hoy 10:42», «Puede haber salido: revisá la impresora.», «No hay carteles pendientes.», «No se pudieron cargar los carteles.», «✓ Impreso», «Descartado», «Contenido neto (opcional)», «g», «ml», «Para el precio por kilo del cartel.» (o «por litro»).

## Decisiones
1. **`Alt+E` con dos pestañas** (segmentado) solo para el Dueño; el título pasa a «Etiquetas y carteles» y el modal crece de 560 a 620 de alto. El Cajero ve `Etiquetas` del lienzo tal cual (`GET /api/carteles` le da 403): sin pestaña, sin título nuevo.
2. **Carteles sin casillas ni pie:** cada fila trae «Reintentar» y «Descartar» (una ruta por cartel). Chips para los tres estados; solo «Pendientes» lleva cantidad.
3. **`puede_haber_salido`:** línea ámbar en la fila, visible antes de tocar «Reintentar». Sin confirmación aparte (repite papel, no plata).
4. **409 al reintentar:** el mensaje queda en la fila. Desactualizado y no imprimible pierden «Reintentar»: solo «Descartar».
5. **Errores del modal «Cartel»:** en el pie, a la izquierda, donde T-PC5-03 pone «✓ Impreso». No imprimible y 403 apagan «Imprimir»; desactualizado y cola llena lo dejan. `cartel_en_cola` e `imagen_*` van igual, con su mensaje.
6. **Desactualizado en el modal:** la pantalla vuelve a pedir la oferta sola y muestra el cartel nuevo; el Dueño lo mira y toca «Imprimir».
7. **Tope de copias:** «+» apagado en 10 y «−» en 1; «Las copias van de 1 a 10.» no llega a verse. Sobre el panel gris el apagado lleva borde para que se vea.
8. **Contenido neto:** tercer campo de la fila Costo · Precio, solo con «Por unidad» (al pasar a pesable o precio libre se oculta y se manda vacío: sus dos 400 no llegan a verse). Unidad en desplegable, con «g» por defecto: así «Cargá el contenido y su unidad, o ninguno.» tampoco se ve.
9. Sin dibujar: cargando (local), 1920, la ficha del Cajero. Combinación nueva: fila de modal con nota de estado y dos botones.

## Decisiones del Dueño (2026-12-16)
1. El título «Etiquetas y carteles» queda.
2. Un cartel que pudo haber salido se reintenta sin confirmación: alcanza la línea ámbar.
3. Desactualizado dice «La oferta cambió. Revisá el cartel.» en el modal y en `Alt+E`.
4. El cartel de una oferta vencida o no activa queda solo con «Descartar».
5. La unidad del contenido neto va en desplegable.
