# Cierre — T-DIS-23 Ficha de producto a la vista y grupos de precio

## Qué se hizo
- **Grupos de precio (RF-93):** tabla `GRUPO_PRECIO` y columna `producto.grupo_precio_id` (migración `0061`, provisoria). Cambiar precio o costo de un producto agrupado (ficha, compra, boleta IA, aumento masivo o importador) cambia todo el grupo en la misma transacción, con historial y etiqueta por producto. Sumar, sacar, crear, renombrar y borrar grupos, con auditoría sin PIN. Pestaña «Grupos de precio», ficha del grupo y modales para elegir, avisar y confirmar. Pesables y precio libre no se agrupan. Decisión en ADR 0081.
- **Ficha y alta de producto:** precio grande con el grupo al lado; costo, impuestos, otros y margen siempre abiertos; stock en tarjeta a la derecha; códigos y «Dar de baja» a la vista. `FormProducto` partido en componentes (orquestador de 327 líneas). Probado a 1366×768 sin scroll vertical.
- **Nota del producto:** la guarda el Dueño con el «Guardar» de la ficha; el Cajero tiene «Guardar nota».
- **Ayuda de «Quitar fondo»:** el aviso de que la foto se manda a Google pasa a ser la ayuda del botón.
- **Cajero:** ve el nombre del grupo, sin costo, margen ni «Guardar». No cambia el precio de un producto agrupado (403).
- **Sin cambios en teclas:** `config/atajos.json` y la ayuda `H` no se tocan.

## Evidencia (de `05-verificacion.md`, después de las correcciones)
- `make lint`: exit 0 (svelte-check 1473 archivos, 0 errores).
- `make test`: exit 0 (Go en verde; Vitest 289 archivos, 6275 pruebas).
- `make test-e2e` (suite entera, corrida única): 883 ok, 2 fallas. Tras corregirlas: `productos-foto`, `publicar` y `productos-grupos` en `SPEC=` dan 26 ok. `publicar.spec.ts` es intermitente (pasó sola) y no se investigó.
- `trazabilidad.py --tarea T-DIS-23`: 5/5 (RF-93, RF-13, CP-77, CP-79, CP-32).
- `guardarrailes.py --base ae485f13`: 109 archivos, 0 errores.
- `productos-grupos.spec.ts`: 12/12 (incluye Cajero sin costo ni margen, pesables sin grupo y 1366×768).
- `docs/analisis-funcional.md` sin cambios.

## Desvíos respecto de los bocetos
- En 11, el cálculo desde el costo va siempre abierto, sin «Cambiar costo» (regla «sin plegables», Dueño 2026-12-19).
- Botón «Borrar grupo» en el grupo vacío (no está en los bocetos).
- 07b pide tocar «+ Crear grupo nuevo».
- Foco inicial en «Cancelar» en los modales de confirmación (08 y 09).
- El Cajero conserva «Quitar foto» por la regla de T-PC4-02; el boceto 13 no lo muestra.
- Grilla de 11 con «Otros» solo.
- Orden de filas de 09.

## Qué quedó fuera
- Ofertas por grupo; grupos de pesables o precio libre; grupo en la vista previa de compras y boletas; grupo en el alta desde Compras (variante `modal`); opción de no encolar etiquetas.
- `publicar.spec.ts` intermitente: sin investigar.
- Nombre de campo: `precio_venta_centavos` (maestro 7.2), no `precio_centavos` (plan y propuesta). Solo aviso, sin propuesta.

## Entrada de CHANGELOG
```markdown
- T-DIS-23: **Grupos de precio**: varios productos (por ejemplo, las distintas variedades de una gaseosa o de un yogur) pueden compartir un mismo precio y costo. Se crean desde la ficha de un producto con «+ Crear grupo nuevo», o desde la pestaña «Grupos de precio» de Productos. Si cambiás el precio o el costo de uno, cambian todos del grupo, con su historial y su etiqueta, y la ficha pide confirmar cuántos cambian. Al sumar un producto con otro precio, el sistema avisa antes. Sacar un producto deja su último precio; borrar un grupo solo se puede si está vacío. Los pesables y los de precio libre no entran en grupos. Las ofertas siguen siendo por producto. El cajero ve el nombre del grupo, pero no lo cambia.
- T-DIS-23: **Ficha de producto con todo a la vista**: precio grande con el grupo al lado; costo, impuestos, otros y margen siempre abiertos, sin nada escondido; el stock va en una tarjeta a la derecha y los códigos y «Dar de baja» también se ven de entrada. El alta tiene la misma forma. Se puede usar en la pantalla de 1366×768.
- T-DIS-23: **Nota del producto**: el Dueño la guarda con el «Guardar» de la ficha. El cajero tiene su propio «Guardar nota».
- T-DIS-23: **Quitar fondo**: el botón muestra una ayuda que avisa que la foto se manda a Google para quitarle el fondo.
```

## Mensaje de commit propuesto
```text
T-DIS-23: grupos de precio y ficha de producto a la vista

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
