# Plan — T-PC3-04 Política de facturación por pago

Estado: **aprobado** por el Dueño delegado (2.ª consulta, 2026-12-11). Aplica las decisiones 1–8 de `ESTADO.md`; después de F4 se corrigió según `04-revision.md` (desvíos y límites en ADR 0040)

## Resumen (lo que ve el Dueño)
Cada pago con Transferencia, QR o Tarjeta crea su Factura C pendiente, por su monto (con recargo) y con el CUIT de la cuenta que cobró. El efectivo y el fiado salen en ticket no fiscal. Con `C`, o con el botón «Factura» de la caja, la parte en efectivo (sin el vuelto) o fiado se factura aparte como Consumidor Final. `Alt+W` cobra deuda también por Transferencia, QR o Tarjeta en modo Manual: el cobro se reparte por FIFO y se factura solo lo que cubre cargos no facturados. La emisión a ARCA sigue siendo la de T-PC3-03. Las ventas viejas no se facturan. Se prueba con ARCA falso: CP-07, CP-35, CP-47 y los escenarios de HU-08.

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0020_imputacion_cc.sql` | N | Tabla `imputacion_cc` (solo agregado) e índice único + trigger de alta del comprobante `C` por venta (`pago_id` NULL) |
| `backend/migrations/imputacion_cc_test.go` | N | Restricciones y triggers de 0020 |
| `backend/internal/fiscal/dominio/politica.go` | N | Strategy `PoliticaFacturacion`; `PoliticaDigitales` (RN-01); `NuevaPolitica(clave)`; receptor CF 99/"0"/5 |
| `backend/internal/fiscal/dominio/politica_test.go` | N | Tabla: medios, mixtos, `C`, vuelto, recargo, CC |
| `backend/internal/fiscal/servicio/facturacion.go` | N | `ManejadorFacturacion` de `VentaFacturacionPedida` y `CobroCCFacturacionPedida` |
| `backend/internal/fiscal/servicio/facturacion_test.go` | N | Integración con SQLite temporal y outbox |
| `backend/internal/fiscal/adaptadores/sqlite/facturacion.go` | N | Lee pagos/cuenta/PV/imputado; existe-comprobante; alta `PendienteCAE`; CUIT aptos para `C` |
| `backend/internal/fiscal/servicio/cuits.go` | M | `CuitsParaFacturar` (activos con certificado y PV) |
| `backend/internal/fiscal/fiscaltest/fiscaltest.go` | M | Fixture: venta con pagos mixtos, cuentas en dos CUIT, cliente con cargos |
| `backend/internal/pos/dominio/ticket.go` (+test) | M | `Venta.MarcarFactura(bool)`: solo `EnCurso` sin tramos ni cobro abierto |
| `backend/internal/pos/servicio/factura_manual.go` (+test) | N | `AlternarFactura`; puerto `CuitsFacturables` |
| `backend/internal/pos/adaptadores/fiscal/adaptador.go` | N | Adaptador del puerto sobre `fiscal/servicio` |
| `backend/internal/pos/servicio/cobro.go` | M | `CobrarPedido.CUITFactura`; validación de `C`; payload con `politica` y `cuit_factura`; `FacturarManual` a contabilidad |
| `backend/internal/pos/servicio/cobro_parcial.go` | M | Payload con `politica` |
| `backend/internal/pos/servicio/{eventos,repartidor}.go` (+test) | M | Evento derivado `VentaFacturacionPedida` (sin ventana, solo con `politica`) |
| `backend/internal/pos/adaptadores/{http/rutas,http/ticket,sqlite/repositorio}.go` | M | `PUT /api/caja/ticket/factura`; `cuit_factura` en cobrar; UPDATE `facturar_manual` |
| `backend/internal/contabilidad/dominio/imputacion.go` (+test) | N | FIFO puro: deudas × abonos → imputaciones, `facturable`, cargos cubiertos |
| `backend/internal/contabilidad/dominio/clientes.go` (+test) | M | `PedidoCobroCC` con medio, cuenta y datos de tarjeta; `PedidoCobroVentaTx.FacturarManual` |
| `backend/internal/contabilidad/servicio/{clientes,eventos}.go` (+test) | M | `Alt+W` digital Manual; imputación en la tx; evento `CobroCCFacturacionPedida`; cargo con `C` nace `facturado=1` |
| `backend/internal/contabilidad/adaptadores/sqlite/imputaciones.go` (+test) | N | Deudas con saldo, abonos con remanente, alta de imputación, marcar facturado, cuenta de cobro (solo lectura) |
| `backend/internal/contabilidad/adaptadores/http/clientes.go` | M | `POST /api/clientes/{id}/pagos` acepta `medio`, `cuenta_cobro_id`, tarjeta (por defecto EFECTIVO) |
| `backend/cmd/server/main.go` | M | `NuevaPolitica(flags.PoliticaFacturacion)` (valor desconocido = no arranca); registro del manejador fiscal |
| `frontend/src/teclado/{acciones,caja}.ts` (+tests, `mapa.test.ts`) | M | Habilita `alternar_factura` (`C`, solo Escaneo); sale de «Desde PC-3» en `H` |
| `frontend/src/views/CajaPC.svelte` | M | Acción `C`, botón «Ticket / Factura» visible e indicador en el ticket (ADR 0028) |
| `frontend/src/lib/{cajaApi,ticket,cobro}.ts` (+tests) | M | `alternarFactura`, `facturarManual`, `cuitFactura`; `necesitaCuitFactura()` puro |
| `frontend/src/components/ModalCobro.svelte` | M | Selector de CUIT para la parte efectivo/fiado con `C` y varios CUIT aptos |
| `frontend/src/components/ModalCobroCC.svelte`, `lib/clientesApi.ts` (+test) | M | Medio (Efectivo/Transferencia/QR/Tarjeta), cuenta y datos de tarjeta |
| `frontend/e2e/facturacion.spec.ts` | N | `C` + cobro mixto; `Alt+W` QR Manual |
| `docs/decisiones/0040-politica-facturacion-imputacion-fifo.md` | N | ADR |
| `docs/propuestas/0029-imputacion-cc.md` | N | Propuesta: `IMPUTACION_CC` en 7.2 (no se edita el maestro) |
| `docs/ideas.md`, `CHANGELOG.md` | M | QR/Point en vivo en `Alt+W` (dec. 1); línea visible |

## Diseño
- **Módulos.** `fiscal` decide y crea comprobantes. `pos` y `contabilidad` solo publican eventos y no importan `fiscal`; `pos` consulta los CUIT aptos por un puerto. `shared/outbox` no cambia.
- **Strategy (dec. 5).** `PoliticaFacturacion.Decidir(VentaAFacturar) []ComprobanteAPedir` y `DecidirCC(PagoCC, imputadoFacturable) *ComprobanteAPedir`. Una sola implementación, `PoliticaDigitales`, con la clave `politica_facturacion: "digitales"` (ya en `config/features.json`). Otro valor no arranca. Sin pantalla.
  - TRANSFERENCIA, QR o TARJETA dan un comprobante por pago: `pago_id`, CUIT `cuenta_cobro.cuit` del pago (RN-16, nunca el sugerido) y `pago.monto_centavos` (ya trae el recargo por tramo, RN-04).
  - EFECTIVO/FIADO sin `C` no se factura. Con `C` va un comprobante aparte con `pago_id` NULL (7.2), monto = Σ efectivo (`monto_centavos`, ya neto de vuelto) + Σ fiado, y `cuit_factura` (dec. 4).
  - Receptor siempre 99/"0"/`arca_condicion_iva_receptor_default` (5) (dec. 4 y 7). El contrato `ComprobanteAPedir.Receptor` queda listo para T-PC3-05.
  - Un pago vinculado a un `cobro_recibido` que ya tiene comprobante no anulado no se factura (RN-23.3, defensa para T-PC3-11).
- **Eventos y manejadores (al menos una vez, idempotentes).**
  - `VentaConfirmada` suma `politica` y `cuit_factura` en `cobro.go` y `cobro_parcial.go`. El repartidor publica `VentaFacturacionPedida {venta_id, politica, facturar_manual, cuit_factura}` en su `Aplicar`, en la misma tx que los derivados físicos y **sin ventana**, **solo si el evento trae `politica`**.
  - **Eventos viejos:** un `VentaConfirmada` sin `politica` (ya procesado, o pendiente al actualizar) no factura nunca. Lo mismo un abono de CC anterior a 0020: no publica nada y se imputa con `facturable=0`.
  - `ManejadorFacturacion` (fiscal, `SinTope`) arma todo en `Resultado.Aplicar`, en la tx que cierra el evento (CU-02 paso 1). Lee, aplica la Strategy, omite lo que ya tiene comprobante en **cualquier** estado (incluido `Descartado`, para no recrear tras T-PC3-08), inserta `PendienteCAE` y publica `ComprobanteEmisionPedida {comprobante_id}` por cada alta. Si se reentrega, encuentra las filas y no publica de nuevo. La red de datos son el índice `comprobante_fiscal_pago` y el nuevo de `C`.
  - **PV faltante (dec. 6, desvío):** `punto_venta` es NOT NULL en 0019. La creación es **por comprobante, no todo o nada**: se crean los de los CUIT con PV y el evento queda en `SeguirEn: 5 min` mientras falte alguno, con `Warn` en el log (sin secretos). Tras cargar el PV, la reentrega crea solo el faltante (los demás ya existen y se omiten). Con PV y sin certificado se crea y espera al Emisor (ADR 0039 p. 7 y 11). El PV se lee en la misma tx del alta. Nota para ADR 0040 y T-PC3-08: mientras espera no hay fila `PendienteCAE`, y la alerta de 24 h no lo ve.
- **`C` (backend).** `PUT /api/caja/ticket/factura {facturar}` → `{ticket, cuits:[{cuit, razon_social}]}`. Rechaza con cobro abierto o tramo cobrado («Marcá la factura antes de cobrar.»). Encenderla sin ningún CUIT apto da el error «No hay un CUIT listo para facturar.». Sin auditoría: RN-21 no lo lista.
  - En `CobrarTicket`, con `facturar_manual` y parte efectivo/fiado mayor que 0, `cuit_factura` es obligatorio si hay varios CUIT aptos y automático si hay uno. Se valida en la tx (dec. 3). `confirmarIntegrado` no tiene efectivo, así que no lo usa. No hay columna nueva en `venta`: el CUIT viaja en el payload del outbox y queda en el comprobante.
  - Con `C` y fiado, el CARGO nace `facturado=1` (dec. 4). El selector de `C` ofrece solo CUIT con certificado y PV. Si el CUIT pierde el PV entre el cobro y el evento, el comprobante `C` espera (ver arriba) y, como `cuit_factura` vive solo en el payload, no se puede reasignar a otro CUIT: limitación para ADR 0040.
- **`Alt+W` digital Manual (dec. 1).** En la misma tx de `CobrarCuentaCorriente`:
  - Valida que la cuenta esté activa y admita el medio. TARJETA pide marca, cuotas, lote y cupón (`UNIQUE` de 0007), **sin recargo**.
  - Guarda `PAGO` con `aprobado_manual=1` y sin vuelto, y audita `COBRO_DIGITAL_MANUAL` sin PIN, igual que en caja: hasta PC-4 el operador es el Dueño (RN-21, «PIN solo si es Cajero»).
  - Imputa FIFO, marca cargos y publica `CobroCCFacturacionPedida {pago_id}` solo si es digital y lo facturable es mayor que 0. Nunca llama a Mercado Pago.
- **FIFO (dec. 2) y migración 0020** (propuesta 0029; columnas nuevas, requiere ADR):
  - `imputacion_cc(id, abono_movimiento_id, cargo_movimiento_id, monto_centavos>0, facturable 0/1, created_at)`, con `UNIQUE(abono, cargo)`.
  - Triggers: sin UPDATE, DELETE ni REPLACE. En el alta controlan el mismo cliente, abono < 0 y deuda > 0, que Σ por deuda ≤ monto y Σ por abono ≤ |monto|, y que `facturable=1` exige abono `PAGO` y deuda `CARGO`.
  - Deudas: movimientos > 0 (CARGO, SALDO_INICIAL, AJUSTE+), en orden `fecha_hora, id`. Abonos: movimientos < 0 (PAGO, AJUSTE−).
  - Antes de imputar el abono nuevo, `regularizar` imputa en orden los remanentes de abonos anteriores (incluidos los anteriores a 0020) con `facturable=0`. Así RF-86 queda consistente y el abono nuevo cabe entero (ya se valida abono ≤ saldo).
  - `facturable=1` solo si el abono es digital y el CARGO tenía `facturado=0`. Lo imputado a SALDO_INICIAL o AJUSTE no se factura.
  - El cargo pasa a `facturado=1` cuando Σ imputaciones facturables = su monto. El trigger de 0007 ya permite 0→1.
  - **Índice único del comprobante `C` (0020):** `UNIQUE(venta_id) WHERE tipo_cbte=11 AND pago_id IS NULL AND cobro_recibido_id IS NULL AND estado <> 'Descartado'`. Debe llevar el filtro de tipo: las NC de T-PC3-07 también tienen `pago_id` NULL y `venta_id`, y puede haber varias NC parciales sobre la misma venta con `C`.
  - Comprobante CC: `pago_id` del abono, `venta_id` NULL (el CHECK de 0019 lo admite) y monto = Σ facturable.
- **Estados (7.4).** Solo el alta `[*] → PendienteCAE`. No se agregan estados ni transiciones. La venta no cambia de estado.
- **Frontend.**
  - `C` solo en modo Escaneo (RN-15). Botón visible «Ticket / Factura» y marca «Factura» en el ticket.
  - `ModalCobro` muestra el selector de CUIT solo si `necesitaCuitFactura()`.
  - `ModalCobroCC` agrega el selector de medio, las cuentas por medio (reusa `cuentasParaMedio`) y los campos de tarjeta. El lector sigue ignorado (Modal).
  - `config/atajos.json` y el catálogo Go ya tienen `alternar_factura` (`C`, PC-3): no cambian.

## Resumen de pruebas (arquitecto; el detalle está en «Plan de pruebas» al final)
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPoliticaDigitales` (tabla) | tabla | RN-01, RN-04, CP-07, CP-35, dec. 4 y 7 | `fiscal/dominio/politica_test.go` |
| Caso «tarjeta 3 cuotas: monto = base + recargo» | tabla + integración | RN-04 (recargo) | `politica_test.go`, `facturacion_test.go` |
| Caso «`C` con efectivo y vuelto: monto neto» y «`C` con fiado» | tabla | RN-01, dec. 4 | `politica_test.go` |
| `TestNuevaPolitica_ClaveDesconocida` | tabla | dec. 5 | `politica_test.go` |
| `TestFacturacion_CP07`, `_CP35`, `_QRCuitB` | integración | @PC-3 HU-08 (3 escenarios), RN-16, `CondicionIVAReceptorId`=5 | `fiscal/servicio/facturacion_test.go` |
| `TestFacturacion_Reentrega` (2×, y tras `Descartado`) | integración | idempotencia del outbox | idem |
| `TestFacturacion_EventoViejoNoFactura` | integración | eventos sin `politica` (procesados y pendientes) | idem + `pos/servicio/repartidor_test.go` |
| `TestFacturacion_PVParcial_CreaPorComprobante` / `_SinCertCrea` | integración | dec. 6 | `facturacion_test.go` |
| `TestFacturacion_CobroRecibidoYaFacturado` | integración | RN-23.3 (defensa) | idem |
| `TestImputarFIFO` (tabla) | tabla | RN-01, RF-86, parciales y saldo inicial | `contabilidad/dominio/imputacion_test.go` |
| `TestCobroCC_CP47` (cargos $3.000 + $5.000, QR Manual $5.000) | integración | CP-47, RF-10 | `contabilidad/servicio/clientes_test.go` + `facturacion_test.go` |
| `TestCobroCC_AbonosViejosRegularizados` | integración | legado sin factura retroactiva | `clientes_test.go` |
| `TestCobroCC_CargoConCNoSeRefactura` | integración | dec. 4 | idem |
| `TestMigracion0020_*` | integración | solo agregado, sumas, `C` único por venta, NC permitidas | `migrations/imputacion_cc_test.go` |
| `TestAlternarFactura_*` | integración | `C`, estados, sin CUIT apto | `pos/servicio/factura_manual_test.go` |
| `necesitaCuitFactura`, `alternar_factura` en mapa/ayuda | Vitest | RN-15, `H` | `lib/cobro.test.ts`, `teclado/*.test.ts` |
| `facturacion.spec.ts`: `C` + mixto; botón; `Alt+W` QR Manual | Playwright | CP-07, CP-47, ADR 0028 | `frontend/e2e/` |

## Verificación
- `make test`, `make lint`, `make test-e2e` (toca la caja). Siempre con ARCA falso (`POS_ARCA=falso`) y `POS_MP=falso`.
- [Persona]: no aplica (homologación real en T-PC3-10).

## Decisiones
- ADR 0040 (además): limitación de `cuit_factura` solo en el payload; espera por PV sin fila `PendienteCAE` (invisible a la alerta de 24 h, nota para T-PC3-08); **decisión explícita para revisión del Dueño real:** un cobro digital imputado a SALDO_INICIAL o AJUSTE+ no se factura (RN-01 literal «cargos»); y un cobro de `Alt+W` Manual que luego aparezca en Cobros recibidos (`ver_cobros`) puede duplicar la factura: la defensa («no facturar dos veces», vincular el cobro recibido) es **requisito obligatorio de T-PC3-11**, no de esta tarea.
- ADR 0040: Strategy y clave; evento derivado del repartidor y marca `politica`; tratamiento de los eventos viejos; `C` con un comprobante aparte con `pago_id` NULL; CUIT de `C` en el payload; espera por falta de PV; imputación FIFO y `facturado`; `Alt+W` digital Manual sin recargo. Nota para T-PC3-07 (dec. 8): una devolución de una venta facturada no emite NC ni se bloquea.
- Propuesta 0029: tabla `IMPUTACION_CC` en 7.2. El maestro no se edita.
- Dependencias nuevas: ninguna. `CLAUDE.md`: una línea en Arquitectura (eventos de facturación, ADR 0040), regenerando los adaptadores.

## Revisores previstos (F4)
revisor-alcance, verificador, revisor-fiscal, revisor-datos, revisor-pagos, revisor-dinero, revisor-caja, revisor-pruebas (riesgo alto), revisor-seguridad (`cmd/server`).

## Fuera de alcance
- `CUIT_RUBRO`, aviso por otra cuenta, DNI/CUIT del receptor, condición IVA (T-PC3-05).
- Impresión y entrega de la factura (T-PC3-06), NC (T-PC3-07), rechazos, descartes, re-encolar PV cambiado y series bloqueadas (T-PC3-08).
- CUIT sugerido por margen (T-PC3-09) y facturación de cobros recibidos (T-PC3-11).
- QR o Point en vivo en `Alt+W`, y recargo por cuotas en `Alt+W`.

## Riesgos
- **Doble factura por reentrega:** se cubre con la comprobación en cualquier estado + los índices únicos + la tx única de `Aplicar`.
- **Interpretación de la dec. 2, para la Parada 1:** «cubierto entero» se lee como cubierto por cobros facturados. Un cargo pagado en parte en efectivo queda con `facturado=0` aunque tenga saldo 0. Así es verdadero y no cambia lo que se factura.
- **Desvío de la dec. 6:** sin PV no se puede crear la fila (NOT NULL en 0019), así que el evento espera.
- **Monto de la factura:** que `pago.monto_centavos` ya traiga el recargo (tarjeta) y venga neto de vuelto (efectivo) lo fijan pruebas, no supuestos.
- **Payload del outbox:** verificar que `cuit_factura` no choque con el filtro de claves sensibles.
- **Instalación:** al cargar certificados, se emiten los `PendienteCAE` acumulados (ADR 0039). Hoy no hay datos reales («terminar antes de instalar»).
- **Descartada:** registrar el manejador fiscal directo sobre `VentaConfirmada` (el outbox admite uno por tipo).
- **Descartada:** columna `venta.cuit_factura` (exige cambiar 7.2 sin necesidad).
- **Descartada:** imputar solo cargos enteros (contradice CP-47).

## Plan de pruebas
Importes en centavos (`$13.000` = 1.300.000). ARCA y MP falsos, SQLite en `t.TempDir()`, `Reloj` falso, sin `Sleep`. Cada prueba cita `// RF-10 RN-0x CP-xx @PC-3 HU-08`. Los valores marcados (fx) son del fixture, no del maestro.

### Tanda 1 — dominio (tabla)
| Prueba | Paquete | Comprueba (valores exactos) |
| :--- | :--- | :--- |
| `TestPoliticaDigitales_CP07` | `fiscal/dominio` | efectivo 700.000 + transferencia 1.300.000 (cuenta CUIT B) → 1 comprobante: `pago_id` de la transferencia, monto 1.300.000, CUIT B, receptor 99/"0"/5. El efectivo no genera nada |
| `TestPoliticaDigitales_CP35` | idem | QR cuenta A 800.000 + tarjeta cuenta CUIT B 1.200.000 → 2 comprobantes, cada uno con su CUIT, su `pago_id` y su monto; suma 2.000.000 |
| `TestPoliticaDigitales_MontoConRecargo_RN04` | idem | tarjeta 3 cuotas, base 1.000.000 + recargo 100.000 (fx): `pago.monto`=1.100.000 → comprobante 1.100.000 (no la base) |
| `TestPoliticaDigitales_CEfectivoNetoDeVuelto` | idem | `C` activa, venta 700.000 pagada con billete de 1.000.000: `pago.monto`=700.000 → comprobante aparte `pago_id` NULL por 700.000, CUIT = `cuit_factura`, 99/"0"/5 (nunca 1.000.000) |
| `TestPoliticaDigitales_CFiadoYMixto` | idem | `C` + fiado 500.000 + efectivo 200.000 + QR 300.000 → comprobante `C` por 700.000 (efectivo+fiado) + comprobante del QR por 300.000 con el CUIT de su cuenta (no el de `cuit_factura`) |
| `TestPoliticaDigitales_SinCNoFacturaEfectivoNiFiado` | idem | efectivo 700.000 + fiado 300.000 sin `C` → 0 comprobantes |
| `TestPoliticaDigitales_CuitDeLaCuentaNoElSugerido_RN16` | idem | QR en cuenta CUIT B con `cuit_factura`=A → el comprobante del QR sale con B |
| `TestPoliticaDigitales_CobroRecibidoYaFacturado` | idem | pago con `cobro_recibido` ya facturado → 0 comprobantes (RN-23.3) |
| `TestNuevaPolitica_ClaveDesconocida` | idem | `"digitales"` ok; `"otra"` → error |
| `TestImputarFIFO` | `contabilidad/dominio` | cargos 800.000 + 300.000 (orden `fecha_hora,id`), abono 500.000 → 1 imputación 500.000 al primero, `facturable`=1; saldo inicial y AJUSTE no son facturables; abono efectivo → `facturable`=0 |
| `TestImputarFIFO_CargoPagadoEnParte` | idem | cargo 800.000: QR 500.000 → cargo sigue `facturado`=0 (restan 300.000); 2º QR 300.000 → imputa 300.000 facturable, cargo cubierto → `facturado`=1; no se factura dos veces los 800.000 |
| `TestImputarFIFO_CP47` | idem | dos cargos 300.000 + 500.000 (suman 800.000), QR 500.000 → factura 500.000; 1er cargo `facturado`=1, 2º en 0 con 200.000 imputados facturables |
| `TestImputarFIFO_CargoYaFacturado` | idem | cargo 800.000 con `facturado`=1 (nació con `C`), QR 500.000 → imputación `facturable`=0, comprobante no se crea |
| `TestMarcarFactura_Estados` | `pos/dominio` | solo `EnCurso` sin tramos ni cobro abierto; con cobro abierto o tramo cobrado → error «Marcá la factura antes de cobrar.» |

### Tanda 2 — integración (SQLite + outbox)
| Prueba | Paquete | Comprueba |
| :--- | :--- | :--- |
| `TestFacturacion_CP07` / `_CP35` | `fiscal/servicio` | evento `VentaFacturacionPedida` → filas `comprobante_fiscal` en `PendienteCAE` (los mismos importes que arriba), 1 `ComprobanteEmisionPedida` por fila en la misma tx |
| `TestFacturacion_QRCuitB` | idem | QR en cuenta CUIT B por el total → 1 factura del CUIT B, `condicion_iva_receptor`=5 |
| `TestFacturacion_Reentrega_Idempotente` | idem | procesar el mismo evento 2×: sigue 1 fila por pago y 0 eventos nuevos; con la 1ª en `Descartado` tampoco se recrea |
| `TestFacturacion_EventoViejoNoFactura` | idem + `pos/servicio/repartidor_test.go` | `VentaConfirmada` sin campo `politica` con pago QR 1.300.000 → 0 comprobantes y 0 eventos de facturación (el repartidor no publica `VentaFacturacionPedida`); abono CC previo a 0020 → sin comprobante |
| `TestFacturacion_Reentrega_C` | idem | reentrega de `VentaFacturacionPedida` con `C` (comprobante `pago_id` NULL): 1 fila y 0 eventos nuevos |
| `TestCobroCC_Reentrega` | idem | reentrega de `CobroCCFacturacionPedida`: 1 fila, mismo monto, sin reimputar |
| `TestFacturacion_PVParcial_CreaPorComprobante` | idem | CP-35 con CUIT A con PV y B sin PV: se crea el de A, no el de B; el evento sigue esperando (`SeguirEn` 5 min) con `Warn` sin secretos; tras cargar el PV, la reentrega crea el de B una sola vez y no duplica el de A |
| `TestFacturacion_SinCertCrea` | idem | con PV y sin certificado → se crea `PendienteCAE` |
| `TestFacturacion_FiadoC_CuitPierdePV` | idem | cargo de fiado con `C` (nace `facturado`=1); el CUIT pierde el PV entre cobro y evento → el comprobante `C` no se crea, el evento espera y no se reasigna a otro CUIT (queda documentado el resultado y la limitación) |
| `TestCobrarTicket_CuitFactura` | `pos/servicio` | `C` + efectivo con 2 CUIT aptos sin `cuit_factura` → error; con 1 CUIT apto → automático; cargo de fiado con `C` nace `facturado`=1 |
| `TestAlternarFactura_*` | `pos/servicio` | enciende/apaga en `EnCurso`; sin CUIT apto → «No hay un CUIT listo para facturar.»; sin auditoría |
| `TestCobroCC_CP47` | `contabilidad/servicio` + `fiscal/servicio` | cliente con cargos 300.000 + 500.000, `Alt+W` QR Manual 500.000: `PAGO` `aprobado_manual`=1, imputaciones facturables 300.000 y 200.000, 1er cargo `facturado`=1 y 2º en 0, comprobante 500.000 con el CUIT de la cuenta, `pago_id` del abono, `venta_id` NULL; `COBRO_DIGITAL_MANUAL` auditado |
| `TestCobroCC_Efectivo_NoFactura` | idem | `Alt+W` efectivo 500.000 → imputa, sin evento ni comprobante |
| `TestCobroCC_TarjetaManual` | idem | exige marca, cuotas, lote y cupón; `UNIQUE(cuenta,lote,cupón)` repetido → rechaza; sin recargo (monto = 500.000) |
| `TestCobroCC_AbonosViejosRegularizados` | idem | abono anterior a 0020 con remanente se imputa antes, `facturable`=0 |
| `TestMigracion0020_*` | `migrations` | `imputacion_cc` sin UPDATE/DELETE/REPLACE; Σ por deuda ≤ monto y Σ por abono ≤ |monto|; `facturable`=1 solo PAGO→CARGO; un comprobante `C` por venta (`tipo_cbte=11`, `pago_id` y `cobro_recibido_id` NULL, no descartado); `TestMigracion0020_PermiteNC`: una NC (tipo 13) y dos NC parciales con `venta_id` y `pago_id` NULL sobre la misma venta con `C` se insertan sin error |

### Tanda 3 — pantalla
| Prueba | Archivo | Comprueba |
| :--- | :--- | :--- |
| Vitest `alternar_factura` | `teclado/{mapa,caja,acciones}.test.ts` | `C` habilitada en Escaneo; letra ignorada en Búsqueda y Modal (RN-15); `H` ya no dice «Desde PC-3» |
| Vitest `necesitaCuitFactura` | `lib/cobro.test.ts` | true solo con `C` + parte efectivo/fiado > 0 + más de 1 CUIT apto |
| Vitest `ModalCobroCC`/`clientesApi` | `lib/clientesApi.test.ts` | el pedido manda `medio`, `cuenta_cobro_id` y tarjeta; por defecto EFECTIVO |
| Playwright `facturacion.spec.ts` | `frontend/e2e/` | (1) `C` y botón «Ticket / Factura» alternan la marca «Factura»; mixto 7.000 efectivo + 13.000 transferencia → factura por 13.000 (CP-07); (2) `Alt+W` con QR Manual 5.000 sobre dos cargos 3.000 + 5.000 (CP-47): factura por 5.000 |

### Rojo esperado en F3
Fallan por función/tabla inexistente (`NuevaPolitica`, `imputacion_cc`, `AlternarFactura`) o por aserción; con stubs mínimos que compilen. Anotarlo en `03-implementacion.md`.
