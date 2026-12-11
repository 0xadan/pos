# Implementación — T-PC3-04 (F3, pruebas primero)

Estado: **solo pruebas en rojo + stubs** (sin lógica real). `go vet ./...` limpio; `svelte-check` y `eslint` limpios. Sin commit.

## Stubs de producción (compilan; cuerpos "no implementado" o inertes)
`fiscal/dominio/politica.go` (política que no decide nada; `NuevaPolitica("otra")` da error), `fiscal/servicio/facturacion.go`, `contabilidad/dominio/imputacion.go` y campos nuevos de `PedidoCobroCC`, `pos/dominio/factura_manual.go`, `pos/servicio/factura_manual.go` (+ `CobrarPedido.CUITFactura`), frontend: `necesitaCuitFactura`, tipos de `ticket.ts`/`clientesApi.ts`, `'alternar_factura'` en `AccionCaja`. Sin migración 0020.

## Pruebas y rojo esperado
| Tanda | Archivo | Pruebas | Rojo (motivo) |
| :-- | :-- | :-- | :-- |
| 1 | `fiscal/dominio/politica_test.go` | CP07, CP35, Recargo (1.100.000), CEfectivoNetoDeVuelto (700.000, no 1.000.000), CFiadoYMixto (700.000 + 300.000), SinC, RN16, CobroRecibido, DecidirCC (500.000), ClaveDesconocida | aserción: la política devuelve nada |
| 1 | `contabilidad/dominio/imputacion_test.go` | FIFO, SaldoInicial/AJUSTE, efectivo, CargoPagadoEnParte (500.000 + 300.000 = 800.000), PrimeroEnEfectivo, CP47 (300.000 + 200.000), YaFacturado | aserción: "no implementado" |
| 1 | `pos/dominio/factura_manual_test.go` | `TestMarcarFactura_Estados` | aserción: error "no implementado" |
| 2 | `migrations/imputacion_cc_test.go` | AltaValida, SoloAgregado, Sumas, Signos/cliente, FacturableSoloPagoSobreCargo, UnComprobanteCPorVenta, PermiteNC | `no such table: imputacion_cc`; la 2.ª C de una venta no falla (falta el índice) |
| 2 | `fiscal/servicio/facturacion_test.go` (+ fixtures en `fiscaltest`) | CP07 (1.300.000, CUIT B, PV 3), CP35 (800.000 + 1.200.000), Recargo, QRCuitB, Reentrega (y tras `Descartado`), EventoViejo, Reentrega_C, CobroCC_Reentrega, PVParcial (+5 min, Warn), SinCertCrea, FiadoC_CuitPierdePV, CobroRecibidoYaFacturado, CobroCC sin imputación facturable | aserción: 0 comprobantes / evento sin cerrar; `CobroCC_Reentrega` falla por `imputacion_cc` |
| 2 | `pos/servicio/factura_manual_test.go` | AlternarFactura (enciende/apaga, sin CUIT apto, sin ticket), CobrarTicket_CuitFactura (2 CUIT sin elegir, B elegido, uno solo, sin C, fiado con C `facturado=1`), repartidor sin ventana (+ evento viejo), cobro → `VentaFacturacionPedida` | "no implementado" y payload sin `politica` |
| 2 | `contabilidad/servicio/cobro_cc_digital_test.go` | CP47 (QR Manual 500.000), Efectivo no factura, TarjetaManual (3 cuotas, UNIQUE lote/cupón), CuentaInvalida, AbonosViejosRegularizados, CargoConC, SaldoInicial | pago sale EFECTIVO / sin validación; `imputacion_cc` inexistente |
| 3 | `frontend/src/teclado/facturaC.test.ts` | C en Escaneo; ignorada en Búsqueda, Modal, con Alt/Ctrl/repeat, sin turno; `H` habilitada | `'no_disponible'` ≠ `'alternar_factura'`; falta en `ACCIONES_IMPLEMENTADAS` |
| 3 | `frontend/src/lib/facturacion.test.ts` | `necesitaCuitFactura` (5), `alternarFactura` (PUT `/api/caja/ticket/factura`), `cuit_factura` en cobrar, `registrarPago` con medio/cuenta/tarjeta (EFECTIVO por defecto, rechazo local sin red) | función inexistente / "no implementado" |
| 3 | `frontend/e2e/facturacion.spec.ts` | `C` + botón + mixto 7.000/13.000 (CP-07), sin C, `Alt+W` QR Manual 5.000 (CP-47) | **No ejecutado** (solo `--list`): faltan `boton-factura`, `ticket-factura-marca`, `cc-medio`, `cc-cuenta`. Lee `pos.db` con `node:sqlite` |

Verificado: `go test ./...` y `vitest run` solo fallan en los archivos de la tabla (el resto, en verde: 1.714 Vitest).

## Cambios a pruebas existentes
`frontend/src/teclado/mapa.test.ts`: se saca `alternar_factura` de la lista «Desde PC-3» (cambio a propósito, como T-PC1-20).

## Avisos para el orquestador
- Pasan en vacío con los stubs (se vuelven útiles al implementar): `TestAlternarFactura_SinTicket`, `TestRepartidor_EventoViejoNoPublicaFacturacion`, `TestImputarFIFO_AbonoMayorQueLaDeuda`, y varias de `facturaC.test.ts` que piden que NO alterne.
- `TestCobroCC_CP47` exige auditar `COBRO_DIGITAL_MANUAL`: `contabilidad.Acciones()` tiene que incluirla (hoy solo la tiene `pos`). La auditoría tolera acciones repetidas.
- Contratos que fijan las pruebas y no estaban en el plan: `ConFacturacion(c, clave)`, `CuitsParaFacturar`, `NuevoManejadorFacturacion(b, pol, pub, reloj)`, `EsperaPuntoVentaFaltante = 5 min`, payload `CobroCCFacturacionPedida {pago_id}` y `PedidoCobroCC{Medio, CuentaCobroID, MarcaTarjeta, Cuotas, Lote, Cupon}`.
- No se escribió prueba HTTP de `PUT /api/caja/ticket/factura` ni de `POST /api/clientes/{id}/pagos` con medio (el plan solo las cita en el código): pendiente para el desarrollador o la tanda de adaptadores.
