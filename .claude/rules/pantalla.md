---
paths:
  - "frontend/**"
  - "backend/internal/shared/atajos/**"
  - "config/atajos.json"
---
# Pantalla, teclado y lector

Se carga sola al leer o editar un archivo de este tema: cualquier cosa visible, los atajos y el lector. Índice de reglas: `docs/sistema/README.md`.

## Base

- **Frontend:** Svelte 5 (runas) + TypeScript + Vite + Tailwind CSS 4, en `frontend/`, con `pnpm` y Node LTS. Se usa en la PC con Tauri 2 (`docs/decisiones/0001-interfaz-pc.md`; Chromium en kiosco queda como plan B opcional) y, más adelante, como PWA.
- **Comunicación:** HTTP JSON + WebSocket. Toda función disponible en la PC tiene que estar expuesta por API, porque la fase Android reutiliza el mismo backend.
- **App del celular** (`celular.html`, `frontend/src/celular/`): otra entrada del mismo build, para táctil y con sus láminas en `docs/diseno/android/` (ADR 0142). La regla de mouse y teclado es de la caja; la app no la reemplaza ni la contradice.

## Compilación

- El build de Vite va embebido en el binario (`make build`): la PC del local no necesita Node.

## Diseño

- **Pantallas: primero el diseño, después el código.** El diseño vigente es el lienzo «POS desde cero» (`docs/diseno/desde-cero/`). Lo que no tiene lámina se dibuja y se aprueba antes de programarlo (`/pos:disenar`; caja, cobro, ofertas y cierre, solo el Dueño; `.agents/fases/pantallas.md`).
- **Interfaz gráfica** (ADR 0028): no depender solo de atajos de teclado; toda pantalla y acción debe ser operable con controles gráficos visibles y cómodos con mouse (botones, menús, paneles, tarjetas), manteniendo los atajos y el lector como aceleradores. La capa visual va separada de la lógica.
- Mensajes al usuario en español rioplatense, cortos y sin jerga técnica.

## Teclado y lector

- Los modos de teclado y la detección del lector viven en el frontend (`frontend/src/teclado/`); el backend valida las reglas igual (por ejemplo, rechaza agregar ítems a una venta con un cobro abierto).
- **Teclado** (RN-15): el mapa de atajos vive en `config/atajos.json` (documento maestro sección 5). En modo Escaneo las letras son comandos; en Búsqueda y Modal no. Una lectura del lector (ráfaga a menos de `lector_umbral_ms` terminada en `Enter`):
  - en Escaneo y Búsqueda, se agrega al ticket;
  - en un modal con campo de código (alta de producto, consultor, compras), llena ese campo;
  - en el modal de cobro, el recuadro de pesable y los demás modales, se ignora con sonido de error.
