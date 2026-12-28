# Receta: agregar un campo a producto

Para sumar un dato a la ficha de un producto, como el contenido neto o el vencimiento. No sirve para el precio ni el
costo, que tienen su propio camino con historial y grupos ([cambio de precio](../flujos/cambio-de-precio.md)).

## Antes de empezar

- [catalogo: productos](../modulos/catalogo-productos.md), [los datos](../datos/productos-y-precios.md) y
  [Gestión: productos](../frontend/gestion-productos.md), sobre todo «Cómo guarda la ficha».
- La lámina aprobada de la ficha con el dato nuevo.
- **Elegí cómo se guarda.** De esto depende casi todo lo que sigue:

| Camino | Cuándo | Ejemplo |
| :--- | :--- | :--- |
| **En la ficha**, con «Guardar» | Un dato más que se escribe junto con el resto | `contenido_milesimas` |
| **Con su propia ruta** | Se cambia también desde otro lado, o tiene otro permiso. Una ficha abierta hace rato no lo pisa | `vence_el`, `stock_minimo` |

## Pasos si va en la ficha

En el servidor:

1. **La columna**, con la receta [Migración](migracion.md).
2. **`backend/internal/catalogo/dominio/producto.go`**: el campo en `DatosProducto` y su control en `ValidarProducto`.
   Sumá también una marca que diga si vino en el pedido, como `ContenidoEnPedido`. **Si es un texto**, copiá lo que
   `ValidarProducto` hace con `Marca`: saca los espacios de las puntas, cuenta letras (no bytes) contra una constante
   como `MaxMarca`, y si quedó vacío lo pasa a `nil`, así en la base hay `NULL` y nunca un texto vacío.
3. **`backend/internal/catalogo/adaptadores/sqlite/productos.go`**, seis lugares: `columnasProducto`,
   `columnasProductoPrefijo` (la que usa la caja), la variable y su lugar en `leerProductoConExtras`, en el mismo
   orden que las columnas, `InsertarProducto` y `ActualizarProducto`.
4. **`backend/internal/catalogo/adaptadores/http/productos.go`**: el campo en `productoEntrada`, como `opcionalNulo`
   (distingue «no vino» de «vino vacío»), en `datosBase`, en `productoSalida` y en `salidaProducto`. Después, su
   nombre en la lista de opcionales de `leerCompleto`, **en `crearProducto` y en `modificarProducto`**.
5. **`backend/internal/catalogo/servicio/productos.go`, función `guardar`**: si el campo no vino, se conserva el
   guardado.

En la pantalla (`frontend/src/`):

6. **`lib/productosApi.ts`**: `Producto`, `DatosProducto`, `mapearProducto` y `cuerpoProducto`.
7. **`lib/formProducto.ts`**: `CamposProducto`, `CAMPOS_VACIOS`, `camposDesdeProducto` y `datosDesdeCampos`.
8. **`lib/fichaProductoVista.ts`**: el renglón en `CAMPOS`.
9. **El control**, en `components/productos/CamposPanelProducto.svelte` (la ficha y el alta de Productos). Si se tiene
   que poder cargar también desde una compra, en `CamposModalProducto.svelte`. `FormProducto.svelte` arma los dos: ahí
   va solo su error, como `errorContenido`.

## Pasos si va con su propia ruta

La columna y la lectura son iguales (pasos 1 y 3, sin tocar `InsertarProducto` ni `ActualizarProducto`), y el campo va
en `Producto`, no en `DatosProducto`. Lo demás es la receta [Ruta de la API](ruta.md). En la ficha, el cambio se avisa
en `otrosCambios` y no en `CAMPOS`, como hace el vencimiento en `FormProducto.svelte`.

## Ejemplo para imitar

- En la ficha: el contenido neto, commit `bb25806f`, migración `0055_carteles_contenido_neto.sql`. Buscá
  `ContenidoMilesimas` en el código de hoy. El commit trae también los carteles: mirá solo lo de `catalogo`.
- Con su ruta: el vencimiento, commit `3c271a92`, migración `0127_producto_vence_el.sql`. Buscá `VenceEl`.

## Lo que piden las pruebas

Se agregó un campo de texto, `ubicacion`, por el camino de la ficha:

| Dónde | Qué falló |
| :--- | :--- |
| Go | Solo `TestCatalogo_Columnas` (`backend/migrations/catalogo_test.go`), la lista a mano de columnas de `producto` |
| `svelte-check` | 10 errores: `lib/formProducto.ts` y los productos de ejemplo de `formProducto.test.ts`, `productosApi.test.ts` y `productosVista.test.ts` |
| Vitest | 4 pruebas de `formProducto.test.ts` y `productosApi.test.ts` que comparan el objeto entero |
| `generar.py --check` | `columnas.md` y `tablas.md` viejas |

**Ninguna prueba notó un error dejado a propósito**: el nombre faltaba en las listas de `leerCompleto`, así que
ninguna ficha con ese dato se podía guardar. Por eso va primero en la lista de abajo.

## Qué se olvida siempre

- **La lista de opcionales de `leerCompleto`.** Sin eso, guardar cualquier producto da 400 «Sobra el dato ubicacion.».
  Si en cambio lo ponés en `camposProducto`, pasa a ser obligatorio y falla con «Falta el dato…» todo pedido que no lo
  mande.
- **Conservar lo guardado cuando no vino.** `ActualizarProducto` escribe la fila entera. Si `guardar` no repone el
  valor, una pantalla abierta desde antes de actualizar, u otro programa que use la API, lo borra sin avisar.
- **`CAMPOS`, en `fichaProductoVista.ts`.** Si falta, cambiar solo ese campo no prende «Guardar» y al salir se pierde
  sin preguntar. No lo pide ninguna prueba.
- **El segundo listado de columnas.** `columnasProductoPrefijo` es el que usa la caja al leer un código. La búsqueda
  por nombre tiene su propia lista (`selectResultados`, en `busqueda.go`): si el dato se ve en los resultados, va
  también ahí y en `FilaBusqueda`. Si falta en uno, esa lectura falla entera; si lo ponés en otro orden, los valores
  se cruzan.
- **El Cajero.** Si el dato es un costo o deja calcularlo, va en `ClavesCosto`
  (`backend/internal/shared/permisos/filtro.go`).
- **Un tipo de producto que no lo lleva.** El contenido neto va solo en productos por unidad: hay que decir qué pasa
  al cambiar el tipo, en el dominio y en la base.
- **Los otros lugares que crean productos**: el alta desde la caja, el alta desde una compra, los genéricos y el
  importador de StarPOS ([catalogo: importador](../modulos/catalogo-importador.md)). Un dato obligatorio los rompe.
- **Lo impreso.** Si sale en la etiqueta o el cartel, cambian los archivos de referencia de `testdata/escpos/`. Cómo
  se regeneran y se revisan está en `testdata/README.md`.

## Cómo comprobarlo

Desde `backend/`, `go test ./migrations -run TestCatalogo` y `go test ./internal/catalogo/...` (unos minutos). Para la
pantalla, `make test-frontend`. Escribí al menos estas tres pruebas en `backend/internal/catalogo/adaptadores/http/`,
como en `contenido_neto_test.go`:

1. Guardar el campo y leerlo de vuelta.
2. Guardar la ficha **sin** el campo: se conserva.
3. Guardarlo vacío (`null`): se borra.
