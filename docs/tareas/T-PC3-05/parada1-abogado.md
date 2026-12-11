# Parada 1 — abogado del diablo (fable), vuelta 1: CAMBIOS
1. Dec. 13: comprobante sobre el tope sin receptor → no se crea y queda solo un Warn (la plata entró sin rastro). Congelar el tope al abrir el cobro, o crear el comprobante en estado visible y bloqueado.
2. Cobro de cuenta corriente `Alt+W` (CobroCCFacturacionPedida) no se valida: validarlo (el cliente tiene `doc_nro`) o declararlo fuera de alcance con su tarea.
3. Dec. 2: "sin filas = todos" → un PUT con lista vacía deja el CUIT sin límite y no hay "ninguno". Marca explícita de "rubros configurados" por CUIT, o rechazar el PUT vacío.
4. Receptor congelado fuera de EnCurso: cubrir (a) `C` sobre venta Confirmada, (b) mixto con primer tramo QR aprobado: el UPDATE del receptor va antes del paso de estado en la misma tx, (c) copiar el receptor al `comprobante_fiscal` al crearlo y reenviar desde ahí.
5. Receptor precargado del cliente inválido no debe frenar efectivo/fiado sin `C`: precargar solo si valida; ignorar receptor si ningún tramo genera comprobante.
6. Caché de condiciones IVA solo en memoria: persistirla; refrescar fuera de la cola por CUIT+PV y con timeout.
