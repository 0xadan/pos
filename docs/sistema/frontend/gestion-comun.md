# Gestión: lo común

Lo que comparten todas las pantallas que no son la caja: el marco, `Esc`, el PIN, los cambios sin guardar y los permisos.
Leelo antes de tocar cualquiera, y después el archivo de su zona. Qué se verifica del lado del servidor está en
[Permisos y PIN](../flujos/permisos-y-pin.md). Las rutas cortas cuelgan de `frontend/src/`.

## El marco

`components/gestion/MarcoGestion.svelte` pone el menú, el contenido y la pregunta por cambios sin guardar. Las vistas no
dibujan el menú: arrancan con `EncabezadoPantalla`.

- **`Esc` vuelve atrás** (`hashAlVolver`, en `lib/gestion.ts`) si nadie más usó la tecla y el foco no está en un campo.
- **El menú muestra avisos** de cobros, facturas, ofertas bajo margen y pagos a proveedores. Salen de los stores
  `cobrosRecibidos`, `facturacionPendiente`, `ofertasAlertas` y `pagosAvisos`. En la caja el menú solo muestra lo que
  ya está leído, para no sumar pedidos.
- **Cada cambio de pantalla desmonta la anterior.** El estado de la vista se pierde. Lo que tiene que sobrevivir va en un
  store, como el borrador de una compra.

## El Cajero

`lib/gestion.ts` decide qué pantallas y pestañas ve. Una dirección vedada vuelve a la caja, y una pantalla solo del
Dueño no se monta hasta saber quién opera. Dentro de cada pantalla, lo que no puede se oculta mirando
`operador.estado.rol`.

Mientras se lee quién opera, `rol` es `null`. Tratalo como Cajero (como hace Productos) o esperá: si no, se ven por un
instante botones que no van. Ocultar es solo comodidad: lo que protege es el servidor.

## El PIN

El PIN viaja en el **mismo pedido** que hace la acción. Con el Dueño verificado va vacío y no se ve ningún campo; si el
servidor igual contesta que falta, el campo aparece. Hay varias piezas. Antes de elegir, mirá cuál usa la ventana que
vas a tocar:

| Caso | Pieza | Dónde se usa |
| :--- | :--- | :--- |
| Una ventanita aparte, en la caja | `stores/ventanaPin.svelte.ts`, con `ventanaPin.pedir(…)`. Una sola por vez | El cobro, el cobro de una deuda (también en Clientes), la seña, el cajón y los avisos del sistema |
| Gestión, una acción que abre su propia ventana de PIN | `components/configuracion/ModalPIN.svelte` y `lib/pinGestion.ts` | Configuración, Asistente, Facturas, sugerencias de categoría, publicar, primeros pasos |
| Gestión, confirmar con texto y PIN | `components/cobros/VentanaConPin.svelte` | Cobros (y su columna en la caja), Hoy, facturado afuera |
| El PIN dentro de una ventana con otros datos | `crearPinInline` (`components/pendientes/pinInline.svelte.ts`) con `components/base/PinEnVentana.svelte` | Facturas, Clientes |

`ventanaPin.pedir` solo guarda el pedido: la ventanita la dibujan `CajaPC` y `ModalCobroCuenta`. En otra pantalla no se
vería nada. Por eso los avisos del sistema, abiertos desde Hoy, llevan a Copias en vez de pedir el PIN.

En la caja, Ajuste, Devolución, Cambiar usuario y las ventanas de Ventas tienen el campo del PIN adentro, cada una con
su propio manejo.

`pinInline` ya resuelve lo que suele olvidarse: cuándo se oculta, el bloqueo por muchos intentos y que un error de PIN
no cierre la ventana. Usalo en vez de un `$state` propio con `PinEnVentana`.

## Cambios sin guardar

Una ficha que se puede perder se anota con `anotarSinGuardar` (`stores/sinGuardar.svelte.ts`). Le pasa una función que
dice si hay cambios y, si quiere, otra con la lista de cambios y cómo guardarlos. Con la segunda, la pregunta los muestra
y ofrece «Guardar y salir»; sin ella, solo descartar o seguir. Al irse, `stores/ruta.svelte.ts` repone la dirección
anterior y aparece `ModalSinGuardar`.

Hoy lo usan el producto, el grupo de precio, la oferta, el proveedor y las secciones de Configuración. **La compra, el
cliente y los demás formularios no preguntan**; la compra porque su borrador queda guardado en un store.

- Para saber si algo cambió sin comparar campo por campo está `lib/vigiaCambios.ts` (hoy, solo el producto). No ve los
  campos `type="search"`, ni lo que está dentro de `data-sin-vigia`, ni lo que el código escribe solo.
- Después de guardar, si el código navega solo, primero `permitirSalida(destino)`. Sin eso, pregunta por cambios que ya
  se guardaron.
- La pregunta sale solo si cambia la **dirección**. Elegir otra cuenta o cajero sin cambiarla necesita su propio control,
  como hacen esas secciones de Configuración.

## Cuándo se vuelve a leer

| Pantalla | Se actualiza sola |
| :--- | :--- |
| Cobros | Por WebSocket, al volver la conexión, al cambiar la configuración y por un rato después de pedir una factura |
| Facturas | Cada 60 s, al volver la conexión y al cambiar la configuración |
| Hoy | Al volver la conexión; tiene «Actualizar» |
| Configuración | Al cambiar quién opera; las copias, cada 5 s si hay alguna subiendo |
| Fotos de internet, Asistente | Solo mientras trabajan: cada 3 s y cada 2 s |
| Las demás | No: al entrar y después de guardar |

Quien guarda tiene que avisar. Las fichas llaman a `recargar`, `alCambiar` o `alGuardado`, y si el dato está en un store
compartido, también a su `cargar()`. Lo que más se olvida:

- Una oferta: `ofertasAlertas.cargar()`.
- Un pago a proveedor: `pagosAvisos.cargar()`.
- Un cobro recibido o su factura: `cobrosRecibidos.cargar()` y `facturacionPendiente.cargar()`.
- Teclas o llaves de Configuración: `teclado.cargar()`; el control de stock, `stockGlobal`.

## Lo que ya está hecho

| Necesito | Está en |
| :--- | :--- |
| Descartar respuestas viejas | `lib/vigencia.ts` |
| Buscar cuando se deja de escribir | `lib/conDemora.ts` |
| `↑`, `↓` y `Enter` en una lista de resultados | `lib/listaTeclas.ts` |
| Período de un informe | `components/control/SelectorPeriodo.svelte` y `lib/periodo.ts` |
| Descargar e imprimir un informe | `components/control/BotonesInforme.svelte` |
| Descargar un archivo del servidor | `components/descarga/BotonDescarga.svelte` y `lib/descarga.ts` |
| Mostrar y leer plata | `lib/dinero.ts` y `lib/montoEntrada.ts` |
| Fechas de Buenos Aires | `lib/fechaAR.ts` |
| Mandar por WhatsApp | `lib/whatsapp.ts` y `lib/enlaceExterno.ts` |

## Pruebas que lo cuidan

- Vitest: `components/gestion/gestion.test.ts`, `components/marco/MenuPrincipal.test.ts`,
  `stores/sinGuardar.svelte.test.ts`, `stores/operador.svelte.test.ts`, `stores/ruta.pantallas.test.ts`,
  `lib/pinGestion.test.ts` y `lib/ventanaPin.test.ts`.
- `frontend/e2e/`: `gestion-marco.spec.ts`, `conectar-pantallas.spec.ts`, `operador.spec.ts`, `operador-cajero.spec.ts` y
  `gestion-revision.spec.ts`.
