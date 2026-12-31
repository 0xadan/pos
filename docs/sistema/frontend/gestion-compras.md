# Gestión: compras

La pantalla `#/compras`: cargar una compra a mano o desde la foto de la boleta, comparar listas de proveedores, reponer y
anotar pagos. Solo la ve el Dueño. Leelo para cambiar cualquiera de sus subpantallas. El recorrido de una boleta está en
[compra con boleta](../flujos/compra-con-boleta.md); el PIN y `Esc`, en [lo común](gestion-comun.md). Las rutas cortas
cuelgan de `frontend/src/`.

## Quién manda

`views/Compras.svelte` elige la subpantalla y reparte el lector (`destinoLectura`, en `lib/compra.ts`; no es la función
del mismo nombre de la caja). A diferencia del resto de Gestión, lo que se está cargando vive en stores y **sobrevive a
salir de la pantalla**:

| Store | Qué guarda | Hasta cuándo |
| :--- | :--- | :--- |
| `compraEnCurso` (`stores/compra.svelte.ts`) | El borrador de la compra a mano y su clave | Se guarda o se descarta |
| `boletaEnCurso` (`stores/boleta.svelte.ts`) | La foto, la lectura y lo corregido | Se confirma, se descarta, o se lee o abre otra boleta |
| `listaEnCurso` (`stores/lista.svelte.ts`) | Lo mismo, para una lista de precios | Se guarda, se descarta o se lee otra |
| `compraGuardada` (`stores/compra.svelte.ts`) | Los avisos de la compra recién guardada, como los costos que subieron | Se pasa por otra subpantalla de Compras |
| `compraPrecargada` (`stores/compra.svelte.ts`) | Una compra que otra pantalla deja armada | La toma el formulario, una vez. Si ya había renglones cargados, pregunta |

Nada de esto está en el navegador: al recargar se pierde lo escrito o corregido. Al salir se pierde además el producto
que se estaba agregando en `FormCompra`, porque es estado del componente. Una boleta ya leída se puede volver a abrir
durante 24 horas sin gastar otra lectura; una lista, no.

## Las pantallas

Los componentes son de `components/compras/`. Todas llevan arriba las pestañas de `ComprasTabs`; en los pedidos las
pone `PedidosPantalla`.

| Dirección | Componentes | Rutas y `lib/` | Lámina |
| :--- | :--- | :--- | :--- |
| `#/compras`, `/<id>` | `ListaCompras`, `DetalleCompra`, `AlertasCosto` | `/api/compras…`: `comprasApi`, `comprasVista` | Q-Compras, Q-Detalle |
| `/nueva` | `FormCompra` | `compra`, `impuestosBoleta`, `costoVista` | Q-Cargar-compra, Q-Factura-repetida |
| `/boleta`, `/boleta/lectura/<id>` | `LeerBoleta`, `RevisionBoleta`, `CompraDeBoleta` | `/api/compras/boleta/…`: `boletaApi`, `boleta` | Q-Boleta-* |
| `/listas`, `/listas/subir` | `ListasCorredores`, `SubirLista`, `RevisionLista` | `/api/compras/listas/…`: `listasApi`, `lista` | Q-Listas-de-precios, Q-Lista-revisar |
| `/proveedores…` | `Proveedores`, `FichaProveedorPanel` | `/api/proveedores…`: `proveedores`, `proveedorFicha` | Q-Proveedores |
| `/reposicion` | `reposicion/ReposicionLista` | `/api/reposicion…`: `reposicionApi`, `reposicionVista` | Q-Reposicion |
| `/reposicion/pedidos…` | `reposicion/PedidoBorrador`, `PedidoEnviado`, `PedidoNuevo`; en una compra encargada, `ModalMandarCompra`, `TablaEncargo` y `PanelEncargo` | `/api/pedidos…`: `reposicionApi`, `agendaApi`, `guardadoBorrador`, `encargo`, `recepcion` | Q-Pedido-borrador, Q-Pedido-enviado; las de `propuestas-2026-12-30-compra-encargada` y `propuestas-2026-12-31-recepcion` |
| `/reposicion/agenda…` | `agenda/Agenda`, `PagosCerrados`, `ModalPagoNuevo` | `/api/pagos-pendientes…`: `agendaApi` | Q-Pagos, Q-Pago-marcar-y-anotar |

`/boleta/lectura/<id>` abre una boleta ya leída. Llevan ahí el Asistente y «Abrir esa lectura», cuando la foto se repite.

La «agenda» del código es la lista de pagos pendientes a proveedores. En la pantalla se llama «Pagos», y sus avisos
están en `pagosAvisos`.

Documentos del servidor: [stock y compras](../modulos/catalogo-stock-y-compras.md), [proveedores y
pedidos](../modulos/catalogo-proveedores.md) y [boletas y listas](../modulos/compras_ia-lecturas.md).

## Lo que se comparte

- La compra a mano y la de boleta usan los mismos `PagoDeCompra`, `VenceDeCompra`, `SelectorPedido` y
  `FranjaImpuestos` (en `components/costo/`).
- `BuscarProducto` (en `reposicion/`), `ModalElegirProducto`, `PanelArchivo` y `EsperaLectura` ya resuelven elegir un
  producto, subir un archivo y esperar a la IA.
- Para abrir una compra con datos desde otro lado: `precargarCompra` y navegar. Así lo hacen «Llegó» en un pedido,
  «Corregir» una compra y la ficha del proveedor.
- `stores/pagosAvisos.svelte.ts` alimenta el menú, la pestaña «Pagos», Hoy y la caja. Lo que cambia un pago lo
  tiene que recargar; guardar una compra que queda a pagar todavía no lo hace.

## Trampas

- **La clave de solicitud nace con el borrador** y hace que repetir el envío devuelva la misma compra. No la cambies al
  reintentar. En la compra a mano cambia solo si el Dueño elige guardarla como nueva. Que una misma lectura no se
  cargue dos veces lo controla además el servidor (`boleta_ya_cargada`).
- **Cada lectura gasta del tope diario.** Ninguna se repite sola, ni ante un error.
- **`LeerBoleta` tiene dos efectos con `untrack`** (leer un dato sin quedar pendiente de él). El de la dirección
  depende solo del número de lectura. Si dependiera del store, al vaciarlo volvería a pedirla.
- **El servidor calcula las alertas de costo pero no las guarda.** Se ven solo en la compra recién guardada. Si la
  respuesta se perdió y se repitió el envío, se arman con la vista previa.
- **En «Precios para revisar», el margen sigue al precio escrito** (`margenConPrecio`, `lib/costoVista.ts`), también si da
  pérdida. No frena: un precio escrito a mano se aplica tal cual.
- **Elegir otro proveedor borra el pedido elegido.** Por eso la compra precargada pone el pedido después de `tick()`,
  que espera a que la pantalla termine de actualizarse.
- **Un importe escrito se lee con `centavosDeCampo`** (`lib/formProducto.ts`), que entiende el punto de miles;
  `parsearCentavos` lo rechaza.
- **`FormCompra` no guarda con un producto a medio agregar.** Leer otro código descarta ese producto.
- **Una compra recién guardada cierra sola su pedido** si llegó todo (`cerrarSiLlegoTodo`, en `DetalleCompra`). Abrir
  después una compra vieja no lo cierra.
- **«Corregir» anula la compra**, después de tener lista la nueva. Si el Dueño no la guarda, queda solo la anulada.
  Los porcentajes de impuestos no se guardan: `deducirImpuestos` (`lib/compraPrecargada.ts`) los saca de los importes. Si
  no cierran con todos los renglones, quedan los costos finales y el aviso lo dice.
- **Una compra encargada (RF-78) es un pedido enviado.** `PedidoEnviado` pide el encargo si `pedido.encargado`, y lo
  vuelve a pedir cada 15 segundos mientras siga enviado (las fotos llegan después de «Terminé»). «Llegó» lo pide de nuevo
  y carga lo respondido con el precio que se pagó (`compraDesdeEncargo`); si nadie respondió todavía, lo pedido. Va un
  renglón por producto: a más de un precio, el promedio (con bultos distintos, por unidad).
- **Lo recibido con el celular (RF-98)** se ve en `PedidoEnviado`: la columna «Llegó» o, si el pedido ya tiene compras, «Con el
  celular» en `ComparacionPedido`; y las fotos en `FotosRemito`. «Llegó: cargar la compra» lo vuelve a leer y carga eso con el
  último costo (`compraDesdeRecepcion`); si no se puede leer, no abre la compra con lo pedido.
- **«Leer la boleta» de una compra encargada no lee nada:** `prepararBoleta` (`stores/boleta.svelte.ts`) deja la foto, el
  proveedor y el pedido puestos, y se manda desde `LeerBoleta`. No pisa una boleta sin terminar. El pedido viaja con la
  foto: otra foto lo pierde.
- **`DiferenciasEncargo` compara la boleta con lo que anotó quien compró** (`diferenciasConBoleta`, `lib/encargo.ts`), solo con
  los renglones tildados. Avisa y no frena el guardado.
- **Reposición mira cada proveedor desde su última compra**, si no se eligen días: los de cada grupo vienen en `dias`.
- **El borrador del pedido se guarda solo**, 400 ms después del último cambio y de a un envío
  (`lib/guardadoBorrador.ts`).
- **La ficha del proveedor se arma de nuevo cuando cambia alguno de sus datos.** La lista de esos datos está en el
  `{#key}` de `Proveedores.svelte`: un campo nuevo va también ahí. Pregunta por cambios sin guardar, igual que el
  producto nuevo que se crea desde una compra; la compra, no.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato de la compra | `lib/compra.ts` (borrador y pedido) y `FormCompra`; si también vale para la boleta, `lib/boleta.ts` |
| Qué se marca para revisar en una boleta | `lib/boleta.ts` (`motivosVigentes`, `bloqueada`), a partir de los motivos que manda el servidor; los textos, `lib/boletaVista.ts` |
| Cuánto conviene pedir | El servidor; la pantalla solo lo muestra (`lib/reposicionVista.ts`) |

## Pruebas que lo cuidan

- Vitest: `lib/compra.test.ts`, `lib/compraPrecargada.test.ts`, `lib/boleta.test.ts`, `lib/lista.test.ts`,
  `lib/reposicionVista.test.ts`, `lib/encargo.test.ts`, `lib/guardadoBorrador.test.ts`, `lib/agendaVista.test.ts`;
  `stores/compra.svelte.test.ts`, `stores/boleta.svelte.test.ts`, `stores/boletaImpuestos.svelte.test.ts` y
  `stores/lista.svelte.test.ts`; y los de `components/compras/`.
- `frontend/e2e/`: `compras*.spec.ts`, `compra-encargada.spec.ts`, `gestion-diseno-b.spec.ts`, `se-acabo.spec.ts` y `asistente-borradores.spec.ts`.
