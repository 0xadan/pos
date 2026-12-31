# La ventana de cobro y las esperas

Cómo se arma un cobro en la pantalla, qué pasa mientras se espera a Mercado Pago y cómo se cobra una deuda. Leelo antes
de tocar `ModalCobro`, `ModalCobroCC` o cualquier `Espera*`. No repite qué hace el servidor: eso está en los flujos
[venta en efectivo](../flujos/venta-efectivo.md), [cobro mixto](../flujos/cobro-mixto.md), [QR](../flujos/cobro-qr.md),
[Point](../flujos/cobro-point.md), [transferencia](../flujos/cobro-transferencia.md), [tarjeta a
mano](../flujos/cobro-tarjeta-manual.md) y [cobro de cuenta](../flujos/cobro-de-cuenta.md).

Es la parte de la pantalla donde un error cuesta plata. La regla que la ordena: **ante la duda no se repite un cobro; se
lee qué pasó y se le dice al cajero.** Las rutas cortas cuelgan de `frontend/src/`.

## Quién manda en el cobro de una venta

| Qué | Dónde vive |
| :--- | :--- |
| Abrir, confirmar, respuestas perdidas, pasar a una espera y volver | `stores/cobroCaja.svelte.ts` |
| El cobro que Mercado Pago todavía no resolvió | `stores/cobroQR.svelte.ts` (también Point y transferencia) |
| Los pagos que el cajero va cargando | `components/ModalCobro.svelte`, en `tramos` |
| Esos mismos pagos mientras la ventana está cerrada (una espera, o ir a elegir el cliente del fiado) | `lib/planCobro.ts` |

`cobroQR` está fuera de la caja para no perder los avisos si el cajero se va a Gestión. Un «tramo» es un pago dentro del
cobro: una venta mixta tiene hasta cinco.

## Las piezas

- `components/ModalCobro.svelte`: la ventana. Muestra un pago por vez; los demás quedan anotados arriba.
- `components/cobro/Panel*.svelte`: el cuerpo de cada medio. `PieCobro`, `BandaCobro`, `MediosCobro`, `PagosAnotados`,
  `FacturaCobro`, `CobroReceptor` y `ElegirOpcion`: el resto. Solo dibujan.
- `EsperaQR`, `EsperaPoint` y `EsperaTransferencia`: no hablan con el servidor; avisan qué se tocó. La de transferencia
  maneja además cuál está elegida, con sus propias `↑`, `↓` y `Enter`. Comparten `components/cobro/MarcoEspera.svelte`
  y `components/cobro/EstadoEspera.svelte`.
- `components/cobro/VentanaTransferenciaRepetida.svelte` y `stores/transferenciaRepetida.svelte.ts`: «¿Es la misma
  transferencia?». Va encima del cobro o de la espera. `cobroCaja` espera la respuesta y después, si hace falta, el PIN;
  al cobrar una deuda lo hacen `flujoCobroCC` y `esperaCC`.
- Las cuentas están en `lib/`, sin pantalla: `cobro.ts` (validar), `repartoCobro.ts` (cuánto va a cada pago),
  `tramosCobro.ts` (armar lo que se manda), `fiscalCobro.ts` (rubros y datos del cliente), `cobroQR.ts` (qué botones y
  qué texto en cada estado) y `cobroCajaPuro.ts`.

Láminas: K-Efectivo, K-Transferencia, K-QR, K-Tarjeta-Point, K-Tarjeta-a-mano, K-Fiado, K-Mixto, K-Receptor, K-Negocio,
K-Rubro, K-Espera-*, K-Transferencia-repetida, K-Registrando y K-Sin-internet.

Rutas: `/api/caja/ticket/cobrar`, las `/api/caja/ticket/cobro-…` y `/api/cuentas-cobro`. Al abrir se pide además la
«aptitud» (`/api/caja/ticket/aptitud-cobro`): qué cuentas pueden facturar este ticket y qué dato falta. De dónde sale
está en [cuándo se factura](../modulos/fiscal-politica.md).

## Cómo se arma

1. Abre con Efectivo elegido. Lo recibido vacío quiere decir que pagó justo.
2. Al tocar otro medio, si el pago a la vista cubre todo, se cambia de medio. Si cubre una parte, queda anotado y el
   resto va con el medio nuevo. Lo cargado en un medio que salió del cobro se recuerda en memoria (`recordado` en
   `ModalCobro.svelte`, el cobro del ticket; el de deuda no lo hace): al volver a elegir ese medio vuelve con marca, cuotas, recargo, lote,
   cupón y lo recibido, y el monto se calcula de nuevo. No es un pago: muere con el cobro.
   En Tarjeta (`PanelTarjeta.svelte`), escribir un número con el foco en el grupo de cuotas elige esas cuotas; ← → no las
   cambian (ahí cambian de medio). Una lectura del lector no cambia las cuotas: el primer dígito se difiere hasta ver si
   llega una ráfaga (`crearDigitoDiferido`).
3. `confirmar()` hace según el paso: en una subpantalla (cuenta, receptor, negocio, rubro, devolución) `Enter` **acepta
   ese paso, no cobra**.
4. Si hay un pago por Mercado Pago, primero se revisan los demás y después se pide ese. La ventana se cierra, se abre la
   espera y lo anotado queda en `planCobro`.
5. Si ese pago cubría todo, la venta se cierra. Si quedaban otros, la ventana vuelve con lo anotado y **sigue sola una
   vez** (`seguirSolo`), salvo que falte algo que solo puede dar una persona.
6. Si el pago no entró, vuelve al cobro cuando había otro anotado o una parte ya cobrada. Si no, al ticket
   (`vuelveAlCobro`, en `lib/planCobro.ts`).

El PIN aparece dentro de la ventana en el fiado por encima del límite y al anotar que la devolución de una parte no
salió (`DevolucionesPartes`). En un cobro a mano de un Cajero, y al devolver las partes ya cobradas, lo pide la ventana
del PIN de la caja.

«Factura a nombre de…» abre la identificación del receptor (`identificar`) desde el cobro, sin salir de la ventana. Lo
fiscal se valida al abrir el cobro; ver [cuándo se factura](../modulos/fiscal-politica.md).

Salir de un cobro con plata ya cobrada pasa primero por una pregunta: «Devolver los $X y salir» (`preguntarDevolver`,
subvista `devolver`). La devolución se confirma solo con ese botón; `Enter` no la manda.

## Si se pierde la respuesta

`cobroCaja` no reintenta. Hay tres casos distintos:

- **No contesta.** A los 20 segundos el cajero puede tocar «Salir y revisar en Ventas» (`soltarCobro`). El pedido no se
  corta: puede terminar igual.
- **Se cortó la conexión** (`sin_conexion`). La ventana queda y un aviso manda a mirar en Ventas antes de cobrar de
  nuevo.
- **El servidor falló** (`error_interno`). `aclararFallo` relee el ticket. Solo si comprobó que sigue sin cobrar dice
  «No se cobró nada». Con tarjeta o transferencia a mano dice otra cosa, porque el cliente pudo haber pagado afuera.

El pedido lleva el número de la venta, para no cobrar otro ticket que haya quedado abierto. Está contado en [venta en
efectivo](../flujos/venta-efectivo.md) y probado en `stores/cobroSinRespuesta.test.ts` y `cobroFallo.test.ts`.

## Las esperas

La pantalla no le pregunta nada a Mercado Pago. El servidor consulta y avisa por WebSocket; `cobroQR` guarda el estado y
descarta una lectura que salió antes que el último aviso. `crearEfectos`, en `cobroCaja`, mira ese estado y decide **una
sola vez por cambio** si suena, cierra, vuelve al cobro o deja un aviso.

Los botones salen del estado del intento (`botonesDe`, en `lib/cobroQR.ts`), no de la ventana. En la transferencia, dos
detalles: con varias del mismo monto nunca se elige sola, y `Esc` pide confirmar con un segundo `Esc`.

En la deuda (`ModalCobroCC`), «Cancelar el cobro» de una transferencia en espera se toca dos veces: la primera muestra
`AVISO_CANCELAR_ESPERA_CC` («Si el cliente ya transfirió…»). `Esc` y la ✕ no cancelan una transferencia: la búsqueda sigue
y la caja avisa cuando llega. El QR de la deuda se cancela con un solo toque, y `Esc` o la ✕ también lo cancelan.

## Cobrar una deuda (`Alt+W` y Clientes)

`components/ModalCobroCC.svelte` es **la misma ventana** en la caja y en la ficha del cliente
(`components/clientes/ModalCobroCuenta.svelte` la envuelve y atiende `Enter` y `Esc`, que en la caja reparte `CajaPC`).
Tres stores, uno por camino, que se crean con cada ventana:

| Store | Camino | Cómo evita cobrar dos veces |
| :--- | :--- | :--- |
| `flujoCobroCC` | Efectivo y a mano | Guarda el pedido con su clave en el navegador **antes** de mandarlo, sin el PIN |
| `cobroIntegradoCC` | QR de la caja | Una clave por cobro, que se repite si quedó en duda, y `buscarAbierto`, que retoma el que ya estaba. El servidor registra solo; la pantalla lee cada 2 s |
| `esperaCC` | Esperar una transferencia | Una clave al empezar la espera. El cajero confirma cuál es; confirmar dos veces da lo mismo. `enviandoRed` no deja cerrar el cobro con la confirmación en viaje |

`flujoCobroCC` recorre estados fijos (`transicion`, en `lib/cobroCuentaPendiente.ts`). Si no se supo si entró, queda en
«incierto»: al reabrir la ventana de ese cliente, o `Alt+W` sin cliente elegido, reenvía lo mismo con la misma clave.
Va sin PIN; si hace falta, vuelve a «incierto» hasta que se lo ponga. Pasa a «registrado» antes de avisar a la caja,
para que un error al refrescar no parezca un cobro fallido.

La caja se entera de los cobros de deuda que siguen vivos por `stores/cobrosCuenta.svelte.ts` (QR) y
`esperasCuenta.svelte.ts` (transferencias).

Láminas: L-Cobrar-efectivo, L-Cobrar-transferencia y L-Cobro-registrado.

## Trampas

- **Mirá el código del error, no el texto.** Con `falta_receptor` la ventana pide los datos del cliente para la
  factura; con `recargo_distinto` vuelve a leer los recargos de la tarjeta, porque cambiaron; con `ticket_modificado`
  o `ticket_vacio` se relee el ticket (cambió, o se cobró, en otra pestaña) y hay que confirmar de nuevo: nunca se cobra
  solo. Si ya no hay ticket, o la caja tiene otro, se cierra la ventana y la caja avisa.
- **«Cobro abierto» es más que la ventana.** `reabriendo` cubre el rato entre que cierra la espera y vuelve el cobro. Sin
  eso, una lectura en ese instante entraría al ticket.
- **`planCobro` guarda un plan por venta**, con lo que faltaba cobrar. Se retoma solo si ahora falta lo mismo, o si
  bajó justo por el pago que se pidió. Vive en memoria: al recargar se pierde.
- **Un campo nuevo de un pago** va en `TramoEd` (`lib/tramosCobro.ts`), en `nuevoTramo` y en lo que se manda
  (`armarTramo` y `aPedidoPago`). El tramo se copia entero, así que sobrevive solo a una espera y a una ráfaga.
- **Un dato del cobro fuera de los pagos** hay que sumarlo a mano en `DatosPlan` (`lib/planCobro.ts`) y en `guardar` y
  `retomar` de `ModalCobro`, y en la guarda contra ráfagas si se escribe.
- **En el cobro de cuenta**, un campo nuevo va en `lib/cobroCuentaPendiente.ts` (`validar`, `guardarPendiente` y
  `pedidoDelPendiente`), que copia solo los que conoce y borra el pendiente si no lo entiende, y en la guarda de
  `ModalCobroCC`.
- **`recordarPedido` no guarda el documento del cliente** en el navegador, a propósito.
- **Pagar de más en una deuda** pide un segundo toque, con medio segundo de espera para que no valga un doble clic.
- **Con un cobro abierto, los avisos de cobros recibidos no suenan.** La caja se lo dice a ese store.
- **El recargo de la tarjeta** se suma al importe grande solo si esa tarjeta cubre todo lo que falta.
- **Un QR o Point que quedó sin confirmar nunca dice «No se cobró»**, porque el cliente pudo haber pagado. Llega como
  `Cancelado` con `sinConfirmar`, y `accionCobro` lo separa (`cancelado-sin-confirmar`) de una cancelación común. Un
  camino nuevo que muestre un cobro cancelado tiene que mirar esa marca. Cómo provocarlo está en
  [QR](../flujos/cobro-qr.md), al final de «Qué pasa si falla acá».

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| El dibujo de un medio | Su `components/cobro/Panel*.svelte` |
| Qué se valida antes de mandar | `lib/cobro.ts`, y en el servidor, que es quien decide |
| Los textos y botones de una espera | `lib/cobroQR.ts` y `lib/estadoVisualEspera.ts` |
| Qué pasa cuando cambia el estado de un cobro | `crearEfectos`, en `stores/cobroCaja.svelte.ts`, y `lib/cobroCajaPuro.ts` |
| Un medio nuevo | `lib/listaMedios.ts`, un `Panel*`, `lib/tramosCobro.ts` y todo el camino del servidor ([pos: el cobro](../modulos/pos-cobro.md)) |

## Pruebas que lo cuidan

- Vitest: `stores/cobroCaja.test.ts`, `lib/cobroQR.test.ts`, `stores/cobroSinRespuesta.test.ts`,
  `stores/cobroFallo.test.ts`, `stores/cobroDeNuevo.test.ts`, `stores/flujoCobroCC.svelte.test.ts` y
  `stores/cobroIntegradoCC.svelte.test.ts`; `components/cobro/`, `components/cobrocc/` y
  `components/esperasPie.test.ts`.
- `frontend/e2e/`: `caja-cobro.spec.ts`, `cobro-*.spec.ts`, `validacion-cobro.spec.ts`,
  `transferencia-automatica.spec.ts`, `caracterizacion-cobro-errores.spec.ts`, `caracterizacion-dedupe-qr.spec.ts` y
  `receptor-venta-chica.spec.ts`.
