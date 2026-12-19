# T-DIS-23 — Diseño para aprobar

Bocetos en `../pos-rediseno/bocetos/T-DIS-23/project/` (generador `gen/gen.py`), PNG en `render/`. Estilo Almacén; base `almacen/project/ProductoFicha`, `Productos`, `ProductoStockCajero`, `ProductoFotoQuitar` (modal) y `mejora-interfaz-3/09c`.

## Artboards (1366×768; 01, 02 y 05 también 1920×1080)
01 ficha · 02 ficha en grupo · 03 cálculo desde el costo abierto · 04 «Más datos» abierto · 05 alta vacía · 06 alta con datos · 07 elegir grupo · 07b crear grupo · 08 aviso de precio distinto · 09 confirmar cambio de precio del grupo · 10 pestaña «Grupos de precio» · 10b insignia de grupo en la lista · 11 ficha del grupo · 12 grupo vacío · 13 ficha del cajero.

## Decisiones del diseñador
- Precio de 36 px con «Costo · Ganás» al lado y «Cambiar costo» que despliega el cálculo en el lugar.
- Grupo al pie del bloque de precio; con grupo, aviso ámbar con los hermanos, «Ver grupo» y «Sacar del grupo».
- Rubro como insignia junto a «Categoría»; código principal en la miga; códigos, tipo, referencia, contenido neto y «Dar de baja» en «Más datos» (plegado con resumen).
- Stock en tarjeta propia a la derecha; foto de 120 px.
- Productos con pestañas «Productos | Grupos de precio»; elegir grupo tocando la fila; grupo nuevo con el precio y costo del producto.
- Cajero: solo lectura, sin costo, historial ni Guardar.

## Preguntas para el Dueño
1. ¿Confirma «Más datos» (el 18/12 lo había descartado)?
2. ¿«Dar de baja» y códigos dentro de «Más datos»?
3. ¿Grupo vacío sin precio (toma el del primero) o precio al crearlo?
4. ¿Se puede borrar un grupo? ¿Solo vacío?
5. ¿Grupo elegible en el alta?
6. Pesables y precio libre: ¿fila de grupo oculta o deshabilitada?
7. ¿Confirmación también al cambiar solo el costo y desde compras, boletas o aumento masivo?
8. ¿Aviso de precio distinto también si solo difiere el costo?
9. ¿El cajero ve el nombre del grupo?
10. ¿Opción «No imprimir ahora» para las etiquetas de grupos grandes?

Galería para el Dueño: https://claude.ai/artifact/Pba3UZB36d1rxpm3W6LYXa

## Cambios pedidos por el Dueño (2026-12-19)
- Grupos de precio (07 a 12): aprobados tal cual.
- Ficha y alta: «todo a la vista, no quiero tener que poner ver más». Sin «Más datos» y con el cálculo desde el costo siempre abierto. Se rehacen 01, 02, 05, 06 y 13; 03 y 04 se eliminan.
- v2 lista (2026-12-19): sin plegables, entra en 1366×768; en el alta la marca pasa al renglón del tipo. Los modales 07 a 09 conservan de fondo la ficha vieja atenuada.
