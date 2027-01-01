# ofertas: oferta por monto

Un porcentaje que vale cuando la compra llega a un importe (RF-14), con el aviso «Le faltan $X» (RF-84) y la devolución
recalculada (RN-18). Cada producto participa con el piso de margen de RN-31, igual que la oferta por categoría.
Leelo si vas a tocar cuándo un renglón recibe el descuento, cómo se calcula el total, el aviso de la caja o la
devolución. El tipo general está en [ofertas](ofertas.md); el cálculo del ticket, en [El ticket](pos-ticket.md); el
quién participa de categoría, en [ofertas por categoría](ofertas-categoria.md). Las decisiones, en
[ADR 0156](../../decisiones/0156-oferta-por-monto-marcas-al-cargar-y-devolucion-recalculada.md).

## Para qué está

| Quiero cambiar | Dónde |
| :--- | :--- |
| Qué renglón recibe el descuento (marca al cargar, exclusiones) | Este, «Quién participa»; `pos/servicio/ofertas.go` (`marcarMonto`) y `ofertas/servicio/monto.go` (`ParticipaEnMonto`) |
| El cálculo del total: base, reparto, dos montos, renglón único | `pos/dominio/ofertas_monto.go` (`AplicarMonto`) |
| El descuento a mano que compite, la pausa y su rechazo | `pos/dominio/ofertas_monto.go` (`descuentoAMano`) y este, «Cómo la ve la caja» |
| La devolución parcial o total | `pos/dominio/devolucion_monto.go` y este, «Devolución» |
| El aviso «Le faltan…» y su porcentaje | `pos/dominio/ofertas_monto.go` (`AvisoMonto`), `pos/servicio/ofertas.go` (`ConAvisoMonto`); llave `oferta_monto_aviso_pb` en `config/features.json` |
| El ejemplo «Ganás con este ticket» y «Cómo le fue» | `ofertas/dominio/ejemplo_monto.go`, `ofertas/servicio/monto.go`, `pos/servicio/monto_ventas.go` |

## Qué hace

Al armar una oferta en «Por monto» elegís el importe mínimo, el porcentaje (de 0,01 % a 99,99 %), el margen mínimo, la
vigencia y los días. Solo el Dueño la arma, en la PC. Un producto **participa** si tiene costo real cargado y, con el
descuento, conserva el margen mínimo y no queda bajo el costo después de la comisión más alta cargada. Los demás quedan
afuera con su motivo, como en categoría.

En la caja, al final del ticket, se arma el descuento: la base es lo que llega al importe mínimo; los renglones que
reciben son los que participan y no tienen otra oferta ni descuento propio. El descuento se guarda como un `AJUSTE` por
renglón, con la regla de la venta. Al cliente le sale **un solo renglón** («Descuento 5 % por llevar $30.000 o más» /
«sobre $22.950»).

## Quién participa

El universo son todos los productos activos: `ParticipaEnMonto` (`ofertas/servicio/monto.go`) mira **un** producto, con
su fila vigente, costo y comisión de hoy. Los motivos de afuera son los de categoría, más «De precio libre» y «Producto
nuevo» (no participa hasta que el Dueño lo acepta con «Sumarlo»). La lista (`ordenarPorVentas`) pone arriba los que esperan
«Sumarlo» (en categoría van al final), después los salidos, el último primero, y el resto por lo vendido en 30 días.

La marca se fija **al cargar** el producto en el ticket (decisión 34). `marcarMonto` (`pos/servicio/ofertas.go`) se llama
desde cada camino que carga un producto (escaneo, botón o búsqueda, pesable, `+` y alta rápida). Con una sola oferta
`MONTO` vigente, la caja consulta un producto; sin ninguna, no consulta nada.

No se marcan, y por eso no reciben el descuento (aunque sí sumen para llegar al importe):

- un pack, un importe libre, un renglón sin costo real, una etiqueta con importe impreso;
- un pesable cargado por importe tecleado (RN-18). El pesable **por gramos** sí.

`AgregarProducto` junta unidades solo si el producto y el renglón tienen las mismas marcas. Una unidad de un producto que
salió de la oferta va en otro renglón.

## Cuándo se fija y cuándo sale

- **Al cargar, no después.** Un renglón que se cargó marcado conserva su marca aunque el producto salga de la oferta. Un
  renglón cargado antes de que la oferta empiece o antes de «Sumarlo» no recibe el descuento (D5).
- **Oferta terminada o apagada con el ticket abierto (decisión 36).** Un renglón que tiene marca y alguna vez tuvo un
  `AJUSTE` de esa oferta lo conserva mientras el ticket llegue al monto. Un renglón nuevo no lo recibe. Las filas
  anuladas quedan en la base, así que si la oferta vuelve a subir, el renglón lo recupera.
- **«Sumarlo».** Acepta el producto: se evalúa de nuevo dentro de la transacción y se audita `OFERTA_PRODUCTO_ACEPTADO`
  (RN-21). Las líneas que ya estaban cargadas no cambian; lo nuevo que se cargue sí.
- **Costo que baja o sube.** Si el producto deja de cumplir, sale de la oferta en la misma transacción del cambio, como
  en categoría (`revisarParticipantes`). Lo que ya está en un ticket no cambia.

## Cómo la ve la caja

`AplicarMonto` (`pos/dominio/ofertas_monto.go`) es el **paso final** de `AplicarOfertas`. Las ofertas `MONTO` se separan al
entrar; las demás corren igual que antes. Sin una `MONTO` en la lista ni en el ticket, el resultado es idéntico al de
antes (`TestVectoresTicket_RF95` no cambia).

- **Base (RN-18):** suma de los renglones `PRODUCTO`, `PESABLE` y `GENERICO`, más los `AJUSTE` de otras ofertas y los
  descuentos a mano por renglón. No cuentan señas, envases, recargos, el descuento a mano al total ni este descuento. Se
  alcanza con base ≥ importe mínimo. Un centavo menos no alcanza.
- **Reciben:** los renglones marcados sin otra oferta ni descuento propio. «Otra oferta» es: precio de oferta puesto en el
  renglón, un `AJUSTE` de otra oferta, o ser disparador de una venta cruzada que está descontando (D4). Va por renglón
  entero: si 2 de 3 unidades entraron en «2 por», la tercera no recibe.
- **Importe:** `DescuentoTruncado` por unidad y por unidades (o sobre el importe, si es por gramos). Un `AJUSTE` por renglón,
  con `monto_minimo_centavos` y `monto_descuento_pb` copiados de la oferta en ese momento.
- **Dos montos:** vale el que más descuenta; empate, el más reciente (`masReciente`).
- **Renglón único:** `RenglonesConOfertas` junta los `AJUSTE` de `MONTO` en uno, al final, con el texto que sale de la regla
  guardada (no del título). El visor ya suma los ajustes y no cambia.
- **Descuento a mano al total (decisión 35, CP-137):** se comparan el de mano y el de monto; vale el que más le conviene al
  cliente, y empate, el de monto. El que pierde no suma: el de monto se anula y los de mano que pierden pasan a
  `en_pausa = 1`, en 0, con su importe guardado en `precio_unitario_centavos`. Cuando el de monto cae, vuelven. Si al volver
  el ticket queda en $0 o menos, la acción se rechaza, como hoy.
- **Descuento a mano nuevo:** la previa (`POST /api/caja/ticket/ajustes/previa`) dice `vale: "MANO"`, `"MONTO"` o `null`. Si
  el de mano haría pagar más al cliente, se rechaza con «Con ese descuento el cliente pagaría más: pierde el descuento por
  monto.» (D2). Un recargo no se compara: se calcula sobre el total ya con el descuento ganador.
- **Cobro abierto:** nada recalcula fuera de `EnCurso`. El descuento queda fijo desde que se abre el cobro.
- **Aviso (RF-84):** `AvisoMonto` sale con la base entre `oferta_monto_aviso_pb` (9000 = 90 %) y el importe, oferta vigente,
  y solo si el descuento que daría el ticket es mayor que 0 y le gana al descuento a mano. Usa el **ahorro neto** (decisión
  74). Entre cruzada, «falta una» y monto, gana el que más ahorra. «No, gracias» usa el `omitir` de la caja y calla en ese
  ticket. Al aplicarse, si se había mostrado, la pantalla marca `aceptado`.

## Devolución

`devolucion_monto.go` corre solo si la venta tiene un `AJUSTE` con regla. Si no, corre el código de antes. Por renglón:
`V` es lo pagado (con su parte de los ajustes al total), `D` su descuento por monto, `W = V + D`.

- **Llega al importe de la venta:** se devuelve lo de siempre (`acum(V)` nuevo menos el previo).
- **No llega:** `a devolver = total − conservado − ya devuelto`, donde `conservado` es lo que queda valiendo su precio menos
  el descuento ya no aplicado. Así el descuento se descuenta una sola vez (CP-144: 31.250 − 20.000 − 0 = $11.250).
- **Total, o todo lo que queda:** el remanente exacto. El importe por renglón suma exacto con `dinero.Prorratear` en la
  devolución que pierde el descuento.
- **Sin plata:** `409 sin_plata_para_devolver`, sin escribir nada.
- **Idempotencia:** la misma `clave_solicitud`; el importe se recalcula dentro de la transacción. La nota de crédito usa
  ese importe y el acumulado termina en el total: no supera la factura (`fiscal` no cambia; `fiscal/servicio/nota_credito_previa.go`
  sirve la previa sin pedir elegir factura cuando hay varias).
- **Previa:** `POST /api/ventas/{id}/devoluciones/previa` responde el importe, lo pagado, el descuento que se pierde, el
  reparto por medio (`medios`, primero efectivo, editable en pantalla) y `nota_credito`. No escribe ni audita. Acepta
  `tramos`.
- **Tope de PIN (RN-21, decisión 76):** la devolución que pasa la mitad de la venta pide PIN. Lo que se mide es el mayor
  entre lo que sale y lo pagado por lo que se trae (`medidaPermiso` en `pos/servicio/devolucion.go`).
- `controlarDevolucionConOferta` saltea `MONTO`: la pantalla no repite la cuenta, pide la previa.

## Lecturas

- **«Cómo le fue»** (`GET /api/ofertas/{id}/resultado`): `ResumenPorMonto` (`pos/servicio/monto_ventas.go`) cuenta por día los
  tickets que llegan al importe y cuánto descontó, contra el período anterior igual. Es **una consulta agregada sin tope**
  (`pos/adaptadores/sqlite/monto_ventas.go`); no lee ticket por ticket.
- **«Ganás con este ticket de ejemplo»** (`ejemplo` de la ficha): `UltimaVentaDeMonto` trae el último ticket real que llega
  al importe; `ArmarEjemplo` (`ofertas/dominio/ejemplo_monto.go`) lo arma con el costo de ese día y los participantes de
  hoy. Sin ticket real, no se muestra nada: no se inventa un ejemplo. No tiene datos del cliente.
## Carteles y WhatsApp

Modelo propio `monto` en 80 mm, A4 y A4 de a 2 (`frontend/src/components/carteles/moldes/`): «5 % MENOS» / «llevando $30.000
o más» / «en productos participantes» y la vigencia. **Sin precios por producto.** Sin participantes, sale «Sacá el cartel»,
como en categoría. Texto de WhatsApp: «• *5 % menos* llevando $30.000 o más, en productos participantes». Ver
[Carteles](ofertas-carteles.md).

## Rutas y contrato

Todas solo del Dueño, salvo las de caja y devolución (`shared/permisos/rutas.go`). Lo que cambia en las existentes: `POST
/api/ofertas` y `PUT /api/ofertas/{id}` aceptan `"tipo":"MONTO"` con `monto_minimo_centavos`; `simular` devuelve
`participantes` y `ejemplo`; el detalle trae `participantes.por_motivo` y `comision`; la lista suma `monto_minimo_centavos`
(null en los demás tipos).

| Ruta | Para qué | Cambio |
| :--- | :--- | :--- |
| `POST /api/ventas/{id}/devoluciones/previa` | Cuánto vuelve, por medio, y si sale nota de crédito | **Nueva.** Cajero y Dueño; no escribe |
| `POST /api/ventas/{id}/devoluciones` | Devolución | Suma `409 sin_plata_para_devolver` |
| `GET /api/ventas/{id}` y el ticket | Lo que ve la caja | Suman `descuento_monto` (`{oferta_id, descuento_pb, monto_minimo_centavos, base_centavos, importe_centavos}` o null) y `descuentos_en_pausa` |
| `POST /api/caja/ticket/ajustes/previa` | Descuento o recargo | Suma `vale` y `descuento_monto_centavos`; `400` si pagaría más |
| `GET /api/caja/ofertas/aviso` | El aviso | Suma `tipo: "MONTO"`, `falta_centavos` y `texto` |
| `POST /api/caja/ofertas/aviso/{mostrado,aceptado}` | Registrar el aviso | Acepta `MONTO` |

Errores de guardar: `400 datos_invalidos` con `campo` (`monto_minimo_centavos`: «Escribí desde qué importe vale.»; o
`descuento_pb`), `409 sin_participantes` («Ningún producto llega a tu margen con ese descuento.») y `409
oferta_con_ventas`. Sin eventos de WebSocket nuevos.

## Tablas

- `oferta.monto_minimo_centavos`: vale solo en `MONTO` (`CHECK` en la 0150).
- `item_venta.monto_minimo_centavos` y `monto_descuento_pb`: la regla de la venta. Las dos `NULL` o las dos con valor, solo
  en un `AJUSTE` con oferta. Trigger `item_venta_regla_monto_fija`: no cambian nunca.
- `item_venta.en_pausa`: 0 o 1; solo un `AJUSTE` de a mano sin oferta, en 0. Cambia solo con la venta `EnCurso`.
- `item_venta_monto` (`item_venta_id`, `oferta_id`, `created_at`): la marca por renglón. **De solo agregado**: triggers
  contra `UPDATE`, `DELETE` y reemplazo, y otro que exige una oferta `MONTO`.

Las ventas anteriores a la 0150 tienen NULL, 0 y sin marcas: siguen por el código de antes, con importe idéntico. Lista
completa: `grep 'item_venta_monto' docs/sistema/generado/tablas.md`.

## Copia para el celular

`ParaCopia` (`ofertas/servicio/caja.go`) y `ofertas/adaptadores/http/copia.go` mandan el tipo en `no_aplican` (RF-95). Encargado, celular y asistente no lo arman (RN-30).

## Reglas que no se rompen

- Centavos y puntos básicos. El redondeo vive solo en `shared/dinero` (`DescuentoTruncado`). `.claude/rules/dinero.md`.
- La regla de la venta (importe mínimo y porcentaje) se guarda en cada `AJUSTE` y no cambia. Una oferta editada o terminada
  no altera una venta hecha.
- La devolución se calcula en el servidor, nunca en la pantalla. El descuento perdido se descuenta una sola vez.
- Ningún camino mete un producto que no cumple, con PIN o sin él. Nada se vende bajo el margen (RN-31).
- Auditoría de «Sumarlo» en la misma transacción (RN-21). Las tablas de registro no se borran.
- La caja no recibe motivos, costos ni márgenes, y el Cajero no ve la lista de afuera.

## Trampas

- **La marca no se recalcula.** Un renglón cargado sin marca no recibe el descuento aunque después el producto entre en la
  oferta. Es la decisión 34: no perder plata. Una prueba por cada camino de carga.
- **Pesable por importe tecleado.** Suma para llegar al importe, pero no recibe el descuento (D1). Un cliente que lo pide
  puede preguntar por qué no le baja; el aviso le dice cuánto falta.
- **El recargo a mano se calcula sobre el total ya con el descuento ganador** y no cuenta para el importe mínimo.
- **«aceptado» del aviso** no se recuerda si se recarga la pantalla antes de aplicarlo (límite conocido, `docs/ideas.md`).
- **`/resultado` tarda unos 5 s con 50.000 ventas que tienen descuento**, por `RentabilidadOferta`, común a todos los tipos
  (`docs/ideas.md`).

## Pruebas que lo cuidan

- Dominio: `pos/dominio/ofertas_monto_test.go` (CP-136, CP-145, base justa, renglones que no reciben, pausa, aviso),
  `pos/dominio/devolucion_monto_test.go` (CP-144, propiedad al azar sobre 481.836 devoluciones, pago mixto, sin plata),
  `ofertas/dominio/oferta_monto_test.go`, `oferta_monto_cartel_test.go`, `participantes_monto_test.go`, y
  `pos/dominio/ofertas_todas_las_combinaciones_test.go` (compara contra todas las combinaciones).
- Servicio y adaptadores: `ofertas/servicio/monto.go` con su medición de 1.300 productos; `pos/adaptadores/sqlite/monto_ventas.go`
  («Cómo le fue» con 50.000 ventas).
- Integración: `backend/cmd/server/monto_test.go`, `monto_caja_test.go` (CP-136, CP-137 y el aviso por la API),
  `monto_devolucion_test.go` (CP-144 y la previa), `monto_previa_mixta_test.go` (dos medios y nota de crédito),
  `monto_cartel_test.go` y `monto_arreglos_test.go` (cada camino de la marca, recuperar, deshacer y la oferta que cambia);
  `backend/migrations/oferta_monto_test.go` (`CHECK`, triggers y solo agregado); `compras_ia/adaptadores/ofertas/monto_test.go`.
- Pantalla: `frontend/src/lib/ofertaMonto.test.ts`, `ticketMonto.test.ts`, `devolucionMonto.test.ts`, `publicacionMonto.test.ts`,
  `components/carteles/cartelMonto.test.ts`, `celular/lib/monto.test.ts`, y `frontend/e2e/oferta-monto.spec.ts`.
