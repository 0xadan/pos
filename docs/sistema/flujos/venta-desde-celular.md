# Venta desde el celular: cobrar, corte y cancelar desde la PC

Cómo se vende y se cobra desde un celular vinculado, qué pasa si se corta la señal al cobrar, y cómo la PC cancela una
venta que quedó abierta en un celular. Leelo si tocás un cobro del celular, la consulta tras un corte, o el aviso del
Cierre Z. Las decisiones están en [ADR 0144](../../decisiones/0144-operar-desde-el-celular.md) (operar) y
[ADR 0145](../../decisiones/0145-lector-de-codigos-zxing-wasm.md) (la cámara).

## Qué puede hacer un celular

- Vender con un solo medio por el total: efectivo, QR o transferencia. Desde el celular no se cobra con tarjeta
  (`tarjeta_en_la_caja`, 409) ni con QR pasado a mano (esas rutas no están abiertas).
- No abre el cajón, no imprime solo y no muestra el visor. El ticket se pide con `POST /api/celular/ventas/{id}/imprimir`;
  la primera vez sale sin «REIMPRESIÓN».
- No ve documento, teléfono ni receptor de los clientes, ni costos, ni ventas del día en plata.
- El rol lo decide la sesión: `desdeCelular(ctx)` (tipo `PWA`) en `pos/servicio/cobro.go` y `contabilidad/servicio/cobro_celular.go`.

## Cobrar

1. El celular manda `POST /api/caja/ticket/cobrar` (efectivo), `cobro-qr` o `cobro-transferencia`, con `venta_id`,
   `total_centavos` y un solo medio por el total exacto. Sin `venta_id` o total: 400. Si el ticket cambió: `ticket_modificado`.
   Con más de un medio o un importe parcial: 409 `un_solo_medio`.
2. Antes de pedir, la app guarda `venta_id`, total y medio en el almacenamiento local (`celular/lib/ventaPendiente.ts`).
   Si no puede guardar, no sale el cobro (`SIN_GUARDAR`). Nunca se guarda el PIN.
3. Si la respuesta no llega (corte, 502, 503, 504 o 8 s), la app no reintenta a ciegas. Consulta
   `GET /api/celular/ventas/{id}` (solo las ventas de ese celular) y decide:

| Estado que responde | Qué hace la app |
| :--- | :--- |
| `Confirmada` | «Venta hecha», con total y vuelto |
| `EsperandoPago` | Vuelve a la espera del cobro (QR o transferencia) |
| `EnCurso` | Deja cobrar de nuevo, con el mismo `venta_id` y total |
| `Cancelada` | «Esta venta se canceló desde la PC.» |
| 404 `venta_no_encontrada` | «No encontramos esa venta.» y vuelve al ticket |
| Sin respuesta | «No sabemos si la venta quedó hecha.» Pide esperar la conexión o mirarlo en la PC; la flecha Atrás aparece a los 30 s |

   Un pedido que entra después de la consulta hace fallar al segundo, porque la venta ya no está en curso: no hay doble venta.

## Deuda desde el celular

- Efectivo, QR o transferencia a un cliente con deuda. Una sola clave por cliente, para cualquier medio, hasta saber cómo
  terminó. Tras un corte se consulta `GET /api/celular/pagos-cuenta/{clave_solicitud}` (solo ese celular).
- Repetir la clave con otro medio: 409 `clave_repetida`. Con el mismo medio y los mismos datos, devuelve el mismo cobro.
- Un pago de ese cliente sin anotar (un QR tardío sin resolver) frena cualquier cobro de la deuda desde un celular, y también
  confirmar una transferencia en espera: 409 `pago_sin_anotar`, «Miralo en la PC».
- Una espera de transferencia la confirma o cancela solo el dispositivo que la inició (`espera_transferencia_cc.dispositivo_id`);
  la PC puede siempre.
- Cada cobro en efectivo o a mano queda en `pago_celular` con su dispositivo. El QR y la transferencia ya dicen de qué
  dispositivo son en su intento o su espera.

## Cancelar desde la PC

Un ticket abierto desde un celular traba el Cierre Z igual que cualquier ticket en curso (`ticket_en_curso`). El Cierre Z dice
qué celular tiene la venta y deja cancelarla desde la PC, con motivo, sin PIN y auditada como `TICKET_CANCELADO` con el nombre
del celular (RN-21, como `F11`).

`POST /api/caja/tickets-celular/{venta_id}/cancelar`, solo la PC; `motivo` de 1 a 500 caracteres; `cancelar_cobro` y
`cancelar_igual` opcionales. Solo cancela ventas de un celular `PWA`, también dado de baja.

| Venta | Resultado |
| :--- | :--- |
| `EnCurso` | Pasa a `Cancelada` |
| `EsperandoPago`, sin `cancelar_cobro` | 409 `cobro_en_curso`, con el medio y el monto |
| `EsperandoPago`, con `cancelar_cobro` | Cancela el cobro en Mercado Pago y consulta antes de cerrar (la lógica de `CancelarCobroQR`) |
| Cobro ya pagado, o venta `Confirmada` | 409 `venta_ya_cobrada`: «El pago llegó: la venta quedó cobrada.» |
| `Cancelada`, inexistente o de la PC | 404 `venta_no_encontrada` |
| Mercado Pago no contesta | 409 `mp_no_contesta`: «No sabemos si pagó.» No cambia nada |
| Venta con una parte cobrada o un pago sin cerrar | No se cancela (`cobro_parcial` o el error de pago sin cerrar) |

**«Cancelar igual»** (`cancelar_igual: true`), en una sola transacción:

- Sin respuesta de Mercado Pago: el intento queda en `Timeout` pasado a mano y la venta, `Cancelada`. Si el pago llega después,
  la PC lo muestra como pago «sin venta».
- El pago informado no coincide (otro monto, o ya usado en otra venta o en un cobro de cuenta): la venta se cancela y el pago
  queda «sin venta» con auditoría `PAGO_QR_NO_COINCIDE`. Si estaba usado, el motivo es `pago_en_otra_venta` y la PC avisa:
  «El pago que informó Mercado Pago ya está en otra venta. Revisalo.» No entra en Cobros recibidos ni se factura solo. El pago
  que entra al cancelar queda a nombre de quien vendió.

Todo se relee dentro de la transacción final. Una transferencia se cierra sin consultar, como hoy: si llega, queda en Cobros
recibidos.

## Pasar las ventas sin sistema

Son las que se hicieron en el celular sin conexión con el local (RN-28, [ADR 0149](../../decisiones/0149-ventas-sin-sistema.md)).
La venta se hace con la copia de datos y queda en la base `pos-ventas` del celular
([cómo está armado](../frontend/celular.md#vender-sin-sistema-t-and2-04-adr-0149)).

1. Al reconectar, el celular avisa lo que tiene guardado (`PUT /api/celular/ventas-sin-sistema/pendientes`). La PC lo lee en
   `GET /api/caja/ventas-en-celulares` y lo muestra antes del Cierre Z, con «(dado de baja)» si corresponde.
2. `revisar` mira el lote sin escribir: precios que cambiaron, cobros posibles (y con cuál se uniría sola), fiados sobre el
   límite, documento que falta (RN-09) y rubro que la cuenta no factura.
3. En el celular se elige el cobro cuando hay dudas («Ninguno de estos» viaja como `ningun_cobro`) y se carga el documento.
4. `pasar` guarda todo en una transacción, con un savepoint por venta: la que no cierra se rechaza sola y queda en el celular.
   Las cargadas por error van en el primer pedido y salen del celular solo si vuelven en `anuladas_registradas`.
5. Los pagos digitales se unen a su cobro recibido o quedan esperando. Recién ahí se publica `VentaConfirmada`, sin cajón ni ticket.

Repetir el lote no duplica nada: cada venta lleva su clave y la huella de lo vendido.

En la PC, el Cierre Z separa el efectivo que ya se contó (`ResumenCierre.svelte`, `ModalDeclaracion.svelte`), y en Facturas
se elige a mano la transferencia de una venta que quedó esperando (`ElegirTransferencia.svelte`).

## Dónde mirar

| Qué | Código |
| :--- | :--- |
| Cobro, estado y ticket del celular | `backend/internal/pos/servicio/venta_celular.go`, `cobro.go`, `pos/adaptadores/http/celular.go` |
| Cancelar desde la PC | `backend/internal/pos/servicio/cancelar_celular.go`, `pos/adaptadores/http/cobro.go` |
| Deuda desde el celular | `backend/internal/contabilidad/servicio/cobro_celular.go`, `cobro_integrado.go`, `espera_transferencia.go` |
| Lo que no va al celular | `backend/internal/contabilidad/adaptadores/http/celular.go` (`sinDatosPersonales`) |
| Permisos del celular | `backend/internal/shared/permisos/celular.go` (lista cerrada) |
| Ventas sin sistema | `backend/internal/pos/servicio/contingencia.go`, `backend/internal/pagos/servicio/contingencia.go`; pruebas en `backend/cmd/server/contingencia*_test.go` |
| La app | `frontend/src/celular/lib/ventaPendiente.ts`, `celular/stores/venta.svelte.ts`, `celular/stores/cobrosApp.ts`, `celular/vistas/Cobrar.svelte`, `EsperaCobro.svelte` |
| Pantallas del celular sin sistema | `celular/stores/sinSistema.svelte.ts`, `celular/vistas/SinSistema.svelte`, `PasarCaja.svelte` |
| Pantallas de la PC | `frontend/src/components/cierre/ModalCierreBloqueado.svelte`, `frontend/src/components/cierre/ResumenCierre.svelte`, `frontend/src/components/ModalDeclaracion.svelte`, `frontend/src/components/pendientes/ElegirTransferencia.svelte`, `frontend/src/lib/ventasEnCelulares.ts` |

## Qué no está probado

Un corte de señal real con la app abierta ni un pago por QR que llega tarde con la app en segundo plano.

Una transferencia igual a otra ya cobrada pregunta como en la caja
([detalle](cobro-transferencia.md#si-ya-hay-un-cobro-igual)): `DialogoRepetida.svelte`, con Atrás para volver sin cobrar.
