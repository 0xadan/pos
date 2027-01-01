# pagos: cobros recibidos

La plata que entra a una cuenta de Mercado Pago sin que el sistema la haya pedido: alguien transfirió directo, o
pagó con un QR que no era el de la caja. Acá está cómo se lee, cómo se une con una venta y qué la deja «A revisar».
Las tablas y los estados están en [Datos: cobros recibidos](../datos/cobros-recibidos.md); el recorrido hasta la
factura, en su [flujo](../flujos/cobros-recibidos.md). El índice está en [pagos](pagos.md).

## Para qué está

Resuelve dos problemas opuestos:

- **Plata sin factura.** Entró un pago que nadie anotó: hay que verlo y facturarlo.
- **Plata facturada dos veces.** El cajero anotó a mano una transferencia, y la misma aparece acá como si fuera
  otra. Hay que darse cuenta de que son una sola.

Por eso la mayor parte del código no lee cobros: busca parecidos.

## Servicios principales

En `backend/internal/pagos/servicio/`:

| Archivo | Qué hace |
| :--- | :--- |
| `cobros_recibidos.go` | Consulta, guarda y une con los pagos que ya están |
| `facturas_cierre.go` | Junta las dudas de cada cobro y pide las facturas en el Cierre Z |
| `facturacion_cobros.go` | «Facturar» a mano, sus dudas antes de pedirlo (`DudasDeCobro`), «No es venta» y prender la factura automática |
| `transferencia_a_elegir.go` | El Dueño dice cuál de los cobros es el pago anotado a mano |

## Cómo se leen

Solo en las cuentas con «Ver los cobros» prendido. Cada cuenta se consulta cada 30 a 60 segundos (`intervalo_s`, en
`config/cobros_recibidos.json`), y también al prender la opción o al tocar «Actualizar».

`ConsultarCobrosCuenta` lee **por tramos**, del más viejo al más nuevo:

1. Arranca donde quedó la última vez, unos minutos antes. Esa repetición es a propósito: un pago puede aparecer
   con demora. La primera vez arranca 24 horas atrás. Si la PC estuvo apagada, retrocede hasta 30 días.
2. Pide un día por vez. Si hay demasiados pagos para una consulta, parte el tramo a la mitad y sigue.
3. Guarda el tramo y hasta dónde llegó, en la misma transacción. Un corte no pierde ni saltea nada.
4. Suelta el candado de la cuenta entre tramos, para que la caja pueda cobrar en el medio.

### Qué se guarda y qué no

De cada pago, en este orden (`consultarTramoCobros`):

1. Se anota la comisión que informó Mercado Pago, aunque el pago sea de la caja.
2. Se descarta lo que no es una entrada de plata a esta cuenta (`ClasificarPagoRecibido`).
3. Se descarta lo que ya tiene dueño: el número ya está en un pago (`PagoExternoUsado`), o la orden es de un QR o
   un Point de la caja (`PagoDeIntentoCaja`).
4. Lo que queda se guarda.

**El paso 3 no mira en qué estado quedó el cobro de la caja.** Si el sistema cerró un QR sin saber si se pagó, y
el cliente había pagado, ese pago tampoco aparece acá. Está explicado en [cobro con QR](../flujos/cobro-qr.md).

## Cómo se une con una venta

Hay dos momentos, porque cualquiera de los dos puede llegar primero:

- **El cobro ya estaba y se anota una transferencia a mano**: al cerrar la venta, `VincularTransferenciaManual` busca
  un cobro de la misma cuenta y monto, cerca en el tiempo.
- **La transferencia ya estaba anotada y llega el cobro**: al guardarlo, `AplicarVinculos` hace la misma búsqueda al
  revés.

Se unen solos únicamente cuando no hay dudas. Un QR o una tarjeta a mano no se unen solos nunca. Para los tres
medios se mira además si hay un cobro del mismo monto que ya se facturó o tiene la factura pedida, en cualquier
cuenta. Si lo hay, el pago queda en `transferencia_a_elegir` y su factura espera a que el Dueño elija.

Una transferencia que el cajero **confirmó en la espera** no tiene este problema: se sabe el número exacto del
pago (`AnotarCobroRecibidoIntegrado`).

## Puertos y adaptadores

Usa `PagosMP` para leer y el control de 429 que comparte con la caja
([Intentos y Mercado Pago](pagos-mercadopago.md)). Publica en la cola con `PublicadorEventos` y avisa a la pantalla
con `AvisadorCobros`.

## Eventos

- `CobroRecibidoFacturacionPedida`, al outbox, siempre dentro de la transacción que lo decide.
- `cobros_recibidos_nuevos` y `cobros_recibidos_estado`, por WebSocket, después de guardar. El primero **nunca lleva
  el nombre de quien pagó**: la pantalla lo pide por HTTP.

## Quién depende de él

- **La caja.** Una transferencia que se espera ofrece también lo que ya está guardado acá, aunque no haya internet
  (`CobrosParaLaCaja`).
- **El Cierre Z**, que llama a `PedirFacturasDelCierre` dentro de su transacción y muestra antes
  `VistaPreviaCierre`.
- **`fiscal`**, que antes de emitir una factura automática vuelve a preguntar si el cobro duplica una factura
  (`FrenarSiDuplica`) y si se devolvió (`ComprobarDevolucion`).

## Reglas que no se rompen

`.claude/rules/arca.md` (qué cobro se factura, cuándo y qué lo frena) y `.claude/rules/cobros.md`. Los motivos:
`docs/decisiones/0033-cobros-recibidos.md`, `0047-facturacion-cobros-recibidos.md`,
`0113-transferencia-con-ticket-en-espera.md` y `0114-facturas-de-cobros-al-cierre.md`.

## Trampas

- **Apagar «Ver los cobros» apaga también la factura automática** de esa cuenta: sin leerlos no hay qué facturar.
- **Un 429 no se anota como error.** La consulta se saltea y el estado guardado queda como estaba.
- **La vuelta de las cuentas es una por una**, a diferencia de la caja. Una cuenta con muchos días atrasados corta a
  los pocos segundos y sigue en la vuelta siguiente, para no demorar a las otras.
- **Las dudas se calculan en el momento, no se leen.** `cobro_retencion` guarda solo la primera. Una duda nueva se
  agrega en `dudasDe` (`facturas_cierre.go`) y la usan el cierre, «Facturar» a mano y la pantalla.
- **La búsqueda de Mercado Pago tarda en mostrar un pago.** Que no aparezca no prueba que no haya entrado.

## Pruebas que lo cuidan

En `backend/internal/pagos/servicio/`: `cobros_recibidos_test.go`, `cobros_recibidos_tramos_test.go` (la lectura
por tramos), `facturas_cierre_test.go`, `facturacion_cobros_test.go`, `dudas_cobro_test.go`, `pago_anotado_facturar_test.go`,
`transferencia_a_elegir_test.go` y `cobro_abierto_test.go`. Los parecidos por monto y hora, en
`pagos/adaptadores/sqlite/cobros_ventana_test.go`. El arranque, en `backend/cmd/server/cobros_recibidos_test.go`. La
pantalla, en `frontend/e2e/cobros-recibidos.spec.ts` y `elegir-transferencia.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Cada cuánto se consulta | `config/cobros_recibidos.json` |
| Qué pago cuenta como entrada | `ClasificarPagoRecibido` (`pagos/dominio/cobro_recibido.go`) |
| Cuándo se une solo con una venta | `pagos/adaptadores/sqlite/cobros_recibidos.go`, funciones de vínculo |
| Un motivo nuevo para no facturar solo | `dudasDe`, y sus textos en `cobrosFacturacion.ts` y `cobrosRecibidosVista.ts` (`frontend/src/lib/`) |
| La pantalla | `frontend/src/views/CobrosRecibidos.svelte` y `frontend/src/components/cobros/` |

## Ventas sin sistema

`backend/internal/pagos/servicio/contingencia.go` recibe los pagos digitales de las ventas pasadas desde un celular (RN-28). Los deja en
`transferencia_a_elegir`, une el que eligió quien pasa y después los que tienen un único cobro posible. `SigueEsperando` da siempre
sí para ellos: no se sueltan solos. `pago_sin_union` marca los que no se unen solos (dijo «Ninguno de estos», o había varios y no eligió):
esos esperan al Dueño. `CobroSeguroSinSistema` le dice al celular, antes de pasar, cuál se va a unir, con las mismas reglas. `VentaSinSistemaPara` (`backend/internal/pagos/adaptadores/sqlite/contingencia.go`) es la duda `venta_sin_sistema`, que
frena la factura de un cobro en el Cierre Z. Detalle: [ADR 0149](../../decisiones/0149-ventas-sin-sistema.md).
