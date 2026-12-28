# Datos: productos y precios

Productos, códigos de barra, rubros, precios y grupos de precio. Leelo antes de escribir un precio o un costo, o
de sumar una columna a `producto`. El stock y las compras están en [Stock y compras](stock-y-compras.md), y las
ofertas en [Ofertas, carteles y etiquetas](ofertas-carteles-etiquetas.md).

```mermaid
erDiagram
  rubro ||--o{ categoria : agrupa
  categoria ||--o{ producto : clasifica
  grupo_precio |o--o{ producto : "fija el precio de"
  producto ||--o{ codigo_barra : tiene
  producto ||--o{ historial_precio : "cambió de precio"
  proveedor |o--o{ producto : "provee"
  producto ||--o{ importacion_mapeo : "vino de"
```

## Qué es cada tabla

- **`producto`**. Hay tres tipos, y cada uno guarda el precio en otro lado:

  | Tipo | Precio | Se reconoce por |
  | :--- | :--- | :--- |
  | `NORMAL` | `precio_venta_centavos` | Código de barras o referencia |
  | `PESABLE` | `precio_kg_centavos` | PLU, el número de la balanza (100 a 399) |
  | `PRECIO_LIBRE` | Ninguno: se tipea en la caja | Código genérico, 01 a 09. El costo sale de su margen |

- **`codigo_barra`** es un código de un producto; un producto puede tener varios. Un código de pack dice cuántas
  unidades trae y, si quiere, su propio precio.
- **`grupo_precio`** son productos que valen siempre lo mismo, como los sabores de un jugo.
- **`historial_precio`** es cada cambio de precio o de costo, con el valor anterior, el nuevo y de dónde vino.
  No están el precio inicial del alta ni el precio de un pack, que queda solo en la auditoría.
- **`categoria`** tiene el margen con que se calcula el precio, y **`rubro`** la agrupa. El rubro importa para
  facturar: un CUIT puede tener rubros habilitados. Los dos se dan de baja con `deleted_at`; no tienen `activo`.
- **`sinonimo`** ayuda a la búsqueda. **`cache_ean`** es lo que contestaron las fuentes de internet sobre un
  código.
- **`importacion_mapeo`** recuerda el producto de las filas del sistema anterior que no se pueden reconocer por
  referencia o código. **No es la lista de lo importado.**

## Cuál manda

| Dato | Copia | Manda |
| :--- | :--- | :--- |
| Precio, costo y `costo_real` de un producto con grupo | El producto | **El grupo.** El producto lleva una copia para que buscar y vender no tengan que mirar el grupo |
| Costo sin impuestos y sus porcentajes (`costo_neto_centavos`, `costo_iva_pb`, …) | | `costo_centavos`. El desglose es solo para mostrar y se borra si el costo cambia por otro lado |
| Precio del renglón de una venta | El renglón | El renglón, ver [Ventas](ventas.md) |
| `stock_milesimas` | El producto | La suma de `movimiento_stock` |

`costo_real = 0` quiere decir que nadie cargó el costo. La ganancia de ese producto es una estimación.

## Cómo se cambia un precio

En código nuevo, con `cambiarPreciosTx` (`backend/internal/catalogo/servicio/productos.go`). Hace lo que un
`UPDATE` directo se saltearía: pasa el cambio a todo el grupo, anota el historial y audita. Si cambió el precio
de venta a mano o por aumento masivo, también pide la etiqueta; un cambio solo de costo no. Por ahí pasan las
compras, el aumento masivo y los cambios de precio de una importación.

La ficha del producto y la del grupo tienen su propia entrada (`ModificarProducto`, `ModificarGrupo`), pero
terminan en las mismas dos funciones: `guardar`, que anota y audita, y `cambiarPreciosGrupoTx`, que propaga. No
abrir otra vía. La lista completa de quién escribe un precio está en
[Cambio de precio](../flujos/cambio-de-precio.md). La base **no** lo controla: un `UPDATE` de un producto con grupo queda distinto a sus hermanos
sin que nada avise.

- **Entrar a un grupo** cambia el precio del producto por el del grupo. Si el grupo estaba vacío, es al revés.
- **Salir** deja el último precio. Dar de baja un producto lo saca del grupo.
- El grupo es solo de productos `NORMAL`.

## Lo que se escribe a escondidas

Tres triggers sobre `producto` (`producto_alta_oferta_grupo`, `producto_entra_oferta_grupo` y
`producto_sale_oferta_grupo`) modifican **`oferta_item`**: si el producto entra a un grupo que tiene una oferta,
se suma a la oferta, y si sale, se saca. No tocan ofertas finalizadas. El último producto en salir se queda en
la oferta, para no dejarla vacía. Se reemplaza cuando entra otro.

## Cómo se corrige

- Un precio mal puesto: otro cambio de precio. El historial guarda los dos.
- Un código mal cargado: se borra de verdad, es de las pocas tablas donde se puede.
- Un producto repetido: baja lógica. Sus ventas siguen apuntando a él.
- Un grupo se borra solo si no tiene productos.

## Índices únicos que son reglas

- Referencia, código genérico y PLU no se repiten **entre los activos**. Reactivar un producto puede chocar con
  otro.
- Un código de barras es de un solo producto, y también frena si ese producto está de baja.
- Los números 01 a 09 y 100 a 399 no se aceptan como referencia ni código de barras: en la caja significan otra
  cosa.

## Trampas

- `precio_actualizado_en` cambia con el precio, no con el costo.
- Un cambio de precio que no cambia nada no escribe ni deja historia. No sirve para «tocar» un producto.
- `nota_vencimiento` ya no se usa; el vencimiento está en `vence_el`.
- `costo_neto_centavos` se lee con `costoNetoSQL`, no directo: si depende de un impuesto guardado que se dio de
  baja, ya no vale; si se cargó con porcentajes, sigue valiendo.
- Solo los `NORMAL` llevan código de barras. Lo controla el servicio, no la base.
- En `sinonimo`, apagar pone `activo` en 0; quitar pone `activo` en 0 y además `deleted_at`. Para saber si
  existe, mirar `deleted_at`.
- La foto no está en la base: `foto_path` es el nombre de un archivo, y ese archivo no entra en la copia de
  seguridad.
- Al sumar una columna a `producto`, tocar `InsertarProducto`, `ActualizarProducto`, las **dos** listas de
  lectura (`columnasProducto` y `columnasProductoPrefijo`, la que usa la caja) y el lugar donde se leen las
  filas.

## Dónde se escribe

`backend/internal/catalogo/adaptadores/sqlite/`: `productos.go`, `grupos_precio.go`, `codigos.go`, `rubros.go`,
`historial.go`, `ean.go`, `importador.go`, `sinonimos.go`, `pendientes_productos.go`.
