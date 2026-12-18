# Cierre — T-PC6-21 Modelos de etiqueta del Dueño

Commit: `T-PC6-21: modelos de etiqueta del Dueño (SVG revisado, selector y modales)`

## Qué cambia para el Dueño
En `Alt+E` y en Productos hay un selector «Modelo» y, solo para el Dueño, «Modelos»: sube un SVG hecho afuera, el sistema lo revisa y explica por qué lo rechaza, muestra «Qué trae» y una vista previa, imprime una prueba sin guardar, y permite probar, predeterminar o eliminar. El Cajero imprime con cualquier modelo activo. Con fiambres tildados un modelo sin precio por kilo y cada 100 g vuelve a la clásica con aviso; si un modelo falla sale la clásica.

## Evidencia
Ver `05-verificacion.md`: make test, make lint y e2e entera (817) en verde; trazabilidad RF-15 y CP-76.

## Pendiente
- `[Persona]`: primera impresión real en papel de un modelo y confirmar el rasterizado en Tauri/Mint.
- Revisión y desvíos: `04-revision.md` y ADR 0077 (D1, D4, D5, `alto_px` NULL en la clásica).
