# Revisión — dos e2e en rojo en el CI (cierre de PC-6)

Revisores: alcance, pruebas

Diff: `git diff main..corregir/pc-6-6` (solo `frontend/e2e/`, CHANGELOG y registro).

## Ronda 1 (revisor-pruebas, también alcance)
- Alcance: sin hallazgos. Solo dos specs de `frontend/e2e/`; no toca `src/` ni backend.
- Hipótesis 1 confirmada leyendo el código: `PanelCobrosRecibidos.svelte:95` y `VentanaCobrosRecibidos.svelte:98` tienen un `h2` «Cobros recibidos» cada uno; `App.svelte:58` cambia a `MarcoGestion` recién después del hash; `CobrosRecibidos.svelte` usa `CabeceraGestion` (`h1`, línea 26). Con `level: 1` el locator es único y solo existe con la pantalla de gestión montada.
- Hipótesis 2 confirmada: `ultimoComprobante()` devuelve el de mayor id y el worker del outbox crea el nuevo después del cobro.
- No debilita: sin el título la primera sigue roja; sin comprobante nuevo `caeNuevo` da `null` y el poll vence a los 20 s.
- Sin otras carreras evidentes en esas dos pruebas.
- VEREDICTO: SIN HALLAZGOS.
