# Receta: agregar un medio de cobro

Para que se pueda cobrar de una forma nueva. Es la receta más cara: el medio aparece en la base, el cobro, las
facturas, el cierre, los informes y lo impreso. No sirve para sumar otra cuenta u otra terminal del mismo tipo: eso se
carga en Configuración, sin programar. Está pensada para leerse casi sola: abajo dice qué sección de otro documento
hace falta y cuándo.

## Antes de empezar

**¿Es un medio nuevo, o una forma nueva de uno que ya existe?** Es la pregunta que más trabajo ahorra. Hoy hay cinco:
`EFECTIVO`, `TRANSFERENCIA`, `QR`, `TARJETA` y `FIADO`.

| Caso | Qué lleva |
| :--- | :--- |
| Otra terminal o cuenta que se anota a mano (otro posnet, una billetera que se puede cargar como transferencia) | Nada: es otra cuenta de cobro |
| Una terminal que se maneja sola, como Point con la tarjeta | Solo el camino A: sigue siendo `TARJETA` |
| Algo que el cliente, el contador o ARCA distinguen, anotado a mano | Solo el camino B |
| Lo mismo, pero que se cobra solo | Los dos |

Un medio nuevo es un cambio de requisitos: lo aprueba el Dueño y lleva su lámina. Tiene que contestar **si se factura
siempre** (los digitales, sí: RN-04), **si da vuelto**, **si paga comisión**, **si sirve para cobrar una deuda** y
**cómo se devuelve**.

Qué más leer, y solo esto: [Migración](migracion.md#rehacer-una-tabla) para la base,
[qué se factura](../modulos/fiscal-politica.md#qué-se-factura), la receta [Atajo](atajo.md) para la tecla y
`.claude/rules/cobros.md`. Para el camino A, además, [Sistema externo](sistema-externo.md).

## Camino B: un valor nuevo en la lista, anotado a mano

**A quién imitar.** Si solo pide la cuenta donde entró la plata, a **QR a mano**. Si pide cupón, lote o cuotas, a
**tarjeta a mano**, que tiene reglas propias en cada paso. Es digital si entra a una cuenta: se factura solo, y el
Cajero lo confirma con el PIN del Dueño.

El orden que menos rehace es el de los pasos. Las rutas cortas cuelgan de `backend/internal/`.

### 1. La base

| Tabla | Qué hacer |
| :--- | :--- |
| `pago` | Siempre: su `CHECK` tiene los cinco medios. Hay que rehacerla con sus 10 índices y 7 triggers, y la apuntan 8 tablas |
| `cuenta_cobro` | Una columna `admite_…` nueva entra con `ALTER TABLE`. Pero un `CHECK` exige que admita transferencia, QR o tarjeta: una cuenta que tenga **solo** el medio nuevo obliga a rehacerla |
| `comision_cobro`, `comision_informada` | Si paga comisión, y la segunda solo si la informa Mercado Pago. Nadie las apunta |
| `devolucion_tramo`, `intento_cobro`, `intento_cobro_cc` | Solo con el camino A |

### 2. El cobro de la venta

| Archivo | Funciones |
| :--- | :--- |
| `pos/dominio/cobro.go` | Constante `Medio…`, `esMedioPagoValido`, `CuentaCobro.AdmiteMedio`, `validarCobroTramos`, `ResumenCobro` |
| `pos/servicio/cobro.go` | `CobrarTicket`: la lista de tramos que van a la auditoría `COBRO_DIGITAL_MANUAL`. El PIN al Cajero sale solo de `IncluyeDigital` |
| `pos/servicio/cobro_parcial.go` | `vincularCobrosRecibidos`; con el camino A, también `medioDe`, `tramoDeIntento`, `confirmarIntegrado` y `etiquetaPago`, y `ValidarTramoIntegrado` en `pos/dominio/cobro.go` |
| `pos/servicio/validacion_fiscal.go` | `aperturaDeCierre` |
| `pos/adaptadores/contabilidad/adaptador.go` | `RegistrarCobroVenta`: su `esDigital` marca el pago como confirmado a mano |
| `pos/adaptadores/pagos/adaptador.go` | `ObtenerCuenta` copia los `admite_…`. Si falta el nuevo, la caja rechaza todo cobro con ese medio |
| `contabilidad/dominio/clientes.go` y `contabilidad/servicio/clientes.go` | `ValidarCobroVenta`, `Admite`; `RegistrarCobroVentaEnTx` |

**Dos trampas en `validarCobroTramos`.** El caso que comparten transferencia y QR termina en «si es transferencia…, y si
no, QR»: un medio sumado ahí se suma como QR. Y el `switch` no tiene `default`: uno que está en `esMedioPagoValido` y
no tiene caso cuenta para el total y no queda en la lista de pagos. Lo frena después `ValidarCobroVenta`, con un error que
no nombra el medio: «Elegí al menos un medio de pago.» o «La suma de los pagos tiene que ser igual al total del ticket.».

**Si imita a tarjeta a mano**, además: el recargo por cuotas (`cobrar` en `pos/adaptadores/http/cobro.go`, y
`CobrarTicket`), `ExigirLoteYCupon` (en `pos/dominio/cobro.go` y `contabilidad/dominio/clientes.go`) y los lotes del cierre,
que filtran por `TARJETA` (`ResumenTurno` y `contabilidad/adaptadores/sqlite/control_lote.go`). Cuidado con
`validarYNormalizarTarjeta` (`pos/dominio/cobro.go`): devuelve siempre `MedioTarjeta`, y el medio nuevo **se guarda como
tarjeta** si no se cambia.

### 3. La cuenta y la comisión

| Archivo | Funciones |
| :--- | :--- |
| `pagos/dominio/entidades.go` | Constantes, `ValidarCuentaCobro`, `AdmiteMedio` |
| `pagos/servicio/servicio.go` y `pagos/adaptadores/sqlite/repositorio.go` | `ListarCuentas`, `CrearCuenta` y `ModificarCuenta` con sus consultas |
| `pagos/adaptadores/http/rutas.go` | El campo `admite_…`, en lo que entra y en lo que sale |
| `pagos/dominio/comision.go` y `comision_informada.go` | `ValidarComision`; `InformadaDe` |
| `backend/cmd/server/avisos_comision.go` | `avisoComision` |

### 4. La factura

| Archivo | Funciones |
| :--- | :--- |
| `fiscal/dominio/politica.go` | `esDigital`. **Si falta ahí, se cobra y no se factura, y ninguna pantalla de cobro lo muestra** |
| `fiscal/dominio/conciliacion.go` y `nota_credito.go` | `SumarMedios`, `medioDePago`, `Conciliar`; `nombreMedio`, `esEfectivoOFiado` |
| `fiscal/adaptadores/sqlite/` | `conciliacion.go` (`digitales`, `DatosConciliacion`, `leerFacturadoMedios`), `sin_factura.go` (`nombreMedio`, `SinFactura`, `Descartados`) |
| `pos/dominio/factura_venta.go` | `ordenMedios` |

### 5. La devolución y la deuda

| Archivo | Funciones |
| :--- | :--- |
| `contabilidad/servicio/clientes.go` | `RegistrarDevolucionEnTx`: rechaza un medio que no está en su lista |
| `pos/servicio/devolucion.go` | `ListarVentasDelPeriodo`: el filtro por medio de Ventas |
| Si cobra deudas | `ValidarCobroCC` y `EsMismoCobroCC` (`contabilidad/dominio/clientes.go`), `CobrarCuentaCorriente`, `cobrarEnTx` y `AptitudCobroCC` (`contabilidad/servicio/clientes.go`), `PrevisualizarCobroCC` (`contabilidad/servicio/cobro_previa.go`) y `CuentaCobroParaCC` (`contabilidad/adaptadores/sqlite/imputaciones.go`), que copia los `admite_…` |

Cuánto queda para devolver por cada medio (`DisponiblePorMedioDeVenta`) se agrupa solo. Un medio que se comporte como
efectivo o como fiado es otro trabajo: esos dos tienen casos propios en toda la devolución.

### 6. El cierre, los informes y lo impreso

| Archivo | Funciones |
| :--- | :--- |
| `contabilidad/adaptadores/sqlite/cierres.go` y `movimientos.go` | `ResumenTurno`, `ventasDetalle`; `componentes`, donde **solo el efectivo** cuenta para el cajón |
| `contabilidad/dominio/salud.go` | `etiquetaMedio`, `TextoResumen` |
| `pos/dominio/rentabilidad.go` e `informe_vista.go` | `nombreMedio`, `esDigital`, `tarifaVigente`, `cobroRecibido`; `rotulosMedioInforme` |
| `hardware/dominio/` | `ticket.go` (`NombreMedioTicket`), `cierre.go` (`rotulosMedio`, `ventasPorMedio`), `cobro_cc.go` (`mediosCobro`). Si no lo conocen, el ticket y el cierre muestran el nombre interno, y **el comprobante de una deuda no se imprime**, ni la factura que va con él |

### 7. No facturar dos veces la misma plata

Si la plata puede aparecer también en Cobros recibidos, estas consultas tienen que reconocerla como ya anotada. En
`pagos/adaptadores/sqlite/`: `cobros_recibidos.go` (`pagosDigitalesAMano`, y `pagosPendientes` si se puede unir solo),
`pagos_anotados.go` (`PagosAnotadosPosibles`) y `cobros_sugerencias.go` (`VentaConOtroMonto`). Con el camino A, también las
que miran `intento_cobro`: `CobroAbiertoPara`, `TicketsSinCobrar` (`tickets_espera.go`) y `frenarFacturacion`
(`backend/cmd/server/restaurarbackup_fiscal.go`).

### 8. La pantalla

Cuelga de `frontend/src/`.

| Archivo | Qué |
| :--- | :--- |
| `lib/cobro.ts` | El tipo `MedioPago`, `esMedioValido`, `cuentasParaMedio`, `validarCuentaManual`, `validarCobro`, `textoSinCuenta` |
| `lib/tramosCobro.ts` y `lib/ticket.ts` | `armarTramo`, `aPedidoPago`; `cobrar` |
| `lib/listaMedios.ts` | `MEDIOS`: el botón y su orden |
| `components/ModalCobro.svelte` y un panel en `components/cobro/` | `cuentasDe`, `elegir`, su `elegir…` y el panel; `esDigital`, en `components/cobro/vistaCobro.ts` |
| `teclado/caja.ts`, `stores/cobroCaja.svelte.ts`, `views/CajaPC.svelte` | `medioPorTecla`, `MEDIO_SIN_MAPA` y la acción `sin_cuenta_…`, además de la receta [Atajo](atajo.md) con la acción `medio_…` |
| `lib/cuentasApi.ts`, `lib/comisiones.ts` y, en `components/configuracion/`, `CuentaEditar.svelte` (el alta) y `CuentaFicha.svelte` (la edición) | La casilla «admite» de la cuenta y su comisión |
| `lib/cobroCajaPuro.ts` | `montoCobroManual`: el importe que se muestra al pedir el PIN |
| `lib/hoyVista.ts` y `lib/notaCredito.ts` | `DIGITALES`, en los dos: lo cobrado sin efectivo y qué lleva nota de crédito |
| `lib/configuracionVista.ts`, `components/configuracion/CuentasCobro.svelte` | Qué admite cada cuenta, en la lista |
| `components/ModalCobroCC.svelte`, `lib/cobroCuentaPendiente.ts`, `lib/clientesApi.ts` | Si cobra deudas |

**Cinco lugares toman por otro medio lo que no conocen.** `validarCobro`, `aPedidoPago` y `cobrar` lo tratan como
tarjeta: uno parecido a QR falla con un mensaje de tarjeta, y uno que lleve marca y cuotas **se guarda como `TARJETA` sin
avisar**. El último caso de `ModalCobro.svelte` dibuja el panel de fiado, y `pagosPosiblesDe`
(`lib/cobrosFacturacion.ts`) lo muestra como transferencia. TypeScript marca las tablas `Record<MedioPago, …>`, no estos.
Los nombres sueltos de Ventas, Clientes, Facturas y el cierre salen con el `grep` de abajo.

### Para no confiar en esta lista

Desde la raíz: `grep -rln '"QR"\|MedioQR' backend --include=*.go` y `grep -rln "'QR'" backend frontend/src`. Después,
lo mismo con `TARJETA`, `EFECTIVO` y `FIADO` (y `MedioTarjeta`, `MedioEfectivo`, `MedioFiado`): hay consultas que dicen
«todo lo que no es efectivo ni fiado» y no nombran el QR. Los campos de la cuenta salen aparte:
`grep -rlE 'admite_qr|AdmiteQR|admiteQr' backend/internal frontend/src`.

## Camino A: que se cobre solo, hablando con un sistema

1. **El puerto y sus dos adaptadores**, con la receta [Sistema externo](sistema-externo.md). Tiene que saber crear,
   **consultar**, cancelar y devolver. Sin consultar no se puede reintentar sin riesgo de cobrar dos veces.
2. **El intento de cobro.** Cada pedido es una fila de `intento_cobro`, con su clave propia. Su `medio` es otra lista
   cerrada (`QR`, `POINT`, `PAYWAY`, `TRANSFERENCIA`): uno nuevo obliga a rehacer la tabla.
3. **El motor**, en `pos/servicio/`: abrir, esperar, confirmar, cancelar. El modelo es `cobro_point.go`.
4. **La espera.** Con Mercado Pago se usa la consulta periódica por cuenta que ya existe, porque comparten el límite de
   pedidos. Otro proveedor lleva la suya, con el mismo control.
5. **La pantalla**: la espera, el que llega tarde, el rechazo y «pasar a mano» si no hay internet.
6. **Cobrar una deuda** es otro recorrido, con su tabla `intento_cobro_cc` y su motor.

## Ejemplo para imitar

- **Camino A en una venta:** Point, commit `b71aecef` y `docs/decisiones/0034-mp-point-orders.md`. **En una deuda:** el QR,
  commit `4a4a9a53` (solo el servidor) y `docs/decisiones/0128-cobro-de-cuenta-con-qr.md`.
- **Camino B:** no hay. Los cinco medios están desde el principio, así que nadie hizo todavía este recorrido.

## Qué se olvida siempre

- **Las dos puertas del cobro.** Una venta se cierra por `CobrarTicket` o por la confirmación de un cobro integrado
  (`confirmarIntegrado`). Un cobro mixto junta los dos: lo que se agrega en una falta en la otra.
- **Un informe que filtra por medio** lo deja afuera sin error: el total no cierra con la suma de las partes.
- **Un pago externo es de una sola venta.** El identificador del pago va en `pago.id_externo`, que ya es única.
- **Los intentos abiertos** (camino A) frenan el cierre, recuperar una copia y cambiar la cuenta.

## Cómo comprobarlo

Desde `backend/` (varios minutos): `go test ./migrations ./internal/pos/... ./internal/pagos/... ./internal/fiscal/...`
y `go test ./internal/contabilidad/... ./internal/hardware/... ./cmd/server`. Los impresos llevan su
[archivo de referencia](dato-en-un-impreso.md#los-archivos-de-referencia). En la pantalla, `make test-frontend` y
`make test-e2e` entero.

Las pruebas que valen son las del recorrido completo: cobrarlo solo, en dos medios, devolverlo, facturarlo y cerrar la
caja. Con el camino A, también cancelarlo y que llegue tarde. Los casos están en
[cobro mixto](../flujos/cobro-mixto.md#qué-pasa-si-falla-acá).
