# Implementación: T-PC2-07

## Tanda 1: dominio (VERDE, Go + TS)
Pruebas: `TestValidarCobroVenta_MixtoDigitalPorCuenta`, `TestValidarCobroConCuentas_MixtoYRestante`, `TestEmparejarTransferenciaManual`, y los bloques "cobro mixto digital" (`cobro.test.ts`), "pagos parciales" (`ticket.test.ts`) y "vinculado" (`cobrosRecibidos.test.ts`). Sin pruebas viejas cambiadas. Corridas: go build/vet/test y vitest 1645/1645, svelte-check 0 errores.
- Go `pos/dominio/cobro.go`: `TramoPrevio{Medio, CuentaCobroID, MontoCentavos, PasadoManual}`, `MaxTramosCobro = 5`, `ValidarCobroRestante(v, previos, tramos, fiado, cuentas)` (exige `EsperandoPago`; restante = total menos previos no `PasadoManual`; rechaza restante <= 0). `contabilidad.ValidarCobroVenta`: máx. 5 y (medio, cuenta) solo digitales.
- Go `pagos/dominio/cobro_recibido.go`: `EmparejarTransferenciaManual(pagos, cobros, VentanaVinculo) ResultadoVinculo{Pares, ARevisar}`.
- TS: `cobro.ts` (`MAX_TRAMOS_COBRO`, `PagoParcialCobro`, `restanteCobro`, `maxTramosEditables`), `ticket.ts` (`pagosParciales`, `restanteCentavos`, `cobroAbierto`, `cobroHabilitado`), `cobrosRecibidos.ts` (`etiquetaVinculoCobro`; con `pagoId` no suena).

## Tanda 2a: integración `pagos` (VERDE)
Pruebas: `TestVincularPagoManual_Y_PagoExternoUsado`, `TestConsultarCobrosCuenta_VinculoARevisar` (6 subcasos), `TestServicio_VincularTransferenciaManual_YAnotarIntegrado`, tests de repo y `TestCobrosRecibidosHTTP_VentaNumeroTicketDelVinculo`.
- Repo: `VincularPagoManual(ctx, tx, ventaID, cuentaID, medio, monto, idExterno) (bool, error)`, `IntentosDeVenta`, `InicioCobroVenta`, `PagosTransferenciaManualPendientes`, `VincularCobroRecibido`, `VincularTransferenciaManual(ctx, tx, pagoID, VentanaVinculo)`, `AnotarCobroRecibidoIntegrado(ctx, tx, pagoID) (bool, error)`; `CobroRecibido.VentaNumeroTicket *int64` (HTTP `venta_numero_ticket`).
- Servicio `pagos`: `ConVentanaVinculo`, `VincularTransferenciaManual(ctx, tx, pagoID)`, `AnotarCobroRecibidoIntegrado`. Desvío: `IntentoCobro.Numero` pasó a `int64`.
- Cerrado en la tanda 2b: `TestVincularPagoManual_Y_PagoExternoUsado` (fallaba por la cuenta 5 sin sembrar) pasa en verde; `go test` de la tanda sin rojos.

## Tanda 2b: integración `pos` + Cierre Z (VERDE; 2 pruebas HTTP viejas ajustadas, abajo)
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
- Rojo a verde: las 16 pruebas del encargo. Las 2 pruebas HTTP viejas que esperaban el comportamiento anterior (`TestAPICobroPoint_RF53_RN14`: Point a mano → `Timeout`; `TestRutasTransferencia_HTTP`: transferencia parcial válida) se ajustaron al criterio nuevo. `go build/vet/test ./...` y `staticcheck` quedan en verde.
- Código: `pos/servicio/cobro_parcial.go` (archivo nuevo; tramos, `resolverPago` D6/vínculo/D1 en la tx, cierre con todos los PAGO), `RegistroCobroVenta.Integrados`, `dominio.ValidarTramoIntegrado`, errores `cobro_parcial`, `pago_sin_cerrar`, `intento_sin_resolver` (`dominio/errores.go`).
- Desvíos: (1) `Repositorio.ActualizarClienteVentaEsperando` nuevo (cliente en venta con parcial, Nota 3; el viejo sigue solo `EnCurso` por `clientes_test`). (2) `pagos/sqlite.cobrosSinVinculo` excluye cobros de un intento `Aprobado` (faltaba en 2a). (3) `pagos/servicio.IntentosDeVenta` y `contabilidad.ContarParcialesCierre` nuevos. (4) Point pasado a mano con orden ya cerrada se resuelve por `aplicarPoint` (sin auditar `COBRO_POINT_MANUAL`); QR no consulta antes de pasar a mano (como hoy). (5) `ticketEditable`: con un cobro abierto y tramo `Aprobado` gana `cobro_en_curso`.

## Tanda 3: pantalla (ROJO al inicio, después VERDE)
Archivos: `frontend/src/lib/cobroQR.test.ts`, `cobrosRecibidos.test.ts` (2 casos nuevos), `e2e/cobro-mixto-digital.spec.ts` (nuevo, 4 pruebas), `e2e/cobros-recibidos.spec.ts` (+2). Sin pruebas viejas debilitadas: `COBRO` suma `parcial: false, restanteCentavos: 0` y `cobro()` suma `ventaNumeroTicket: null`.
- Vitest (rojo por exports/campos inexistentes): `cobroQR.ts`: `CobroQR.parcial`, `restanteCentavos` (WS `parcial`, `restante_centavos`); `reaperturaParcial(c): {reabrir, restanteCentavos}`; `ventaCerrada(c)` (Aprobado y no parcial: solo esa dice «Venta cobrada»); `primerTramoIntegrado(tramos, esIntegrado): number`; `mostrarConfirmarAMano(tramos, esIntegrado)`; `puedeSumarMedio(medio, tramos, parciales)`. `cobrosRecibidos.ts`: `CobroRecibido.ventaNumeroTicket` (`venta_numero_ticket`).
- E2E (rojo por testids que faltan; el arranque y los fixtures andan): `tramos-cobro`, `tramo-cobro` (uno por tramo, también con uno solo), `boton-confirmar-cobro`, `boton-confirmar-a-mano`, `cobro-ya-cobrado`, `cobro-restante`, `ticket-restante` (caja), `cobro-vinculo` (ítem del panel y fila de Cobros recibidos), `sumar-medio-qr` y `-tarjeta` siguen visibles con ese medio ya elegido (otra cuenta).
- Comportamiento esperado: se cobra un tramo integrado por vez, en el orden de la lista; al aprobarse uno parcial se cierra la espera y se reabre `ModalCobro` en el selector (sin borradores) con ya cobrado / restante; F11 con parcial no abre el modal: `aviso-caja` con el texto literal del plan.
- Corridas: `vitest run` 10 rojos (8 por helpers/campos nuevos, 2 viejos por `parcial`); Playwright (serial): `cobroMixto_QREfectivo` y `vinculoManual` fallan en `tramo-cobro` / `boton-confirmar-cobro`; `vinculoIntegrado` falla en `cobro-vinculo`; F5, DosQR, QRPoint no corrieron (serial) y quedan sin validar contra la UI.
- Límite del falso: no hay control para que el cobro recibido y la transferencia integrada compartan id de MP. `vinculoIntegrado` simula el listado con `page.route` (el vínculo real lo cubre Go). Pedir `Inyectar` por HTTP e2e si se quiere el caso real.
- Usan `waitForTimeout(MS_HUMANO)` solo para separar teclas del lector, como el resto de las specs.
- Implementado (F3, pantalla): `lib/cobroQR.ts` (`parcial`, `restanteCentavos`, `reaperturaParcial`, `ventaCerrada`, `primerTramoIntegrado`, `mostrarConfirmarAMano`, `puedeSumarMedio`), `ticket.ts` (`puedeAbrirCobro`), `cobrosRecibidos.ts` (`ventaNumeroTicket`); `ModalCobro` con lista de tramos (`tramos-cobro`/`tramo-cobro`), `CajaPC` (reapertura por el restante, `ticket-restante`), `Espera*` (`espera-resto`), badge `cobro-vinculo`.
- Desvíos: `CobroQR.parcial`/`restanteCentavos` son opcionales (el fixture de `stores/cobroQR.test.ts` no los trae). Con otros errores de bloqueo (editar, Supr) se sigue el recuadro rojo existente; solo F11 con parcial va a `aviso-caja`.
- Arreglos en las pruebas (sin tocar producción): (1) `cobrosRecibidos.test.ts:99` suma `ventaNumeroTicket: null`. (2) `cobro-mixto-digital.spec.ts`: cada cuenta usa `TEST-usuario-<n>-<resto>` (usuario MP propio; el falso mapea el resto a "paga"/"ok") y un `afterEach` desconecta y da de baja lo creado. (3) `cobros-recibidos.spec.ts` `vinculoManual`: `servidor.sh` fija la ventana RN-03 en 0 antes / 1 min después y el falso fecha el cobro 1 min antes de la consulta (o ~4 min si ya hubo una), así que el vínculo real exigiría esperar ~1 min: el listado se simula con `page.route`; el vínculo real lo cubren `TestConsultarCobrosCuenta_VinculoARevisar` y `TestTransfManual_OrdenInvertido` (Go). (4) `cobro-point.spec.ts` `RN14_actionRequired`: el Timeout pasado a mano deja el ticket abierto y bloqueaba a CP37 y a los QR siguientes («tiene un cobro pasado a mano…»); ahora el caso termina la venta con la tarjeta a mano, como el caso `caido`. Comportamiento aprobado, no es un defecto.
- Resultado final: `vitest run` 50 archivos, 1654 pasaron, 0 fallaron; `make test-e2e` 172 pasaron, 0 fallaron, 172 en total. Sin defectos de producción nuevos.

## Correcciones de F4 y desvíos de cierre
- Ronda 1 (1 BLOQUEANTE, 8 IMPORTANTES): recargo por tramo acumulado; Point a Manual cancela y consulta en la primera vuelta; `Revisar` se puede pasar a Manual; vínculo con `NOT EXISTS` y `conSavepoint`; reapertura sin hueco de modo con `tipoModalCobro`; 3 pruebas de mutación (`Hallazgo7/8/9`).
- Ronda 2: sin BLOQUEANTE ni IMPORTANTE abiertos; `errSavepointRoto` aborta si falla el `ROLLBACK TO`.
- Desvíos: `espera-resto` (testid en `Espera*.svelte`), `ActualizarClienteVentaEsperando`, `tipoModalCobro` (`teclado/modos.ts`), `conSavepoint` (`cobro_parcial.go`), E2E de vínculo manual con `page.route` y `CobroQR.parcial`/`restanteCentavos` opcionales.
