# Plan — T-PC6-19 Etiqueta automática del producto nuevo

RF-13, CP-74, propuesta 0049 (aplicada, v3.14). Backend, sin ruta nueva ni cambio de contrato (el campo `motivo` suma el valor `PRODUCTO_NUEVO`).

- `backend/migrations/0057_etiqueta_producto_nuevo.sql` (provisoria): rearma `cola_etiqueta` con el `CHECK` ampliado, copia las filas y recrea índices y triggers de la 0010 y la 0053.
- `catalogo/dominio/etiqueta.go`: `MotivoProductoNuevo`; sin precio anterior tachado.
- `catalogo/servicio/productos.go`: `CrearProducto` (NORMAL y PESABLE) y `CrearProductoConCodigoTx` encolan con `encolarTx` en la misma transacción. Importación y genéricos no pasan por ahí.
- `frontend/src/lib/etiquetasApi.ts`: acepta y rotula el motivo nuevo.
- Pruebas: `etiqueta_producto_nuevo_test.go` (alta, pesable, precio libre, alta rápida, rechazo, importación, una sola pendiente), `etiquetas_test.go` ajustado, migración y Vitest.
