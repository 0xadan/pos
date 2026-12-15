# Modo autónomo — decisiones vigentes y bitácora

Lo leen los carriles en cada iteración (`.agents/flujos/autonomo.md`). **Mantenelo corto** (≤ 60 líneas): la historia vieja va a `docs/tareas/historial/`.

- Nivel de autonomía, límite, modo y carriles: `.agents/config/autonomia.json` (`/pos:autonomia` o `make autonomia`).
- Lanzar: `make autonomo` · Ver cómo va: `make autonomo-estado` · Frenar: `make autonomo-parar`.
- Pendientes tuyos: `docs/tareas/PARA-EL-DUENO.md`.

## Decisiones del Dueño
- (2026-12-14) **Backend primero.** PC-4 a PC-6 se hacen en modo `backend`: cada tarea cierra su parte de Go y API y queda `cerrada salvo [Frontend]`; la pantalla se anota en `docs/tareas/FRONTEND-PENDIENTE.md`. El frontend empieza cuando el Dueño lo diga, con el diseño hecho en Claude Design.
- (2026-12-12) Pasos `[Persona]` y servicios reales: se hace todo lo automatizable con adaptadores falsos y la tarea queda `cerrada salvo [Persona]`, sin tildar. Nunca ARCA de producción ni credenciales reales.
- (2026-12-11) Alcance congelado: las ideas nuevas van a `docs/ideas.md`. Los cambios al documento maestro son solo propuestas.
- (2026-12-11) Rubros: no se cargan filas en `CUIT_RUBRO`; todos los CUIT facturan todo y se alternan por el tope.

## Bitácora
| Fecha | Unidad | Resultado | Commit | Pruebas | Tiempo y notas |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 2026-12-15 | T-PC4-02 | cerrada salvo [Frontend] | (merge) | lint verde; go test verde salvo 2 que fallan igual en main; vitest verde | 5 revisores, 1 bloqueante corregido (costos con mayúsculas); riesgo alto: PIN, migración y cobros |
