# Módulo pos

El ticket, la venta, su cobro, sus devoluciones y los informes de lo vendido. Es la caja vista desde el
servidor. Este archivo es el índice: de acá se pasa a una de las tres partes. No hace falta para tocar cómo
habla el sistema con Mercado Pago (módulo [pagos](pagos.md)) ni con ARCA (módulo [fiscal](fiscal.md)).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| Lo que entra al ticket: escaneo, pesables, ofertas, descuentos, espera, visor del cliente | [El ticket](pos-ticket.md) |
| Cómo se cobra, qué se valida antes, qué pasa al confirmar | [El cobro](pos-cobro.md) |
| Devoluciones, señas, reimpresión, informes y rentabilidad | [Devoluciones e informes](pos-devoluciones-e-informes.md) |

De punta a punta, desde la tecla hasta la impresora: [venta en efectivo](../flujos/venta-efectivo.md),
[cobro mixto](../flujos/cobro-mixto.md) y [devolución](../flujos/devolucion.md).

Palabras que se repiten. **Tramo**: cada pago de una venta que se paga con más de un medio. **Integrado**: un
cobro que hace Mercado Pago y el sistema sigue solo (QR, Point o una transferencia que se espera). **A mano**:
el cajero dice que ya cobró, sin que el sistema lo compruebe. **La C**: la factura que se pide con la tecla `C`
para la parte en efectivo o fiado.

## Servicios principales

Las rutas cortas de acá (`pos/servicio/…`) cuelgan de `backend/internal/`.

Hay un solo servicio: `Servicio`, en `backend/internal/pos/servicio/servicio.go`. Sus métodos están repartidos en
archivos por tema (`ticket.go`, `cobro.go`, `devolucion.go`, `espera.go`…). Se arma con `NuevoCompleto` y se
completa con métodos `Con…` y `Fijar…` que llama `run` (`backend/cmd/server/main.go`).

Al lado está `Repartidor` (`repartidor.go`), que convierte una venta confirmada en los pedidos de cajón,
factura e impresión.

Las reglas puras (qué suma, qué se puede hacer en cada estado, cómo se prorratea) están en
`backend/internal/pos/dominio/`, sin base ni red.

## Puertos y adaptadores

`pos` les pide a otros módulos casi todo lo que no es el ticket. Cada puerto está declarado en `pos/servicio/` y se
cumple en una carpeta de `backend/internal/pos/adaptadores/`:

| Puerto | Para qué | Adaptador |
| :--- | :--- | :--- |
| `Catalogo`, `Stock` | Buscar productos y precios; bajar y reponer stock | `catalogo` |
| `VerificadorTurno`, `Clientes`, `RegistradorCobros`, `RegistradorDevoluciones` | Turno abierto, saldo, guardar los pagos y lo fiado | `contabilidad` |
| `Pagos`, `PagosQR`, `Comisiones` | Cuentas de cobro, intentos, Mercado Pago, comisiones | `pagos` |
| `CuitsFacturables`, `ComprobantesVenta`, `NotasCredito` | Con qué CUIT se puede facturar, reservar la nota de crédito | `fiscal` |
| `Ofertas` | Ofertas vigentes y avisos al cajero | `ofertas` |
| `VerificadorPIN` | PIN del Dueño y permisos de cada cajero | `usuarios` |
| `ImpresoraInforme` | Imprimir informes en el momento | `impresora` |
| `Repositorio` | Las tablas propias | `sqlite` |

Los adaptadores de `contabilidad`, `catalogo`, `pagos` y `fiscal` tienen una función `traducir…`: un error de
dominio del otro módulo pasa con su código y su texto, salvo unos pocos que cambian. Lo demás sale como error
interno (500). Ojo: `ofertas` traduce uno solo y algunas consultas de `fiscal`, ninguno.

Otros puertos no tienen carpeta propia y se conectan directo en `run`: `PublicadorOutbox` (la cola),
`AvisadorQR` (los avisos por WebSocket) y `CoordinadorCuentaMP` (para no consultar dos veces a la vez la misma
cuenta de Mercado Pago).

## Tablas propias

`venta`, `item_venta`, `devolucion`, `devolucion_item` y `devolucion_tramo`. Qué guarda cada una está en
[Datos: ventas y devoluciones](../datos/ventas.md). Los pagos **no** son de este módulo: la fila de `pago` la
inserta `contabilidad`, dentro de la transacción que abre `pos`. Ver [Datos: cobros](../datos/cobros.md).

## Rutas

La lista sale con `grep '| pos |' docs/sistema/generado/rutas.md`. Se registran en
`backend/internal/pos/adaptadores/http/rutas.go`. En general:

- `/api/caja/ticket/…` trabaja sobre el ticket abierto **de esa pantalla**: el servidor lo busca por el
  dispositivo de la sesión. Empezar un cobro admite además `venta_id` y `total_centavos`, para no cobrar otro ticket
  ni un total viejo por error; son opcionales, y devolver las partes lo exige. La excepción es `reimprimir-ultimo`, que usa la última venta
  cobrada.
- El resto de `/api/caja/…` es de la caja en general: tickets en espera, panel, búsqueda, cajón.
- `/api/ventas/{id}/…` trabaja sobre una venta en particular.
- `/api/informes/…`: ventas la ve también el Cajero; rentabilidad, mapa y control, solo el Dueño.

Los errores con código `datos_invalidos` y parecidos salen como 400, un PIN incorrecto o una acción sin permiso
como 403, lo que no existe como 404 y los demás errores de dominio como 409 (`estadoDe`, en `rutas.go`), también
`pin_requerido`. El PIN bloqueado por intentos sale 429 y un error que no es de dominio, 500 (`responderFallo`).
La pantalla decide por el código, no por el texto.

## Eventos

| Evento | Quién lo publica | Quién lo maneja |
| :--- | :--- | :--- |
| `VentaConfirmada` | El cobro, en la misma transacción que la venta | `Repartidor`, acá mismo |
| `CajonAperturaPedida` | `Repartidor`, la devolución y «Abrir el cajón». También `contabilidad` (movimientos de caja y cobros de cuenta), con su propio formato | `hardware` |
| `TicketImpresionPedida` | `Repartidor` y la reimpresión | `hardware` |
| `VentaFacturacionPedida` | `Repartidor` | `fiscal` |

Cómo funcionan la cola y los reintentos está en [Trabajo en segundo plano](../arquitectura/segundo-plano.md).
Los avisos a la pantalla por WebSocket son `ticket_visor`, `venta_visor` y los que empiezan con `cobro_`, salvo
`cobro_cc_cambio`, que es de `contabilidad`. Están en [`generado/eventos.md`](../generado/eventos.md).

## Quién depende de él

- `hardware` le pide los datos del ticket para imprimirlo (`DatosTicket`, en `pos/servicio/ticket_impreso.go`).
- `ofertas` le pide lo vendido y lo ganado con cada oferta (`pos/servicio/ofertas_analisis.go`).
- `compras_ia` usa sus informes y su búsqueda para el asistente.
- `contabilidad` no lo puede importar. Le pasa la transacción del Cierre Z a `CancelarEsperaPorCierre`, que se
  conecta en `run` con `ConCancelarEspera`.
- **Casi todos leen `venta`, `item_venta` o `devolucion` por SQL**, sin pasar por acá: `contabilidad`, `pagos`,
  `fiscal`, `catalogo`, `ofertas`, `hardware` y `shared`. Antes de cambiar una columna o un estado, buscar la
  tabla en todo `backend/internal/`.

## Reglas que no se rompen

Están en `.claude/rules/cobros.md`, `.claude/rules/dinero.md` y, para lo que se factura, `.claude/rules/arca.md`.
Las que más se tocan desde acá:

- Nada que salga a la red va dentro de la transacción de la venta.
- El efectivo, el fiado y lo cobrado a mano funcionan sin internet.
- `pos/dominio` y `pos/servicio` no importan `pagos`, `catalogo` ni `contabilidad`
  ([Entre módulos](../arquitectura/entre-modulos.md)).

## Trampas

- **Una dependencia `Con…` sin conectar no frena el arranque.** Solo sale la advertencia «dependencias sin
  conectar». Casi siempre la función queda apagada; algunas dan error al usarse, y sin `ConControlarLotes` el
  lote y el cupón pasan a ser obligatorios.
- **Las acciones con PIN leen dos veces.** Las comunes leen, validan y escriben en una sola transacción. Las que
  piden PIN leen primero, piden el PIN sin transacción abierta y vuelven a leer adentro. Si algo cambió en el
  medio responden un error, casi siempre `ticket_modificado`. Una validación nueva va en los dos momentos:
  antes, para no pedir el PIN de gusto; adentro, porque es la que vale.
- **`IntentosDeVenta` no trae las partes devueltas.** El filtro está en el SQL de `pagos`
  (`pagos/adaptadores/sqlite/intentos.go`). Una consulta nueva sobre `intento_cobro` que no lo repita cuenta
  como cobrada plata que ya volvió.

## Celulares (T-AND1-02)

- Una venta puede ser de un celular: `venta_celular.go` da el estado (`GET /api/celular/ventas/{id}`), la primera impresión
  y la caja del celular. Desde un celular el cobro lleva `venta_id` y total, un solo medio y nada de cajón (`cobro.go`).
- `cancelar_celular.go`: la PC cancela la venta de un celular con motivo y «Cancelar igual». Lo que decide cada caso está
  en [venta desde el celular](../flujos/venta-desde-celular.md). El visor no se muestra para una venta de celular.

## Pruebas que lo cuidan

- `backend/internal/pos/dominio/*_test.go`: reglas puras, con tablas de casos.
- `backend/internal/pos/servicio/*_test.go`: casos de uso con SQLite en un archivo temporal y adaptadores falsos.
  `fallas_*_test.go` prueban cortes, disco lleno y saltos de reloj.
- `backend/internal/pos/adaptadores/http/*_test.go`: códigos de respuesta y formato.
- `backend/cmd/server/contratos_test.go`: los nombres de eventos y acciones que se repiten entre módulos.
- `frontend/e2e/caja-*.spec.ts` y `cobro-*.spec.ts`: la caja completa en un navegador.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una acción nueva de la caja | Método en `pos/servicio/`, ruta en `pos/adaptadores/http/rutas.go` y su permiso en `backend/internal/shared/permisos/rutas.go` |
| Un estado o un paso de la venta | `pos/dominio/estados.go`; pide cambiar antes el documento maestro |
| Un error nuevo para el cajero | `pos/dominio/errores.go`, y `estadoDe` si no es 409 |
| Una acción que queda en la auditoría | `Acciones()` en `pos/servicio/servicio.go` |
| Algo que pasa después de cobrar | `pos/servicio/repartidor.go` y `pos/servicio/eventos.go` |
