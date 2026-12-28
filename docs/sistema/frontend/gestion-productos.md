# Gestión: productos

La pantalla `#/productos` y sus pestañas: ficha, grupos de precio, aumento, rubros, genéricos, sinónimos, balanza e
importador. Leelo para cambiar algo de esas pantallas. Qué pasa al guardar un precio está en
[cambio de precio](../flujos/cambio-de-precio.md) y en los módulos de [catalogo](../modulos/catalogo.md); el PIN, `Esc` y
los cambios sin guardar, en [lo común](gestion-comun.md). Las rutas cortas cuelgan de `frontend/src/`.

## Quién manda

No hay un store de productos. `views/Productos.svelte` traduce la dirección a una vista, guarda los rubros, las
categorías y los proveedores, y se los pasa a los componentes. Cada componente pide y guarda lo suyo. Si algo cambia
una de esas tres listas, hay que llamar a `cargarListas()`; si cambia un producto, la lista se relee con `recargar()`.

Dos stores compartidos con otras zonas: `stockGlobal` (si se lleva stock) e `impuestosCompra` (los impuestos que se
pueden sumar al costo, que se arman en Configuración).

## Las pantallas

Los componentes están en `components/productos/` salvo que se diga otra cosa.

| Dirección | Componentes | Rutas y archivos de `lib/` | Lámina |
| :--- | :--- | :--- | :--- |
| `#/productos`, `/<id>`, `/nuevo` | `ListaProductos`, `FormProducto` | `/api/productos…`: `productosApi`, `fichaProductoApi`, `formProducto`, `precioProducto`, `productosVista` | P-Productos, P-Producto-nuevo |
| `/<id>/historial`, `/<id>/movimientos` | `HistorialPrecio`, `MovimientosStock` | `movimientosStock.svelte` | F-Impuestos-historial-y-stock |
| `/fotos` | `FotosInternet` | `/api/fotos-internet…`: `fotosInternetApi` | no encontrada |
| `/grupos…`, `/juntar…` | `ListaGruposPrecio`, `FichaGrupoPrecio`, `ModalGrupoNuevo` | `/api/grupos-precio…`: `gruposPrecioApi`, `grupoPrecio` | P-Grupos, P-Grupo-nuevo |
| `/aumento` | `AumentoMasivo` | `/api/catalogo/aumento`: `aumento` | P-Aumento |
| `/categorias…` | `RubrosCategorias`, `SugerenciasCategorias` | `rubrosAjustesApi`, `rubrosVista`, `categorizar` | P-Categorias |
| `/genericos…` | `Genericos`, `FichaGenerico` | `/api/configuracion/genericos`: `configuracionApi` | P-Genericos |
| `/sinonimos` | `components/sinonimos/Sinonimos.svelte` | `sinonimosApi`, `sinonimosVista` | P-Sinonimos |
| `/balanza` | `BalanzaImportar`, `ExportarPLU`, `components/productos/importador/Importador.svelte` | `/api/balanza/plu/…`, `/api/catalogo/importar/starpos`: `balanza`, `importadorApi` | P-Balanza-e-importar, F-Importar-* |

El Cajero tiene la lista, la ficha en solo lectura (con el vencimiento, que sí puede cargar) y los rubros para mirar. Las
demás pestañas no las ve. Genéricos y Balanza siguen abiertas por dirección: la primera en solo lectura y la segunda solo
con la exportación.

Los documentos del servidor: [productos](../modulos/catalogo-productos.md), [precios](../modulos/catalogo-precios.md),
[códigos y fotos](../modulos/catalogo-codigos-y-fotos.md), [importador](../modulos/catalogo-importador.md),
[stock](../modulos/catalogo-stock-y-compras.md) y [balanza](../modulos/catalogo-etiquetas-y-balanza.md).

## Cómo guarda la ficha

`FormProducto` es la pieza más delicada de la zona. Junta partes que se guardan con pedidos distintos. En un producto
ya guardado:

1. **El grupo elegido va primero** (`GrupoFichaProducto`), en un pedido propio. Después la ficha relee el producto,
   porque el precio y el costo pasan a ser los del grupo. Un producto que ya está en un grupo no se cambia desde acá:
   «Ver grupo» lleva a la ficha del grupo.
2. Se calcula el costo final, con los impuestos.
3. Si el producto está en un grupo y cambian el precio o el costo, pregunta: cambiarlo para todos, o sacarlo del grupo
   y cambiar solo ese.
4. Se guarda el producto y después el aviso de stock, el vencimiento y los códigos. La foto no espera a «Guardar»: se
   guarda al elegirla.

En un alta el orden es otro (`crearProductoCompleto`, en `lib/altaProducto.ts`): el producto, con su grupo si ya
existe; el código; el grupo, si es nuevo; la foto, y al final el stock, el vencimiento, los otros códigos y la
etiqueta, si se pidió.

En un alta puede quedar el producto creado y algo más sin guardar. La ficha lo dice (P-Guardado-parcial) y no lo crea de
nuevo: `altaPendiente` recuerda un alta cuya respuesta se perdió.

La ficha tiene dos presentaciones: `CamposPanelProducto` (en Productos) y `CamposModalProducto` (la ventana que se abre
desde Compras). Un campo nuevo suele ir en las dos.

## Lo que se comparte

- `FormProducto` lo abre también Compras (`FormCompra`, `ModalElegirProducto`). La caja tiene su propia alta rápida.
- `ModalWebcam` la usa Leer boleta; `PistaStock`, Configuración; `Guardado`, Ofertas.
- `components/productos/importador/memoria.ts` recuerda el resultado de la última importación (no el archivo) hasta
  recargar. Lo usan también los primeros pasos.
- `lib/vencimiento.ts` sirve a la caja, a Compras y a Hoy.
- **Hay dos cálculos de impuestos en pantalla:** la ficha usa `ModalImpuestosCosto`; Compras,
  `components/costo/FranjaImpuestos.svelte`. La cuenta la hace el servidor en los dos.

## Trampas

- **`claveFicha` y `versionFicha`** (en la vista) deciden cuándo Svelte desmonta la ficha y la arma de nuevo. Al crear
  un producto `claveFicha` no cambia, a propósito, para que se vea «Producto guardado.». Al cambiar la categoría de
  varios, `versionFicha` sube: si no, la ficha abierta guardaría la categoría vieja.
- **En un producto guardado, cambiar el costo propone un precio, no lo escribe.** Por eso `BloquePrecioProducto` guarda
  datos en variables comunes, que no disparan nada al cambiar, y lee otros con `untrack` (leer sin quedar pendiente de
  ese dato).
- **Lo escrito y lo leído no buscan igual.** Lo leído con el lector va como código exacto e incluye los dados de baja.
- **El aumento se aplica con la huella de la vista previa:** un código que identifica lo que se mostró. Si los datos
  cambiaron, el servidor lo rechaza. Cambiar cualquier filtro obliga a pedirla otra vez.
- **Una fecha a medio escribir llega vacía.** `Vencimiento` no la guarda como «sin fecha».
- **El ajuste de stock lleva una clave de solicitud** (`stores/ajusteStock.svelte.ts`), que evita anotarlo dos veces si
  se repite el envío. Cambia si cambian los datos.
- **Las fotos se previsualizan como `data:`**, no como `blob:`.
- **Dar de baja no libera el código de barras:** sigue siendo de ese producto hasta que se lo quiten. Se liberan solo
  la referencia, el número de balanza (PLU) y el código de genérico.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un campo de la ficha | `lib/formProducto.ts`, las dos presentaciones y `lib/productosApi.ts` |
| Qué cuenta como cambio sin guardar | `FormProducto.svelte`, donde arma los cambios para la pregunta |
| Un filtro de la lista | `ListaProductos.svelte` y `lib/productosVista.ts` |
| Un paso del importador | `components/productos/importador/` |

## Pruebas que lo cuidan

- Vitest: `components/productos/FormProducto.test.ts`, `components/productos/BloquePrecioProducto.test.ts`,
  `components/productos/GrupoFichaProducto.test.ts`, `components/productos/AumentoMasivo.test.ts`,
  `components/productos/ListaGruposPrecio.test.ts`, `components/productos/RubrosCategorias.test.ts`,
  `components/productos/StockPantalla.test.ts`, `components/productos/Vencimiento.test.ts` y
  `components/productos/ExportarPLU.test.ts`, al lado de cada uno; en `lib/`, `lib/precioProducto.test.ts`,
  `lib/productosVista.test.ts`, `lib/aumento.test.ts` y `lib/grupoPrecio.test.ts`.
- `frontend/e2e/`: `productos-*.spec.ts`, `stock.spec.ts`, `costo-impuestos.spec.ts`, `sinonimos.spec.ts`,
  `mercaderia-teclado.spec.ts` y `gestion-diseno-a.spec.ts`.
