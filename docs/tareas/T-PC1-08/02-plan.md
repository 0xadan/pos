# Plan — T-PC1-08 Frontend base, WebSocket y decisión de interfaz

Estado: **borrador**

## Resumen (lo que ve el Dueño)
Al abrir `http://127.0.0.1:7070/` (en Tauri o en Chromium en kiosco) aparece la interfaz del POS servida por el propio programa. La primera vez pide el PIN del Dueño para **emparejar** esa pantalla como «Caja PC» (queda auditado); después no lo vuelve a pedir. Un indicador muestra si hay conexión en vivo con el sistema. Hay dos pantallas de prueba: **ticket simulado de 50 ítems** (para medir RAM, RNF-02) y **verificación de teclas** (CP-46, RNF-16). El Dueño corre un script que mide la memoria (PSS) en la PC del local con cada opción y completa el ADR 0001.

Se propone partir en tres:
- **(a)** backend (sesión por dispositivo, WebSocket, frontend embebido, rutas con sesión) + esqueleto Svelte + pantalla de emparejar + `Makefile` (Vitest, Playwright, eslint).
- **(b)** bloqueo de teclas y gestos, pantallas de prueba (50 ítems y teclas), Tauri, script de kiosco, script de medición, paquete para pendrive y ADR 0001 con tablas en blanco.
- **(c) [Persona]**: medición y verificación en la PC del local; se completa el ADR 0001, se elige la opción y, si gana el kiosco, se borra `src-tauri/`. Cierra la tarea.

## Versiones propuestas (parada 1, hueco 15)
Verificadas con `npm view … peerDependencies engines` y crates.io el 2026-12-01.

| Paquete | Versión | Nota |
| :--- | :--- | :--- |
| Node (LTS) | 26.14.0 | `.node-version`; `engines.node` `>=26.14 <27`. Solo para compilar: la PC del local no necesita Node (el frontend va embebido en el binario). |
| pnpm | 12.25.1 | `packageManager` en `package.json`. |
| svelte | 5.59.2 | |
| vite | 8.4.0 | engines node `^20.19 \|\| >=22.12` |
| @sveltejs/vite-plugin-svelte | 7.3.2 | peers: vite `^8`, svelte `^5.46.4` → OK |
| tailwindcss + @tailwindcss/vite | 4.3.5 | peer vite `^5.2 … ^8` → OK |
| vitest | 5.1.2 | peer vite `^6.4 \|\| ^7 \|\| ^8`; node `^22.12 \|\| ^24 \|\| >=26` → OK. Sin jsdom/happy-dom (la lógica es TS puro). |
| @playwright/test | 1.65.2 | Chromium de Playwright descargado una vez (`pnpm exec playwright install chromium`). |
| **typescript** | **6.0.3** (no 7.0.2) | **7.0.2 es incompatible**: `svelte-check` 4.7.9 pide `^5 \|\| ^6` y `typescript-eslint` 8.74.0 pide `>=4.8.4 <6.1.0`. |
| svelte-check | 4.7.9 | |
| eslint / @eslint/js | 10.16.0 / 10.0.1 | |
| typescript-eslint | 8.74.0 | eslint `^8.57 \|\| ^9 \|\| ^10` → OK |
| eslint-plugin-svelte / svelte-eslint-parser | 3.24.1 / 1.13.0 | eslint `^10` y svelte `^5` → OK |
| globals | 17.15.0 | |
| @types/node | 26.6.11 | para `playwright.config.ts` y `vite.config.ts` |
| @tauri-apps/cli | 2.13.0 | devDependency. **Sin** `@tauri-apps/api` (la ventana no usa IPC). |
| tauri (crate) / tauri-build | 2.13.0 / 2.8.0 | `rust-version = "1.92"` (mínimo de tauri 2.13.0); `Cargo.lock` versionado. En Mint, Rust por rustup (el de apt es viejo). |
| github.com/coder/websocket | v1.8.15 | sin dependencias transitivas nuevas (verificar en `go.sum`). |

Todas exactas (sin `^`), `pnpm-lock.yaml` versionado, `pnpm install --frozen-lockfile`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| **Backend (a)** | | |
| `backend/internal/shared/sesion/token.go` | nuevo | `NuevoToken()` (32 bytes de `crypto/rand`, base64url sin relleno) y `HashToken(t) string` (SHA-256 hex). El token vive como `registro.Secreto`. |
| `backend/internal/shared/sesion/contexto.go` | nuevo | `ConDispositivo(ctx, Dispositivo) context.Context` y `DispositivoDe(ctx) (Dispositivo, bool)`. Lo usan catálogo, IA y los comandos de terminal. |
| `backend/internal/shared/sesion/servicio.go` | nuevo | `Emparejar` (PIN + transacción con UPDATE de `dispositivo` y auditoría), `Verificar(token)`, `MarcarUso`. Consultas SQL en el mismo paquete (patrón de `usuarios`). |
| `backend/internal/shared/sesion/http.go` | nuevo | `Exigir(h)` (middleware) y rutas `GET /api/sesion`, `POST /api/sesion/emparejar`; cookie `pos_sesion`. |
| `backend/internal/shared/tiemporeal/difusor.go` | nuevo | Registro de conexiones abiertas, `Publicar(tipo, datos)` (para T-PC2-04/T-PC5-05), `CerrarDispositivo(id)`, `Cerrar()` al apagar. |
| `backend/internal/shared/tiemporeal/ws.go` | nuevo | `GET /ws` con `coder/websocket`: saludo, ping periódico, límite de lectura, `CloseRead`. |
| `backend/internal/shared/web/web.go` | nuevo | `//go:embed all:interfaz`; `Rutas(fs.FS)`: `GET /{$}` (index.html), `GET /assets/`; cabeceras CSP y cache. Sin `index.html` responde 503 "Falta compilar la interfaz". |
| `backend/internal/shared/web/interfaz/.gitkeep` | nuevo | Para que `go build` funcione sin compilar el frontend. |
| `backend/internal/shared/registro/registro.go` | modif. | Agregar `sesion` y `cookie` a los segmentos sensibles (deuda del ADR 0005). |
| `backend/internal/catalogo/servicio/servicio.go` | modif. | `actor` toma el dispositivo de `sesion.DispositivoDe(ctx)`; sin dispositivo → error interno (no hay vuelta a «Caja PC»). Se saca `CajaPCID` del puerto `Repositorio`. |
| `backend/internal/catalogo/adaptadores/sqlite/repositorio.go` | modif. | Quitar `CajaPCID`. |
| `backend/internal/compras_ia/servicio/servicio.go` | modif. | Quitar `Deps.DispositivoID`; el dispositivo sale del contexto. |
| `backend/internal/catalogo/adaptadores/http/*_test.go`, `compras_ia/.../*_test.go`, servicios `*_test.go` | modif. | Ayudas de prueba que inyectan el dispositivo en el contexto. |
| `backend/cmd/server/main.go` | modif. | Armar sesión, difusor y web; orden de envoltura `ProtegerOrigen(sesion.Exigir(mux))`; `srv.RegisterOnShutdown(difusor.Cerrar)`; quitar el comentario del criterio 21. |
| `backend/cmd/server/inicio.go` | modif. | Exponer lo necesario para armar `sesion.Servicio` (usuarios + auditoría). No se agrega acción al catálogo: `CONFIGURACION_CAMBIADA` ya está. |
| `backend/cmd/server/llmclave.go`, `duenopin.go` | modif. | Ponen «Caja PC» en el contexto con `sesion.ConDispositivo` (la terminal es la PC). |
| `backend/cmd/server/semilla_e2e.go` | nuevo | `//go:build e2e`: subcomando `e2e-semilla` que fija el PIN del Dueño sin terminal, solo si `POS_DIR_DATOS` está bajo el directorio temporal. **Nunca** entra en `make build`. |
| `backend/go.mod`, `go.sum` | modif. | `github.com/coder/websocket v1.8.15`. |
| **Frontend (a)** | | |
| `frontend/package.json`, `pnpm-lock.yaml`, `.npmrc` (`engine-strict=true`), `.node-version` | nuevo | Versiones fijas; scripts `dev`, `build`, `test`, `lint`, `check`, `e2e`, `tauri`. |
| `frontend/tsconfig.json`, `svelte.config.js`, `eslint.config.js` | nuevo | TS `strict`, runas, eslint plano. |
| `frontend/vite.config.ts` | nuevo | Svelte + Tailwind; servidor en `127.0.0.1:5173`; proxy de `/api`, `/ws` (ws) y `/salud` a `127.0.0.1:7070` con `changeOrigin` y **Origin reescrito** a `http://127.0.0.1:7070` (`proxyReq`/`proxyReqWs`); bloque `test` de Vitest (`environment: node`). |
| `frontend/index.html`, `src/main.ts`, `src/app.css` | nuevo | Entrada; `@import "tailwindcss"`; fuentes del sistema (offline); `touch-action: manipulation`, `overscroll-behavior: none`, `user-select: none` salvo campos. |
| `frontend/src/App.svelte` | nuevo | Enrutado por hash (`#/`, `#/prueba-ram`, `#/prueba-teclas`) sin librería; si no hay sesión, muestra `Emparejar`. |
| `frontend/src/views/Emparejar.svelte`, `views/Inicio.svelte` | nuevo | PIN (campo `password`, `inputmode=numeric`); Inicio: "La caja llega en la próxima versión" + indicador. |
| `frontend/src/components/IndicadorConexion.svelte` | nuevo | "Conectado" / "Sin conexión con el sistema. Reintentando…" (texto a aprobar). |
| `frontend/src/lib/api.ts` | nuevo | `fetch` mismo origen (`credentials: 'same-origin'`), errores `{error:{codigo,mensaje}}`; `sin_sesion` → estado no emparejado. |
| `frontend/src/lib/reconexion.ts` | nuevo | Espera creciente pura (0,5 s → 30 s, con variación) para probar con Vitest. |
| `frontend/src/lib/ws.ts`, `stores/conexion.svelte.ts`, `stores/sesion.svelte.ts` | nuevo | Cliente WS con reconexión; al reconectar vuelve a pedir `GET /api/sesion`. |
| `frontend/playwright.config.ts`, `frontend/e2e/servidor.sh`, `frontend/e2e/*.spec.ts` | nuevo | `webServer`: compila con `-tags e2e`, datos en carpeta temporal, puerto `127.0.0.1:7171`, `e2e-semilla`, arranca. Specs según plan de pruebas. |
| `.gitignore` | modif. | `backend/internal/shared/web/interfaz/*` + `!…/.gitkeep`; `frontend/dist/`, `frontend/test-results/`, `frontend/playwright-report/`, `frontend/src-tauri/target/`. |
| `Makefile` | modif. | Ver "Makefile". |
| **Parte (b)** | | |
| `frontend/src/teclado/bloqueo.ts` | nuevo | Función pura `decidir(tecla) : 'bloquear' \| 'dejar'` (F1–F12, `Alt`+letra/dígito, `Alt` solo, `Ctrl+R/W/Q/P/F/S/O/N/T/L/U/H/J/D/G/+/-/0`, `Ctrl+Shift+I/J/C`, `F5`, `F7`, `F12`…). No decide acciones de caja (eso es T-PC1-11). |
| `frontend/src/teclado/instalar.ts` | nuevo | Listeners en fase de captura sobre `window`: `keydown`/`keyup` con `preventDefault`, `contextmenu`, `wheel` con Ctrl, `gesturestart`, `dragstart`; intenta `navigator.keyboard.lock()` si existe (Chromium en pantalla completa). |
| `frontend/src/teclado/teclasVerificar.ts` | nuevo | Lista única de teclas de CP-46 (sección 5 completa incluidas las de modales, `Alt+1`…`Alt+5`, bloqueadas) y gestos táctiles; la usan la pantalla y el ADR. |
| `frontend/src/views/PruebaTeclas.svelte` | nuevo | Tilda cada tecla al recibirla; muestra la última tecla (`key`, `code`, modificadores); marca las que nunca llegaron. |
| `frontend/src/lib/ticketSimulado.ts`, `views/PruebaRam.svelte` | nuevo | 50 ítems fijos con textos ya formateados (sin aritmética de dinero), total, último ítem destacado, WS abierto. Tecla `+` agrega un ítem y muestra el tiempo hasta pintar (dato orientativo de RNF-01). |
| `frontend/src-tauri/{Cargo.toml,Cargo.lock,build.rs,src/main.rs,tauri.conf.json,capabilities/caja.json,icons/}` | nuevo | Ventana a pantalla completa, sin decoraciones, que abre `http://127.0.0.1:7070/`; sin permisos de IPC; `bundle.targets` `deb` y `appimage`. |
| `scripts/interfaz/kiosco.sh` | nuevo | Chromium `--kiosk --app=http://127.0.0.1:7070/ --user-data-dir=<perfil> --no-first-run --noerrdialogs --disable-pinch --overscroll-history-navigation=0 --disable-features=Translate,TouchpadOverscrollHistoryNavigation --disable-session-crashed-bubble`; guarda el PID. |
| `scripts/interfaz/medir-ram.sh` | nuevo | `reposo` (MemTotal/MemAvailable), `tauri` y `kiosco`: RSS y PSS del backend; PSS sumado del árbol de procesos de la interfaz (`/proc/<pid>/smaps_rollup`, sin `smem`); imprime una fila Markdown para el ADR. |
| `scripts/interfaz/paquete.sh` | nuevo | Arma `dist/pos-medicion/` (binario con interfaz, `config/`, scripts, `.deb`/AppImage de Tauri si existe) para llevar en pendrive. |
| `docs/decisiones/0001-interfaz-pc.md` | nuevo | Contexto, opciones, método de medición, datos de la PC (en blanco), tabla de RAM en blanco, **tabla de teclas en blanco** (Tecla / Tauri / Kiosco / Observación), gestos, decisión pendiente. |
| `docs/decisiones/0010-sesion-ws-frontend.md`, `README.md` | nuevo/modif. | Sesión por dispositivo (cookie, hash, auditoría), WebSocket, frontend embebido, versiones. |
| `CLAUDE.md` (+ `generar.py`), `CHANGELOG.md` | modif. | Versiones fijas del frontend, coder/websocket, Tauri; quitar "Hasta T-PC1-08 no existe el frontend". |

## Diseño
- **Módulos:** todo en `shared` (sesión, tiempo real y web son transversales) + ajustes en `catalogo` y `compras_ia`. No hay sistemas externos nuevos: no hay puertos ni adaptadores falsos (la sesión y el WebSocket son infraestructura propia; se prueban con SQLite temporal y `httptest`).
- **Sesión por dispositivo:**
  - `POST /api/sesion/emparejar` `{"pin":"…"}` (sin sesión). En PC-1 empareja siempre el dispositivo «Caja PC» (`tipo='CAJA'`, sembrado en 0001). VISOR y PWA agregan su tipo en PC-5/AND-1.
  - Orden: `usuarios.RequierePIN` **antes** de la transacción (`Accion` = `CONFIGURACION_CAMBIADA`, `DispositivoID` = «Caja PC»; el rechazo queda auditado por `RequierePIN`). Después, en una transacción: `UPDATE dispositivo SET token_hash=?, ultimo_uso=?, updated_at=? WHERE id=? AND activo=1 AND deleted_at IS NULL` (1 fila o error) + `LOG_AUDITORIA` `CONFIGURACION_CAMBIADA`, entidad `dispositivo`, `entidad_id`, `usuario_id` y `autorizado_por` = Dueño, `detalle_json` `{"ajuste":"dispositivo_emparejado","operacion":"emparejado"|"reemparejado"}` (nunca token ni hash). Tras confirmar: `difusor.CerrarDispositivo(id)` (corta WS con el token viejo) y `Set-Cookie`.
  - Volver a emparejar reemplaza el token (el anterior deja de valer). Se reutiliza `CONFIGURACION_CAMBIADA` como en la clave de la IA (RN-21 "cambio de configuración"); no hace falta una acción nueva.
  - Cookie `pos_sesion=<token>; Path=/; HttpOnly; SameSite=Strict; Max-Age=34560000` (400 días, el tope de Chromium). Sin `Secure` (HTTP en loopback; la PWA con HTTPS lo suma en AND-1). `GET /api/sesion` con sesión válida **renueva** la cookie (mismo token) para que no venza nunca en una caja en uso.
  - `GET /api/sesion` (sin sesión obligatoria): `200 {"emparejado":false}` o `200 {"emparejado":true,"dispositivo":{"id","nombre","tipo"}}`.
  - `Exigir(h)`: rutas `/api/*` y `/ws` exigen cookie válida, salvo `GET /api/sesion` y `POST /api/sesion/emparejar`. `/salud` y los archivos estáticos son públicos (la pantalla de emparejar tiene que cargar). Sin sesión: `401 {"error":{"codigo":"sin_sesion","mensaje":"Esta pantalla no está emparejada. Pedile al Dueño que la empareje."}}`. Con sesión: `ConDispositivo(ctx, d)`.
  - `Verificar`: `SELECT id, nombre, tipo FROM dispositivo WHERE token_hash=? AND activo=1 AND deleted_at IS NULL` sobre el pool de lectura. `ultimo_uso` se actualiza solo al emparejar y al abrir el WebSocket (no en cada pedido: una sola conexión de escritura).
  - Errores de emparejar: `400 datos_invalidos`, `400 pin_formato`, `403 pin_incorrecto`, `409 falta_dueno` (mismos códigos que la IA), `500 error_interno`.
  - El usuario sigue siendo el Dueño en PC-1 (usuarios y `U` llegan en PC-4); la sesión solo fija el dispositivo. Esto reemplaza el criterio 21 de T-PC1-05.
- **Rutas que pasan a exigir sesión:** todas las de catálogo (`/api/rubros*`, `/api/categorias*`, `/api/productos*`, `/api/codigos/*`, `/api/proveedores*`, `/api/catalogo/importar/starpos*`, `/api/catalogo/categorizacion/aplicar`) e IA (`/api/ia/estado`, `/api/ia/clave`, `/api/ia/clave/borrar`, `/api/ia/categorizacion/sugerir`), más `/ws`.
- **CSRF y origen:** `ProtegerOrigen` queda igual y envuelve todo (también el upgrade de `/ws`). `SameSite=Strict` + Origin exacto. En las dos opciones la ventana abre `http://127.0.0.1:7070/`: mismo origen, sin ampliar `ProtegerOrigen` (hueco 6, opción a). En `coder/websocket.Accept` no se usa `InsecureSkipVerify` ni `OriginPatterns`.
- **WebSocket (`/ws`):** al conectar, el servidor manda `{"tipo":"hola","version":"…","dispositivo":{"id","nombre"}}`; ping cada 25 s (timeout 10 s, si falla se cierra); `SetReadLimit(1024)` y `CloseRead` (el cliente no manda mensajes en PC-1). `Publicar` no bloquea: cola de 16 mensajes por conexión; si se llena, se cierra esa conexión (el cliente reconecta y pide el estado completo). Al apagar, `Cerrar()` corta las conexiones (Shutdown no cierra conexiones secuestradas). Verificar que el `ReadTimeout` de 15 s del `http.Server` no corte el WS (plazos heredados al secuestrar la conexión): limpiar plazos tras `Accept` si hace falta.
- **Frontend servido por el backend:** `make build` compila Vite en `frontend/dist/` y lo copia a `backend/internal/shared/web/interfaz/` (sin borrar `.gitkeep`) antes de `go build`: **un solo binario**. Cabeceras: `Content-Security-Policy: default-src 'self'; connect-src 'self' ws://127.0.0.1:<puerto>; img-src 'self' data:; frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`; `index.html` con `no-cache`, `/assets/*` con `immutable`.
- **Datos:** **sin migración**. `dispositivo.token_hash` (único parcial), `ultimo_uso` y la fila «Caja PC» ya existen (0001). `DISPOSITIVO` es maestro: el UPDATE está permitido; `LOG_AUDITORIA` sigue de solo agregado.
- **Estados (7.4) y outbox:** no aplica (no toca venta, cobro ni comprobante; emparejar no tiene efectos posteriores).
- **Frontend:** Svelte 5 con runas; estado en `stores/*.svelte.ts`; lógica pura en `teclado/` y `lib/reconexion.ts`. Sin router ni librerías extra. Pantallas de prueba accesibles por hash; quedan hasta T-PC1-26, que decide si se ocultan.
- **Teclas (b):** el bloqueo se instala una vez en `main.ts`. Solo garantiza que las teclas **lleguen** y que el navegador no actúe; el mapa `config/atajos.json`, modos y ayuda `H` son de T-PC1-11. Los atajos del escritorio Cinnamon (`Alt+F4`, `Alt+Tab`, `Super`, `Ctrl+Alt+…`) no se pueden bloquear desde la página: se anotan en el ADR y se resuelven en T-PC1-26.
- **Tauri (b):** `build.frontendDist` = `http://127.0.0.1:7070`; ventana `fullscreen: true`, `decorations: false`; sin capacidades ni `withGlobalTauri`. Requiere el backend arrancado antes (el orden de arranque es de T-PC1-26; el script de medición arranca primero el backend). Compilar el `.deb`/AppImage en Mint (o un contenedor Ubuntu 24.04), no en otra distribución.
- **Medición (b, hueco 8):** PSS sumado del árbol de procesos de la interfaz (Chromium y WebKitGTK tienen varios procesos) + RSS del backend (lo que pide RNF-02) y su PSS; "RAM libre en reposo" = `MemAvailable` tras el login sin otras apps. El ADR registra: datos de la PC, reposo, backend, interfaz, total y % por opción, tiempo de arranque como dato (no criterio, hueco 9), y que la medición es con ticket simulado (re-medir en T-PC1-26).

### Makefile
- `frontend-deps`: `cd frontend && pnpm install --frozen-lockfile`.
- `dev`: backend (igual que hoy) en segundo plano + `pnpm dev` (Vite) en primer plano, con `trap` que corta los dos. Se entra por `http://127.0.0.1:5173/`.
- `test`: `go test ./...` + `pnpm test` (`vitest run`). Si falta `node_modules`, avisa "corré make frontend-deps".
- `test-e2e`: `pnpm exec playwright test` (el `webServer` compila la interfaz y el backend con `-tags e2e`, datos temporales, puerto 7171). Sin red.
- `lint`: lo de hoy + `pnpm lint` (eslint) + `pnpm check` (svelte-check).
- `build`: `build-frontend` (Vite + copia a `web/interfaz/`) y después el binario.
- `build-tauri` (b): `pnpm tauri build --bundles deb,appimage`.
- `paquete-medicion` (b): `build` + `scripts/interfaz/paquete.sh`.

## Plan de pruebas
No hay escenarios Gherkin `@PC-1` propios de esta tarea (ver análisis). Las pruebas cubren RNF-02, RNF-04, RNF-16, RN-21, sección 5 (bloqueo) y CP-46 en su parte automatizable; la verificación real de CP-46 y RNF-02 es [Persona] (parte c).

Convenciones: SQLite en `t.TempDir()`, `Reloj` falso para `ultimo_uso` y `creado_en`, PIN del Dueño fijado con la ayuda de `usuarios` (Argon2 con parámetros de prueba, como en T-PC1-04/07); sin `time.Sleep` (WebSocket con intervalos inyectables y espera por condición o canal); Vitest con temporizadores falsos (`vi.useFakeTimers`) y `WebSocket`/`fetch`/destino de eventos inyectados (sin jsdom). Cada archivo cita sus IDs en el comentario de cabecera.

### Parte (a) — Go, tabla y unitarias
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestNuevoToken_FormatoYUnicidad` | tabla Go | RNF-04 | `backend/internal/shared/sesion/token_test.go` | 43 caracteres base64url sin relleno (32 bytes); 1.000 tokens distintos; es `registro.Secreto` (su `String()`/`LogValue()` no muestra el valor). |
| `TestHashToken_VectorFijo` | tabla Go | RNF-04 | `…/sesion/token_test.go` | SHA-256 hex de un token conocido (vector fijo); 64 caracteres; el hash no contiene el token; vacío → hash de vacío (o error, según firma). |
| `TestDispositivoDe_ConYSinValor` | tabla Go | RNF-04 | `…/sesion/contexto_test.go` | `DispositivoDe` sobre contexto vacío → `false`; tras `ConDispositivo` devuelve id, nombre y tipo. |
| `TestFiltroSecretos` (filas nuevas) | tabla Go | RNF-04, ADR 0005 | `backend/internal/shared/registro/registro_test.go` | Claves `sesion`, `token_sesion`, `cookie`, `pos_sesion`, `Set-Cookie`/`Cookie` → `[oculto]`; `TestFiltroSecretos_SinFalsosPositivos` suma `dispositivo`, `emparejado`, `operacion`. |
| `TestDifusor_PublicarLlegaATodas` | tabla Go | S5 (WebSocket) | `backend/internal/shared/tiemporeal/difusor_test.go` | Con conexiones falsas registradas, `Publicar` llega a todas, en orden. |
| `TestDifusor_ColaLlenaCierraSoloEsa` | tabla Go | S5, riesgo "Publicar no bloquea" | `…/tiemporeal/difusor_test.go` | 17 mensajes a una conexión que no lee: `Publicar` vuelve sin bloquear; esa conexión se cierra; las demás siguen recibiendo. |
| `TestDifusor_CerrarDispositivo` | tabla Go | RN-21 (reemparejar) | `…/tiemporeal/difusor_test.go` | Cierra solo las conexiones del dispositivo indicado. |
| `TestDifusor_CerrarAlApagar` | tabla Go | RNF-08 (apagado ordenado) | `…/tiemporeal/difusor_test.go` | `Cerrar()` corta todas; `Publicar` y registrar después de `Cerrar` no entran en pánico ni quedan colgados. Correr con `-race`. |
| `TestWeb_SinInterfaz503` | tabla Go | S5, `make build` | `backend/internal/shared/web/web_test.go` | `fstest.MapFS` vacío → `GET /` 503 "Falta compilar la interfaz". |
| `TestWeb_IndexYAssets` | tabla Go | S5, seguridad | `…/web/web_test.go` | `GET /` sirve `index.html` con `Cache-Control: no-cache`; `/assets/x.js` con `immutable` y tipo MIME correcto; CSP exacta del plan, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `frame-ancestors 'none'`. |
| `TestWeb_RutasRaras` | tabla Go | seguridad | `…/web/web_test.go` | `/assets/` sin listado de carpeta (404); `/assets/../web.go` y `%2e%2e` → 404/400; ruta inexistente → 404; `POST /` → 405. |

### Parte (a) — Go, integración (SQLite temporal + `httptest`)
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestEmparejar_PINCorrecto_GuardaHashYAudita` | integración | RN-21, RF-46, RNF-04 | `backend/internal/shared/sesion/servicio_test.go` | `dispositivo.token_hash` = `HashToken(token)`, `ultimo_uso` = hora del reloj falso; una fila `LOG_AUDITORIA` `CONFIGURACION_CAMBIADA`, entidad `dispositivo`, `entidad_id` «Caja PC», `usuario_id` y `autorizado_por` = Dueño, `detalle_json` = `{"ajuste":"dispositivo_emparejado","operacion":"emparejado"}`; ni el token ni el hash aparecen en `detalle_json`. |
| `TestEmparejar_Reemparejar_InvalidaTokenViejo` | integración | RN-21, RNF-04 | `…/sesion/servicio_test.go` | Segundo emparejar → `operacion":"reemparejado"`; `Verificar(viejo)` falla, `Verificar(nuevo)` anda; dos filas de auditoría. |
| `TestEmparejar_Rechazos` | integración (tabla) | RN-21 | `…/sesion/servicio_test.go` | PIN incorrecto → `pin_incorrecto`, `token_hash` sigue NULL, rechazo auditado por `RequierePIN`; PIN con formato malo → `pin_formato`; sin Dueño → `falta_dueno`; dispositivo inactivo o con `deleted_at` → error, sin cambios ni auditoría de éxito. |
| `TestEmparejar_Atomico` | integración | RN-21, ADR 0005 | `…/sesion/servicio_test.go` | Un trigger de prueba hace fallar el INSERT en `log_auditoria`: el UPDATE de `dispositivo` se revierte (`token_hash` NULL). |
| `TestVerificar_Casos` | integración (tabla) | RNF-04 | `…/sesion/servicio_test.go` | Token válido → dispositivo; desconocido, vacío, de dispositivo inactivo o borrado → no; `Verificar` no escribe (`ultimo_uso` igual). |
| `TestMarcarUso` | integración | RNF-04 | `…/sesion/servicio_test.go` | Actualiza `ultimo_uso` con el reloj falso. |
| `TestExigir_RutasPublicasYProtegidas` | integración (tabla) | RNF-04, hueco 12 | `…/sesion/http_test.go` | Sin cookie: `/api/x` y `/ws` → 401 con `{"error":{"codigo":"sin_sesion","mensaje":"Esta pantalla no está emparejada. Pedile al Dueño que la empareje."}}`; `GET /api/sesion`, `POST /api/sesion/emparejar`, `/salud`, `/`, `/assets/*` pasan. Cookie inválida → 401. Cookie válida → el manejador ve `DispositivoDe(ctx)`. |
| `TestGetSesion_EstadosYRenueva` | integración | RNF-04, riesgo 400 días | `…/sesion/http_test.go` | Sin sesión → `200 {"emparejado":false}`; con sesión → `emparejado:true` + `dispositivo{id,nombre,tipo}` y `Set-Cookie` con el **mismo** token. |
| `TestPostEmparejar_Cookie` | integración | RNF-04 | `…/sesion/http_test.go` | `Set-Cookie: pos_sesion=…; Path=/; HttpOnly; SameSite=Strict; Max-Age=34560000`, **sin** `Secure`; el token no va en el cuerpo JSON. |
| `TestPostEmparejar_Errores` | integración (tabla) | RN-21 | `…/sesion/http_test.go` | JSON malo, campo desconocido o cuerpo enorme → 400 `datos_invalidos`; 400 `pin_formato`; 403 `pin_incorrecto`; 409 `falta_dueno`; sin `Set-Cookie` en ningún error. |
| `TestWS_Hola` | integración | S5 | `backend/internal/shared/tiemporeal/ws_test.go` | Cliente `coder/websocket` con cookie: primer mensaje `{"tipo":"hola","version":…,"dispositivo":{"id","nombre"}}`; `ultimo_uso` actualizado (`MarcarUso`). |
| `TestWS_OrigenAjeno` | integración | ADR 0003/0006 | `…/tiemporeal/ws_test.go` | Con `ProtegerOrigen` envolviendo: Origin `http://evil` o `tauri://localhost` → 403; sin `InsecureSkipVerify`. |
| `TestWS_MensajeGrandeCierra` | integración | S5, seguridad | `…/tiemporeal/ws_test.go` | Mensaje del cliente > 1024 bytes → el servidor cierra (código 1009). |
| `TestWS_PingSinRespuestaCierra` | integración | S5 | `…/tiemporeal/ws_test.go` | Con intervalo/timeout de ping inyectados cortos y un cliente que no responde pong → el servidor cierra. |
| `TestWS_SobreviveReadTimeout` | integración | riesgo "plazos heredados" | `…/tiemporeal/ws_test.go` | `http.Server` con `ReadTimeout` corto (inyectado): pasado ese plazo la conexión sigue viva y recibe un `Publicar`. |
| `TestWS_ReemparejarCortaConexion` | integración | RN-21, RNF-04 | `…/sesion/http_test.go` | Con un WS abierto, emparejar de nuevo → ese WS se cierra; reconectar con el token viejo → 401. |
| `TestActor_DispositivoDeLaSesion` | integración | RN-21, criterio 21 de T-PC1-05 | `backend/internal/catalogo/servicio/ayudas_test.go` + un caso en `productos_test.go` | Con un segundo dispositivo sembrado en la prueba, alta de producto → auditoría con ese `dispositivo_id` (no «Caja PC» fijo). Sin dispositivo en el contexto → error interno y nada escrito. |
| `TestCategorizacion_DispositivoDeLaSesion` | integración | RN-21 | `backend/internal/compras_ia/servicio/*_test.go` | Igual que la anterior para la IA (sin `Deps.DispositivoID`). |

### Parte (a) — Go, proceso (`run` real en `cmd/server`)
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `TestRun_RutasExigenSesion` | proceso (tabla) | RNF-04, hueco 12 | `backend/cmd/server/sesion_test.go` | Todas las rutas listadas en "Rutas que pasan a exigir sesión" (catálogo, importador, categorización, IA, `/ws`) → 401 `sin_sesion` sin cookie; `/salud` 200; `/` 200 o 503; `GET /api/sesion` 200 `emparejado:false`. |
| `TestRun_EmparejarYUsar` | proceso | RN-21, RNF-04 | `…/cmd/server/sesion_test.go` | Emparejar con PIN → cookie → `POST /api/rubros` 201 y su auditoría con `dispositivo_id` «Caja PC» tomado de la sesión. |
| `TestRun_SesionSobreviveReinicio` | proceso | RNF-04, RNF-08 | `…/cmd/server/sesion_test.go` | Apagar y volver a arrancar: la misma cookie sigue valiendo (sin PIN de nuevo). |
| `TestRun_TokenNuncaEnLogs` | proceso | RNF-04 | `…/cmd/server/logs_test.go` | Tras emparejar, usar API y abrir/cerrar WS, stderr y `log_auditoria` no contienen el token ni su hash. |
| `TestRun_WSApagadoOrdenado` | proceso | RNF-08 | `…/cmd/server/sesion_test.go` | Con un WS abierto, cancelar el contexto: `run` termina dentro del plazo de apagado y el cliente recibe cierre (`RegisterOnShutdown`). |
| `TestDuenoPIN_*`, `TestLLMClave_*` (ajuste) | proceso | RN-21 | `…/cmd/server/duenopin_test.go`, `llmclave_test.go` | Los comandos de terminal siguen auditando con «Caja PC» (ahora vía `ConDispositivo`). |
| `TestE2ESemilla_NoExisteSinTag` | proceso | seguridad (build tag) | `…/cmd/server/semilla_test.go` | Sin `-tags e2e`, `e2e-semilla` es comando desconocido. |
| `TestE2ESemilla_SoloEnTemporal` | proceso (`//go:build e2e`) | seguridad | `…/cmd/server/semilla_e2e_test.go` | Con `POS_DIR_DATOS` fuera de `os.TempDir()` (p. ej. `/var/lib/pos`, ruta relativa, `..`) → se niega y no toca nada; dentro → fija el PIN. Se corre en `make test-e2e` (`go test -tags e2e ./cmd/server -run E2ESemilla`). |

### Parte (a) — Frontend, Vitest (`environment: node`)
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `reconexion: espera creciente con tope` | Vitest | S5, hueco 10 | `frontend/src/lib/reconexion.test.ts` | 0,5 s → duplica → tope 30 s; variación dentro del rango con aleatorio inyectado (0 y 1 como bordes); `reiniciar()` vuelve a 0,5 s. |
| `api: errores y sin sesión` | Vitest | RNF-04 | `frontend/src/lib/api.test.ts` | `fetch` falso: `credentials: 'same-origin'`, URL relativa (mismo origen); `{error:{codigo,mensaje}}` → error tipado con el mensaje; 401 `sin_sesion` → estado "no emparejado"; fallo de red → mensaje "sin conexión"; respuesta no JSON → error genérico en castellano. |
| `ws: reconecta y repide sesión` | Vitest | S5, hueco 10 | `frontend/src/lib/ws.test.ts` | `WebSocket` falso + temporizadores falsos: `hola` → "Conectado"; cierre → "Sin conexión…" y reintento según `reconexion`; al reconectar llama `GET /api/sesion`; cierre por 401/reemparejado → estado "no emparejado"; `detener()` no deja temporizadores. |

### Parte (a) — Playwright (`make test-e2e`, backend con `-tags e2e`, datos temporales, `127.0.0.1:7171`)
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `emparejar: primera vez, PIN malo y bueno` | Playwright | RN-21, RNF-04 | `frontend/e2e/emparejar.spec.ts` | Sin cookie muestra Emparejar; PIN equivocado → mensaje y sigue ahí; PIN correcto → Inicio con "Conectado"; recargar no pide PIN; `document.cookie` no ve `pos_sesion` (HttpOnly). |
| `conexion: corte y reconexión` | Playwright | S5, hueco 10 | `frontend/e2e/conexion.spec.ts` | Con `page.routeWebSocket` se corta el WS → "Sin conexión con el sistema. Reintentando…"; al liberar, vuelve a "Conectado" sin recargar. |
| `offline: solo mismo origen` | Playwright | offline primero, CSP | `frontend/e2e/offline.spec.ts` | Todas las peticiones van a `127.0.0.1:7171` (sin CDN ni fuentes web); ninguna `securitypolicyviolation` ni error de consola. |

### Parte (b) — teclas, pantallas de prueba y scripts
| Prueba | Tipo | Cubre | Archivo | Qué verifica |
| :--- | :--- | :--- | :--- | :--- |
| `teclasVerificar: lista completa` | Vitest | RNF-16, CP-46, sección 5, hueco 4 | `frontend/src/teclado/teclasVerificar.test.ts` | Contra una lista esperada escrita a mano desde la tabla de la sección 5: están todas (incluidas las de modales `1`–`5`, `F5`–`F8`, `J`, `P`, `Enter`, `Esc`, `Supr`, `↑`/`↓`, `Alt+S`), explícitamente `F3`, `F6`, `F7`, `F11`, `Alt+E`, `Alt+T`, `Alt+V`; más `Alt+1`…`Alt+5`, bloqueadas (`F5`, `Ctrl+R`, `F12`) y gestos (hueco 5). Sin duplicados; cada entrada tiene descripción. |
| `bloqueo: decidir` | Vitest (tabla) | RNF-16, sección 5 último párrafo | `frontend/src/teclado/bloqueo.test.ts` | `bloquear`: F1–F12, `Alt` solo, `Alt`+letra y `Alt`+dígito, `Ctrl+R/W/Q/P/F/S/O/N/T/L/U/H/J/D/G/+/-/0`, `Ctrl+Shift+I/J/C`, `Ctrl+F5`, `Shift+F10`. `dejar`: letras y dígitos solos, `*`, `,`, `.`, `Enter`, `Esc`, `Backspace`, `Supr`, flechas, `Tab` (a confirmar), letras con `Shift`. |
| `instalar: preventDefault en captura` | Vitest | RNF-16 | `frontend/src/teclado/instalar.test.ts` | Con un `EventTarget` y eventos falsos: escucha en fase de captura; `keydown`/`keyup` de tecla bloqueada → `preventDefault`; tecla dejada → no; `contextmenu`, `dragstart`, `gesturestart` y `wheel` con Ctrl → `preventDefault`; `wheel` sin Ctrl → no; llama `navigator.keyboard.lock()` si existe y no falla si no existe; devuelve una función que desinstala. |
| `ticketSimulado: 50 ítems` | Vitest | RNF-02, hueco 1 | `frontend/src/lib/ticketSimulado.test.ts` | 50 ítems con textos fijos (sin aritmética de dinero ni `float`); total ya formateado; `agregar()` → 51 y el último queda destacado. |
| `teclas: llegan a la página` | Playwright | CP-46 (parte automatizable), RNF-16 | `frontend/e2e/teclas.spec.ts` | En `#/prueba-teclas`, `page.keyboard.press` de cada tecla de `teclasVerificar` → queda tildada; `F5` y `Ctrl+R` no recargan (una marca en `window` sobrevive); clic derecho no abre menú (`contextmenu` cancelado). **No** prueba atajos del navegador en kiosco ni del escritorio (eso es [Persona]). |
| `prueba-ram: 50 ítems y WS` | Playwright | RNF-02, RNF-01 (orientativo) | `frontend/e2e/prueba-ram.spec.ts` | `#/prueba-ram` muestra 50 filas, total e indicador "Conectado"; `+` agrega la fila 51 y muestra un tiempo en ms (no se asierta el valor). |
| `medir-ram: suma PSS` | proceso (shell) | RNF-02, hueco 8 | `scripts/interfaz/medir-ram_test.sh` + `testdata/interfaz/proc/` | Con un `/proc` falso (variable `PROC_DIR`): suma PSS de un árbol de 3 procesos, RSS del backend, `MemAvailable`, % y fila Markdown exacta. Lo corre `make test`. |

### [Persona] — parte (c), en la PC del local (fuera de `make test`)
| # | Cubre | Qué hace el Dueño | Dónde queda |
| :--- | :--- | :--- | :--- |
| P-1 | RNF-02 | `medir-ram.sh reposo`, luego `tauri` y `kiosco` con `#/prueba-ram` abierta: backend ≤ 100 MB RSS y total ≤ 50 % de `MemAvailable` en reposo. | ADR 0001, tabla de RAM |
| P-2 | CP-46, RNF-16 | Recorrer `#/prueba-teclas` en Tauri y en kiosco con el teclado físico; anotar las que no llegan o abren algo del navegador/escritorio. | ADR 0001, tabla de teclas |
| P-3 | hueco 5 | Gestos táctiles: pellizcar, deslizar para volver, toque largo, que no salga el teclado en pantalla. | ADR 0001, filas de gestos |
| P-4 | RNF-01 (orientativo) | Tiempo que muestra `+` en `#/prueba-ram` en cada opción. | ADR 0001 (dato) |
| P-5 | riesgo cookie | Reiniciar la PC con cada opción: no vuelve a pedir PIN (cookie persistente en WebKitGTK y Chromium). | ADR 0001 |
| P-6 | hueco 9 | Tiempo de arranque en frío con HDD (dato, no criterio). | ADR 0001 |

### Casos borde incluidos
- Reemparejar con WS abierto; token viejo después de reemparejar; dispositivo inactivo o borrado.
- Falla de auditoría a mitad de transacción (rollback del token).
- Cola del difusor exactamente en 16 (no cierra) y en 17 (cierra).
- `ReadTimeout` del servidor superado con el WS abierto; apagado con WS abierto.
- `Alt` solo, `Alt+dígito`, `Ctrl+Shift+I`, letras con y sin `Shift`.
- Ruta de datos de `e2e-semilla` fuera del temporal, relativa o con `..`.
- Reconexión: espera en el tope de 30 s y aleatorio en los bordes.

### Notas para el orquestador (afectan el diseño, no amplían alcance)
1. Para probar sin `Sleep`: el intervalo y timeout del ping de `/ws` y el `ReadTimeout` tienen que ser inyectables (con los valores del plan por defecto).
2. `instalar.ts` tiene que recibir el destino de eventos (por defecto `window`) y `ws.ts` una fábrica de `WebSocket` y el reloj, para probar en Vitest sin jsdom.
3. `medir-ram.sh` necesita `PROC_DIR` (por defecto `/proc`) para la prueba con datos falsos; si no se acepta, esa fila pasa a verificación manual.
4. Falta definir si `Espacio`, `Tab`, `Ctrl+C/V/X/A` y `Backspace` se bloquean o se dejan (afecta a los campos de Búsqueda en T-PC1-11). La prueba de `bloqueo` asume "dejar" salvo `Tab` (marcado "a confirmar").
5. `make test-e2e` agrega `go test -tags e2e` del subcomando de semilla.

### Evidencia de rojo esperada
- Go: no compila (`sesion`, `tiemporeal`, `web` no existen; `DispositivoDe` sin definir); `TestRun_RutasExigenSesion` falla con 200 en vez de 401; filas nuevas de `TestFiltroSecretos` fallan por aserción.
- Vitest/Playwright: módulos inexistentes / `webServer` sin el subcomando `e2e-semilla`.

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `make build`.
- Criterio manual para el Dueño: `make dev-pin`, `make dev`, abrir `http://127.0.0.1:5173/`; PIN equivocado → mensaje y rechazo auditado; PIN correcto → Inicio con "Conectado"; recargar no pide PIN; cortar el backend → "Sin conexión…" y al volver se reconecta solo.
- [Persona] (c): en la PC del local, con el paquete del pendrive: `medir-ram.sh reposo`; luego cada opción con `#/prueba-ram` y `medir-ram.sh tauri|kiosco`; recorrer `#/prueba-teclas` con cada opción y gestos táctiles; completar ADR 0001 y elegir.

## Decisiones
- ADR necesarios: **0001** (interfaz; números y teclas en blanco hasta la parte c) y **0010** (sesión por dispositivo con cookie y hash, WebSocket, frontend embebido en el binario, versiones del frontend y de `coder/websocket`, build tag `e2e`).
- Propuestas al documento maestro: ninguna. Los gestos táctiles van como filas extra del ADR 0001 (hueco 5), sin tocar CP-46.
- Dependencias nuevas: las de la tabla de versiones (todas ya previstas por el stack de `CLAUDE.md`); TypeScript queda en 6.0.3 por compatibilidad. Ninguna fuera del stack.
- Recomendaciones de huecos no bloqueantes adoptadas (confirmar en la parada 1): 4a, 5a, 6a, 7a (Chromium), 8a, 9a, 10a, 11a, 12a, 13a.

## Revisores previstos
revisor-alcance, verificador, revisor-seguridad (sesión, token, cookie, PIN, CSP, `cmd/server`, build tag e2e, scripts), revisor-caja (bloqueo de teclas, mensajes, pantallas), revisor-datos (consultas y UPDATE de `dispositivo`, auditoría en la misma transacción).

## Fuera de alcance
- Caja, ticket, escaneo, sonidos (T-PC1-10); modos, `config/atajos.json`, ayuda `H`, lector (T-PC1-11); panel y `Alt+1`…`Alt+5` como acciones (T-PC1-12; acá solo se verifica que lleguen).
- Turno de caja con `dispositivo_id` (T-PC1-09).
- Eventos de negocio por WS (T-PC2-04), visor y token `VISOR` (T-PC5-05), PWA, token `PWA`, cookie `Secure` y Tailscale (AND-1).
- Desemparejar o listar dispositivos desde la interfaz; usuarios Cajero, `U` y bloqueo por PIN fallidos (PC-4).
- Instalación, `systemd`, autoarranque, configuración de Cinnamon y del teclado en pantalla (T-PC1-26).
- Pantallas de Importador, Proveedores y clave de IA (proponer tarea aparte, hueco 11).
- Formato de dinero en TS con los vectores compartidos (T-PC1-10).

## Riesgos
- TypeScript 7.0.2 rompe `svelte-check` y `typescript-eslint` → se fija 6.0.3.
- Chromium limita las cookies a 400 días → se renuevan en cada `GET /api/sesion`. WebKitGTK en Tauri: verificar que la cookie persista entre reinicios (si no, la caja pide PIN de nuevo; se anota en el ADR).
- Plazos heredados del `ReadTimeout` al secuestrar la conexión pueden cortar el WS a los 15 s → prueba específica.
- Proxy de Vite 8: confirmar que `proxyReq`/`proxyReqWs` reescriben Origin; si no, `make dev` da 403.
- Tauri compilado fuera de Mint puede no correr (glibc, `webkit2gtk-4.1`) → compilar en Mint o contenedor Ubuntu 24.04.
- Kiosco: `navigator.keyboard.lock()` solo funciona en pantalla completa por la API del navegador; `F7`, `F11`, `Alt` pueden escaparse → justamente lo mide CP-46; plan B: Tauri o reasignar en `atajos.json` (10.2).
- Atajos de Cinnamon y teclado en pantalla con la pantalla táctil no se bloquean desde la página → T-PC1-26.
- `.gitignore` tiene `dist/` global: por eso la carpeta embebida se llama `interfaz/`.
- Emparejar es otro punto donde se prueba el PIN sin bloqueo hasta PC-4; lo mitigan loopback, Host/Origin, auditoría y un Argon2 a la vez (igual que la IA).
- El binario con `-tags e2e` tiene un subcomando que fija el PIN sin terminal: solo se compila en `test-e2e`, se niega fuera de la carpeta temporal y una prueba verifica que `make build` no lo incluye.
- Ticket simulado ≠ caja real; CPU de entrada y HDD → re-medir en T-PC1-26.
- La tarea no cierra sin la parte (c) [Persona].

### Alternativas descartadas
- Token en `localStorage` + `Authorization`: legible desde JS y el WebSocket del navegador no manda cabeceras.
- Ampliar `ProtegerOrigen` a `tauri://localhost`: dos orígenes y cambio del ADR 0003/0006 sin necesidad.
- Servir el frontend desde una carpeta con una variable `POS_*` nueva: dos artefactos y otra variable.
- Token generado por comando y dejado en archivo (hueco 2b): el Dueño eligió emparejar con PIN.
- jsdom/happy-dom en Vitest: la lógica a probar es TS puro; el DOM se prueba con Playwright.
- Hash con HMAC/pepper del token: el token tiene 256 bits aleatorios; SHA-256 alcanza.
