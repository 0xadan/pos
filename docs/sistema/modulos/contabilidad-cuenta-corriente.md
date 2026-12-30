# contabilidad: cuenta corriente

Los clientes, lo que deben y qué pasa por dentro cuando pagan, del lado del servidor. Leelo si vas a tocar el límite de
fiado, la imputación, la anulación de un cobro o la deuda inicial. Las tablas y las vistas están en
[Datos: cuenta corriente](../datos/cuenta-corriente.md): conviene leerlo antes. Los recorridos con la pantalla son
[fiado](../flujos/fiado.md), [cobro de cuenta](../flujos/cobro-de-cuenta.md) y
[cobro de cuenta con Mercado Pago](../flujos/cobro-de-cuenta-integrado.md). El índice está en
[contabilidad](contabilidad.md).

## Para qué está

Para saber cuánto debe cada cliente, desde cuándo, y qué parte de lo que paga hay que facturar. Las dos primeras salen
de los movimientos. La tercera es la que complica todo: un pago puede cubrir a la vez un fiado que ya tiene factura y
otro que no, así que hay que guardar **qué pago cubrió qué deuda**.

Con la llave `fiado_enabled` apagada no se puede fiar, cargar una deuda inicial ni subirla. Cobrar lo que ya se debe
sigue andando.

## El cliente

En `contabilidad/servicio/clientes.go`.

- **Alta**: con la deuda que traía, si la había, en la misma transacción. Sin límite escrito toma el general.
- **Límite**: 0 quiere decir sin límite. Si lo cambia un Cajero pide el PIN y queda en la auditoría; si lo cambia el
  Dueño, no deja rastro.
- **Baja**: solo el Dueño y solo con saldo cero. Se puede reactivar.
- **Antigüedad**: qué parte de la deuda está vencida y desde cuándo (`CalcularAntiguedad`,
  `contabilidad/dominio/antiguedad.go`). El plazo es el del cliente o, si no tiene, el general (30 días por defecto).

Para el límite hay dos preguntas distintas, y no coinciden en el borde:

| Pregunta | Función | Justo en el límite |
| :--- | :--- | :--- |
| ¿Este fiado necesita PIN? | `SuperaLimite` | No: solo si se pasa |
| ¿Cómo se muestra al cliente en la lista? | `EvaluarEstadoDeuda` | Ya figura como «Pasó su límite», aunque todavía no se pasó |

## Cómo se reparte un pago

Se paga siempre la deuda más vieja primero (`ImputarFIFO`, `contabilidad/dominio/imputacion.go`). Es una función pura:
recibe las deudas con lo que ya se les imputó y devuelve el reparto, sin tocar la base.

Encima hay tres usos, todos en `contabilidad/servicio/clientes.go`:

- **Entra un pago**: `imputar` lo reparte y `guardarImputaciones` escribe el resultado. Lo que sobra queda a favor
  (`cobro_cc_excedente`).
- **Entra un fiado y había plata a favor**: `aplicarRemanentes` la usa en ese momento. El fiado puede nacer pagado.
- **La pantalla pregunta antes de cobrar**: `simular` hace la misma cuenta sin escribir. La usan
  `PrevisualizarCobroCC` («Qué se paga») y `AptitudCobroCC` (si la factura va a pedir documento).

**Usar siempre estas funciones.** Al cobrar se calcula lo facturable antes y después de imputar; si los dos números no
coinciden, el cobro entero falla en vez de facturar mal.

## Todos los cobros pasan por el mismo lugar

`cobrarEnTx` (`contabilidad/servicio/clientes.go`) es el único camino que registra el pago de una deuda. Lo llaman el
cobro a mano, la transferencia confirmada, el QR aprobado y el pago tardío que alguien decide anotar. Un cambio en qué
se guarda al cobrar va ahí, una sola vez.

Cuando la plata **ya entró** (transferencia, QR, tardío) recibe un parámetro más y no vuelve a validar la deuda ni el
cliente: rechazar en ese punto dejaría plata cobrada sin anotar. Si la deuda bajó mientras tanto, lo que sobra queda a
favor.

## Devolver un fiado

`RegistrarDevolucionEnTx` recibe la transacción de `pos`. La parte fiada no devuelve plata: crea un ajuste que baja
primero la deuda de **esa** compra y, si ya estaba pagada, el resto queda a favor. El recorrido completo está en
[devolución](../flujos/devolucion.md).

## Anular un cobro

`AnularCobroCC` (`contabilidad/servicio/anulacion_cobro.go`). Sirve para un cobro mal cargado. Se anula entero, con
motivo y PIN. No devuelve plata: solo corrige lo anotado.

1. Exige turno abierto y cliente activo, y mira la factura de ese cobro. No deja, y dice qué hacer antes, si está
   vigente, en trámite o rechazada, si tiene una nota de crédito a medio hacer o si falta elegir a qué transferencia
   corresponde. Con la factura ya anulada entera por una nota de crédito, deja.
2. Crea un ajuste que devuelve la deuda y marca las imputaciones de ese cobro para que dejen de contar.
3. Si el cliente tenía otra plata a favor, la vuelve a aplicar a lo que se reabrió (`reaplicarSaldoAFavor`). Si eso
   llevara plata ya facturada a una compra que ya tiene factura, no deja anular (`saldo_ya_facturado`).
4. El importe se resta en el turno **abierto**, que puede no ser el del cobro. La respuesta trae `OtroTurno` para que la
   pantalla lo avise.

## Corregir la deuda inicial

`CorregirDeudaInicial` (`contabilidad/servicio/deuda_inicial.go`). Pide el valor viejo y el nuevo, motivo y PIN, y crea
un ajuste por la diferencia. No necesita turno, porque no mueve plata. Si la deuda inicial cambió desde que se abrió la
ventana responde `deuda_inicial_cambio`. Al bajarla, descuenta primero la deuda inicial y nunca una compra.

## Trampas

- **El saldo no se guarda**: se suma cada vez. Nunca agregar una columna con el saldo.
- **`ClaveSolicitud` viaja como puntero.** El servicio acepta que falte; el que la exige es el adaptador HTTP. Un camino
  nuevo que llame directo al servicio tiene que ponerla.
- **La misma clave no puede ser de dos cosas**, y da `clave_repetida`. La espera de transferencia y el QR miran los tres
  lugares. El cobro a mano no mira las esperas: si es de otro cliente, el choque aparece recién al confirmar la
  transferencia; si es del mismo, la espera ya quedó cancelada. La pantalla
  usa una clave nueva para cada cobro, así que no debería pasar.
- **Repetir con otros datos no se perdona.** `EsMismoCobroCC` compara lo pedido con lo guardado. Un dato nuevo en el
  pedido de cobro tiene que sumarse a esa comparación, o dos cobros distintos van a parecer el mismo.
- **El límite se controla más de una vez**: en `pos` antes de la transacción, para saber si pedir el PIN, y otra vez
  adentro, primero en `pos` y al final en `RegistrarCobroVentaEnTx`.
- **El nombre del cliente es un dato privado.** No va en los avisos por WebSocket.

## Pruebas que lo cuidan

- `backend/internal/contabilidad/dominio/imputacion_test.go`, `antiguedad_test.go` y `clientes_test.go`.
- `backend/internal/contabilidad/servicio/clientes_test.go`, `cobro_cc_clave_test.go`, `cobro_cc_receptor_test.go`,
  `devolucion_imputacion_test.go`, `anulacion_cobro_test.go` y `deuda_inicial_test.go`.
- `backend/internal/pagos/servicio/cobro_cuenta_anulado_test.go`: un cobro anulado frente a Cobros recibidos.
- `backend/internal/contabilidad/adaptadores/http/cobro_cc_clave_test.go`: la clave obligatoria.
- `frontend/e2e/caja-clientes.spec.ts`, `clientes-anular-cobro.spec.ts`, `clientes-deuda-inicial.spec.ts` y
  `clientes-vencido.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un dato del cliente | `contabilidad/dominio/clientes.go`, `contabilidad/adaptadores/sqlite/clientes.go`, `contabilidad/adaptadores/http/clientes.go`, una migración y `frontend/src/components/clientes/ModalCliente.svelte`. Paso a paso: la receta [Dato del cliente](../recetas/dato-del-cliente.md) |
| El orden en que se pagan las deudas | El orden de `DeudasConSaldo` (`contabilidad/adaptadores/sqlite/imputaciones.go`) y el de `CalcularAntiguedad`. Cambia qué se factura |
| Cómo se reparte un pago entre ellas | `ImputarFIFO` |
| Cuándo una deuda está vencida | `CalcularAntiguedad`; el plazo general se conecta con `ConPlazoFiado` |
| El límite de los clientes nuevos | `contabilidad/servicio/limite_defecto.go`; se cambia desde Configuración |
| Qué se guarda al cobrar una deuda | `cobrarEnTx` |
| Qué frena una anulación | `FacturaParaAnular` (`contabilidad/adaptadores/sqlite/anulacion_cobro.go`) y `Bloqueo` (`contabilidad/dominio/anulacion_cobro.go`) |
| La ficha y la lista de clientes | `frontend/src/components/clientes/` y `frontend/src/lib/clientesVista.ts` |

## Copia para el celular (T-AND2-01, ADR 0148)

`GET /api/celular/copia/clientes` (`ClientesParaCopia`) da de cada cliente activo el nombre y cuánto le queda de límite (`null` = sin límite), sin documento ni teléfono. Con el fiado apagado va vacía. Dueño y Cajero.
