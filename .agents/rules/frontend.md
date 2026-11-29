---
trigger: glob
description: Reglas al editar el frontend Svelte de la caja
globs: "frontend/**"
---

# Frontend

- Svelte 5 con runas, TypeScript estricto, Tailwind 4 (skill `frontend-svelte`).
- El backend es la fuente de verdad de importes y reglas; importes como enteros en centavos, sin `parseFloat`/`toFixed`.
- Modos de teclado y lector en `frontend/src/teclado/` según RN-15 (skill `teclado-lector`); mapa en `config/atajos.json`.
- Sin CDNs ni recursos remotos (offline).
- Textos en rioplatense, cortos.
- Pruebas: Vitest para lógica, Playwright para flujos de caja (`make test-e2e`).
