# Estado — T-DIS-13 Margen propio, impuestos sin ventana y cambiar código

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | `make test`, `make lint` y la e2e de las specs editadas (las corre el coordinador) |
| Plan aprobado | sí (pedido del Dueño, sin parada de plan ni de diseño) |
| Etapa | DIS |
| Modo | completo (backend chico + pantalla de producto) |
| Motor | claude |

## Hecho
- **Margen propio (RF-40)**: `POST /api/catalogo/precio-sugerido` acepta `margen_pb` opcional (0 a 100.000 pb; fuera de rango o no entero = 400 `datos_invalidos`, «El margen va de 0 a 1000 %.»). Si viene gana sobre el de la categoría (que entonces no se lee); sin categoría y sin margen, el error de hoy. Mismo cálculo (`dominio.PrecioDesdeCosto`, hacia arriba al múltiplo). `FormProducto`: «Margen %» al lado de «Calcular» (página y alta desde la compra, también el precio por kg), arranca con el margen de la categoría y vuelve a él al cambiarla.
- **Impuestos sin ventana (RF-92)**: `components/costo/BloqueCostoImpuestos.svelte` se despliega debajo del costo (botón «Sumar impuestos» con `aria-expanded`); mismo `SelectorImpuestos`, mismo cálculo en el backend, solo el Dueño (RN-21). Cada resultado de la API pasa solo al campo Costo (sin «Usar»); el renglón del desglose sigue hasta guardar. Se borró `ModalCostoImpuestos.svelte` (nadie más lo usaba).
- **Cambiar código (RF-12)**: «Cambiar» en cada chip abre los mismos campos con los valores; distinto código = agrega el nuevo y recién después quita el viejo (`lib/cambiarCodigo.ts`); mismo código = `PUT /api/codigos/{codigo}` (pack). Si quitar falla, avisa. La lectura del lector llena el campo abierto.
- **Guardar siempre a la vista** (mejora 3 del Dueño): en la variante página la cabecera con «Guardar» es `sticky` dentro del contenido de gestión. La variante modal no cambia.
- Pruebas: Go de tabla del servicio y del handler (RF-40); Vitest de `formProducto`, `productosApi`, `cambiarCodigo` y `BloqueCostoImpuestos`.

## Diferencias deliberadas
- `ModalProveedor` ya tenía el selector en el cuerpo del mismo modal (sin ventana anidada): no se tocó.
- `ModalImpuestosBoleta` («Impuestos de la boleta» en la compra) es otra cosa (impuestos de toda la boleta) y queda como está.
- El precio de venta «con N % de margen» del modal viejo no se repite en el bloque: lo da «Margen %» + «Calcular».

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | Backend, ficha, códigos y Guardar fijo; test-frontend y go test de catálogo en verde; e2e editadas sin correr |
