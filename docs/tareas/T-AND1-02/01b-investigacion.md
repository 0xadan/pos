# Investigación: leer códigos con la cámara (T-AND1-02), 2026-12-29

## Recomendación
- Usar **un solo motor: `zxing-wasm` 3.1.9, solo el lector**, servido por el propio backend, detrás de una interfaz chica `leer(cuadro)`.
- Se comporta igual en todos los celulares, anda sin internet y sin Google Play, y se puede probar en la PC. No hace falta el polyfill.
- Alternativa: `BarcodeDetector` nativo, con esta librería de respaldo. No suma peso al usarlo, pero son dos comportamientos para probar. Solo nativo no alcanza.

## 1. BarcodeDetector nativo (Chrome Android)
- Existe desde Chrome 83. En escritorio solo anda en macOS y ChromeOS, así que no en la PC Linux. [compat][bcd] [Chrome][shape]
- Formatos en el código de Chromium para Android: EAN-13, EAN-8, UPC-A, UPC-E, CODE-128, ITF, QR y otros. Igual conviene consultar `getSupportedFormats()`. [Chromium][prov]
- Depende de Google Play Services. La primera vez puede tener que bajar el módulo, y mientras tanto `detect()` devuelve vacío **sin error**. [Chrome][shape] [Chromium][impl]
- Sin internet: no está documentado. Por lo anterior, no se puede garantizar antes del primer uso.
- Sin Play Services la interfaz puede existir y no funcionar (fuente secundaria). [Open Food Facts #2299][off]

## 2. Librerías WASM (registro npm)
| Librería | Versión (fecha) | Licencia | Nota |
| :--- | :--- | :--- | :--- |
| `zxing-wasm` | 3.1.9 (2026-12-11) | MIT (motor zxing-cpp, Apache-2.0) | Lector: 959 KB, 414 KB con gzip |
| `barcode-detector` | 3.2.6 (2026-12-11) | MIT | Polyfill sobre la anterior, fija 3.1.9 |
| `@zxing/library` | 0.23.0 (2026-04-29) | Apache-2.0 | JavaScript puro, sin WASM |
| `@undecaf/zbar-wasm` | 0.11.0 (2024-05-22) | LGPL-2.1+ | Licencia incómoda, poco movimiento |
| `html5-qrcode` 2.3.9, `quagga2` 1.15.0 | 2026-12 | Apache-2.0, MIT | No las evalué a fondo |

- Mantenimiento: los repos de `zxing-wasm` y `barcode-detector` (mismo autor) tienen actividad esta semana y no están archivados. Es, en la práctica, un solo mantenedor.
- Dependencia transitiva: `@types/emscripten` (solo tipos).
- **Por defecto baja el `.wasm` de jsDelivr.** Hay que pisarlo: `import url from 'zxing-wasm/reader/zxing_reader.wasm?url'` y `prepareZXingModule({ overrides: { locateFile } })` antes de la primera lectura. [README][zx]
- CSP: con `default-src 'self'` la compilación de WASM queda bloqueada. Hace falta `'wasm-unsafe-eval'`, que no habilita `eval()`. [CSP3][csp]

## 3. getUserMedia en la app instalada
- Android ofrece «Permitir mientras visitás el sitio», «Permitir esta vez» y «No permitir nunca». Con «esta vez», vuelve a preguntar. [ayuda de Chrome][perm]
- El vencimiento exacto está documentado para escritorio, no para Android ni para apps instaladas. [Chrome][once] Además, Chrome necesita el permiso de cámara de Android.
- Ante `NotAllowedError`: mostrar «Sin permiso», cómo darlo y «Escribir el código» (ya está en `docs/diseno/android/02-app-flow.md`).
- Permissions-Policy: por defecto `camera` es `self`. [MDN][pp] No encontré que el servidor mande ese encabezado, así que **no hay que cambiar nada**.
- Cámara trasera: `facingMode: {ideal: 'environment'}`, cerca de 1280x720. En celulares con varios lentes puede elegir uno que no enfoca de cerca.
- Foco y linterna: mirar `track.getCapabilities()` y recién ahí `applyConstraints({advanced: [{focusMode: 'continuous'}]})` o `[{torch: true}]`. Mostrar la linterna solo si existe. [Image Capture][ic]
- Bloqueo o cambio de app: la pista puede quedar `muted` o terminar (`ended`, no revive). [Media Capture][mc] No hay documentación específica de Chrome Android. Lo seguro es hacer `stop()` al ocultarse (`visibilitychange`) y volver a pedir al volver; también escuchar `ended`.

## 4. No leer mal ni dos veces (criterio propio, no es norma)
- Pedir solo `ean_13`, `ean_8`, `upc_a` y `upc_e`. Sumar `code_128` o ITF solo si el local tiene esos códigos; ITF da lecturas parciales.
- Validar el dígito verificador y exigir 2 lecturas iguales seguidas.
- Tras aceptar, no repetir el mismo código hasta que salga del cuadro (alrededor de 1,5 s sin verlo). Pausar la lectura con una hoja abierta. «Deshacer» ya está en el diseño.
- Un solo análisis a la vez, unos 8 a 10 por segundo, recortando al marco.
- UPC-A puede llegar como 13 dígitos con un 0 adelante: fijar un formato único y probarlo contra la búsqueda del catálogo (no revisé cómo compara el backend).
- Vibración: `navigator.vibrate` pide un toque previo en la página (vale para toda la sesión); en silencio o No molestar puede no vibrar. [MDN][vib]
- Sonido: crear o reanudar el `AudioContext` dentro del toque que abre la cámara. La excepción para apps instaladas no está confirmada para Web Audio. [autoplay][auto]

## 5. Qué habría que cambiar
- `backend/internal/shared/web/web.go`: sumar `script-src 'self' 'wasm-unsafe-eval'` **solo en la entrada de celulares**, y ajustar `celular_test.go`. Si se usa un Web Worker, su archivo también tiene que llevar esa CSP (hoy los assets ya salen con la del sitio).
- No hacen falta `media-src` (se usa `srcObject`) ni cambios en `connect-src`.
- Service worker (`sw.js.tmpl`, `celular.go`): el `.wasm` tiene que entrar en la lista guardada. Probarlo, sobre todo con worker, porque quizá no figure en el manifest de Vite.
- `.claude/rules/dependencias.md`: anotar la versión exacta. ADR nuevo por la librería y la excepción de CSP. `seguridad.md`: sin cambios obligatorios.
- **RF-42**: no nombra librería ni API, no hace falta tocarlo.
- **Diferencia en el plan**: la librería WASM figura en T-AND2-02 (AND-2), pero T-AND1-02 ya pide el escáner con modos Consultar y Etiqueta. Hay que adelantarla o dejar T-AND1-02 sin cámara confiable.

## Pregunta para el Dueño
«Para leer códigos con la cámara del celular hace falta sumar una librería gratuita (`zxing-wasm` 3.1.9, licencia MIT, unos 400 KB que se bajan de tu propia PC). Anda sin internet y no depende de Google. Pide un permiso técnico acotado en la seguridad de la app del celular. ¿La aprobás y la adelantamos de T-AND2-02 a esta tarea? Recomendado: sí.»

## Qué se prueba en la PC y qué solo en un celular
- En la PC: Playwright con Chromium y video de cámara falso (`--use-file-for-fake-video-capture`), la CSP, el `.wasm` en caché y las reglas de repetidos.
- Solo en celular real: permiso en la app instalada (cerrar, reabrir, otro día), enfoque de cerca y lente elegido, linterna, góndola con poca luz, etiquetas curvas o brillantes, velocidad y batería, bloqueo y cambio de app, vibración, sonido y modo avión.

[shape]: https://developer.chrome.com/docs/capabilities/shape-detection
[bcd]: https://raw.githubusercontent.com/mdn/browser-compat-data/main/api/BarcodeDetector.json
[prov]: https://chromium.googlesource.com/chromium/src/+/main/services/shape_detection/android/java/src/org/chromium/shape_detection/BarcodeDetectionProviderImpl.java
[impl]: https://chromium.googlesource.com/chromium/src/+/main/services/shape_detection/android/java/src/org/chromium/shape_detection/BarcodeDetectionImpl.java
[off]: https://github.com/openfoodfacts/open-prices-frontend/issues/2299
[zx]: https://github.com/Sec-ant/zxing-wasm
[csp]: https://www.w3.org/TR/CSP3/
[perm]: https://support.google.com/chrome/answer/2693767?co=GENIE.Platform%3DAndroid
[once]: https://developer.chrome.com/blog/one-time-permissions
[pp]: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Permissions-Policy/camera
[ic]: https://www.w3.org/TR/image-capture/
[mc]: https://www.w3.org/TR/mediacapture-streams/
[vib]: https://developer.mozilla.org/en-US/docs/Web/API/Navigator/vibrate
[auto]: https://developer.chrome.com/blog/autoplay
