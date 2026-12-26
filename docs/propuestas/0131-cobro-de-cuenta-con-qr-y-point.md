# Propuesta 0131 — Cobrar una deuda con QR o con el Point sin anotarlo a mano

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28). QR hecho (T-NUE-124); **Point en pausa** hasta que el Dueño tenga la terminal
- Detectada en: auditoría del 2026-12-25, punto D29 (ya anotado en `docs/ideas.md`, T-PC3-04, y en `docs/tareas/BACKEND-PENDIENTE.md`)
- Sección del documento maestro: RF-08, RF-20, RF-21, RF-53, RNF-13, RN-03, RN-12, RN-14, RN-21, 7.2, 7.4, CU-01, CU-05, HU-07, pantallas y dos CP nuevos
- Decisión técnica: un ADR nuevo al programarla (extiende los ADR 0030, 0034, 0062 y 0102)

## Motivo
Cuando un cliente viene a pagar lo que debe (`Alt+W`), hoy pasa esto:

| Medio | Qué hace el sistema |
| :--- | :--- |
| Efectivo | Lo anota y calcula el vuelto |
| Transferencia | La busca en Mercado Pago, la muestra y la cajera la confirma |
| **QR** | **Nada: la cajera mira el celular y lo anota a mano** |
| **Tarjeta con el Point** | **Nada: escribe el monto en la terminal y copia marca, cuotas, lote y cupón** |

En una venta, en cambio, el QR y el Point ya funcionan solos: la caja manda el monto y se entera del pago. La diferencia trae tres problemas:

- **Errores de tipeo.** El monto se escribe dos veces, una en la terminal y otra en la caja.
- **Cobros anotados que no entraron.** Si la cajera confunde un pago con otro, el cliente deja de deber una plata que nunca llegó, y además sale una factura.
- **Más pasos y más PIN.** Anotar a mano con un Cajero pide el PIN del Dueño.

**Ejemplo.** Juan Pérez debe $20.000 y paga $8.000 con QR. Hoy la cajera mira el celular, ve el pago y lo anota. Con la propuesta toca «Cobrar con QR», Juan escanea el QR de la caja, le aparecen los $8.000 y, cuando paga, su cuenta queda sola en $12.000, con la factura pedida si corresponde.

No es urgente: hoy se puede cobrar, y efectivo y transferencia ya están resueltos. Pero es plata con factura, así que tiene que copiar **todas** las defensas de la venta o no hacerse.

## Cómo funcionaría
1. **Un cobro, un medio.** Se elige cliente, monto, medio y cuenta, como hoy. Si paga una parte con QR y otra en efectivo, son dos cobros seguidos, también como hoy.
2. **Todo se controla antes de mandar el monto:** caja abierta, cliente activo, deuda (o «dejar el resto a favor») y documento si el monto lo exige.
3. **Se espera el pago.** Mientras tanto no se cambia de medio ni de monto, y el lector se ignora con sonido de error. Si la PC se reinicia, la espera vuelve a aparecer.
4. **Cuando paga, se registra solo.** No hay que confirmar: a diferencia de una transferencia, el pago viene atado a ese cobro y no se puede confundir con otro. En un solo paso se baja la deuda, se guarda el pago, se pide la factura si corresponde y se imprime el comprobante si se pidió. No pide PIN y no abre el cajón.
5. **Si cancela o se vence,** el sistema primero le pregunta a Mercado Pago. Si el cliente había pagado justo antes, el cobro se registra. Si no, la deuda queda igual y se puede cobrar de nuevo.
6. **Si Mercado Pago no contesta,** se puede pasar a «cargar a mano», con las mismas reglas de la venta. El sistema sigue preguntando por el cobro anterior hasta saber qué pasó.
7. **Point: en 1 pago y sin recargo.** El cobro de deudas nunca llevó recargo por cuotas. Si el cliente quiere cuotas, queda «A mano».
8. **Un cobro por vez en cada cuenta de Mercado Pago.** El QR impreso es uno solo: con una venta esperando un pago en esa cuenta no se puede abrir el de una deuda, ni al revés.
9. **Sin internet** o con Mercado Pago apagado, se anota a mano como hoy.

### El caso difícil: el pago aparece tarde
Mercado Pago no contestó, se pasó a mano, y después aparece el pago:

| Qué hizo la cajera | Qué hace el sistema |
| :--- | :--- |
| Lo anotó a mano después de pasarlo: mismo cliente, cuenta, medio y monto | Une el pago a lo ya anotado. No baja la deuda ni factura otra vez |
| No lo anotó, o cobró de otra forma | No toca la cuenta. Queda un aviso fijo: «Entró un pago QR de $8.000 de Juan Pérez sin anotar», con «Anotarlo en su cuenta» y «Lo devolví en Mercado Pago» |

El aviso no se va solo ni se pierde al reiniciar. Sin caja abierta espera al próximo turno. Mientras no se elija, ese pago no se factura.

## Cambio en RF-21
**Texto actual:** «Con la integración de Mercado Pago prendida, una transferencia se puede esperar: el sistema la busca como en la caja (RN-03) y el cajero la confirma; sin internet se anota en modo Manual.»

**Texto propuesto:** «Con la integración de Mercado Pago prendida, una transferencia se puede esperar: el sistema la busca como en la caja (RN-03) y el cajero la confirma. **También se puede cobrar con el QR de la caja y con MP Point: el sistema manda el monto, espera el pago y, al aprobarse, registra el cobro solo, sin PIN. Cada cobro lleva un solo medio; con Point es en 1 pago y sin recargo (en cuotas, en modo Manual). Las validaciones (turno, deuda o saldo a favor, receptor y tope) se hacen antes de mandar el monto y no se repiten al aprobarse, porque la plata ya entró: si mientras tanto bajó la deuda, el resto queda a favor. Con el pago sin resolver no se anota otro cobro de ese cliente, salvo que se pase a modo Manual.** Sin internet se anota en modo Manual.»

## Cambio en RF-08
**Texto actual:** «con un `INTENTO_COBRO` por orden: `external_reference = venta-{id}-{intento}` (única por orden, como exige MP) y `X-Idempotency-Key` = UUID del intento; vencimiento explícito (`mp_qr_vencimiento`).»

**Texto propuesto:** el mismo, y a continuación: «En un cobro de cuenta corriente el intento es un `INTENTO_COBRO_CC`, con `external_reference = cuenta-{id del intento}` y las mismas reglas.»

## Cambio en RF-53
**Texto actual:** «Mientras el Dueño no cargue la tabla, el recargo se indica en cada cobro.»

**Texto propuesto:** el mismo, y a continuación: «En un cobro de cuenta corriente no hay recargo: con MP Point es en 1 pago y en modo Manual se anotan las cuotas del cupón.»

(La propuesta 0127 también agrega un texto al final de RF-53. No se pisan: van los dos.)

## Cambio en RF-20
**Texto actual:** «Antes de cerrar, el Cierre Z avisa cuántos tickets en espera hay;»

**Texto propuesto:** «**No se cierra con un cobro de cuenta corriente por QR o Point esperando el pago: primero se resuelve, se cancela o se pasa a modo Manual.** Antes de cerrar, el Cierre Z avisa cuántos tickets en espera hay;»

## Cambio en RNF-13
**Texto actual:** «MP (`X-Idempotency-Key` = UUID del `INTENTO_COBRO`; `external_reference` única por orden)»

**Texto propuesto:** «MP (`X-Idempotency-Key` = UUID del `INTENTO_COBRO` **o del `INTENTO_COBRO_CC`**; `external_reference` única por orden)»

## Cambio en RN-03
**Texto actual (primer punto):**

> * **Intento de cobro:** cada orden QR o Point es un `INTENTO_COBRO` con número correlativo dentro de la venta, `external_reference = venta-{id}-{intento}` y `X-Idempotency-Key` = UUID del intento. Si una orden vence o se cancela, el próximo cobro crea un intento nuevo; nunca se reutiliza la clave de un intento anterior.

**Texto propuesto:** el mismo, y a continuación: «En un cobro de cuenta corriente es un `INTENTO_COBRO_CC`, con `external_reference = cuenta-{id del intento}`. Cada cuenta de cobro admite un solo intento abierto, sea de una venta o de una cuenta corriente.»

**Texto actual (segundo punto):** «**QR / Point:** la venta se confirma cuando la orden pasa a `processed` (pago aprobado en la API de Orders).»

**Texto propuesto:** «**QR / Point:** la venta se confirma, **o el cobro de cuenta corriente se registra,** cuando la orden pasa a `processed` (pago aprobado en la API de Orders).»

**Agregar al final de ese punto:** «Si un cobro de cuenta corriente se pasó a modo Manual y después aparece aprobado, se une al cobro anotado a mano después de ese pase, con el mismo cliente, cuenta, medio y monto, que no esté anulado ni unido a otro pago. Si no hay uno, no se registra solo: queda un aviso hasta que una persona lo anota en la cuenta o marca que lo devolvió desde Mercado Pago. Ese pago no entra en Cobros recibidos (RN-23) ni se factura mientras no se anote.»

## Cambio en RN-12
**Texto actual:** «Un pago externo (MP, Point) se asocia a una sola venta: `UNIQUE` sobre su ID externo.»

**Texto propuesto:** «Un pago externo (MP, Point) se asocia a una sola venta **o a un solo cobro de cuenta corriente**: `UNIQUE` sobre su ID externo.»

## Cambio en RN-14
**Texto actual:** «Si la terminal no responde, se pasa a carga manual con el monto completo.»

**Texto propuesto:** el mismo, y a continuación: «Vale igual en un cobro de cuenta corriente.»

## Cambio en RN-21
**Texto actual:** la tabla no tiene filas para esto. La más cercana es:

> | Confirmar el cobro de una cuenta corriente con la transferencia que esperaba la caja (`COBRO_CC_TRANSFERENCIA`; Mercado Pago ya la aprobó) | No | Sí |

**Texto propuesto (filas nuevas debajo de esa):**

> | Cobro de una cuenta corriente aprobado por QR o MP Point (`COBRO_CC_INTEGRADO`; lo anota el sistema con el cliente, el medio, la cuenta y el monto) | No | Sí |

> | Pasar a modo Manual un cobro de cuenta corriente sin respuesta (`COBRO_CC_PASADO_MANUAL`). Anotar el pago a mano sigue la fila de «Confirmar a mano un cobro digital» | No | Sí |

> | Resolver un pago de cuenta corriente que llegó tarde: anotarlo en la cuenta o marcarlo devuelto desde Mercado Pago (`PAGO_CC_TARDIO_RESUELTO`, con lo elegido) | Solo si el operador es Cajero | Sí |

## Cambio en 7.2 (modelo de datos)
**Texto actual:** no hay una tabla para esto; `INTENTO_COBRO` pertenece siempre a una venta. **Se agrega** (también a la lista de registros de solo agregado):

```
    INTENTO_COBRO_CC {
        int id PK
        int cliente_id FK
        int cuenta_cobro_id FK "un solo intento abierto por cuenta, contando los de INTENTO_COBRO"
        string medio "QR | POINT"
        int monto_centavos
        string clave_solicitud UK "después es la del pago"
        string idempotency_key UK "UUID"
        string external_reference UK "cuenta-id"
        string mp_order_id
        string estado "ver 7.4"
        datetime vence_en
        string respuesta_json
        string nota
        int receptor_doc_tipo
        string receptor_doc_nro
        int receptor_condicion_iva
        int tope_centavos "RN-09, congelado al abrir"
        boolean a_favor
        boolean imprimir
        int usuario_id FK
        int dispositivo_id FK
        int pago_id FK, UK "NULL hasta registrar o unir el cobro"
        string tardio "NULL | PENDIENTE | ANOTADO | DEVUELTO: pago aprobado que llegó tarde"
        datetime created_at
    }
```

**Unicidad, texto actual:** «`INTENTO_COBRO.idempotency_key` y `external_reference`;»
**Texto propuesto:** «`INTENTO_COBRO.idempotency_key` y `external_reference`; **las mismas dos en `INTENTO_COBRO_CC`, más `clave_solicitud`;**»

## Cambio en 7.4
**Texto actual:**

> La espera de transferencia del cobro de cuenta (`Alt+W`, RF-21) no pasa por este diagrama: un intento de cobro exige una venta y la espera no. Tiene su tabla propia, `espera_transferencia_cc`, con los estados `EsperandoPago` → `Aprobado` o `Cancelado`.

**Texto propuesto:** el mismo, y a continuación:

> El cobro de cuenta por QR o Point sí sigue este diagrama, con los mismos estados y pasos, en su propia tabla (`intento_cobro_cc`), porque no tiene una venta. No es una máquina nueva. Lo que se decide sobre un pago que llegó tarde (`tardio`) no cambia el intento, que queda `Aprobado`.

## Cambio en CU-01 y CU-05
**Texto actual (CU-01, paso 2):** «La caja admite un solo intento QR abierto.»
**Texto propuesto:** «La caja admite un solo intento QR abierto, **sea de una venta o de un cobro de cuenta corriente**.»

**Agregar en CU-01, después del Alternativo D:** «* **Alternativo E (Cobro de cuenta corriente, `Alt+W`):** igual con QR o Point, sobre el cliente y el monto elegidos y sin ticket. Al aprobarse, en una sola transacción se guarda el `PAGO` con su ID externo, el movimiento y su imputación (RN-01), se cierra el intento y se pide la factura si corresponde. No abre el cajón.»

**Agregar al final de CU-05:** «* **Alternativo (cobro de cuenta corriente):** el mismo flujo, en 1 pago y sin recargo.»

## Cambio en HU-07
**Texto actual:** no hay ningún escenario con QR o Point integrados. **Se agregan:**
```gherkin
  @PC-3
  Escenario: Cobrar una deuda con el QR de la caja
    Dado que "Juan Pérez" debe $20.000 de compras sin facturar
    Cuando con "Alt+W" le cobro $8.000 con QR y Mercado Pago aprueba el pago
    Entonces el cobro se registra solo, sin PIN, y debe $12.000
    Y sale una sola Factura C por $8.000 con el CUIT de la cuenta

  @PC-3
  Escenario: Cancelar cuando el cliente ya pagó
    Dado que espero un pago con QR de $8.000 de "Juan Pérez"
    Cuando cancelo y Mercado Pago informa que ya estaba pagado
    Entonces el cobro se registra y no se puede cobrar otra vez

  @PC-3
  Escenario: Un pago que llega tarde y nadie anotó
    Dado que pasé a modo Manual un cobro de cuenta sin respuesta y no lo anoté
    Cuando Mercado Pago informa que se pagó
    Entonces la deuda no cambia, no sale factura y queda un aviso
    Y al elegir "Anotarlo en su cuenta" se registra una sola vez
```

## Casos de prueba nuevos (los números CP se asignan al aplicarla)
**Texto actual:** el más cercano es CP-47 (cobro digital de cuenta corriente), que no cambia. **Se agregan** (y se suman a la fila OBJ-07 de 8.2):

> | **CP-NN** | Cobro de cuenta con QR o Point integrado | Cliente con $20.000 sin facturar; adaptador falso | Aprobado por $8.000: un `PAGO` con ID externo y `aprobado_manual = false`, deuda $12.000 y una Factura C. Repetir el pedido, recibir la respuesta dos veces o reiniciar a mitad de camino da el mismo resultado. Vencido o cancelado: la deuda no cambia y el intento siguiente lleva clave y referencia nuevas. Con una venta esperando en esa cuenta, no se abre. | Positivo / Borde |

> | **CP-NN** | Pago tardío de un cobro de cuenta | Intento sin respuesta, pasado a modo Manual | Anotado a mano igual: se une, con un solo `PAGO` y una sola factura. Sin anotar: aviso persistente, sin cambios en la deuda ni factura. En los dos casos no aparece en Cobros recibidos. | Borde |

## Cambio en pantallas
**Texto actual:** «Alta, límite, plazo de pago, movimientos, cobro, lista de deudores con antigüedad y saldo vencido»

**Texto propuesto:** «Alta, límite, plazo de pago, movimientos, cobro **(con espera de transferencia, QR y Point)**, lista de deudores con antigüedad y saldo vencido»

(La 0122 cambia el mismo renglón: se suman los dos agregados.)

### Qué se ve y dónde
Ninguna lámina lo dibuja. El dibujo se hace después de la aprobación, a partir de la espera de la venta, para que la cajera no aprenda otra pantalla.

- **Cobro de cuenta, medio QR.** Si la cuenta tiene el QR conectado, el botón de abajo dice «Cobrar con QR», más un botón chico «Ya pagó: cargar a mano». Si no, todo como hoy.
- **Cobro de cuenta, medio Tarjeta.** Las opciones «Con el Point» y «A mano», como en la venta. Con el Point no se piden cuotas, lote ni cupón; dice «En 1 pago, sin recargo».
- **La espera**, en la misma ventana: el nombre del cliente, el monto en grande, «Que escanee el QR de la caja» o «Pasá la tarjeta por el Point», cuánto falta para que venza, «Revisar ahora» y «Cancelar el cobro». Si Mercado Pago no contesta, aparece «Ya pagó: cargar a mano».
- **Vencido o rechazado:** «No se cobró nada. Juan Pérez sigue debiendo $20.000», con «Cobrar de nuevo» y «Elegir otro medio».
- **Al aprobarse:** el sonido de siempre y la ventana «Juan Pérez pagó $8.000 / Ahora debe $12.000», que ya existe.
- **Pago tardío:** un aviso fijo en la caja, con los dos botones de la tabla de arriba.
- **Auditoría:** los nombres de las acciones nuevas.

## Impacto
- **Requisitos / CP:** los del encabezado. RN-01, RN-04, RN-09, RN-22 y RN-23 no cambian de texto: el cobro registrado es igual a uno digital de hoy. CP-29 y CP-47 dan lo mismo.
- **Tareas del plan:** dos, cada una con backend, dibujo aprobado y pantalla. Primero QR con todas las defensas; después Point, que las reutiliza.
- **Migración:** una, solo con agregados: la tabla con sus protecciones (no se borra, los datos no cambian, solo los pasos de 7.4) y el control de un solo intento abierto por cuenta **entre las dos tablas**. No se tocan `intento_cobro` ni `pago`.
- **Código que ya sirve:** `cobrarEnTx` (`contabilidad/servicio/clientes.go`) ya registra un cobro informado por Mercado Pago sin volver a validar la deuda; hoy lo usa solo la transferencia. Los puertos de órdenes y de Point piden solo los datos del intento, no la venta.
- **Código nuevo, contabilidad y pagos:** abrir, consultar, cancelar, pasar a mano y resolver el tardío, por API para la fase Android. La consulta va por el mismo control por cuenta de los otros cobros (cada 2 s, espera ante 429, un pedido por vez). Hay que separar los candados: hoy se guardan por número de intento y las dos tablas pueden repetir números.
- **Lugares que hoy miran solo `intento_cobro` y hay que ampliar:**
  - `PagoDeIntentoCaja`: es lo que evita que el pago entre también en Cobros recibidos y se facture dos veces. **Es el cambio más importante.**
  - `PagoExternoUsado` y el control de la factura de cobros recibidos (`fiscal/servicio/facturacion_cobro.go`).
  - `CuentaTieneIntentoAbierto`: impide cambiar o desconectar la cuenta con un cobro abierto.
  - `ContarBloqueosCierre`: Cierre Z.
  - Restaurar una copia y cambiar el entorno de ARCA, que se frenan o avisan con cobros sin terminar.
- **Pantallas:** `ModalCobroCC.svelte`, una espera basada en `EsperaQR.svelte` y `EsperaPoint.svelte`, el aviso en la caja y `auditoriaVista.ts`.
- **Pruebas:** las de la venta, repetidas para la deuda: pedido doble, respuesta perdida, reinicio en cada paso, vencimiento, cancelar con el pago hecho, monto distinto, 429, token rechazado, deuda que bajó durante la espera, tope con y sin documento, Cierre Z y restauración con un cobro abierto; las dos filas del pago tardío; que no entre en Cobros recibidos; migración; Vitest y una e2e por medio. Siempre con Mercado Pago y ARCA falsos.
- **[Persona], antes de usarlo:** un cobro real chico con QR y otro con el Point. El Point, recién después de resolver la 0127.
- **No cambia:** el cobro en efectivo, la espera de transferencia, el modo Manual ni los cobros ya hechos.

## Riesgos
- **Cobrar dos veces.** Si se carga a mano mientras el QR sigue vivo, el cliente podría pagar por los dos lados. Por eso no se puede anotar otro cobro con uno abierto, y para pasar a mano Mercado Pago tiene que estar sin responder o la terminal, trabada. Si igual pasa, el aviso lo muestra.
- **Facturar dos veces.** El mismo pago llega por dos caminos, el cobro y Cobros recibidos, y a veces con números distintos. La defensa es reconocerlo por su referencia (`cuenta-…`), no solo por su número.
- **Dos caminos parecidos.** La venta y la deuda tendrían cada una su espera. Un arreglo futuro en una hay que llevarlo a la otra; conviene compartir la lectura de respuestas de Mercado Pago y las pruebas.
- **Trabar la caja.** Un cobro de deuda sin resolver ocupa la cuenta de Mercado Pago y no deja cobrar una venta con QR en ella. Es la misma limitación que ya existe entre ventas; se sale cancelando, y otra cuenta sigue libre.
- **Cuotas en la terminal.** Aunque la caja diga «1 pago», en el Point se podría marcar otra cantidad. Es el mismo problema de la 0127 y se resuelve ahí.
- **Copia de seguridad vieja.** Al restaurar puede repetirse una referencia. Se espera que Mercado Pago la rechace y no cobre, igual que en la venta; no está probado con la API real.

## Alternativas
- **Dejarlo como está.** Funciona y no cuesta nada. Es razonable si casi nadie paga deudas con QR o tarjeta.
- **Solo QR, sin Point.** Resuelve parte con menos trabajo y sin depender de la 0127. Es el primer paso de la recomendación.
- **Usar la tabla de la venta, haciendo opcional la venta.** Evita una tabla, pero obliga a rehacer la más delicada del cobro y a revisar todo lo que supone que hay una venta. Más riesgo para lo que hoy anda.
- **Crear una venta «Pago de deuda» y cobrarla.** Es lo más rápido, pero infla las ventas, la ganancia y los informes. Descartada.
- **Buscar el pago con QR por monto, como la transferencia.** No manda el monto al celular del cliente y puede confundir dos pagos iguales. Descartada.
- **Anotar solo un pago tardío.** Un toque menos, pero si la cajera ya lo cobró en efectivo quedaría plata a favor sin que nadie se entere.

## Recomendación
Aprobarla, en dos pasos: **primero QR** y, con eso probado en el local, **después Point**, cuando esté resuelta la 0127. No conviene frenar la instalación por esto: hoy se puede cobrar a mano. Si al hacerla no se pueden copiar todas las defensas, es mejor dejar el modo Manual.

## Preguntas para el Dueño
1. ¿Hacemos QR y después Point, o solo QR? Recomendado: los dos, en ese orden.
2. Con el Point, ¿las deudas se cobran solo en 1 pago y sin recargo? Recomendado: sí; en cuotas queda «A mano», también sin recargo, como hoy.
3. Si un pago aparece tarde y nadie lo anotó, ¿el sistema avisa y alguien decide, o lo anota solo en la cuenta? Recomendado: avisar.

## Queda afuera
- Pagar una deuda con varios medios en un mismo cobro.
- Cuotas y recargo al cobrar una deuda con el Point.
- Devolver desde el sistema un pago de deuda: se hace en Mercado Pago. Anular el cobro en la cuenta es la propuesta 0122.
- Mostrar el cobro de una deuda en la pantalla del cliente (`/visor-cliente`).
- Seguir vendiendo mientras se espera el pago de una deuda.

## Respuesta del Dueño (2026-12-25)

Se aprobaron las tres opciones recomendadas: QR y después Point; Point en 1 pago y sin recargo; un pago tardío avisa y alguien decide (2026-12-25).

**Point en pausa (decisión del Dueño, 2026-12-25).** El QR ya está hecho (T-NUE-124). La parte del Point no se programa hasta que el Dueño tenga la terminal: sin ella no se puede probar. Mientras tanto, una deuda pagada con tarjeta se anota a mano, como siempre.
