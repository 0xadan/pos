# Revisión — T-PC6-04 Stock opcional

Revisores: alcance, datos, pruebas, dinero, pagos, seguridad, caja

Ronda 1 (2026-12-16, diff `2c4fe02..47ee1c0`, motor `claude`). Sin bloqueantes.

## Hallazgos y resolución
| # | Revisor | Nivel | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | datos, pagos | IMPORTANTE | `quienMueve` devolvía `ErrSinDueno` sin operador ni Dueño activo (venta confirmada por el poller) y abortaba la confirmación de un pago aprobado. | Corregido: sin usuario a quien atribuir, las líneas se saltean con `Warn` y la tx sigue (`catalogo/servicio/stock.go`). Prueba `TestStock_SinUsuarioNoFrenaLaVenta_RF19` (falla con el arreglo quitado). |
| 2 | datos, pagos | IMPORTANTE | ¿`v.Items[i].ID` está cargado al confirmar? | Verificado: `TestStock_DescuentaAlConfirmarEfectivo_RF19` compara `item_venta_id` con `res.Venta.Items[0].ID`, y `TestStock_DescuentaAlConfirmarIntegradoQR_RF19`/`DosPesablesMismoProducto` cubren `confirmarIntegrado`. Sin cambio. |
| 3 | pruebas | IMPORTANTE | Mutación M1 (ignorar `unidades_por_pack` en la venta) sobrevivía en `pos/servicio`: el código de pack sin precio propio ya expande la cantidad (pack = 1). | Agregado a `TestStock_DescuentaAlConfirmarEfectivo_RF19` un pack **con precio propio** (2 packs × 6 = −12000). M1 ahora muere. |
| 4 | pruebas | IMPORTANTE | Mutación M2 (no acumular líneas repetidas de un producto en la compra) sobrevivía. | Inalcanzable: `RegistrarCompra` rechaza un producto repetido («Hay un producto repetido en la compra.»). El acumulado queda como defensa; además, ante desborde ahora se descarta el producto entero (hallazgo 5). |
| 5 | dinero, datos | MENOR | Desborde en la suma de la compra dejaba `total = 0` y seguía sumando. | Corregido: el producto se marca descartado y se saltea entero. |
| 6 | alcance | MENOR | Orden de validación del ajuste (409 antes que 400 de rango). | Aceptado; el plan no fija orden. |
| 7 | seguridad | MENOR | `resolverMarca` deja pasar sin operador (llamadas internas). | Aceptado: toda ruta HTTP pasa por `sesion.Exigir` + `permisos.Aplicar`, que siempre ponen operador. |
| 8 | datos | MENOR | `movimiento_stock_sin_reemplazo` redundante; `id` sin `AUTOINCREMENT`; subconsulta sin alias. | Aceptado (misma convención que las otras tablas de registro). |
| 9 | pagos | MENOR | `ControlGlobal()` se mira dos veces. | Aceptado (inofensivo; evita armar las líneas). |

## Mutaciones (revisor-pruebas + ronda propia)
M1 pack en la venta: muere (tras hallazgo 3). M2 acumulado de compra: inalcanzable (hallazgo 4). M3 devolución sin VENTA previa: muere. M4 ajuste sin comparar anterior: muere. M5 sin idempotencia por ítem: muere. Extra: quitar el manejo de `ErrSinDueno`: muere.

## Pantalla (modo frontend) — ronda 1 (2026-12-18, motor `claude`, carril c4)
Revisores: alcance, caja, seguridad, pruebas (de la pantalla; los de datos, dinero y pagos revisaron el backend arriba).

| # | Revisor | Nivel | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| 1 | alcance | IMPORTANTE | Si la relectura de `stock_control_global` falla tras guardar, el store conservaba el valor viejo. | Corregido: `stockGlobal.fijar(valor)` con el valor guardado; prueba. |
| 2 | alcance, pruebas | IMPORTANTE | RN-15 del modal y permisos del punto 5 se probaban leyendo el código fuente. | Corregido: pruebas de comportamiento (`controlaStockAEnviar`, `vistaFilaStock`, `data-testid`); RN-15 del modal por e2e (Vitest corre en node, sin DOM). |
| 3 | pruebas | IMPORTANTE | Alta de producto sin stock solo por texto. | Corregido con `vistaFilaStock`/`FilaStock` con id nulo. |
| 4 | seguridad | MENOR | Misma clave si se edita tras un error; `solicitud_repetida` sin salida. | Corregido: clave nueva al editar o tras `solicitud_repetida`; aviso si falla la relectura. |
| 5 | alcance | MENOR | `CuerpoMapa.controlStock` por defecto `true`. | Corregido a `false`. |
| 6 | caja | MENOR | `Alt+S` sin efecto cuando no controla stock; hex suelto en el botón. | Corregido: sonido de error; token `border-borde-fuerte`. |
| 7 | pruebas | MENOR | `waitForTimeout` en la e2e. | Corregido (esperas de condición). |

Mutaciones (revisor-pruebas): 5 probadas, 0 vivas, 1 no concluyente (M2, error de sintaxis; la aserción de `clave-2` existe y se cubrió con la prueba de renovación de clave). Aceptado: anchos del mapa, `li role=option`, «Códigos» arriba en la ficha, alto 76 px de «Stock nuevo» (ver `03-implementacion.md`).
