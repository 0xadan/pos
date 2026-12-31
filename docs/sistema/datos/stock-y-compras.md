# Datos: stock, compras y proveedores

De dónde sale el stock, qué deja una compra y cómo se llevan los pedidos y los pagos a proveedores. Leelo si vas
a mover stock, consultar compras o tocar la agenda de pagos. Los costos y precios están en
[Productos y precios](productos-y-precios.md) y la lectura de boletas con IA en [IA](ia.md).

```mermaid
erDiagram
  proveedor ||--o{ pedido_proveedor : "se le pide"
  pedido_proveedor ||--o{ pedido_proveedor_item : detalla
  pedido_proveedor |o--o{ compra_pedido_vigente : "llegó en"
  compra ||--|| compra_pedido_vigente : "es de"
  proveedor ||--o{ compra : "nos vendió"
  compra ||--o{ compra_item : detalla
  compra ||--o| compra_anulacion : "se anuló"
  compra ||--o{ movimiento_stock : suma
  compra |o--o{ pago_pendiente_proveedor : "se debe"
  producto ||--o{ movimiento_stock : "su saldo es la suma"
```

## Stock

**`movimiento_stock` es la verdad; `producto.stock_milesimas` es una copia.** La copia la escribe un trigger
(`movimiento_stock_saldo`) al insertar el movimiento. Un `UPDATE` directo del stock lo rechaza la base, y un
producto nuevo nace en 0.

Cada movimiento guarda el stock de antes y el de después. El de antes tiene que coincidir con el saldo actual:
insertar movimientos viejos, o desordenados, falla.

| Tipo | Quién lo crea | Hay uno solo por |
| :--- | :--- | :--- |
| `VENTA` | Confirmar la venta | Renglón de venta |
| `DEVOLUCION` | Devolver, solo si ese renglón había descontado | Devolución y renglón |
| `COMPRA` | Cargar una compra | Compra y producto |
| `AJUSTE` | Una persona, el stock inicial, una merma o anular una compra | `clave_solicitud` |

Las claves de ajuste con dos puntos (`merma:`, `stock-inicial:`, `compra-anulada:`) las pone el sistema. Dicen
de qué viene el ajuste, y una clave de afuera con ese formato se rechaza.

**No todo producto mueve stock.** Tiene que estar prendida la llave general, y marcado el producto o su
categoría; `stock_excluido` lo saca aunque su categoría esté marcada, y uno de `PRECIO_LIBRE` nunca mueve.
Devolver o anular una compra mueve si el original había movido, aunque hoy el control esté apagado. Por eso no
hay que calcular ventas desde `movimiento_stock`: faltan productos. El stock puede quedar negativo, y nunca
frena una venta.

## Compras

- **`compra`** y **`compra_item`** nacen juntas y no cambian. El costo de los productos se actualiza en la misma
  transacción, y el stock si corresponde. Un renglón con costo 0 no cambia el costo.
- **`compra_anulacion`** es una compra anulada. La fila de `compra` queda igual, así que **toda consulta que
  sume, cuente o tome costos tiene que excluirlas**. En catálogo lo hace la constante `sinAnular`, un trozo de
  SQL que pide que la tabla `compra` tenga el alias `c`. Anular descuenta el stock que sumó, vuelve los costos
  atrás si seguían siendo los de esa compra y anula su pago pendiente. Un pago ya hecho no se toca.
- **`compra.pedido_id` es el pedido elegido al cargarla**, y puede estar viejo. El cambio posterior va en
  `compra_pedido_cambio`. Para saber de qué pedido es, leer la vista `compra_pedido_vigente`, que **también
  incluye las anuladas**. Cargar una compra no cierra el pedido: se marca recibido a mano, o al cambiarle el
  pedido a una compra.
- **`compra.pago_estado`** también es lo que se dijo al cargarla. Si sigue pendiente o no sale de la agenda.

## Proveedores

- **`pago_pendiente_proveedor`** es la agenda de lo que hay que pagar. Marcar un pago como hecho **no saca plata
  de la caja**: eso es un `movimiento_caja` aparte. Reabrir uno pagado crea otra fila que apunta a la anterior,
  que **sigue en `PAGADO`**: para sumar pagos hay que sacar las reabiertas, con `pagoVigente` (`agenda.go`). Uno
  que se repite cada mes crea la fila del mes siguiente (`origen_id`) recién al marcarlo pagado.
- **`pedido_proveedor`** es lo que se le pidió. En borrador se edita y se borra; enviado, guarda el texto tal
  como salió.
- **`lista_proveedor_carga`** y **`lista_proveedor_item`** son listas de precios. Son cotizaciones: **nunca son
  el costo del producto** ni lo cambian. Con `costo_visto = 1` no es una lista: es un solo precio visto con la
  calculadora del celular (RF-42), y «Listas cargadas» no lo cuenta.
- **`impuesto_compra`** son los impuestos que se ofrecen al cargar un costo.
- **`pedido_encargo`** es el pedido mandado al celular de quien compra (RF-78). **`pedido_encargo_respuesta`** guarda cada
  respuesta: vale la última de cada renglón por la hora anotada (`anotada_en`), no por la de llegada.
  **`pedido_encargo_cierre`** es «Terminé la compra», y **`pedido_encargo_foto`**, las hojas de la boleta: el archivo está
  en `POS_DIR_DATOS/boletas-encargadas/` y no entra en la copia de seguridad. Las cuatro son de solo agregado.
- **`pedido_recepcion`** y **`pedido_recepcion_item`** son lo que llegó de un pedido, anotado con el celular (RF-98): vale la
  última, hasta que se carga una compra del pedido o se le une una. `esperada_milesimas` es lo pedido menos lo ya comprado.
  **`pedido_recepcion_foto`** son las fotos del remito, en la misma carpeta que las boletas. Las tres son de solo agregado.
- **`faltante_anotado`** es «se acabó» o «queda poco» (`nivel`), anotado desde Reposición. No tiene estado: deja de valer si alguien la
  quita, si pasan 30 días o si después entra una compra del producto. Eso lo calcula `ListarFaltantes`
  (`faltantes.go`). Desde un celular sin conexión entra con la hora en que se anotó.
- **`anotacion_celular`** son las claves de lo que se anotó sin conexión y ya se aplicó (RN-29, `anotaciones.go`): por eso
  repetir un envío no hace nada. Lo rechazado no se guarda.
- **`conteo_stock`** y **`conteo_stock_renglon`** son el conteo con el celular (RF-97). Hay uno solo abierto (`cierre` nulo).
  Los renglones son de solo agregado y vale el último de cada producto; `contado_milesimas` nulo es que se sacó.
  `sistema_milesimas` y `tras_movimiento_id` dicen contra qué stock se comparó. Aplicar deja un `AJUSTE` por diferencia, con
  la clave `conteo:<conteo>:<producto>`.
- **`control_gondola`** es cada vez que alguien comparó con el celular el cartel de un producto con su precio (RF-96): si
  coincidía, el precio que vio, quién y cuándo. Es de solo agregado; la última fila de cada producto dice hace cuánto no se
  mira. Sin conexión, el precio puede ser uno viejo.

```mermaid
stateDiagram-v2
  [*] --> BORRADOR
  BORRADOR --> [*]: se borra
  BORRADOR --> ENVIADO
  ENVIADO --> RECIBIDO
  ENVIADO --> ANULADO: sin compras vigentes
  RECIBIDO --> ENVIADO: le sacaron una compra y falta algo
```

## Índices únicos que son reglas

- `compra.clave_solicitud`: apretar dos veces «Guardar» carga una compra.
- Una compra no repite producto entre sus renglones.
- La misma foto de boleta no sirve para dos compras vigentes. Lo controla un trigger, porque anulada una sí se
  puede.
- Una compra tiene un solo pago en la agenda, sin contar las reaperturas.

## Trampas

- El número de comprobante **se puede repetir**: el servicio avisa, pero se puede aceptar igual. No usarlo como
  clave.
- `compra_item.cantidad_milesimas` ya está en unidades, no en packs. No multiplicarla por `unidades_por_pack`.
- Una línea que se pasa del máximo de stock se saltea y queda en el log. La venta sigue.

## Dónde se escribe

El stock, en `backend/internal/catalogo/servicio/stock.go`; `stock_pendientes.go` y `compras_anular.go` también
crean ajustes. Lo demás, en `servicio/` y `adaptadores/sqlite/` de catálogo: `compras.go`, `agenda.go` (pagos),
`reposicion.go` (pedidos), `encargo.go`, `recepcion.go`, `listas.go` y `faltantes.go`.

## Borradores de pedidos desde el celular (T-AND1-04, ADR 0147)

- `pedido_proveedor.usuario_id` es el autor. Al enviar, pasa a quien envía.
- `pedido_proveedor.clave_solicitud` y `huella_solicitud`: iguales que en las ofertas. Un alta repetida devuelve el pedido existente (200).
- Un pedido ajeno en borrador da 404; uno ajeno ya enviado da 409 `pedido_no_editable` (el estado se mira antes que el autor).
