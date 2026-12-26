# Propuesta 0125 — Volver a facturar un pago digital cuya factura se anuló

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: auditoría del 2026-12-25, punto I32, segunda parte (el Dueño aprobó trabajarlo; falta aprobar este texto)
- Requisitos: RF-38, RF-89, RN-04, RN-21, HU-08, secciones 7.2 y 7.4 y un CP nuevo
- Decisión técnica: ADR a reservar al programarla (amplía el ADR 0109 y cambia el punto 4 del ADR 0056)

## Motivo
Un cliente paga $ 13.000 por transferencia y la factura sale a Consumidor Final. Después pide que salga con su CUIT. El Dueño entra a la venta, elige corregir la factura y hace la Nota de Crédito por el total. Hasta ahí, bien. Pero cuando quiere hacer la factura correcta, **no puede**: el botón «Facturar de nuevo» no aparece. La venta queda cobrada y sin factura, y la conciliación del mes tampoco lo avisa. La única salida es facturar en la web de ARCA y cargarlo como «facturado afuera».

«Facturar de nuevo» ya existe, pero solo para el fiado y para las facturas que se piden con `C`. Con transferencia, QR y tarjeta, el sistema toma la factura anulada como si todavía contara. La auditoría lo probó con ARCA simulada y el código sigue igual (`FacturarDeNuevoVenta`, la vista `venta_refacturable` y el índice `comprobante_fiscal_pago`).

Pasa también en un caso más raro: el cobro se facturó solo al Cierre Z, se le hace una Nota de Crédito y la venta se anota **mientras esa nota todavía espera a ARCA**. El sistema cree que la plata sigue facturada, cierra el pedido y no lo vuelve a intentar.

El documento maestro ya dice en RN-04 que «lo anulado con Nota de Crédito sí vuelve a ser facturable», pero RF-38 solo explica cómo para el fiado. Esta propuesta completa lo que falta.

## Cómo queda la regla, en corto
1. Se puede cuando la factura del pago se anuló **entera** y ARCA ya autorizó la Nota de Crédito.
2. Sale otra Factura C por **ese pago**: mismo monto, mismo CUIT (el de la cuenta que cobró) y fecha del día en que se hace. No mueve plata ni mercadería.
3. Se puede **corregir a nombre de quién sale**. Sin eso, la factura nueva repetiría el error más común.
4. Pide el PIN del Dueño y queda en la auditoría. Nunca sale sola.
5. Un pago tiene, como mucho, **una factura sin anular**. Tocar el botón dos veces no hace dos facturas.

## Cambio en RF-38
**Texto actual (última oración):** «Autorizada la Nota de Crédito sobre la factura de un fiado, lo anulado vuelve a ser facturable: se factura con el pago posterior (RN-04) o se vuelve a emitir la factura de la venta por ese monto, con PIN.»

**Texto propuesto:** «Autorizada la Nota de Crédito sobre la factura de un fiado, lo anulado vuelve a ser facturable: se factura con el pago posterior (RN-04) o se vuelve a emitir la factura de la venta por ese monto, con PIN. Anulada entera, con Notas de Crédito autorizadas, la factura de un pago digital de una venta (la propia o la del cobro recibido unido a ese pago), ese pago se puede volver a facturar a mano, con PIN, si la venta no tiene devoluciones: por el monto del pago, con el CUIT de su cuenta (RN-16) y con el mismo receptor o uno corregido (RN-09, RN-11). El sistema nunca rehace solo una factura anulada.»

## Cambio en RN-04
**Texto actual (última oración):** «Lo anulado con Nota de Crédito sí vuelve a ser facturable (RF-38).»

**Texto propuesto:** «Lo anulado con Nota de Crédito sí vuelve a ser facturable (RF-38). Un pago digital tiene como máximo una factura sin anular ni descartar: solo admite otra cuando la anterior quedó anulada entera (`AnuladaConNC`); con una Nota de Crédito parcial no se emite otra.»

## Cambio en RN-21 (tabla de acciones)
**Texto actual:** «| Nota de Crédito de una venta sin devolución (RF-38, con motivo; `NOTA_CREDITO_VENTA`) | Sí | Sí |». No hay ningún renglón para «Facturar de nuevo», aunque el sistema ya pide el PIN y lo audita.

**Agregar a continuación:** «| Volver a facturar lo anulado con Nota de Crédito, de una `C` o de un pago digital (RF-38; `FACTURA_C_DE_NUEVO`; el detalle dice si se corrigió el receptor, nunca su documento) | Sí | Sí |»

## Cambio en RF-89 (conciliación)
**Texto actual, punto (a):** «(a) pagos digitales de ventas y de cuenta corriente sin comprobante con CAE, o con su comprobante `PendienteCAE` de más de 24 h o `RechazadaARCA` sin resolver (RN-19);»

**Texto propuesto:** «(a) pagos digitales de ventas y de cuenta corriente sin comprobante con CAE, o con su comprobante `PendienteCAE` de más de 24 h o `RechazadaARCA` sin resolver (RN-19), y pagos digitales de una venta sin devoluciones cuya factura se anuló entera con Nota de Crédito y no se volvió a facturar;»

**Agregar al final de las «Reglas de cálculo de RF-89»:** «- Si un pago se volvió a facturar, se compara contra la factura nueva; la anulada no cuenta como comprobante duplicado.»

El ADR 0056 (punto 4) da hoy por resuelta una factura anulada. Cambia solo para los pagos de una venta: un cobro sin venta anulado sigue dándose por resuelto.

## Cambio en la sección 7.2 (modelo de datos)
**Texto actual:** «PAGO ||--o| COMPROBANTE_FISCAL : se_factura_en»

**Texto propuesto:** «PAGO ||--o{ COMPROBANTE_FISCAL : se_factura_en»

**Agregar en «Unicidad»:** «`COMPROBANTE_FISCAL.pago_id` entre las facturas (tipo 11) que no están `Descartado` ni `AnuladaConNC`».

## Cambio en la sección 7.4
Sin estados ni flechas nuevas: `AnuladaConNC` sigue siendo final y la factura nueva es otro comprobante, que nace en `PendienteCAE`.

**Texto actual:** «Una Nota de Crédito sin devolución (RF-38) mueve la factura por las mismas transiciones de arriba (`ConNCParcial`, `AnuladaConNC`), pero no cambia la venta ni mueve plata ni mercadería.»

**Agregar al final:** «Volver a facturar lo anulado crea otro comprobante; el anulado no cambia.»

## Cambio en HU-08
**Texto actual:** ningún escenario anula y vuelve a facturar un pago digital. HU-08 no cita RF-38 en su encabezado.

**Agregar RF-38 al encabezado y, al final:**
```gherkin
  @PC-3
  Escenario: Volver a facturar una transferencia con el cliente corregido
    Dado una venta de $13.000 pagada por transferencia a la cuenta "B" del CUIT B
    Y que su Factura C a Consumidor Final se anuló entera con una Nota de Crédito autorizada
    Cuando el Dueño toca "Facturar de nuevo", carga el CUIT del cliente y pone su PIN
    Entonces sale otra Factura C del CUIT B por $13.000 a nombre de ese cliente
    Y no se mueve plata ni mercadería
    Y si se repite el pedido no sale otra factura

  @PC-3
  Escenario: Con la Nota de Crédito en trámite todavía no se factura de nuevo
    Dado una venta pagada por transferencia cuya Nota de Crédito todavía espera el CAE
    Cuando el Dueño quiere volver a facturarla
    Entonces no se emite ninguna factura y se explica que hay que esperar a ARCA
```

## Prueba nueva en la sección de casos de prueba
**Texto actual:** el último número usado es CP-79. El número se asigna al aplicarla, porque otras propuestas pendientes también suman casos.

**Agregar** (y sumarlo a la fila OBJ-03 de 8.2):

> | **CP-NN** | Volver a facturar un pago digital anulado | Venta de $20.000: $8.000 con QR (CUIT A) y $12.000 con tarjeta (CUIT B), las dos facturadas; se anula entera la del QR | «Facturar de nuevo» ofrece solo los $8.000 y sale una Factura C del CUIT A; la de $12.000 no se toca. Repetirlo no emite otra. Antes de rehacerla, la conciliación la muestra; después, no. | Borde |

## Cuándo no se puede, y qué dice
| Situación | Qué ve el Dueño |
|---|---|
| La Nota de Crédito espera a ARCA o fue rechazada | «La nota de crédito todavía no está autorizada. Probá de nuevo en un rato.» o «ARCA rechazó la nota de crédito: resolvela primero en Facturas pendientes.» |
| Se anuló solo una parte | El botón no aparece. Si hace falta rehacerla, se anula el resto y sale la factura entera. |
| La venta tiene devoluciones | El botón no aparece, igual que hoy con la `C`. |
| Falta elegir a qué transferencia corresponde el pago, o hay un cobro sin venta del mismo monto que ya tiene factura (las mismas dudas del ADR 0114) | «Puede que esta plata ya esté facturada. Elegí primero a qué transferencia corresponde.» |
| Llega al monto que exige identificar al cliente (RN-09) y no hay documento | «Hay que poner el documento del cliente.» |
| Al CUIT le falta el punto de venta | «A ese CUIT le falta el punto de venta.» |

## Qué se ve en la pantalla
El dibujo se hace después de la aprobación. No hay pantallas nuevas.
- **Ventas (`Alt+T`), pie de la venta:** aparece el mismo botón «Facturar de nuevo…» cuando hay un pago digital anulado.
- **Ventana «Facturar de nuevo»:** hoy tiene una frase y el PIN. Suma:
  - Qué se factura: «Transferencia · cuenta B · $ 13.000». Si hay más de una factura para rehacer (por ejemplo, un QR y una `C`), se elige; se hace de a una.
  - «¿A nombre de quién?»: «Igual que la anulada» (con el documento tapado), «Consumidor Final» u «Otro cliente», con tipo de documento, número y condición frente al IVA, como en «Corregir y reenviar».
  - Una línea fija: «Sale con el CUIT de la cuenta que cobró. No mueve plata.»
- **Al terminar:** un aviso con el monto. La factura se imprime o se manda desde Ventas, sin abrir el cajón.
- **Ventana «Hacer una nota de crédito»:** la primera parte de I32 agrega ahí un aviso de que ese pago no se podrá volver a facturar. Con esto programado, ese aviso cambia a: «Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde esta venta.» En un cobro de cuenta y en una nota parcial sigue el aviso original.
- **Conciliación del mes:** un renglón «Factura anulada y sin rehacer», que abre la venta.

## Impacto
- **Tareas del plan:** una tarea nueva, de esfuerzo medio, con revisión fiscal y de datos. La pantalla va después del diseño aprobado.
- **API:** `POST /api/ventas/{id}/factura-de-nuevo` suma `pago_id` y `receptor`, opcionales. Sin `pago_id` hace lo de hoy con la `C`. Sigue siendo una ruta solo con PIN del Dueño.
- **Backend, facturación:** `nota_credito_cuenta.go` y su repositorio (`LeerRefacturable`, alta de la factura nueva). El CUIT sale de la cuenta del pago y el punto de venta es el vigente. El receptor nuevo se guarda en el comprobante, sin tocar la venta, y se valida como en `validarReceptorReenvio`. Todo se controla otra vez dentro de la transacción y la emisión sale por el outbox, sin llamar a ARCA ahí.
- **Lo que no cambia a propósito:** `yaTieneComprobante` sigue contando la anulada, para que un evento viejo repetido no facture solo. Tampoco cambia lo del ADR 0114: si el cobro recibido ya estaba anulado entero **antes** de anotar la venta, esa venta saca su primera factura como cualquier otra.
- **Migración:** una, solo hacia adelante. Rehace el índice `comprobante_fiscal_pago` y el trigger `comprobante_fiscal_alta` para que una factura `AnuladaConNC` deje lugar a otra. No toca ninguna fila. Las ventas que ya quedaron así se van a poder facturar.
- **Lugares que hoy suponen una sola factura por pago:**
  - la conciliación, que marcaría «doble comprobante», y su control de devoluciones, que daría por buena la nota de la factura vieja;
  - `pagos_anotados.go`, que mostraría el mismo pago dos veces;
  - la impresión (`hardware/adaptadores/fiscal/fuente.go`), que tiene que sacar la vigente y no la anulada.
- **Frontend:** `ModalConsultarVentas.svelte`, `VentanaFacturaDeNuevo.svelte`, `VentanaNotaCreditoVenta.svelte` y la conciliación.
- **Tope del Monotributo (RN-02):** sin cambios de cálculo. La nota resta y la factura nueva suma en el mes de su fecha.
- **Pruebas:** transferencia, QR y tarjeta; factura propia y factura del cobro recibido; venta anotada con la nota todavía en trámite; pago mixto; nota parcial, pendiente y rechazada; venta con devoluciones; receptor igual, corregido e inválido; tope de RN-09; dos pedidos a la vez; anular y rehacer dos veces; devolver la venta después de rehacer; evento viejo repetido; conciliación antes y después; migración sobre una base con datos. Todas con ARCA falso.
- **Documentos:** ADR nuevo, nota en el ADR 0056, CHANGELOG y `CLAUDE.md`.

## Riesgos
- **Dos facturas por la misma plata.** Es el riesgo principal, porque se afloja un candado de la base. Se cubre así: el candado sigue para toda factura que no esté anulada entera, `AnuladaConNC` no tiene vuelta atrás y nada la rehace solo.
- **Rehacer una factura que estaba bien anulada.** Si la venta no existió, lo correcto es devolverla, no refacturarla. Por eso pide PIN y no se ofrece en ventas con devoluciones.
- **Fecha distinta.** La factura nueva lleva la fecha de hoy. Si la venta es del mes pasado, la conciliación la muestra como «facturado en otro mes», sin error.
- **No corrige una cuenta mal elegida.** Si el pago se anotó en una cuenta de otro CUIT, la factura nueva sale con ese mismo CUIT: el sistema nunca factura con otro lo que cobró una cuenta (RN-16).
- **Un renglón más en la conciliación** si se anuló una factura a propósito sin devolver la venta. Es un aviso: no bloquea nada.

## Alternativas
- **Solo avisar antes de anular.** Es la primera parte de I32 y se hace igual. Evita la sorpresa, pero no permite corregir la factura.
- **Rehacer la factura sola al autorizarse la Nota de Crédito.** Descartada: repetiría el error y facturaría ventas que se quisieron anular.
- **Permitir rehacer también una parte.** Descartada: dejaría dos facturas vigentes del mismo pago y complicaría las devoluciones. Se llega a lo mismo anulando el resto.
- **Sacarla como si fuera una `C`, sin decir qué pago es.** Más corta, pero la conciliación no sabría que ese pago ya tiene factura.
- **Dejar el mismo receptor, sin poder corregirlo.** Más simple, pero no sirve para el caso más común.
- **Seguir facturando en la web de ARCA** y cargarlo como «facturado afuera». Funciona, pero la venta queda sin factura en el sistema.

## Queda afuera
- La factura de un **cobro de cuenta** (`Alt+W`) anulada: lo anulado se mezcla con lo que cubre fiados futuros y puede facturarse dos veces. Necesita su propia propuesta.
- Un **cobro recibido sin venta** anulado: anularlo ya es decir que no se factura. Si después se une a una venta, ahí sí se puede.
- Corregir el receptor al rehacer una `C`: hoy sale igual que la anulada y esta propuesta no lo cambia.
- Una factura **descartada** (ARCA nunca la autorizó): sigue sin rehacerse (ADR 0045).

## Recomendación
Aprobarla como está: solo ventas, solo facturas anuladas enteras, con PIN y pudiendo corregir el receptor. Mientras no esté programada, conviene no anular la factura de una transferencia, un QR o una tarjeta para corregirla, salvo que se vaya a hacer la nueva en la web de ARCA.

## Preguntas para el Dueño
1. ¿Se puede cambiar a nombre de quién sale la factura nueva? Recomendado: sí.
2. ¿La conciliación del mes tiene que mostrar las ventas con la factura anulada y sin rehacer? Recomendado: sí. Hoy está decidido que no.
3. ¿Alcanza con las ventas, dejando los cobros de cuenta para otra propuesta? Recomendado: sí.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: el cambio de receptor, la conciliación con la factura anulada y sin rehacer, y solo ventas (2026-12-25).
