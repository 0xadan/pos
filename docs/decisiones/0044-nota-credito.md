# 0044 — Nota de Crédito por devolución

- Estado: aceptada (2026-12-12) por el Dueño delegado (plan aprobado en la 3.ª consulta, con dos vueltas de cambios; elecciones 1–18 en `docs/tareas/T-PC3-07/ESTADO.md` y `04-revision.md`). Cierra el desvío 2 y el punto 11 de ADR 0040 (devolución de venta facturada sin NC). Precisa el punto 7 de ADR 0040 (ajuste de fiado).
- Tarea: T-PC3-07
- Requisitos: RF-38 (NC en 1 clic, total o parcial), RF-33 y RN-22 (devolución existente), CU-02 (alternativo NC), 7.4 (comprobante y venta), RN-01 y RN-04 (una factura por pago digital), RN-10 y RN-11 (serie y `CondicionIVAReceptorId`), RN-16 (CUIT del comprobante original), RN-19 (alerta de `PendienteCAE`), RN-21 (PIN y auditoría), RF-86 (efecto del ajuste de fiado), CP-11. Se apoya en ADR 0005 (escritura única de SQLite), ADR 0038 (cliente WSFEv1), ADR 0039 (cola por CUIT + PV), ADR 0040 (facturación por pago), ADR 0041 y 0042 (receptor) y ADR 0043 (factura impresa).

## Contexto
Hasta T-PC3-06 una devolución de venta facturada no mira comprobantes: la factura queda sin NC (ADR 0040, desvío 2). El maestro pide la NC en 1 clic (RF-38) y que una devolución de venta facturada genere las NC (CU-02, 7.4).

La devolución es offline-first y la NC depende de ARCA, así que la NC no se emite dentro de la transacción de la devolución. Pero el saldo sí se reserva ahí: dos devoluciones seguidas (o concurrentes) no pueden superar el monto de la factura. Hay que decidir el disparo, la reserva, el reparto entre facturas, los bloqueos, la impresión y los datos de la auditoría.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. `RegistrarDevolucion` emite la NC (evento en el outbox, saldo reservado en la transacción) y un botón en `Alt+T` invoca esa misma devolución | 1 clic; offline-first; la reserva es atómica; reusa el emisor de ADR 0039 | La devolución se confirma aunque la NC falle; hay que mostrar las NC pendientes |
| B. NC suelta desde un botón aparte, sin devolución | Más simple | Papel y plata quedan desalineados; contradice 7.4 |
| C. Evento `DevolucionNCPedida` que crea la NC fuera de la transacción | No mezcla la devolución con la emisión | No puede reservar saldo: dos devoluciones pueden superar el monto (alternativa descartada, decisión 2) |
| D. Bloquear toda devolución de venta facturada | Sin riesgo fiscal | Impide devolver mercadería; contradice RF-38 |

## Decisión
**Opción A**, con estas reglas:

1. **Disparo.** `RegistrarDevolucion` publica `ComprobanteEmisionPedida {"comprobante_id": <NC>}` en el outbox, en la misma transacción que la devolución. Después del commit, pos llama a `Despertar`. No hay NC suelta: sin devolución no hay NC. No hay evento nuevo y ARCA nunca corre dentro de la transacción.

2. **Tabla `devolucion_nc`** (migración `0025_nota_credito.sql`, fuera de 7.2 hasta que se apruebe la propuesta 0032): `devolucion_id`, `comprobante_id` (la factura tipo 11 que se anula), `nota_credito_id` (UNIQUE, la NC tipo 13), `monto_centavos > 0` y `created_at`. Tiene `UNIQUE(devolucion_id, comprobante_id)` y es de solo agregado: los triggers `devolucion_nc_sin_update` y `devolucion_nc_sin_delete` la protegen. La migración `0026` reemplaza el alta para que una fila nueva no pise otra por id ni por ninguna de las dos UNIQUE (la defensa de D1 de la revisión; `INSERT OR REPLACE` no tiene que borrar en silencio).

3. **Reserva por inserción.** La NC nace `PendienteCAE` en la transacción de la devolución, y esa fila es la reserva. El saldo reservable de una factura es `monto − Σ NC en PendienteCAE o FacturadaCAE`. El trigger `comprobante_fiscal_nc_alta` (0025, ampliado en 0026) aborta si:
   - la NC no tiene asociado, o trae `pago_id`;
   - el asociado no es tipo 11 en `FacturadaCAE` o `ConNCParcial`;
   - CUIT, punto de venta, venta o receptor (documento y condición IVA) no coinciden con los del asociado;
   - la NC supera el saldo reservable.

   `ReservarNCEnTx` vuelve a leer y a validar dentro de la transacción. La escritura única de SQLite (ADR 0005) serializa las devoluciones concurrentes, y el trigger es la red de seguridad. Un tipo 11 con `cbte_asociado_id` también aborta.

4. **Reintento y datos congelados.** `comprobante_fiscal_nc_reintento` aplica el mismo tope al paso `RechazadaARCA → PendienteCAE` de una NC (lo usa T-PC3-08). `comprobante_fiscal_nc_inmutable` (0026) impide cambiar `monto_centavos` o `cbte_asociado_id` de una NC después del alta.

5. **La factura cambia de estado solo con el CAE de la NC.** `comprobante_fiscal_nc_asociado` (0025) exige `ConNCParcial` si `0 < Σ NC con CAE < monto` y `AnuladaConNC` si `Σ = monto`. En `Emisor.facturar`, en la misma transacción que el CAE de la NC: primero `MarcarFacturada(NC)` y después `AplicarNC(asociado)` con `EstadoTrasNC`. Es idempotente, porque quedarse en el mismo estado no es una transición. La migración 0019 no cambia.

6. **Se reusa el emisor de ADR 0039.** La NC va por `ComprobanteEmisionPedida` y el `ManejadorEmision` actual: serie propia CUIT + PV + tipo 13 (un número en vuelo por serie), número y fecha guardados antes de `FECAESolicitar`, `FECompConsultar` antes de reintentar e incidentes que bloquean solo la serie 13. `Emitir` sobre una NC resuelta no hace nada. La fecha de emisión es la de hora de Buenos Aires.

7. **Datos y `CbtesAsoc`.** CUIT, punto de venta, `venta_id`, `doc_tipo`, `doc_nro` y `condicion_iva_receptor` se copian del asociado. `CbtesAsoc` es obligatorio en la NC, con un solo asociado: `Tipo 11`, `PtoVta`, `Nro`, `Cuit` y `CbteFch` en `aaaammdd`. En `FECAESolicitar` va después de `CondicionIVAReceptorId`. Ese orden se fija en la prueba de XML; hay que verificarlo contra el WSDL de homologación en T-PC3-10. `FECompConsultar` lee el asociado y `MismoContenido` lo compara solo cuando ARCA lo devuelve (un asociado que no viene no produce `CONFLICTO_CAE`).

8. **Reparto por pago** (decisión 3, E3, E4 y V2):
   - **Total.** Si la devolución deja la venta sin remanente, o si viene `total: true`, sale una NC por cada factura de la venta con saldo. Las facturas `AnuladaConNC` o sin saldo se saltean. Con `total` explícito se ignoran `comprobante_id` y `sin_nota_credito`.
   - **Parcial, pago digital.** La candidata es la factura tipo 11 de ese pago. Si la venta tiene un único pago aprobado de ese medio, va a esa factura. Si no hay candidatas, no hay NC. Con más de un pago del medio hace falta `comprobante_id` (entre las candidatas; si no, 400 `comprobante_no_corresponde`) o `sin_nota_credito: true`; si falta, 400 `elegir_comprobante`. Si vienen los dos, 400 `datos_invalidos`.
   - **Parcial, efectivo y fiado.** Van contra la `C` de la venta. Sin `C`, no hay NC (decisión 4).
   - **`sin_nota_credito`** se acepta solo si los pagos aprobados del medio son más que sus facturas candidatas; si no, 400 `nota_credito_obligatoria`. Además, el tramo no puede superar lo no facturado del medio (`tramo ≤ disponible − Σ saldo reservable de las candidatas`); si supera, 409 `corresponde_nota_credito`.
   - Los tramos que caen en la misma factura se suman. Si la suma supera el saldo reservable, 409 `nc_supera_saldo`.
   - Los pagos digitales con `PAGO` negativo no tienen reembolso por Mercado Pago (decisión 4; va a `docs/ideas.md`). El monto de la NC es el del tramo, porque WSFEv1 va sin detalle (ADR 0038).

9. **Bloqueos** (decisiones 5, 6 y 16; E1 y V3). Se chequean en la lectura previa al PIN y se recalculan dentro de `Reservar`. Los 409 traen un mensaje que dice qué hacer:
   - `comprobante_pendiente`: una factura o NC de la venta en `PendienteCAE`.
   - `comprobante_rechazado`: una factura o NC en `RechazadaARCA`. Va más allá del maestro (decisión 5) y se levanta con T-PC3-08.
   - `nc_pendiente`: una NC de la venta espera su CAE. Una devolución de la misma venta espera (decisión 6).
   - `facturacion_en_curso`: hay un `VentaConfirmada` o `VentaFacturacionPedida` con `politica` no vacía, sin `PROCESADO`, que crearía un comprobante. Se calcula con el mismo `planVenta`. Un evento que no crearía nada (por ejemplo, efectivo sin `C`) no bloquea. Un `VentaConfirmada` sin `politica` no bloquea nunca.
   - `falta_punto_venta`: al CUIT de la factura le falta el punto de venta, y el evento se reprograma con `SeguirEn`. Se mantiene el bloqueo (decisión 18).
   - `facturacion_con_error`: el evento está `PENDIENTE` con `ultimo_error`, o el cálculo falla antes del primer intento (CUIT sin alta). Nunca es 500 (V3).
   - **Evento en `ERROR` no bloquea** (decisión 16). `VentaConfirmada` llega a `ERROR` tras 10 intentos; `VentaFacturacionPedida` no llega (`SinTope`). La devolución sale sin NC, la respuesta trae `aviso` y `DEVOLUCION_REGISTRADA` lleva `facturacion_con_error: true`. No hay pantalla para reintentar el evento: queda como riesgo aceptado.

10. **Impresión** (decisión 10). La NC no se imprime sola. Se imprime o se entrega desde `Alt+T`, sin cajón, con el layout de Factura C de 11.1: título «NOTA DE CRÉDITO C», código 013 y la línea «Asoc. Factura C Nº PV-número» del comprobante asociado. Hay un golden nuevo (`testdata/escpos/nota-credito-c-{42,48}`). `FacturasDeVenta` ignora las NC, así que el ticket y `P` no cambian. La propuesta 0032 propone sumar la NC a 11.1 (no bloquea).

11. **PIN y auditoría** (decisión 7). El PIN de la devolución cubre la NC. No se crea `NC_EMITIDA` ni hay otro PIN. El detalle de `DEVOLUCION_REGISTRADA` suma `notas_credito: [{comprobante_id, nota_credito_id, monto_centavos}]`, los tramos con `sin_nota_credito` y `facturacion_con_error` cuando corresponde. No lleva el documento del cliente.

12. **Acumulado** (decisión 12). Por comprobante se muestran monto, NC con CAE y saldo (`saldo_centavos` = monto − Σ NC con CAE). Solo las NC con CAE descuentan. No hay tope anual ni proyección: eso es T-PC3-09.

13. **Rechazo** (decisión 13). Una NC rechazada queda `RechazadaARCA`. La devolución no se revierte, la reserva se libera (sale de la suma) y no hay reintento automático. La corrección es de T-PC3-08.

14. **Fiado: el ajuste va a su propia venta** (V1; precisa ADR 0040 punto 7). Toda devolución de fiado, con o sin `C`, imputa en la misma transacción el `AJUSTE` negativo al `CARGO` de su propia venta, por `min(tramo, monto del cargo − lo ya imputado)`, con `imputacion_cc.facturable = 0`. Si ese mínimo es 0 (cargo pagado entero), no se inserta imputación, porque el `CHECK (monto_centavos > 0)` de 0020 la rechazaría; el ajuste sigue por FIFO como hasta ahora. Si queda resto, se imputa por FIFO como crédito. Así se corrige también la variante sin `C`, en la que el cobro de cuenta facturaba un cargo ya devuelto. El cambio vive en `contabilidad/servicio/clientes.go`, con `CargoDeVenta` en el adaptador de imputaciones.

15. **Fuera de esta decisión.** NC del cobro de cuenta `Alt+W` (T-PC3-11), NC suelta, reembolso por Mercado Pago (`docs/ideas.md`), tope anual y acumulado por CUIT (T-PC3-09). No hay estados nuevos en 7.4 ni dependencias nuevas.

## Consecuencias
- **Estados (7.4):** sin cambios. La NC sigue `PendienteCAE → FacturadaCAE | RechazadaARCA`. La factura usa `FacturadaCAE → ConNCParcial → AnuladaConNC` (o directo a `AnuladaConNC`). La venta no cambia sus transiciones; sí cambia el bloqueo de devolución de su invariante.
- **Migraciones:** `0025` crea la tabla y los triggers; `0026` agrega los ajustes de la revisión (D1, D2, D3 y F2). Solo hacia adelante (RF-74). La 0019 no se toca.
- **Pruebas ya existentes que cambiaron:** `migrations/comprobante_fiscal_test.go`, `imputacion_cc_test.go`, `esquema_test.go` y `entrega_comprobante_test.go`, porque ahora las NC cuelgan de una factura con CAE (ver `03-implementacion.md`).
- **Cambios en `CLAUDE.md`:** sí. Una viñeta en «Reglas que no se rompen» y una referencia en «Facturación por pago». Se regenera con `python3 scripts/agentes/generar.py`.
- **Dependencias nuevas:** ninguna.
- **Pendiente de verificar en T-PC3-10 (homologación):** el orden de `CbtesAsoc` contra el WSDL, y los supuestos de `FECompConsultar` con asociado.

### Riesgos aceptados
- Una NC rechazada deja la devolución hecha con el saldo liberado. Bloquea otras devoluciones de esa venta hasta T-PC3-08.
- Un evento de facturación en `ERROR` deja la devolución sin NC, incluso para las facturas con CAE de otros pagos de la misma venta. Hay aviso y rastro en la auditoría.
- Una factura `PendienteCAE` frena también la parte en efectivo de una venta mixta (decisión 5).
- Sin punto de venta o sin certificado, no se devuelven ventas con pago digital (decisión 18). T-PC3-10 debe avisarlo.
- Un fiado facturado por `Alt+W` que se devuelve queda sin NC (decisión 11), y un pago vinculado a un cobro recibido facturado también (T-PC3-11).
- El ajuste de fiado (V1) cambia la antigüedad de RF-86 en PC-4 (ver propuesta 0032).
- `Planificar` corre antes del PIN, con la misma exposición que `ValidarDevolucion` (S1; anotado, sin cambio).

## Cómo se revierte
- Código: `RegistrarDevolucion` deja de emitir NC (con `notas == nil` no hay NC). Las NC ya emitidas quedan como comprobantes con CAE.
- V1: se quita la imputación del `AJUSTE` a su propio cargo; vuelve el FIFO del ADR 0040.
- Migraciones: no se revierten (RF-74; la vuelta atrás es restaurar el backup previo).
