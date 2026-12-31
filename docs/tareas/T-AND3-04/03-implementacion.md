# Implementación — T-AND3-04

- **Backend:** migración 0143, tipo `CONTROL` en las anotaciones y `GET /api/celular/control-gondola`. Las pruebas de la migración y de los permisos fallaron antes del código; las del servicio y la ruta no compilaban.
- **Celular:** `HojaControl.svelte`, `ControlGondola.svelte`, `controlGondola.ts`, `recorrida.svelte.ts`, y el modo Control en `Escaner.svelte`. Las pruebas de Vitest se escribieron antes, pero la corrida en rojo no llegó a arrancar (se usó `npx` en vez de `pnpm`).
- **La etiqueta la manda el celular, no el servidor:** con conexión se imprime en el momento, y si el control la pidiera al subir quedaría otra en la cola.
- **Después de contestar** no se vuelve a leer el código que sigue delante de la cámara.
- **«No, pedir etiqueta»** va sin ícono: con él, los dos botones no entraban en 360 px.
- **Arreglo fuera de la tarea:** `gestion-diseno-d.spec.ts` esperaba «Hoy» o «Ayer» y fallaba en la media hora que sigue a la medianoche, porque la pantalla muestra la fecha. Ahora espera el texto exacto de cada caso.
- `docs/sistema/frontend/celular.md` pasaba el tope de 200 líneas: la cámara quedó en `celular-camara.md`.
