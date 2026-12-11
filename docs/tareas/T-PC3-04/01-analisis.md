# Análisis — T-PC3-04 Política de facturación por pago

## Tarea (del plan)
> Strategy de RN-01, un `COMPROBANTE_FISCAL` por pago digital (RN-04), tecla `C`, CUIT de la cuenta que cobró (RN-16), cobros digitales de cuenta corriente con imputación FIFO (RF-10). *Acepta:* CP-07, CP-35, CP-47 y los escenarios de pago mixto de HU-08.

Marcas: ninguna (T-PC2-08 "cerrada salvo [Persona]"; no la usa). Riesgo alto (fiscal, cobros).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-10 | Factura C por cada pago digital, por su monto y con el CUIT de la cuenta; ticket no fiscal en el resto; `C` factura también efectivo/fiado | Solo la política y la creación de `COMPROBANTE_FISCAL`. La emisión ya existe (T-PC3-03) |
| RN-01 | Strategy configurable: cada pago Transferencia/QR/Tarjeta factura su monto; Efectivo/Fiado no, salvo `C` (comprobante aparte, CUIT sugerido); cobro digital de CC (`Alt+W`): FIFO y se factura solo lo imputado a cargos no facturados | Total, salvo "cobros recibidos sin venta" (RN-23, T-PC3-11) |
| RN-04 | Un comprobante por pago digital, monto y CUIT del pago; recargo de cuotas dentro del pago y de su factura | Total |
| RN-16 | CUIT = dueño de la cuenta que cobró; en efectivo facturado, el CUIT sugerido (modificable) | Solo usar el CUIT de la cuenta ya elegida. La validación al abrir el cobro es T-PC3-05 |
| CU-02 (1) | Worker lee `VentaConfirmada`, aplica RN-01 a cada pago, crea un `PendienteCAE` por pago en la misma transacción que toma el evento, y encola | Pasos 1-2 |
| 7.4 | Estado inicial `PendienteCAE`; el estado fiscal vive en el comprobante | Solo el alta |
| `C` (sec. 5) | "Alternar Ticket ↔ Factura (desde PC-3)" | Total: hoy figura deshabilitada "Desde PC-3" |

### Escenarios de la etapa en curso
- `@PC-3` HU-08 "Pago mixto, se factura solo la parte digital" (CP-07): $7.000 efectivo + $13.000 transferencia → una Factura C por $13.000.
- `@PC-3` HU-08 "Pago mixto con dos medios digitales" (CP-35): QR cuenta A $8.000 + tarjeta CUIT B $12.000 → dos facturas.
- `@PC-3` HU-08 "Cobro QR en la cuenta del CUIT B": Factura C del CUIT B por el total, `CondicionIVAReceptorId` = 5. Es parte de la política (monto y CUIT); el filtro de rubros no.
- No hay escenario Gherkin `@PC-3` de cuenta corriente (solo CP-47 y la tabla 2019): hueco 1.

### Casos de prueba del criterio *Acepta*
- CP-07: cajón abre; una Factura C del CUIT B por $13.000; $7.000 en ticket no fiscal.
- CP-35: dos Facturas C, cada una con su CUIT y monto.
- CP-47: cliente con $8.000 en cargos no facturados, `Alt+W` con QR $5.000 → Factura C por $5.000 con el CUIT de la cuenta; cargos marcados facturados (FIFO).

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`; el redondeo vive en `shared/dinero`.
- Efectos posteriores por outbox, al menos una vez: el manejador de `VentaConfirmada` debe ser idempotente (`UNIQUE` parcial por `pago_id` tipo 11 ya lo respalda). Nunca llamar a ARCA dentro de la transacción de la venta.
- Una factura por pago digital; efectivo y fiado solo con `C`.
- El worker solo verifica; no valida al abrir cobro (T-PC3-05).
- Offline: crear el comprobante `PendienteCAE` no necesita internet.
- Pruebas: homologación o adaptador falso; nunca ARCA producción. Cada requisito cita su ID (`// RF-10`).
- Teclado RN-15: `C` es letra, solo en Escaneo; `config/atajos.json` ya tiene `alternar_factura`; habilitar en ayuda `H` y tests de mapa.
- ADR 0028: `C` también como control gráfico. CHANGELOG y ayuda `H`.
- Auditoría RN-21: `C` y la política no figuran como acción sensible (verificar en hueco 5).

## Fuera de alcance (y quién lo hace)
- Filtro por `CUIT_RUBRO`, aviso al elegir otra cuenta, DNI desde RN-09, condición IVA del receptor → T-PC3-05 (no existe tabla `cuit_rubro` en migraciones).
- Impresión de la factura, QR de ARCA, entrega, "Comprobante en trámite" → T-PC3-06.
- Notas de Crédito → T-PC3-07.
- Rechazos, `Descartado`, reintento manual, destrabar series bloqueadas, alerta de 24 h → T-PC3-08.
- Tope anual, CUIT sugerido por margen → T-PC3-09 (aquí se necesita una fuente de "CUIT sugerido" para `C`: hueco 3).
- Cobros recibidos sin venta, vínculo con la venta y "no facturar dos veces" → T-PC3-11.
- Homologación real y paso a producción → T-PC3-10.

## Dependencias
- Ya existe: `fiscal/servicio` `Emisor`, `ManejadorEmision` (evento `ComprobanteEmisionPedida {comprobante_id}`, registrado en `cmd/server`; ADR 0039), cola por serie, tabla `comprobante_fiscal` (migración 0019: `venta_id`, `pago_id` nullable, `cobro_recibido_id`, `condicion_iva_receptor`, `doc_tipo/nro`, alta siempre `PendienteCAE`, índice único `pago_id` tipo 11 no descartado). `cuit_monotributo` con `punto_venta`; `cuenta_cobro.cuit`.
- Ya existe en `pos`: `VentaConfirmada` (`payloadVentaConfirmada` con `facturar_manual`), publicado en `cobro.go`, `cobro_parcial.go` y `cobro_transferencia.go`; hoy solo lo toma el repartidor (impresión/cajón). `pago` con `medio`, `cuenta_cobro_id`, `monto_centavos`; `movimiento_cc.facturado` con índice de cargos pendientes (solo CARGO, 0→1 una vez).
- Hay que enganchar: un manejador fiscal de `VentaConfirmada` (nombre propio; el repartidor ya está registrado) que cree los comprobantes y publique `ComprobanteEmisionPedida` en la misma transacción (ADR 0039 punto 10 pide re-encolar los `PV_CAMBIADO`).
- Deja preparado para: T-PC3-05..11 (comprobantes con `pago_id`), T-PC5-08 (conciliación compara monto del comprobante contra el pago).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Cobro digital de CC (`Alt+W` con QR/transferencia/tarjeta, CP-47): `intento_cobro.venta_id` es NOT NULL y hoy `Alt+W` solo cobra en efectivo (T-PC1-15). No hay flujo de cobro digital sin venta ni escenario Gherkin | a) migración que permita intento sin venta (con `movimiento_cc_id`) y flujo QR en `Alt+W` ahora; b) solo política FIFO y comprobante para `PAGO` de CC con medio digital ya registrado (manual), y el flujo con QR queda para una tarea aparte | b), y que el Dueño confirme si CP-47 exige el QR real o alcanza con modo Manual (RF-77) | sí |
| 2 | FIFO sobre un cargo pagado en parte (cargo $8.000, pago $5.000, `facturado` es 0/1 por cargo) ¿cómo se marca y qué se factura en el pago siguiente? | a) marcar facturado solo el cargo completado y llevar el saldo imputado aparte (columna/tabla nueva); b) imputar solo a cargos enteros | a) con tabla de imputaciones (de solo agregado) | sí |
| 3 | CUIT sugerido para `C` sobre efectivo/fiado sin T-PC3-09 (margen) ni T-PC3-05 (rubros) | a) CUIT único configurado o el único con certificado y PV; con varios, el operador elige en la caja; b) esperar a T-PC3-09 | a) | sí |
| 4 | `C` marca la venta antes del cobro (`facturar_manual`); ¿se factura todo el efectivo/fiado aparte, y el digital igual con su CUIT? Receptor del comprobante en efectivo: ¿cliente asignado (`doc_nro`) o CF (99)? | a) CF salvo cliente con documento; b) siempre CF | a) | no |
| 5 | La Strategy "configurable por el Dueño": ¿dónde se configura (`config/features.json`, pantalla de Dueño) y qué opciones? Solo el defecto de RN-01 está definido | a) interfaz Strategy con una sola implementación y clave de config sin pantalla; b) pantalla ahora | a) | no |
| 6 | Un pago digital cuya cuenta es Manual sin CUIT, o un CUIT sin certificado/PV: ¿se crea igual `PendienteCAE` (queda esperando, ADR 0039) o no se crea? | a) se crea y espera; b) no se crea y avisa | a) | no |
| 7 | Venta con cliente (documento) y condición IVA: ¿de dónde saca el worker `doc_tipo`, `doc_nro` y `condicion_iva_receptor` antes de T-PC3-05? | a) defaults CF (99/0/5) y datos del cliente si los hay; b) dejar el contrato listo para que T-PC3-05 los complete | a) | no |
| 8 | Devolución/anulación de venta ya facturada antes de T-PC3-07 | a) sin NC; el comprobante sigue; b) bloquear | a) (fuera de alcance; nota para T-PC3-07) | no |

## Riesgos
- Doble comprobante por reentrega del outbox: depender del índice único por `pago_id` y de reintento idempotente (`INSERT` dentro de la transacción del evento).
- Facturar con otro CUIT lo cobrado por una cuenta: el CUIT debe salir de `cuenta_cobro.cuit` del pago, nunca del "sugerido".
- Recargo de tarjeta: monto del comprobante = monto del pago con recargo; confirmar que `pago.monto_centavos` lo incluye.
- Vuelto en efectivo: el monto facturable de `C` en efectivo es neto de vuelto.
- Ventas confirmadas antes de esta tarea (eventos viejos) no deben facturarse en retroactivo.
