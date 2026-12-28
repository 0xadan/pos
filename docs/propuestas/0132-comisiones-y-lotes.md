# Propuesta 0132 — Controlar las comisiones y los lotes de tarjeta

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28), con comisiones y lotes de tarjeta (el Dueño va a cobrar con varias terminales)
- Detectada en: auditoría del 2026-12-25, punto D33
- Sección del documento maestro: RF-22, RF-75, RN-21, RN-22, RN-26, 7.2, HU-12, sección 11 (Configuración, Cobros recibidos) y dos CP nuevos
- Decisión técnica: necesita un ADR (qué se guarda de cada pago y cómo se junta un lote); amplía los ADR 0024 y 0055

## Motivo
Son dos controles sobre la plata que se cobra con medios digitales. Hoy el sistema guarda parte de los datos, pero no avisa nada.

**1. La comisión cargada puede quedar vieja.** Vos cargás «QR: 0,8 %». Si Mercado Pago pasa a cobrarte 1,2 %, nadie te avisa. En $1.000.000 cobrados con QR son $4.000 que el informe de Rentabilidad muestra como ganancia y no lo son. Y si el recargo por cuotas lo calculaste con la comisión vieja, puede haber quedado corto.

**2. Un lote de la terminal puede quedar sin controlar.** Si cobrás con una terminal que se carga a mano, el Cierre Z te deja anotar cuánto dice el lote. Pero la liquidación suele llegar días después, y un cierre ya hecho no se puede completar. Un lote pendiente o con diferencia queda ahí, y para verlo hay que abrir ese cierre. Si la terminal te pagó de menos, es fácil no enterarse.

No frena la instalación y no cambia ninguna venta ni factura.

### Qué se comprobó en el código (4ef0dce7)
- Mercado Pago informa la comisión real en la consulta de pagos que el sistema ya hace. **Se guarda en las transferencias que encuentra la caja y en los cobros sin venta.**
- **En los cobros hechos con el QR de la caja y con el Point no se guarda.** Esos pagos llegan en la misma consulta de Cobros recibidos, pero se saltean porque ya tienen venta (`ConsultarCobrosCuenta`, `PagoDeIntentoCaja`). Su comisión es siempre la estimada (ADR 0055). Por eso el aviso del ejemplo, «En QR te cobran…», **no se puede armar solo con lo guardado hoy**: hay que empezar a anotar ese dato. No hacen falta consultas nuevas.
- El recargo por cuotas es otra tabla, que cargás vos. No se calcula a partir de la comisión.
- `conciliacion_lote` no se puede modificar y solo acepta filas con el turno abierto. El control posterior tiene que ser un registro aparte.
- Un lote que sigue abierto en la terminal al cerrar la caja queda partido en dos cierres, y la liquidación trae un solo total.

## Cómo funcionaría

### Parte A: comisiones
1. Cada vez que el sistema consulta Mercado Pago, anota la comisión de los pagos que ve, también los de QR y Point.
2. Por cuenta y medio (y por cuotas, con Point) suma lo cobrado y lo descontado en los últimos 30 días, desde que rige la comisión cargada. Compara el **promedio**, no un pago suelto, porque un pago puede tener una promoción o cobrarse en otro plazo.
3. Avisa si hay **10 pagos o más** y la diferencia es de **0,10 puntos o más** ($1 cada $1.000), hacia arriba o hacia abajo. También avisa si no hay comisión cargada.
4. **«Usar desde hoy»** carga la comisión nueva, con el PIN del Dueño. Los meses anteriores no cambian. Nada se cambia solo.
5. En tarjeta agrega «Revisá también el recargo por cuotas». Ese número lo decidís vos.

Ejemplo: en 23 pagos con QR se cobraron $230.000 y Mercado Pago descontó $2.760. Es 1,2 %, y tenías cargado 0,8 %.

### Parte B: lotes
1. Una lista, **«Lotes de tarjeta»**, junta los lotes pendientes o con diferencia de todos los cierres.
2. Cuando llega la liquidación, anotás el total de ventas del lote **antes de los descuentos**. Si coincide, el lote sale de la lista.
3. Si no coincide, queda con la diferencia a la vista. Cuando sabés por qué («devolución hecha en la terminal»), lo cerrás con una nota.
4. Si el mismo lote aparece en cierres seguidos, sale en un solo renglón, con la suma y el detalle de cada cierre.
5. El Cierre Z guardado y su reimpresión no cambian. El control no mueve plata, ni caja, ni facturas.

## Cambio en RF-22
**Texto actual (comienzo):** «Ranking de más vendidos (unidades, monto, ganancia real o estimada) y **rentabilidad neta**: ganancia menos la comisión de cobro de cada pago digital (RN-26).»

**Texto propuesto:** el mismo, y a continuación: «El sistema avisa cuando la comisión que cobra Mercado Pago se aleja de la cargada (RN-26).»

## Cambio en RF-75
**Texto actual:**

> Avisos de salud en pantalla y en el Cierre Z: backup fallido, disco casi lleno, certificado ARCA por vencer, comprobantes `PendienteCAE`, facturas rechazadas por ARCA, impresora que no responde y CUIT cerca de su tope anual (RN-02).

**Texto propuesto:** el mismo, y a continuación: «Solo en Hoy y solo para el Dueño, sin salir en el Cierre Z: comisión distinta de la cargada (RN-26) y lotes de tarjeta con más de 3 días sin controlar (RN-22).»

## Cambio en RN-21
**Texto actual:** no hay una fila para el control de un lote. La más cercana es:

> | Cierre X y Cierre Z | No | Sí |

**Texto propuesto:** agregar debajo:

> | Controlar un lote de tarjeta después del cierre, o cerrarlo con diferencia (`LOTE_CONTROLADO`; solo el Dueño) | No | Sí |

«Usar desde hoy» no suma una fila: es un «Cambio de configuración, feature flags o usuarios», que ya pide PIN y queda auditado.

## Cambio en RN-22
**Texto actual (final):**

> la tarjeta Manual se concilia por lote al Cierre Z, registrando monto declarado y diferencia por `(cuenta, lote)` en `CONCILIACION_LOTE` (no bloquea el cierre si queda pendiente o con diferencia; avisa en el resumen y en el impreso).

**Texto propuesto:** el mismo, y a continuación:

> Un lote sin monto declarado o con diferencia queda en **Lotes de tarjeta**, donde el Dueño anota después el total de ventas de la liquidación, antes de descuentos. Si el mismo lote de una cuenta aparece en cierres de turnos consecutivos, se controla una sola vez contra la suma. El lote sale de la lista cuando la diferencia es cero o cuando el Dueño lo cierra con una nota (obligatoria, hasta 200 caracteres). Si después entra otro cierre del mismo lote, vuelve a la lista con la suma nueva. Cada control es una fila nueva en `CONTROL_LOTE` y vale la última; el Cierre Z, su impreso y el efectivo esperado no cambian.

## Cambio en RN-26
**Texto actual (tercer punto):**

> - **Comisión real:** si Mercado Pago la informa en una respuesta que el POS ya recibe al aprobar el pago, se guarda y se usa. No se hacen consultas nuevas a MP solo para esto. **Comisión estimada:** en cualquier otro caso (modo Manual, MP sin el dato), monto del pago × puntos básicos / 10.000, redondeado al centavo con la función de `shared/dinero`.

**Texto propuesto:** el mismo, y se agrega un punto debajo:

> - **Comisión distinta de la cargada:** de los pagos que Mercado Pago ya informa (también los de QR y Point con venta) se guarda la comisión descontada, sin consultas nuevas. Por cuenta, medio y, en Point, cuotas, se compara el promedio (Σ comisión / Σ monto) con la comisión vigente. Entran los pagos de los últimos 30 días hechos desde que rige esa comisión. Quedan afuera los pagos con plata devuelta y los que no traen el dato, que nunca se toman como cero. Se avisa con 10 pagos o más y una diferencia de 10 puntos básicos o más, o si no hay comisión cargada. «Usar desde hoy» carga el promedio como una comisión nueva (PIN, RN-21); nada se cambia solo y los pagos anteriores conservan la suya. Los tres números se configuran en `config/rentabilidad.json`.

## Cambio en 7.2 (modelo de datos)
**Texto actual** (lista de «Registros», las tablas que nunca se borran): «`DEVOLUCION_NC`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`» y «`OFERTA_AVISO`, `COMISION_COBRO`, `COMPRA_ANULACION`».

**Texto propuesto:** «`DEVOLUCION_NC`, `CONCILIACION_LOTE`, **`CONTROL_LOTE`, `CONTROL_LOTE_CIERRE`,** `COMPROBANTE_FISCAL`» y «`OFERTA_AVISO`, `COMISION_COBRO`, **`COMISION_INFORMADA`,** `COMPRA_ANULACION`».

Se agregan al diagrama:

```
    CUENTA_COBRO ||--o{ COMISION_INFORMADA : le_descuentan
    CUENTA_COBRO ||--o{ CONTROL_LOTE : agrupa
    USUARIO ||--o{ CONTROL_LOTE : controla
    CONTROL_LOTE ||--|{ CONTROL_LOTE_CIERRE : abarca
    CONCILIACION_LOTE ||--o{ CONTROL_LOTE_CIERRE : se_controla_en

    COMISION_INFORMADA {
        int id PK
        int cuenta_cobro_id FK
        string id_externo UK "mp:<id>"
        string medio "TRANSFERENCIA | QR | TARJETA"
        int cuotas "NULL salvo TARJETA"
        int monto_centavos
        int comision_centavos
        datetime fecha_pago
        datetime created_at
    }
    CONTROL_LOTE {
        int id PK
        int cuenta_cobro_id FK
        string lote
        int esperado_centavos "suma de los cierres que abarca"
        int declarado_centavos "antes de descuentos"
        int diferencia_centavos "declarado - esperado"
        boolean cerrado "true si coincide o se cierra con nota"
        string nota "obligatoria si se cierra con diferencia"
        int usuario_id FK
        datetime created_at
    }
    CONTROL_LOTE_CIERRE {
        int control_lote_id FK "PK compuesta"
        int conciliacion_lote_id FK "PK compuesta"
    }
```

Que un lote esté por controlar se calcula; no se guarda. No hay una máquina de estados nueva: 7.4 no cambia.

## Cambio en HU-12
**Texto actual:** el escenario «La rentabilidad neta descuenta la comisión de cobro» usa la comisión cargada; ninguno la compara con la real ni habla de lotes. Se agregan al final:

```gherkin
  @PC-5
  Escenario: Mercado Pago cobra otra comisión
    Dado que la cuenta "Almacén MP" tiene comisión de QR de 80 puntos básicos
    Y que en 23 pagos con QR por $230.000 Mercado Pago descontó $2.760
    Cuando abro Hoy
    Entonces veo que en QR me cobran 1,2 % y tengo cargado 0,8 %
    Y al tocar "Usar desde hoy" con mi PIN los próximos pagos usan 1,2 %
    Y la rentabilidad del mes anterior no cambia

  @PC-5
  Escenario: Controlar un lote cuando llega la liquidación
    Dado que cerré la caja del lunes con el lote 12 por $50.000 sin controlar
    Y la del martes con el mismo lote 12 por $30.000
    Cuando anoto $80.000 en "Lotes de tarjeta"
    Entonces el lote 12 sale de la lista
    Y los dos Cierres Z siguen como estaban
```

## Pruebas nuevas en la sección 8.1
**Texto actual:** no existen. **Se agregan** con los siguientes números libres (otras propuestas pendientes también suman casos), y se suman a la fila OBJ-07 de 8.2:

> | **CP-NN** | Comisión informada distinta de la cargada (RN-26) | QR a 80 pb; 9 pagos y después 10 a 1,2 %; uno devuelto, uno sin el dato y uno de antes de la comisión vigente | Con 9 no avisa; con 10, sí. Los otros tres no cuentan. Una diferencia de 9 pb no avisa y una de 10, sí. Leer dos veces el mismo pago lo cuenta una vez. «Usar desde hoy» crea una fila, pide PIN y el aviso se va. | Borde |

> | **CP-NN** | Control posterior de un lote (RN-22) | El mismo lote en dos turnos seguidos; un total que coincide y otro que no | Un renglón con la suma. Si coincide, sale de la lista. Si no, queda hasta cerrarlo con nota; sin nota no se cierra. Un cierre nuevo del mismo lote lo devuelve a la lista. El Cierre Z, su reimpresión y el efectivo esperado no cambian. El Cajero no accede. | Positivo / Negativo |

## Cambio en la sección 11 (pantallas)
**Texto actual:**

> **Cobros y facturas:** cuentas de cobro (con comisiones por medio, RN-26), cobros recibidos, facturación, tope anual.

> | Cobros recibidos | Transferencias que entran sin venta, estado, facturar, "No es venta", pausa, NC | PC-2/PC-3 |

**Texto propuesto:**

> **Cobros y facturas:** cuentas de cobro (con comisiones por medio **y la que informa Mercado Pago**, RN-26), cobros recibidos, facturación, tope anual.

> | Cobros recibidos | Transferencias que entran sin venta, estado, facturar, "No es venta", pausa, NC | PC-2/PC-3 |
> | **Lotes de tarjeta** | **Lotes de la terminal a mano pendientes o con diferencia, control contra la liquidación (RN-22)** | **PC-5** |

## Qué se ve y dónde
El dibujo se hace después de la aprobación. Todo es solo para el Dueño y se puede usar con mouse o teclado.

- **Hoy, avisos «para tener en cuenta»:** «En QR te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP.», con un botón que lleva a esas comisiones. Y «2 lotes de tarjeta sin controlar.», que lleva a la lista. Se van solos al resolverlos.
- **Configuración › Cuentas de cobro › Comisiones:** arriba de la lista, por cada medio con diferencia, el promedio, cuántos pagos se miraron, lo cobrado y lo descontado, con **«Usar desde hoy»**. Pide el PIN. En tarjeta, además, «Revisá también el recargo por cuotas».
- **Cobros › pestaña nueva «Lotes de tarjeta»**, al lado de «Conciliación del mes». Aparece solo si alguna vez se cobró con una terminal a mano.
  - Cada renglón: cuenta, número de lote, cierres que abarca, cantidad de pagos, total del sistema, total anotado y diferencia.
  - Al elegir uno, a la derecha: el detalle por cierre, el campo «Total de ventas según la liquidación (antes de descuentos)» y «Guardar». Con diferencia aparecen la nota y «Cerrar con diferencia».
  - Una segunda vista, «Controlados», muestra lo ya resuelto. Si uno se anotó mal, se vuelve a controlar.
- **Caja y Cierre Z:** sin cambios. Los avisos nuevos no aparecen ahí y al Cajero no se le muestran.

## Impacto
- **Requisitos / CP:** RF-22, RF-75, RN-21, RN-22, RN-26, HU-12 y dos CP nuevos. CP-66 y CP-67 no cambian. Al aplicarla, también se actualiza el ADR 0055.
- **Migraciones:** una por parte: `comision_informada` y las dos tablas del control de lotes, todas de solo agregado. El número se reserva al programar (la última es la 0109). No tocan datos existentes.
- **Código de comisiones (`pagos`):** en `ConsultarCobrosCuenta`, anotar la comisión antes de saltear los pagos de la caja; leer las cuotas de esa misma respuesta; calcular el promedio (la cuenta, en `shared/dinero`). También se anota lo que trae la búsqueda de transferencias. «Usar desde hoy» usa el alta que ya existe (`CargarComision`).
- **Código de lotes (`contabilidad`):** listar, controlar y ver los controlados; el Cierre Z no se toca. De paso hay un detalle para corregir: al reimprimir un cierre, la cantidad de pagos del lote no cuenta los cobros de cuenta corriente, aunque el importe sí los incluye (`ListarConciliacionesLote`).
- **API:** los promedios se suman a `GET /api/cuentas-cobro/{id}/comisiones`; rutas nuevas para los lotes; dos códigos nuevos en los avisos de salud. Todo lo de los lotes funciona sin internet.
- **Pantallas:** `Hoy`, `ModalComisiones`, `PestanasCobros` y una vista nueva para los lotes.
- **Pruebas:** de tabla para el promedio, los límites y la unión de lotes; de integración con adaptadores falsos para que un pago de QR con venta deje su comisión y siga sin aparecer en Cobros recibidos; Vitest para las pantallas. Nunca Mercado Pago real.
- **[Persona]:** con los primeros pagos reales, comparar uno de cada medio con el detalle de Mercado Pago. Hay que confirmar que el importe informado es todo lo que descuenta, con IVA.
- **Tareas del plan:** dos tareas independientes, comisiones (chica) y lotes (mediana).
- **Esfuerzo:** medio.

## Riesgos
- **El promedio mezcla pagos distintos.** Débito y crédito, o plazos distintos de acreditación, pueden tener otra tasa. Para estimar la ganancia el promedio sirve, pero puede no coincidir con la tarifa que publica Mercado Pago. Por eso se muestran los números y decidís vos.
- **Solo ve las cuentas de Mercado Pago con «Cobros recibidos» prendido.** Con eso apagado, solo entran las transferencias que busca la caja. En una terminal de otro banco la comisión se sigue cargando a mano.
- **Una comisión que baja a cero no se detecta.** Si Mercado Pago no manda el dato, no se puede saber si no cobró o si no informó.
- **Las retenciones de impuestos no entran**: se compara solo la comisión.
- **Número de lote repetido.** Si la terminal vuelve a empezar la numeración, dos lotes distintos podrían llamarse igual. Se juntan solo si son de turnos seguidos, y el detalle por cierre queda a la vista.
- **Anotar el total después de descuentos** daría siempre diferencia. El campo aclara cuál va.
- **Devoluciones en la terminal.** El total del sistema es lo cobrado, sin restarlas, y la liquidación puede traerlas restadas. Se cierra con nota.
- **Cobros de cuenta anulados (propuesta 0122).** Si se anula un cobro con tarjeta de un cierre anterior, el descuento va al turno de hoy. Si no se vuelve a cargar, el lote viejo queda con diferencia: se cierra con nota.

## Alternativas
- **Dejarlo como está.** Hay que mirar la comisión en Mercado Pago cada tanto y abrir cada cierre para ver sus lotes.
- **Solo las comisiones.** Es la parte chica y alcanza si todo se cobra con Mercado Pago. Los lotes se agregan el día que haya una terminal a mano.
- **Cambiar la comisión sola,** sin preguntar. Una promoción de pocos días cambiaría los números sin que lo sepas.
- **Consultarle a Mercado Pago la comisión de cada pago.** Suma consultas y RN-26 lo prohíbe. No hace falta.
- **Permitir corregir el Cierre Z.** Rompe la regla de que un cierre no se modifica.

## Queda afuera
- Usar la comisión real de QR y Point en Rentabilidad, pago por pago. Esos pagos siguen como «estimada», con la comisión cargada al día.
- Cambiar solo el recargo por cuotas.
- Anotar lo que descontó la terminal a mano para calcular su comisión.

## Preguntas para el Dueño
1. **¿Vas a cobrar con una terminal que no sea la Point de Mercado Pago (cargada a mano)?** Si no, conviene hacer solo las comisiones.
2. **¿Está bien avisar desde 0,10 puntos de diferencia ($1 cada $1.000) y con 10 pagos?** Con menos, avisa por cosas sin importancia.
3. **¿A los cuántos días tiene que aparecer en Hoy un lote sin controlar?** Se proponen 3; si tu liquidación tarda más, conviene subirlo.

## Recomendación
Aprobar las dos partes y programarlas por separado. Primero las comisiones, que son chicas y sirven con cualquier cuenta de Mercado Pago. Los lotes, solo si vas a usar una terminal a mano. Al instalar, cargar bien las comisiones: el aviso necesita 10 pagos reales por medio para empezar a comparar.

## Respuesta del Dueño (2026-12-25)

Comisiones: se aprobó con lo recomendado (aviso desde 0,10 puntos de diferencia y 10 pagos). Lotes: el Dueño va a cobrar con varias terminales, no solo con la Point de Mercado Pago; se aprobó entera, con aviso en Hoy a los 3 días. La parte de lotes se aplicó al maestro (2026-12-25).
