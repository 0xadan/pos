# 0145 — Lector de códigos de la cámara: zxing-wasm 3.1.9 embebido y CSP con `wasm-unsafe-eval` en la app del celular

- Estado: aceptada (2026-12-29, Dueño, Parada 1; «zxing-wasm 3.1.9 aprobada», se adelanta de T-AND2-02)
- Tarea: T-AND1-02
- Requisitos: RF-23, RF-15 (escaneo y etiqueta desde el celular), RNF-04 (lo que sale de la app no lleva secretos)
- Amplía: 0142 (la entrada de celulares y su CSP). No cambia la caja.

## Contexto

El celular escanea productos con la cámara. El navegador no trae un lector de códigos de barras que funcione en todos los
celulares y que cubra EAN y UPC. Hace falta una librería que lea en el propio celular, sin mandar la imagen a internet, y
que el service worker pueda guardar para usar sin señal. Una librería de WebAssembly necesita compilar y ejecutar código
en tiempo de ejecución, y la CSP de la entrada del celular (0142) solo permite `script-src 'self'`.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| **A. `zxing-wasm` 3.1.9 exacta, solo el lector, con el `.wasm` servido por la propia app** | Se comporta igual en todos los celulares; anda sin internet y sin Google Play; se puede probar en la PC | ~959 KB en el build; `wasm-unsafe-eval` en la CSP del celular; un solo mantenedor |
| B. `BarcodeDetector` nativo del navegador | Sin dependencia ni peso | En escritorio solo macOS y ChromeOS, no la PC Linux; en Android depende de Google Play Services y `detect()` puede devolver vacío sin error. Solo, no alcanza |
| C. `barcode-detector` (polyfill sobre zxing) con el nativo | Un solo código de uso | Dos comportamientos para probar; no hace falta |
| D. `@zxing/library` (JavaScript puro, sin WASM) | No necesita `wasm-unsafe-eval` | La investigación no la evaluó a fondo; queda de respaldo si el Dueño no quiere WebAssembly en la CSP |

## Decisión

1. **Dependencia.** `zxing-wasm` 3.1.9 exacta en `frontend/package.json` (sin `^`) y en `pnpm-lock.yaml`. Se importa
   `zxing-wasm/reader/zxing_reader.wasm?url`: el `.wasm` sale del build de Vite y lo sirve la app del celular. Se carga la
   primera vez que se abre la cámara (`import()` dinámico) y `locateFile` apunta a esa URL. No hay Web Worker.
2. **Lectura.** Solo `EAN13`, `EAN8`, `UPCA` y `UPCE`, una sola simbología por cuadro. Un código vale con dos lecturas
   iguales y el dígito verificador bien (`lecturas.ts`). El lector informa UPC-A como EAN-13 con un cero adelante y UPC-E
   expandido a 13: la app lo vuelve a su forma corta antes de usarlo.
3. **Cámara.** Se apaga al ocultarse la app (`visibilitychange`). Sin permiso de cámara, la pantalla ofrece «Escribir el
   código». Ninguna imagen sale del celular.
4. **CSP.** Solo la entrada de celulares suma `'wasm-unsafe-eval'` a `script-src`. Dónde vale: `RutasCelular` en
   `backend/internal/shared/web/celular.go` arma la CSP de `celular.html` (y de `sw.js`), servida por el listener del celular
   (`127.0.0.1:7071`, detrás de `tailscale serve`). La caja (`web.go`, `default-src 'self'`) no cambia. Con esa directiva
   sigue sin valer `unsafe-eval` para JavaScript: solo permite compilar WebAssembly.
5. **Tipo y caché.** El `.wasm` sale con `application/wasm`, que el navegador necesita para compilarlo en streaming, y entra
   en la lista de archivos del service worker (`assets` del manifiesto de Vite), para que funcione sin señal. Lo verifica
   `celular_test.go`.

## Consecuencias

- Una dependencia más en el frontend, con versión fija. Subirla pide una decisión nueva (`docs/decisiones/`).
- La CSP del celular es un poco más amplia que la de la caja: solo para WebAssembly, no para JavaScript dinámico.
- Cambios en `CLAUDE.md`: ninguno (la regla de dependencias sigue igual).
- Sin comprobar con un celular real: el arranque del lector con la cámara en un Android de gama baja, y la lectura de un
  UPC-E impreso en una etiqueta chica.

## Cómo se revierte

- Quitar `zxing-wasm` de `package.json` y del lock, y el `import` de `celular/lib/camara.ts`; el escaneo vuelve a «Escribir el
  código».
- Quitar `'wasm-unsafe-eval'` de la CSP de `celular.go` y su prueba.
