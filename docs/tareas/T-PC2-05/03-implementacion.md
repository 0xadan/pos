## Tanda 1: dominio (verde)

`dominio/transferencias_test.go`; implementado en `dominio/transferencias.go` y `pagos.go` (puro, sin float). Seis pruebas en verde: `TestEsTransferenciaCVU_Filtros_ADR0002`, `TestCandidatas_VentanaYMonto_RN03`, `TestCandidatas_UsadasExcluidas_CP21`, `TestIDExternoMP_RN12`, `TestFinE2E_UltimosSeis`, `TestPagoMP_MontoDecimal_RN`.
Firmas fijadas: `EsTransferenciaCVU(p, mpUserID int64)` (`CollectorID` 0 no descarta), `Candidatas(pagos, monto, desde, hasta)` (bordes inclusivos, desc, no filtra tipo), `SinUsadas(pagos, usadas)`. Queda el STUB `IntentoCobro.Medio` en `intento.go`.

## Tanda 2: rojo (integración/API/adaptadores)

Comando: `cd backend && go test ./...`. `go vet ./...` limpio. Los demás paquetes y pruebas previas siguen en verde; fallan 20 pruebas, todas por aserción o por STUB sin implementar (nada por compilación ajena).

**Stubs sin lógica** (marcados `STUB T-PC2-05`): `mercadopago/pagos.go` (`BuscarPagos` devuelve nil), `falso/pagos.go` (`PagosMP`, `NuevosPagosMP(reloj)`, `Inyectar`, `Llamadas`), `pagosservicio.ConPagosMP` (no hace nada), `pos/servicio/cobro_transferencia.go` (`VentanaTransferencia`, `VentanaDe`, `CandidataTransferencia`, `PedidoCobroTransferencia`, `IniciarCobroTransferencia` y `ConfirmarTransferencia` devuelven `no_existe`) y campos nuevos en `cobro_qr.go` (`ConfigQR.Ventana`, `CobroQR.Medio/Candidatas/VentanaHasta`).

Pruebas rojas escritas (detalle en cada archivo): adaptador MP (`pagos_test.go`), falso, SQLite `medio`, servicio (`cobro_transferencia_test.go`, `poller_transferencia_test.go`: CP-06, CP-21, RN-03, RF-77, regresión HU-16), HTTP (`cobro_transferencia_test.go`) y golden WS (suma `medio`, `candidatas`, `ventana_hasta`).

**Decisiones que fijan las pruebas** (el plan no las detallaba):
- Archivos distintos de los del plan: poller en `poller_transferencia_test.go` y regresión en `cobro_transferencia_test.go` (no se tocaron las suites existentes).
- `CobroQR.Candidatas` es siempre un arreglo (`[]` en QR); `VentanaHasta` es `*time.Time` (`null` en QR). `VentanaDe(antesMin, despuesMin)`: fuera de 0–60 en cualquiera de las dos, vale 3/5.
- El falso mide "10 s" desde la primera búsqueda con ese token y esa `Desde`; el servicio pasa `FiltroPagos.MontoSimulado` = monto del intento.
- Confirmar repetido sobre un intento `Aprobado` devuelve la vista sin error (el plan lo pide; hay que resolver el intento sin exigir una venta `EsperandoPago`).
- "Pago ya usado": error con mensaje exacto del plan; cuenta ocupada: `cobro_en_curso` y el texto nuevo "Hay un cobro sin resolver en esa cuenta." (hay que cambiar `ErrCuentaConCobroQR`; ninguna prueba previa lo cita).
- Cuentas de prueba de transferencia usan tokens `TEST-usuario-2-…` / `-3-…` (`mp_user_id` 2 y 3); las pruebas con `collector_id` ajeno usan 555.
- Un 400 y un 5xx del adaptador llegan al servicio como `ErrMPSinConexion`; el servicio los prueba con ese error.

## Tanda 2: verde (integración/API/adaptadores)

`cd backend && go test ./... && go vet ./... && go tool staticcheck ./...`: todo en verde (los 20 rojos y el resto); `-race -count=5` sobre `CarreraUNIQUE` limpio. Sin migración ni dependencias nuevas.

**Hecho**: `mercadopago/pagos.go` (`payments/search`, `UseNumber`, `ParsearCentavos`, UTC, sin cuerpo ni token en logs, 4xx desconocido = sin respuesta); `falso/pagos.go` (prefijos, reloj, `Inyectar`); `sqlite/intentos.go` (`medio` y `IntentoPorPagoExterno`); `pagos/servicio/transferencias.go` (`CuentaTransferencia`, `BuscarTransferencias`: filtros de dominio fuera de la transacción); `pos/servicio/cobro_transferencia.go` (iniciar, avanzar, confirmar en una transacción, cancelar/manual); poller y seguidor con rama por medio; rutas HTTP; cableado `POS_MP` y `ConfigQR.Ventana` en `main.go`.

**Desvíos**
- `CrearIntento` del puerto `PagosQR` no cambia de firma (las pruebas de lock lo envuelven): se sumó `CrearIntentoTransferencia`. Nuevos en el puerto: `CuentaTransferencia`, `IntentoPorPagoExterno`, `BuscarTransferencias`.
- `desde` de la ventana se guarda en `respuesta_json` (`ventana_desde`) al abrir (Creado -> EsperandoPago en la misma transacción): la ventana no cambia si cambia la config.
- Confirmar repetido sobre un cobro ya `Aprobado`: se busca el intento por `id_externo = mp:<id>` (el ticket ya no está `EsperandoPago`) y se exige la misma caja.
- Errores nuevos (409): `transferencia_no_ofrecida` (id fuera de las candidatas) y `transferencia_usada`. Pago ya usado: se quita de las candidatas en la misma transacción y el cobro sigue abierto.
- `UltimoCobroQRFallido` ignora transferencias (Pasar a Manual = `Cancelado` no debe mostrar un fallo). `IniciarCobroQR` con un cobro de transferencia abierto da `cobro_en_curso`.
- `main.go`: si `transferencia_ventana` viene en 0/0 (clave ausente) vale 3/5; `VentanaDe(0, 0)` explícito sigue siendo 0/0 por la prueba.
- Mensajes: `ErrCuentaConCobroQR` = "Hay un cobro sin resolver en esa cuenta."; nuevo `ErrCuentaSinTransferencia`.
- **Prueba cambiada (error evidente)**: `TestConfirmarTransferencia_CarreraUNIQUE_CP21` ponía el pago 77 con `collector_id` 2 y la segunda cuenta es el usuario 3: el filtro de dominio la descartaba y el "perdedor" de la carrera concurrente dependía del orden. Ahora el pago compartido va con `CollectorID = 0` (el dominio no lo descarta), así las dos cajas lo ofrecen y gana la primera confirmación.

## Tanda 3: rojo (pantalla)
Escritos `frontend/src/lib/cobroQR.test.ts` (fixtures con `medio`/`candidatas`/`ventanaHasta` + bloques nuevos) y `frontend/e2e/transferencia-automatica.spec.ts` (5 pruebas). El contrato de `lib/cobroQR.ts` y los testid están en el encabezado de cada archivo. Sin jsdom: la tarjeta se prueba con `tarjetaDeCandidata` (pura), sin `EsperaTransferencia.test.ts`; la vista, por e2e.
- Vitest: 21 rojos (`is not a function` / aserción por campos nuevos), 59 verdes; lector ignorado (RN-15) es regresión verde.
- e2e: la preparación (cuenta `TEST-` sin caja, venta, modal) anda; falla en el botón «Esperar transferencia (Enter)», que no existe. Las otras 4 (dos tarjetas con mouse y ↑/↓+Enter, recarga, pasada la ventana con 0/1 min, ~2 min) dependen de esa UI y no se corrieron.

## Tanda 3: verde (pantalla)
Hecho: `lib/cobroQR.ts` (medio, candidatas, `usaTransferenciaIntegrada`, `tarjetaDeCandidata`, `moverCandidata`, cliente, `botonesDe`), `EsperaTransferencia.svelte` (nuevo), `ModalCobro.svelte` (`manualTransferencia`, «Esperar transferencia (Enter)»), `CajaPC.svelte`. Vitest 1572, svelte-check y eslint limpios; e2e caja-cobro 8/8, transferencia 4/5.
**Desvíos**: ↑/↓/Enter en la espera (`svelte:window`), ignorando teclas de ráfaga del lector. `stores/cobroQR.test.ts`: fixture sin campos nuevos, no compilaba (agregados). `falso/pagos.go`: ids `s>>2` perdían precisión en JSON/JS (Confirmar 409), ahora `s>>14`.
**A decidir**: la 5.ª e2e (RN03) hace `PUT flags` con `transferencia_ventana` 0/1 y da 400: el flag no es editable (`TestCatalogo_RNF10`; el plan deja fuera editarlo). Con el flag editable en forma temporal (revertido) pasa. Opciones: (a) hacerlo editable (catálogo, `edicion_test.go`, validación 0–60); (b) ventana corta desde `e2e/servidor.sh`.

## F4 ronda 1 backend
Filas 1, 2, 3, 8, 9 de `04-revision.md`. Pruebas primero (rojo) y luego verde; `go test ./...`, `go vet` y staticcheck limpios.
- **#1** `mercadopago/pagos.go`: `transaction_amount` con `dinero.ParsearPuntoExacto`. `13000.005`, `1.3E+4` y `-5` descartan ese pago (no la respuesta); `13000.50` entra. Prueba `TestBuscarPagos_MontoExacto_RNF12`.
- **#2** `BuscarPagos` pagina con offset (limit=30) mientras `paging.total` supere lo leído, tope `maxPaginasPagos = 5`; si faltan, log de aviso con `leidos` (sin datos sensibles). Un error o 429 en una página posterior devuelve el error y ningún pago (no se confirma con lectura parcial). La página se extrajo a `paginaPagos`. Pruebas: 2.ª página, tope, error en página posterior.
- **#3** Sin cambios: `candidatas` ya viaja en `CobroQR` mientras el cobro está abierto, y el frontend decide el aviso al pasar a Manual con candidatas visibles. Ojo: tras Cancelar/Pasar a Manual la respuesta ya no trae candidatas (#8), así que el aviso debe salir del estado previo de la pantalla.
- **#8** `cerrarTransferencia` pone `Candidatas = nil` antes de cerrar (`TestCobroTransferencia_Cierre_LimpiaCandidatas`). **#9** `main.go`: comentario de `configQR` reubicado. Sin cambios a otras pruebas.
- **#14** `BuscarPagos` deduplica por id (`map[int64]bool`) entre páginas: el offset repite un pago si entra uno nuevo. Prueba `TestBuscarPagos_SinRepetidosEntrePaginas_F4`.
- **#14** `Candidatas` también descarta ids repetidos conservando el orden desc (no es ambigüedad, CP-06, RN-12). Prueba `TestCandidatas_IDsRepetidos_CP06`.
## F4 ronda 1 frontend
Filas 3-7 y 12, Vitest primero. **#7** `teclaEspera` y `candidataElegida` puras en `lib/cobroQR.ts` (ignoran ráfaga, repeat, Alt/Ctrl/Meta, envío); «Confirmar» con `aria-label` de monto y hora. **#5** 1 candidata preseleccionada (nunca cierra sola: Enter o botón); 2+ sin elegida. **#6** `ul/li` con `aria-current`; e2e ajustados.
**#4** `audio.ok()` en candidata nueva; el e2e cuenta solo `sawtooth` (error), no hizo falta tocarlo. **#3** `manualTransferencia.conCandidatas` (estado previo) muestra `aviso-transferencia-candidata` en el Manual; e2e nuevo. **#12** hecho: F5 siembra `candidatasVistas`, no suena.
Vitest 1588, svelte-check y eslint limpios; Playwright transferencia-automatica 7/7.
