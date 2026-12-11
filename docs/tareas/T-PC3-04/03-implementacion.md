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

## Backend implementado (dev-backend, 2026-12-11)
Sin commit. Frontend sin tocar. `go vet ./...`, `go tool staticcheck ./...` (y `-tags e2e ./cmd/server`) y `gofmt` limpios; `go test ./...`: 65 paquetes con pruebas en verde, 0 fallas (las pruebas en rojo de las tandas 1 y 2 pasan todas).

### Qué se hizo
- **Migración 0020** (`backend/migrations/0020_imputacion_cc.sql`): `imputacion_cc` de solo agregado (triggers de alta, sin UPDATE/DELETE/REPLACE; mismo cliente, abono < 0 y deuda > 0, Σ por deuda y por abono, `facturable=1` solo PAGO→CARGO, `UNIQUE(abono, cargo)`) e índice único `comprobante_fiscal_c_venta` (`tipo_cbte=11`, `pago_id` y `cobro_recibido_id` NULL, `estado <> 'Descartado'`; las NC no se ven afectadas).
- **fiscal**: `PoliticaDigitales` + `NuevaPolitica` (clave desconocida = error); `ManejadorFacturacion` (`VentaFacturacionPedida`, `CobroCCFacturacionPedida`): lectura previa para decidir `SeguirEn` y recálculo en `Aplicar` (misma tx) que crea `PendienteCAE` y publica `ComprobanteEmisionPedida` por fila; omite lo que ya tiene comprobante en cualquier estado; PV faltante: crea el resto y espera `EsperaPuntoVentaFaltante` (5 min) con `Warn`; `CuitsParaFacturar` (activo, con certificado y PV).
- **contabilidad**: `ValidarCobroCC` con medio/cuenta/tarjeta; `CobrarCuentaCorriente` valida la cuenta (activa y admite el medio), guarda el PAGO manual sin vuelto ni recargo, imputa FIFO (regulariza antes los abonos viejos con `facturable=0`), marca cargos cubiertos `facturado=1`, audita `COBRO_DIGITAL_MANUAL` (ahora también en `contabilidad.Acciones()`) y publica `CobroCCFacturacionPedida {pago_id}` solo si es digital y lo facturable > 0. Puertos nuevos en el repositorio (`imputaciones.go`). Cargo de fiado con C nace `facturado=1` (`PedidoCobroVentaTx.FacturarManual`).
- **pos**: `Venta.MarcarFactura`, `AlternarFactura`, `ConFacturacion`, `CUITFactura` en el cobro (validado en la lectura previa, antes de la terminal, y otra vez en la tx), payload de `VentaConfirmada` con `politica` y `cuit_factura`; el repartidor publica `VentaFacturacionPedida` sin ventana y solo si trae `politica`; adaptador `pos/adaptadores/fiscal`.
- **HTTP**: `PUT /api/caja/ticket/factura` → `{venta, cuits:[{cuit, razon_social}]}`; `cuit_factura` en `POST /api/caja/ticket/cobrar`; `POST /api/clientes/{id}/pagos` acepta `medio`, `cuenta_cobro_id`, `marca_tarjeta`, `cuotas`, `lote`, `cupon` y devuelve `cuenta_cobro_id` y `aprobado_manual` en el pago.
- **cmd/server**: `NuevaPolitica(features.PoliticaFacturacion)` (vacío = `digitales`; otro valor corta el arranque), `ConFacturacion` y registro del manejador fiscal en la cola. `config/features.json` ya traía la clave: sin cambios.
- **Pruebas HTTP agregadas**: `pos/adaptadores/http/factura_test.go` (4: enciende/apaga, errores y sesión/Origin, `cuit_factura`, cobro abierto), `contabilidad/adaptadores/http/cobro_cc_digital_test.go` (4: QR CP-47, sin medio = efectivo, tarjeta con `cupon_repetido`, datos inválidos). Se agregó la opción `conAPICuitsFacturables` a `cobro_test.go` (solo suma, no cambia lo existente).

### Desvíos del plan
1. **SQL del manejador fiscal dentro de `fiscal/servicio`** (no en `adaptadores/sqlite/facturacion.go`): `NuevoManejadorFacturacion(b, pol, pub, reloj)` no recibe repositorio (contrato de las pruebas). Usa `db.Ejecutor` como el resto del servicio.
2. **Cambios a pruebas existentes (a propósito)**: `migrations/esquema_test.go` suma `imputacion_cc` a la lista de tablas; `migrations/comprobante_fiscal_test.go`, subprueba «sin pago (efectivo con C) puede haber varias»: la 2.ª C pasa a otra venta, porque el índice único de la 0020 (decisión del plan) hace una C por venta.
3. `Aplicar` devuelve error (reintento del outbox) si entre la lectura y el cierre un CUIT pierde el PV y antes no esperaba: evita cerrar el evento sin crear el comprobante.
4. Evento `VentaConfirmada` con `politica` pero sin `confirmada_en`: publica la facturación (no tiene ventana) y sigue sin cajón ni impresión.
5. Un comprobante `C` sin `cuit_factura` (cobro integrado con C, que no pasa por `CobrarTicket`) no se crea y queda un `Warn`: no hay CUIT que asignar.
6. Respuesta de `PUT .../factura` usa la clave `venta` (como fijan las pruebas de Vitest), no `ticket`.

### Pendiente
- Frontend (tecla C, botón, selector de CUIT, `ModalCobroCC` con medio) y Playwright `facturacion.spec.ts` sin correr.
- ADR 0040, propuesta 0029, `CHANGELOG.md`, línea en `CLAUDE.md` y `docs/ideas.md` (plan): no se tocaron.
- `confirmarIntegrado` (cobro 100 % integrado con C) no resuelve CUIT: ver desvío 5; revisar en F4 si hace falta.

## Frontend implementado (dev-frontend, 2026-12-11)
Sin commit. `make lint` limpio (eslint, svelte-check 0 errores/0 avisos, vet, staticcheck). `make test`: Vitest 54 archivos / 1.729 pruebas en verde (incluye `facturaC.test.ts` y `facturacion.test.ts`) y Go en verde. Playwright: `facturacion.spec.ts` 3/3; `caja-clientes.spec.ts` + `caja-cobro.spec.ts` 11/11 (tras ajustar una aserción). La suite e2e completa no terminó en 10 min: queda para F4 (`make test-e2e`).

### Archivos
- `lib/cobro.ts` (`necesitaCuitFactura`), `lib/ticket.ts` (`alternarFactura`, `cuit_factura`, `facturar_manual`), `lib/clientesApi.ts` (`registrarPago` con medio/cuenta/tarjeta, validación local).
- `stores/ticket.svelte.ts`: `alternarFactura(facturar?)` y `cuitsFactura`.
- `teclado/{acciones,caja}.ts`: `alternar_factura` (C solo en Escaneo, con turno); la ayuda H la muestra habilitada (viene de `config/atajos.json`, sin cambios).
- `views/CajaPC.svelte`: botón `boton-factura` (≥44 px, `aria-pressed`), marca `ticket-factura-marca`, recarga de cuentas al abrir Alt+W y de CUIT al abrir el cobro si la marca sigue tras recargar.
- `components/ModalCobro.svelte`: `selector-cuit-factura` solo si `necesitaCuitFactura` (con C, parte efectivo/fiado y más de un CUIT apto); manda `cuit_factura`.
- `components/ModalCobroCC.svelte`: `cc-medio`, `cc-cuenta`, datos de tarjeta; botón «Cobrar deuda (Enter)».

### Cambios a pruebas existentes (a propósito)
`teclado/caja.test.ts` (C sale de «no disponible» y entra en las implementadas), `e2e/caja-cobro.spec.ts` (ayuda H: C ya habilitada), `e2e/facturacion.spec.ts` (bug de fixture: mismo EAN para tickets de distinto importe, ahora un código por importe; y selección de cliente con `getByLabel('Cliente').selectOption`, porque un `<option>` no es clickeable).

### Dudas / avisos
1. El botón del modal Alt+W pasó de «Confirmar cobro (Enter)» a «Cobrar deuda (Enter)» (lo exige el e2e); el e2e viejo usa Enter y no se ve afectado.
2. Con medio digital Manual el modal se cierra solo al cobrar (sin pantalla de resumen, que sigue para efectivo): lo exige el e2e (`toHaveCount(0)`).
3. Alt+W no pide PIN si es Cajero (el plan lo difiere a PC-4).
4. El selector de CUIT no está cubierto por e2e (la semilla tiene un solo CUIT apto) ni por Vitest de componente; solo `necesitaCuitFactura`.
5. `confirmarIntegrado` (cobro 100 % integrado con C) no manda `cuit_factura`: ver desvío 5 del backend.
