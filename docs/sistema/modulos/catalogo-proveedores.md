# catalogo: proveedores y pedidos

A quién se le compra, qué hay que reponer, el pedido que se manda, los pagos que vencen y las listas de precios. Leelo
si vas a tocar Compras › Agenda, Reposición, Proveedores o Listas. La compra en sí está en [Stock y
compras](catalogo-stock-y-compras.md); las tablas, en [Datos](../datos/stock-y-compras.md). El índice está en
[catalogo](catalogo.md). Las rutas cortas (`catalogo/…`) cuelgan de `backend/internal/`.

## Para qué está

Son herramientas para organizarse. **Ninguna mueve plata de la caja, cambia un costo ni toca el stock.** Todo funciona
sin internet, menos leer una lista de precios, que usa IA. Las pantallas son solo del Dueño.

## Servicios principales

En `backend/internal/catalogo/servicio/`: `proveedores.go`, `reposicion.go` (la lista y los pedidos), `faltantes.go`,
`agenda.go` (comparar un pedido con lo recibido, y los pagos) y `listas.go`.

## Reposición

`Reposicion` arma una lista por proveedor con lo que se vendió en los últimos días: 7 si no se pide otra cosa, hasta 90.
Con un proveedor elegido y sin días, mira desde el día de la última compra sin anular a ese proveedor (RF-18). Con
`desde=ultima_compra` lo hace con todos a la vez (`ReposicionDesdeCompras`), y cada grupo dice sus `dias`.
La cantidad sugerida sale así:

1. lo vendido en ese tiempo, sin las devoluciones;
2. si controla stock y quedó en «Avisar con» o menos, al menos lo que falta para llegar;
3. si lo anterior dio cero pero alguien anotó «Se acabó» o «Queda poco», uno;
4. redondeado para arriba a packs completos.

Es una sugerencia sin memoria: no descuenta lo que ya se pidió. Los productos sin proveedor salen aparte.
Cada renglón trae su motivo (se acabó, queda poco o lo que se vende) y el pedido lo guarda.

## «Se acabó» y «Queda poco»

Es una marca para no olvidarse de pedir algo, aunque no se haya vendido. Se anota con el buscador de Reposición; antes
estaba en la caja y el Dueño la sacó de ahí (propuesta 0147). La API todavía se la acepta a cualquier operador, sin
PIN ni turno. El producto pasa a encabezar Reposición. Si ya estaba anotado, devuelve esa misma marca. Deja de valer
cuando se la quita, cuando entra una compra del producto o a los 30 días. Vale un solo nivel a la vez (`ACABADO` o
`POCO`): anotar el otro reemplaza la marca. Sin nivel, es «Se acabó».

## Pedidos

Un pedido empieza en `BORRADOR`, donde se cambia y se descarta libremente. Al enviarlo, `EnviarPedido` **congela el
texto**, los costos y el total: lo que se vea después es lo que se mandó, aunque cambien los precios. Enviarlo no manda
nada solo: la pantalla abre WhatsApp con el texto o lo copia.

Al cargar la compra, **el servidor no cierra el pedido; lo hace la pantalla**, si llegó todo (`cerrarSiLlegoTodo`,
`frontend/src/components/compras/DetalleCompra.svelte`). Si falta algo, queda abierto y se marca recibido a mano.
Cambiarle el pedido a una compra sí lo resuelve el servidor: puede cerrar el nuevo o reabrir el viejo
(`CambiarPedidoCompra`). Con compras vigentes no se puede anular.

**Compra encargada** (RF-78, RN-27, [ADR 0152](../../decisiones/0152-compra-encargada.md), `catalogo/servicio/encargo.go`):
`EncargarPedido` manda un borrador al celular de quien compra, con un tope, el efectivo que se lleva y desde qué aumento
consultar (1 a 100 %). El pedido queda `ENVIADO`, sin medio ni contacto. Quien compra baja lo suyo con `MisCompras` y
responde por la cola de anotaciones (`COMPRA_RESPUESTA`, `COMPRA_TERMINADA`). «Lo llevé» es la cantidad pedida; un
pesable admite también más, el peso real. Un reemplazo va en bultos enteros si es normal y sin bulto si es pesable.
Nada de eso mueve la caja, el stock, los costos ni los
precios: eso pasa al cargar la compra. Pantallas: [celular](../frontend/celular-compras.md) (hacer la compra y mandarla)
y [PC](../frontend/gestion-compras.md) (mandarla, seguirla y ver la rendición).

**Recepción con el celular** (RF-98, `catalogo/servicio/recepcion.go`): el Dueño anota qué llegó de un pedido `ENVIADO` que no
sea una compra encargada. `RecibirPedido` pide una respuesta por cada renglón que falta (`PorRecibir`: lo pedido menos lo
comprado); si el pedido cambió en el medio, da `recepcion_cambio`. No mueve stock, costos ni el estado. `SinCargar` dice si
la última todavía vale: deja de valer al cargar una compra del pedido o al unirle una, y vuelve si esa compra se anula o se
separa. Pantallas: [celular](../frontend/celular-compras.md) (recibir) y [PC](../frontend/gestion-compras.md) (verla y cargar
la compra).

`Comparacion` muestra lo pedido contra la suma de todas las compras unidas al pedido.

## Pagos pendientes

La agenda dice qué vence y cuándo. Un pago nace de dos maneras: anotado a mano, o junto con una compra que quedó a
pagar.

- **Marcar pagado no saca plata de la caja.** Si se pagó con efectivo del cajón, eso se registra aparte, en la caja.
- Uno que se repite todos los meses crea el del mes siguiente al marcarlo pagado. Anularlo corta la repetición.
- `ReabrirPago` no modifica el pagado: crea otro que lo reemplaza, y queda auditado. No se puede si la compra está
  anulada.
- El alta lleva `clave_solicitud`. Además, si ya hay uno igual del mismo proveedor, pregunta antes.
- Los que vencieron, o vencen hoy o mañana, salen en los avisos (`AvisosPagos`).

## Listas de precios

El Dueño sube la lista de un corredor, `compras_ia` la lee, él la revisa y acá se guarda lo confirmado
(`GuardarListaProveedor`). **Una cotización nunca es un costo**: cargar una lista no toca ningún producto. El
costo cambia recién con la compra.

Cada lectura se guarda una sola vez (`ListaToken`) y cada pedido lleva su clave. Para comparar, `CompararListas` toma la
última cotización de cada proveedor activo y la pasa a costo por unidad. Si hay más de 500 productos, corta y avisa.

**Costo visto** (RF-42, [ADR 0150](../../decisiones/0150-costo-visto-y-calculadora-de-pack.md)): lo que el Dueño guarda con la
calculadora de pack del celular (`GuardarCostoVisto`, `POST /api/celular/costos-vistos`). Es una carga de un solo producto,
con la fecha de hoy y el precio final. Entra en la comparación; en «Listas cargadas», no.

**Lo anotado sin conexión** (RN-29, [ADR 0151](../../decisiones/0151-anotar-sin-conexion.md)): `SubirAnotaciones`
(`catalogo/servicio/anotaciones.go`, `POST /api/celular/anotaciones`) aplica faltantes, etiquetas, costos vistos, notas del turno, controles de góndola y
respuestas de una compra encargada, cada una en su transacción con su clave. La nota la guarda `contabilidad`, conectada en `cmd/server` con `ConNotasTurno`.
La foto de un producto usa las mismas claves por su propia ruta; ver [Las fotos](catalogo-codigos-y-fotos.md#las-fotos).

## Trampas

- **El pedido viejo de una compra queda en la compra.** El vigente está en otra tabla; ver
  [Datos](../datos/stock-y-compras.md#compras).
- **Dar de baja un proveedor no toca sus productos**, que siguen apuntando a él, ni sus pagos: el pendiente
  sigue ahí, pero al pagarlo ya no se anota el del mes siguiente.
- **Pagos con clave `repite:` o `reabre:`** son del sistema; una clave de afuera con ese comienzo se rechaza.
- **`CrearPedido` no lleva clave**: repetirlo crea otro borrador. El que crea el asistente sí se controla: si hay un
  borrador de ese proveedor, no hace otro.
- **Casi nada de esto queda en la auditoría**, a propósito: no mueve plata. Reabrir un pago y cambiar el pedido de una
  compra, sí.

## Pruebas que lo cuidan

En `backend/internal/`:

- `catalogo/servicio/proveedores_test.go` y `listas_test.go`.
- `catalogo/dominio/reposicion_test.go`, `comparacion_pedido_test.go`, `pago_pendiente_test.go` y
  `pago_repite_test.go`.
- `catalogo/adaptadores/http/reposicion_test.go`, `recepcion_test.go`, `pagos_pendientes_test.go`,
  `pagos_reabrir_test.go` y `faltantes_test.go`.
- `catalogo/adaptadores/sqlite/reposicion_test.go`: qué se cuenta como vendido.

En `frontend/e2e/`: `compras-reposicion.spec.ts`, `compras-agenda.spec.ts`, `compras-listas.spec.ts` y
`se-acabo.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cómo se sugiere la cantidad | `Reposicion`, y las funciones `Sugerida…` de `catalogo/dominio/reposicion.go` y `faltante.go` |
| El texto del pedido | `catalogo/dominio/reposicion.go`. Los ya enviados no cambian |
| Un dato del proveedor | Migración, `catalogo/dominio/proveedor.go`, `proveedores.go` y `frontend/src/components/compras/Proveedores.svelte` |
| Cuándo avisa un vencimiento | `AvisosPagos` (`catalogo/dominio/pago_pendiente.go`) |
| La pantalla | `frontend/src/components/compras/agenda/` y `reposicion/` |
| Por qué se decidió así | `docs/decisiones/0064-reposicion-pedidos-proveedor.md`, `0067-listas-corredores-ia.md`, `0069-agenda-proveedores-pagos-pendientes.md`, `0091-reabrir-pago-de-la-agenda.md` y `0118-se-acabo.md` |

## Pedidos y proveedores desde el celular (T-AND1-04, ADR 0147)

- `GET /api/celular/proveedores` devuelve `{id, nombre}` de los activos, por nombre.
- Pedidos en borrador desde el celular: `GET`, `POST`, `PUT` y `POST .../descartar` en `/api/celular/pedidos`. Crear pide una `clave_solicitud`. Editar conserva si incluye costos. El proveedor no cambia al editar. Sin costos en el celular del Encargado.
- Un pedido enviado no se edita: 409 `pedido_no_editable`. Ver [stock y compras](../datos/stock-y-compras.md#borradores-de-pedidos-desde-el-celular-t-and1-04-adr-0147).
