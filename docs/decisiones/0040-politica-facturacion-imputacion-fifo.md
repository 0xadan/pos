# 0040 — Política de facturación por pago e imputación FIFO de la cuenta corriente

- Estado: aceptada (2026-12-11), con los desvíos y límites de la sección «Desvíos y límites aceptados»
- Tarea: T-PC3-04
- Requisitos: RF-10, RF-77, RN-01, RN-04, RN-15, RN-16, RN-21, RN-23 (punto 3, defensa), HU-08, CP-07, CP-35, CP-47. Cambio al modelo 7.2 en la propuesta 0029 (pendiente de aprobación del Dueño; el maestro no se editó).

## Contexto
RN-01 y RN-04 piden una Factura C por cada pago digital (Transferencia, QR o Tarjeta), por su monto y con el CUIT de la cuenta que cobró (RN-16). Efectivo y fiado van en ticket no fiscal, salvo que el operador marque `C` («Facturar esta venta»). En el cobro de cuenta corriente (`Alt+W`) hay que decidir qué cargos cubre un pago parcial, cuáles se facturan y cómo se evita facturar dos veces.

T-PC3-03 dejó la emisión y la numeración (ADR 0039). Esta decisión crea los comprobantes `PendienteCAE` desde la venta y desde el cobro de cuenta. Los eventos y el outbox siguen las reglas de CLAUDE.md (al menos una vez, idempotentes, nada de ARCA dentro de la transacción de la venta).

## Opciones

Política de facturación:

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Regla fija en el código (RN-01 literal) | Es lo más simple | RN-01 pide que la política sea configurable; cambiarla exigiría tocar código |
| B. Strategy `PoliticaFacturacion` con una implementación (`digitales`), clave en `config/features.json` | Configurable sin pantalla; cambiar la clave a un valor desconocido no deja arrancar | Una interfaz con una sola implementación hoy |
| C. Pantalla de política en Configuración | Flexible para el Dueño | Fuera de alcance; más superficie de UI sin pedido |

Imputación de la cuenta corriente:

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Restar del saldo, sin registrar a qué cargo se imputa | Sin tablas nuevas | No se sabe qué cargo cubrió el pago, así que no se puede facturar lo facturable |
| B. FIFO con tabla `imputacion_cc` de solo agregado | Trazable y auditable; permite facturar el monto exacto que cubre cargos no facturados | Tabla nueva (migración 0020) con triggers |
| C. Imputar solo cargos enteros | Regla simple | Contradice CP-47: un QR de $5.000 con cargos de $3.000 y $5.000 tiene que facturar $5.000 |

CUIT sugerido para `C`:

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. El de más margen hasta su tope | Sigue RN-16 y RN-02 | Necesita el margen de RF-11, que llega en T-PC3-09 |
| B. El único apto (con certificado y PV); con varios, elige el operador | No necesita clave nueva ni cálculo de tope | Con varios aptos el operador tiene que elegir |
| C. Pedirlo siempre, aunque haya uno | Explícito | Un paso más en el caso común |

Devolución de una venta ya facturada:

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Bloquear la devolución o emitir la NC automáticamente | Nada queda sin NC | La NC es de T-PC3-07; no se puede emitir acá |
| B. Permitir la devolución sin NC ni bloqueo, dejando nota para T-PC3-07 | No retrasa la caja; no inventa una NC | La factura queda sin NC hasta T-PC3-07 (desvío, ver abajo) |

## Decisión (aprobada por el Dueño delegado, 2.ª consulta, 2026-12-11)

1. **Strategy (dec. 5).** `PoliticaFacturacion` tiene una sola implementación, `PoliticaDigitales` (RN-01), elegida con `politica_facturacion: "digitales"` en `config/features.json`. Otro valor no arranca. No hay pantalla.
2. **Pago digital (dec. 4).** Cada pago TRANSFERENCIA, QR o TARJETA genera un comprobante con `pago_id`, CUIT `cuenta_cobro.cuit` de **su** cuenta (RN-16; nunca el CUIT sugerido) y monto `pago.monto_centavos`, que ya trae el recargo por cuotas (RN-04).
3. **`C` (dec. 4).** Con `C`, el efectivo (neto de vuelto) y el fiado van en un único comprobante aparte, con `pago_id` NULL, `venta_id` y el CUIT elegido en `cuit_factura`. Los pagos digitales de la misma venta mantienen su comprobante propio. Hay un índice único: **una `C` por venta** (`tipo_cbte = 11`, `pago_id` y `cobro_recibido_id` NULL, estado distinto de `Descartado`). Las NC (tipo 13) no se ven afectadas, porque el índice filtra por tipo.
   - El cargo de fiado cubierto con `C` nace con `facturado = 1`. Esa marca es **intención, no prueba de factura**: la prueba es el comprobante. Si la emisión falla, la marca queda y lo tiene que resolver T-PC3-08 o RF-89.
4. **Receptor (dec. 4 y 7).** Siempre Consumidor Final: documento 99, número `"0"`, condición IVA `arca_condicion_iva_receptor_default` (5). El arranque falla si el valor no es 5 (revisión, fila R5). El contrato `ComprobanteAPedir.Receptor` queda listo para que T-PC3-05 cargue DNI/CUIT, `CUIT_RUBRO` y condición IVA.
5. **CUIT sugerido para `C` (dec. 3).** Es el único CUIT activo con certificado y punto de venta (`CuitsParaFacturar`). Si hay varios, el operador elige en el modal de cobro, y solo cuando la parte en efectivo o fiado es mayor que 0. Sin elección válida, el cobro no se confirma. Sin ningún CUIT apto, la caja muestra «No hay un CUIT listo para facturar.». No hay clave nueva.
6. **`Alt+W` digital en Manual (dec. 1, RF-77).** TRANSFERENCIA, QR o TARJETA, a la cuenta que elige el operador. Se valida que la cuenta esté activa y admita el medio. La tarjeta pide marca, cuotas, lote y cupón, **sin recargo**; el `UNIQUE(cuenta, lote, cupón)` de 0007 evita repetirla. El pago queda con `aprobado_manual = 1` y sin vuelto, y se audita `COBRO_DIGITAL_MANUAL`. Nunca se llama a Mercado Pago. El efectivo imputa FIFO y no factura. El QR y la Point en vivo quedan para más adelante (`docs/ideas.md`).
7. **FIFO (dec. 2, RF-86).** Deudas: movimientos mayores que 0 (CARGO, SALDO_INICIAL, AJUSTE positivo), en orden `fecha_hora, id`. Abonos: movimientos menores que 0 (PAGO, AJUSTE negativo). La tabla `imputacion_cc` es de solo agregado (sin UPDATE, DELETE ni REPLACE, con triggers) y tiene `UNIQUE(abono, cargo, facturable)` (hasta la migración 0110, `UNIQUE(abono, cargo)`; ver ADR 0109). Los triggers controlan mismo cliente, signos, que la suma por deuda no supere su monto y que la suma por abono no supere su saldo, y que `facturable = 1` solo se dé para un PAGO digital sobre un CARGO.
   - Antes de imputar el abono nuevo, se regularizan los remanentes de abonos anteriores (incluidos los de antes de 0020) con `facturable = 0`.
   - `facturable = 1` solo si el abono es digital y el CARGO tenía `facturado = 0`. Lo imputado a SALDO_INICIAL o AJUSTE no se factura (RN-01 habla de «cargos»).
   - El cargo pasa a `facturado = 1` cuando la suma de sus imputaciones facturables iguala su monto.
8. **Eventos (dec. 6 y outbox).**
   - `VentaConfirmada` lleva `politica` y `cuit_factura`. El repartidor publica `VentaFacturacionPedida` en la misma transacción, sin ventana, y solo si el evento trae `politica`.
   - Un `VentaConfirmada` sin `politica` (ya procesado, o pendiente al actualizar) **nunca** factura. Lo mismo vale para un abono de CC anterior a 0020: no publica nada y se imputa con `facturable = 0`.
   - El cobro de cuenta publica `CobroCCFacturacionPedida {pago_id}` solo si es digital y lo facturable es mayor que 0.
   - El manejador fiscal es idempotente: omite los pagos que ya tienen comprobante en **cualquier** estado, incluido `Descartado`, para que T-PC3-08 no los recree. El cierre del evento y las altas van en una sola transacción.
9. **Espera por punto de venta (dec. 6, desvío del maestro).** `punto_venta` es NOT NULL en 0019, así que no se puede crear una fila sin PV. La creación es **por comprobante**: se crean los de los CUIT que tienen PV y el evento queda en `SeguirEn: 5 min` mientras falte alguno, con `Warn` sin secretos. Tras cargar el PV, la reentrega crea solo el faltante. Con PV y sin certificado, se crea el `PendienteCAE` y espera al Emisor (ADR 0039). **Desde T-NUE-110 (I41):** antes de guardar el PV que faltaba, o un certificado cuando el CUIT no tenía uno vigente, el backend calcula con el mismo plan las facturas que saldrían solas y responde 409 `facturas_atrasadas` con la lista (`facturas`) y `total_centavos`, sin guardar nada. El pedido repetido con `confirmar_atrasadas: true` y PIN guarda, y la auditoría anota cuántas y por cuánto. No frena las ventas reales: confirmadas, salen como siempre. No cuentan los eventos en `ERROR` ni las emisiones detenidas al restaurar (ADR 0083).
10. **Estados (7.4).** No se agregan estados ni transiciones. Solo la fila nueva de `IMPUTACION_CC` y el alta `[*] → PendienteCAE` de los comprobantes.
11. **Devolución (dec. 8).** Una venta facturada se puede devolver sin NC y sin bloqueo (ver desvío 2).

## Desvíos del maestro y límites aceptados

1. **Espera por PV (dec. 6).** Ver punto 9. Mientras espera **no hay fila `PendienteCAE`**, así que la alerta de 24 h no la ve. Nota para T-PC3-08. Como `cuit_factura` vive solo en el payload del evento, si el CUIT pierde el PV no se puede reasignar la `C` a otro CUIT.
2. **Devolución de venta facturada (dec. 8, fila 8 de la revisión).** La revisión señala que el maestro (7.4) no permite devolver una venta con un comprobante `PendienteCAE`. Acá se permite sin NC ni bloqueo, y la factura queda sin NC hasta T-PC3-07. **Requisito para T-PC3-07:** la devolución de una venta facturada tiene que emitir la NC (RF-38) o bloquearse según lo que decida el Dueño.
3. **Cierre por medio (R2).** Los cobros digitales de cuenta corriente (pago sin `venta_id`) **no figuran en «ventas por medio» a propósito**: son otro flujo y ese bloque describe las ventas del turno. Sí entran en el cierre por cuenta y lote (`contabilidad/adaptadores/sqlite/cierres.go`), y el efectivo esperado ya los contempla. No se tocan `CantidadVentas` ni `VentasPorMedio`. La línea propia en el impreso de cierre va a `docs/ideas.md`.
4. **CUIT inexistente o inactivo (fila 5 y R3).** Si el CUIT de la cuenta no está dado de alta (`ErrNoRows`), el evento falla entero: no se crean los comprobantes de los otros CUIT de la venta y **reintenta sin tope**, con un error claro («el CUIT … no está dado de alta»). Hoy no se da por la base, porque `cuenta_cobro.cuit` es obligatorio y se valida al crear la cuenta. Se acepta el desvío; la alerta sin tope queda para T-PC3-08.
5. **Pago digital de cuenta sin CUIT (R7).** Se descarta con `Warn` y se cierra el evento. El `Warn` se repite cada 5 min sin tope. Como en el punto anterior, la base no lo permite hoy; se acepta. (`C` sin CUIT y cobro de CC sin CUIT sí fallan y reintentan.)
6. *(Reemplazado por el ADR 0062, T-PC6-15: clave por envío en efectivo y digital.)* **`Alt+W` digital sin clave de idempotencia (fila 6).** Un reintento del mismo envío puede dar dos `PAGO`. Es un riesgo aceptado: la operación es local (no llama a Mercado Pago, que es donde CLAUDE.md exige la clave), hay un solo operador y el cobro queda a la vista en el movimiento de cuenta. Se anota en `docs/ideas.md`. Si aparece un caso real, el cambio es una clave por envío.
7. **PIN para Cajero en `Alt+W` Manual (fila 7, RN-21).** RF-77 pide PIN si el operador es Cajero. Hoy el único operador es el Dueño y no se pide. **Pendiente para PC-4** (cuando lleguen los cajeros, T-PC4-02): pedir PIN en el cobro de cuenta si el operador es Cajero, y auditar con el autorizante.
8. **Mutante vivo en `cobro_parcial.go` (R1).** `cuitFacturaDelCobro` dentro de `confirmarIntegrado` no tiene prueba: un mutante sobrevive porque hoy `parteSinPago` es siempre 0 y esa rama no se alcanza. Se deja un comentario en el código. Si cambia la forma del cobro integrado (con efectivo o fiado), esa rama se vuelve alcanzable y hay que agregar la prueba entonces.
9. **Lo que se acepta de la revisión (fila 11).**
   - `facturado = 1` es intención (punto 3).
   - El índice único de 0020 (una `C` por venta) falla si ya hubiera dos `C` por venta. No hay datos así porque la `C` no existía antes de esta tarea.
   - La subprueba «sin pago puede haber varias» de `migrations/comprobante_fiscal_test.go` cambió: la segunda `C` va a otra venta, porque la 0020 fija una por venta (cambio a propósito, no regresión).
   - `cuit_factura` vive solo en el payload del outbox y en el comprobante, no en una columna de `venta`.
   - Los abonos viejos se regularizan con `facturable = 0` (punto 7).
   - PIN en PC-4 (punto 7), QR y Point en `Alt+W` a `docs/ideas.md`.
10. **Doble factura con Cobros recibidos (RN-23, punto 3).** Un cobro de `Alt+W` registrado en Manual ya genera su factura. Si ese mismo ingreso aparece luego en Cobros recibidos (cuenta con `ver_cobros`), **T-PC3-11 tiene que vincularlo al pago y no facturarlo de nuevo**. Sin esa defensa hay doble factura. Está anotado en `docs/ideas.md`.

## Consecuencias
- La emisión real depende de T-PC3-03 y del certificado de cada CUIT. Sin certificado cargado, las facturas quedan en `PendienteCAE` (dec. 6).
- Migración 0020 (`imputacion_cc`, índice de la `C` por venta). Solo hacia adelante.
- La propuesta 0029 agrega `IMPUTACION_CC` a 7.2 (registros de solo agregado y diagrama). Hasta que el Dueño la apruebe, el maestro queda por detrás del código en ese punto; no se edita por cuenta propia.
- Cambios en `CLAUDE.md`: una línea en Arquitectura, sobre la política por pago y la imputación (ADR 0040). Se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.
- Dependencias nuevas: ninguna.
- Eventos viejos sin `politica`: no facturan nunca.
- Cargos cubiertos en parte por efectivo quedan con `facturado = 0` aunque su saldo sea 0. No vuelven a facturarse: lo facturable ya fue imputado.

## Cómo se revierte
- La migración 0020 no se revierte: la vuelta atrás de una actualización restaura el backup previo (RF-74).
- No hay clave para apagar la facturación por pago: `digitales` es la única política. Dejar de facturar exige una decisión nueva (ADR nuevo) y un cambio de código.
