---
name: frontend-svelte
description: Convenciones del frontend del POS — Svelte 5 con runas, TypeScript estricto, Vite, Tailwind CSS 4, pnpm, estructura de frontend/src (components, views, teclado, stores), cliente HTTP y WebSocket, importes como enteros, vectores compartidos con Go, pruebas Vitest y Playwright, offline sin CDNs, PWA futura y textos en rioplatense. Usala al escribir o revisar código en frontend/ (desde T-PC1-08).
---

# Frontend (Svelte 5)

Fuentes: `CLAUDE.md` (Stack, Arquitectura), RNF-09, 10.1, 11, T-PC1-08.

## Estructura
```text
frontend/src/
├── components/   # Buscador, ModalCobro, PanelGenericos, RecuadroPesable, Etiquetas…
├── views/        # CajaPC, VisorCliente, Admin… (MovilLocal, ModoMayorista en AND)
├── teclado/      # modos, lector, atajos (lógica pura + pruebas Vitest)
├── stores/       # estado (*.svelte.ts con runas), cliente API/WS
└── lib/          # dinero.ts (formato), api.ts, ws.ts
```

## Svelte 5
- Runas: `$state`, `$derived`, `$effect` (con moderación), `$props`. Estado compartido en módulos `*.svelte.ts`.
- Lógica (teclado, lector, cálculos de vista previa) en **TypeScript puro**, fuera de los componentes, para probarla con Vitest sin DOM.
- TypeScript `strict`. Sin `any` salvo en el borde con justificación.

## Tailwind 4
`@import "tailwindcss";` en el CSS de entrada; tema con variables. Tamaños grandes y alto contraste para la caja (último ítem destacado, total).

## Datos
- **El backend es la fuente de verdad.** El frontend no decide precios, ofertas ni reglas.
- Importes como enteros en centavos (`number` entero, seguro hasta 2^53). `formatear(c)` en `lib/dinero.ts` con los mismos vectores que Go (`testdata/dinero/formato.json`).
- Vista previa del pesable (gramos ↔ importe) con aritmética entera y los vectores de `testdata/dinero/pesables.json`.

## API y WebSocket
- `fetch` a `http://127.0.0.1:<puerto>` (misma origin en kiosco/Tauri). Errores con el mensaje del backend (ya en rioplatense).
- WebSocket (`/ws`) para eventos (pago aprobado, ticket actualizado, avisos). Reconexión con espera creciente; al reconectar, pedir el estado completo (no asumir que no se perdió nada).
- Sesión por dispositivo (token de `DISPOSITIVO`).

## Offline
La PC no tiene internet garantizada: nada de CDNs, fuentes de Google ni analytics. Todo empaquetado por Vite. Sonidos locales.

## Pruebas
- **Vitest:** modos de teclado, detección del lector (relojes falsos), cálculo de pesables, formato.
- **Playwright** (`make test-e2e`): flujos de caja contra el backend con adaptadores falsos (`make dev`). Usar `page.keyboard` con tiempos para simular el lector. Escenarios citados por ID.

## Textos
Español rioplatense, cortos, sin jerga: "Ese código no existe. ¿Lo creamos?", "Terminá el cobro antes de escanear", "Ingresá el PIN del Dueño".
