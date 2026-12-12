# T-PC3-11 — pruebas de frontend (F3 tanda 1)

Archivos: `frontend/src/lib/cobrosFacturacion.test.ts` (Vitest, lógica pura) y `frontend/e2e/cobros-recibidos-facturacion.spec.ts` (3 tests Playwright: CP-48, CP-50, No es venta + NC).
Rojo esperado: el módulo `cobrosFacturacion.ts` no existe; la UI y los endpoints tampoco.

## Módulo nuevo `frontend/src/lib/cobrosFacturacion.ts`
- Tipos: `ComprobanteCobro {id, estado: EstadoComprobante, numero|null, montoCentavos, cobroRecibidoId|null}`; `MotivoARevisar = 'MONTO_DESDE_TOPE'|'MAS_DE_5_DIAS'|'RUBRO_NO_HABILITADO'|...`; `CobroConFactura {id, estado, pagoId|null, comprobante|null, motivoARevisar|null, ncPendiente?}`; `CuentaFacturacion {facturarAutomatico, facturarDesde|null, rubroId|null, pausada}`.
- `comprobanteCobroDeJSON(o)` (snake_case: `id, estado, numero, monto_centavos, cobro_recibido_id`; null si no hay; lanza ante estado desconocido o importe no entero), `motivoARevisarDeJSON(v)` (null si desconocido), `etiquetaMotivoARevisar(m)`.
- `etiquetaFiscalCobro(cobro)`: null | «Factura C N° 12» | «Factura en trámite» | «Factura rechazada por ARCA» | «Factura descartada: revisar a mano» | «… · con nota de crédito parcial» | «… · anulada con nota de crédito».
- `accionesCobro(cobro, {rubroId}) -> {facturar, noEsVenta, volverARevisar, notaCredito, aviso}`: facturar/No es venta solo Recibido|ARevisar sin `pagoId`, sin comprobante y (facturar) con rubro; Volver a revisar solo NoEsVenta; NC solo con comprobante FacturadaCAE|ConNCParcial, `cobroRecibidoId === cobro.id` y sin `ncPendiente`; si la factura es de la venta, `aviso` menciona «devolución». La pausa no cambia nada (hueco 11).
- `estadoFacturacionCuenta(c) -> 'APAGADA'|'ACTIVA'|'PAUSADA'`; `accionesCuenta(c) -> {activar, pausar, reanudar}`.
- `crearClienteCobrosFacturacion(api)`: `configurarFacturacion(id,{activo,rubroId,pin})` PUT `/api/cuentas-cobro/{id}/facturacion {activo,rubro_id,pin}`; `facturar|noEsVenta|volverARevisar(id)` POST sin cuerpo; `notaCredito(id,{montoCentavos?,pin})` POST `/api/fiscal/cobros-recibidos/{id}/nota-credito {monto_centavos?,pin}` (rechaza montos no enteros).
- `GET /api/cobros-recibidos`: cada cobro suma `comprobante` (objeto o null) y `motivo_a_revisar`; la cuenta suma `facturar_automatico, facturar_desde, rubro_id, pausada`.

## data-testid y textos de la UI
- Configuración (fila de cuenta): checkbox «Facturar automáticamente», select «Rubro de facturación», botones «Guardar facturación», «Pausar facturación», «Reanudar facturación» (todos con modal «PIN del Dueño»), `facturacion-estado` = Apagada | Activa | Pausada.
- Cobros recibidos (`fila-cobro-recibido`): `cobro-factura-estado`, `boton-facturar-cobro`, `boton-no-es-venta`, `boton-volver-a-revisar`, `boton-nc-cobro` (pide PIN; sin monto = NC total), `cobro-motivo-revisar`, `cobro-aviso-rubro` (cuenta sin rubro). Los botones no permitidos no se renderizan. La fila NoEsVenta muestra «No es venta».

## Supuestos a confirmar con backend
1. El falso de MP emite `fecha_pago` de «ahora» para `-recibidos-<n>` (si no, no pasa `facturar_desde`).
2. `PUT .../facturacion` con `activo:false` y `rubro_id` = pausa/apagado; la cuenta se considera Pausada cuando `facturar_automatico` es true y `pausada` true (la forma exacta la define el backend; ajustar `CuentaFacturacion` y el spec si difiere).
3. El spec usa CUIT_FACTURABLE (`20300000011`) con `prepararCuitFacturable`; el token `-recibidos-3` trae $3.500/$1.200/$800 como los otros.
