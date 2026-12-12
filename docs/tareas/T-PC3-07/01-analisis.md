# Análisis — T-PC3-07 Nota de Crédito total y parcial

## Tarea (del plan)
> Una NC por comprobante en devolución total; parcial sobre el comprobante elegido, sin superar su monto (RF-38). Acepta: CP-11.

Marcas: ninguna. Riesgo alto (fiscal, estados, outbox).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-38 | NC C en 1 clic, total o parcial, asociada al comprobante del pago devuelto; el operador elige si hay varios; monto <= comprobante | total |
| CU-02 alt. NC | Total: una NC (tipo 13) por comprobante con `CbtesAsoc`; parcial: sobre el comprobante elegido | total |
| 7.4 comprobante | `FacturadaCAE`->`ConNCParcial`->`AnuladaConNC`; trigger 0019 ya admite el grafo | total |
| 7.4 venta | Venta con comprobante `PendienteCAE` no se devuelve hasta CAE o descarte; devolver venta facturada genera las NC | bloqueo + NC (el "descarte" es de T-PC3-08) |
| RN-04 | Un comprobante por pago; la NC cubre el comprobante del pago devuelto | total |
| RN-10 | Cola por CUIT+PV (serie tipo 13 propia); consultar antes de reintentar | reusa `Emisor` (ADR 0039) |
| RN-11 | `CondicionIVAReceptorId` en todo `FECAESolicitar`, también en la NC | total |
| RN-16 | CUIT de la NC = el del comprobante original | total |
| RN-19 | NC `PendienteCAE`: alerta 24 h, tope de 5 días | solo reusar; contingencia = T-PC3-08 |
| RN-21 | Devolución pide PIN del Dueño y audita | respetar (ver hueco 4) |
| RN-01/02 | Facturado = Facturas − NC con CAE (12 meses) | solo dejar el dato; vista = T-PC3-09 |
| RF-33/RN-22 | Devolución ya existente (efectivo/fiado, PIN, motivo) | se extiende, no se rehace |

### Escenarios de la etapa en curso
- No hay Gherkin `@PC-3` de NC ni de devolución de venta facturada (verificado por búsqueda). Se verifica contra CP-11 y CU-02 (alternativo NC). HU-17 (`@PC-1`) sigue verde.

### Casos de prueba del criterio *Acepta*
- CP-11 — Venta con CAE: NC C con comprobante asociado; acumulado descontado.

### Reglas de CLAUDE.md que aplican
- Centavos int64; NC nunca por encima del monto del comprobante menos NC previas.
- Idempotencia ARCA: número guardado antes de `FECAESolicitar`, `FECompConsultar` antes de reintentar; nunca ARCA en la transacción de la devolución (outbox, manejador idempotente al menos una vez).
- Un número en vuelo por CUIT+PV+tipo (ADR 0039); tablas de registro de solo agregado.
- RN-21 PIN y auditoría; pruebas solo con homologación o falsos; sin secretos ni documento del cliente en logs/auditoría.
- Interfaz gráfica (ADR 0028): botón visible en `Alt+T`; tecla/ayuda `H` actualizada; CHANGELOG.

## Qué existe hoy (que la tarea extiende)
- Migración `backend/migrations/0019_comprobante_fiscal.sql`: ya tiene `tipo_cbte IN (11,13)`, `cbte_asociado_id`, estados `ConNCParcial`/`AnuladaConNC` y triggers de transición; `pago_id` NULL en NC; índice `UNIQUE(venta_id)` de la `C` filtra por tipo 11.
- `backend/internal/fiscal/dominio/wsfe.go`: `SolicitudCAE.Validar` rechaza todo `CbteTipo != 11` (`ErrTipoNoSoportado`); sin `CbtesAsoc` en la solicitud ni en el XML (`fiscal/adaptadores/wsfe/cliente.go`).
- `fiscal/servicio/emision.go` (`Emisor.Emitir`), `facturacion.go`/`manejador.go` (eventos `VentaFacturacionPedida`, `CobroCCFacturacionPedida`); `fiscal/adaptadores/http/rutas.go` (`/api/fiscal/comprobantes`, entrega).
- Devolución: `backend/internal/pos/servicio/devolucion.go` (`RegistrarDevolucion`, PIN, `DEVOLUCION_REGISTRADA`, tramos por medio efectivo/fiado), `pos/dominio/devolucion.go`, ruta `POST /api/ventas/{id}/devoluciones`. Hoy NO mira comprobantes: una venta facturada se devuelve sin NC (ADR 0040 pto. 2; nota de T-PC3-04).
- Frontend: `ModalConsultarVentas.svelte`, `ComprobantesVenta.svelte`, `lib/comprobantesApi.ts`.

## Fuera de alcance (y quién lo hace)
- Estados de revisión, contingencia, `Descartado`, destrabar serie bloqueada, "A revisar" -> T-PC3-08.
- Tope anual, proyección, "acumulado" visible por CUIT -> T-PC3-09.
- NC de cobros recibidos sin venta ("No es venta", RN-21 fila NC cobro recibido) -> T-PC3-11.
- Exportación facturas − NC y conciliación (RF-48, RF-89) -> T-PC5-08.
- Devolución de dinero digital por Mercado Pago (reembolso por API): no está en el plan de PC-3; ver hueco 3.

## Dependencias
- Usa: T-PC3-02/03 (cliente WSFE, `Emisor`), T-PC3-04 (política por pago, `C`), T-PC3-05 (receptor), T-PC3-06 (impresión/entrega), T-PC1-19 (devolución).
- Deja preparado: T-PC3-08, T-PC3-09 (NC con CAE descuentan), T-PC3-11, T-PC5-08.

## Huecos y preguntas
| # | Pregunta | Opciones | Conservadora | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Qué dispara la NC: ¿la devolución existente (automática) o acción aparte? | a) `RegistrarDevolucion` emite NC solo de lo facturado (evento al outbox) b) botón "NC" separado en `Alt+T` c) ambos | a)+botón en `Alt+T` que invoca la misma devolución (1 clic, RF-38; maestro 7.4 dice "una devolución de venta facturada genera las NC") | sí |
| 2 | NC parcial: ¿por monto o por ítems? RF-38 solo limita el monto | a) devolución por ítems existente; la NC toma el monto devuelto de ese pago b) monto libre <= saldo del comprobante | a) el monto sale de la devolución (sin ítems en ARCA, WSFEv1 va sin detalle); tope = monto − NC previas | sí |
| 3 | Devolución parcial que toca varios medios/pagos: ¿cómo se reparte entre comprobantes? "El operador elige" cuando hay varios | a) el operador elige el comprobante y el monto b) reparto automático por medio devuelto c) exigir que cada devolución sea de un solo pago facturado | a) elegir; y si el medio devuelto es efectivo/fiado y existe `C`, la NC va contra la `C` | sí |
| 4 | Devolver efectivo/fiado cuando NO hay `C` (no facturado): ¿sin NC? ¿y la parte digital (pago MP/transferencia)? ¿hoy se puede devolver dinero digital? | a) sin comprobante no hay NC; digital solo se registra (fuera de alcance reembolso MP) b) bloquear devolución digital c) reembolso MP ya | a); confirmar que `disponiblePorMedio` solo da efectivo/fiado | sí (alcance) |
| 5 | Venta con comprobante `PendienteCAE`/`RechazadaARCA`: bloquear devolución (7.4) | a) bloquear con mensaje (descarte llega en T-PC3-08) b) permitir | a) bloquear `PendienteCAE`; `RechazadaARCA` sin número: bloquear hasta T-PC3-08 | no |
| 6 | Si la NC queda `PendienteCAE`/incierta (ARCA caído): ¿la devolución de dinero se confirma igual? | a) sí, la devolución es offline-first y la NC va por outbox con reintento b) esperar CAE | a) (RNF offline; igual a la factura, que no frena la venta) | no |
| 7 | PIN/auditoría: ¿la NC pide PIN aparte? RN-21 lista "NC de un cobro recibido" con PIN, no la de venta | a) PIN único de la devolución cubre la NC; audita `NC_EMITIDA` (sin PIN extra) b) PIN extra | a) y auditar NC con ids, monto y CAE, sin documento | no |
| 8 | Receptor y condición IVA de la NC | a) copiar DNI/condición IVA del comprobante original b) Consumidor Final | a) copiar del original; `CbtesAsoc` (tipo 11, PV, nro, CUIT emisor) obligatorio | no |
| 9 | Fecha y numeración de la NC | a) fecha de emisión, serie tipo 13 propia por CUIT+PV con el flujo de ADR 0039 | a) | no |
| 10 | Impresión y entrega de la NC (11.1 no describe la NC) | a) imprimir al emitir con layout de factura con leyenda "NOTA DE CRÉDITO C" y QR; entrega como RF-55 b) solo guardar, imprimir desde `Alt+T` c) nada | b) guardar y reimprimir/entregar desde `Alt+T`; sin cajón (necesita aprobación si 11.1 se amplía) | no |
| 11 | NC del cobro de cuenta `Alt+W` (comprobante con `cobro_cc`/`pago_id` sin venta) | a) fuera: se anula con T-PC3-08/11 b) NC desde el movimiento | a) fuera de alcance; el `CbtesAsoc` funciona igual si T-PC3-11 la pide | no |
| 12 | "Acumulado descontado" de CP-11 antes de T-PC3-09 | a) mostrar en `Alt+T`/comprobante "NC acumuladas" y saldo; el tope anual en T-PC3-09 b) nada | a) por comprobante (monto, NC emitidas, saldo) | no |
| 13 | NC rechazada por ARCA (p. ej. CbtesAsoc inválido) | a) `RechazadaARCA` con mensaje y queda con la devolución hecha b) revertir devolución | a); la corrección es de T-PC3-08 | no |

## Riesgos
- Duplicar NC por reintento del outbox: clave de idempotencia por (devolución, comprobante) con `UNIQUE`.
- Superar el monto con NC concurrentes: validar y reservar el saldo en la misma transacción.
- Cambios al maestro (11.1 para NC, fila RN-21 de NC de venta): proponer, no editar.
