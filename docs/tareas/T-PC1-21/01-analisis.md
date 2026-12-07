# Análisis — T-PC1-21 Compras manuales
Plan: `COMPRA` y `COMPRA_ITEM`; la carga actualiza costo, marca "costo real" y deja historial (RF-65). Acepta: CP-32. Marcas: ninguna.

## En alcance
- RF-65 (total); RF-37 (historial origen `COMPRA`); RF-66 (pantalla según pregunta 3).
- 7.2: `COMPRA` (proveedor, usuario, fecha, número, total, origen `MANUAL`, archivo sin uso) y `COMPRA_ITEM` (producto, descripción, cantidad en milésimas, unidades por pack, costo unitario).
- Costo por unidad, por kg en `PESABLE`. RN-15 (el lector llena el campo código), RN-17 (`costo_real`), RN-21 (cambio de costo: sin PIN, auditado). Sección 11: pantalla "Proveedores y compras".
- CP-32. No hay Gherkin `@PC-1` propio de compras; no romper el de `Y`.
- CLAUDE.md: centavos y milésimas, redondeo solo en `shared/dinero`, offline, todo por API, migración `0011_*`, CHANGELOG, Playwright si toca la caja.

## Reutilizable
- `catalogo/servicio/productos.go`: `cambiarPreciosTx` con `OrigenCompra` (historial, auditoría `COSTO_CAMBIADO`, `costo_real`; sin etiquetas). Sin Dueño con PIN: `falta_dueno`.
- `historial_precio` ya admite `COMPRA`; `producto.costo_real` y `proveedor_id` existen.
- API de proveedores completa (front `lib/proveedores.ts` solo lista y crea), precio sugerido, historial (`HistorialPrecio.svelte`), búsqueda de productos, rutas `#/productos` y `#/clientes`.

## Fuera de alcance
RF-72 y RF-41 (T-PC5-09); listas, reposición y stock (PC-6); RF-43 (T-PC6-03); informes de ganancia (PC-5); rol Cajero (PC-4).

## Preguntas bloqueantes
1. Packs/bultos. 2. Corregir o anular compras. 3. ABM de proveedores en esta tarea. 4. Líneas fuera del catálogo. 5. Precio de venta al cambiar el costo.

## Supuestos no bloqueantes (recomendados; se confirman con el plan)
6. Costo $0: se guarda la línea sin tocar el costo. 7. Producto repetido: se rechaza. 8. Fecha vieja: igual actualiza (vale la última carga).
9. Fecha de hoy editable (no futura), número opcional, total calculado. 10. Costo final, sin campos de impuestos.
11. Solo `NORMAL` y `PESABLE` activos. 12. Proveedor del producto: se asigna si está vacío. 13. Clave idempotente y aviso de número repetido.
14. El pago se hace con `Y`. 15. Ruta `#/compras` con enlace en la caja, lista y detalle de solo lectura.

## Riesgos
Compra, ítems y costos en una sola transacción; no confundir costo de pack con unitario; las ventas hechas conservan su costo.

## Respuestas del Dueño (2026-12-07)
1. Packs: las dos formas, a elección por línea (7.2 guarda el costo unitario). 2. No se anula ni se edita una compra.
3. El ABM de proveedores entra en esta tarea. 4. Toda línea es un producto; se puede dar de alta desde la compra sin perder lo cargado. 5. El precio de venta no se toca.
