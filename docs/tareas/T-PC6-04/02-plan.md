# Plan — T-PC6-04 Stock opcional

Estado: **aprobado con cambios** (Dueño delegado + abogado del diablo, 2026-12-16). Modo backend. Riesgo: **alto** (migración + confirmación de venta).

## Resumen (lo que ve el Dueño)
Con `stock_control_global` apagado (por defecto) nada cambia: no se descuenta ni se bloquea (RN-05). Con el global prendido, cada producto que lo tenga marcado, o cuya categoría lo tenga, descuenta al confirmar la venta, repone al devolver y suma al cargar una compra (RF-65 y boleta RF-41), todo en la misma transacción y sin bloquear nunca (el stock puede quedar negativo). El Dueño verificado corrige el stock a mano con motivo y es el único que prende o apaga el control por producto o categoría. **La venta nunca falla por stock**: ni negativo, ni bajo, ni por el descuento. La búsqueda de caja y el detalle del producto traen el stock (`Alt+S`), y el mapa muestra el capital parado de los Inmovilizados. Se prueba con Go (tabla + SQLite temporal + HTTP).

## Archivos
| Archivo | N/M | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0054_stock_opcional.sql` | N | Columnas de 7.2 + `movimiento_stock` de solo agregado + triggers de saldo (provisoria; la renumera `carril.sh integrar`) |
| `backend/migrations/stock_opcional_test.go` | N | Triggers, unicidad, saldo = Σ movimientos, ningún `UPDATE producto` toca el saldo |
| `backend/internal/catalogo/dominio/stock.go` (+`_test`) | N | `ControlaStockEfectivo`, `NuevoSaldo`, `ValidarAjusteStock`, `CantidadCompraStock`, tipos de movimiento, errores |
| `backend/internal/catalogo/dominio/producto.go`, `rubro.go`, `errores.go` | M | `ControlaStock`, `StockMilesimas`, `CategoriaControlaStock` en Producto; `ControlaStock` en Categoría; `ErrStockNoControlado`, `ErrStockCambio`, `ErrDuenoSinVerificar` |
| `backend/internal/catalogo/adaptadores/sqlite/stock.go` (+`productos.go`, `rubros.go`, `busqueda.go`) | N/M | Insertar/buscar movimiento por clave; leer flags y saldo; subconsulta de `categoria.controla_stock` en lecturas de producto y búsqueda |
| `backend/internal/catalogo/servicio/stock.go` (+`_test`) | N | `ConStockGlobal(func() bool)`, `MoverStockTx`, `ReponerDevolucionTx`, `AjustarStock` |
| `backend/internal/catalogo/servicio/compras.go` | M | Tras `InsertarCompra`, una suma por línea (misma tx) |
| `backend/internal/catalogo/servicio/productos.go`, `rubros.go`, `busqueda.go` | M | Guardar `controla_stock` opcional (cambio solo con Dueño verificado); devolver efectivo y saldo |
| `backend/internal/catalogo/adaptadores/http/stock.go` (+`_test`), `productos.go`, `rubros.go`, `rutas.go` | N/M | Ruta de ajuste; campos nuevos; códigos 409 nuevos |
| `backend/internal/pos/dominio/stock.go` (+`_test`) | N | `LineasStockVenta(v)` y `LineasStockDevolucion(v, items)` puras |
| `backend/internal/pos/dominio/mapa_productos.go` (+`_test`), `busqueda.go` | M | Capital parado en `FilaMapa`; stock en `FilaBusqueda` |
| `backend/internal/pos/servicio/servicio.go`, `stock.go` (N), `cobro.go`, `cobro_parcial.go`, `devolucion.go`, `rentabilidad.go` | M | Puerto `Stock`, `ConStock`, enganches, mapa |
| `backend/internal/pos/adaptadores/catalogo/adaptador.go`, `sqlite/rentabilidad.go`, `http/busqueda.go`, `http/rentabilidad.go` | M | Adaptador del puerto; columnas del mapa; JSON |
| `backend/internal/pos/servicio/stock_test.go` | N | Integración de las dos confirmaciones y la devolución |
| `backend/internal/shared/flags/catalogo.go`, `edicion_test.go` | M | `stock_control_global` editable, `AplicaInstante` |
| `backend/internal/shared/permisos/rutas.go` (+`permisos_test.go`) | M | Ajuste en `Vedadas` |
| `backend/cmd/server/main.go`, `stock_test.go` (N) | M/N | Cableado con `vigentes.Actual().StockControlGlobal`; pruebas de servidor |
| `docs/decisiones/0071-stock-opcional-movimientos.md`, `docs/propuestas/0046-movimiento-stock-7-2.md` | N | ADR y propuesta (tabla nueva en 7.2) |
| `docs/ideas.md`, `CHANGELOG.md` | M | `AJUSTE_STOCK` con PIN; entrada visible |

## Diseño
- **Regla pura** (`catalogo/dominio`): `ControlaStockEfectivo(global, producto, categoria bool, tipo Tipo) = global && (producto || categoria) && tipo != PRECIO_LIBRE`. Un genérico nunca controla (su cantidad es un multiplicador de un importe libre).
- **Flag**: `stock_control_global` sigue en `shared/flags`; pasa a editable `AplicaInstante` por `PUT /api/configuracion/flags` (ya existe: huella + PIN + `CONFIGURACION_CAMBIADA`). Se lee con `vigentes.Actual()` en cada movimiento y lectura: sin reinicio.
- **Datos** (`0054_stock_opcional`): `producto.controla_stock INTEGER NOT NULL DEFAULT 0 CHECK IN (0,1)`, `producto.stock_milesimas INTEGER NOT NULL DEFAULT 0 CHECK (stock_milesimas BETWEEN -1000000000000000 AND 1000000000000000)` (±10¹² unidades, literales enteros; lo mismo en `stock_anterior`/`stock_nuevo` del movimiento), `categoria.controla_stock` igual que el de producto (nombres de 7.2). Tabla **`movimiento_stock`** (no está en 7.2 → ADR 0071 + propuesta 0046): `id`, `producto_id` FK, `tipo` (`VENTA|DEVOLUCION|COMPRA|AJUSTE`), `item_venta_id` (VENTA, DEVOLUCION), `devolucion_id` (DEVOLUCION), `compra_id` (COMPRA), `delta_milesimas` ≠ 0, `stock_anterior_milesimas`, `stock_nuevo_milesimas` (CHECK nuevo = anterior + delta), `usuario_id` FK, `dispositivo_id` FK nulo, `motivo` (solo AJUSTE, 1..200), `clave_solicitud` (solo AJUSTE), `created_at`; CHECK de referencias según tipo. STRICT. Índice `CREATE INDEX movimiento_stock_producto ON movimiento_stock (producto_id, id)`.
- **Idempotencia**: índices únicos parciales `(item_venta_id) WHERE tipo='VENTA'`, `(devolucion_id, item_venta_id) WHERE tipo='DEVOLUCION'`, `(compra_id, producto_id) WHERE tipo='COMPRA'`, `(clave_solicitud) WHERE tipo='AJUSTE'`. El servicio busca la clave antes de insertar y, si existe, no hace nada; el índice es el respaldo (patrón ADR 0069).
- **Saldo = Σ movimientos**: el saldo vive en `producto.stock_milesimas` (7.2), arranca en 0 y solo lo mueve la base: `BEFORE INSERT ON movimiento_stock` exige `stock_anterior = producto.stock_milesimas` (O(1) por PK, es la verificación principal); `AFTER INSERT` fija `producto.stock_milesimas = NEW.stock_nuevo_milesimas` (sin tocar `updated_at`); `BEFORE UPDATE OF stock_milesimas ON producto` es solo el guardia contra un `UPDATE` directo: aborta si el último movimiento del producto no es OLD→NEW, leído con `ORDER BY id DESC LIMIT 1` sobre el índice `(producto_id, id)` (O(log n), corre solo cuando cambia el saldo); `BEFORE INSERT ON producto` aborta con stock ≠ 0. Solo agregado: `movimiento_stock_sin_update`, `_sin_delete`, `_sin_reemplazo`.
- **Venta** (pos/dominio): mueven solo ítems `PRODUCTO` y `PESABLE` con `producto_id` y cantidad > 0; delta = −(cantidad_milesimas × max(1, unidades_por_pack)), con multiplicación controlada. `GENERICO`, `AJUSTE`, `SENA`, `ENVASE` y suprimidos no mueven. **Combos y ofertas**: son líneas `AJUSTE` sobre líneas de producto reales, así que se descuenta cada producto vendido y nunca se «explotan» componentes (el maestro no lo pide). Pesable: milésimas de kg.
- **La confirmación nunca aborta por stock** (`confirmarIntegrado` confirma un pago ya aprobado; el efectivo es offline): no hay validación de saldo ni bloqueo, negativo y bajo pasan. El servicio **encadena los saldos por producto** dentro de la transacción: lee el saldo una vez, y cada línea del mismo producto (dos pesables, líneas sin agrupar) usa como `stock_anterior` el saldo que dejó la anterior, que es lo que el trigger verifica. Margen: el CHECK admite ±10¹² unidades; con los topes de línea actuales, llegar ahí lleva millones de ventas. Si aun así una línea no puede calcular su delta (desborde) o su saldo saldría del CHECK, **se saltea sin movimiento** y se registra un `Warn` (inalcanzable hoy; lo cubre la prueba de tabla). Solo un error de la base (E/S) aborta, como cualquier otra escritura de la tx.
- **Enganches** (todo en la tx existente, nada por outbox): `cobro.go` y `cobro_parcial.go` (`confirmarIntegrado`, que también usa `cobro_transferencia.go`) llaman a `s.descontarStock(ctx, tx, v)` justo antes de `Publicar(EventoVentaConfirmada)`; `devolucion.go` (`RegistrarDevolucion`) tras `InsertarDevolucionItems`; `catalogo/servicio/compras.go` tras `InsertarCompra` (la boleta RF-41 entra por el mismo `RegistrarCompraConAlertas`). La comparación RF-90/CP-71 y `DevolverSenaEnvaseSinTicket` no mueven.
- **Devolución**: repone `+cantidad × pack` si existe el movimiento `VENTA` de ese ítem, **aunque hoy el control esté apagado** (así el saldo no queda corto sin explicación); sin ese movimiento no repone (nunca se descontó). **Compra**: suma `item.Cantidad` tal cual, **sin multiplicar por el pack**, porque `normalizarPack` (`catalogo/dominio/compra.go`) ya la guarda como `Packs × UnidadesPorPack × 1000`; solo si el control es efectivo al registrar. La venta sí multiplica por `unidades_por_pack` (su cantidad son packs). Ninguno bloquea; negativo permitido (hueco 2).
- **Puerto** `pos/servicio.Stock` (`DescontarVentaTx`, `ReponerDevolucionTx`, `ControlGlobal() bool`), adaptador en `pos/adaptadores/catalogo` sobre `catservicio`; sin puerto el servicio no mueve (pruebas viejas intactas). No hay sistema externo: sin adaptador falso.
- **Ajuste**: `AjustarStock` en tx: operador `DuenoVerificado` (si no, `ErrDuenoSinVerificar`); la clave se busca primero (mismos datos → el primero; otros → `ErrSolicitudRepetida`); producto existe y activo; control efectivo; `stock_anterior_milesimas` esperado = actual (si no, `ErrStockCambio`); motivo y rango válidos (saldo nuevo entre −1.000.000.000 y 1.000.000.000 milésimas = ±1 millón de unidades, mucho más angosto que el CHECK); nuevo ≠ actual. Rastro en el movimiento (usuario, dispositivo, motivo, anterior, nuevo). Sin PIN ni `LOG_AUDITORIA` (hueco 4).
- **Apagar/prender** (hueco 8): `controla_stock` se cambia en `POST`/`PUT` de producto o categoría **solo por el Dueño verificado, sin PIN** (lo valida el servicio, porque la ruta sigue permitida al Cajero para el resto de los datos): si un Cajero, o el Dueño sin verificar, manda un valor distinto del actual, 403; si manda el mismo o no lo manda, pasa. No mueve el saldo ni recalcula; apagado conserva y deja de mover (salvo la reposición de una devolución ya descontada).
- **Mapa** (RF-22): `ProductoMapa` suma `ControlaStock` (efectivo), `StockMilesimas`, `CostoCentavos`, `CostoReal`; `FilaMapa.CapitalParadoCentavos *dinero.Centavos` solo en Inmovilizado con control efectivo = `dinero.ImporteLinea(costo, max(0, stock))`; `CapitalEstimado = !costo_real` (RN-17). Si `ImporteLinea` da desborde, esa fila va con capital `nil` y el mapa no falla.
- Estados 7.4: ninguno nuevo ni transición nueva. Outbox: sin eventos. Frontend: diferido. WebSocket: sin eventos.
- Carriles: migración provisoria 0052, ADR 0071 y propuesta 0046 reservados; zonas calientes: ninguna (toca `cobro.go` sin cambiar el flujo del cobro).

## Contrato de la API
Errores con la forma de siempre `{ "codigo", "mensaje" }`. Stock en milésimas (`1000` = 1 unidad o 1 kg). Sesión obligatoria en todas.
| Ruta | Pide | Devuelve | Errores (código y mensaje) | Permiso |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/productos/{id}/stock/ajuste` (nueva) | `{ "clave_solicitud": "uuid", "stock_anterior_milesimas": 3000, "stock_nuevo_milesimas": 12000, "motivo": "Conteo de góndola" }` | `201` (nuevo) o `200` (clave repetida, mismo cuerpo): `{ "movimiento_id", "producto_id", "stock_anterior_milesimas", "stock_nuevo_milesimas", "delta_milesimas", "motivo", "created_at" }` | `400 datos_invalidos`: «Falta la clave de la solicitud.», «Escribí el motivo del ajuste.», «El motivo puede tener hasta 200 letras.», «Ese stock no es válido.», «El stock nuevo es igual al actual.»; `403 sin_permiso` «Esto lo puede hacer solo el Dueño.»; `403 dueno_sin_verificar` «Entrá como Dueño con tu PIN para ajustar el stock.»; `404 no_existe` «Eso no existe.»; `409 padre_inactivo` «El producto está dado de baja.»; `409 stock_no_controlado` «Este producto no controla stock. Activá el control primero.»; `409 stock_cambio` «El stock cambió mientras lo editabas. Revisalo y probá de nuevo.»; `409 solicitud_repetida` «Esa carga ya se hizo con otros datos. Actualizá la pantalla.» | Dueño verificado; sin PIN; Cajero 403 |
| `GET /api/productos`, `GET /api/productos/{id}`, respuesta de `POST`/`PUT /api/productos[/{id}]` (cambian) | — | Suma `"controla_stock": bool` (marca propia), `"controla_stock_efectivo": bool`, `"stock_milesimas": int\|null` (null si no es efectivo) | Los de siempre | Igual que hoy |
| `POST /api/productos`, `PUT /api/productos/{id}` (cambian) | Campo **opcional** `"controla_stock": bool` (POST sin él = false; PUT sin él = conserva) | — | `400 datos_invalidos` «Los datos enviados no son válidos.» si no es booleano; con un valor distinto del actual (en POST, `true`): `403 sin_permiso` «El control de stock lo cambia solo el Dueño.» (Cajero) o `403 dueno_sin_verificar` «Entrá como Dueño con tu PIN para cambiar el control de stock.» | La ruta, igual que hoy; cambiar `controla_stock`, solo Dueño verificado, sin PIN |
| `GET /api/categorias[/{id}]`, `POST`/`PUT /api/categorias[/{id}]` (cambian) | Opcional `"controla_stock": bool` (mismas reglas) | Suma `"controla_stock": bool` | Los de siempre y los mismos dos `403` | Igual que producto |
| `GET /api/caja/busqueda`, `GET /api/caja/consultor` (cambian) | — | Cada resultado suma `"controla_stock_efectivo": bool` y `"stock_milesimas": int\|null` (lo que muestra `Alt+S`) | Los de siempre | Igual que hoy (Cajero ve stock) |
| `GET /api/informes/mapa-productos` (cambia) | — | Cada producto suma `"capital_parado_centavos": int\|null` (solo Inmovilizado con control efectivo; negativo cuenta 0) y `"capital_estimado": bool` | Los de siempre | Solo Dueño (ya vedada) |
| `PUT /api/configuracion/flags` (sin cambio de forma) | `valores.stock_control_global: bool` con `huella` y `pin` | Como hoy; el catálogo de `GET /api/configuracion` lo marca `editable: true, aplica: "instante"` | Como hoy | PIN del Dueño |
- Eventos de WebSocket: ninguno.

## Pantalla diferida
- **Búsqueda de caja**: `Alt+S` muestra el stock del artículo seleccionado solo si `controla_stock_efectivo` (en unidades o kg; negativo visible). Ayuda `H` con `Alt+S` habilitada.
- **Producto y categoría**: casilla «Controlar stock»; en producto, stock actual y botón «Ajustar stock» (solo Dueño: stock nuevo, motivo, aviso de 409 `stock_cambio`).
- **Configuración**: interruptor «Control de stock» (global, con PIN).
- **Mapa de productos**: columna «Capital parado» en Inmovilizado, con marca de costo estimado.
- Escenarios: ninguno `@PC-6` propio de pantalla (HU-14 «Reposición por rotación» se cubre en Go). Sin CP.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestControlaStockEfectivo_RF19_RN05` | tabla | RF-19, RN-05 (global apagado, producto, categoría, ambos, ninguno, genérico) | `catalogo/dominio/stock_test.go` |
| `TestNuevoSaldo_RF19`, `TestValidarAjusteStock_RF19` | tabla | negativo permitido, fuera del CHECK = saltear, desborde, motivo, rango del ajuste ±1.000.000.000 | idem |
| `TestLineasStockVenta_RF19`, `TestLineasStockDevolucion_RF19` | tabla | pack (× unidades), pesable, dos líneas del mismo producto, genérico/ajuste/seña/envase/suprimido sin mover, combo | `pos/dominio/stock_test.go` |
| `TestClasificarMapa_CapitalParado_RF22` | tabla | stock×costo, negativo = 0, estimado, sin control = null, pesable, desborde = null sin error | `pos/dominio/mapa_productos_test.go` |
| `TestCatalogo_RNF10` (actualizada) | tabla | flag editable al instante | `shared/flags/edicion_test.go` |
| `TestMigracionStock_ColumnasPorDefecto`, `_MovimientosSoloAgregado_RNF14`, `_UnicidadPorOrigen`, `_SaldoSoloPorMovimiento`, `_ChequeosPorTipo`, `_UpdatesDeProductoNoTocanStock` | integración | 7.2, RNF-14, idempotencia, saldo = Σ movimientos; ningún `UPDATE producto` del código (repasa los SQL de `catalogo/adaptadores/sqlite` y ejecuta modificar/baja/reactivar/precios/proveedor) cambia `stock_milesimas` | `migrations/stock_opcional_test.go` |
| `TestStock_ApagadoNoDescuentaNiBloquea_RN05` | integración | RN-05: global apagado (y global prendido sin marca) con stock 0 confirma sin movimientos | `pos/servicio/stock_test.go` |
| `TestStock_DescuentaAlConfirmarEfectivo_RF19`, `TestStock_DescuentaPorCategoria_RF19` | integración | ruta `cobro.go`; pack, pesable, negativo y bajo confirman igual | idem |
| `TestStock_DescuentaAlConfirmarIntegradoQR_RF19` | integración | ruta `confirmarIntegrado` (QR falso), con saldo negativo confirma | idem |
| `TestStock_DosPesablesMismoProducto_RF19` | integración | saldos encadenados (anterior de la 2.ª = nuevo de la 1.ª), por `cobro.go` y por `confirmarIntegrado` | idem |
| `TestStock_IdempotenteAlReintentar_RF19`, `TestStock_ConfirmacionFallidaNoMueve_RF19` | integración | segunda llamada no mueve; rollback sin movimiento | idem |
| `TestStock_DevolucionRepone_RF19` | integración | parcial, total y dos parciales del mismo ítem; con control apagado hoy repone si hubo descuento; sin movimiento de venta no repone | idem |
| `TestStock_CompraSuma_RF19`, `TestStock_ComparacionPedidoNoMueve_CP71` | integración | manual, `BOLETA_IA` y caso `ModoPack` (3 packs × 12 = exactamente 36000 milésimas, sin multiplicar de nuevo), clave repetida suma una vez, sin control no suma; CP-71 | `catalogo/servicio/stock_test.go` |
| `TestStock_AjusteManual_RF19`, `TestStock_ApagarConservaYNoMueve_RF19` | integración | rastro, sin `LOG_AUDITORIA`, 409s, Dueño sin verificar; hueco 8 | idem |
| `TestHTTP_AjusteStock_Contrato_RF19`, `TestHTTP_AjusteStock_Cajero403_RF19`, `TestHTTP_ProductoYCategoria_ControlaStock_RF19`, `TestHTTP_ControlaStock_SoloDueno_RF19` | HTTP | contrato y mensajes; Cajero o Dueño sin verificar con valor distinto → 403, con el mismo o sin el campo → pasa, en producto y categoría | `catalogo/adaptadores/http/stock_test.go` |
| `TestVedadas_AjusteStock` | unidad | ajuste vedado al Cajero; `PUT` de producto y categoría siguen permitidas (el 403 de `controla_stock` lo da el servicio) | `shared/permisos/permisos_test.go` |
| `TestServidor_StockGlobalAlInstante_RF19`, `TestServidor_BusquedaYMapaConStock_RF19_RF22`, `TestServidor_VerduleriaSinStockAlimentaReposicion_HU14` | servidor | flag por API sin reinicio, `Alt+S`, capital parado, HU-14 @PC-6 | `cmd/server/stock_test.go` |

## Tandas de F3
1. Dominio: `catalogo/dominio/stock.go`, `pos/dominio/stock.go`, capital parado en el mapa, flag editable (pruebas de tabla en rojo → verde).
2. Migración `0054_stock_opcional` y `TestMigracionStock_*`.
3. Catálogo: repositorio, servicio (movimientos encadenados, compras, ajuste, `controla_stock` solo Dueño), HTTP y permisos.
4. POS: puerto `Stock` y adaptador, enganches en `cobro.go`, `cobro_parcial.go` y `devolucion.go`, búsqueda, mapa y cableado en `main.go`; pruebas de servidor.

## Verificación
- `make test`, `make lint`; `make test-e2e` entera (cambian respuestas existentes, aunque solo se suman campos).
- Criterio manual: ninguno (sin pantalla; sin [Persona]).

## Decisiones
- ADR **0071** (stock opcional: tabla de movimientos, saldo por trigger, saldos encadenados, qué ítems mueven, devolución por movimiento de venta, ajuste y `controla_stock` solo Dueño verificado sin PIN). Anota que `stock_control_global` pasa a editable al instante y con eso amplía el §4 del ADR 0025. Propuesta **0046**: `MOVIMIENTO_STOCK` en 7.2 y en la lista de registros de solo agregado.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, verificador, revisor-datos, revisor-pruebas (riesgo alto), revisor-dinero (`internal/pos`, milésimas, capital parado), revisor-pagos (toca `cobro.go`/`cobro_parcial.go`), revisor-seguridad (permisos, flag editable). Sin revisor-caja.

## Fuera de alcance
Bloqueo por falta de stock; mínimos/máximos (ADR 0064); lotes y vencimientos (T-PC6-05); consulta del historial de movimientos (a `docs/ideas.md`); `AJUSTE_STOCK` con PIN en RN-21 (a `docs/ideas.md`); stock por el asistente (RN-24); explotar combos en componentes; frontend.

## Riesgos
- Que el descuento frene la confirmación: no hay bloqueo de negocio; desborde o salida del CHECK saltean la línea con aviso en el registro; solo un error de E/S de la base aborta (como cualquier escritura de la tx).
- El trigger de saldo puede chocar con un `UPDATE producto` que liste `stock_milesimas`: ninguno lo hace; la prueba de migración lo fija.
- Descartadas: saldo calculado como Σ al leer (lento en búsqueda); descuento por outbox (no es efecto externo y rompería la consistencia); `INSERT OR IGNORE` (también calla CHECK).
