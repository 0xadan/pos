# La pantalla (frontend)

Índice de lo que se ve y se toca: la caja, las pantallas de Gestión, el teclado y el lector. Leelo antes de cambiar
algo en `frontend/`, y de acá pasá al archivo de la zona. No cuenta qué hace el servidor con cada pedido (eso está en
`modulos/` y `flujos/`) ni cómo se tiene que ver. Eso es el lienzo (`docs/diseno/desde-cero/`): cada dibujo es una
«lámina», un archivo de `project/`. La letra del nombre dice el tema: `C-` caja, `K-` cobro, `Z-` turno y cierre, `L-`
clientes, `P-` productos, ofertas y etiquetas, `Q-` compras, `I-` informes, cobros y facturas, `H-` configuración y
asistente. Las `F-` son agregados de productos y de la caja.

En todos los archivos de `frontend/`, las rutas cortas (`views/…`, `lib/…`) cuelgan de `frontend/src/`.

## Dónde está cada cosa

| Carpeta | Qué va | Qué no va |
| :--- | :--- | :--- |
| `views/` | Una pantalla por archivo: lee la ruta, arma los clientes de la API, reparte el lector y monta componentes | Cuentas ni reglas |
| `components/` | Lo que se dibuja. `base/` son las piezas comunes; las demás carpetas, una por tema. Las ventanas de la caja están sueltas (`Modal*.svelte`) | Pedidos sueltos con `fetch` (hoy solo las descargas y la recuperación de una copia) |
| `stores/` | Estado que tiene que sobrevivir a un componente, o que comparten varios. Casi todos son un objeto con runas de Svelte (`$state`) creado una sola vez; los de la caja y el cobro de una deuda nacen con su pantalla | Textos y formatos |
| `lib/` | Funciones puras (sin pantalla), probadas con Vitest, y los clientes de la API (`*Api.ts`) | Estado compartido (hay excepciones, como `planCobro.ts`, `enLinea.svelte.ts` y `menusCaja.svelte.ts`) |
| `teclado/` | Lector, atajos, modos y foco de la caja | Lo que hace cada acción |

Muchos temas repiten la misma terna: `xxxApi.ts` (pedidos), `xxxVista.ts` o `xxx.ts` (textos y cuentas) y el componente.
Buscar la terna antes de escribir una función nueva ahorra duplicados.

**Que algo sea un store no significa que lo use toda la app.** La mayoría de las pantallas de Gestión guardan su estado
en la vista y se pierde al salir. Cada archivo de zona dice qué manda en cada una.

## Cómo arranca

1. `main.ts` instala el bloqueo de teclas del navegador, antes que nada, y monta `App.svelte`.
2. `App.svelte` pregunta si la pantalla está emparejada (`cargarSesion`) y empieza a seguir la ruta (`seguirRuta`).
3. Sin emparejar se ve `views/Emparejar.svelte`, cualquiera sea la dirección.
4. Emparejada, conecta el WebSocket, lee quién opera y muestra lo que diga la ruta.

La caja y el menú se cargan siempre. Las pantallas de Gestión se bajan recién al entrar (`VistaDiferida` y
`VISTAS_GESTION`), para que la PC del local arranque rápido. Si una no se baja, se ve «No se pudo abrir la pantalla» con
«Reintentar».

`App.svelte` también pone `data-zona` en `<html>`: `caja` o `gestion`. De eso dependen el tope de letra de Gestión y cómo
atiende las teclas cada ventana (`components/base/Ventana.svelte`).

## Rutas

Son por hash (`#/productos/12`), sin librería. `stores/ruta.svelte.ts` tiene la pantalla (`ruta.actual`), el resto de la
dirección (`ruta.partes`) y la función para navegar (`irA`). Un hash desconocido muestra la caja.

`lib/gestion.ts` es la lista de pantallas: menú, pestañas de Informes, qué no ve el Cajero, secciones de Configuración,
rutas viejas que se traducen y adónde vuelve `Esc`. Las otras pestañas las define cada pantalla. No escribas un hash a
mano: usá `hrefGestion`.

Para sumar una pantalla: `PANTALLAS_GESTION`, `NAV_GESTION` si va en el menú, `VEDADAS_AL_CAJERO` si corresponde y
`VISTAS_GESTION` en `App.svelte` (sin este último no compila). Ocultarla no alcanza: la ruta del servidor tiene que
negarla también ([el pedido HTTP](arquitectura/pedido-http.md)).

## La sesión y la API

- `stores/sesion.svelte.ts` guarda si la pantalla está emparejada y crea la **única** `api`. La llave viaja en una
  cookie que el código no puede leer. Un 401 `sin_sesion` lleva a emparejar, salvo en lo que no pasa por `api.pedir`:
  carteles y descargas.
- `lib/api.ts` hace el pedido y convierte todo error en `ErrorApi`, con `codigo`, `estado` y un `message` ya escrito para
  la persona. Sin respuesta, el código es `sin_conexion` y el estado 0. Para mostrarlo, `mensajeError(e)`.
- Cada `*Api.ts` crea su cliente con `crearCliente…(api)`. Los más nuevos revisan la respuesta con `lib/respuesta.ts`: un
  campo mal formado es un error, no un dato raro en pantalla.
- Mirá siempre el `codigo`, nunca el texto: los textos cambian.
- `api` avisa a `stores/operador.svelte.ts` cuando un pedido con PIN salió bien o falló. Por eso el PIN tiene que ir en
  el campo `pin` del cuerpo. El recorrido completo está en [Permisos y PIN](flujos/permisos-y-pin.md).

## Los avisos del servidor

`stores/conexion.svelte.ts` recibe todo lo que llega por el WebSocket y lo reparte:

| Store | Qué escucha | Dónde se ve |
| :--- | :--- | :--- |
| `cobroQR` | Cambios del QR, el Point o la transferencia que se espera | Espera del cobro |
| `cobrosRecibidos` | Plata que entró sin venta | Caja, menú, pantalla Cobros, Hoy |
| `cobrosCuenta`, `esperasCuenta` | Cobros de deudas con QR o transferencia | Caja |
| `impresora` | Fallas del cajón y los impresos **de este dispositivo** | Caja |
| `visor` | Ticket y cobro, para la pantalla del cliente | Visor |
| `avisos.configuracion` (un contador) | Otra pantalla guardó la Configuración | Caja, Cobros y Facturas; el visor lo atiende en su store |

La lista de tipos está en [eventos.md](generado/eventos.md). Tres cosas para no equivocarse:

- **Un aviso se puede perder.** Por eso, al pasar a `conectado`, se vuelve a leer. Salvo el visor, no lo hace el store:
  lo hacen `App.svelte` y la pantalla abierta (`CajaPC`, Cobros, Facturas, Hoy). Si sumás un store que escucha, sumá su
  relectura ahí. Los avisos de la
  impresora los relee `impresora`, desde `conexion`: el servidor recuerda los de este dispositivo.
- **Muchos avisos no traen el dato**, solo dicen «volvé a leer».
- **Gestión casi no escucha.** Productos, Compras, Clientes, Ofertas, Informes y Configuración leen al entrar y después
  de guardar. Un cambio hecho en otro lado no aparece solo.

Hay dos «sin conexión» distintos: `conexion` es con el programa de esta PC; `lib/enLinea.svelte.ts` es con internet.

## Estilos

`app.css` tiene los tokens (colores, letra, esquinas), el foco y la escala por zona. Las pantallas usan esos tokens y las
piezas de `components/base/`: [qué pieza usar](frontend/piezas-base.md). `frontend/diseno/consistencia.test.ts` corre con
`make test-frontend` y falla si una clase usa un color, un tamaño de letra o una animación por fuera.

## Pantalla → documento

| Pantalla | Dirección | Documento |
| :--- | :--- | :--- |
| La caja y sus ventanas; Ventas (`Alt+T`) | `#/` | [caja](frontend/caja.md) |
| Ventana de cobro, esperas, cobro de cuenta | en la caja | [cobro](frontend/cobro.md) |
| Lector, atajos, foco, ayuda `H` | toda la app | [teclado y lector](frontend/teclado-y-lector.md) |
| Qué pieza de diseño usar | toda la app | [piezas base](frontend/piezas-base.md) |
| Marco de Gestión, PIN, cambios sin guardar | toda la Gestión | [gestión: lo común](frontend/gestion-comun.md) |
| Productos, grupos, aumento, rubros, balanza | `#/productos` | [productos](frontend/gestion-productos.md) |
| Ofertas, etiquetas, carteles, WhatsApp | `#/ofertas`, `#/etiquetas` | [ofertas y etiquetas](frontend/gestion-ofertas-y-etiquetas.md) |
| Compras, boletas, listas, proveedores, reposición | `#/compras` | [compras](frontend/gestion-compras.md) |
| Clientes; Cobros; Conciliación; Lotes; Facturas | `#/clientes`, `#/cobros-recibidos`, `#/conciliacion`, `#/lotes-tarjeta`, `#/facturacion-pendiente` | [clientes y cobros](frontend/gestion-clientes-y-cobros.md) |
| Hoy, Informes, Auditoría, Asistente | `#/hoy`, `#/informes`, `#/asistente` | [hoy e informes](frontend/gestion-hoy-e-informes.md) |
| Configuración, primeros pasos, emparejar, visor | `#/configuracion`, `#/primer-uso`, `#/visor-cliente` | [configuración](frontend/gestion-configuracion.md) |
| La app del celular (otra entrada, instalable) | `celular.html`, no tiene rutas de la caja | [la app del celular](frontend/celular.md) |

También existen `#/prueba-ram`, `#/prueba-teclas` y, solo en desarrollo, `#/muestra-base` (las piezas a la vista).

## Trampas de toda la app

- **Respuestas viejas.** Si algo se pide dos veces, la primera respuesta puede llegar última. Casi todas las cargas
  llevan un número y descartan la que ya no vale. Para código nuevo está `lib/vigencia.ts`.
- **Efectos que se llaman a sí mismos.** Un `$effect` que lee y escribe lo mismo se repite sin fin. Donde ves `untrack`
  es a propósito: no lo saques sin entender qué evita.
- **Lo que se pasa de una pantalla a otra se entrega una sola vez** (`stores/eleccionEtiquetas.svelte.ts`,
  `ofertaPrecargada.ts`, `consultaPedida.svelte.ts` y `compraPrecargada`, en `compra.svelte.ts`). Al recargar, se pierde.
- **Plata sin respuesta.** Antes de repetir un pedido que mueve plata, mirá cómo lo hace esa ventana: varias guardan una
  clave en el navegador (`lib/movimientoPendiente.ts`, `cobroCuentaPendiente.ts`, `ncPendiente.ts`) y repetir con otra
  clave duplicaría el movimiento.
- **Abrir una ventana del navegador después de un `await`** la bloquea. El pedido por WhatsApp y el PDF de los carteles
  la abren antes. Si el enlace ya se conoce, usá un `<a href>`. En la ventana de la caja (Tauri) `window.open` no abre
  nada: un enlace permitido va al navegador de la PC (`lib/enlaceExterno.ts`) y el PDF se descarga.

## Pruebas

- **Vitest**, al lado de cada archivo (`*.test.ts`): lógica, stores y algunos componentes dibujados a texto. Se corre con
  `make test-frontend`, que suma eslint, svelte-check y el control de estilos.
- **Playwright**, en `frontend/e2e/`: la app entera contra un servidor de prueba. Las specs de una misma parte comparten
  el servidor, así que cada una tiene que dejar todo como estaba.
- `scripts/agentes/specs_afectadas.py` dice qué specs corresponden a un cambio. Los nombres de los botones y los
  `data-testid` los usan esas pruebas: buscalos con grep antes de cambiarlos.
