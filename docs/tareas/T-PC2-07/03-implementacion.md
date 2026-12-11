# Implementación: T-PC2-07

## Tanda 1: dominio (VERDE, Go + TS)
Pruebas: `TestValidarCobroVenta_MixtoDigitalPorCuenta`, `TestValidarCobroConCuentas_MixtoYRestante`, `TestEmparejarTransferenciaManual`, y los bloques "cobro mixto digital" (`cobro.test.ts`), "pagos parciales" (`ticket.test.ts`) y "vinculado" (`cobrosRecibidos.test.ts`). Sin pruebas viejas cambiadas. Corridas: go build/vet/test y vitest 1645/1645, svelte-check 0 errores.
- Go `pos/dominio/cobro.go`: `TramoPrevio{Medio, CuentaCobroID, MontoCentavos, PasadoManual}`, `MaxTramosCobro = 5`, `ValidarCobroRestante(v, previos, tramos, fiado, cuentas)` (exige `EsperandoPago`; restante = total menos previos no `PasadoManual`; rechaza restante <= 0). `contabilidad.ValidarCobroVenta`: máx. 5 y (medio, cuenta) solo digitales.
- Go `pagos/dominio/cobro_recibido.go`: `EmparejarTransferenciaManual(pagos, cobros, VentanaVinculo) ResultadoVinculo{Pares, ARevisar}`.
- TS: `cobro.ts` (`MAX_TRAMOS_COBRO`, `PagoParcialCobro`, `restanteCobro`, `maxTramosEditables`), `ticket.ts` (`pagosParciales`, `restanteCentavos`, `cobroAbierto`, `cobroHabilitado`), `cobrosRecibidos.ts` (`etiquetaVinculoCobro`; con `pagoId` no suena).

## Tanda 2a: integración `pagos` (casi VERDE)
Pruebas: `TestVincularPagoManual_Y_PagoExternoUsado`, `TestConsultarCobrosCuenta_VinculoARevisar` (6 subcasos), `TestServicio_VincularTransferenciaManual_YAnotarIntegrado`, tests de repo y `TestCobrosRecibidosHTTP_VentaNumeroTicketDelVinculo`.
- Repo: `VincularPagoManual(ctx, tx, ventaID, cuentaID, medio, monto, idExterno) (bool, error)`, `IntentosDeVenta`, `InicioCobroVenta`, `PagosTransferenciaManualPendientes`, `VincularCobroRecibido`, `VincularTransferenciaManual(ctx, tx, pagoID, VentanaVinculo)`, `AnotarCobroRecibidoIntegrado(ctx, tx, pagoID) (bool, error)`; `CobroRecibido.VentaNumeroTicket *int64` (HTTP `venta_numero_ticket`).
- Servicio `pagos`: `ConVentanaVinculo`, `VincularTransferenciaManual(ctx, tx, pagoID)`, `AnotarCobroRecibidoIntegrado`. Desvío: `IntentoCobro.Numero` pasó a `int64`.
- Rojo que queda: `TestVincularPagoManual_Y_PagoExternoUsado` inserta un PAGO con cuenta 5 sin sembrarla (falla de la prueba: falta `sembrarCuentasMP`).

## Tanda 2b: integración `pos` + Cierre Z (VERDE salvo 2 pruebas viejas, abajo)
Sin símbolos nuevos en los tests: todo compila y falla por aserción del comportamiento nuevo. `go vet ./internal/pos/... ./internal/contabilidad/...` limpio.

| Prueba (archivo) | Cubre | Rojo por |
| :--- | :--- | :--- |
| `TestTransfManual_OrdenInvertido`, `TestCobroVinculado_NoElegibleEnCaja`, `TestTransferenciaIntegradaParcial` (`cobro_transferencia_test.go`) | RF-80, RN-03, RN-12, RN-23, CP-06, CP-21, CP-39 | sin vínculo (b), sin `pago_id` en el simple, "se cobra por el total" |
| `TestCobroMixto_QREfectivo_CajonUnico`, `..._DosDigitales_Y_PointRecargo_QRQR`, `TestTimeoutPasadoManual_BloqueoYCierre_QR` (`cobro_qr_test.go`) | RF-06, RF-08, RN-04, RN-22, RF-77 | `errQRSoloPorTotal`; `cobro_en_curso` en vez de `intento_sin_resolver`; sin `pasado_manual` |
| `TestCobroMixto_DosDigitales_Y_PointRecargo`, `TestPointRecargoMixto_Idempotente`, `TestTimeoutPasadoManual_BloqueoYCierre`, `TestPointTardio_ManualBaseMasRecargo`, `TestPasadoManual_CarreraD6Cierre` (`cobro_point_test.go`) | RF-53, RN-08, RN-14, CP-22, Notas 2 y 5 | `errPointSoloPorTotal`; Point pasado a manual deja `Cancelado`; sin D6/vínculo/D1 en Point |
| `TestPasadoManual_CarreraD6Cierre_QR` (`seguidor_qr_test.go`) | CU-01 Alt. D, Notas 1, 2, 3, 5 | sin vínculo en el cierre; F11 con D6 no bloquea |
| `TestCobroParcial_BloqueosYMensajes` (`cobro_test.go`), `..._CierreZ` (`contabilidad/servicio/cierres_test.go`) | RF-06, RF-33, 7.4, Nota 3 | sin `cobro_parcial`/`pago_sin_cerrar`; Z con el mensaje común |
| `TestHTTP_TicketParcialSinIntento` (`http/cobro_qr_test.go`) | RF-06, CP-05, CP-36 | QR parcial rechazado; sin claves nuevas |

### Firmas y contratos que esperan las pruebas
- Servicio `pos`: los mismos `IniciarCobro{QR,Transferencia,Point}` aceptan monto (base en Point) `<= restante` y `> 0`. `CobrarTicket` cierra una venta `EsperandoPago` con parciales por el restante exacto. Un tramo parcial Aprobado deja `EsperandoPago/Aprobado`; si falla otro, `EsperandoPago/Vencido`.
- Errores (`*dominio.Error`, comparados por `Codigo` y `Mensaje` literal): `cobro_parcial` (mensaje del plan); `pago_sin_cerrar` ("El cliente ya pagó $4.950 por Mercado Pago. Cobrá esta venta con esa cuenta…"); `intento_sin_resolver` con "Esta venta (o la cuenta MP, venta 1) tiene un cobro pasado a mano…" (X = nombre de la cuenta, N = `numero_ticket` de la venta con el `Timeout`) o "La venta 1 ya tiene un pago de Mercado Pago sin cerrar: cobrala con esa cuenta para terminarla." (con D6). Cierre Z: solo se afirma el mensaje y que el código no sea `ticket_en_curso`.
- `respuesta_json` del intento: `pasado_manual` (`json_extract` = 1). Point pasado a mano devuelve `Estado == "Timeout"`.
- HTTP: `GET /api/caja/ticket` y `GET .../cobro-qr` suman, hermanos de `venta`/`cobro`, `pagos_parciales: [{medio, cuenta_cobro_id, monto_centavos, pasado_manual?}]`, `restante_centavos`, `cobro_abierto`; sin parciales las tres claves no aparecen (`{"venta":null}` intacto).
- Tarjeta manual en `entornoPoint`: se usa `pagos.ConTerminal(pagosfalso.NuevaTerminal())` (helper `conTerminalManual`).

### Pruebas viejas modificadas (comportamiento que cambia la tarea)
- `cobro_qr_test.go` `TestCobroQR_NoArranca_RF08`: "monto parcial" (`-1`) pasa a "monto mayor al restante" (`+1`) y "monto cero".
- `cobro_qr_test.go` `TestCobroQR_PasarAManual_RF77` ("pago tardío con la venta sin cobrar"): pausar con D6 ahora da `pago_sin_cerrar`; se quitó el retomar (la pausa previa al `processed` se prueba en `TestPasadoManual_CarreraD6Cierre_QR`).
- `cobro_point_test.go` `TestCobroPoint_ValidacionesPrevias`: "monto parcial distinto del total" pasa a "monto base mayor al restante". `TestCobroPoint_PasarAManual_RN14` (2 subcasos): Point pasado a mano queda `Timeout` (antes `Cancelado`).

### Resultado 2b (F3)
- Rojo a verde: las 16 pruebas del encargo; `go build/vet/test ./...` y `staticcheck` limpios salvo `TestAPICobroPoint_RF53_RN14` (`http/cobro_point_test.go:269`, espera `Cancelado`) y `TestRutasTransferencia_HTTP` (`http/cobro_transferencia_test.go:212`, espera 400 por parcial): son comportamiento viejo que la tarea cambia; no se tocaron.
- Código: `pos/servicio/cobro_parcial.go` (tramos, `resolverPago` D6/vínculo/D1 en la tx, cierre con todos los PAGO), `RegistroCobroVenta.Integrados`, `dominio.ValidarTramoIntegrado`, errores `cobro_parcial`, `pago_sin_cerrar`, `intento_sin_resolver` (`dominio/errores.go`).
- Desvíos: (1) `Repositorio.ActualizarClienteVentaEsperando` nuevo (cliente en venta con parcial, Nota 3; el viejo sigue solo `EnCurso` por `clientes_test`). (2) `pagos/sqlite.cobrosSinVinculo` excluye cobros de un intento `Aprobado` (faltaba en 2a). (3) `pagos/servicio.IntentosDeVenta` y `contabilidad.ContarParcialesCierre` nuevos. (4) Point pasado a mano con orden ya cerrada se resuelve por `aplicarPoint` (sin auditar `COBRO_POINT_MANUAL`); QR no consulta antes de pasar a mano (como hoy). (5) `ticketEditable`: con un cobro abierto y tramo `Aprobado` gana `cobro_en_curso`.
