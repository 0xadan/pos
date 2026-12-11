# Implementación — T-PC3-05

## Tanda 1 — pruebas de dominio (QA) — en rojo
Paquete `backend/internal/fiscal/dominio` (`go test .`): compila; fallan por aserción contra stubs.

| Archivo | Pruebas | Cubre | Rojo |
| :--- | :--- | :--- | :--- |
| `rubros_test.go` | `TestHabilitaRubros_CP28` (6 casos) | RF-54, CP-28, dec. 2, 3 | stub devuelve (false, nil) |
| `receptor_test.go` | `TestExigeIdentificacion_CP08`, `TestValidarReceptor_RN11` (19 casos) | RN-09, CP-08, RN-11, dec. 7 | stubs: false / nil |
| `politica_receptor_test.go` | `_ReceptorAplicado`, `_SinReceptorSobreTope_NoCrea` (Warn con venta_id y pago_id), `_SinLoggerNoPanica`, `_TopeCero_ConReceptor`; `_EventoViejo99` y `_BajoElTope_SinReceptor_Anonimo` ya pasan (regresión) | RN-09, dec. 12, 16 | `Decidir` aún no usa Receptor/Tope |

### Stubs mínimos (dev-backend los llena)
- `stubs_t_pc3_05.go` (borrar al implementar): `HabilitaRubros(habilitados, delTicket []int64) (ok bool, faltantes []int64)` (rubro 0 = sin rubro, se ignora), `ExigeIdentificacion(monto, tope dinero.Centavos) bool`, `ValidarReceptor(r Receptor, condiciones []int) error` (nil o vacío = respaldo {1,4,5,6}; documento guardado sin guiones).
- `politica.go` (campos agregados, sin lógica): `VentaAFacturar.Receptor *Receptor` y `.TopeCentavos *int64`; `PoliticaDigitales.Log *slog.Logger` (nil = sin log).
- Contrato que fijan las pruebas: tope nil = 99/"0"/5 siempre; tope 0 = aplica receptor si hay, nunca omite; monto ≥ tope sin receptor = no crea ese comprobante (Warn `venta_id`, `pago_id`, sin documento) y crea los demás; la `C` también lleva el receptor.
- Pendiente de otras tandas: Vitest `lib/cobro.test.ts` (tanda de pantalla).

## Tanda 1 — dominio (dev-backend) — verde
`go test ./internal/fiscal/...` y `go vet` en verde; `stubs_t_pc3_05.go` borrado.
- `rubros.go`: `HabilitaRubros` (sin habilitados = todos; rubro 0 ignorado; faltantes sin repetir).
- `receptor.go`: `ExigeIdentificacion` (≥, tope 0 = nunca); `ValidarReceptor` (DNI 7–8 dígitos; CUIT/CUIL 11 sin guiones con DV vía `shared/cuit`; condición en caché o respaldo {1,4,5,6}; 1/4/6 exigen doc 80).
- `politica.go`: `receptorVenta` (tope nil = 99/"0"/5; receptor de la venta si hay; sin receptor y ≥ tope = no se crea y `Warn` con `venta_id`, `pago_id`).
- Rojo→verde: `_ReceptorAplicado`, `_SinReceptorSobreTope_*`, `_TopeCero_ConReceptor`, `TestHabilitaRubros_CP28`, `TestExigeIdentificacion_CP08`, `TestValidarReceptor_RN11`.
- Desvíos: ninguno.

## Tanda 2a — pruebas de integración (QA) — en rojo
`go test ./migrations -run TestMigracion0021` y `go test ./internal/pos/servicio -run 'TestAperturaCobro|TestPagoAsincrono_NoRevalida'`: compilan; fallan por aserción o por tabla/columna inexistente (la 0021 la crea dev-backend).

| Archivo | Pruebas | Cubre | Rojo |
| :--- | :--- | :--- | :--- |
| `migrations/cuit_rubro_receptor_test.go` | `TestMigracion0021_*` (6): PK/FK/rubro de baja, caché de condiciones, receptor todo o nada, `EsperandoPago` NULL→valor, `Confirmada` inmutable, tope congelado | RN-09, RN-11, dec. 7, 11, 12 | `no such table cuit_rubro` / `no such column receptor_*` |
| `pos/servicio/apertura_cobro_test.go` | `_CP28_RubroNoHabilitado` (5 medios × 4), `_CP08_TopeIdentificacion` (5 medios + tope−1, tope 0, inválidos), `_TopePorComprobante` (2 QR; tarjeta Manual y Point con recargo), `_EfectivoSinC_IgnoraReceptor`, `_C_EfectivoYFiado` (neto de vuelto, 6M+5M, mixto QR+C), `_Reabrir` (pisa, igual, `receptor_fijado`, NULL→valor), `_CondicionFijadaFueraDeCache`, `_Offline`, `_TopeCongelado`, `TestPagoAsincrono_NoRevalida` (QR y Point) | CP-08, CP-28, RF-54, RN-04, RN-09, RN-16, dec. 5, 6, 8, 11, 12, 18, 19 | `error = <nil>; quiero rubro_no_habilitado / falta_receptor / receptor_fijado`; `tope_centavos` ausente del evento; `no such column receptor_*` |
| mismo | `_QRPasadoAManual_NoSumaALaC` (3.ª consulta a) | dec. 5 | ya pasa (guarda de regresión) |

### Stubs mínimos (dev-backend los llena y borra `stubs_t_pc3_05_2a.go`)
- `ReceptorPedido{DocTipo, DocNro, CondicionIVA}`; `Receptor *ReceptorPedido` y `ConfirmoRubro bool` agregados a `CobrarPedido`, `PedidoCobroQR`, `PedidoCobroPoint`, `PedidoCobroTransferencia`; `(*Servicio).ConTopeReceptor(func() dinero.Centavos)` (no-op).
- El fake `fiscalApertura` implementa además `RubrosHabilitados(ctx, q, cuit) ([]int64, error)` y `CondicionesIVA(ctx, q) ([]int, error)`: al ampliar `CuitsFacturables`, `cuitsFalsos` (`factura_manual_test.go`) necesita esos dos métodos.
- Códigos: `rubro_no_habilitado`, `falta_receptor`, `receptor_fijado`. Tope congelado: `venta.receptor_tope_centavos`; `VentaConfirmada.tope_centavos` presente aunque sea 0.
- Pendientes de otras tandas: `PrecargaInvalida` (dec. 10, es de la API `aptitud-cobro`), `TestFacturacion_*`, refresco de condiciones, rubros por HTTP, Repartidor.

## Tanda 2a — integración (dev-backend) — verde salvo 1 prueba
`go test ./...` y `go vet ./...` del backend: todo en verde menos `TestMigracion0021_TopeCongelado_Inmutable_Dec12` (ver abajo). `stubs_t_pc3_05_2a.go` borrado.
- `0021_cuit_rubro_receptor.sql`: `cuit_rubro`, `arca_condicion_iva`, 4 columnas `receptor_*` en `venta`; triggers de forma (todo o nada, DNI/CUIT/CUIL), de estado (EnCurso pisa/borra; EsperandoPago solo NULL→valor; otros fijo) y de tope (NULL→valor una vez, 0 es valor).
- `pos/servicio/validacion_fiscal.go`: `evaluarApertura` (rubros → tope congelado → receptor) y `validarYGuardarApertura`, en la misma tx y antes de intento/estado/MP. `CobrarTicket` evalúa también en la lectura previa (antes de la terminal de tarjeta). Comprobantes: un tramo digital (con recargo) por cuenta + la `C` (efectivo neto + fiado).
- Puerto `CuitsFacturables` + `RubrosHabilitados`/`CondicionesIVA`; repo suma `LeerReceptorVenta`/`GuardarReceptorVenta`; `tope_centavos *int64` en `VentaConfirmada` y en el payload de facturación (solo la definición). Códigos `rubro_no_habilitado`, `falta_receptor`, `receptor_fijado`.
### Desvíos
- Prueba `TestMigracion0021_TopeCongelado_Inmutable_Dec12` (QA): inserta dos ventas `EnCurso` en la misma caja y `venta_sin_reemplazo` (0006) lo rechaza. Con la segunda en `EsperandoPago` la prueba pasa entera (verificado local, sin cambiarla). Hay que corregirla.
- Dec. 11 afinada: en `EnCurso`, sin receptor nuevo, el guardado se conserva solo si algún comprobante llega al tope (caso `QRPasadoAManual`); si no hace falta se borra.
- Se actualizaron `esquema_test.go` y `ventas_test.go` (tablas y columnas nuevas) y los falsos `cuitsFalsos` (vacío = todos / respaldo).
- `adaptadores/fiscal` lee `cuit_rubro` y `arca_condicion_iva` directo (provisorio para compilar); la 2b lo pasa a `fiscal/servicio`.
- `Repartidor` no propaga `tope_centavos` y `ConTopeReceptor` no está conectado en `main.go` (sin tope en producción hasta 2b).
- Quedan para 2b: `PrecargaInvalida` (API `aptitud-cobro`), `TestFacturacion_*`, refresco de condiciones, rubros por HTTP, Repartidor.
