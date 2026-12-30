---
paths:
  - "backend/go.{mod,sum}"
  - "frontend/{package.json,pnpm-lock.yaml}"
  - "frontend/src-tauri/Cargo.{toml,lock}"
  - ".github/workflows/**"
---
# Versiones fijas

Se carga sola al leer o editar un archivo de este tema: antes de sumar o cambiar una dependencia. Índice de reglas: `docs/sistema/README.md`.

## Regla

Las versiones exactas se anotan en este archivo, salvo sqlite (`base-de-datos.md`) y cripto y terminal (`seguridad.md`): Go y staticcheck en T-PC1-01; las demás librerías, al incorporar cada una (con aprobación del Dueño). No se cambian sin una decisión en `docs/decisiones/`.

## Backend

- **Backend:** Go 1.27.5 (fijada en `go.mod`; ADR 0117), un solo binario (`backend/cmd/server`). Análisis estático: staticcheck 2026.2.2 (`honnef.co/go/tools` v0.8.2), como `tool` en `go.mod`.

## Librerías del backend (sqlite: base-de-datos.md; cripto y terminal: seguridad.md)

- HTTP: `net/http` de la biblioteca estándar (patrones de ruta con método), sin framework.
- WebSocket: `github.com/coder/websocket` v1.8.15 (`/ws`; sesión por dispositivo con cookie `pos_sesion`, interfaz embebida en el binario; ver `docs/decisiones/0010-sesion-ws-frontend.md`).
- QR de la vinculación de celulares: `rsc.io/qr` v0.2.0 (la matriz la arma el backend; la pantalla la dibuja; ver `docs/decisiones/0143-vincular-celular-y-dueno-en-el-celular.md`).

## Frontend y Tauri

- Versiones exactas (`pnpm-lock.yaml` versionado, `pnpm install --frozen-lockfile`): Node 26.14.0 (solo para compilar; `devEngines`), pnpm 12.25.1, svelte 5.59.2, vite 8.4.0, `@sveltejs/vite-plugin-svelte` 7.3.2, tailwindcss y `@tailwindcss/vite` 4.3.5, typescript 6.0.3 (no 7: incompatible con svelte-check y typescript-eslint), vitest 5.1.2, `@playwright/test` 1.65.2, svelte-check 4.7.9, eslint 10.16.0 + `@eslint/js` 10.0.1, typescript-eslint 8.74.0, eslint-plugin-svelte 3.24.1, svelte-eslint-parser 1.13.0, globals 17.15.0, `@types/node` 26.6.11, `@fontsource-variable/inter` 5.3.2 (letra Inter, OFL; solo el woff2 latin, `@font-face` propio en `app.css`, sin descargas en tiempo de ejecución; ADR 0076), Liberation Sans y Serif 2.1.5 (OFL; solo los `.ttf` de los carteles en `frontend/src/components/carteles/letras/`, cargados con `FontFace` y como data URL dentro del SVG; ADR 0068).
- Lector de códigos de la cámara del celular: `zxing-wasm` 3.1.9 exacta (sin `^`; solo el lector). El `.wasm` sale del build de Vite y lo sirve la app del celular; la CSP de esa entrada suma `'wasm-unsafe-eval'` (ADR 0145, y `seguridad.md`).
- Tauri (ADR 0001): `@tauri-apps/cli` 2.13.0; crates `tauri` 2.13.0 y `tauri-build` 2.8.0 (`rust-version` 1.92, `Cargo.lock` versionado), en `frontend/src-tauri/`.
