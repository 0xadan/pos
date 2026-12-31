# El tablero del Dueño en el celular

Lo vendido hoy, lo que hay para resolver y lo que vence (RF-79, T-AND3-03; láminas `04q-pantallas.html`). Leelo si tocás el
Inicio del celular o la pantalla del día. Lo común de la app está en [la app del celular](celular.md).

- **Inicio del Dueño:** «Vendido hoy», que abre el día, y «Para resolver» (cobros, avisos, etiquetas y clientes que deben):
  solo lo que tiene algo. «Todo al día» aparece solo si las cuatro consultas contestaron.
- **Las cuentas vienen hechas** de `GET /api/celular/tablero` ([cómo suma](../modulos/contabilidad-caja.md#el-tablero-del-celular)).
  La ganancia sale de `GET /api/informes/rentabilidad`. Los textos, en `celular/lib/tableroCelular.ts`.
- **Lo último visto** vive en `celular/stores/tablero.svelte.ts`, solo en memoria: sin conexión se ve con su hora y, si no es de
  hoy, con su día. Se pierde al cerrar la app y se olvida al cambiar de persona.
- **Se vuelve a leer** al volver la conexión y al volver a la app (`celular/lib/alVolver.ts`).
- **El Cajero** ve en Inicio cuántos productos vencen, sin plata.

## Pruebas que lo cuidan

- `frontend/e2e/celular-tablero.spec.ts`: el día contra el Cierre X, sin conexión, al volver y al cambiar de persona.
- `frontend/src/celular/lib/tableroCelular.test.ts` y `frontend/src/celular/stores/tablero.svelte.test.ts`.
