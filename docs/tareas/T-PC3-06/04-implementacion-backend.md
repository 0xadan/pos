# Implementación backend (F3, dev-backend) — T-PC3-06

Todo el Go del plan, con las enmiendas de la Parada 1. `go test ./...` y `make lint` (vet, staticcheck, gofmt, CGO off) en verde. `make test` llega a Vitest: ahí fallan solo las pruebas del frontend (`whatsapp`, `comprobantesApi`, `ComprobantesVenta`), que no son de esta tanda.

## Hecho (archivos)
- `migrations/0023_entrega_comprobante.sql`: trigger `comprobante_fiscal_entrega` (entrega solo con CAE, nunca vuelve a NULL). 0019 intacta.
- `fiscal/dominio`: `entrega.go` (Entrega, errores `sin_cae` y `entrega_invalida`, `ValidarEntregaManual`, `NombreCondicionIVA`, `EtiquetaDoc`), `qr.go` (`URLQR`, sin float), `comprobante.go` (`Entrega`, `VentaID`, `PagoID`, `ComprobanteEmitido`).
- `fiscal/adaptadores/sqlite/comprobantes.go`: `ListarComprobantesVenta`, `ObtenerComprobanteEmitido`, `NombreCondicionIVA` (caché o respaldo), `FijarEntrega` (solo con CAE; con `soloSiVacia` no pisa). Los cuatro entran en la interfaz `Repositorio` de `fiscal/servicio`.
- `fiscal/servicio/entrega.go`: `ComprobantesDeVenta`, `ComprobanteDe`, `NombreCondicionIVA`, `RegistrarEntrega`, `MarcarImpresos(ctx, tx, ids, sobrescribir)`, `ObtenerComprobante`.
- `fiscal/adaptadores/http`: `GET /api/fiscal/comprobantes?venta_id=` (sin `doc_nro`/`doc_tipo`) y `PUT /api/fiscal/comprobantes/{id}/entrega`; `entrega_invalida` mapea a 400.
- `shared/outbox`: `EstaProcesado`.
- `hardware/dominio`: `Linea.QR` (`GS ( k`, `MaxQR`), `factura.go` (`DatosFactura`, `ComponerFactura`, `ImpresoFactura`, `ErrFacturaSinCAE`), `DatosTicket.ComprobanteEnTramite`.
- `hardware/servicio`: puertos `FuenteFacturas`, `RegistroEntrega`, `FacturasVenta` (con `ConError`), `FacturaImprimible`; el manejador del ticket espera el CAE (`SeguirEn` 2 s sin gastar intento), imprime ticket + facturas en un solo `Enviar` (sin pulso), solo-factura por `comprobante_id`, y devuelve `Aplicar` con la marca IMPRESO (se recuerda por id de evento: la reentrega no reimprime y repite el mismo `Aplicar`).
- `hardware/adaptadores/fiscal/fuente.go`: implementa ambos puertos sobre `fiscal/servicio` y `outbox.EstaProcesado`.
- `pos/dominio`: `ErrComprobanteSinCAE`. `pos/servicio`: `EsperaCAE`, `payloadTicket` (3 campos), repartidor (guarda el id de `VentaFacturacionPedida`), `ComprobantesVenta`/`ConComprobantes`, `ReimprimirComprobante` (audita `TICKET_REIMPRESO` sin PIN con `comprobante_id`). `pos/adaptadores/fiscal`: `ComprobanteImprimible`. `pos/adaptadores/http`: `POST /api/ventas/{id}/comprobantes/{cid}/imprimir`.
- `cmd/server/main.go`: cableado (`hwfiscal.Nuevo` en `Facturas` y `Entrega`; `svcPOS.ConComprobantes`).
- Golden nuevos en `testdata/escpos/` (`factura-c-*`, `ticket-en-tramite`, `venta-ticket-y-facturas-42`, `venta-reimpresion-y-factura-42`), generados con `-args -actualizar` y revisados a mano los `.txt` contra 11.1: orden de líneas, doble alto en FACTURA C y TOTAL, sin "Cobro de cuenta", sin pulso, un corte por impreso, QR centrado al final, línea omitida sin dato del emisor. Los golden existentes no cambiaron.

## Decisión del Dueño: timeout de FECAESolicitar
`wsfe.PlazoSolicitarCAE = 8 s` (constante con nombre, menor que `EsperaCAE` de 10 s). `Cliente.plazo(op)` aplica el menor entre el plazo de `FECAESolicitar` y el general (30 s) solo a esa operación; WSAA y las consultas no cambian. Al vencer, el pedido ya salió: queda `ErrResultadoIncierto` y se resuelve con `FECompConsultar` antes de reintentar (ADR 0038/0039). Pruebas nuevas en `wsfe/cliente_plazo_cae_test.go`: constante, vence a los ~150 ms con plazo propio, otras operaciones no se cortan, y manda el menor.

## Desvíos y notas
1. **Pruebas corregidas (errores evidentes de ellas):**
   - `manejadores_factura_test.go` (`VenceLaEspera`): buscaba `pc858Bytes("Comprobante en trámite\n")`, pero `CodificarPC858` codifica `\n` como `?`. Se sacó el `\n` de esa sola aserción.
   - `hardware/adaptadores/fiscal/fuente_test.go`: `UPDATE outbox SET estado='PROCESADO'` viola el CHECK `(estado='PROCESADO') = (procesado_en IS NOT NULL)`; se agregó `procesado_en = created_at`.
2. **Tope de espera propio (`TestManejadorEsperaCAE_NoPasaLaVentana`):** la prueba exige terminar en 20 pasadas con `espera_cae_hasta` a 500 s, imposible con pasos de 2 s hasta `vence_en`. El manejador acota la espera a `min(espera_cae_hasta, vence_en, primera vez que vio el evento + 10 s)` (`maxEsperaCAE`, mismo valor que `pos/servicio.EsperaCAE`; hardware no importa pos). Se pierde el tope al reiniciar, pero `espera_cae_hasta` sigue mandando.
3. **Reimpresión:** el manejador pasa `facturacion_evento_id = 0` a la fuente cuando `reimpresion=true` (no hay evento que esperar); se consulta la fuente siempre que esté configurada, no solo con política (la prueba `OKDevuelveAplicar` lo exige).
4. **`ConError` y serie bloqueada:** `ConError` = algún `PendienteCAE` con `intentos > 0` o el evento con `ultimo_error`. No lee el bloqueo de serie por incidente por separado: un incidente deja el comprobante incierto (`intentos > 0`), que ya lo cubre.
5. **Worker único (enmienda 3):** confirmado; con el plazo de 8 s la llamada a ARCA ya no retrasa más que la espera. Un TA vencido que renueve WSAA (timeout propio, sin tocar) sigue pudiendo pasar de 10 s.
6. `Factura(ctx, id)` falla si el comprobante no es de una venta (cobro de cuenta): fuera de alcance por la enmienda 1.
7. Se agregó prueba nueva `pos/adaptadores/fiscal/comprobante_imprimible_test.go` (pertenencia y CAE).

## Pendiente (no es de esta tanda)
- Frontend: `comprobantesApi.ts`, `urlWhatsAppFactura`, `ComprobantesVenta.svelte`, campo Teléfono; Playwright `consultar-ventas-factura.spec.ts` (no corrido: necesita el frontend; el fixture `POS_ARCA=falso` y el CUIT sembrado `20300000011` ya existen, pero hay que confirmar que `prepararFiscal` del spec alcanza con la semilla).
- ADR 0043, `CHANGELOG.md`, `CLAUDE.md` (Hardware: factura, espera del CAE, timeout de 8 s) y las notas de AUTONOMO.md "Para revisar" (enmiendas 1, 6 y 8).
- Prueba punta a punta en `cmd/server` (venta por transferencia con ARCA falso → `impresora-falsa.bin`): no se escribió; la cubre el Playwright.

## Ronda 1 (corrección de la revisión F4)
Solo backend. Sin commit.

1. **Plazo total por `Emitir`** (`fiscal/servicio/emision.go`): `PlazoEmision = 9 s` (< `EsperaCAE` 10 s), un solo `context.WithTimeout` que cubre `FECompUltimoAutorizado`, `FECAESolicitar`, `FECompConsultar` y el TA de WSAA (si respeta el contexto; WSAA no se tocó). Las escrituras en la base siguen con el contexto original, así que el incierto se guarda aunque el plazo haya vencido. Con número guardado queda incierto y se resuelve con `FECompConsultar` (ADR 0038/0039); sin número no se envió nada. `Emisor.ConPlazo` para pruebas. Se mantiene `wsfe.PlazoSolicitarCAE` (8 s).
   Orden del repartidor (`pos/servicio/repartidor.go`): cajón, facturación, ticket.
2. **`ConError`** (`hardware/adaptadores/fiscal/fuente.go`): también cuenta el evento `ComprobanteEmisionPedida` de cada comprobante `PendienteCAE` de la venta (en `ERROR`, o no procesado con `intentos > 0` o `ultimo_error`).
3. **Carrera**: evento, lista y eventos de emisión se leen en una sola `EnLectura` (mismo snapshot), evento primero. Nuevo `Servicio.ComprobantesDeVentaEn(ctx, q, ventaID)`.
4. **Migración 0024** (`comprobante_fiscal_venta`): índice parcial por `venta_id` y, de paso (menor de datos), trigger `BEFORE INSERT` que rechaza `entrega` sin CAE.
8. **Pruebas nuevas**: `sinResolver` ({false,0} y {true,1}), borde `ahora == espera_cae_hasta`, fecha del QR con 01:30 UTC, CAE "0", importe 0 y negativo, orden cajón/facturación/ticket, plazo total (UltimoAutorizado, FECAESolicitar y FECompConsultar colgados), `ConError` por evento de emisión, índice en `EXPLAIN QUERY PLAN`, alta con entrega sin CAE, URL real de QR dentro de `MaxQR` y en los bytes, `eventoIDs == [0]` en la reimpresión.
   Menores: `URLQR` exige importe > 0 (el CAE "0" ya se rechazaba; faltaba la prueba); un error del QR ahora se registra con `slog` (sin datos del receptor) y `url_qr` sale `null`; solo-factura sin CAE es error permanente (la fuente devuelve `ErrFacturaSinCAE` de hardware y el manejador descarta sin reintentar); comentario de `comprobanteSalida` corregido (el documento viaja dentro del `url_qr`).

Notas:
- La prueba de la carrera (`TestFuente_EventoYListaDelMismoSnapshot`) es un control de la invariante con escritor y lectores concurrentes; no logré que falle de forma determinista contra el código viejo (ventana de microsegundos). La garantía es estructural: un solo snapshot.
- No se hizo el "trim de razón social" (es del frontend).
- Resultados: `make lint` y `make test` en verde.

## Ronda 3 (corrección de la revisión F4, última)
Solo backend. Sin commit.

1. **TA dentro del plazo** (`fiscal/servicio/ta.go`, `wsfe.go`): `renovar` ya no bloquea al llamador más allá de su `ctx`. El pedido a WSAA y el guardado corren en una goroutine con contexto desligado (el TA obtenido tarde se guarda: no hay `alreadyAuthenticated`); el llamador espera el resultado o su `ctx`. Si vence, devuelve `ErrWSAANoDisponible` (con TA vigente guardado se usa ese). La goroutine retiene el candado del CUIT hasta guardar, así nadie pide un segundo TA en paralelo (`ObtenerTA` e `InvalidarTA` traspasan el candado). Prueba: `TestEmitir_PlazoTotalCubreElTADeWSAA` (WSAA colgado, corta en el plazo, no se manda CAE, el TA tardío se guarda y el próximo `Emitir` anda con una sola llamada a WSAA).
2. **Serie ocupada = `ConError`** (`hardware/adaptadores/fiscal/fuente.go`): para cada `PendienteCAE`, `ConError` si otro comprobante de la misma serie (CUIT + PV + tipo) tiene número, sin CAE e `intentos > 0` (incierto o incidente). Prueba `TestFuente_ConErrorConLaSerieOcupadaPorElOutbox`: pasa por `ManejadorEmision` y el outbox reales (evento queda PENDIENTE, sin intentos ni error).
3. **Pruebas**: `TestFuente_FacturaSinCAE` exige `hwdominio.ErrFacturaSinCAE` (el código ya lo devolvía; `fuente.go:120` no cambió). `TestEmitir_PlazoTotalEnConsultaTrasRechazoDejaIncierto` (rechazo + `FECompConsultar` colgado: queda incierto con intentos 2, no se libera). Snapshot único determinista: `Fuente.ConGancho` (solo pruebas) cierra la facturación entre las dos lecturas. Índice 0024: el plan debe contener `(venta_id=?)`. `emitirAcotado`: contexto de seguridad de 4 s y margen de 3 s (antes 10x el plazo); un plazo no respetado falla por el contexto, no por el reloj.
4. **No cubierto**: `puntoVenta(ctx, …)` vs `red` (mutación P6): es solo lectura de la base, no usa WSAA ni red; el TA se cubre vía `auth` (punto 1). Plazo por `Emitir` y no por venta (varios pagos digitales): queda para "Para revisar".
