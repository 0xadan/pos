---
paths:
  - "backend/internal/pagos/**"
  - "backend/internal/pos/**"
  - "backend/internal/contabilidad/**"
  - "backend/internal/fiscal/**/*{facturacion_cobro,conciliacion,sin_factura,entorno}*"
  - "backend/cmd/server/restaurar*.go"
  - "backend/internal/compras_ia/adaptadores/herramientas/pagos.go"
  - "frontend/src/components/*{Cobro,Devolucion,EsperaTransferencia}*.svelte"
  - "frontend/src/components/caja/CajaCobrar.svelte"
  - "frontend/src/lib/{devolucion,clientesApi,cajaApi}*.ts"
  - "frontend/src/stores/esper*.ts"
  - "frontend/src/components/{cobro,cobrocc,cobros,cierre,clientes,conciliacion}/**"
  - "frontend/src/{lib,stores}/*{obro,ierre,ransferencia,otesTarjeta}*.ts"
  - "frontend/src/lib/{cuentasMP,terminalTarjeta}.ts"
  - "frontend/src/views/{CajaPC,CobrosRecibidos,LotesTarjeta,Conciliacion}.svelte"
  - "config/cobros_recibidos.json"
---
# Cobros, cuenta corriente y Cierre Z

Se carga sola al leer o editar un archivo de este tema: cobros con Mercado Pago, idempotencia, cuenta corriente y cierre. Índice de reglas: `docs/sistema/README.md`.

## Idempotencia (la de ARCA está en arca.md)

- **Idempotencia** en toda operación externa:
  - Mercado Pago: cada orden es un `INTENTO_COBRO`; `external_reference = venta-{id}-{intento}` (MP la exige única por orden) y `X-Idempotency-Key` = UUID del intento. **Nunca usar el id de venta como clave**: si una orden vence, el próximo intento lleva clave y referencia nuevas.
  - Terminales: `Consultar` por intento antes de reintentar.
  - Cobro de cuenta (`Alt+W`, ADR 0062): `clave_solicitud` por cobro sin resolver, única en `pago`; repetirla devuelve el primer cobro y con otros datos da 409. Obligatoria: sin ella, 400 «Falta la clave de la solicitud.». Con `a_favor: true` acepta más que la deuda; el sobrante queda a favor y se imputa al próximo fiado (ADR 0097). Sin deuda no se cobra por adelantado (`sin_deuda`).
  - Cobro de cuenta con QR (ADR 0128): `external_reference = cuenta-{id}` y `X-Idempotency-Key` = UUID del intento (`intento_cobro_cc`); `clave_solicitud` única también ahí. Ese pago nunca entra en Cobros recibidos: toda consulta sobre pagos de la caja mira `intento_cobro` e `intento_cobro_cc`; para saber si un pago externo ya se usó, también `pago.id_externo` (`PagoExternoUsado`). Un pago tardío sin anotar no se registra ni se factura hasta que alguien decida (con un Cajero, PIN); si ya se le anotó a mano a otro cliente, se une a ese cobro con «Es el cobro de …», nunca solo (propuesta 0139).
  - Devolución (de venta, seña o envase, ADR 0084): la misma regla, con `clave_solicitud` única en `devolucion`.
  - Corrección de la deuda inicial (ADR 0120): la misma regla, con `clave_solicitud` única en `correccion_deuda_inicial`. Es un `AJUSTE` por la diferencia, con PIN y auditoría, sin caja ni factura; la que baja descuenta primero la deuda inicial, nunca antes una compra.
  - Anulación de un cobro de cuenta (ADR 0126): la misma regla, con `clave_solicitud` única en `anulacion_cobro_cc`. Siempre entera, con motivo, PIN y auditoría; con factura exige antes la Nota de Crédito autorizada por el total; resta en el turno abierto y no devuelve plata. Lo imputado que cuenta se lee de `imputacion_cc_vigente` y si un fiado está facturado, de `cargo_cc_facturacion`, nunca de `movimiento_cc.facturado`.
  - Devolución de un tramo de cobro mixto (ADR 0094): `X-Idempotency-Key` propia derivada del intento; se consulta la orden antes de pedir el `refund`. Sin respuesta queda `PENDIENTE`, sin reintento automático, y no se marca hecha a mano. La transferencia (sin orden) nace `A_MANO`.

  - Cobro desde un celular (ADR 0144): exige `venta_id` y `total_centavos` (400 si faltan), un solo medio por el total exacto y sin tarjeta (`tarjeta_en_la_caja`); sin cajón, sin visor y sin impresión sola. Antes de pedir, el celular guarda venta, total y medio (nunca el PIN); tras un corte consulta `GET /api/celular/ventas/{id}` o `pagos-cuenta/{clave}` antes de repetir. Un pago de ese cliente sin anotar (un QR tardío) frena cualquier cobro de su deuda desde un celular (`pago_sin_anotar`). Un cobro en efectivo o a mano queda en `pago_celular` con su dispositivo; una espera de transferencia, en `espera_transferencia_cc.dispositivo_id`, y solo ese dispositivo la confirma o cancela.

  Nunca reintentar un cobro a ciegas.

- **Transferencia repetida** (ADR 0146): al confirmar o cargar a mano una transferencia, de una venta o de una deuda, si hay otro cobro por transferencia de la misma cuenta y monto en las 12 h anteriores, 409 `transferencia_repetida` y se pregunta. «Es otra» repite el pedido con `transferencias_vistas` y queda `COBRO_OTRA_TRANSFERENCIA`, sin PIN, salvo que la transferencia sea candidata de un pago que espera al Dueño. En una deuda se mira antes la `clave_solicitud`: un cobro ya hecho no pregunta.

- **Un pago externo, una venta**: `UNIQUE` sobre el ID externo del pago; en tarjeta Manual, `UNIQUE(cuenta, lote, cupón)` sin contar los cobros de cuenta anulados (ADR 0126). Lote y cupón van los dos o ninguno: se exigen solo con la llave `controlar_lotes` prendida, apagada por defecto (ADR 0132).

## Mercado Pago

- Cuentas de cobro con Mercado Pago (RF-07): `net/http` sin SDK, contra `https://api.mercadopago.com`; token por cuenta cifrado con AES-256-GCM y AAD `pagos.mp_token:cuenta=<id>`. Variable `POS_MP`: `mercadopago` (por defecto) o `falso` (ver `docs/decisiones/0029-cuentas-cobro-mercado-pago.md`). Reconectar con otro usuario de Mercado Pago se frena si la cuenta tiene un pago tardío sin anotar (T10-10).
- Cobro con QR (RF-08): órdenes de la API de Orders con `config.qr.mode: static` (QR impreso en la caja), sin librería de QR, y un poller por cuenta que consulta cada 2 s solo mientras la cuenta tiene un intento abierto, con espera ante 429 (ver `docs/decisiones/0030-intento-cobro-qr-estatico.md` y `0031-poller-por-cuenta-429.md`). Una deuda se cobra igual, con `intento_cobro_cc` y un solo cobro abierto por cuenta entre ventas y deudas (ADR 0128).
- Cobro con tarjeta en Mercado Pago Point (RF-53, RN-14): puerto `TerminalTarjeta` sobre Orders (`type: "point"`, `GET /terminals/v1/list`, `Consultar` obligatorio antes de reintentar, y `TerminalPoint` falso cuando `POS_MP=falso`), compartiendo el poller por cuenta cada 2 s y el control 429 (ver `docs/decisiones/0034-mp-point-orders.md`). Con 2 cuotas o más la orden lleva `config.payment_method` (solo crédito, esa cantidad y `installments_cost: seller`: el costo lo paga el local); con 1 no se fija nada. Si se pagó en otra cantidad, la venta se confirma igual, la caja avisa y queda `CUOTAS_DISTINTAS` (ADR 0123).
- Transferencias automáticas al CVU (RF-08, RN-03): `GET /v1/payments/search` (sin SDK), filtros defensivos y monto exacto, dentro del mismo poller por cuenta (ver `docs/decisiones/0002-deteccion-transferencias.md` y `0032-transferencias-automaticas.md`).
- Cobros recibidos sin venta (RF-80, RN-23): poller periódico por cuenta con `ver_cobros` activo sobre `GET /v1/payments/search` cada 30–60 s (`config/cobros_recibidos.json`), compartiendo espera ante 429 y candado por cuenta con el poller de caja (ver `docs/decisiones/0033-cobros-recibidos.md`). El nombre de quien pagó es corto (`nombre_pagador`, ADR 0100): nunca documento ni correo, y no va a logs, avisos por WebSocket ni al asistente de IA.

## Cierre Z

- **Cierre Z** (RF-20, propuesta 0087): antes de cerrar avisa cuántos tickets en espera hay; al cerrar los cancela en la misma transacción, con motivo «Cierre de caja» y auditoría, salvo uno con plata cobrada sin cerrar, que pasa al turno siguiente. Admite una nota opcional de hasta 200 caracteres. En la misma transacción pide las facturas automáticas de los cobros recibidos, antes de cancelar los tickets, y solo de los cobros mostrados si la pantalla manda `cobros_vistos` (ADR 0114). No cierra con un cobro de cuenta con QR esperando el pago, salvo que se haya pasado a mano (ADR 0128). Un lote de tarjeta a mano pendiente o con diferencia se controla después, en un registro aparte (`control_lote`), sin tocar el cierre; se distingue por cuenta y lote, así que cada terminal a mano va como cuenta propia (ADR 0130). Un ticket abierto desde un celular también traba el cierre (`ticket_en_curso`): la PC dice qué celular es y deja cancelarlo con motivo. «Cancelar igual» cancela aunque Mercado Pago no conteste o informe otro pago; un pago ya usado en otra venta se cancela y la PC lo avisa (ADR 0144).

## Teclado y cobro abierto

El backend rechaza agregar ítems a una venta con un cobro abierto (el resto, en `pantalla.md`).

## Ventas sin sistema

- **Pasar a la caja** (RN-28, ADR 0149): `POST /api/celular/ventas-sin-sistema/pasar`, hasta 200, con `clave` única por venta (`venta.clave_contingencia`) y huella: repetida igual da `ya_pasada`; con otros datos, `rechazada`. Entran con los importes cobrados, sin recalcular. Con un Cajero pide el PIN del Dueño. Todo pago digital queda en `transferencia_a_elegir`, salvo la tarjeta de una cuenta que no mira sus cobros; esa espera no se suelta sola. Se une solo con un único cobro posible (desde la hora de la venta, hasta 12 h) que nadie más dispute; «Ninguno de estos» o varios sin elegir (`pago_sin_union`) no se unen nunca solos. Un pago digital que llega al tope de RN-09 no entra sin el cliente identificado. Las marcadas por error viajan con su clave y el celular borra solo las de `anuladas_registradas`. Un cobro que puede ser de una venta sin pasar o sin unir queda «A revisar» con motivo `venta_sin_sistema`.
