# 0118 — «Se acabó»: la marca de un producto que falta

- Estado: aceptada (2026-12-25; el Dueño aprobó la propuesta 0129)
- Tarea: T-NUE-136
- Requisitos: RF-18, RF-30, HU-14, CP-87
- Migración: `0113_faltante_anotado.sql`

## Contexto
Reposición sale de lo vendido y de «Avisar con» (ADR 0064 y 0086). Un producto que se terminó y no se vende hace días no aparece. La propuesta 0129 suma una marca que pone cualquier operador desde la búsqueda o la consulta de precio.

## Decisión
1. **Tabla propia, `faltante_anotado`,** con quién y cuándo. No se borra: solo se quita, una vez, y lo controla la base.
2. **La vigencia se calcula, no se guarda.** Una marca vale si nadie la quitó, tiene menos de 30 días y no hay una compra sin anular, cargada después (`compra.created_at`, no la fecha del comprobante), con ese producto. Cargar y anular compras no se tocan, y anular una devuelve la marca sola.
3. **Una por producto a la vista.** Anotar dos veces devuelve la misma. Si se anotó de nuevo después de una compra y esa compra se anula, quedan dos filas vigentes: se muestra la última.
4. **Quitar cierra todas las del producto que no vencieron,** también las que tapó una compra: lo que alguien quitó no vuelve al anularla.
5. **Sin `clave_solicitud`, PIN ni auditoría aparte.** Repetir no cambia nada, y la fila ya guarda quién la puso y quién la quitó.
6. **Reposición:** lo anotado entra aunque no se haya vendido, va primero en su proveedor, y los proveedores con algo anotado van primero. La cantidad es la de siempre; si no hay ninguna, una unidad (o un kilo) llevada al pack. Con un borrador abierto se informa cuántos anotados le faltan (si hay más de uno, el último); el pedido no se toca.
7. **La búsqueda no cambia:** los anotados se piden aparte (`GET /api/faltantes`), para no hacerla más lenta (RNF-01).

## Consecuencias
- El asistente de IA arma el pedido con la misma lista e incluye lo anotado; no recibe quién lo anotó.
- Un producto dado de baja o pasado a precio libre deja de listarse, sin tocar su marca.

## Cómo se revierte
Sacar las tres rutas y el agregado de `Reposicion`. La tabla puede quedar: nadie más la lee.
