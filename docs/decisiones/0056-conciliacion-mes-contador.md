# 0056 — Conciliación del mes y paquete para el contador

- Estado: aceptada (2026-12-15; decisión conservadora del carril, sin ampliar el maestro). Backend en T-PC5-08; pantalla pendiente (`docs/tareas/FRONTEND-PENDIENTE.md`).
- Tarea: T-PC5-08
- Requisitos: RF-48, RF-89, RN-01, RN-02, RN-04, RN-19, RN-23; CP-68, CP-69; escenario `@PC-5` de HU-12.

## Contexto
RF-89 pide cruzar los cobros digitales con los comprobantes de un mes usando solo datos locales, y RF-48 exportar los comprobantes por CUIT. El maestro deja sin definir el formato exacto del archivo («CSV/Excel»), el contenido del resumen y algunos bordes (cobro con factura anulada, pago sin comprobante recién cobrado).

## Decisión
1. **Solo lectura, sin red.** `fiscal/servicio.Conciliador` lee con `EnLectura` y no recibe ningún cliente de MP ni de ARCA. Nunca factura, marca ni anula: cada inconsistencia trae `acciones` sugeridas (`facturar`, `marcar_no_es_venta`, `revisar`) y la `pantalla` que ya existe para resolverla.
2. **El mes es de Argentina (UTC−3 fijo).** Un pago o cobro es del mes de su fecha (`[mes-01 03:00Z, mes+1-01 03:00Z)`); un comprobante, del mes de su `fecha_cbte`. Pago de un mes con comprobante con CAE de otro: «facturado en otro mes», no inconsistencia.
3. **Una inconsistencia por pago o cobro**, con prioridad: descartado o sin comprobante → `rechazado` → `pendiente_vencido` (más de 24 h desde su alta, RN-19) → `monto_distinto`. Así CP-68 da exactamente cinco. Las devoluciones suman `devolucion_sin_nc` aparte.
4. **Esperado.** Pago de venta: su monto. Cobro de cuenta corriente: lo imputado con `facturable = 1` (RN-01); si es cero no se espera comprobante. Cobro recibido sin venta: su monto; vinculado a una venta (`pago_id`) se cuenta solo por el pago (RN-23); «No es venta» no cuenta; una factura `AnuladaConNC` se toma como resuelta.
5. **Devolución sin NC.** Devolución del mes con devolución digital, cuya venta tenía un pago digital con comprobante con CAE y sin filas en `devolucion_nc`.
   - *Precisión (CIERRE-PC-5, H15, 2026-12-15):* se juzga **por medio digital devuelto**, no por venta. El pago negativo no apunta a su pago de origen, así que el origen son los pagos aprobados del mismo medio en la venta. El tramo es inconsistente si lo devuelto supera lo cobrado del medio en pagos sin Factura C con CAE (propia o del cobro recibido vinculado) y ninguna fila de `devolucion_nc` de la devolución apunta a la factura de un pago de ese medio. La inconsistencia lleva el CUIT de esas facturas (el menor si el medio se cobró con cuentas de CUIT distintos) y el monto del tramo; una devolución con dos medios puede dar dos.
   - *Precisión (CIERRE-PC-5, H16, 2026-12-15):* una **Nota de Crédito trabada** también es una inconsistencia de su CUIT, con el mismo criterio que una factura: `rechazado` si está `RechazadaARCA` (ADR 0045: se reenvía, no se descarta) y `pendiente_vencido` si sigue `PendienteCAE` más de 24 h desde su alta. Es del mes de su alta (`created_at`), lleva `comprobante_id` de la NC, la devolución (`devolucion_nc`) o el cobro recibido que anula, el monto de la NC y `nota_credito: true` en el JSON; pantalla `contingencia`. Una devolución con su NC trabada no suma además `devolucion_sin_nc`.
6. **Totales por CUIT.** `facturado = Facturas − NC` con CAE del mes (incluye las `C` de efectivo o fiado, que se muestran aparte en `facturado_por_c`); `cobrado_digital = pagos − devoluciones digitales + cobros recibidos`; más el avance del tope de 12 meses de `ResumenTopes` (RN-02, RF-11).
7. **Formato.** Solo CSV (`;`, coma decimal, marca UTF-8, CRLF, `csvseguro.Celda`): Excel lo abre directo y evita una librería nueva. La NC va con importe negativo, así la columna suma el facturado. El paquete es un ZIP con `comprobantes-<CUIT>-<mes>.csv` por CUIT (activo o con movimientos), `resumen-<mes>.csv` e `inconsistencias-<mes>.csv`; fechas de entrada fijas y archivos ordenados: mismos datos, mismos bytes.
8. **Sin período de gracia.** Un pago digital sin comprobante figura de inmediato (la conciliación es de fin de mes); no se esconde nada por reciente.
9. **Permisos.** Las tres rutas son del Dueño (vedadas al Cajero). No requieren PIN: no cambian nada.

## Consecuencias
Sin migración. La hora de la última consulta de cada cuenta con `ver_cobros` sale de `cobro_recibido_consulta` (RF-80). Un Excel nativo (`.xlsx`) queda como idea si el contador lo pide.
