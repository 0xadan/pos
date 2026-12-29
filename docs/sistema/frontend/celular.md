# La app del celular (`frontend/src/celular/`)

La app que se instala en el celular (PWA). Sale del mismo build de Vite que la caja, con otra entrada
(`frontend/celular.html`), y la sirve la entrada de celulares del backend. Leelo si tocás una pantalla del celular, la
conexión con el local, el aviso de versión nueva o el service worker. Qué hace el backend para vincular y operar, en
[vincular un celular](../flujos/vincular-celular.md).

## Qué ve el celular

| Pantalla | Cuándo | Archivo |
| :--- | :--- | :--- |
| Vincular | Sin cookie, o con enlace `#vincular=123456` | `celular/vistas/Vincular.svelte` |
| ¿Quién sos? | Vinculado sin operador: lista de personas, PIN | `celular/vistas/QuienSos.svelte`, `CampoDelPin.svelte` |
| Sin conexión | El local no responde (502, 503, 504, red caída o 8 s) | `celular/vistas/SinConexion.svelte` |
| No vinculado | Se dio de baja o la cookie no sirve | `celular/vistas/NoVinculado.svelte` |
| Instalar | Invitación a instalar la app | `celular/vistas/Instalar.svelte` |
| Las cinco secciones | Inicio, Productos, Compras, Imprimir y Más | `celular/vistas/Seccion.svelte`, `secciones.ts` |

Las cinco secciones están vacías: su contenido llega en T-AND1-02. La barra de abajo (`celular/componentes/Barra.svelte`) ya
está. El estado de arriba, con la franja (`celular/componentes/Franja.svelte`), dice si hay algo para mirar.

## Cómo se conecta

- **Sin conexión con el local:** `celular/lib/apiCelular.ts` corta a los 8 s (`ESPERA_MS`) y toma 502, 503 y 504 de `tailscale
  serve` como «Sin conexión con el local.». Nada borra lo guardado en el celular salvo un 401 `celular_no_vinculado`.
- **La llave del Dueño** vive en una variable del store (`celular/stores/celular.svelte.ts`). Se pierde al cerrar la app. No
  se guarda en `localStorage` ni en una cookie propia.
- **Inactividad:** `celular/lib/inactividad.ts` bloquea la app a los 15 minutos sin tocarla (`LIMITE_MS`). Las llamadas `/ws` y
  la consulta de sesión no cuentan.
- **Enlace de vinculación:** `celular/lib/enlace.ts` lee `#vincular=<código>`, lo borra con `history.replaceState` y recién
  después manda el POST.
- **Versión nueva** (`celular/lib/actualizacion.ts`): si el service worker espera al abrir, se aplica sola. Si la app está en
  uso, aparece «Hay una versión nueva.» con «Actualizar». Un `hola` con otra versión dispara la búsqueda.

## Service worker y lo que se guarda

- Lo arma el backend (`backend/internal/shared/web/sw.js.tmpl`): lee el manifest de Vite y junta solo los archivos que
  usa `celular.html`. El nombre de la caché es un hash de su contenido.
- Se registra solo si `isSecureContext` y solo desde `celular.html` (`src/celular/main.ts`). La caja nunca lo carga.
- Primero la caché: la app abre al instante aunque la PC esté apagada, y dice que no hay conexión. Nunca responde desde
  la caché a `/api`, `/ws` ni a lo que no sea GET.
- El manifest y los íconos (`frontend/public/celular/`) salen de `shared/web/celular.go`.

## Estilos y láminas

- `celular.css` toma los estilos de `docs/diseno/android/sistema.css`. Las láminas están en `docs/diseno/android/`:
  `04c-pantallas.html` es la última versión de las pantallas de vinculación y estados.
- Desvíos conocidos entre lámina y código: en `docs/diseno/CONTEXTO-ANDROID.md` §9.

## Desarrollo

- `make dev-celular`: levanta el backend con la entrada de celulares en `127.0.0.1:7071` y Vite con `--mode celular`
  en `http://127.0.0.1:5174/`. La caja sigue en `127.0.0.1:7070` y `http://127.0.0.1:5173/`.
- El modo `celular` de `vite.config.ts` pone la app en `/`. Las e2e corren contra `127.0.0.1` sin HTTPS.

## Qué no está probado

Que la app instalada en un Android real conserve la sesión, que el WebSocket funcione por `tailscale serve`, y que
abra con la PC apagada o sin internet. Eso lo prueba el Dueño (ver el runbook).

## Pruebas que lo cuidan

- Vitest: `frontend/src/celular/lib/*.test.ts` (API, estado, enlace, inactividad, actualización, manifest) y
  `celular/vistas/vistas.test.ts`.
- Go: `backend/internal/shared/web/celular_test.go` (`/` = `celular.html`, `sw.js` sin cachear de más, manifest,
  CSP remota).
- Playwright: `frontend/e2e/celular.spec.ts`.
