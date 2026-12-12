# Pruebas — T-PC3-11 (F3, tanda 1: backend Go, en rojo)

Solo Go. Sin ARCA ni MP reales (fixtures `fiscaltest`, `falso`, reloj falso, SQLite temporal). No se tocó producción ni frontend.

## Archivos y qué cubren
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `pagos/dominio/facturacion_cobro_test.go` | `TestElegibleRN23`, `TestTransicionesFacturacionCobro`, `TestEmparejar_CobroAFacturarEsCandidato` | RN-23.1–.4, CP-50, 7.4, CP-49 (9′) |
| `fiscal/dominio/politica_cobro_test.go` | `TestDecidirCobroRecibido` | RF-81, RN-16, RN-23.5 |
| `migrations/cobros_facturacion_test.go` | `TestMigracion0031_*` (aplicada, CHECK, índice único vigente, NC de cobro, mezclas, NC de venta igual, base con datos) | RN-23.3, ADR 0044, 12′ |
| `fiscal/servicio/facturacion_cobro_test.go` | `TestAutomaticoUnaFactura_CP48`, pausa, otro ingreso, tope `>=`, tope ilegible, 5 días, reanudar, evento viejo (AD-1), vinculado, manual, rubro (AD-4), descartado, sin PV, `TestCarreraPollerVsCaja_CP49` (200 vueltas) | CP-48/49/50, RN-23.x |
| `fiscal/servicio/nota_credito_cobro_test.go` | `TestNCCobroRecibido_{Total,ParcialYTope,SaldoExactoConNCConCAE,PIN,Bloqueos}` | RF-81, RF-38, RN-21, ADR 0044 |
| `fiscal/adaptadores/sqlite/tope_cobro_recibido_test.go` | `TestFacturadoPorCuit_IncluyeCobrosRecibidos_RN23_6` | RN-23.6, RN-02 |
| `pagos/servicio/facturacion_cobros_test.go` | activar/pausar PIN, rubro, poller publica, manual antes que automático, a mano (vinculado, rubro, estado), No es venta/volver a revisar, CP-49 manual e integrado | RF-81, RN-21, RN-23.3 |
| `pagos/adaptadores/http/facturacion_cobros_test.go` | `TestHTTPCobrosFacturacion_*` | contratos, auditoría, sin secretos |
| `fiscal/adaptadores/http/nota_credito_cobro_test.go` | `TestHTTPNCCobroRecibido` | contrato NC de cobro |

## Rojo observado
- Migraciones: 6 de 7 fallan por aserción/columna inexistente (`no such column: facturar_automatico`, índice único ausente, trigger 0026 rechaza la NC de cobro); `NCDeVentaSigueIgual` pasa (guarda de regresión).
- `fiscal/adaptadores/http` (404 de la ruta) y `fiscal/adaptadores/sqlite` (trigger) compilan y fallan por el motivo correcto.
- No compilan (símbolos faltantes, esperado): `pagos/dominio`, `fiscal/dominio`, `fiscal/servicio`, `pagos/servicio`, `pagos/adaptadores/http`.
- `TestTransicionesFacturacionCobro` pasará apenas compile el paquete (la tabla ya existe): es guarda de regresión.

## Símbolos, rutas y columnas que la implementación debe crear
**Migración `0031_facturacion_cobros_recibidos.sql`:** `cuenta_cobro.facturar_automatico` (0/1, defecto 0), `facturar_desde` (UTC, NULL), `rubro_id` (FK `rubro`); CHECK activo exige desde y rubro; índice único parcial `comprobante_fiscal(cobro_recibido_id) WHERE tipo_cbte = 11 AND estado <> 'Descartado'`; recrear `comprobante_fiscal_nc_alta`: NC de factura de cobro (venta_id NULL) con mismo `cobro_recibido_id`, CUIT/PV/receptor y mismo tope de saldo; NC de venta igual que hoy (sin cobro).

**`pagos/dominio`:** `ConfigFacturacionCuenta{Activo, Desde time.Time, RubroID}`, `MotivoARevisar` (`MotivoNinguno ""`, `MotivoTipo`, `MotivoCuentaApagada`, `MotivoAntesDeActivar`, `MotivoTope`, `MotivoVencido`, `MotivoVinculado`), `LimiteDiasFacturacionCobro = 5`, `ElegibleRN23(cobro, cfg, tope, ahora) (bool, MotivoARevisar)`; `CuentaCobro` suma `FacturarAutomatico bool, FacturarDesde *time.Time, RubroID *int64`; `EmparejarTransferenciaManual` acepta cobros `AFacturar` sin `pago_id` (par, sin cambiar estado); errores `ErrCobroVinculado`, `ErrCobroSinRubro`, `ErrRubroNoHabilitado`, `ErrCobroEstado` (`*Error` datos_invalidos).

**`pagos/servicio`:** `PublicadorEventos`, `ConFacturacionCobros(pub, topeFn func(ctx, q) (dinero.Centavos, error))`, `EventoCobroRecibidoFacturacionPedida`, `ConfigurarFacturacionCobros(ctx, cuentaID, activo, rubroID, pin) (CuentaCobro, sinCambios bool, error)`, `FacturarCobroAMano(ctx, cobroID) error`, `MarcarNoEsVenta`, `VolverARevisarCobro` (ambos `(CobroRecibido, error)`), `AccionFacturacionCobrosCambiada`/`AccionCobroFacturadoManual`/`AccionCobroNoEsVenta` en `Acciones()` (valores `FACTURACION_COBROS_CAMBIADA`, `COBRO_FACTURADO_MANUAL`, `COBRO_NO_ES_VENTA`); el poller publica (misma tx, tras el emparejamiento manual) solo si cuenta activa, tipo facturable, `fecha_pago >= facturar_desde`, sin vínculo y cobro nuevo; `VincularCobroRecibido` conserva `AFacturar`.

**`fiscal/dominio`:** `CobroRecibidoAFacturar{CobroID, CuitCuenta, MontoCentavos}`, `DecidirCobroRecibido`, `ComprobanteAPedir.CobroRecibidoID`, `CierreOmitidoPausa`, `CierreOmitidoCobro` (códigos fijos distintos, quedan en `outbox.ultimo_error`).

**`fiscal/servicio`:** `EventoCobroRecibidoFacturacionPedida` `{cobro_recibido_id, manual, tope_centavos}` registrado en `Registrar`; reglas del manejador en el encabezado de `facturacion_cobro_test.go`; `PedidoNCCobro{PIN, MontoCentavos}`, `ResultadoNCCobro{NCID, MontoCentavos}`, `NotaCreditoCobro(ctx, cobroID, p)`, `AccionNotaCreditoCobro = "NOTA_CREDITO_COBRO"` en `Acciones()`; códigos `cobro_sin_factura`, `nc_por_devolucion`; `InsertarNC` copia `cobro_recibido_id`.

**HTTP:** `PUT /api/cuentas-cobro/{id}/facturacion`, `POST /api/cobros-recibidos/{id}/{facturar|no-es-venta|volver-a-revisar}`, `POST /api/fiscal/cobros-recibidos/{id}/nota-credito`; `GET /api/cobros-recibidos` suma `comprobante` y `motivo_a_revisar`; `GET /api/cuentas-cobro` suma `facturar_automatico`, `facturar_desde`, `rubro_id`. Estados: 403 PIN incorrecto, 400 datos_invalidos, 404 no_existe, 409 transición no permitida / NC pendiente.

## Supuestos a confirmar al implementar
- Un evento sin `tope_centavos` falla cerrado (ARevisar); si el Dueño prefiere otro criterio, se cambia `TestTopeIlegibleFallaCerrado`.
- `fiscal/servicio` `TestVinculadoNoFacturaNiAManoNiSolo` y la carrera simulan el vínculo con un `UPDATE` de `pago_id` (como ADR 0035); el vínculo real vive en pagos.
- Fuera de esta tanda: Vitest y Playwright (tanda de pantalla).
