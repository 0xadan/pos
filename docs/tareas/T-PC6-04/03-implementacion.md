# T-PC6-04 — Implementación de pantalla (tanda 5: e2e y comparación visual)

## Hecho en la tanda 5
- `frontend/e2e/stock.spec.ts` (10 pruebas, en serie, backend con adaptadores falsos): prender el control global en Configuración con PIN y verlo en la ficha sin reiniciar; marcar un producto y ajustar su stock; el modal ignora el lector (RN-15) y el doble clic manda un solo pedido; una venta descuenta; `Alt+S` en la búsqueda con unidades, negativo («−1 unidad») y pesable en kg («3,250 kg»), sin botón si no controla; categoría con columna «Stock», casilla y «Lo controla la categoría.»; 409 `stock_cambio` (con `page.route`): muestra el stock nuevo, no reintenta solo y la clave del segundo intento es otra; mapa con «—» y «≈» (GET del mapa interceptado); Cajero sin casilla ni «Ajustar stock» (ni casilla en Categorías); con el global apagado no se ve nada de stock (ficha, categorías, búsqueda, mapa). El global queda apagado y el Dueño sin verificar al terminar.
- Notas de la spec: el Dueño emparejado no queda verificado; las pruebas lo verifican con `POST /api/operador` y la primera (que usa el PIN de Configuración) lo deja sin verificar. El texto de guardado de la ficha es «Cambios guardados.».
- Corridas: `make test-e2e SPEC="e2e/stock.spec.ts e2e/configuracion.spec.ts e2e/caja-busqueda.spec.ts"` 38/38; `make test-frontend` 241 archivos, 5530 pruebas, eslint y svelte-check limpios.

## Comparación lado a lado (dibujos Almacén, 1366×768)
Comparados: ProductoStock, AjustarStock, AjustarStockKg, CategoriasStockEditar, ConfigOpcionesStock, CajaBusquedaStockNegativo y MapaProductosInmovilizado (dibujos renderizados con `make lienzo LIENZO=../pos-rediseno/almacen`; la app capturada con Playwright en el mismo estado).

Corregido en esta tanda:
- `PanelBusqueda`: la insignia «Stock …» va pegada al precio (`ml-auto`), con fondo `superficie-2`, y el precio tiene ancho mínimo y alineado a la derecha (como el dibujo).
- `ModalAjustarStock`: el botón apagado dice «Ajustar stock» (no «Ajustar») y el espacio entre «Stock nuevo» y «Motivo» pasa de 22 a 14 px.
- `RubrosCategorias`: columnas del formulario de categoría 200 / flexible / 110 px (eran 165 / flexible / 100).
- `Flags`: «Control de stock» pasa al final de las casillas (orden del dibujo).

## Diferencias que quedan (para el Dueño)
1. **Anchos de columnas del mapa**: el dibujo reparte «Tickets», «Vendido», «Neta» y «Margen» con más aire a la derecha (bordes en 626/748/870/962 px); la app usa la grilla existente de T-PC5-06 (1fr·110·140·140·110 + 150). Cambiarla toca la tabla de las tres vistas de Rentabilidad. Ya informada.
2. **`li role="option"` en la búsqueda**: la fila es un `li` con `role="option"` (la usan las pruebas e2e de T-PC1-13); el dibujo es solo visual. Ya informada.
3. **«Códigos» arriba en la ficha**: la ficha actual pone «Códigos» antes de Categoría y el dibujo lo pone abajo, después de la fila de stock; además tiene «Contenido neto», «Rubro» y «Imprimir etiqueta» que el dibujo no trae (la ficha entera espera su rediseño; T-PC6-18). Ya informada.
4. **`ProductoStockSinControl`**: sin control no hay fila (Dueño sin marcar sí ve la casilla); el dibujo lo muestra con la casilla sin marcar. Igual en el comportamiento del plan; la pantalla solo difiere en el diseño de la ficha completa. Ya informada.
5. **Diferencias heredadas que no son de stock** (se ven en los mismos dibujos): puntitos de color de los rubros en Categorías, el campo «Nombre del rubro» al editar un rubro, la fila de «Control» en el menú lateral y la ficha de producto completa. Esperan el rediseño de esas pantallas.
6. **Altura del campo «Stock nuevo»**: 76 px en la app (CampoGrande compartido con «Dar de baja») contra 72 del dibujo; no se cambió para no tocar otros modales.
7. **No comparados lado a lado** (misma construcción que los pares vistos; sin capturas propias): ProductoStockCajero, ProductoStockCategoria, ProductoStockNegativo, CategoriasStock, AjustarStockCambio, AjustarStockErrorMotivo, CajaBusquedaStock, CajaBusquedaStockKg y MapaProductosInmovilizadoSinStock. Los estados que cubre el e2e (texto, visibilidad y permisos) pasan.
