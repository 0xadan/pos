# pos: el ticket

Todo lo que pasa antes de cobrar: cómo entran y salen los renglones, las ofertas, los descuentos, la espera y la
pantalla que ve el cliente. Leelo si vas a tocar algo de eso. Si el cambio es del cobro en adelante, está en
[El cobro](pos-cobro.md). Las tablas están en [Datos: ventas](../datos/ventas.md) y el índice en [pos](pos.md).

## Para qué está

El servidor es dueño del ticket. La pantalla no calcula totales ni aplica ofertas: manda una acción y vuelve a
dibujar la venta que recibe. Por eso el mismo ticket se ve bien después de recargar la página.

## El ticket abierto

- La venta nace en la base con lo primero que se carga: un renglón, un cliente o una seña
  (`obtenerOCrearEnCurso`, en `pos/servicio/ticket.go`). Hay una sola `EnCurso` por dispositivo.
- Casi toda acción que la modifica pasa por `ticketEditable`, que rechaza cambiarla mientras se cobra. Tienen su
  propio control la tecla `C`, la seña de reconocimiento, el cliente con una parte cobrada y descartar un ticket
  en espera.

  | Código de error | Cuándo |
  | :--- | :--- |
  | `cobro_en_curso` | Hay un pago de Mercado Pago esperándose |
  | `cobro_parcial` | Ya se cobró una parte |
  | `pago_sin_cerrar` | Se pasó un cobro a mano y después llegó el pago de Mercado Pago |

- Se asigna un cliente también con una parte cobrada: hace falta para cerrar el resto con fiado. Y se puede con
  el fiado apagado, porque sirve para la factura.

## Cómo entra un producto

`EscanearCodigo` clasifica el código según de dónde vino (`ClasificarCodigo`, en `pos/dominio/ticket.go`):

- **Del lector**: solo código de barras. Si ningún producto lo tiene, se prueba como etiqueta de balanza
  (`pos/servicio/balanza.go`), que trae adentro el producto y el peso o el importe.
- **Del teclado**: `01` a `09` son productos de precio libre, `100` a `399` son números de balanza (PLU), y el
  resto se busca como código de barras y después como referencia.

Los otros caminos son `AgregarProductoPorID` (botones y búsqueda), `AgregarPesable` y
`CrearProductoRapidoYAgregar`, que da de alta el producto y lo suma en la misma transacción.

Todos hacen lo mismo, en una sola transacción: leen las ofertas, **le ponen la oferta al producto** (`ConOferta`
o `ConOfertaPorKilo`), agregan el renglón, guardan los totales y aplican el resto de las ofertas. Un camino
nuevo tiene que seguir esos pasos: si se saltea el segundo, ese renglón se queda sin oferta por precio, por
cantidad y sin combo, y nada lo corrige después.

**Agrupar.** Con la llave de agrupar prendida, escanear lo mismo suma cantidad en el renglón que ya está. Solo si
coinciden producto, precio, unidades por pack y oferta, y si ese renglón no tiene un descuento o recargo puesto a
mano. Si el precio cambió con el ticket abierto, queda otro renglón: el viejo no se toca.

**El botón +** (`SumarItem`) agrega una unidad al precio de hoy, así que puede crear un renglón nuevo. No sirve
para pesables ni productos de precio libre.

**Qué vuelve a la pantalla.** `escanear`, `productos`, `pesables` y `sumar` contestan solo la venta entera (`venta`), sin
la ficha del producto leído (`ultimo_item_id` dice cuál es su renglón); el alta rápida suma `producto`. El servidor sabe
más de lo que manda: `ProductoTicket` (`pos/dominio/ticket.go`) ya trae el costo, el vencimiento y el stock
(`StockMilesimas`, que vale solo con `ControlaStockEfectivo`).

### Mostrar en el renglón un dato del producto

El modelo es el vencimiento, que marca «vencido» sin frenar la venta. Buscá `VenceEl`:

1. `columnasItem` y `escanearItem` (`pos/adaptadores/sqlite/repositorio.go`): lo lee de la ficha cada vez que se carga el
   ticket, así sobrevive a recargar la página. `columnasItem` la usan también los informes y el análisis de ofertas.
2. `ProductoTicket` y `aProductoTicket` (`pos/adaptadores/catalogo/adaptador.go`), si el dato todavía no está ahí. Después,
   `ItemVenta` y las cuatro funciones que crean un renglón de producto: `AgregarProducto`, `AgregarGenerico`,
   `AgregarPesablePorGramos` y `AgregarPesablePorImporte` (`pos/dominio/ticket.go`).
3. `itemVentaSalida` y `salidaVenta` (`pos/adaptadores/http/ticket.go`), `frontend/src/lib/ticket.ts` y la etiqueta en
   `frontend/src/components/caja/CajaTicket.svelte`.

**Si el dato es el stock**, tres cuidados. No alcanza con leer la columna: que se controle depende también de la llave
general y de la categoría ([catalogo](catalogo-stock-y-compras.md#cuándo-un-producto-controla-stock)). El número baja
al cobrar, no al leer: no descuenta lo que ya está en este ticket ni en los que esperan. Y nunca frena la venta. El
Cajero lo puede ver: ya está en la búsqueda y en el consultor. Para avisar arriba en vez de en el renglón, va en [la banda
de avisos](../frontend/caja.md#sumar-un-aviso-a-la-banda).

## Cómo sale

- `SuprimirItem` resta uno; en un pesable, uno de precio libre, una seña o un envase saca el renglón entero.
  `QuitarItem` saca el renglón entero siempre. Las dos quedan en la auditoría y no piden PIN.
- El renglón que se saca queda guardado en 0. También se anulan los descuentos y recargos puestos sobre él. Pasa
  igual al restar uno, aunque queden unidades.
- **Deshacer** (`RestaurarItem`) devuelve lo último que se quitó. Se guarda **en memoria** y solo vale mientras el
  ticket siga igual: si se carga otra cosa, o se reinicia el programa, ya no se puede.
- Si el ticket queda vacío, sigue siendo el mismo, pero suelta el cliente, la nota, la seña, la marca de factura
  y a nombre de quién iba.

## Ofertas

Son siete tipos: por precio, por cantidad («2 por $3.500»), escalera («2 o más a $1.750 c/u»), combo, venta cruzada (llevando A, descuento en B), por categoría (un porcentaje para sus productos) y por monto (un porcentaje cuando la compra llega a un importe).

1. La oferta **por precio** se pone al agregar el producto (`ConOferta` y `ConOfertaPorKilo`, en
   `pos/dominio/ofertas.go`): cambia el precio del renglón. En cantidad y combo, el mismo paso solo **marca** el
   renglón con la oferta.
2. Las de **cantidad, combo y cruzada** las calcula `AplicarOfertas` (en el mismo archivo) y descuentan con un
   renglón `AJUSTE`. En cantidad y combo cuenta solo los renglones marcados.
3. Si un producto está en **dos o más**, el renglón va a precio normal y `repartirDisputa`
   (`pos/dominio/ofertas_competencia.go`) busca la combinación que más le conviene al cliente. Primero prueba los
   órdenes con todos los juegos que entran; después, `mejorConMenosJuegos` (`ofertas_menos_juegos.go`) prueba usar
   menos juegos de una para que entre mejor la otra. Cada unidad entra
   en una sola oferta, y todo el descuento sale en `AJUSTE`. Excepción: un pesable cargado por importe toma la
   oferta por kilo más barata.

4. La **escalera** no cambia el precio del renglón: lo marca con la oferta, como la de cantidad, y el descuento va en `AJUSTE`
   («Oferta: título»). Cuenta las unidades de sus líneas (un pack no cuenta; un pesable no entra), busca el escalón de ese
   total y cada línea baja `importe − ImporteLinea(precio del escalón, cantidad)`: exacto por línea, sin prorrateo. En un
   grupo suman las unidades de todos sus productos. En el reparto de RN-18 (`mejorConMenosJuegos`) cada **unidad** es un
   juego: se prueban n unidades, de las libres hasta 0, y todas van al escalón de n. Menos que el primer escalón no
   descuenta. En un grupo, una línea más barata que todos los escalones cuenta como unidad solo si algún escalón le sirve a
   otro producto del grupo. Una escalera terminada o apagada conserva lo descontado, topeado con `topes`, y no toma
   unidades nuevas. No hay aviso «llevando uno más» y el renglón no dice «(N veces)».

5. La **por categoría** va a precio normal y su descuento es un `AJUSTE` por unidad, truncado al centavo (`descuentoCategoria`, `pos/dominio/ofertas_categoria.go`); no une grupos en disputa ni encarece el ticket ([detalle](ofertas-categoria.md)). La **por monto** no pasa por los pasos 2 y 3: `AplicarMonto` (`pos/dominio/ofertas_monto.go`) corre al final de `AplicarOfertas`, con un `AJUSTE` por renglón marcado al cargarlo y un solo renglón en el ticket impreso ([detalle](ofertas-monto.md)).

Los pasos 2 y 3 se rehacen cada vez que entra o sale un producto. Una oferta que terminó con el ticket abierto
**se mantiene** para lo que ya estaba cargado: el cliente paga lo que vio.

Una oferta **apagada** (bajo el costo, RN-25, T-NUE-157) llega marcada `Vigente=false, Apagada=true`: lo ya puesto sigue con
su descuento (una cruzada lo topea, no crece) y una unidad nueva no la toma; va a precio normal en otra línea
(`AgregarProducto` no la junta). Si dos ofertas se pisan, Supr de una unidad no le saca la oferta a lo que queda, y deshacer
vuelve al mismo total. Las terminadas siguen como antes.

El aviso de venta cruzada sale de `AvisoCruzada` (`pos/servicio/ofertas.go`) y solo avisa.

## Descuentos, recargos, señas y envases

- **Recargo** (`E`): sin PIN. **Descuento** (`D`): PIN del Dueño, o el permiso «descuentos» del cajero. Los dos
  quedan auditados y ninguno puede dejar un renglón ni el total en $0 o menos. Están en `pos/servicio/ajustes.go`.
- **Seña o envase cobrados** son un renglón del ticket (`AgregarSenaOEnvase`). No son ganancia: los informes los
  separan.
- **Nota** sale impresa en el ticket. **Seña de reconocimiento** no se imprime: es para saber de quién es un
  ticket en espera («la señora del perro»). Se llama igual que la seña de plata y no tiene nada que ver: una es
  la columna `sena` de la venta y la otra un renglón de tipo `SENA`.

**Descuento a mano bajo el margen (RN-31).** La previa (`pos/servicio/ajustes.go`) avisa, con el nombre del producto, si un
renglón con oferta queda bajo su costo más el margen mínimo. No frena, y no trae costos ni márgenes (RN-21). Si falla, se
registra y sale sin aviso.

## Tickets en espera

`pos/servicio/espera.go`, `pos/servicio/recuperar.go` y `pos/servicio/cierre_espera.go`.

- **Pausar** pide que haya algo cargado. **Retomar** pone en espera el ticket actual si tiene productos y, si está
  vacío, lo cancela.
- **Descartar** pide un motivo de una lista cerrada y no pide PIN. No deja si ese ticket tiene plata cobrada o
  un cobro abierto.
- **Recuperar** uno descartado se puede durante 10 minutos, desde la misma pantalla y en el mismo turno. Crea un
  ticket nuevo, con otro número. No copia a nombre de quién iba la factura.
- **El Cierre Z cancela los que queden**, de todas las pantallas, en la transacción del cierre. Saltea los que
  tienen plata cobrada o un cobro abierto: pasan al turno siguiente.

## El visor del cliente

Una segunda pantalla que muestra el ticket (`pos/servicio/visor.go`). Se prende con `visor_cliente_enabled`. No
recibe costos ni el nombre del cliente. Con un cobro de Mercado Pago abierto recibe el id de la venta y, si es
transferencia, el alias o CVU.

Se actualiza sola: `AvisarVisor` (`pos/adaptadores/http/visor.go`) envuelve a todas las rutas y manda el ticket
después de cada cambio bueno bajo `/api/caja/`. Una acción que cambie el ticket con otra ruta tiene que avisar a
mano, como hace la de «Deshacer».

Una venta con algo de efectivo manda además `venta_visor` (`avisarVentaVisor`), con lo cobrado y el vuelto: la pantalla
muestra «¡Gracias!» 5 segundos. Los cobros por Mercado Pago lo muestran con `cobro_visor` aprobado.

## Reglas que no se rompen

`.claude/rules/dinero.md` (redondeo, pesables, grupos de precio) y `.claude/rules/pantalla.md` (adónde va una
lectura del lector). Las ofertas que se pisan: `docs/decisiones/0098-ofertas-que-se-pisan.md`.

## Trampas

- **Sin turno abierto no se escanea** (`sin_turno`), pero buscar, consultar precios y ver el panel sí funcionan.
- **Un pesable con código de barras propio no se puede escanear**: `validarProductoEscaneable` lo rechaza. Se
  carga por su PLU, desde el panel o con una etiqueta de balanza.
- **El orden en que se ven los renglones no es el guardado.** Los de una misma oferta por cantidad o combo se
  muestran juntos; los demás descuentos van debajo de su renglón. La regla está escrita dos veces:
  `pos/dominio/ofertas_renglones.go` para el impreso y `frontend/src/lib/lineaTicket.ts` para la pantalla.
- **Un descuento de oferta no se borra a mano.** Se va solo al sacar el producto que lo da.
- La búsqueda de la mejor combinación compara hasta seis ofertas que se pisan (`maxEnDisputa`); las que sobran se prueban
  en menos órdenes. La de menos juegos se corta a las `maxPruebas` para no demorar la caja: en un ticket enorme puede no
  llegar a la mejor, pero nunca cobra más que el reparto por órdenes. En una oferta de grupo prueba también de qué
  producto salen las unidades (`repartos`); una venta cruzada terminada compite solo con lo que ya tenía (`loQueConservan`).

## Pruebas que lo cuidan

`pos/dominio/ticket_test.go`, `ofertas_test.go`, `ofertas_competencia_test.go`, `ofertas_todas_las_combinaciones_test.go`
(compara contra todas las combinaciones), `balanza_test.go` y `restaurar_test.go`; `pos/servicio/ticket_test.go`,
`ofertas_test.go`, `espera_test.go`, `recuperar_test.go`, `cierre_espera_test.go` y `visor_test.go`, todas en
`backend/internal/pos/`. En el navegador, `caja-ticket`, `caja-espera`, `caja-ofertas`, `caja-pesables` y
`visor-cliente` (`frontend/e2e/`).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cómo se interpreta un código | `ClasificarCodigo` (`pos/dominio/ticket.go`) y `parsearEntradaCodigo` (`frontend/src/teclado/caja.ts`) |
| Formato de la etiqueta de balanza | `pos/dominio/balanza.go`; el elegido está en Configuración |
| Un tipo de oferta | `pos/dominio/ofertas.go`, `pos/dominio/ofertas_competencia.go` y el módulo `ofertas` |
| Un motivo de descarte | `pos/dominio/descartar.go` **y** `MOTIVOS_CANCELAR` (`frontend/src/lib/cancelarTicket.ts`), que también usa la ventana de cancelar el ticket |
| Lo que se manda al visor | `VistaVisor` (`pos/servicio/visor.go`) y `frontend/src/lib/visor.ts` |
