# contabilidad: la caja

El turno, los movimientos de efectivo, los cierres, los lotes de tarjeta y las mermas, del lado del servidor. Leelo si
vas a tocar cualquiera de esas cosas. El recorrido del cierre con su pantalla, y qué pasa si se corta la luz, está en
[Cierre Z](../flujos/cierre-z.md). Qué guarda cada tabla y cómo se calcula el efectivo esperado, en [Datos: caja y
turnos](../datos/caja.md). El índice está en [contabilidad](contabilidad.md).

## Para qué está

Para responder dos preguntas: cuánta plata tendría que haber en el cajón, y si la que hay coincide.

La idea que ordena todo es el **arqueo ciego**: quien cuenta no ve antes cuánto tendría que haber. Por eso el efectivo
esperado no aparece en el Cierre X, y cada vez que se muestra queda en la auditoría: `EFECTIVO_ESPERADO_VISTO`, o
`ARQUEO_DECLARADO` si es con `F2`. El papel del Cierre Z sí lo lleva, porque el turno ya está cerrado.

## El turno

`AbrirTurno` (`contabilidad/servicio/turno.go`) guarda, en una transacción, el turno con su fondo inicial, la lista de
botones «Más usados» y la auditoría. Exige que no haya otro abierto: hay uno solo para todo el local. Después de guardar
prepara la búsqueda de la caja; si eso falla, el turno queda abierto igual.

`ExigirTurnoAbierto` es el control que usan los demás módulos antes de escribir plata. Corre dentro de la transacción de
quien lo llama, así que un Cierre Z no se puede meter en el medio.

## Retiros, ingresos y pagos a proveedor

`RegistrarMovimiento` (`contabilidad/servicio/movimientos.go`) guarda el movimiento y la auditoría, y pide abrir el
cajón e imprimir el comprobante, todo junto. El pago a proveedor exige un proveedor activo.

No avisa si se retira más de lo que hay: contestar eso revelaría el efectivo esperado.

**El motivo es el `concepto`**, hasta 80 letras. La ventana ya lo pide en los dos casos: opcional en el retiro,
obligatorio en el ingreso. Sale en el papel del movimiento, en el detalle del cierre (en un pago a proveedor, ahí va el
proveedor) y en la auditoría; vacío, no imprime su renglón. Quién lo exige está en dos lugares, y tienen que decir lo mismo:

- la pantalla, en `conceptoMovimiento` (`frontend/src/lib/modalesDinero.ts`), con el texto del error;
- el servidor, en `ValidarMovimiento` (`contabilidad/dominio/movimiento.go`), que saca los espacios y toma como vacío lo
  que quede en blanco. La ruta solo exige la clave.

**La clave repetida se busca antes de contestar un error del pedido.** Un reenvío igual devuelve el primer movimiento,
aunque el turno ya esté cerrado; con otros datos, o con un pedido que hoy no vale, contesta `clave_repetida`: el anterior
ya se registró, con otros datos. Si se vuelve obligatorio un dato, un envío que quedó pendiente sin él no se duplica,
pero tampoco se resuelve solo.

## Ver el efectivo sin cerrar

| Qué | Función | Qué muestra |
| :--- | :--- | :--- |
| Cierre X (`X`) | `CierreX` | El turno hasta ahora, **sin** esperado ni diferencia |
| Arqueo (`F2`) | `DeclararArqueo` | Lo contado contra lo esperado. Queda anotado y el turno sigue abierto |
| «Ver el efectivo del cajón» | `VerEfectivoEnCajon` | El esperado y de dónde sale. Pide el PIN, salvo con el Dueño ya verificado |
| Aviso de retiro | `AvisoRetiro` | Solo sí o no, y solo al Dueño verificado. No se audita, porque no dice cuánto hay |

En pantalla, las deudas cobradas sin efectivo van en su bloque, sin sumar al total vendido (`cobrosDigitales`,
`contabilidad/adaptadores/sqlite/cierres.go`); lo anulado va aparte. El papel no las separa: las suma a cada cuenta.

El aviso de retiro se prende al llegar a un monto que elige el Dueño (`efectivo_aviso_retiro_centavos`). Con 0 no avisa.

## El tablero del celular

`Tablero` (`contabilidad/servicio/tablero.go`) arma lo que ve el Dueño en `GET /api/celular/tablero` (RF-79). Solo lee.

- **Hoy** suma los pagos aprobados de ventas por su hora (`VentasEntre`, `contabilidad/adaptadores/sqlite/tablero.go`), con la
  regla del Cierre X: no resta devoluciones ni cuenta deudas cobradas. Ayer se corta a la misma hora.
- **Coincide con el Cierre X** cuando el turno es el del día. Si viene de ayer o hoy hubo más de uno, la app muestra
  además «Este turno», que sale de `resumenEntero`, igual que el X.
- **«Hoy» de la PC puede dar distinto:** ese informe va por la fecha de la venta y resta devoluciones.
- **Nunca trae el efectivo esperado ni el fondo**, por el arqueo ciego. Del último cierre, solo la diferencia.
- Si fallan los topes de facturación, lo demás se ve igual.

## El Cierre Z

`CerrarZViendo` (`contabilidad/servicio/cierres.go`). El orden exacto, qué lo frena y qué pasa en cada corte está en
[Cierre Z](../flujos/cierre-z.md).

Al reimprimir o listar, el esperado, lo contado y la diferencia salen de lo guardado; el desglose se vuelve a sumar.
`ReimprimirCierre` funciona sin turno abierto y deja rastro. Con un Cajero, `ListarCierres` y `ReimprimirCierre` alcanzan
solo los cierres que abrió o cerró él (`soloSuyos`); `UltimoCierre`, el que se ve al abrir, es el de cualquiera, sin la
diferencia si es de otro. `ResumenDiario` arma el texto para mandar por WhatsApp.

## Los lotes de tarjeta

Un lote es el paquete de cobros con el que una terminal cierra su día. Solo cuenta para las terminales que se cargan a
mano y con la llave `controlar_lotes` prendida, que viene apagada.

- **En el Cierre Z** se guarda cuánto se cobró en cada lote y, si alguien lo cargó, lo que dijo la terminal. Un lote
  pendiente o con diferencia no frena el cierre. Un dato mal puesto sí: un lote que no es de ese turno, repetido, con
  un importe imposible o marcado como conciliado sin importe (`ConciliarLotes`, `contabilidad/dominio/cierre.go`).
- **Después**, el Dueño compara con la liquidación y `ControlarLote` (`contabilidad/servicio/control_lote.go`) guarda el
  control en otra tabla. No toca el cierre, la caja ni las facturas.
- **Lo anulado o devuelto se resta** en el turno en que pasó: los cobros de cuenta anulados y lo devuelto en la tarjeta de
  una venta, entero o en parte (`anuladoDeLote`, `contabilidad/adaptadores/sqlite/control_lote.go`). El pago se cuenta
  hasta que se devuelve entero. La devolución se guarda sin lote (ADR 0024): si la venta tiene tarjetas de más de un
  lote, o una sin lote, una parte no resta de ninguno hasta que se devuelve toda la tarjeta.

El mismo lote puede cruzar varios turnos seguidos: `JuntarLotes` (`contabilidad/dominio/control_lote.go`) los une. Por
eso el control manda la lista de cierres que se estaba viendo; si en el medio hubo otro, responde `lote_cambio`. Una
diferencia se puede dar por cerrada solo con una nota.

## Notas y mermas

- **Notas para el turno que sigue** (RF-91, `contabilidad/servicio/notas_turno.go`): sin PIN, con o sin turno abierto,
  también para el Cajero. Se marcan hechas una sola vez. No van a la auditoría, porque la fila ya guarda quién y cuándo,
  ni avisan por WebSocket: otra pantalla las ve al volver a leerlas.
- **Mermas** (`contabilidad/servicio/mermas.go`): mercadería tirada o usada en el local. Guarda el costo de ese momento
  y, si el producto controla stock, lo descuenta en la misma transacción. No toca la caja. Los costos los ve solo el
  Dueño (`veCostos`, `contabilidad/adaptadores/http/mermas.go`).

## Trampas

- **El resumen de un cierre se suma por turno, no por hora.** `resumenEntero` no corta por fecha, para no perder un
  cobro si el reloj de la PC se atrasó en el medio. El único que corta es el Cierre X que se pide «hasta» un momento.
- **Un movimiento nuevo de plata tiene que entrar en `componentes`** (`contabilidad/adaptadores/sqlite/movimientos.go`).
  Si no, aparece como sobrante o faltante en cada cierre.
- **Las notas no llevan clave contra repetidos.** Si se pierde la respuesta y se vuelve a tocar, quedan dos. Las mermas
  sí: `POST /api/mermas` acepta `clave_solicitud`. Repetida devuelve la primera baja sin descontar stock de nuevo; con
  otros datos, 409 `clave_repetida`. Sin clave, cada pedido es una baja.
- **La lista de deudores y la de mermas se imprimen en el momento**, sin pasar por la cola: si la impresora no está, dan
  error y no se reintentan. Los demás papeles de este módulo van por la cola.

## Pruebas que lo cuidan

- `backend/internal/contabilidad/servicio/turno_test.go`, `movimientos_test.go` y `cierres_test.go`: apertura, efectivo
  esperado, bloqueos, tickets en espera y reloj que retrocede.
- `backend/internal/contabilidad/servicio/cierre_esperado_visto_test.go` y `efectivo_en_cajon_test.go`: que ver el
  esperado deje rastro. `auditoria_caja_test.go`: el rastro de las demás acciones. `aviso_retiro_test.go`: el aviso.
- `backend/internal/contabilidad/servicio/control_lote_test.go` y `backend/cmd/server/lotes_tarjeta_test.go`.
- `backend/internal/contabilidad/servicio/tablero_test.go`, `backend/cmd/server/celulares_tablero_test.go` y
  `frontend/e2e/celular-tablero.spec.ts`: el tablero contra el Cierre X.
- `backend/internal/contabilidad/adaptadores/http/mermas_test.go` y `notas_turno_test.go`.
- `frontend/e2e/caja-apertura.spec.ts`, `caja-cierre.spec.ts`, `aviso-retiro.spec.ts`, `lotes-tarjeta.spec.ts`,
  `mermas.spec.ts` y `notas-turno.spec.ts`.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un tipo nuevo de movimiento de caja | `contabilidad/dominio/movimiento.go`, `accionMovimiento` (`contabilidad/servicio/movimientos.go`), `componentes`, el papel en `hardware` y una migración |
| Qué frena el Cierre Z | `CerrarZViendo`, y su texto en `contabilidad/dominio/errores.go` |
| Un dato más en el resumen del cierre | `ResumenTurno` (`contabilidad/adaptadores/sqlite/cierres.go`), la pantalla y el papel |
| Un aviso de salud (copias, disco, ARCA, reloj, deuda vencida) | [Los avisos](contabilidad-avisos.md) |
| Que el motivo de un retiro sea obligatorio | `ValidarMovimiento`; `conceptoMovimiento`, cuyos mensajes dicen «del ingreso»; el rótulo «Motivo (opcional)» de `frontend/src/components/ModalMovimientoCaja.svelte`; y las pruebas: `movimiento_test.go`, `modalesDinero.test.ts` y las que retiran sin motivo (varias de Go en `contabilidad/`, y `frontend/e2e/modales-diseno-b.spec.ts`; puede haber más). Sin migración: los retiros viejos quedan sin él |
| La pantalla de mermas o lotes | `frontend/src/components/mermas/` y `frontend/src/views/LotesTarjeta.svelte` |
| La pantalla de notas | [La caja: las notas del turno](../frontend/caja.md#las-notas-del-turno) |
