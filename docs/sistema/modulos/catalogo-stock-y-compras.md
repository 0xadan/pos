# catalogo: stock y compras

Cómo sube y baja el stock, qué hace cargar una compra, qué deshace anularla y cómo se reconoce cada renglón de una
boleta. Leelo si vas a tocar esas partes. Los pedidos y los pagos al proveedor están en
[Proveedores y pedidos](catalogo-proveedores.md); las tablas, en [Datos](../datos/stock-y-compras.md). El flujo de la
boleta con IA, con la pantalla, está en [Compra con boleta](../flujos/compra-con-boleta.md). El índice está en
[catalogo](catalogo.md). Las rutas cortas (`catalogo/…`) cuelgan de `backend/internal/`.

## Para qué está

**El stock es opcional y nunca frena nada.** Es una ayuda para saber qué reponer: si el número está mal, igual se vende.
Una compra, en cambio, siempre hace lo mismo: actualiza costos. El stock lo suma solo si está prendido.

## Cuándo un producto controla stock

Se decide con tres datos (`ControlaStockEfectivo`, `backend/internal/catalogo/dominio/stock.go`):

1. la llave general, `stock_control_global` en `config/features.json`, que viene apagada;
2. la marca del producto o la de su categoría;
3. «No controlar», que saca un producto aunque su categoría controle.

Un `PRECIO_LIBRE` nunca controla. Prender o apagar esas marcas es solo del Dueño verificado (`resolverMarca`), aunque el
resto de la ficha se pueda guardar sin eso.

## Quién mueve el stock

Todo está en `backend/internal/catalogo/servicio/`: `stock.go`, `stock_pendientes.go` y `compras_anular.go`. Cada
función con `Tx` corre **dentro de la transacción de quien llama**.

| Qué pasó | Función | La llama |
| :--- | :--- | :--- |
| Una venta | `MoverStockTx` | `pos`, al confirmar |
| Una devolución | `ReponerDevolucionTx` | `pos` |
| Una compra | `sumarCompraStockTx` | `RegistrarCompra` |
| Se anuló una compra | `descontarCompraStockTx` | `AnularCompra` |
| Una merma o consumo interno | `DescontarMermaTx` | `contabilidad`, por una función que conecta `run` |
| Alguien corrige el número | `AjustarStock` | La ficha. Solo el Dueño verificado, con motivo |
| El producto empieza a controlar | `FijarStockInicial` | La ficha, solo si nunca tuvo movimientos |

Todas terminan insertando un movimiento con el saldo de antes y el de después, y la base actualiza el saldo del
producto. Ninguna suma sobre `producto` directo.

**Un problema de stock no aborta la venta.** Un producto que no existe, un saldo que se pasa del máximo o la falta de un
usuario a quien anotarlo se saltean y quedan en el log. Un error de la base, en cambio, sí deshace todo.

**Ninguna repite.** Las de venta, devolución y compra buscan antes si ese renglón ya tiene su movimiento. Las demás
llevan una clave única.

**Devolver mira la historia, no la llave.** Se repone solo lo que se había descontado, aunque hoy el control esté
apagado. Lo mismo al anular una compra.

`AjustarStock` recibe el número que la persona estaba viendo. Si mientras tanto se vendió algo, contesta
`ErrStockCambio` y no pisa la venta.

«Avisar con» (`FijarStockMinimo`) no manda avisos: hace que el producto aparezca en Reposición.

## Contar stock con el celular

`backend/internal/catalogo/servicio/conteo.go` (RF-97; rutas `/api/celular/conteo…`, solo en la entrada de los celulares). Contar
no mueve el stock. `Aplicar` suma al stock del momento **la diferencia** entre lo contado y lo que decía el sistema al contar, así
no se pierde lo vendido en el medio; poner el número contado borraría esas ventas. Se niega si:

- después de lo que vio quien aplica (`hasta`) se contó algo más (`Descartar` también);
- a un producto le ajustaron el stock a mano después de contarlo: hay que contarlo de nuevo.

Lo que dejó de controlar stock se saltea. Aplicar dos veces devuelve lo mismo. «Lo que decía el sistema» se lee al guardar el
renglón: una venta hecha entre contar los envases y tocar «Guardar» sale como diferencia, igual que una venta sin sistema que
todavía no se pasó.

## Cargar una compra

`RegistrarCompraConAlertas` (`compras.go`) sirve para la compra a mano y para la que viene de una boleta. En una sola
transacción:

1. busca la `clave_solicitud`. Si ya se usó, devuelve aquella compra y no escribe: apretar dos veces «Guardar» no carga
   dos. La misma clave con otro pedido a proveedor da error;
2. valida el proveedor, el pedido, la fecha (no puede ser futura) y el número de comprobante. Un número repetido se
   avisa y se puede aceptar;
3. controla que la foto de la boleta no esté en otra compra vigente;
4. guarda la compra con sus renglones y, si quedó a pagar, el pago en la agenda;
5. por cada renglón con costo, cambia el costo del producto (y de su grupo) y calcula si hay que avisar;
6. asigna el proveedor a los productos que no tenían;
7. suma el stock y audita.

**El precio de venta no cambia.** La respuesta trae los productos cuyo costo subió mucho o cuyo margen quedó bajo, y la
pantalla ofrece «Precios para revisar» (`frontend/src/components/compras/AlertasCosto.svelte`). Aplicarlos es otro
pedido, `AplicarPreciosCompra`, que cambia todos o ninguno. Las alertas vienen solo la primera vez: si se repite el
pedido, la lista llega vacía.

La cantidad de un renglón se guarda en unidades. `NormalizarLinea` (`catalogo/dominio/compra.go`) ya multiplicó los
packs.

## Anular una compra

`AnularCompra` (`compras_anular.go`) no borra: agrega una anulación. Después:

- repone el costo que habría hoy sin esa compra, si se puede saber. Cómo se calcula está en
  [Precios y costos](catalogo-precios.md#volver-atrás-un-costo);
- descuenta lo que había sumado al stock;
- anula su pago de la agenda, si seguía pendiente. Uno ya pagado queda;
- **no toca los precios de venta**, aunque se hayan subido por esa compra.

Cambiarle el pedido a una compra (`CambiarPedidoCompra`, `compras_pedido.go`) no toca nada de esto: ni costos, ni stock,
ni pagos.

## Reconocer los renglones de una boleta

`CruzarBoleta` (`cruce_boleta.go`) recibe los renglones que leyó la IA y busca a qué producto corresponde cada uno. Su
regla es **preferir preguntar antes que equivocarse**:

- por código de barras cruza solo si, además, el nombre comparte alguna palabra. Un código mal leído no alcanza;
- por nombre cruza solo si es el mismo, sin mirar mayúsculas ni acentos, y hay uno solo así;
- si no, no elige: devuelve hasta 5 candidatos parecidos;
- si dos renglones caen en el mismo producto, el segundo queda marcado como repetido.

Lo que falta lo decide una persona en la pantalla de revisión. Las listas de precios usan el mismo cruce.

## Trampas

- **El stock negativo es válido.** Quiere decir que se vendió algo que no se había cargado.
- **Las claves con dos puntos son del sistema** (`conteo:`, `merma:`, `stock-inicial:`, `compra-anulada:`). Un ajuste a mano con
  una clave así se rechaza: se haría pasar por otra cosa.
- **Anular una compra con el control prendido después de cargarla no descuenta nada**, porque nunca sumó.
- **Un renglón con costo 0 no baja el costo**: se toma como «no lo sé».
- **La auditoría de una compra no guarda los renglones.** El detalle está en `compra_item`.

## Pruebas que lo cuidan

En `backend/internal/`:

- `catalogo/servicio/stock_test.go` y `catalogo/dominio/stock_test.go`.
- `catalogo/servicio/compras_test.go`, `compras_alerta_test.go`, `compras_anular_test.go` y `clave_solicitud_test.go`.
- `catalogo/servicio/cruce_boleta_test.go`.
- `catalogo/dominio/compra_vectores_test.go` y `compra_bonificacion_test.go`: las cuentas de una factura con descuento.
- `catalogo/adaptadores/http/compras_test.go` y `compra_pedido_test.go`.

Armado completo: `backend/cmd/server/stock_test.go` y `stock_movimientos_test.go`. En `frontend/e2e/`:
`compras.spec.ts`, `compras-alertas.spec.ts`, `compras-boleta.spec.ts` y `stock.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Otra cosa que mueva stock | Una función `…Tx` en `stock.go` con su control de repetidos, y un motivo o tipo que se distinga en `stock_movimientos.go` |
| Un dato nuevo de la compra | Migración, `catalogo/dominio/compra.go`, `compras.go`, `catalogo/adaptadores/sqlite/compras.go`, `catalogo/adaptadores/http/compras.go` y `frontend/src/components/compras/FormCompra.svelte` |
| Cuándo avisa por un costo | `RevisarCosto` (`catalogo/dominio/alerta_costo.go`); el umbral, `alerta_costo_pb` en `config/features.json` |
| Qué se considera el mismo producto en una boleta | `cruce_boleta.go` |
| Por qué se decidió así | `docs/decisiones/0022-compras-manuales.md`, `0071-stock-opcional-movimientos.md` y `0129-cambiar-el-pedido-de-una-compra.md` |
