# Diseño — T-PC6-20 Costo con impuestos (RF-92)

23 dibujos en `../pos-rediseno/bocetos/T-PC6-20/project/<Nombre>.dc.html`; PNG en `…/render/` (1366×768). Generador: `gen/gen.py`. Render: `make lienzo LIENZO=../pos-rediseno/bocetos/T-PC6-20 PANTALLAS="…"`. Estilo Almacén. **Sin aprobar: pantalla secundaria, la aprueba el Dueño delegado.**

El Dueño ya dibujó el bloque en Almacén: `CostoConImpuestos`, `CostoYaFinal` y `CostoImpuestosBoleta` (galería del 2026-12-16), y la ficha de Almacén ya trae el botón «Sumar impuestos». Esos tres van copiados sin tocar; lo demás sale de sus piezas.

| Artboard | Dónde | Estado |
| :--- | :--- | :--- |
| `ProductoCostoDefecto` | Ficha (Dueño) | Por defecto: Costo + botón «Sumar impuestos» (= `ProductoStock` de Almacén) |
| `CostoYaFinal` (Dueño) · `CostoVacio` | Modal «Costo de …» | Por defecto: «Ya es el precio final» con costo cargado · sin costo (alta), «Usar este costo» apagado |
| `CostoConImpuestos` (Dueño) | Modal | Sumando: IVA 21 % + otros 3 %, desglose y «Usar $1.488» (CP-75) |
| `CostoPrecargadoProveedor` | Modal | Sumando, precargado con lo guardado del proveedor del producto |
| `CostoErrorPorcentaje` | Modal | Error de porcentaje: campo en rojo, costo final «—», botón apagado |
| `ProductoCostoAplicado` · `ProductoAltaCosto` | Ficha · alta | Vista previa: el Costo ya es el final y debajo queda el desglose |
| `ProductoCostoCajero` | Ficha (Cajero) | Solo lectura: sin Costo, sin «Sumar impuestos», sin «Calcular con el margen» |
| `ProductoRapidoCosto` · `…Impuestos` · `…Error` | Alta rápida (caja) | Por defecto · sumando con costo final · error. Cajero: `ProductoRapido` de Almacén, sin la fila |
| `CompraImpuestosDefecto` · `CompraImpuestosAplicados` | Cargar compra | Franja «Impuestos de la boleta» · tabla con Costo boleta, IVA por producto y Costo final |
| `CostoImpuestosBoleta` (Dueño) · `…Final` · `…Error` | Modal «Impuestos de la boleta» | Sumando con «Recordarlo para …» · precio final · error |
| `BoletaRevisionImpuestosDefecto` · `BoletaRevisionImpuestos` | Revisar boleta (RF-41) | Misma franja · costo final con «leído · IVA» debajo |
| `BoletaEditarLineaIva` | Modal «Editar línea» | IVA de ese producto distinto al de la boleta |
| `ProveedorEditarImpuestos` · `…Suma` · `…Error` | Modal «Editar proveedor» | Los tres campos: precio final · sumando · error |

Base: los tres del Dueño; `ProductoStock`, `ProductoStockCajero`, `ProductoRapido`, `CompraNueva`, `BoletaRevision`, `BoletaEditarLinea` (Almacén) y `ClienteEditarPlazoError` (modal de formulario con error, para el proveedor; campos de `ProveedorEditar` de T-DIS-06). Guía Mostrador: modal, formulario, campo inválido, chips, botón apagado, tabla.

## Textos
- Del maestro (RF-92), tal cual: «Falta sumar impuestos», «Ya es el precio final», «21 %», «10,5 %», «Sin IVA».
- De los dibujos del Dueño: «Costo de <producto>», «Precio que te pasó el proveedor», «El precio es sin IVA», «No se suma nada», «IVA», «Otros impuestos», «Precio del proveedor», «IVA 21 %», «Otros impuestos 3 %», «Costo final», «Precio de venta con 30 % de margen», «Usar $1.488», «Cancelar», «Impuestos de la boleta», «Vale para los 7 productos. El IVA se puede cambiar en cada uno.», «Recordarlo para Distribuidora Sur», «Costo por unidad», «Boleta», «Final», «y 4 productos más», «Aplicar a la boleta», «Sumar impuestos».
- Propios: «Costo del producto» (alta sin nombre), «Usar este costo» (apagado), «✕ Otros impuestos tiene que estar entre 0 y 100 %.», «Así pasa los precios Distribuidora Sur. Podés cambiarlo para este costo.», «Costo final: $1.200 + IVA 21 % ($252) + otros impuestos 3 % ($36).», «Impuestos del costo», «Falta corregir el porcentaje», «Ya es el precio final. No se suma nada.», «Falta sumar impuestos: IVA 21 % y otros impuestos 3 %. Recordado para Distribuidora Sur.», «Cambiar», «Costo boleta», «Vale para los 7 productos. Los costos se guardan como están en la boleta.», «IVA de este producto», «La boleta va con 21 %.», «Cada unidad: $1.362 · $1.200 + IVA 10,5 % ($126) + otros impuestos 3 % ($36)», «Cómo pasa los precios», «Se usa al cargar sus compras.».

## Decisiones
1. **Ficha y alta: botón + modal**, como lo dibujó el Dueño. El modal abre con el costo cargado y «Ya es el precio final» (hueco 1), o con lo guardado del proveedor del producto (hueco 2). «Usar $…» copia el costo final al campo Costo; el precio de venta no cambia solo.
2. **Desglose en la ficha** solo hasta guardar (después queda el costo final, hueco 3). Reabrir el modal sin guardar conserva lo tipeado: no se suma dos veces.
3. **Alta rápida: en línea**, sin modal sobre modal: fila «Impuestos del costo» + «Costo (opcional)» y, al sumar, IVA, otros y costo final en un renglón. El modal crece de 600 a 700 de alto para el Dueño.
4. **Compra y boleta leída: franja** con el estado y «Cambiar», que abre el modal del Dueño. Al sumar, la tabla de la compra muestra Costo boleta, IVA (desplegable por fila) y Costo final; el distinto al de la boleta va resaltado en azul y con su porcentaje. Los subtotales y el total usan el costo final.
5. **Boleta leída:** el IVA por línea se cambia en «Editar línea» (hueco 10), que crece de 580 a 640. En el dibujo sale el último renglón para que entre la franja.
6. **Proveedor:** bloque «Cómo pasa los precios» debajo de los seis campos; el modal crece de 520 a 680.
7. **Error:** borde rojo en «Otros impuestos», mensaje con ✕ debajo, costo final «—» y botón de confirmar apagado. El IVA no tiene error posible (tres píldoras).
8. **Sin «Recordar» en ficha ni alta** (hueco 7): se marca en la compra, en la boleta y en el proveedor.
9. Sin dibujar: 1920, cargando, pesable («Costo por kg» usa el mismo modal), compra sin proveedor (no se muestra la casilla).

## Preguntas para el Dueño delegado
1. `ProductoStockCajero` de Almacén muestra Costo y «Sumar impuestos» con sesión de Cajero; la app y RN-21 los ocultan. Dibujé `ProductoCostoCajero` sin ellos. ¿Va así? (El historial de ese dibujo sigue mostrando un renglón de costo: no lo toqué.)
2. El alta rápida de Almacén no trae «Costo (opcional)» y la app sí (CP-13). Lo sumé con el selector. ¿Alcanza en la caja o se prefiere solo el campo y dejar los impuestos para la ficha?
3. La ficha de Almacén dice «Calcular con el margen» y no trae «Contenido neto» (T-PC6-18); no los toqué. Al programar, el botón «Sumar impuestos» va primero en esa misma fila.
4. «Precio de venta con 30 % de margen» del modal: ¿se muestra solo si la categoría tiene margen? (Así lo supuse.)
5. Mensaje de error: ¿vale «Otros impuestos tiene que estar entre 0 y 100 %.» o lo fija el contrato del backend?
