# Módulo contabilidad

La caja y la cuenta de los clientes: el turno, el efectivo que entra y sale, el Cierre Z, el fiado y el cobro de
deudas. Este archivo es el índice: de acá se pasa a una de las partes. No cubre cómo se cierra una venta
([pos](pos.md)), cómo se le pide algo a Mercado Pago ([pagos](pagos.md)) ni cómo se emite una factura
([fiscal](fiscal.md)).

## Para qué está

| Quiero cambiar | Documento |
| :--- | :--- |
| Abrir la caja, un retiro, el conteo, el Cierre X o Z, los lotes de tarjeta, las mermas | [La caja](contabilidad-caja.md) |
| Los avisos de Hoy, de la caja y del Cierre Z: copias, disco, ARCA, reloj, deuda vencida | [Los avisos](contabilidad-avisos.md) |
| Un cliente, el límite, qué pago cubre qué deuda, anular un cobro, la deuda inicial | [Cuenta corriente](contabilidad-cuenta-corriente.md) |

De punta a punta, con la pantalla: [fiado](../flujos/fiado.md), [cobro de cuenta](../flujos/cobro-de-cuenta.md),
[cobro de cuenta con Mercado Pago](../flujos/cobro-de-cuenta-integrado.md) y [Cierre Z](../flujos/cierre-z.md).

Palabras que se repiten. **Turno**: desde que se abre la caja hasta el Cierre Z. **Cierre X**: un informe de cómo va el
turno, que no cierra nada. **Cierre Z**: cierra el turno. **Efectivo esperado**: cuánta plata tendría que haber en el
cajón. **Arqueo**: contarla y comparar. **Fiado**: vender para que se pague después. **Cobro de cuenta**: cobrar esa
deuda. **Imputar**: asignar un pago a una deuda. **A favor**: plata que el cliente dejó de más.

## Servicios principales

Las rutas cortas (`contabilidad/servicio/…`) cuelgan de `backend/internal/`.

Hay un solo `Servicio` (`contabilidad/servicio/servicio.go`), repartido en archivos por tema. Lo arma `run`
(`backend/cmd/server/main.go`) con `NuevoConFlags` y lo completa con muchos métodos `Con…`. Las reglas puras están en
`contabilidad/dominio/`.

**Casi todo lo que este módulo le pide a otro es una función que conecta `run`**, porque su servicio y su dominio no
importan a los demás. Las que más se buscan:

| Método | Qué conecta | Para qué |
| :--- | :--- | :--- |
| `ConCancelarEspera` | `CancelarEsperaPorCierre`, de `pos` | El Cierre Z cancela los tickets en espera |
| `ConFacturasCobros` | `PedirFacturasDelCierre`, de `pagos` | El Cierre Z pide las facturas de los cobros recibidos |
| `ConBackup` | `BackupCierreZ`, de `backups` | La copia de seguridad después del Cierre Z |
| `ConVinculoCobros` | `VincularTransferenciaManual`, de `pagos` | Unir un cobro de cuenta anotado a mano con la plata que entró |
| `ConReceptorCC` | Reglas de `fiscal` | Saber si la factura exige el documento del cliente |
| `ConDescuentoMerma` | `DescontarMermaTx`, de `catalogo` | Una merma descuenta stock |

`ConReceptorCC` solo consulta y `ConBackup` corre después de guardar. Las demás reciben la transacción abierta: si
fallan, se deshace todo. La excepción es `ConVinculoCobros`, que corre en un punto de guardado propio (una parte de la
transacción que se puede deshacer sola): si falla, el cobro queda igual.

Dos tareas de fondo consultan cada 2 segundos y solo mientras hay algo abierto: `VueltaCobrosIntegrados` (deudas que se
pagan con QR) y `VueltaTransferencias` (deudas que se pagan por transferencia).

## Puertos y adaptadores

| Puerto | Para qué | Adaptador |
| :--- | :--- | :--- |
| `TransferenciasCC` | Buscar una transferencia y saber si ya se usó | `adaptadores/transferencias`, sobre `pagos` |
| `CobrosIntegrados` | Cargar, consultar y cancelar la orden de una deuda | `adaptadores/integrados`, sobre `pagos` |
| Disco | Cuánto espacio queda, para el aviso | `adaptadores/disco`; `falso` en pruebas |
| Impresora | Lista de deudores y de mermas | `adaptadores/impresora`, sobre `hardware` |

Además están `sqlite` (las tablas) y `http` (las rutas, en `rutas.go`).

## Tablas propias

La lista sale con `grep '| contabilidad |' docs/sistema/generado/tablas.md`. Qué guarda cada una está en
[Datos: caja y turnos](../datos/caja.md) y [Datos: cuenta corriente](../datos/cuenta-corriente.md); la fila de `pago` y
los intentos, en [Datos: cobros](../datos/cobros.md).

**`pago` es de este módulo aunque el cobro sea de una venta.** La inserta `RegistrarCobroVentaEnTx`
(`contabilidad/servicio/clientes.go`), con la transacción que abrió `pos`.

## Rutas

La lista sale con `grep '| contabilidad |' docs/sistema/generado/rutas.md`. Van por tema: `/api/caja/…` para el turno y
los cierres, `/api/clientes/…` para la cuenta, `/api/lotes-tarjeta`, `/api/mermas`, `/api/notas-turno`,
`/api/salud/avisos` y `/api/configuracion/fiado/limite`.

Los errores del pedido salen como 400, un PIN incorrecto como 403, lo que no existe como 404, un PIN bloqueado como
429 y los demás errores de dominio como 409 (`responderFallo`, en `contabilidad/adaptadores/http/rutas.go`). Una
acción que el Cajero no puede hacer da 403 antes de llegar al módulo (`backend/internal/shared/permisos/`). La
pantalla decide por el código, no por el texto.

## Eventos

| Evento de la cola | Cuándo sale | Vence |
| :--- | :--- | :--- |
| `CajonAperturaPedida` | Retiro, ingreso, pago a proveedor y cobro de cuenta en efectivo | 60 segundos |
| `CajaImpresionPedida` | Movimiento, Cierre X, Cierre Z, comprobante de un cobro de cuenta | 120 segundos |
| `CobroCCFacturacionPedida` | Un cobro de cuenta con algo para facturar. Lo maneja `fiscal` | No vence |

Los dos primeros los maneja `hardware`. Por WebSocket (avisos al instante) salen `cobro_cc_cambio` y
`esperas_cuenta_cambio`. **Van sin datos a propósito**: la pantalla vuelve a leer la lista.

## Quién depende de él

- **`pos`**, por `pos/adaptadores/contabilidad`: exige el turno abierto, registra los pagos de la venta, el fiado y las
  devoluciones, y lee el cliente del ticket.
- **`hardware`** le pide los datos de lo que imprime: movimientos, cierres y comprobantes.
- **`compras_ia`** usa sus lecturas para el asistente.
- **`fiscal` y `pagos`** leen sus tablas por SQL, sobre todo `pago`, `movimiento_cc` y las vistas de lo facturable.
  Antes de cambiar una columna, buscar la tabla en todo `backend/internal/`.

## Reglas que no se rompen

`.claude/rules/cobros.md` (claves, cuenta corriente y Cierre Z), `.claude/rules/arca.md` (qué se factura de un cobro de
cuenta), `.claude/rules/dinero.md` y `.claude/rules/seguridad.md` (qué pide PIN y qué se audita).

## Trampas

- **`Dueño con PIN` en el código no es pedir el PIN.** `DuenoConPIN` solo comprueba que el Dueño ya configuró uno y
  trae su identificador. El que pide el PIN es `autorizarConPIN`.
- **La clave de la solicitud se mira antes que el turno, la deuda y el cliente.** Así, repetir un pedido cuya respuesta
  se perdió devuelve lo primero que se guardó, aunque la caja ya se haya cerrado. El PIN va antes que la clave: al
  repetir se puede volver a pedir. Al anular un cobro o corregir la deuda inicial, también se valida antes el pedido.
- **Un método `Con…` sin conectar no frena el arranque.** Sale la advertencia «dependencias sin conectar»
  (`SinConectar`, en `contabilidad/servicio/cableado.go`) y la función queda apagada, o da error al usarse.
- **Point no cobra deudas.** La tabla y las rutas ya lo admiten, pero el servidor responde `no_disponible`. Está en
  pausa por el ADR 0128; la tarjeta de una deuda se anota a mano.

## Celulares (T-AND1-02)

- Los cobros de deuda desde un celular (`cobro_celular.go`, `cobro_integrado.go`, `espera_transferencia.go`) quedan atados al
  dispositivo que los inició: `espera_transferencia_cc.dispositivo_id` y `pago_celular` (migración 0135). Un pago de ese cliente
  sin anotar frena cualquier cobro desde un celular (`pago_sin_anotar`); la tarjeta se rechaza (`tarjeta_en_la_caja`).
- Desde un celular no se publica `CajonAperturaPedida`, ni en un cobro de deuda en efectivo.
- `contabilidad/adaptadores/http/celular.go` quita documento y teléfono de los clientes para un celular (`sinDatosPersonales`), y la
  previa de cobro no manda el receptor.
- El Cierre Z (`ticket_en_curso`) dice qué celular tiene una venta abierta: `GET /api/caja/tickets-celular` (`TicketsCelular`
  en `cierres.go`), solo lectura. La cancelación es de `pos` (ver [venta desde el celular](../flujos/venta-desde-celular.md)).

## Pruebas que lo cuidan

- `backend/internal/contabilidad/dominio/*_test.go`: reglas puras, con tablas de casos.
- `backend/internal/contabilidad/servicio/*_test.go`: casos de uso con SQLite en un archivo temporal.
- `backend/internal/contabilidad/adaptadores/http/*_test.go`: rutas, claves repetidas y los cobros con Mercado Pago
  falso.
- `backend/internal/contabilidad/adaptadores/sqlite/*_test.go`: lo que impide la base.
- `backend/cmd/server/cierre_test.go` y `clientes_test.go`: el programa entero.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Una acción nueva | Método en `contabilidad/servicio/`, ruta en `contabilidad/adaptadores/http/rutas.go` y su permiso en `backend/internal/shared/permisos/rutas.go` |
| Algo que necesita de otro módulo | Un campo en `Servicio`, un método `Con…` y su conexión en `run`. Si falta conectarlo, `SinConectar` lo avisa al arrancar |
| Un error nuevo para el cajero | `contabilidad/dominio/errores.go`, y `responderFallo` si no es 409 |
| Lo que sale impreso de la caja | `backend/internal/hardware/dominio/` |
