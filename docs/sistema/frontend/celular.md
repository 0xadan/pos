# La app del celular (`frontend/src/celular/`)

La app que se instala en el celular (PWA). Sale del mismo build de Vite que la caja, con otra entrada
(`frontend/celular.html`), y la sirve la entrada de celulares del backend. Leelo si tocás una pantalla del celular, la
conexión con el local, el cobro, la cámara, el aviso de versión nueva o el service worker. Qué hace el backend para vincular
y operar, en [vincular un celular](../flujos/vincular-celular.md); lo que se cobra y se cancela, en
[venta desde el celular](../flujos/venta-desde-celular.md).

## Qué ve el celular

| Pantalla | Cuándo | Archivo |
| :--- | :--- | :--- |
| Vincular | Sin cookie, o con enlace `#vincular=123456` | `celular/vistas/Vincular.svelte` |
| ¿Quién sos? | Vinculado sin operador: lista de personas, PIN | `celular/vistas/QuienSos.svelte`, `CampoDelPin.svelte` |
| Sin conexión | El local no responde (502, 503, 504, red caída o 8 s) y no hay datos guardados; si hay, abre en Productos | `celular/vistas/SinConexion.svelte` |
| Datos en el celular | Más, o tocando la franja: cuántos productos hay guardados y de cuándo | `celular/vistas/Datos.svelte` |
| No vinculado | Se dio de baja o la cookie no sirve | `celular/vistas/NoVinculado.svelte` |
| Instalar | Invitación a instalar la app | `celular/vistas/Instalar.svelte` |
| Inicio | Sección Inicio: lo que hay para mirar | `celular/vistas/PantallaInicio.svelte`, `Inicio.svelte` |
| El día | `#/inicio/hoy` (`#/mas/hoy` en la vista simple), solo el Dueño: lo vendido hoy por medio, contra ayer a la misma hora | `celular/vistas/ElDia.svelte`, `celular/componentes/InicioDueno.svelte` |
| Por vencer | `#/productos/vencen` (`#/mas/vencen`), Dueño y Cajero: lo vencido y lo que vence en 7 días | `celular/vistas/PorVencer.svelte` |
| Productos | Buscador, ficha, cambiar precio y alta | `celular/vistas/Productos.svelte`, `Ficha.svelte`, `Alta.svelte` |
| Escáner | Cámara (`Escaner.svelte`) o «Escribir el código» | `celular/vistas/Escaner.svelte`, `celular/lib/camara.ts`, `celular/lib/lecturas.ts` |
| Etiquetas | Sección Imprimir: etiqueta de un producto | `celular/vistas/Etiquetas.svelte` |
| Carteles | Sección Imprimir, solo el Dueño | `celular/vistas/Carteles.svelte` |
| Publicar oferta | `#/publicar/{ids}`, solo el Dueño, desde Carteles: imagen, texto y Compartir | `celular/vistas/Publicar.svelte`, `celular/lib/publicarCelular.ts` |
| Asistente | `#/asistente`, solo el Dueño, desde Inicio (o Más en la vista simple): preguntas, datos usados, conversaciones y foto de boleta. La compra se revisa en la PC | `Asistente.svelte`, `GloboAsistente.svelte`, `HojaDatosUsados.svelte`, `HojaConversaciones.svelte`, `celular/lib/asistenteCelular.ts`; el controlador es el de la PC, `frontend/src/lib/asistenteVista.ts` |
| Vender y cobrar | Vender, cobrar, espera del cobro, corte, venta hecha | `Vender.svelte`, `BuscarVender.svelte`, `Cobrar.svelte`, `EsperaCobro.svelte`, `CorteCobro.svelte`, `VentaHecha.svelte` |
| Vender sin sistema | Sin conexión con el local (o hay un ticket a medias), Dueño y Cajeros, `#/sin-sistema`. No con un cobro en línea en duda | `SinSistema.svelte`, `QuienVende.svelte`, `CobrarSinSistema.svelte`, `VentaGuardada.svelte`, `VentasGuardadas.svelte` |
| Pasar a la caja | Volvió la conexión y hay ventas guardadas, o cargadas por error sin informar (`#/mas/pasar`) | `PasarCaja.svelte`, `frontend/src/celular/componentes/HojaCliente.svelte`, `HojaPin.svelte` |
| Datos en el celular | Tocando la franja: qué hay guardado, qué falta subir y qué no se pudo | `celular/vistas/Datos.svelte` |
| Compras | Sección Compras: lo que falta | `celular/vistas/PantallaFaltantes.svelte`, `Faltantes.svelte` |
| Compra encargada | `#/compra/{id}` y `#/compra/{id}/terminar`, desde Inicio, quien tiene una compra mandada. También sin conexión | `CompraEncargada.svelte`, `TerminarCompra.svelte`, `frontend/src/celular/componentes/ComprasEnInicio.svelte`, `HojaResponder.svelte`, `HojaReemplazo.svelte`, `HojaOferta.svelte` |
| Armar y mandar un pedido | `#/pedidos/nuevo` y `#/pedidos/{id}`, el Dueño: lista sugerida con motivo. El Encargado usa `PedidoBorrador.svelte`, que no manda | `PedidoSugerido.svelte`, `frontend/src/celular/componentes/HojaMandar.svelte`, `ElegirProveedor.svelte` |
| Más | Sección Más: clientes, cobros recibidos, avisos | `celular/vistas/Mas.svelte` |
| Clientes y deuda | Clientes, cuenta, cobro de deuda | `Clientes.svelte`, `CuentaCliente.svelte`, `CobrarDeuda.svelte`, `DeudaHecha.svelte` |
| Cobros recibidos y avisos | Solo lectura; avisos, solo el Dueño | `PantallaCobros.svelte`, `CobrosRecibidos.svelte`, `Avisos.svelte` |

Las cinco secciones (`celular/secciones.ts` tiene el orden) se arman en
`celular/AppCelular.svelte`. La barra de abajo (`celular/componentes/Barra.svelte`) y la franja de arriba
(`celular/componentes/Franja.svelte`) dicen si hay algo para mirar; la franja dice también de cuándo son los datos guardados. Lo que una persona no puede ver (costos y ventas del
día si no es el Dueño; documento y teléfono de los clientes, nadie) no llega a la app: el backend lo quita antes (ADR 0144).

## Cómo se conecta

- **Sin conexión con el local:** `celular/lib/apiCelular.ts` corta a los 8 s (`ESPERA_MS`) y toma 502, 503 y 504 de `tailscale
  serve` como «Sin conexión con el local.». Nada borra lo guardado en el celular salvo un 401 `celular_no_vinculado`.
  `pedir` acepta un plazo propio y `alEstado`; las llamadas de la cámara y de la espera usan el de cada una.
- **La llave del Dueño** vive en una variable del store (`celular/stores/celular.svelte.ts`). Se pierde al cerrar la app. No
  se guarda en `localStorage` ni en una cookie propia.
- **Inactividad:** `celular/lib/inactividad.ts` bloquea la app a los 15 minutos sin tocarla (`LIMITE_MS`). Las llamadas `/ws`,
  la consulta de sesión y la copia de datos no cuentan.
- **Enlace de vinculación:** `celular/lib/enlace.ts` lee `#vincular=<código>`, lo borra con `history.replaceState` y recién
  después manda el POST.
- **Versión nueva** (`celular/lib/actualizacion.ts`): si el service worker espera al abrir, se aplica sola. Si la app está en
  uso, aparece «Hay una versión nueva.» con «Actualizar». Un `hola` con otra versión dispara la búsqueda.

## La copia de datos (T-AND2-01, ADR 0148)

Lo que el celular guarda para consultar sin conexión (RF-24): productos con sus códigos y precios, ofertas vigentes, cuentas
de cobro y clientes (nombre y cuánto les queda). Con ella se vende sin conexión (abajo). Lo que se anota
va por otra cola (más abajo).

- **Se actualiza** al entrar, al volver a la app y cada 5 minutos con la app a la vista (`CADA_COPIA_MS`). El catálogo va
  por diferencias desde el cursor; si el `control` no coincide, o pasó un día desde la última entera, baja todo.
- **Queda entera o queda la anterior** (`celular/lib/copiaIDB.ts`, base `pos-copia`, una transacción por escritura). Lo que se
  pidió con una persona no se guarda si ya entró otra (`celular/stores/copia.svelte.ts`).
- **Costos:** llegan solo al Dueño y se borran al salir o al entrar otra persona, aunque no haya conexión. El bloqueo de los
  15 minutos no cuenta como salir (RF-95). El Encargado ve costos solo con conexión.
- **Quién contesta:** `celular/lib/catalogoConCopia.ts`. Con conexión, la PC; si se corta, la copia. Si la PC no contesta a
  tiempo pero hay conexión, la lista y la ficha lo dicen y ofrecen «Probar de nuevo». Otro error no se tapa con datos viejos.
- **La ganancia de cada categoría y el redondeo** llegan solo al Dueño, para el precio sugerido de la calculadora, y se borran
  con los costos.
- **La oferta** se elige igual que en la PC (`ofertaDe` en `celular/lib/copia.ts`). Si cambia el motor de `pos/dominio/ofertas.go`,
  cambia también acá.
- **La borran** la baja del celular y una vinculación nueva. Si se cambia la forma de lo guardado, subir `VERSION_COPIA`.

## Anotar sin conexión (T-AND2-05, ADR 0151)

Se acabó, etiqueta, costo visto y nota del turno (RN-29). Nada de eso mueve plata ni precios.

- **La cola** es `celular/stores/anotaciones.svelte.ts`: guarda en el celular (`celular/lib/anotacionesIDB.ts`, base
  `pos-anotaciones`) y recién después manda. Cada una sale de ahí cuando la PC contestó o cuando alguien la descarta.
- **Sube** al volver la conexión, al entrar y cada 5 minutos, de a 50, y solo lo que puede subir quien está adentro
  (`puedeSubir` en `celular/lib/anotaciones.ts`; la PC lo controla de nuevo). Si el envío se corta, insiste cada vez más espaciado.
- **Una rechazada** queda en «Datos en el celular» (se abre tocando la franja) con su motivo, para reintentar o descartar.
- **Las notas del turno van siempre por la cola**, también con conexión: si se pierde la respuesta no quedan dos veces.
- **La foto de un producto** (`FOTO`) también va siempre por la cola, sola por `POST /api/celular/productos/{id}/foto`. Si una no
  entró, las más nuevas del mismo producto la esperan. Con el PIN vencido queda pendiente, no rechazada.
- **«Deshacer»** vale hasta que sale el envío. Después no se sabe si llegó.
- Ni la baja ni el cambio de persona borran la cola.

## Compras y tablero del celular

La compra encargada, armar y mandar un pedido y «Queda poco»: [celular-compras.md](celular-compras.md). Lo vendido hoy,
«Para resolver» y lo que vence: [celular-tablero.md](celular-tablero.md).

## Vender sin sistema (T-AND2-04, ADR 0149)

- **Store:** `celular/stores/sinSistema.svelte.ts` lleva el ticket, lo guardado, revisar y pasar. La app crea uno solo
  (`celular.svelte.ts`). Cuándo se ve y cuándo se salta de la venta común: `celular/lib/rutaSinSistema.ts`.
- **Ticket y ofertas:** `celular/lib/ofertas/` es el espejo del motor de la PC (vectores en `testdata/ofertas/ticket.json`).
  Leer códigos y armar la venta: `celular/lib/ventaSinSistema.ts`. Sin sistema, la tarjeta va siempre en 1 cuota (RF-53).
- **Base `pos-ventas`** (`celular/lib/ventasIDB.ts`), aparte de `pos-copia`: la baja del celular no la borra. Guarda las
  ventas, el nombre con que el celular avisa y el ticket a medias (`borrador`), que vuelve al abrir la app. Guardar una venta
  borra su borrador en la misma transacción.
- **Pasar:** `celular/lib/pasarSinSistema.ts` dice qué muestra cada venta. El cobro «seguro» lo dice la caja
  (`cobro_seguro_id`). El documento de una venta grande vive solo en memoria hasta terminar de pasar. Las cargadas por error
  salen del celular recién cuando la caja las anotó.
- **Un cobro en línea en duda** no ofrece vender sin sistema (`frontend/src/celular/componentes/AvisoDuda.svelte`). Con un ticket a medias y
  conexión, Inicio y Vender muestran «Volver» (`AvisoAMedias.svelte`).

## Cobro: qué se guarda antes de pedir

- `celular/lib/ventaPendiente.ts` guarda `venta_id`, total y medio antes de pedir un cobro, en el almacenamiento local
  (`almacenDeCobro`, en `celular/lib/almacenCelular.ts`; la venta y la deuda se arman con él en `celular/stores/cobrosApp.ts`). Nunca guarda el PIN. Si no puede guardar, no sale el cobro: «Este celular no
  puede guardar el cobro. Cobralo en la PC.»
- Mientras haya algo guardado no sale otro cobro: solo se consulta `GET /api/celular/ventas/{id}`. Un solo pedido en vuelo a la
  vez (`deAUno`).
- Una deuda guarda su clave en `celular/lib/cobroDeuda.ts` y consulta `pagos-cuenta/{clave}` antes de dejar repetirla.
- Las hojas (`celular/componentes/Hoja.svelte`, con `celular/lib/atras.ts`) cierran con Atrás del teléfono; la pantalla de cobro ignora los toques repetidos
  de los primeros 400 ms (`celular/lib/toqueTemprano.ts`).

## Cámara y lector de códigos

- `celular/lib/camara.ts` usa `zxing-wasm` 3.1.9 (ADR 0145): el `.wasm` sale del build (`?url`) y `locateFile` lo apunta a la
  app. Se carga la primera vez que se abre la cámara. Sin permiso, «Escribir el código».
- `celular/lib/lecturas.ts`: EAN-13, EAN-8, UPC-A y UPC-E; dos lecturas iguales y el dígito verificador bien. UPC-A y UPC-E
  llegan como EAN-13 del lector y se vuelven a su forma corta.
- **Modo Mayorista** (RF-42, ADR 0150; láminas `04b` y `04k`): `celular/componentes/HojaMayorista.svelte` y `celular/lib/mayorista.ts`.
  Lo tienen el Dueño y el Encargado; sin conexión y con la app bloqueada, solo si la copia es del Dueño (`conCostos`). Desde
  Compras la cámara abre ahí (`#/escanear/mayorista`). Con la cuenta abierta no se lee otro código. Guardar el costo es del
  Dueño; sin conexión queda anotado.
- **Modo Foto** (RF-56, láminas `04o`): solo el Dueño. Leído el código, `Escaner.svelte` encuadra ese producto y
  `celular/componentes/FotoRapida.svelte` guarda la foto, saca otra o le quita el fondo. El recorte y la subida están en
  `celular/lib/fotoRapida.ts`. La vista va como `data:`, porque la CSP no admite `blob:`. La nitidez y la linterna se
  piden por separado: Chrome rechaza las dos juntas.
- La cámara se apaga al ocultarse la app (`visibilitychange`).

## Publicar con Compartir (T-AND3-02, láminas `04b` y `04p`)

- **Los cuatro diseños** están en `DISENOS` (`celular/lib/publicarCelular.ts`). Los que llevan foto los dibuja
  `frontend/src/lib/publicar/piezaFotos.ts`; la lista es la misma pieza de la PC.
- **La imagen se arma al elegir el diseño**, no al tocar «Compartir»: el navegador abre el menú solo dentro del toque.
- **Las fotos se bajan aparte** y se dibujan como `data:`: una imagen común no puede llevar la llave del Dueño.
- **Publicada** la marca el Dueño al contestar «Sí». El teléfono no avisa si el mensaje se mandó.
- **Lo escrito** vive en memoria (`crearBorradores`) y se olvida al cambiar de persona. El texto que nadie tocó no se guarda:
  se pide de nuevo, porque el precio pudo cambiar.
- **Tomar la foto que falta** abre `#/escanear/foto/{id}`: la cámara encuadra ese producto, sin leer códigos, y vuelve.

## Service worker y lo que se guarda

- Lo arma el backend (`backend/internal/shared/web/sw.js.tmpl`): lee el manifest de Vite y junta solo los archivos que
  usa `celular.html`, incluido el `.wasm` del lector (ADR 0145). El nombre de la caché es un hash de su contenido.
- Se registra solo si `isSecureContext` y solo desde `celular.html` (`src/celular/main.ts`). La caja nunca lo carga.
- Primero la caché: la app abre al instante aunque la PC esté apagada, y dice que no hay conexión. Nunca responde desde
  la caché a `/api`, `/ws` ni a lo que no sea GET.
- El manifest y los íconos (`frontend/public/celular/`) salen de `shared/web/celular.go`.

## Estilos y láminas

- `celular.css` toma los estilos de `docs/diseno/android/sistema.css`. Las láminas están en `docs/diseno/android/`:
  `04c-pantallas.html` para vinculación y estados, `04d-pantallas.html` para productos, escáner, Compras e Inicio, y
  `04e-pantallas.html` para vender, cobrar, clientes, cobros y avisos. Las tres están aprobadas el 2026-12-29.
  `04g-pantallas.html`, para la copia de datos, el 2026-12-30; `04h-pantallas.html` y `04i-pantallas.html`, para vender sin
  sistema, el 2026-12-30. El asistente está en `04b-pantallas.html` y `04j-pantallas.html`, y lo anotado
  sin conexión en `04l-pantallas.html` (2026-12-30). La compra encargada, en `04-pantallas.html` y `04m-pantallas.html`, y mandarla,
  en `04b-pantallas.html` y `04n-pantallas.html` (2026-12-30). La foto rápida, en `04o-pantallas.html`, y publicar
  ofertas, en `04p-pantallas.html` (2026-12-30). El tablero del Dueño, en `04q-pantallas.html` (2026-12-30).
- Desvíos conocidos entre lámina y código: en `docs/diseno/CONTEXTO-ANDROID.md` §9, y en `docs/tareas/T-AND1-02/03-implementacion.md`.

## Desarrollo

- `make dev-celular`: levanta el backend con la entrada de celulares en `127.0.0.1:7071` y Vite con `--mode celular`
  en `http://127.0.0.1:5174/`. La caja sigue en `127.0.0.1:7070` y `http://127.0.0.1:5173/`.
- El modo `celular` de `vite.config.ts` pone la app en `/`. Las e2e corren contra `127.0.0.1` sin HTTPS.

## Qué no está probado

Que la app instalada en un Android real conserve la sesión, que el WebSocket funcione por `tailscale serve`, que abra con la
PC apagada o sin internet, que la cámara arranque en un Android de gama baja y que una etiqueta con un modelo propio se
imprima desde el celular, y que WhatsApp reciba la imagen con el texto. Eso lo prueba el Dueño (ver el runbook).

## Pruebas que lo cuidan

- Vitest: `frontend/src/celular/lib/*.test.ts` (API, estado, enlace, inactividad, actualización, manifest, cámara, lecturas,
  asistente, venta pendiente, cobro de deuda, productos, copia de datos, venta sin sistema, anotaciones, `ofertas/`), `celular/stores/*.test.ts` y
  `celular/vistas/*.test.ts`.
- Go: `backend/internal/shared/web/celular_test.go` (`/` = `celular.html`, `sw.js` sin cachear de más, manifest, CSP remota,
  `wasm-unsafe-eval` solo en esta entrada, `.wasm` con su tipo).
- Playwright: `frontend/e2e/celular.spec.ts`, `celular-productos.spec.ts`, `celular-vender.spec.ts` y
  `celular-asistente.spec.ts`, `celular-copia.spec.ts`, `celular-anotar.spec.ts`, `celular-mayorista.spec.ts`, `celular-foto.spec.ts`, `celular-publicar.spec.ts`, `celular-compra.spec.ts`, `celular-mandar.spec.ts` y `celular-sin-sistema.spec.ts` (sin red de verdad y mirando lo que quedó en IndexedDB).

## Vista simple y vista común del Encargado (T-AND1-04, ADR 0147)

- **Vista simple** (RF-99): inicio con botones grandes (Ver un precio, Producto nuevo, Etiquetas, Ofertas, Pedidos, según lo que la persona puede hacer), pie fijo con «Volver» e «Inicio», sin barra de secciones. Antes de guardar o imprimir muestra qué va a pasar y pide confirmar. «Se acabó» y las etiquetas también confirman.
- En la vista simple, «Más» del Cajero y del Dueño lleva también a Faltantes y Notas del turno, y en Pedidos hay «Ver los faltantes».
- **Vista común del Encargado**: Compras con Faltantes, Pedidos y Ofertas. El Dueño ve lo mismo.
- Lo activado, mandado o descartado sale de la lista sin aviso.
- Láminas aprobadas: `docs/diseno/android/04f-pantallas.html` y `docs/diseno/desde-cero/propuestas-2026-12-30-encargado/`. Donde el plan y la lámina difieren, gana la lámina.
