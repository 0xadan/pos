## Investigación: HTTPS por Tailscale y PWA para T-AND1-01

Fecha de consulta: 2026-12-29. **[NC]** = no lo pude confirmar. **[INF]** = lo infiero yo, no lo dice la fuente.

### 1. Formas de dar HTTPS

| | `tailscale serve` a 127.0.0.1 | `tailscale cert` + TLS en Go | `tsnet` |
|---|---|---|---|
| Renueva | `tailscaled`, con un ciclo de fondo para los nombres de Serve ([acme.go](https://raw.githubusercontent.com/tailscale/tailscale/main/feature/acme/acme.go)). Cada cuánto: **[NC]** | Nosotros. Certificado de 90 días y `tailscaled` no instala los renovados ([docs](https://tailscale.com/docs/how-to/set-up-https-certificates)) | La librería, dentro del proceso **[INF]** |
| Permisos | Root u operator para configurar, una vez. El usuario `pos` no necesita ninguno | Root, operator o `TS_PERMIT_CERT_UID=pos` ([server.go](https://raw.githubusercontent.com/tailscale/tailscale/main/ipn/ipnserver/server.go)) | Sin root (red en espacio de usuario). Alta por URL o auth key |
| Reinicio | Con `--bg` vuelve solo ([CLI](https://tailscale.com/docs/reference/tailscale-cli/serve)) | El certificado queda en disco. El bind a la IP 100.x puede fallar si Tailscale todavía no levantó **[INF]** | El estado queda en `Server.Dir` |
| Dependencias | Ninguna en el binario | Ninguna si se llama a la CLI | `tailscale.com`: su go.mod tiene 388 requisitos, 163 directos ([go.mod](https://raw.githubusercontent.com/tailscale/tailscale/main/go.mod)). Cuánto se enlaza y cuánta RAM suma: **[NC]** |

- **Permisos de Serve:** reenviar un puerto no pide root; servir archivos o sockets Unix sí. El operator puede manejar puertos ([CLI](https://tailscale.com/docs/reference/tailscale-cli)). En el código, quien no es root ni operator queda en solo lectura, así que "no pide root" supone operator.
- **Encabezados con Serve** ([serve.go](https://raw.githubusercontent.com/tailscale/tailscale/main/ipn/ipnlocal/serve.go), rama main):
  - `Host` pasa tal cual (`equipo.tailnet.ts.net`). `X-Forwarded-Host` es igual.
  - `X-Forwarded-Proto: https`. `X-Forwarded-For` es la IP de origen en la tailnet. Los que mande el cliente se pisan.
  - `Origin` y `Sec-Fetch-Site` no se tocan **[INF]**, así que serían `https://equipo.tailnet.ts.net` y `same-origin`.
  - `Tailscale-User-Login`, `-Name` y `-Profile-Pic`: se borran los entrantes y se ponen los reales. No aparecen en equipos con tag.
  - `Tailscale-Funnel-Request: ?1` marca un pedido público.
- **Encabezados en las otras dos:** llegan el `Host` y el `Origin` del navegador, sin `X-Forwarded-*`. `RemoteAddr` es la IP real. Con tsnet, `LocalClient().WhoIs` da la identidad ([tsnet](https://pkg.go.dev/tailscale.com/tsnet)).
- **WebSocket:** la documentación de Serve no lo menciona **[NC]**. Usa `httputil.ReverseProxy` de Go, que soporta `Upgrade` **[INF]**. Hay que probarlo en el equipo real.
- **Distinguir celular de PC:** detrás de Serve todo llega desde 127.0.0.1.
  - Cualquier programa local puede pegarle al puerto y falsificar `Host`, `Origin`, `X-Forwarded-*` y `Tailscale-User-*`. Tailscale recomienda escuchar solo en localhost si se confía en ellos ([Serve](https://tailscale.com/docs/features/tailscale-serve)), y eso no frena a un programa de la misma PC.
  - La propia PC, si abre la URL `ts.net`, también pasa por Serve.
  - Propuesta **[INF]**: un **segundo listener** en loopback (por ejemplo 127.0.0.1:7071), solo para Serve y tratado siempre como "remoto". Quien lo falsifique desde la PC obtiene menos permisos, no más.

**Hallazgo del código, importante.** `POST /api/sesion/emparejar` (`/home/arod/Projects/pos/backend/internal/shared/sesion/http.go`) siempre empareja "Caja PC" y desconecta la anterior. También está la ruta que crea el PIN del Dueño. Ninguna de las dos puede quedar expuesta en el listener remoto.

### 2. Cuenta, lo público y Funnel

- Hay que activar MagicDNS y "HTTPS Certificates" en la página DNS de la consola ([docs](https://tailscale.com/docs/how-to/set-up-https-certificates)).
- **Queda público** el nombre completo del equipo y de la tailnet, en los registros de Certificate Transparency. Conviene renombrar la PC con algo neutro **antes** de pedir el certificado. Un certificado no se revoca de a uno.
- Serve es solo para la tailnet. Funnel es público, va sin encabezados de identidad y usa los puertos 443, 8443 o 10000. Un puerto no puede ser las dos cosas: manda el último comando ([Funnel](https://tailscale.com/docs/features/tailscale-funnel)).
- **Para que quede apagado:**
  - Que la política no tenga `nodeAttrs` con `funnel`.
  - Revisar con `tailscale funnel status --json`. Apagar con `... off` o `funnel reset` ([CLI](https://tailscale.com/docs/reference/tailscale-cli/funnel)).
  - Que el backend rechace todo pedido con `Tailscale-Funnel-Request` **[INF]**.

### 3. Claves, sin internet, plan y compartir

- **Clave de nodo:** 180 días por defecto. Se desactiva en Machines, menú del equipo, "Disable Key Expiry". Si vence, se corta la conexión ([docs](https://tailscale.com/docs/features/access-control/key-expiry)). Hacerlo en la PC.
- **Sin internet, con WiFi y todo ya prendido:** sigue conectando con los pares que ya conoce ([planos](https://tailscale.com/docs/concepts/control-data-planes)). Si va directo por la LAN y resuelve MagicDNS: **[NC]**, probar cortando el router.
- **Reinicio sin internet:**
  - Existe la caché de netmap (1.104 o superior, opcional, con el atributo `cache-network-maps`), pero **los móviles todavía no la soportan** ([docs](https://tailscale.com/docs/reference/client-side-netmap-caching)).
  - Un celular reiniciado sin internet no debería poder llegar a la PC **[INF]**. Puede activarse en la PC.
  - La caché no está pensada para uso prolongado.
- Con un corte largo, el certificado puede vencer sin renovarse **[INF]**.
- **Plan:** Personal es gratis, hasta 6 usuarios y equipos ilimitados, pero dice ser **solo para uso no comercial**. Standard cuesta US$8 por usuario por mes ([pricing](https://tailscale.com/pricing)). Para un comercio es una **decisión del Dueño** con costo.
- **Celular de un empleado:**
  - Se comparte solo la PC. El empleado usa su propia cuenta, ve ese equipo y entra en cuarentena (no inicia conexiones hacia otros) ([sharing](https://tailscale.com/docs/features/sharing)).
  - Grant: `{"src":["autogroup:shared"],"dst":["*"],"ip":["443"]}`.
  - Los grants se suman, así que hay que sacar el "permitir todo" por defecto **[INF]**.
  - Si compartir cuenta como usuario del plan y qué encabezado de identidad llega: **[NC]**.

### 4. Instalación en Chrome Android

- Para el aviso de instalación ([web.dev](https://web.dev/articles/install-criteria)):
  - HTTPS.
  - `name` o `short_name`, `start_url` y `display` (`standalone`).
  - Íconos de 192 y 512.
  - `prefer_related_applications` ausente o `false`.
  - Un toque y 30 segundos de uso.
- **Service worker:** ya no hace falta para instalar desde el menú (Chrome 108 en móvil). El aviso automático todavía pedía un manejador `fetch()` según esa nota ([Chrome](https://developer.chrome.com/blog/update-install-criteria)), y web.dev no lo lista. Hacemos el SW igual.
- `beforeinstallprompt` sirve para un botón "Instalar" propio. Dejar la instrucción del menú como alternativa.
- **Maskable:** zona segura circular con radio del 40 %. Conviene un ícono aparte, sin usar `"any maskable"` ([web.dev](https://web.dev/articles/maskable-icon)). PNG de 192, 512 y maskable 512.
- **WebAPK:** la genera Chrome, registra los enlaces del `scope` y los abre en la app ([web.dev](https://web.dev/articles/webapks)).
  - **Riesgo:** un ingeniero de Chromium dijo que no se generan WebAPK para URLs no accesibles desde internet, y el autor del hilo contestó que sí le funcionó usando puertos estándar ([hilo viejo](https://groups.google.com/a/chromium.org/g/chromium-discuss/c/ebh9p7M7P5o)). Para `ts.net`: **[NC]**.
  - Si falla, queda un acceso directo. Probar en un celular real, con puerto 443, antes de dar por cumplido "instalable".

### 5. Service worker a mano

- **Guardar:** `index.html`, `/assets/*`, manifest e íconos.
- **Nunca:** `/api`, `/ws` ni nada que no sea GET. Los WebSocket no pasan por `fetch` **[INF]** ([MDN](https://developer.mozilla.org/en-US/docs/Web/API/ServiceWorkerGlobalScope/fetch_event)).
- **Versión** **[INF]**: que Go genere `sw.js` con la versión del binario y la lista de archivos embebidos. Así cambian los bytes y el navegador detecta la actualización, sin librerías.
- **Actualización** ([web.dev](https://web.dev/articles/service-worker-lifecycle)):
  - Chrome revisa al navegar dentro del `scope`. En una app abierta mucho tiempo, llamar a `reg.update()`.
  - El SW nuevo espera a que se cierren las ventanas. No usar `skipWaiting` a ciegas: mostrar "Actualizar".
  - Caché con nombre por versión, borrando las viejas en `activate`.
- **Servidor apagado:** servir la carcasa desde la caché. Ojo: con el servicio caído y Serve arriba llega un 502, que no rechaza el `fetch` **[INF]**.
- **Registrarlo solo si `location.protocol === 'https:'`**, para no tocar la caja **[INF]**.
- **CSP** (`/home/arod/Projects/pos/backend/internal/shared/web/web.go`):
  - `worker-src` cae hasta `default-src 'self'`, así que el SW entra ([MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/worker-src)).
  - Hay que sumar `wss://<host>` explícito en `connect-src`, porque `'self'` no cubre WebSocket en todos los navegadores ([MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Security-Policy/connect-src)).
- Hoy solo se sirven `/` y `/assets/`: faltan rutas para `sw.js` (con `no-cache`), manifest e íconos.

### 6. Cookies y almacenamiento

- `__Host-` exige `Secure`, `Path=/`, sin `Domain` y origen HTTPS ([MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie)). La PC sigue en HTTP, así que la cookie tiene que depender del listener.
- **SameSite=Strict:** varios proyectos reportan que, al lanzar la app instalada, Chrome Android no manda la cookie en la **primera navegación** ([ejemplo](https://github.com/deepseek-ai/deepseek-harness/discussions/5362)). No hay documentación de Chromium **[NC]**.
  - Acá no debería afectar **[INF]**: el HTML no pide sesión y los `fetch` posteriores son same-origin. Se puede dejar `Strict`.
  - Desde un enlace o QR vale el mismo razonamiento.
- Duración máxima 400 días. Se extiende volviendo a mandar la cookie ([Chrome](https://developer.chrome.com/blog/cookie-max-age-expires)). Conviene renovarla con el uso.
- `navigator.storage.persist()`: Chrome decide sin preguntar, y una app instalada cumple el criterio ([web.dev](https://web.dev/articles/persistent-storage)). Protege IndexedDB y Cache del desalojo, no las cookies ni del borrado manual ([MDN](https://developer.mozilla.org/en-US/docs/Web/API/Storage_API/Storage_quotas_and_eviction_criteria)).

### 7. QR para vincular

- `BarcodeDetector` está en Chrome Android (desde la 83) y necesita Google Play Services. Verificar `getSupportedFormats()` ([Chrome](https://developer.chrome.com/docs/capabilities/shape-detection)).
- Para vincular no hace falta: el QR es un enlace y lo abre la cámara del teléfono.
- Usar `https://equipo.tailnet.ts.net/#vincular=CODIGO`. El fragmento no viaja al servidor ([MDN](https://developer.mozilla.org/en-US/docs/Web/URI/Reference/Fragment)). Va sobre `/`, que es la única ruta HTML que existe.
- Leerlo, borrarlo con `history.replaceState` y mandarlo por POST. Código de un solo uso, que venza pronto y con límite de intentos.
- Que la app instalada comparta la cookie con la pestaña de Chrome donde se vinculó: **[NC]** en esta consulta. Probarlo.

### Recomendación para el punto 1

**`tailscale serve --bg` en el 443, apuntando a un segundo listener en 127.0.0.1.** No suma librerías, no hay certificados que manejar, sobrevive al reinicio y `pos` no necesita permisos. El instalador lo configura con sudo.

Riesgos:

1. La identidad por encabezados no es confiable frente a programas locales. El acceso tiene que depender solo del token por dispositivo.
2. Emparejar "Caja PC" y crear el PIN tienen que quedar fuera del listener remoto.
3. La configuración vive fuera del binario. El diagnóstico debería revisar Serve, Funnel apagado y vencimientos.
4. WebSocket, WebAPK y el uso sin internet hay que probarlos en el equipo real.
5. Los celulares no funcionan tras reiniciarse sin internet, con cualquiera de las tres opciones **[INF]**.

### Diferencias con el documento maestro (proponer al Dueño)

- RNF-04 y la tarea dicen que el backend escucha "también en la interfaz de Tailscale". Con Serve sigue solo en loopback, así que hay que cambiar ese texto.
- El documento no contempla que el plan gratuito sea solo para uso no comercial.
