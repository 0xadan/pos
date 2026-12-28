# Módulo pagos

Las cuentas donde entra la plata y todo lo que habla con Mercado Pago. Este archivo es el índice: de acá se pasa a
una de las tres partes. No decide cuándo una venta queda cobrada: eso es de `pos` ([El cobro](pos-cobro.md)).
Tampoco inserta las filas de `pago`, que son de [contabilidad](contabilidad.md).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| Una cuenta de cobro, su conexión con Mercado Pago, las comisiones | [Cuentas y comisiones](pagos-cuentas.md) |
| Los pedidos a Mercado Pago, los estados de un intento, quién consulta y cada cuánto | [Intentos y Mercado Pago](pagos-mercadopago.md) |
| La plata que entra sin ticket | [Cobros recibidos](pagos-cobros-recibidos.md) |

De punta a punta, con la pantalla: [QR](../flujos/cobro-qr.md), [Point](../flujos/cobro-point.md),
[transferencia](../flujos/cobro-transferencia.md) y [tarjeta a mano](../flujos/cobro-tarjeta-manual.md).

Palabras que se repiten. **Intento**: un cobro que se empezó, salga bien o mal. **Orden**: el pedido de cobro que
se crea en Mercado Pago para un QR o un Point. **Point**: la terminal de tarjeta de Mercado Pago, que recibe el
monto sola. **Token**: la clave que da acceso a una cuenta de Mercado Pago. **429**: la respuesta con la que
Mercado Pago pide esperar porque recibió demasiados pedidos. **Poller**: una tarea que pregunta cada tanto.

**La división que más confunde:** `pagos` sabe *cómo* se le pide algo a Mercado Pago y guarda el intento. *Cuándo*
se pide, y qué le pasa a la venta con la respuesta, lo decide `pos` (`cobro_qr.go`, `seguidor_qr.go` y
`poller_qr.go`, en `backend/internal/pos/servicio/`). Para una deuda, lo decide `contabilidad`.

## Servicios principales

Las rutas cortas (`pagos/servicio/…`) cuelgan de `backend/internal/`.

Hay un solo `Servicio` (`pagos/servicio/servicio.go`), repartido en archivos por tema. Se arma con `Nuevo` y se
completa con métodos `Con…` que llama `run` (`backend/cmd/server/main.go`). `ControlLimiteMP`
(`pagos/servicio/limite_mp.go`) va aparte: `run` crea **uno solo** y se lo pasa a `pagos`, `pos` y `contabilidad`.

Las reglas puras están en `pagos/dominio/`: qué estados sigue un intento, qué pago es una transferencia, qué
comisión rige.

## Puertos y adaptadores

Los puertos de Mercado Pago están en `pagos/dominio/` y los elige `run` con la variable `POS_MP`.

| Puerto | Para qué | Adaptador real | Falso |
| :--- | :--- | :--- | :--- |
| `CuentasMP` | Comprobar un token, listar sucursales, cajas y terminales | `mercadopago` | `falso` |
| `OrdenesMP` | Crear, consultar y cancelar la orden de un QR | `mercadopago` | `falso` |
| `TerminalTarjeta` para Point | Lo mismo en la terminal | `mercadopago` | `falso` |
| `PagosMP` | Buscar los pagos que entraron a una cuenta | `mercadopago` | `falso` |
| `TerminalTarjeta` a mano | Aceptar los datos de un cupón | `manual` | `falso`, con `POS_TERMINAL` |

`TerminalTarjeta` se conecta **dos veces**: `ConTerminal` para la tarjeta a mano y `ConPoint` para el Point. El
resto son adaptadores comunes: `sqlite` (las tablas), `http` (las rutas) y `usuarios` (el PIN del Dueño).

`POS_MP=falso` simula a Mercado Pago dentro del programa. Lo usan `make dev` y las pruebas de la caja.

## Tablas propias

`cuenta_cobro`, `comision_cobro`, `comision_informada`, `intento_cobro`, `cobro_recibido`,
`cobro_recibido_consulta`, `cobro_retencion`, `cobro_ticket_espera` y `transferencia_a_elegir`. Qué guarda cada una
está en [Datos: cobros](../datos/cobros.md) y [Datos: cobros recibidos](../datos/cobros-recibidos.md).

`cuit_monotributo` es de `fiscal`, pero el alta, la edición y la baja de un CUIT se hacen acá. `intento_cobro_cc`,
el intento de una deuda, es de `contabilidad`.

## Rutas

La lista sale con `grep '| pagos |' docs/sistema/generado/rutas.md`: CUIT, cuentas, conexión con Mercado Pago,
comisiones, cobros recibidos y transferencias a elegir. **Las rutas para cobrar un ticket son de `pos`**
(`/api/caja/ticket/cobro-qr` y las demás).

Que una ruta diga «Cajero y Dueño» no quiere decir que un Cajero pueda hacer el cambio solo: todo cambio en una
cuenta pide el PIN del Dueño dentro del servicio.

## Eventos

Publica uno solo en la cola (el outbox): `CobroRecibidoFacturacionPedida`, que pide la factura de un cobro
recibido y lo maneja `fiscal`. Por WebSocket manda `cobros_recibidos_nuevos` y `cobros_recibidos_estado`. Los
avisos `cobro_qr…` de la espera los manda `pos`.

## Quién depende de él

- **`pos`** lo usa por `pos/adaptadores/pagos/` (`adaptador.go` y `qr.go`): cuentas, intentos, órdenes,
  comisiones, y unir un pago con un cobro recibido.
- **`contabilidad`** lo usa por dos carpetas: `adaptadores/transferencias/` (esperar una transferencia de una
  deuda) y `adaptadores/integrados/` (cobrar una deuda con QR).
- **`compras_ia`** lee cuentas, comisiones y cobros recibidos para el asistente. Nunca el nombre de quien pagó.
- **El Cierre Z y `fiscal`** lo llaman desde funciones conectadas en `run`: qué facturas pedir al cerrar, si un
  cobro se devolvió y si facturarlo duplica otra factura.
- **Varios leen sus tablas por SQL**, sin pasar por acá: `fiscal`, `contabilidad`, `pos`, `catalogo`, `hardware`
  y `shared`. Antes de cambiar una columna o un estado, buscar la tabla en todo `backend/internal/`.

Un error de este módulo llega a la caja traducido por esos adaptadores: conserva su código, y la pantalla decide
por el código. El 429 viaja con cuántos segundos hay que esperar.

## Reglas que no se rompen

`.claude/rules/cobros.md` (claves, consultar antes de reintentar, un pago para una sola venta),
`.claude/rules/seguridad.md` (el token) y `.claude/rules/consultas-externas.md` (a dónde se puede salir y cuándo).

## Trampas

- **Nada que llame a Mercado Pago va dentro de una transacción.** Los métodos que salen a la red no reciben la
  transacción como parámetro; los que la reciben, no salen.
- **«Sin respuesta» no es «no se cobró».** El cliente de Mercado Pago separa los dos casos. Ver
  [Intentos y Mercado Pago](pagos-mercadopago.md).
- **Apagar la integración no apaga los pollers.** Lo que quedó abierto se sigue hasta resolverlo.
- **`pagos` no importa a `pos` ni a `contabilidad`.** Cuando se reconecta una cuenta les avisa con una función que
  conecta `run` (`ConAlReconectarMP`).

## Pruebas que lo cuidan

- `pagos/dominio/*_test.go`: transiciones, clasificación de pagos, comisiones.
- `pagos/adaptadores/mercadopago/*_test.go`: el cliente contra un servidor HTTP de prueba. Nunca contra el real.
- `pagos/adaptadores/sqlite/pago_unico_test.go` y `reglas_base_test.go`: lo que impide la base.
- `pagos/servicio/*_test.go`: cuentas, cobros recibidos y facturación.
- `pagos/casoscobro/`: una tabla de casos que corren los dos motores de cobro con QR, el de una venta y el de una
  deuda (`tabla_cobro_mp_test.go`, en `pos/servicio` y en `pagos/servicio`).

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato nuevo de la cuenta | `pagos/dominio/entidades.go`, `pagos/adaptadores/sqlite/repositorio.go`, `pagos/adaptadores/http/rutas.go` y una migración |
| Un pedido nuevo a Mercado Pago | El puerto en `pagos/dominio/`, sus dos adaptadores, y siempre por el control de 429 |
| Un medio integrado nuevo | Lo anterior, y además el motor en `pos/servicio/`: `cobro_point.go` es el ejemplo. Todo lo demás que toca un medio: la receta [Medio de cobro](../recetas/medio-de-cobro.md) |
| Un error nuevo para la caja | `pagos/dominio/errores.go` y la traducción en `pos/adaptadores/pagos/` |
| Los valores por defecto de la integración | `config/features.json` y `config/cobros_recibidos.json` |
