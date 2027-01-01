# pos: el cobro

Cómo una venta pasa de abierta a cobrada, del lado del servidor. Leelo si vas a tocar qué se valida al cobrar, qué
se guarda o qué pasa justo después. El recorrido completo, con la pantalla, está en
[venta en efectivo](../flujos/venta-efectivo.md) y [cobro mixto](../flujos/cobro-mixto.md). Cómo se habla con
Mercado Pago es del módulo [pagos](pagos.md). El índice está en [pos](pos.md).

## Para qué está

Hay **dos puertas** para cerrar una venta, y las dos terminan igual: venta `Confirmada`, filas en `pago`, el fiado
en la cuenta del cliente, el stock descontado y un evento `VentaConfirmada`, todo en una transacción.

| Puerta | Cuándo | Función |
| :--- | :--- | :--- |
| El cajero aprieta «Cobrar» | Todo es efectivo, fiado o cobrado a mano; o es el resto de un cobro mixto | `CobrarTicket` (`pos/servicio/cobro.go`) |
| Mercado Pago aprueba el pago que completa el total | QR, Point o transferencia esperada | `confirmarIntegrado` (`pos/servicio/cobro_parcial.go`) |

**Un cambio en lo que pasa al confirmar va en las dos.** Es la trampa más fácil de pisar en este módulo.

## Qué hace `CobrarTicket`

1. **Lee y valida sin escribir**: turno abierto, venta, cliente, cuentas, montos, lote y cupón si se controlan, y
   la validación fiscal de abajo. Así un error simple aparece antes de pedir el PIN.
2. **Pregunta** si hay una transferencia a mano y ya existe un cobro igual (`transferencia_repetida`;
   [detalle](../flujos/cobro-transferencia.md#si-ya-hay-un-cobro-igual)). Se repite dentro de la transacción.
3. **Pide el PIN del Dueño** si hay fiado por encima del límite del cliente, o si un Cajero anota a mano un pago
   digital. Un solo PIN sirve para las dos cosas.
4. **Llama a la terminal** cuando corresponde (`CobrarTarjeta`). Hoy es siempre la manual: no sale a la red.
5. **Abre la transacción, vuelve a leer y compara.** Si el ticket cambió, `ticket_modificado`. Si no, valida de
   nuevo, guarda y publica el evento.
6. **Despierta la cola** ya con la transacción cerrada, para que el cajón se abra enseguida.

Reglas de los montos (`pos/dominio/cobro.go`):

- Los tramos suman exactamente el total. Hasta cinco.
- El efectivo y el fiado van una sola vez cada uno; un medio digital no repite la misma cuenta.
- Lo recibido en efectivo es igual o mayor a su tramo. La diferencia es el vuelto.
- Los tramos se mandan sin el recargo por cuotas. El servidor lo agrega como un renglón `AJUSTE` y lo suma al
  pago de esa tarjeta, para que las dos cuentas cierren.

Quien inserta las filas es `RegistrarCobroVentaEnTx` (`backend/internal/contabilidad/servicio/clientes.go`). Ahí se
vuelve a controlar que la suma dé el total, así que un tramo que se pierda en el camino hace fallar el cobro.

## Cobrar en tramos

Lo que cobra Mercado Pago va **primero**, de a uno. El efectivo, el fiado y lo cobrado a mano no se guardan hasta
el final: hasta entonces solo están en la pantalla.

- Con el primer tramo integrado la venta pasa a `EsperandoPago` y no se puede editar (`iniciarPagoIntegrado`).
- Cada tramo aprobado queda en `intento_cobro`. Las filas de `pago` se crean todas juntas al cerrar la venta.
- Cuando entra un pago de QR o Point lo recibe `resolverPago`. Una transferencia la recibe
  `confirmarTransferencia` (`pos/servicio/cobro_transferencia.go`), que repite la misma cuenta. Si cubre el
  total, cierran la venta; si no, avisan cuánto falta. Una regla nueva va en las dos.
- Si el tramo falla y no hay otro aprobado, la venta vuelve a `EnCurso` (`volverATicket`, en
  `pos/servicio/seguidor_qr.go`).
- Si el cliente se arrepiente con una parte ya pagada: `DevolverPartesYSalir`, en
  `pos/servicio/devolver_partes.go`. Pide el PIN del Dueño, anota la devolución de cada parte y libera el ticket
  en una transacción. **Después** le pide a Mercado Pago la plata de QR y Point; una transferencia o un cobro
  pasado a mano quedan para devolver a mano. No deja salir sin turno, con una espera abierta o si una parte ya
  tiene factura vigente.

Lo que puede salir mal en cada paso está en [cobro mixto](../flujos/cobro-mixto.md).

## Validación fiscal al abrir el cobro

Se hace con el cliente presente, porque después ya no se le puede pedir el documento. La hace `evaluarApertura`
(`pos/servicio/validacion_fiscal.go`) y nunca consulta a ARCA.

| Control | Qué responde si falla |
| :--- | :--- |
| El CUIT de la cuenta puede facturar los rubros del ticket | `rubro_no_habilitado` (o `rubro_no_habilitado_c`, si es por la C): pide confirmar, y queda `RUBRO_CONFIRMADO` en la auditoría |
| Algún comprobante llega al tope de identificación | `falta_receptor`: pide documento y condición de IVA |
| El receptor cambió con el cobro ya empezado | `receptor_fijado` |

El tope se copia a la venta la primera vez que se abre el cobro con comprobante. Si el Dueño lo cambia después, esa
venta usa el viejo. Un comprobante de ARCA se arma con esos datos guardados, no con los del momento.

`AptitudCobro` (`GET /api/caja/ticket/aptitud-cobro`) hace las mismas preguntas en solo lectura para que la ventana
de cobro marque de entrada qué cuenta sirve y si hace falta documento.

## Sorteo en la confirmación (T-NUE-161)

Al confirmar, los caminos de cobro llaman a `EntregarTx` del sorteo dentro de un savepoint, antes de publicar la venta. Si el sorteo falla, la venta se cobra igual, sin números, y queda en el registro técnico. La factura, el Cierre Z y el cobro no cambian. Detalle en [ofertas: sorteo](ofertas-sorteos.md).

## Puertos y adaptadores

`Pagos` y `PagosQR` (cuentas e intentos), `RegistradorCobros` (guardar los pagos), `CuitsFacturables` (rubros),
`Stock`, `VerificadorPIN` y `PublicadorOutbox`. Quién cumple cada uno está en [pos](pos.md).

## Eventos

`VentaConfirmada` lleva la venta, el ticket, el turno, el dispositivo, si se abre el cajón, si se imprime y lo
necesario para facturar (política, si se pidió la C, con qué CUIT y el tope). También `confirmada_en`: sin esa
hora no se abre el cajón ni se imprime. `Repartidor` (`pos/servicio/repartidor.go`) lo convierte en otros, en
este orden:

1. `CajonAperturaPedida`, si hubo efectivo. Vence a los 60 segundos de confirmada la venta.
2. `VentaFacturacionPedida`, si el evento trae `politica`. No vence.
3. `TicketImpresionPedida`, si se pidió imprimir. Vence a los 120 segundos y espera la factura hasta 10.

El cajón va primero para que el cliente reciba el vuelto sin esperar. Lo que ya venció no se publica: después de un
corte de luz largo no se abre el cajón solo.

## Reglas que no se rompen

`.claude/rules/cobros.md` (idempotencia, tramos, pago tardío), `.claude/rules/arca.md` (receptor, tope y rubros) y
`.claude/rules/dinero.md`. Por qué el mixto es así: `docs/decisiones/0035-pagos-mixtos-y-vinculo-manual.md` y
`docs/decisiones/0094-devolver-partes-de-un-cobro-mixto.md`.

## Trampas

- **`CobrarTicket` no tiene clave de solicitud.** Lo que evita cobrar dos veces es que el ticket ya no está
  abierto, y que el pedido lleva `venta_id` y `total_centavos`, el total que se veía: si en esa pantalla ya hay
  otro ticket, o el total es otro, responde `ticket_modificado`. Vale también al abrir un QR, una transferencia o
  un Point, salvo que se repita el cobro que ya está abierto. Los dos campos son opcionales: sin ellos no hay
  control. Un cliente nuevo de la API (la app de Android) tiene que mandarlos siempre.
- **Unir el pago con un cobro recibido puede fallar sin frenar la venta.** Se hace en un punto de guardado aparte
  (`vincularCobrosRecibidos`). Si falla, la venta queda cobrada y en la auditoría, `VINCULO_COBRO_FALLIDO`.
- **Cuando la venta se cierra sola no se abre el cajón**: no hay efectivo. Si algún tramo pidió imprimir, imprime.
- **Las operaciones con Mercado Pago no se cortan si se cierra la pantalla.** Las rutas usan
  `context.WithoutCancel`: el pedido termina igual.
- **`validarReceptor` está escrito acá y también en `fiscal`**, porque `pos` no puede importarlo. Una regla nueva
  sobre el documento va en los dos.

## Pruebas que lo cuidan

En `backend/internal/pos/servicio/`: `cobro_test.go` (montos, PIN, fallas a mitad de camino),
`apertura_cobro_test.go` y `aptitud_cobro_test.go` (validación fiscal), `devolver_partes_test.go`,
`repartidor_test.go` (orden y ventanas) y `fallas_caida_test.go`. En `backend/cmd/server/`,
`fallas_proceso_test.go` corta el programa de verdad en el medio. Los montos, en
`backend/internal/pos/dominio/cobro_test.go`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una regla de montos o de repetición de medios | `validarCobroTramos` (`pos/dominio/cobro.go`) y `validarCobro` (`frontend/src/lib/cobro.ts`) |
| Algo que se guarda al confirmar | `CobrarTicket` **y** `confirmarIntegrado` |
| Cuándo se pide PIN | Paso 2 de `CobrarTicket`; la pantalla lo pide con `ventanaPin` |
| Un control fiscal con el cliente presente | `evaluarApertura` y `AptitudCobro` |
| Un efecto nuevo después de cobrar | `Repartidor.Aplicar`; el manejador tiene que aguantar recibirlo dos veces |
