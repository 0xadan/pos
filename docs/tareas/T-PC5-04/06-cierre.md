# Cierre — T-PC5-04

Mensaje de commit: `T-PC5-04: fotos de productos y quitar fondo con IA (backend)`

- Cerrada salvo [Frontend] (entrada en `docs/tareas/FRONTEND-PENDIENTE.md`).
- CHANGELOG, ADR 0053, `CLAUDE.md` (Red y Pruebas automáticas) y `docs/ideas.md` al día.
- Para el Dueño: tope diario de IA y «quitar fondo solo Dueño» no entran; fotos fuera del backup.

## Pantalla (modo frontend, 2026-12-17)

Mensaje de commit: `T-PC5-04: pantalla de fotos de productos`

### Qué se hizo
- Tanda 1 (zona `pantalla-productos`): tarjeta «Foto» en la ficha (`FotoProducto.svelte`) con subir, webcam, quitar fondo (solo Dueño, aviso de Google, espera de 45 s, antes/después, «✓ Sin fondo»), quitar foto con confirmación; avisos de error del contrato tal cual; tope diario sin reintento. `api.pedir` acepta un `Blob` crudo.
- Tanda 2 (zona `caja`): panel de pesables con miniatura de 40–50 px, PLU debajo del nombre, hueco sin foto, filas parejas en la pestaña con fotos (`minmax(6.2em, 7.8em)`); sin fotos, igual que antes. Precio nunca truncado.
- e2e: `productos-foto.spec.ts`, `productos-foto-webcam.spec.ts` (cámara falsa de Chromium), `caja-pesables-foto.spec.ts` (1366 y 1920, 10 pesables).

### Diferencias para el Dueño
- El Cajero ve la ficha de solo lectura de siempre (T-PC4-02); solo la tarjeta Foto es operable y sin «Quitar fondo».
- En 1920 el precio del panel va en un renglón como el dibujo Almacén (la decisión 5 decía dos); nunca se corta.
- «✓ Sin fondo» se pierde al salir de la ficha (la API no lo informa); al volver, el primer «Quitar fondo» responde «Esta foto ya no tiene fondo.».
- «¿Quitar la foto?» va sin «Cancelar» (solo ✕ y Esc), como el dibujo.
- Webcam en Tauri (WebKitGTK) sin probar con cámara real: si la niega, queda el panel «No se encontró la cámara» con «Subir foto».

### Sin ADR ni propuesta
Sin decisión técnica nueva ni cambio al maestro. Sin teclas nuevas (la ayuda `H` no cambia).
