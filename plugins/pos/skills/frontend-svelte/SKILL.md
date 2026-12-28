---
name: frontend-svelte
description: Convenciones del frontend del POS — Svelte 5 con runas, TypeScript estricto, Vite, Tailwind CSS 4, pnpm, estructura de frontend/src (components, views, teclado, stores), cliente HTTP y WebSocket, importes como enteros, vectores compartidos con Go, pruebas Vitest y Playwright, offline sin CDNs, PWA futura y textos en rioplatense. Usala al escribir o revisar código en frontend/ (desde T-PC1-08).
---

# Frontend (Svelte 5)

Fuentes: `CLAUDE.md` (Stack, Arquitectura), `.claude/rules/pantalla.md`, RNF-09, 10.1, 11, T-PC1-08.

## Estructura
```text
frontend/src/
├── components/   # base/ (piezas comunes, ver LEEME.md), marco/, gestion/, caja/, cobro/, cierre/, productos/… y los Modal* de la caja
├── views/        # CajaPC, VisorCliente, Hoy, Productos, Ofertas, Compras, Clientes, Informes, Configuracion… (las del celular, en AND)
├── teclado/      # modos, lector, mapa, bloqueo, despacho de la caja (lógica pura + pruebas Vitest)
├── stores/       # estado (*.svelte.ts con runas), cliente API/WS
└── lib/          # dinero.ts (formato), api.ts, ws.ts
```

## Svelte 5
- Runas: `$state`, `$derived`, `$effect` (con moderación), `$props`. Estado compartido en módulos `*.svelte.ts`.
- Lógica (teclado, lector, cálculos de vista previa) en **TypeScript puro**, fuera de los componentes, para probarla con Vitest sin DOM.
- TypeScript `strict`. Sin `any` salvo en el borde con justificación.

## Tailwind 4
`@import "tailwindcss";` en el CSS de entrada; los colores, la letra y las esquinas son los tokens de `@theme` en `app.css`. Todo lo visible sigue la skill `diseno-pantallas` y usa las piezas de `components/base/`.

## Datos
- **El backend es la fuente de verdad.** El frontend no decide precios, ofertas ni reglas.
- Importes como enteros en centavos (`number` entero, seguro hasta 2^53). `formatearPantalla(c)` en `lib/dinero.ts` con los mismos vectores que Go (`testdata/dinero/formato.json`).
- Vista previa del pesable (gramos ↔ importe) con aritmética entera y los vectores de `testdata/dinero/pesables.json`.

## API y WebSocket
- Siempre por `lib/api.ts`, con rutas relativas al mismo origen (`/api/…`), nunca `fetch` directo a una dirección fija. Errores con el mensaje del backend (ya en rioplatense).
- WebSocket (`/ws`) para eventos (pago aprobado, ticket actualizado, avisos). Reconexión con espera creciente; al reconectar, pedir el estado completo (no asumir que no se perdió nada).
- Sesión por dispositivo (cookie `pos_sesion`, HttpOnly, que pone el backend al emparejar).

## Offline
La PC no tiene internet garantizada: nada de CDNs, fuentes de Google ni analytics. Todo empaquetado por Vite. Sonidos locales.

## Pruebas
- **Vitest:** modos de teclado, detección del lector (relojes falsos), cálculo de pesables, formato.
- **Playwright** (`make test-e2e`): flujos de caja contra el backend con adaptadores falsos, que levanta solo `e2e/servidor.sh` (puerto 7171 en adelante, sin `make dev`). El lector se simula con `escanearConLector` de `e2e/ayudas.ts`, nunca con `page.keyboard`. Escenarios citados por ID.

## Textos
Español rioplatense, cortos, sin jerga: "No encontramos el código 779…", "Terminá el cobro antes de escanear", "Ingresá el PIN del Dueño".
