# Análisis — T-AND3-01

## En alcance
- **RF-56 (parte del celular):** modo «Foto» de la cámara: escanear → foto → quitar fondo.
- **RN-29:** sin conexión la foto se guarda en el celular y sube una sola vez al volver. Rechazada: dice por qué y deja reintentar o descartar.
- **CP-114 y CP-115**, para el tipo foto.
- *Acepta:* la foto queda asociada al producto escaneado y se ve en la PC.
- Flujo aprobado: `docs/diseno/android/02-app-flow.md` §3 y §6.

## Fuera de alcance
- RF-57: publicar una oferta y «Tomar foto ahora» (T-AND3-02). El escenario `@AND-3` de HU-11 es de esa tarea.
- Fotos en la vista simple, elegir una de la galería, fotos sugeridas de internet.
- El filtro «Sin foto» de Productos (§6 del flujo): RF-56 no lo pide. Queda anotado para el Dueño.

## Ya existe
- PC: guardar, ver, quitar fondo (con tope diario), volver a la anterior. Los archivos nunca se borran.
- Celular: la cámara con modos y la cola de anotaciones, que ya sabe mandar fotos de a una (boletas).

## Reglas
- Quitar fondo manda la foto a Google y cuesta plata: solo el Dueño, y solo cuando lo toca.
- El formato y el tamaño los valida la PC (5 MB, 4096 px).

## Huecos, decididos por delegación
1. **Quién:** solo el Dueño (alcance aprobado; AND-3 es «Celular del Dueño»).
2. **Producto que ya tiene foto:** se avisa antes de sacarla y se reemplaza. La anterior no se borra del disco.
3. **Fondo sin conexión:** se quita después, desde la ficha.
