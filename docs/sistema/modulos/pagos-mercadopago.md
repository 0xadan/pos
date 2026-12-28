# pagos: intentos y Mercado Pago

Cómo se le pide algo a Mercado Pago sin cobrar dos veces: los estados de un intento, qué significa cada error,
quién consulta y cómo se reparten la espera. Leelo antes de tocar cualquier pedido a Mercado Pago. Qué ve el cajero
en cada paso está en los flujos ([QR](../flujos/cobro-qr.md) es el primero para leer). El índice está en
[pagos](pagos.md).

## Para qué está

Una red que se corta deja una duda: ¿Mercado Pago recibió el pedido? Este código existe para que esa duda se
resuelva preguntando, nunca cobrando de nuevo. Todo se apoya en tres ideas:

1. **El intento se guarda antes de salir a la red.** Si la PC se apaga, la fila dice que había un cobro en marcha.
2. **Cada intento tiene su clave y su referencia, y no cambian.** Repetir un pedido con la misma clave no crea una
   segunda orden: devuelve la primera o, si nunca había llegado, la crea en ese momento. Un cobro nuevo lleva otras.
3. **Hay un solo intento abierto por cuenta y uno por venta.** Lo controlan el servicio y la base.

## Los estados de un intento

```mermaid
stateDiagram-v2
  [*] --> Creado: se guarda, todavía sin orden
  Creado --> EsperandoPago: Mercado Pago tomó la orden
  Creado --> Rechazado: no la quiso
  Creado --> Timeout: no se sabe si la tomó
  EsperandoPago --> Aprobado: se pagó
  EsperandoPago --> Vencido
  EsperandoPago --> Cancelado
  EsperandoPago --> Rechazado
  EsperandoPago --> Timeout: se pasó a mano, o el pago no coincide
  Timeout --> Aprobado: el pago estaba
  Timeout --> Cancelado: no se pagó, o nunca se supo
```

La tabla está en `backend/internal/pagos/dominio/intento.go`. **`Timeout` no es un final**: cuenta como abierto,
ocupa la cuenta y se sigue averiguando. Guarda tres situaciones que se distinguen por `respuesta_json`: no se sabe
si hay orden, el cajero lo pasó a mano (`pasado_manual`), o entró un pago que no sirve (`revisar`).

El cambio de estado es una sola instrucción SQL que exige el estado anterior (`CambiarIntento`, en
`pagos/adaptadores/sqlite/intentos.go`). Si otro lo cambió antes, falla y se deshace la transacción. Un estado
final no cambia más.

## Las claves

| Qué | Valor | Se guarda |
| :--- | :--- | :--- |
| Referencia de la orden | `venta-{id}-{intento}` | Sí |
| Clave para crear la orden | Un número al azar (UUID) por intento | Sí |
| Clave para cancelar y clave para devolver | Se calculan a partir de la anterior (`ClaveCancelacion`, `ClaveDevolucionOrden`) | No hace falta: siempre dan igual |

## Qué significa cada respuesta

El cliente (`pagos/adaptadores/mercadopago/`) espera cinco segundos por pedido y separa los errores en
`errorOrden` (`ordenes.go`), para QR y Point. Es la decisión más delicada del módulo:

| Respuesta | Error | Qué quiere decir |
| :--- | :--- | :--- |
| Corte, 5 segundos sin respuesta, 5xx, un 408 o un 409 que no se reconoce, algo ilegible | `ErrMPSinConexion` | **No se sabe.** Pudo haber cobrado |
| 429 | `LimiteMP`, con la espera pedida | No lo tomó. Hay que esperar |
| 401 o 403 | `ErrMPTokenRechazado` | El token no anda. Se frena la cuenta |
| 423, o la orden trabada | `ErrOrdenMPBloqueada` | No se puede cancelar ahora |
| La orden ya estaba cancelada | `ErrOrdenMPYaCancelada` | Se consulta para ver cómo quedó |
| Los demás 4xx | `ErrOrdenMPRechazada`, `ErrTerminalOcupada` | No la quiso. Prueba que no hay orden **solo en el primer envío**: al repetirlo, el primero pudo haber entrado |
| La clave ya se usó con otro pedido | `ErrOrdenMPClaveUsada` | Algo llegó antes con esa clave: tampoco se sabe |

La búsqueda de pagos (`pagos.go`) separa solo el 429 y el token; todo lo demás es «no se sabe». Los pedidos de
configuración (`cliente.go`) ni siquiera separan el 429.

Pasar un error de la primera fila a la de `ErrOrdenMPRechazada` haría que el sistema dé por no cobrado algo que se
cobró. **Ante la duda, va a la primera.**

## Quién consulta qué

Mercado Pago no puede avisarle a una PC que escucha solo en su propia dirección, así que hay que preguntar. Los
ritmos están en [Trabajo en segundo plano](../arquitectura/segundo-plano.md). Lo que hace cada uno:

| Quién | Dónde vive | Qué pide |
| :--- | :--- | :--- |
| Cobros de la caja | `CorrerPollerQR` (`pos/servicio/poller_qr.go`) | La orden de cada QR o Point abierto; los pagos de la cuenta, si se espera una transferencia |
| Deuda con QR | `VueltaCobrosIntegrados` (`contabilidad/servicio/cobro_integrado.go`) | La orden de esa deuda |
| Transferencia de una deuda | `VueltaTransferencias` (`contabilidad/servicio/espera_transferencia.go`) | Los pagos de la cuenta |
| Cobros recibidos | `CorrerPollerCobros` (`pagos/servicio/cobros_recibidos.go`) | Todos los pagos de la cuenta |
| El cajero | Los botones de la espera | Lo mismo que el poller, en el momento |
| La factura de un cobro recibido | `ComprobarDevolucion` (`pagos/servicio/facturas_cierre.go`) | Si ese pago se devolvió |
| Salir de un cobro mixto | `ReembolsarIntento` (`pagos/servicio/intentos.go`) | La devolución de una orden |

Cada uno vive en el módulo que sabe qué hacer con la respuesta. Por eso están repartidos.

### Por qué comparten la espera

Mercado Pago cuenta los pedidos por cuenta, sin importar cuál parte del sistema los hizo. Si uno recibe un 429 y
otro sigue preguntando, la espera se alarga para todos. `ControlLimiteMP` (`pagos/servicio/limite_mp.go`) guarda,
por cuenta:

- **Un candado**, para que haya un solo pedido a la vez.
- **Hasta cuándo esperar.** Si Mercado Pago dice cuánto, se respeta entre 2 y 120 segundos. Si no, 4, 8, 16 y 30.
- **Desde cuándo está así.** A los 60 segundos la caja ofrece cargar el pago a mano.

Aparte, `pos` tiene **un candado por intento** (`pollerQR.lock`), para que el poller y un botón del cajero no
trabajen el mismo cobro a la vez. Se toman siempre en el mismo orden, **primero el del intento y después el de la
cuenta**: al revés se podrían trabar entre sí. El poller no espera el del intento: si está tomado, lo saltea.

La comprobación previa a facturar lleva su propia espera cuando no hay respuesta (`PuedeComprobar`), para que un
corte ahí no frene la caja.

Todo esto está **solo en memoria**. Al reiniciar se olvida la espera; lo que hay que seguir sale de la base.

## Reglas que no se rompen

`.claude/rules/cobros.md`. Los motivos: `docs/decisiones/0030-intento-cobro-qr-estatico.md`,
`0031-poller-por-cuenta-429.md`, `0032-transferencias-automaticas.md` y `0034-mp-point-orders.md`.

## Trampas

- **El número de pago de una orden no es el de la búsqueda de pagos.** De un QR o un Point se guarda el que viene
  en la orden, que empieza con `PAY`; la búsqueda devuelve otro, numérico. Por eso no alcanza con
  `PagoExternoUsado`: `PagoDeIntentoCaja` compara la referencia y la orden. Que Mercado Pago mande esos dos datos en
  la búsqueda **está sin confirmar** con un pago real (ADR 0139). Si no los manda, un QR de la caja aparecería
  también en Cobros recibidos, «A revisar».
- **`respuesta_json` lo escribe `pos` y lo lee el SQL de `pagos`** por nombre de clave (`aviso`, `id_externo`,
  `cuotas_distintas`). Cambiar un nombre de un solo lado no da error: deja de encontrar. Lo ata
  `contrato_respuesta_intento_test.go`, en `pos/servicio`.
- **Las funciones que leen el token no exigen que la cuenta esté activa** (`tokenDe`, `tokenPointDe`): una orden
  abierta se tiene que poder resolver igual.
- **`CobrarTerminal` rechaza cualquier terminal que no esté marcada con `TerminalSinIntento`.** Es el camino de la
  tarjeta a mano: no guarda un intento, así que no puede salir a la red. Quien envuelva una terminal tiene que
  conservar esa marca.
- **Un `Timeout` que se cierra como `Cancelado` no se vuelve a consultar.** Es un riesgo conocido, con el arreglo
  decidido y sin programar: está en [cobro con QR](../flujos/cobro-qr.md).

## Pruebas que lo cuidan

- `pagos/dominio/intento_test.go`: cada transición, permitida o no.
- `pagos/adaptadores/mercadopago/ordenes_test.go`, `point_test.go`, `pagos_test.go` y `red_test.go`: qué error da
  cada respuesta.
- `pagos/adaptadores/sqlite/intentos_test.go` y `pago_unico_test.go`.
- `pos/servicio/limite_mp_test.go`, `limite_mp_integracion_test.go` y `poller_qr_test.go`: la espera ante 429 y el
  turno de cada intento.
- `pos/servicio/cobro_qr_lock_test.go`: los candados.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una transición | `pagos/dominio/intento.go`; pide cambiar antes el documento maestro |
| Cómo se entiende un error de Mercado Pago | `errorOrden` (`pagos/adaptadores/mercadopago/ordenes.go`) |
| Los tiempos de espera ante 429 | `pagos/servicio/limite_mp.go` |
| El ritmo de la caja | `tickCobrosQR` (`backend/cmd/server/main.go`) |
| Un poller nuevo | Que reciba el mismo `ControlLimiteMP`: candado, `PuedeConsultar`, `Registrar429` y `RegistrarExito` |
| Cuánto vive una orden | `mp_qr_vencimiento` en `config/features.json` |
