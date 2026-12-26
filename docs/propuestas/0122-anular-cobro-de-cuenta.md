# Propuesta 0122 — Anular un cobro de cuenta mal cargado

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I13
- Sección del documento maestro: RF-21, RF-89, RN-01, RN-12, RN-21, RN-22, RN-23, 7.2, HU-07, un CP nuevo, pantallas (Clientes y cuenta corriente), impresos (Cierre X y Z)
- Decisión técnica: un ADR nuevo al programarla

## Motivo
Hoy un cobro de cuenta (`Alt+W`) no se puede deshacer. Dos casos comunes:

- **Cliente equivocado.** Pagó Juan Gómez $8.000 y se lo anotaron a Juan Pérez. Pérez figura con $8.000 menos de deuda y Gómez sigue debiendo lo que ya pagó.
- **Monto equivocado.** Pagó $5.000 y se cargaron $50.000. La cuenta queda mal y la caja espera $45.000 que no están. Pasa si el cliente debía al menos $50.000; si debía menos, el sistema frena, salvo que se elija dejar el resto a favor.

El retiro (`R`) arregla la caja pero no la cuenta. La única salida es un rodeo: fiarle de nuevo ese importe al cliente equivocado, que inventa una venta en los informes.

La propuesta agrega **«Anular cobro»** en la ficha del cliente, con PIN del Dueño y motivo. La deuda vuelve a quedar como antes, la caja deja de contar esa plata y el cobro bien hecho se carga de nuevo. No se borra nada: el cobro sigue a la vista, marcado «Anulado».

**Ejemplo.** Pérez debe $20.000 y le anotaron por error $8.000 en efectivo de Gómez.

| Paso | Pérez debe | Gómez debe | La caja espera |
| :--- | ---: | ---: | ---: |
| Antes del error | $20.000 | $10.000 | $0 |
| Cobro mal cargado | $12.000 | $10.000 | $8.000 |
| Se anula | $20.000 | $10.000 | $0 |
| Se cobra bien a Gómez | $20.000 | $2.000 | $8.000 |

## Cómo funcionaría
1. **Siempre entero.** Se anula el cobro completo y se carga otra vez con el cliente o el monto correcto.
2. **Pide PIN del Dueño y motivo, siempre.** Un cajero con permiso para devoluciones también necesita el PIN: anular un cobro es la forma más fácil de tapar plata que falta.
3. **Va al turno abierto.** Sin caja abierta no se anula. Si el cobro es de un turno ya cerrado, ese cierre no se toca: el descuento va al turno de hoy. En el ejemplo de los $50.000, ayer faltaron $45.000 y hoy sobran $45.000; una diferencia compensa a la otra. La ventana lo avisa antes de confirmar.
4. **La deuda vuelve a su fecha original.** Una compra de hace 40 días vuelve a figurar con 40 días, no como deuda nueva, y vuelve a poder facturarse cuando se pague de verdad.
5. **Con factura, primero la Nota de Crédito.** Si el cobro tiene factura (la suya o la de la transferencia que Mercado Pago ya había traído), hay que hacer la Nota de Crédito por el total (el botón ya existe en la misma ficha) y esperar que ARCA la autorice. Con la factura en trámite, rechazada sin resolver o esperando elegir transferencia, tampoco se puede anular. Sin factura funciona sin internet.
6. **Transferencia, QR y tarjeta.** Anular corrige la cuenta del cliente, pero **no devuelve plata**: ni el sistema ni Mercado Pago mueven nada. Si la plata entró, se vuelve a cobrar al cliente correcto en modo Manual. Si Mercado Pago ya había identificado la transferencia, ese pago sigue unido al cobro anulado y no se puede usar en otro cobro ni se factura solo.

## Cambio en RF-21
**Texto actual:** «Con la integración de Mercado Pago prendida, una transferencia se puede esperar: el sistema la busca como en la caja (RN-03) y el cajero la confirma; sin internet se anota en modo Manual.»

**Texto propuesto:** el mismo, y a continuación: «Un cobro de cuenta corriente mal cargado se puede **anular**, siempre entero, con motivo y PIN del Dueño, y con un turno abierto. No borra nada: el cobro queda marcado «Anulado» y se agrega un movimiento que devuelve la deuda. Si tiene factura (la propia o la del cobro recibido unido a él), antes hay que anularla entera con una Nota de Crédito autorizada (RF-38); con la factura en trámite, rechazada sin resolver o a la espera de elegir la transferencia, no se anula. Anular no devuelve plata por Mercado Pago ni por la terminal: si la plata entró, se cobra de nuevo al cliente correcto en modo Manual. Un cobro anulado no se puede volver a anular ni a facturar. A un cliente dado de baja hay que reactivarlo antes.»

## Cambio en RF-89
**Texto actual:**

> - «Cobrado digital» suma los pagos Transferencia, QR y Tarjeta (integrados o en modo Manual) de ventas y de cuenta corriente, menos las devoluciones a medios digitales, más los cobros recibidos que no estén marcados «No es venta».

**Texto propuesto:**

> - «Cobrado digital» suma los pagos Transferencia, QR y Tarjeta (integrados o en modo Manual) de ventas y de cuenta corriente, menos las devoluciones a medios digitales **y los cobros de cuenta anulados**, más los cobros recibidos que no estén marcados «No es venta». **Un cobro de cuenta anulado se resta en el mes en que se anuló y no se pide su factura. Si Mercado Pago había confirmado esa plata, se muestra aparte como «Cobro anulado: la plata entró», para revisar que se haya cargado de nuevo.**

La oración siguiente («Un cobro recibido vinculado a una venta…») no cambia.

## Cambio en RN-01
**Texto actual (final de la regla):** «Un cobro de cuenta corriente en efectivo se factura solo si se pide «Hacer factura por este pago» (ADR 0096): lo que se factura es lo imputado a cargos no facturados, igual que un cobro digital.»

**Texto propuesto:** el mismo, y a continuación: «Al anular un cobro de cuenta corriente, sus imputaciones dejan de contar: cada cargo recupera lo que ese cobro había pagado, con su fecha original, y lo que se había facturado con ese cobro y se anuló con Nota de Crédito vuelve a ser facturable. El cobro anulado y el movimiento que lo anula se compensan entre sí: ninguno de los dos cuenta para la antigüedad (RF-86) ni se imputa a otra deuda.»

## Cambio en RN-12
**Texto actual:** «En tarjeta Manual la clave única es (cuenta de cobro, lote, cupón).»

**Texto propuesto:** «En tarjeta Manual la clave única es (cuenta de cobro, lote, cupón)**, salvo un cobro de cuenta corriente anulado, cuyo cupón se puede volver a cargar. Un pago externo que quedó unido a un cobro anulado no se puede usar en otro.**»

## Cambio en RN-23, punto 3
**Texto actual:** «aprobado a mano y sin unir a ningún cobro, anotado desde 7 días antes del cobro en adelante,»

**Texto propuesto:** «aprobado a mano, **sin anular** y sin unir a ningún cobro, anotado desde 7 días antes del cobro en adelante,»

## Cambio en RN-21
**Texto actual:** la tabla no tiene una fila para esto. La más cercana es:

> | Confirmar el cobro de una cuenta corriente con la transferencia que esperaba la caja (`COBRO_CC_TRANSFERENCIA`; Mercado Pago ya la aprobó) | No | Sí |

**Texto propuesto (fila nueva debajo de esa):**

> | Anular un cobro de cuenta corriente, con motivo (`COBRO_CC_ANULADO`; detalle: cobro, cliente, medio, monto y turno original; el permiso de devoluciones de un cajero no alcanza) | Sí | Sí |

## Cambio en RN-22
**Texto actual:** «fondo fijo + pagos en efectivo de ventas (neto de vuelto; incluye las líneas de seña y envase) + cobros de cuenta corriente en efectivo + ingresos (`Alt+I`) − retiros (`R`) − pagos a proveedores (`Y`) − gastos − devoluciones en efectivo.»

**Texto propuesto:** «fondo fijo + pagos en efectivo de ventas (neto de vuelto; incluye las líneas de seña y envase) + cobros de cuenta corriente en efectivo + ingresos (`Alt+I`) − retiros (`R`) − pagos a proveedores (`Y`) − gastos − devoluciones en efectivo **− cobros de cuenta corriente en efectivo anulados. La anulación cuenta en el turno abierto al anular, aunque el cobro sea de otro turno: un cierre ya hecho no cambia.**»

La oración siguiente («El arqueo de los demás medios se discrimina por cuenta de cobro…») no cambia: una anulación por transferencia, QR o tarjeta resta de su cuenta y, en tarjeta Manual, de su lote. Si con eso el lote queda en cero o menos en ese turno, no entra en la conciliación por lote (`CONCILIACION_LOTE` no admite un esperado negativo): la anulación se ve en el total de la cuenta y en su renglón.

## Cambio en 7.2 (modelo de datos)
**Texto actual:** «Un `PAGO` pertenece a una venta, a un cobro de cuenta corriente (`MOVIMIENTO_CC` tipo `PAGO`) o a una devolución; exactamente uno de los tres. El fiado es un `PAGO` con medio `FIADO` y su `MOVIMIENTO_CC` tipo `CARGO`. El arqueo (RN-22) suma los `PAGO` del turno por medio y cuenta.»

**Texto propuesto:** el mismo, cambiando la última oración por: «El arqueo (RN-22) suma los `PAGO` del turno por medio y cuenta, y resta las `ANULACION_COBRO_CC` hechas en ese turno. La anulación no es un `PAGO` negativo: es su propio registro, con un `MOVIMIENTO_CC` tipo `AJUSTE` positivo por el mismo monto.»

**Unicidad, texto actual:** «en tarjeta Manual, `UNIQUE(cuenta_cobro_id, lote, cupon)`;»
**Texto propuesto:** «en tarjeta Manual, `UNIQUE(cuenta_cobro_id, lote, cupon)` **sin contar los cobros de cuenta anulados**;»

**Tablas nuevas** (se suman también a la lista de registros de solo agregado):
```
    ANULACION_COBRO_CC {
        int id PK
        int pago_id FK, UK "un cobro se anula una sola vez"
        int movimiento_cc_id FK, UK "AJUSTE positivo que devuelve la deuda"
        int turno_id FK "turno abierto al anular"
        int monto_centavos "igual al del pago"
        string motivo
        int usuario_id FK
        int autorizado_por FK
        string clave_solicitud UK
        datetime created_at
    }
    IMPUTACION_CC_ANULADA {
        int imputacion_id PK, FK "deja de contar; la fila original no se toca"
        int anulacion_id FK
        datetime created_at
    }
```

## Cambio en HU-07
**Texto actual:** no hay ningún escenario de anulación. **Se agregan:**
```gherkin
  @PC-1
  Escenario: Anular un cobro cargado al cliente equivocado
    Dado que "Juan Pérez" debía $20.000 y le cargaron un cobro de $8.000 en efectivo que era de otro cliente
    Cuando anulo ese cobro con el PIN del Dueño y el motivo "Cliente equivocado"
    Entonces "Juan Pérez" vuelve a deber $20.000, con la antigüedad que tenía
    Y la caja espera $8.000 menos y el cobro se sigue viendo, marcado "Anulado"
    Y la anulación queda en LOG_AUDITORIA

  @PC-1
  Escenario: Anular un cobro de un turno ya cerrado
    Dado que ayer se cargó un cobro de cuenta de $50.000 en efectivo y ese turno está cerrado
    Cuando lo anulo hoy
    Entonces el cierre de ayer no cambia y el turno de hoy espera $50.000 menos

  @PC-3
  Escenario: Un cobro de cuenta con factura pide antes la Nota de Crédito
    Dado que un cobro de cuenta tiene una Factura C autorizada
    Cuando quiero anularlo
    Entonces no se anula y se ofrece hacer la Nota de Crédito
    Y con la Nota de Crédito por el total autorizada, se puede anular
    Y la compra que había pagado se puede volver a facturar con el cobro correcto
```

## Cambio en los casos de prueba
**Texto actual:** no existe. **Se agrega** con el siguiente número libre al aplicarla, y se suma a la fila OBJ-07 de 8.2:

> | **CP-NN** | Anular un cobro de cuenta (RF-21, RN-22) | Cliente con cargos de $10.000 (hace 40 días) y $5.000 (hace 5) y un cobro de $12.000 en efectivo | Al anularlo debe $15.000: $5.000 de 0 a 30 días y $10.000 de 31 a 60. El efectivo esperado baja $12.000. Repetir el pedido devuelve la misma anulación; anularlo otra vez se rechaza. Con factura vigente, en trámite o rechazada no se anula. | Positivo / Negativo |

## Cambio en pantallas e impresos
**Pantallas, texto actual:** «Alta, límite, plazo de pago, movimientos, cobro, lista de deudores con antigüedad y saldo vencido»
**Texto propuesto:** «Alta, límite, plazo de pago, movimientos, cobro **y anulación de un cobro**, lista de deudores con antigüedad y saldo vencido»

**Cierre X y Z, texto actual:** «cobros de cuenta corriente en efectivo;»
**Texto propuesto:** «cobros de cuenta corriente en efectivo **y, si hubo, los anulados;**»

### Qué se ve y dónde
El dibujo se hace después de la aprobación.

- **Ficha del cliente › Movimientos.** En cada cobro, un botón chico **«Anular»**, al lado del «Nota de crédito» que ya existe. El cobro anulado queda tachado, con la marca «Anulado», y arriba aparece «Se anuló el cobro del 24/12», con quién y por qué.
- **Ventana «Anular cobro».** Muestra cliente, fecha, medio y monto; cuánto debe ahora y cuánto va a deber; motivos rápidos («Cliente equivocado», «Monto equivocado», «Otro») y el PIN. Según el caso, un aviso:
  - efectivo: «La caja va a esperar $8.000 menos.»;
  - turno cerrado: «Ese cobro es de un turno cerrado. El descuento va a la caja de hoy.»;
  - transferencia, QR o tarjeta: «Esto no devuelve la plata. Si entró, cargala de nuevo al cliente correcto.»;
  - con factura: en lugar de «Anular», el botón «Hacer la nota de crédito».
- **Al terminar.** Dos botones, para no olvidarse del segundo paso: «Cobrar de nuevo a Juan Pérez» y «Cobrarle a otro cliente». Se abre el cobro de cuenta común, con el monto anterior puesto y editable.
- **Cierre.** Un renglón «Cobros de cuenta anulados», solo si hubo.
- El cajón no se abre solo, porque casi siempre la plata se queda y se carga de nuevo. Si hay que darle billetes al cliente, se abre con `G`.

## Impacto
- **Requisitos / CP:** RF-21, RF-86, RF-89, RN-01, RN-12, RN-21, RN-22, RN-23; CP-29, CP-47 y CP-62 no cambian de resultado; un CP nuevo.
- **Tareas del plan:** una tarea nueva, con backend primero y la pantalla después de aprobar el dibujo.
- **Migración:** una, solo con agregados. Dos tablas nuevas; `imputacion_cc_alta` y las vistas `imputacion_facturable` y `venta_refacturable` rehechas para no contar lo anulado. No hace falta rehacer `pago` ni `movimiento_cc`: `pago` solo admite montos negativos en una devolución, y por eso la anulación va aparte. La marca `movimiento_cc.facturado` de una compra no puede volver de 1 a 0 (lo impide la base): lo facturable de esa compra se tiene que **calcular** sin las imputaciones anuladas, y todo lo que hoy lee la marca (imputación, conciliación, la duda de la propuesta 0124) tiene que usar ese cálculo. Si no, la compra quedaría como facturada para siempre. El control de cupón repetido (`UNIQUE(cuenta, lote, cupón)`) tiene que dejar cargar de nuevo un cupón cuyo cobro se anuló; si no, un cobro con tarjeta al cliente equivocado no se podría corregir.
- **Código, contabilidad:** `POST /api/clientes/{id}/pagos/{pago_id}/anular` con PIN, motivo y `clave_solicitud` obligatoria, todo en una transacción. Cambian la imputación (`imputaciones.go`), la antigüedad (`antiguedad.go`: sin el cambio, la deuda devuelta figuraría como de hoy), los movimientos del cliente y las sumas del turno, por cuenta y por lote (`movimientos.go`, `cierres.go`).
- **Código, fiscal:** el control previo de la factura, incluido el pedido que todavía está en la cola; la emisión no factura un cobro anulado; conciliación del mes y pagos sin factura.
- **Código, pagos e informes:** un cobro anulado deja de contar como «pago anotado a mano» (RN-23), para que no frene la factura de otro cobro; la comisión estimada de un cobro anulado no se cuenta y la real, si Mercado Pago la cobró, sí (RN-26).
- **Pantallas:** ficha del cliente, ventana nueva, cierre en pantalla e impreso, y el nombre de la acción en Auditoría.
- **Pruebas:** dominio (antigüedad e imputación con un cobro anulado, incluso con saldo a favor ya usado en otra compra), servicio (PIN, motivo, clave repetida, doble anulación, turno cerrado, sin turno, cliente de baja, cada estado de la factura), migración, arqueo por medio y por lote, conciliación, y una prueba de pantalla del recorrido completo. ARCA y Mercado Pago, siempre falsos.

## Riesgos
- **Anular para tapar un faltante.** Quien anula baja lo que la caja espera. Por eso pide el PIN siempre, queda en Auditoría y el cierre lo muestra aparte.
- **Anular y olvidarse de cobrar de nuevo.** La plata queda en la caja o en la cuenta sin dueño. Ayudan los dos botones del final, el sobrante del arqueo y el renglón de la conciliación del mes.
- **Una lista que siga contando lo anulado.** El cobro se lee desde muchos lugares; si uno queda sin cambiar, dos pantallas mostrarían números distintos. Es el riesgo técnico principal y pide pruebas que comparen saldo, antigüedad, arqueo y conciliación después de anular.
- **Transferencia que Mercado Pago ya identificó.** Al cargarla de nuevo queda como Manual, sin el dato de Mercado Pago. El pago original queda unido al cobro anulado, así que no se factura dos veces, pero otro cobro del mismo monto en esos días puede quedar «A revisar» por precaución.

## Alternativas
- **Dejarlo como está.** Sigue el rodeo, con ventas inventadas en los informes y en la ganancia.
- **Solo un «ajuste de cuenta» a mano, por cualquier importe.** Más corto de programar, pero no arregla la caja ni la factura, hace nueva una deuda vieja y no deja claro qué se corrigió.
- **Anular solo cobros del turno abierto.** Más simple de explicar, pero muchos errores aparecen días después, cuando el cliente dice «yo ya te pagué».
- **Un botón «Pasar a otro cliente» en un solo paso.** Resuelve el cliente equivocado pero no el monto equivocado, y con factura necesita igual la Nota de Crédito. Se puede sumar después sobre esta base.
- **Que «Anular» pida sola la Nota de Crédito y termine cuando ARCA conteste.** Un toque menos, pero deja anulaciones a medio hacer si ARCA no responde.

## Recomendación
Aprobarla como está escrita: siempre entera, con PIN, para cobros de cualquier fecha y con la Nota de Crédito como paso previo. Si se quiere empezar por lo más usado, primero los cobros sin factura y después los que la tienen.

## Pregunta para el Dueño
¿Se puede anular un cobro de cualquier fecha, o solo del turno abierto? Recomendado: de cualquier fecha, con aviso si el turno ya cerró.

El PIN no se pregunta: los permisos de los cajeros son solo para descuentos, cajón y devoluciones de una venta (ADR 0087); todo lo demás lo pide siempre.

## Queda afuera
- **Devolver en efectivo un saldo a favor** que está bien cargado (el cliente pagó de más y quiere la plata). Es otra operación, sin error que corregir, y hoy tampoco existe, aunque la ficha dice «primero hay que devolvérselo». Si hace falta, va en otra propuesta.
- **Corregir la deuda inicial** de un cliente: es la propuesta 0123.
- Anular una parte de un cobro.
- Devolver plata por Mercado Pago o por la terminal desde un cobro de cuenta.

## Respuesta del Dueño (2026-12-25)

Se aprobó la opción recomendada: anular de cualquier fecha, con aviso si el turno ya cerró (2026-12-25).
