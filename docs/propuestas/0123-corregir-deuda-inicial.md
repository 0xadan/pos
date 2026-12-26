# Propuesta 0123 — Corregir la deuda inicial de un cliente

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I14
- Sección del documento maestro: RF-21, RF-86 (reglas), RN-01, RN-21, sección 7.2, HU-07 y un CP nuevo
- Decisión técnica: necesita un ADR nuevo, que reemplaza en parte el punto 5 del ADR 0016 («solo al crear el cliente»)

## Motivo
Al pasar el cuaderno de fiados al sistema, lo que cada cliente ya debía se carga una sola vez, al crearlo. Si algo sale mal, no hay arreglo:

- **Se cargó mal.** Juan debía $5.000 y se anotó $50.000. La ficha no deja cambiarlo, y tampoco se puede dar de baja a Juan para crearlo de nuevo, porque «debe».
- **Se olvidó.** Pepe se creó sin deuda y después aparece que debía $8.000. No hay dónde anotarlo: habría que crear a Pepe otra vez.

Hoy la única forma de bajar esa deuda es anotar un cobro que no existió. Si se anota en efectivo, el cierre espera plata que no está en el cajón; si se anota como transferencia, ensucia los cobros de esa cuenta.

La propuesta agrega una acción, **«Corregir la deuda inicial»**: se escribe cuánto debía de verdad y por qué, y el sistema agrega un renglón con la diferencia. No se borra nada, no pasa por la caja y no genera factura.

Comprobado en el código (4ef0dce7): el movimiento `SALDO_INICIAL` se crea solo en el alta (`contabilidad/servicio/clientes.go`, `CrearCliente`), el único `AJUSTE` nace al devolver una venta fiada, y la base rechaza la baja de un cliente con saldo distinto de cero (migración 0007).

## Cambio en RF-21
**Texto actual:** «Con el fiado apagado (`fiado_enabled`) no se puede fiar ni cargar una deuda inicial; los clientes se cargan, editan y eligen igual, y las deudas que ya existen se cobran.»

**Texto propuesto:** «Con el fiado apagado (`fiado_enabled`) no se puede fiar ni cargar o subir una deuda inicial; los clientes se cargan, editan y eligen igual, y las deudas que ya existen se cobran o se corrigen para abajo. **La deuda inicial** (lo que el cliente ya debía antes de usar el sistema) se carga al crearlo y después se puede **corregir**, o cargar por primera vez si se creó sin deuda: se escribe cuánto debía de verdad (puede ser $0) y el motivo, y el sistema agrega un movimiento `AJUSTE` por la diferencia. Pide PIN (RN-21), no necesita turno abierto, no es un `PAGO`, no entra al arqueo y nunca se factura. El movimiento original no se modifica ni se borra. La deuda inicial vigente es el `SALDO_INICIAL` (o $0) más sus correcciones; no incluye las compras ni los pagos. Funciona sin internet.»

## Cambio en RN-01
**Texto actual:** «En la devolución de un fiado, el ajuste se imputa primero al cargo de su propia venta (con `facturable = 0`); el resto, si lo hay, sigue FIFO.»

**Texto propuesto (se agrega a continuación):** «La corrección que **baja** la deuda inicial se imputa primero a la propia deuda inicial (el `SALDO_INICIAL` y las correcciones que la subieron, con `facturable = 0`), nunca antes a una compra; el resto, si lo hay porque el cliente ya había pagado más que la deuda corregida, queda a favor y sigue FIFO. La corrección que **sube** la deuda inicial es una deuda más, que no se factura.»

Sin esta regla, bajar la deuda inicial podría descontarse de una compra vieja, y esa compra ya no saldría en la factura cuando el cliente la pague por transferencia.

## Cambio en las reglas de RF-86 (antigüedad del fiado)
**Texto actual:** «- Se suman todos los créditos y ese total se descuenta de los cargos de más viejo a más nuevo (por `fecha_hora` y, si empatan, por `id`). Lo que queda sin cubrir de cada cargo es su **parte pendiente**.»

**Texto propuesto:** «- Se suman todos los créditos y ese total se descuenta de los cargos de más viejo a más nuevo (por `fecha_hora` y, si empatan, por `id`), salvo la devolución de un fiado, que baja primero el cargo de su venta, y la corrección que baja la deuda inicial, que baja primero la deuda inicial. Lo que queda sin cubrir de cada cargo es su **parte pendiente**.»

**Texto actual:** «- El `SALDO_INICIAL` cuenta desde la fecha en que se cargó.»

**Texto propuesto:** «- El `SALDO_INICIAL` cuenta desde la fecha en que se cargó. Lo que agrega una corrección cuenta desde la fecha de la corrección; una corrección que baja la deuda no cambia la fecha de lo que queda.»

La excepción de la devolución ya figura en RF-86 y ya funciona así; se escribe acá para que las dos excepciones estén juntas.

## Cambio en RN-21
**Texto actual (se conserva):** «| Vender fiado por encima del límite del cliente | Sí | Sí |»

**Agregar debajo:** «| Corregir la deuda inicial de un cliente, o cargarla después de crearlo (`DEUDA_INICIAL_CORREGIDA`, con motivo) | Sí | Sí |»

Vale la regla general de RN-21: el Cajero necesita el PIN del Dueño; si ya está operando el Dueño, no se le vuelve a pedir. La auditoría guarda el cliente, la deuda anterior, la nueva, el motivo, quién la hizo y quién la autorizó.

## Cambio en 7.2 (modelo de datos)
`MOVIMIENTO_CC` no cambia. Se agrega una tabla de solo agregado:

```
    CORRECCION_DEUDA_INICIAL {
        int movimiento_id PK "MOVIMIENTO_CC tipo AJUSTE sin venta"
        int cliente_id FK
        int anterior_centavos "deuda inicial vigente antes, desde 0"
        int nueva_centavos "deuda inicial correcta, desde 0; distinta de la anterior"
        string motivo
        string clave_solicitud "UNIQUE"
        int usuario_id FK
        int autorizado_por FK
        datetime created_at
    }
```

**Texto actual (lista de registros de solo agregado):** «`MOVIMIENTO_CC`, `IMPUTACION_CC`, `HISTORIAL_PRECIO`,»

**Texto propuesto:** «`MOVIMIENTO_CC`, `CORRECCION_DEUDA_INICIAL`, `IMPUTACION_CC`, `HISTORIAL_PRECIO`,»

En el diagrama se agregan las relaciones con `CLIENTE` y `MOVIMIENTO_CC`.

## Cambio en HU-07 y pruebas
**Agregar al final de HU-07:**
```gherkin
  @PC-4
  Escenario: Corregir una deuda inicial mal cargada
    Dado que cargué a "Juan" con una deuda inicial de $50.000 y debía $5.000
    Cuando corrijo la deuda inicial a $5.000 con el motivo "Error al pasar el cuaderno" y el PIN del Dueño
    Entonces Juan debe $5.000 y en su cuenta quedan los dos movimientos
    Y el efectivo esperado del turno no cambia y no se genera ninguna factura
    Y la corrección queda en la auditoría

  @PC-4
  Escenario: Cargar la deuda vieja de un cliente que ya existe
    Dado que "Pepe" se creó sin deuda y después compró $3.000 fiado
    Cuando cargo una deuda inicial de $8.000 con un motivo y el PIN del Dueño
    Entonces Pepe debe $11.000
    Y si paga todo por transferencia, la factura sale solo por los $3.000 de la compra
```

**Agregar un CP** (el número se asigna al aplicar, porque hay otras propuestas en curso; se suma a la fila OBJ-07 de 8.2): «Corrección de la deuda inicial | Deuda inicial $50.000, compra fiada $3.000, sin pagos | Corregir a $5.000: saldo $8.000, el ajuste de $45.000 baja solo la deuda inicial y la compra sigue completa para facturar. Repetir el envío no agrega otro movimiento. A $0 y sin compras, el cliente se puede dar de baja. Sin PIN (Cajero), sin motivo o con el mismo monto, no se guarda nada. | Borde»

## Qué se ve y dónde
El dibujo se hace después de la aprobación.

1. **Ficha del cliente** (Gestión › Clientes), recuadro «Datos»: un renglón nuevo, **«Deuda inicial»**, con el monto vigente («$50.000» o «No tenía») y el botón **«Corregir»** a la vista. En un cliente dado de baja no está: primero se reactiva.
2. **Ventana «Corregir la deuda inicial»:**
   - «Hoy figura: $50.000».
   - Campo «Debía de verdad», en pesos, y campo «Motivo», obligatorio y corto.
   - Antes de guardar, el resultado: «Se descuentan $45.000. Juan va a deber $5.000.»
   - Si el cliente ya había pagado más que la deuda corregida, un aviso: «Ya pagó $10.000 de esta deuda: le quedan $5.000 a favor.»
   - PIN del Dueño si opera un Cajero, y los botones «Corregir» y «Cancelar».
3. **Movimientos del cliente:** un renglón «Corrección de la deuda inicial · Error al pasar el cuaderno», con el importe y el saldo.
4. **Ventana «Editar»:** el campo «Ya debía (saldo inicial)» sigue sin poder tocarse, pero muestra el monto vigente. El texto «El saldo inicial se carga una sola vez, al crear el cliente.» pasa a «La deuda inicial se corrige desde la ficha del cliente.»
5. **Auditoría:** «Deuda inicial corregida», con el antes y el después.

## Impacto
- **Requisitos / CP:** RF-21, RF-86, RN-01, RN-21, 7.2, HU-07; un CP nuevo. CP-29 y CP-62 no cambian.
- **Tareas del plan:** una tarea nueva, con la parte del servidor primero y la pantalla después del dibujo aprobado.
- **Código (`backend/internal/contabilidad`):**
  - Una función nueva y `POST /api/clientes/{id}/deuda-inicial` con `anterior_centavos`, `nueva_centavos`, `motivo`, `clave_solicitud` y `pin`. Repetir la clave devuelve la primera respuesta; con otros datos, o si la deuda inicial cambió mientras tanto, da 409. El movimiento, su imputación, la corrección y la auditoría van en una sola transacción.
  - `dominio/antiguedad.go`: la corrección para abajo tiene que descontarse primero de la deuda inicial; hoy solo lo hace la devolución con su venta.
  - `GET /api/clientes/{id}` y `/movimientos` informan la deuda inicial vigente y qué ajustes son correcciones.
  - La facturación no cambia: solo es facturable lo que un pago cubre de un `CARGO` (`ImputarFIFO` y el control de `imputacion_cc`).
  - Si también se aprueba la 0122, una corrección que baja la deuda y un cobro anulado después tienen que dar el mismo saldo y la misma antigüedad en cualquier orden.
- **Migraciones:** una nueva, que solo agrega la tabla de arriba con sus controles. No toca datos existentes.
- **Pantallas:** `CuentaClientePanel.svelte`, `ModalCliente.svelte`, una ventana nueva, `clientesVista.ts`, `clientesApi.ts` y `auditoriaVista.ts`.
- **Pruebas:** subir, bajar, llevar a $0 y corregir dos veces; con pagos y compras de por medio; compra anterior a la deuda inicial; antigüedad y vencido; cobro por transferencia posterior (qué se factura); arqueo sin cambios; envío repetido; fiado apagado; PIN y auditoría; una transferencia que se está esperando mientras se corrige; y la pantalla.

## Riesgos
- **Tapar una deuda real.** Alguien podría «corregir» la deuda para perdonarla o para esconder un cobro que se guardó. Por eso pide PIN, motivo y auditoría, y el renglón queda a la vista en la cuenta. La acción solo cambia la deuda inicial, no las compras.
- **Un pago por transferencia ya cobrado de más.** Si Juan pagó $10.000 por transferencia a una deuda que en realidad era de $5.000, esos otros $5.000 quedan a favor y descuentan compras, pero esa parte no sale sola en una factura: el pago ya se anotó contra una deuda que no se factura. Es un caso raro; la ventana lo avisa (pregunta 1).
- **Deuda vieja que aparece como nueva.** Los $8.000 de Pepe cuentan desde el día en que se cargan, igual que una deuda inicial cargada al crear al cliente. No figuran vencidos hasta que pasa el plazo.

## Alternativas
- **Dejar editar el campo «Ya debía» en la ficha.** Más corto de usar, pero cambia un registro que no se debe tocar y no deja rastro del error. Descartada.
- **Permitirlo solo si el cliente todavía no tiene pagos ni compras.** Más simple de programar, pero el error suele aparecer cuando el cliente viene a pagar. Descartada.
- **No dejar bajar la deuda por debajo de lo ya pagado.** Evita el saldo a favor sin factura, pero en ese caso la deuda sigue mal. Queda como opción de la pregunta 1.
- **Un ajuste libre de la cuenta, por cualquier motivo.** Sirve para más casos, pero abre la puerta a perdonar compras sin una devolución y complica qué se factura. Es otro tema; no se propone.
- **No hacer nada y anotar un cobro inventado.** Es lo que pasa hoy: descuadra la caja o los cobros.

## Preguntas para el Dueño
1. Si el cliente ya pagó más que la deuda corregida, ¿la diferencia le queda a favor, con un aviso? **Recomendado: sí.** La otra opción es no dejar bajar la deuda de lo ya pagado.
2. Cuando se agrega deuda vieja, ¿está bien que los días cuenten desde que se carga? **Recomendado: sí**, igual que hoy al crear el cliente. La otra opción es pedir también una fecha.

## Recomendación
Aprobarla con las dos respuestas recomendadas, y hacerla antes de pasar el cuaderno de fiados: es cuando más fácil es equivocarse. Esfuerzo medio.

## Queda afuera
- La deuda inicial que se carga **al crear** el cliente sigue como hoy: sin PIN y sin renglón en la auditoría.
- Perdonar o ajustar compras fiadas: para eso está la devolución.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las dos opciones recomendadas: el saldo a favor con aviso, y los días de la deuda vieja desde que se carga (2026-12-25).
