# Parada 1 — abogado del diablo (fable), vuelta 1: CAMBIOS
1. Dec. 13: comprobante sobre el tope sin receptor → no se crea y queda solo un Warn (la plata entró sin rastro). Congelar el tope al abrir el cobro, o crear el comprobante en estado visible y bloqueado.
2. Cobro de cuenta corriente `Alt+W` (CobroCCFacturacionPedida) no se valida: validarlo (el cliente tiene `doc_nro`) o declararlo fuera de alcance con su tarea.
3. Dec. 2: "sin filas = todos" → un PUT con lista vacía deja el CUIT sin límite y no hay "ninguno". Marca explícita de "rubros configurados" por CUIT, o rechazar el PUT vacío.
4. Receptor congelado fuera de EnCurso: cubrir (a) `C` sobre venta Confirmada, (b) mixto con primer tramo QR aprobado: el UPDATE del receptor va antes del paso de estado en la misma tx, (c) copiar el receptor al `comprobante_fiscal` al crearlo y reenviar desde ahí.
5. Receptor precargado del cliente inválido no debe frenar efectivo/fiado sin `C`: precargar solo si valida; ignorar receptor si ningún tramo genera comprobante.
6. Caché de condiciones IVA solo en memoria: persistirla; refrescar fuera de la cola por CUIT+PV y con timeout.

# Parada 1 — Dueño delegado (fable), vuelta 1: CAMBIOS
Aprueba: llamada a ARCA en el worker (ADR 0041 + Red en CLAUDE.md), columnas receptor_* y propuesta 0030, PUT de rubros con PIN (RN-21). Pide:
1. "Sin filas = todos los rubros" (dec. 2) va a la propuesta 0030 como aclaración de RF-54 (comportamiento provisorio).
2. `Alt+W` (CobroCCFacturacionPedida): declarar fuera de alcance (o validar tope) explícitamente en el plan y el ADR 0041.
3. Receptor al reabrir el cobro (intento cancelado/vencido, mixto con tramo confirmado): definir pisa/conserva y probarlo en `TestAperturaCobro_*`.
4. Regla "condiciones 1, 4 y 6 exigen CUIT": registrarla en ADR 0041; Id fuera del respaldo sin restricción; 1/4/6 a confirmar en homologación (T-PC3-10).
5. Worker sin receptor sobre el tope: los demás comprobantes del evento se crean igual; el Warn lleva venta_id y pago_id, nunca el documento; sumar el caso a `TestPolitica_SinReceptorSobreTope_NoCrea`.

# 2.ª consulta — Dueño delegado: APROBADO (3 precisiones, ya aplicadas). Abogado del diablo: CAMBIOS
1. El trigger del receptor debe permitir NULL→valor también en `EsperandoPago` (mixto: QR aprobado y tramo posterior sobre el tope); probarlo.
2. `C` sobre venta Confirmada NO existe (`AlternarFactura` solo en EnCurso; `venta_estado_final` congela `facturar_manual`): sacar esa apertura, la excepción del trigger y `_CSobreConfirmada_GuardaReceptor`; la `C` se valida en `CobrarTicket` y en el tramo final de `confirmarIntegrado`.
3. Dec. 11: NULL→valor siempre permitido; `receptor_fijado` solo si ya había un valor distinto.
4. Monto de la `C` = efectivo neto de vuelto + fiado acumulados de toda la venta; validar el acumulado en la tx que confirma; prueba (6M efectivo + 5M fiado).
5. `tope_centavos` en payload: tope 0 ≠ campo ausente (evento viejo): puntero o versión; probar tope 0 con receptor identificado.
6. Declarar y probar: `confirmarIntegrado`/`resolverPago` (pagos asíncronos) no revalidan receptor ni rubros; un pago aprobado siempre confirma aunque cambien cuit_rubro, tope o caché.
7. Condición ya fijada en la venta que desaparece de la caché: validar contra la caché solo el receptor nuevo, nunca el ya fijado.

# 3.ª consulta — Dueño delegado: APROBADO
Notas para F3 (no bloquean): (a) caso de prueba del tramo «pasado a Manual» (`esManualPendiente`, cierra en CobrarTicket): no revalida ni pisa el receptor fijado y el monto de la `C` no lo incluye; (b) comentario en `confirmarIntegrado`: si algún día entra un tramo efectivo/fiado, validar también ahí el tope de la `C`.
