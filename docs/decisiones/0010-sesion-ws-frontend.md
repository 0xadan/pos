# 0010 — Sesión por dispositivo, WebSocket, frontend embebido y versiones del frontend

- Estado: aceptada (2026-12-01)
- Tarea: T-PC1-08
- Requisitos: RNF-04, RN-21, RF-46, RNF-08, RNF-16, S5, 10.1

## Contexto
Con T-PC1-08 aparece la interfaz. Hacía falta definir:
1. Cómo sabe el backend desde qué dispositivo llega cada pedido (hasta ahora todo "actuaba como el Dueño en «Caja PC»", criterio 21 de T-PC1-05).
2. Cómo viajan los eventos en vivo (WebSocket) y cómo se apaga.
3. Cómo se sirve la interfaz: un artefacto o dos, y con qué origen (`ProtegerOrigen`, ADR 0003/0006).
4. Las versiones exactas del frontend, de Tauri y de `coder/websocket` (CLAUDE.md, Stack).
5. Cómo fijar el PIN en las pruebas de punta a punta sin terminal.

El Dueño decidió emparejar la pantalla una sola vez con su PIN y que emparejar sea una acción RN-21 (PIN + auditoría).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Cookie `HttpOnly` con un token aleatorio; en la base, solo su SHA-256 | No se lee desde JS; el WebSocket del navegador la manda sola; `SameSite=Strict` | Hay que renovarla (Chromium corta las cookies a 400 días) |
| B. Token en `localStorage` + `Authorization` | Simple | Legible desde JS; el WebSocket del navegador no manda cabeceras |
| C. Token generado por comando y dejado en un archivo | Sin PIN en la pantalla | Otro archivo secreto; el Dueño eligió emparejar con PIN |
| D. Interfaz embebida en el binario (`embed`) | Un solo artefacto; mismo origen que la API | El binario crece con la interfaz |
| E. Interfaz en una carpeta aparte (`POS_*` nueva) | Se actualiza sin recompilar | Dos artefactos y otra variable |

## Decisión
1. **Sesión por dispositivo (A), paquete `backend/internal/shared/sesion`:**
   - `POST /api/sesion/emparejar` `{"pin":"…"}`: `RequierePIN` del Dueño (el rechazo queda auditado) y después, en una transacción, `UPDATE dispositivo SET token_hash, ultimo_uso, updated_at` («Caja PC», activo) + `LOG_AUDITORIA` `CONFIGURACION_CAMBIADA`, entidad `dispositivo`, detalle `{"ajuste":"dispositivo_emparejado","operacion":"emparejado|reemparejado"}` (nunca el token ni el hash). Volver a emparejar reemplaza el token y corta los WebSocket del token viejo. Respuesta `200 {"emparejado":true,"dispositivo":{…}}`, sin token en el cuerpo.
   - Token: 32 bytes de `crypto/rand`, base64url sin relleno (43 caracteres), tipo `registro.Secreto`. En la base solo `HashToken` = SHA-256 en hex (256 bits aleatorios no necesitan pepper ni HMAC).
   - Cookie `pos_sesion=<token>; Path=/; HttpOnly; SameSite=Strict; Max-Age=34560000` (400 días), **sin** `Secure` (HTTP en loopback; la PWA con HTTPS la suma en AND-1). `GET /api/sesion` con sesión válida la renueva con el mismo token.
   - `Exigir`: `/api/*` y `/ws` exigen la cookie (también tras `path.Clean`), salvo `GET /api/sesion` y `POST /api/sesion/emparejar` exactos. `/salud` y los archivos de la interfaz son públicos. Sin sesión: `401 sin_sesion` "Esta pantalla no está emparejada. Pedile al Dueño que la empareje.". Con sesión, el dispositivo va en el contexto (`ConDispositivo` / `DispositivoDe`) y de ahí lo toman catálogo e IA para la auditoría; sin dispositivo, error interno (no hay vuelta a «Caja PC» fija). Los comandos de terminal (`llm-clave`) ponen «Caja PC» en el contexto.
   - `Verificar` lee del pool de lectura y no escribe; `ultimo_uso` se actualiza solo al emparejar y al abrir el WebSocket.
   - Filtro de logs: `sesion` y `cookie` son claves sensibles.
   - Sin migración: `dispositivo.token_hash` (único parcial) y `ultimo_uso` ya estaban en 0001.
2. **WebSocket (`/ws`), paquete `backend/internal/shared/tiemporeal`, con `github.com/coder/websocket`:**
   - Al conectar: `MarcarUso` y `{"tipo":"hola","version":…,"dispositivo":{"id","nombre"}}`. Ping cada 25 s con espera de 10 s (inyectables en pruebas). Límite de lectura de 1024 bytes (más grande: cierre 1009); el cliente no manda mensajes en PC-1.
   - `Difusor.Publicar(tipo, datos)` no bloquea: cola de 16 mensajes por conexión; si se llena, se cierra esa conexión (el cliente reconecta y pide el estado completo). `CerrarDispositivo(id)` al reemparejar; `Cerrar()` al apagar (`srv.RegisterOnShutdown`).
   - Tras `Accept` se limpian los plazos heredados del `ReadTimeout` del servidor. Origen: `ProtegerOrigen` envuelve todo y además el manejador exige `Origin` exacto; sin `InsecureSkipVerify` ni `OriginPatterns`.
   - Cliente (`frontend/src/lib/ws.ts`): reconexión con espera creciente de 0,5 s a 30 s con variación de ±20 %; al reconectar vuelve a pedir `GET /api/sesion`.
3. **Interfaz embebida (D), paquete `backend/internal/shared/web`:** `//go:embed all:interfaz`. `make build` compila Vite y copia `frontend/dist/` a `backend/internal/shared/web/interfaz/` (se versiona solo `.gitkeep`). Sin `index.html`, `GET /` da 503 "Falta compilar la interfaz". Cabeceras: `Content-Security-Policy: default-src 'self'; connect-src 'self' ws://<dirección>; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`; `index.html` con `no-cache`, `/assets/*` con `immutable`. Tauri y el kiosco abren `http://127.0.0.1:7070/` (mismo origen; ADR 0001).
4. **Desarrollo:** `make dev` corre el backend (`make dev-backend`) y Vite en `127.0.0.1:5173`, con proxy de `/api`, `/ws` y `/salud` que reescribe `Origin` a `http://127.0.0.1:7070` solo si falta o es `http://127.0.0.1:5173` (otro `Origin` pasa tal cual y el backend da 403).
5. **Pruebas de punta a punta:** el subcomando `pos-server e2e-semilla` existe solo con `-tags e2e` (`make test-e2e`); toma el PIN de `POS_E2E_PIN` y se niega si `POS_DIR_DATOS` o la carpeta de secretos no están bajo el temporal del sistema (resueltos los enlaces simbólicos). Una prueba verifica que el binario sin la etiqueta no lo trae. Playwright corre con `workers: 1` contra `127.0.0.1:7171` con datos temporales.
6. **Versiones (exactas, `pnpm-lock.yaml` y `Cargo.lock` versionados):**

   | Paquete | Versión |
   | :--- | :--- |
   | Node (LTS, solo para compilar) | 26.14.0 (`devEngines.runtime`, `onFail: download`; `engines` `>=26.14 <27`) |
   | pnpm | 12.25.1 (`packageManager`) |
   | svelte | 5.59.2 |
   | vite | 8.4.0 |
   | @sveltejs/vite-plugin-svelte | 7.3.2 |
   | tailwindcss / @tailwindcss/vite | 4.3.5 |
   | typescript | 6.0.3 (7.0.2 no es compatible con svelte-check 4.7.9 ni typescript-eslint 8.74.0) |
   | vitest | 5.1.2 (sin jsdom: la lógica es TS puro) |
   | @playwright/test | 1.65.2 |
   | svelte-check | 4.7.9 |
   | eslint / @eslint/js | 10.16.0 / 10.0.1 |
   | typescript-eslint | 8.74.0 |
   | eslint-plugin-svelte / svelte-eslint-parser | 3.24.1 / 1.13.0 |
   | globals | 17.15.0 |
   | @types/node | 26.6.11 |
   | @tauri-apps/cli | 2.13.0 (sin `@tauri-apps/api`: la ventana no usa IPC) |
   | tauri / tauri-build (crates) | 2.13.0 / 2.8.0, `rust-version = "1.92"` |
   | github.com/coder/websocket | v1.8.15 |

## Consecuencias
- Cada pantalla nueva (visor en PC-5, PWA en AND-1) se empareja igual, con su propio tipo de dispositivo y token.
- Todas las rutas de catálogo e IA exigen sesión; las pruebas inyectan el dispositivo en el contexto o mandan la cookie.
- Emparejar es otro lugar donde se prueba el PIN sin bloqueo por intentos hasta PC-4; lo mitigan loopback, Host/Origin exactos, auditoría y Argon2.
- El binario crece con la interfaz, pero sigue siendo un solo archivo.
- Riesgo: WebKitGTK (Tauri) podría no conservar la cookie entre reinicios; se verifica en ADR 0001 (P-5).
- La cookie **no se separa por puerto**: las cookies se atan al host (`127.0.0.1`), no al puerto, así que cualquier otro servicio web en `127.0.0.1:<otro puerto>` que el navegador de la caja visite recibiría `pos_sesion`. Se acepta porque en la PC de la caja el navegador solo abre `http://127.0.0.1:7070/` (kiosco/Tauri), con un perfil propio que no navega a otros sitios; no se usa el prefijo `__Host-` porque exige `Secure` (HTTP en loopback). Se revisa con HTTPS en AND-1.
- Token en disco: el navegador guarda la cookie en el perfil. En el kiosco `--password-store=basic` hace que no se cifre con el llavero; queda protegido solo por el perfil `0700` del usuario de la caja (**riesgo aceptado**, lo resuelve T-PC1-26; ver ADR 0001).
- Desarrollo: el proxy de Vite reescribe `Origin` a `http://127.0.0.1:7070` **solo** si falta o es exactamente `http://127.0.0.1:5173`; cualquier otro `Origin` pasa tal cual y el backend responde 403 (`frontend/src/lib/proxyOrigen.ts`), para que `make dev` no anule `ProtegerOrigen`.
- Cambios en `CLAUDE.md`: versiones del frontend, de Tauri y de `coder/websocket`; se quita "Hasta T-PC1-08 no existe el frontend". Se regeneraron los adaptadores.

## Enmienda del 2026-12-29: la entrada remota y el celular (ADR 0142 y 0143)
Origen: T-AND1-01, aprobado por el Dueño. Cambia tres puntos; el resto queda igual.
- **Un solo listener:** ya no. Además del de la caja (`127.0.0.1:7070`), hay una entrada de celulares en `127.0.0.1:7071` detrás de `tailscale serve` (ADR 0142). La caja no depende de ella.
- **Cookie:** la de la caja (`pos_sesion`) sigue sin `Secure`. La del celular es `__Host-pos_celular`, con `Secure` (ADR 0142).
- **Un dispositivo por celular:** la regla de «un solo dispositivo» vale solo para la caja. Cada celular vinculado es su propio dispositivo `PWA` (ADR 0143).
- El `Origin` de `/ws` se compara con el origen de la entrada que atiende el pedido, no con `http://` + `Host`.
