# T-PC3-06 - Revisión de pagos y datos, ronda 2 (`git diff 3e0e948..HEAD`)

Solo lectura. Se corrieron con `-count=1` y pasan: `migrations`, `pos/servicio`, `fiscal/servicio` y `hardware/adaptadores/fiscal`. Veredicto: sin bloqueantes ni importantes. Quedó resuelto todo lo que la ronda 1 marcó como IMPORTANTE en pagos y datos.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
Ninguno.

## MENOR
1. `backend/internal/hardware/adaptadores/fiscal/fuente.go:73-75`: la consulta de eventos de emisión filtra `outbox` por `evento` y `json_extract(payload_json, ...)`. No hay índice por `evento` (solo `outbox_pendientes`, parcial en PENDIENTE). Recorre toda la tabla `outbox` (de solo agregado, nunca se borra) una vez por comprobante PendienteCAE, en el único worker de la cola. Solo corre cuando hay comprobantes pendientes al imprimir el ticket, y `json_extract` se evalúa solo sobre las filas que ya pasaron el filtro por evento. Hoy cuesta milisegundos. Si crece, otra migración hacia adelante con índice parcial sobre `evento = 'ComprobanteEmisionPedida'`. Sin acción ahora.
2. `backend/internal/pos/servicio/repartidor_factura_test.go:118-141`: la prueba fija el orden por id (cajón < facturación < ticket) y que el ticket apunta a la facturación. Es suficiente, porque la cola toma `ORDER BY id LIMIT 1` (`shared/outbox/outbox.go:234`). No cubre el caso sin política (cajón y ticket sin facturación). Ese caso no tiene riesgo, porque el orden relativo cajón → ticket no cambió.
3. `backend/migrations/0024_comprobante_fiscal_venta.sql:5-9`: el trigger de INSERT no cubre `entrega` con CAE vacío (`''`). 0019 ya fuerza `cae` NULL en PendienteCAE, así que no es alcanzable. Sin acción.
4. A documentar en F6, sin corregir (ya listado en `04-revision.md`): reinicio entre imprimir y cerrar produce doble impresión (al menos una vez, ADR 0018). Una factura tardía no se imprime sola. `IMPRESO` sobrescribe sin historial.

## Resuelto (verificado en el código)
- **Orden cajón → facturación → ticket.** `repartidor.go:59` (cajón), `:73` (facturación), `:82` (ticket). Los `derivados` se publican en ese orden dentro de la misma `Aplicar`, así que los ids salen en ese orden. El cajón ya no queda detrás de ARCA. El ticket sigue al final porque necesita `facturacionID`. Prueba `TestRepartidorOrden_CajonFacturacionTicket`.
- **Plazo total de `Emitir`.** `emision.go`: `PlazoEmision = 9 s`, menor que `EsperaCAE` (10 s). Un solo `context.WithTimeout` cubre `puntoVenta`, `UltimoAutorizado`, `SolicitarCAE` y `consultar`. Todas las escrituras en la base usan el `ctx` original, no el vencido. Eso es lo que importa para la idempotencia: el CAE obtenido se guarda aunque `red` ya haya vencido (`facturar` usa `ctx`). Un timeout en `SolicitarCAE` no es `RechazoARCA`, así que va a `incierto`: conserva el número y suma un intento. Un reenvío con número guardado pasa antes por `consultar` (RN-10, ADR 0039). No hay reintento a ciegas.
- **Snapshot único.** `fuente.go:46-92`: `EstaProcesado`, `ultimo_error` del evento de facturación, `ComprobantesDeVentaEn` (nuevo, `entrega.go:42`) y los eventos de emisión se leen en un mismo `EnLectura`, y el evento va antes que la lista. Si el evento ya estaba PROCESADO, la lista incluye lo que creó: `facturacion.go` inserta el comprobante y publica la emisión en la misma `Aplicar` que cierra el evento. Prueba `TestFuente_EventoYListaDelMismoSnapshot`.
- **`ConError` con fallas previas al número.** `fuente.go:68-85` mira el evento de emisión (`ERROR`, o no PROCESADO con `intentos > 0` o `ultimo_error`). Prueba `TestFuente_ConErrorPorFallaPreviaAReservarElNumero`.
- **Migración 0024.** Solo agrega (`A`), no edita 0001-0023. Índice parcial `comprobante_fiscal_venta (venta_id) WHERE venta_id IS NOT NULL`. La prueba usa `EXPLAIN QUERY PLAN` con `venta_id = ?` y confirma que se usa. Trigger `BEFORE INSERT ... WHEN NEW.entrega IS NOT NULL AND NEW.cae IS NULL`, con prueba para IMPRESO, DIGITAL y RECHAZADO, más el alta normal. No toca `comprobante_fiscal_inmutable`, `comprobante_fiscal_sin_delete` ni el trigger de UPDATE de 0023.
- **Solo-factura sin CAE.** `manejadores.go:421-423` lo devuelve como `errPermanente` (no reintenta) con el error `hwdominio.ErrFacturaSinCAE`.
- **QR.** `armarComprobanteVenta` deja `URLQR` vacío si falla (nunca una URL a medias) y loguea solo el id del comprobante, sin datos del receptor.
- **Idempotencia intacta.** `MarcarImpresos` sigue en el `Aplicar` del cierre. No hay llamadas a ARCA ni a la impresora dentro de la transacción de la venta. No hay estados nuevos en las máquinas de estados. No hay cambios en `external_reference`, `X-Idempotency-Key` ni en los `UNIQUE` de pagos.
