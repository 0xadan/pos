# 0042 — Receptor en el cobro de cuenta corriente (`Alt+W`)

- Estado: aceptada (2026-12-11) por el Dueño delegado (plan aprobado en la 3.ª consulta, con dos vueltas de cambios en la parada 1). Reemplaza el punto 21 de ADR 0041; el resto de 0041 sigue vigente.
- Tarea: T-PC3-12
- Requisitos: RN-09, RN-11, RN-01, RN-21, RN-15, HU-08, CP-08, CP-47. Se apoya en ADR 0040 (un comprobante por pago digital, FIFO) y en ADR 0041 (receptor, tope congelado, validación, caché IVA), sin cambiarlos.

## Contexto
ADR 0041, punto 21, dejó `Alt+W` (cobro de cuenta corriente) fuera de T-PC3-05: facturaba siempre como 99/"0"/5, así que un cobro de deuda de $10.000.000 o más saldría sin identificar al cliente. Quedó anotado para decisión del Dueño, que pidió resolverlo en T-PC3-12 (2026-12-11).

El cobro de cuenta no tiene ticket: no hay rubros que validar, solo el tope y el receptor. Además, la caja no sabe cuánto va a facturarse antes de cobrar, porque el monto que cuenta es lo **facturable imputado** (ADR 0040, FIFO sobre cargos no facturados), no el abono entero.

## Decisión

1. **Monto que se compara.** El facturable del cobro: lo que `imputar` aplica a cargos no facturados (`facturable = 1`), contando primero los remanentes de abonos anteriores y después el abono nuevo. `facturableDe` simula esa misma secuencia sobre una copia en memoria; un test de paridad lo compara con `imputar`. La comparación es `>=` con el tope; tope 0 = nunca pide.
2. **Dónde se guarda el receptor.** Columnas `receptor_doc_tipo`, `receptor_doc_nro` y `receptor_condicion_iva` en **`movimiento_cc`** (la fila del abono, migración `0022`), no en `pago` ni en el payload del evento. Son NULL en las filas anteriores. Los triggers de 0022 aplican la misma forma que 0021 (96 de 7–8 dígitos, 80/86 de 11 con dígito verificador, condición de la caché o el respaldo) y solo permiten un receptor en movimientos de tipo `PAGO`. `movimiento_cc_inmutable` se recrea con las columnas nuevas (la 0007 no se toca). El worker lee el receptor por `pago.movimiento_cc_id`.
3. **Tope en el evento.** El POST lee el tope vigente dentro de su transacción y lo publica en `CobroCCFacturacionPedida` como `tope_centavos` (puntero `*int64`, `omitempty`):
   - **0 = apagado**: se envía igual (el puntero a 0 no se omite).
   - **ausente = evento anterior a T-PC3-12**: se factura 99/"0"/5 como hoy, sin verificar nada y sin Warn.
   - Sin cableado de las dependencias en el camino digital, el POST falla (error interno) y no publica un evento con tope 0 por omisión.
   El evento no lleva documento ni receptor (sin PII en el outbox).
4. **Orden de decisión en el POST** (misma transacción, antes de cualquier INSERT):
   1. Si no es digital o el facturable es 0, el receptor enviado se ignora: no se valida ni se guarda (efectivo y fiado nunca lo piden ni lo guardan, tope 0 incluido).
   2. Si el facturable está bajo el tope (tope > 0), el receptor enviado se ignora sin validarlo.
   3. Si el facturable alcanza el tope y no hay receptor, responde `falta_receptor` (400) y no escribe nada.
   4. Si exige receptor, o tope 0 con receptor enviado, se valida la forma y se guarda en el INSERT del movimiento. Después de `imputar` se comprueba que el facturable coincida con el de `facturableDe`; si no coincide, error interno y rollback.
5. **Errores de validación.** Un error de dominio (`*dominio.Error`: `datos_invalidos`, `falta_receptor`) responde su código con 400. Cualquier otro error (base, caché de condición IVA, inesperado) responde 500 con un mensaje genérico, sin `err.Error()` ni eco del documento.
6. **Endpoint de aptitud (solo lectura).** `GET /api/clientes/{id}/aptitud-cobro-cc?medio=&monto=` ejecuta `facturableDe` en seco y devuelve `exige_receptor`, `facturable_centavos` y `tope_centavos`. No escribe nada, no consulta ARCA y no abre transacción de escritura. La caja lo consulta al elegir medio digital y monto, antes de cobrar, y muestra el bloque de receptor solo si es obligatorio (o si el tope es 0, como opcional). Si la consulta falla (sin internet), la caja cobra igual; si el backend responde `falta_receptor`, abre el bloque obligatorio y reenvía. El backend siempre manda.
7. **Fiscal (`planCC`).** `DecidirCC` recibe el receptor del movimiento y el tope del evento:
   - con receptor, lo usa;
   - sin receptor y con el tope alcanzado (tope > 0 y facturable >= tope), **no crea el comprobante**; no es error ni reintento: el evento se da por procesado. Se escribe un único `Warn` con `pago_id` y sin documento. Una segunda entrega tampoco crea nada;
   - sin receptor y sin tope (evento anterior) o bajo el tope: 99/"0"/CondicionIVA como hoy.
   El aviso visible del comprobante omitido y su estado en «A revisar» llegan con **T-PC3-08**. Hasta entonces, el único rastro es el log.
8. **Auditoría.** Sin acción nueva. `COBRO_DIGITAL_MANUAL` sigue igual y su detalle no cambia (sin documento, sin receptor). Tampoco hay PIN nuevo.
9. **Precarga y edición en la caja.** El documento se precarga desde `cliente.doc_nro` solo si valida como DNI, CUIT o CUIL; si no valida, el campo queda vacío y no frena (ADR 0041 #17). El tipo de documento queda visible y editable. Condición IVA 5 por defecto. Los campos son `data-texto-libre` y el lector se ignora ahí (RN-15); no hay teclas nuevas.

## Opciones consideradas
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Receptor en `movimiento_cc` y tope en el evento (elegida) | Mismo patrón que la venta (ADR 0041 #9, #13); el worker verifica con el tope que validó la caja; sin PII en el outbox | Una migración con triggers nuevos; el módulo fiscal lee la fila del movimiento |
| B. Receptor en el payload del evento | Sin migración | Documento en el outbox y en logs de reintentos: no permitido (ADR 0041, Consecuencias) |
| C. Tabla nueva de receptores por cobro | Separación total | Un módulo más y otro join para una sola fila por cobro |
| D. Pedir el receptor siempre en `Alt+W` | Sin cálculo previo | Molesta en cobros chicos y viola RN-09 (pide solo desde el tope) |

## Consecuencias
- El cobro de cuenta sobre el tope no sale sin identificar: la caja pide el documento antes de cobrar y el POST lo rechaza sin dejar rastro (sin movimiento, pago, imputación, evento ni auditoría).
- Los cobros anteriores a T-PC3-12 quedan con receptor NULL y se facturan 99/"0"/5, como antes (compatibilidad por `omitempty` y NULL).
- `facturableDe` e `imputar` tienen que dar el mismo número. Si alguien cambia uno sin el otro, falla el test de paridad o el chequeo final del POST.
- El receptor equivocado que llegue a un comprobante ya emitido se corrige con nota de crédito (T-PC3-07), no editando el comprobante.
- Un comprobante que quede sin crear por falta de receptor no tiene alerta visible hasta T-PC3-08 (riesgo aceptado; el caso no se da en el flujo normal porque el POST lo impide).
- Confirmar la regla de condiciones 1, 4 y 6 (exigen CUIT) sigue en T-PC3-10 (ADR 0041 #12).
- Cambios en `CLAUDE.md`: sí, la regla «Receptor, rubros y tope» y la línea de «Facturación por pago» citan este ADR. Hubo que regenerar los adaptadores con `python3 scripts/agentes/generar.py`.
- Propuesta 0031 al Dueño: escenario `@PC-3` para el cobro de cuenta con receptor. El maestro no se edita por cuenta propia.

## Cómo se revierte
- Migración `0022`: solo hacia adelante. Para deshacerla en una instalación ya actualizada, se restaura el backup previo (RF-74).
- Para quitar el pedido sin tocar el esquema: quitar el bloque de receptor del modal y el uso del endpoint de aptitud, y dejar `CobroCCFacturacionPedida` sin `tope_centavos` (eventos nuevos = evento viejo, 99/"0"/5). Esto deja de identificar al cliente desde el tope, así que requiere decisión del Dueño y un ADR nuevo.
