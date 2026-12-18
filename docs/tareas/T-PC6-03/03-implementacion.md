# Implementación — T-PC6-03

## Tanda 1 — pruebas escritas (qa-pruebas), en rojo

| Prueba | Archivo | Cubre |
| :--- | :--- | :--- |
| `TestCompararPedido_FaltantesHU14_CP71` | `backend/internal/catalogo/dominio/comparacion_pedido_test.go` | RF-90, CP-71, HU-14 (36/12 vs 30; 20+10; no pedido; de más; pesable; sin compras) |
| `TestPagoPendiente_Validaciones`, `TestPagoPendiente_Repetido` | `.../dominio/pago_pendiente_test.go` | RF-43, RNF-12 (concepto, monto, ±365, `pago_repetido`, `pago_cerrado`) |
| `TestSituacionPago_RF43`, `TestAvisosPagos_VenceMananaRF43`, `TestDiaLocal_BordeMedianocheRF43` | `.../dominio/pago_pendiente_test.go` | RF-43 *Acepta* (ayer grave; hoy y mañana advertencia; pasado mañana, PAGADO y ANULADO nada; orden; borde 02:59Z/03:00Z) |
| `TestMigracion0051_CompraPedido`, `TestMigracion0049_PagosPendientes` | `backend/migrations/agenda_proveedores_test.go` | RF-90, RF-43, RNF-14 (triggers de pedido válido y de anular con compras, `compra` sin UPDATE/DELETE, CHECKs, transiciones, sin REPLACE) |
| `TestEsquema_TablasStrict` (lista suma `pago_pendiente_proveedor`) | `backend/migrations/esquema_test.go` | RNF-14 |

Contrato de dominio que fijan las pruebas (dev-backend lo implementa en `catalogo/dominio`):
`CantidadProducto{ProductoID, Descripcion, Milesimas}`, `RenglonComparacion{ProductoID, Descripcion, Pedido, Recibido, Faltante, Sobrante, Situacion}`, `ResumenComparacion{Completos, Faltan, DeMenos, DeMas, NoPedidos}`, `CompararPedido(pedido, recibido) ([]RenglonComparacion, ResumenComparacion)` (suma `recibido` por producto; no pedidos al final por primera aparición); `Situacion{Completo,Falta,DeMenos,DeMas,NoPedido}`; `PagoPendiente{ID, ProveedorID, ProveedorNombre, Concepto, Monto, Vence, Estado}`; `Estado{PagoPendiente,PagoPagado,PagoAnulado}`; `ValidarPagoPendiente(concepto, monto, vence, hoy string) error`; `EsPagoRepetido`; `ErrPagoRepetido`, `ErrPagoCerrado`; `SituacionVencimiento` + `SituacionPago(vence, hoy) (sit, dias)`; `AvisoPago{Codigo, Nivel, Texto, PagoID, ProveedorID, ProveedorNombre, Concepto, Monto, Vence, DiasParaVencer}` + `AvisosPagos(hoy, pagos)`; `DiaLocal(time.Time) string` (helper agregado para el borde de medianoche; el servicio puede usarlo con `s.ahora()`).
Texto del aviso con `dinero.FormatearPantalla` (`$150.000`, no «$ 150.000,00» del contrato): ver el aviso al orquestador.

## Evidencia de rojo
- `go test ./internal/catalogo/dominio/`: no compila, `undefined: dominio.CantidadProducto`, `RenglonComparacion`, etc. (símbolos que aún no existen).
- `go test ./migrations/ -run 'Migracion0049|TablasStrict'`: `falta 0051_agenda_proveedores.sql`, `pago_pendiente_proveedor no existe o no es STRICT`, y `TablasStrict` sin esa tabla. Los CHECKs y triggers solo quedan verificados cuando exista la migración (confirmar el verde en la tanda 1 de dev-backend).

## Tanda 2 — pruebas escritas (qa-pruebas), en rojo

| Prueba | Archivo | Cubre |
| :--- | :--- | :--- |
| `TestHTTP_FaltantesAlRecibirLaCompra_HU14_CP71` | `catalogo/adaptadores/http/recepcion_test.go` | HU-14, CP-71 (36/12 pedidos; 20 + 10 suman 30; 5 no pedidos; orden; resumen; `pedido_id` en alta, detalle y listado) |
| `TestComparacion_NoCambiaCostosPreciosNiStock_CP71` | idem | costo de la yerba cambia, el del azúcar no; `producto`, `historial_precio`, `compra*` y `pedido*` idénticos tras comparar |
| `TestHTTP_CompraConPedido_VinculoYErrores_RF90` | idem | 4 errores con mensaje, todo o nada, misma clave + pedido cerrado → 200, otro pedido o `null` → `solicitud_repetida` |
| `TestHTTP_CerrarPedido_RecibidoYAnulado_RF90` | idem | recibido/anular, doble cierre, `pedido_con_compras`, comparación 200/409 (BORRADOR, ANULADO), 404/400 |
| `TestHTTP_PagosPendientes_CicloEIdempotencia_RF43` | `.../http/pagos_pendientes_test.go` | alta, clave igual/distinta (con `vence` ya fuera de rango), `pago_repetido`/`aceptar_repetido`, 10 validaciones, 404, `padre_inactivo`, pagar/anular, listas y orden, caja intacta |
| `TestHTTP_PagoQueVenceMananaApareceEnAvisos_RF43` | idem | reloj falso 02:59Z vs 03:00Z: vencido grave, hoy/mañana advertencia, pasado/PAGADO/ANULADO nada, orden |
| `TestHTTP_Cajero403_AgendaProveedores` | idem | 9 rutas: Cajero 403 «Esto lo puede hacer solo el Dueño.»; Dueño pasa |
| `TestVedadas_AgendaProveedores` | `shared/permisos/permisos_test.go` | las 9 rutas en `Vedadas` |
| `TestBoletaConfirmada_ConPedido_RF90` | `cmd/server/boletas_test.go` | boleta con pedido: 4 errores, 201 con `pedido_id` (top-level), comparación la lista, misma clave con pedido cerrado → 200, otro pedido → 409 |

Contrato que fijan (sin pruebas de servicio aparte: el plan las cubre por HTTP; firmas de servicio a criterio de dev, según `02-plan.md`): `pedido_id` (int o `null`) en el cuerpo y la salida de `POST /api/compras`, `GET /api/compras[/{id}]` y `POST /api/compras/boleta/confirmar` (campo de primer nivel); las 9 rutas del plan con los códigos y mensajes exactos; `GET /api/pagos-pendientes/avisos` devuelve `{"avisos":[]}` (no `null`) sin pendientes; el texto del aviso empieza «Venció/Vence hoy/Vence mañana el pago a <Proveedor>» y contiene `150.000` (formato del importe sin fijar); el servicio busca la clave **antes** de validar `pedido_id` y `vence`; `ErrorRespuesta` de rutas con id inválido (`abc`) → `400 datos_invalidos`.

## Evidencia de rojo (tanda 2)
- HTTP: las 7 pruebas fallan por `404 page not found` (rutas sin registrar) o `400 «Sobra el dato pedido_id.»` (el decodificador estricto rechaza el campo nuevo); `TestVedadas_AgendaProveedores`, por `GET /api/pagos-pendientes/avisos` fuera de `Vedadas` (la primera ruta que falta); boleta, por `anular pedido = 404`. Todo compila (`go vet` limpio).
- Supuesto a confirmar: los productos de la boleta se agregan al pedido sin proveedor propio; si T-PC6-02 exige que el producto sea del proveedor del pedido, ajustar el helper (no el contrato).

## Tanda 1 — dev-backend (rojo → verde)
- `backend/migrations/0051_agenda_proveedores.sql` (provisoria): `compra.pedido_id` (`ADD COLUMN`, FK nula, índice parcial `compra_pedido`), triggers `compra_pedido_valido` (pedido ENVIADO y mismo proveedor) y `pedido_proveedor_anular_sin_compras`, tabla STRICT `pago_pendiente_proveedor` con CHECKs, `_sin_reemplazo`, `_sin_delete` y `_transiciones`. `ENVIADO→RECIBIDO|ANULADO` ya estaba abierto en 0047: no hizo falta tocar `pedido_proveedor_transiciones`.
- `catalogo/dominio/comparacion_pedido.go` y `pago_pendiente.go` (`DiaLocal` con `LoadLocation` y respaldo `FixedZone -3`). Texto de aviso con `dinero.FormatearPantalla`.
- Verde: `go test ./internal/catalogo/...` y migraciones 0049 + `TablasStrict`.
- Rojo que queda (efecto de la columna nueva): `TestMigracion0011_Esquema` (`migrations/compras_test.go`) cuenta 10 columnas de `compra` y ahora son 11 (`pedido_id`). Hay que sumar `pedido_id` a esa lista (prueba de qa-pruebas; no la toqué).

## Tanda 2 — dev-backend (rojo → verde)
- Rojo → verde: `catalogo/adaptadores/http` (7 pruebas nuevas), `TestVedadas_AgendaProveedores`, `TestBoletaConfirmada_ConPedido_RF90`; verdes también `catalogo/...`, `compras_ia/...`, `migrations` (con `TestMigracion0011_Esquema` ya sumada por qa) y `go vet ./...`.
- Archivos: `catalogo/dominio/{errores,compra}.go` (6 errores nuevos, `Compra.PedidoID`); `catalogo/servicio/{agenda,compras,servicio}.go` (comparación, cierre del pedido, pagos pendientes, `PedidoCompra.PedidoID` con la clave buscada antes de validar el pedido y `mismoPedido`); `catalogo/adaptadores/sqlite/{agenda,compras}.go` (`pedido_id` en insert/select, recibidos por pedido, pagos); `catalogo/adaptadores/http/{agenda,compras,rutas}.go` (9 rutas, `pedido_id` opcional vía `leerCompleto(..., opcionales)`); `shared/permisos/rutas.go` (9 vedadas); `compras_ia/{servicio,adaptadores/catalogo,adaptadores/http}/boleta.go` (`pedido_id` y 409 para los códigos de pedido).
- Desvíos: (1) el plan listaba `servicio/recepcion.go` y `servicio/pagos_pendientes.go` y `sqlite/pagos_pendientes.go`; quedaron en un solo `agenda.go` por capa. (2) Sin pruebas de servicio aparte (el plan las cubre por HTTP, como dice la tanda 2). (3) `leerCompleto` suma `opcionales ...string` para que `pedido_id` pueda faltar sin romper a los clientes viejos.

## Desvío (F4, ronda 1)
- Texto del aviso: el plan escribía el importe como «$ 150.000,00»; se usa `dinero.FormatearPantalla` («$150.000»), el formato de pantalla de todo el POS (sin «,00» y sin espacio). La prueba HTTP verifica el prefijo y que contenga `150.000`. No cambia el contrato JSON (`monto_centavos` sigue en centavos).

## Pantalla (modo frontend, 2026-12-18)
- Tanda 1 (lógica): `agendaApi`, `agendaVista`, `pagosAvisos`, `pedidoId` en compra/boleta/comprasApi, contador `pagos`.
- Tanda 2: `Agenda`, `ModalPagoNuevo`, `ModalConfirmarPago`, `PagosCerrados`, `AvisosPagos`, `PedidoNuevo`, botón «Agenda», rutas, avisos en Compras y Control.
- Tanda 3: `ComparacionPedido`, `ModalCerrarPedido`, `PedidoEnviado`/`PedidoPantalla` (4 estados, 409), chips y insignias en `PedidosLista`.
- Tanda 4: `SelectorPedido` en `FormCompra` y `RevisionBoleta`, sección «Pedido contra lo recibido» en `DetalleCompra`; cableado en `Compras.svelte` y `LeerBoleta`.
- e2e `compras-agenda.spec.ts` (5 casos) y caso del Cajero en `operador-cajero.spec.ts`; se ajustaron `compras-reposicion` (el estado enviado ahora incluye los botones) y `compras-boleta` (`pedido_id: null`).
- Límite conocido: en `DetalleCompra` el pesable se marca solo en la compra recién guardada; al abrir una compra vieja una cantidad pesable puede verse como unidades (anotado en `docs/ideas.md`).
