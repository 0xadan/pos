
## Tanda 0 — tokens y base (sin cambio visible)

- `frontend/src/app.css`: `@theme` con colores (18 del sistema + tintes de aviso por familia), radios (`tecla/boton/tarjeta/panel`), `--shadow-menu`, textos (`importe-xl`, `titulo`, `codigo`, `ticket`, `cuerpo`, `etiqueta`) y fuentes; `.caja` con `--caja-base` (16 px, 20 px desde 1600); `.sin-teclas/.con-teclas kbd`; `.aro-foco :focus-visible`. Ningún componente los usa.
- Desvíos para no cambiar nada visible:
  - Fuentes con nombre propio (`--font-caja`, `--font-caja-mono`), sin pisar `--font-sans`: el cambio de pila de toda la app queda para decidirlo con capturas en una tanda posterior (o se usa `font-caja` solo en la caja).
  - `:focus-visible` no es global: queda opt-in con la clase `.aro-foco` en la raíz de la caja (tanda 1 la activa).
- Verificación: vitest 3011/3011, eslint y svelte-check sin errores. Capturas (`antes-1`, `antes-2` en un worktree de HEAD, `despues-0` con los cambios): `make comparar-capturas` VERDE, 112 capturas, 0 errores.
- Peso gzip (`pnpm build`): JS 189206 B antes y después (sin cambio); CSS 6840 B -> 7011 B (+171 B, +2,5 %: solo las utilidades `.caja`, `.con-teclas`, etc., ya que Tailwind no emite los tokens sin usar).
- Pendiente de la línea base: latencia de escaneo no se midió en esta tanda (no se tocó JS).

## Tanda 1 — pruebas escritas (en rojo, sin tocar src)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `teclasVisibles: Alt mantenido / Alt+atajo / blur y modal / botón Teclas / fábrica` (20 casos) | Vitest | decisión 6, RN-15 | `frontend/src/stores/teclasVisibles.svelte.test.ts` |
| cabecera: resumen «Abrió … · hh:mm», sin MODAL, menús sin robar foco (2), Alt muestra/oculta, botón Teclas, Alt+T/Alt+W/Alt+1 sin teclas pegadas, blur, conexión | Playwright (11) | decisiones 1, 4, 6 | `frontend/e2e/caja-diseno.spec.ts` |

Rojo: el Vitest falla por módulo inexistente (`./teclasVisibles.svelte`). La spec e2e no se corrió (eslint limpio). Contrato (API del store, `data-testid` `boton-teclas`, `teclas-visibles`, `menu-gestion`, `menu-caja-y-cierres`, botones «Gestión» y «Caja y cierres») en la cabecera de cada archivo. Nota: `ayudas.abrirEmparejada` espera «Conectado», por eso la spec nueva de conexión usa su propio helper.

### Specs existentes que cambian por la cabecera (sin editar todavía)

| Qué cambia en el diseño | Dónde lo esperan hoy | Qué hay que tocar |
| :--- | :--- | :--- |
| «Conectado» deja de mostrarse (`TXT_CONECTADO`) | `ayudas.ts` (`abrirEmparejada`, `asegurarTurnoAbierto`) y ~27 specs (ajustes-devoluciones, caja-*, caracterizacion-dedupe-qr/cobro-errores, configuracion, consultar-ventas, cuentas-mp, emparejar, offline, cobro-*, transferencia-automatica, teclas, productos-etiquetas, prueba-ram, informe-ventas, conexion) | Cambiar la constante/el helper en `ayudas.ts` (esperar `#campo-codigo` o el título) y quitar los `toBeVisible` directos de `TXT_CONECTADO` en cada spec; `conexion.spec.ts` y `emparejar.spec.ts` pasan a afirmar ausencia |
| `TXT_SIN_CONEXION` = «Sin conexión con el sistema. Reintentando…» pasa a «Sin conexión con el sistema» | `ayudas.ts`, `conexion.spec.ts`, `emparejar.spec.ts` (mensaje propio de Emparejar: no cambia) | Actualizar la constante; `caja-busqueda.spec.ts:832` (texto del panel) no cambia |
| Etiqueta MODAL desaparece | `indicador-modo` con `toHaveText('MODAL')`: caja-modos (24 usos), caja-busqueda, caja-espera, caja-clientes, caja-impresora, caja-cierre, caja-cobro, caja-pesables, ajustes-devoluciones, informe-ventas, productos-etiquetas, caracterizacion-atajos/modales | ESCANEO/BÚSQUEDA se pueden conservar como texto del indicador; el estado modal pasa a afirmarse con el dialog abierto o `data-modo="modal"` (a decidir en la implementación) |
| Resumen del turno: dl de 4 columnas (Fondo fijo, Apertura, Abrió, Pantalla) pasa a «Abrió X · hh:mm» | `resumen-turno` visible (se conserva el testid, ~30 usos: sin cambio); `caja-clientes.spec.ts:180` (`not.toContainText('Efectivo esperado')`: sin cambio) | Nada, salvo que alguna spec lea «Fondo fijo»/«Apertura»/«Pantalla» del resumen (no se encontró ninguna: `Fondo fijo` en caja-modos/caja-cierre es el campo del modal) |
| Enlaces Clientes / Productos / Compras / Configuración salen de la cabecera y van al menú «Gestión» | `getByRole('link', {name:'Configuración'})` en configuracion, cuentas-mp (84), cobro-qr (366), fiscal-cuits (67), cobros-recibidos (127), cobros-recibidos-facturacion (111, 153); `getByRole('link', {name:'Clientes'})` en caja-clientes (322) | Abrir el menú «Gestión» antes del clic (helper `irAGestion(page, nombre)` en `ayudas.ts`) |
| «En espera: N (Q)» (`indicador-espera`) | caja-espera, caja-cierre, caja-clientes (`toHaveText('En espera: 1 (Q)')`) | Si el atajo se oculta, el texto pasa a «En espera: N» (decidir; con la tecla solo visible con Alt) |
| Atajos visibles en botones solo con Alt/Teclas | nombres de botón con tecla, p. ej. «Cobrar (Espacio)», «Asignar cliente (W)» (tanda 2) | Selectores por `data-testid` o nombre sin la tecla |
| `IndicadorFacturacion`, botón de Cobros recibidos | sin cambio de texto en tanda 1 | — |

## Tanda 1 — implementación (cabecera, menús, teclas visibles)

Archivos: `stores/teclasVisibles.svelte.ts` (fábrica + instancia `teclasVisibles`), `components/caja/MenuCaja.svelte`, `PanelTeclas.svelte`, `CajaCabecera.svelte` (reescrita), `CajaResumenTurno.svelte`, `IndicadorModo/Conexion/Facturacion.svelte`, `views/CajaPC.svelte`.

- `CajaPC`: contenedor `.caja.aro-foco h-screen flex-col` con `con-teclas/sin-teclas`; la sección de contenido hace el scroll. Oyentes nuevos en `<svelte:window>`: `onkeydowncapture`, `onkeyup`, `onblur` solo para el store (sin `preventDefault`); `alTeclear` y los `$effect` existentes no cambian de orden (el efecto nuevo `modalAbierto` va al final, tras `cobro.crearEfectos()`).
- Menú «Caja y cierres» (4 grupos) y «Gestión» (Clientes, Productos, Compras, Configuración) armados en `CajaPC` con las mismas funciones que los atajos (los ítems de turno se deshabilitan sin turno; Cierre Z con ítems avisa como la `Z`). Sin foco: `tabindex=-1` + `onmousedown preventDefault`; Esc (captura, `stopPropagation`) y toque afuera cierran y devuelven el foco a Código.
- Los botones viejos de `CajaAccionesTicket` (Consultar ventas, Cobro de cuenta, etc.) siguen: se reorganizan en la tanda 2.

### Desvíos
1. **Resumen del turno**: visible «Abrió Dueño · hh:mm»; el fondo fijo y la pantalla quedan en un `sr-only` dentro del mismo `resumen-turno` porque `caja-apertura.spec.ts` verifica `$20.000` y `Caja PC` ahí (no se tocó esa spec). El fondo dejó de verse; si el Dueño lo quiere visible, va en el grupo «Turno» del menú (a decidir).
2. **`<h1>Caja</h1>`** vive ahora dentro de `CajaCabecera` (header), no en `CajaPC`; lo que busca `tituloCaja` es el rol heading y se cumple. Se muestra además el nombre de la pantalla en chico (como antes).
3. **MODAL**: `indicador-modo` queda con su texto y `data-modo`, `sr-only` en Modal (1×1 px). La prueba nueva ahora afirma que no tiene caja visible (≤ 1 px) en modal y que el texto sigue.
4. **Conexión**: `IndicadorConexion` no dibuja nada en `conectado` (también en Clientes, Productos, Configuración… que lo reusan) y `sin_conexion` dice «Sin conexión con el sistema». «Conectando…» y «Pantalla sin emparejar» no cambian.
5. **`indicador-espera`** conserva «En espera: N (Q)» (sin ocultar la tecla); se ve en la tanda 2.
6. El panel de teclas lista las teclas sin botón (Buscar A/M/B, ↑↓, Supr, N*, E, D, C, F3, F11, Espacio, Alt+1…5, Esc); los atajos de ítems de menú usan `<kbd>`.
7. Alt solo en Tauri/WebKit puede mover el foco al menú del sistema: no se llama `preventDefault` (contrato del store). Probado solo en Chromium; falta mirar en Tauri.

### Specs tocadas (solo selectores/helpers)
- `ayudas.ts`: `TXT_CONECTADO` sale; nuevos `esperarConectada(page)` (espera que no haya «Conectando…»/«Sin conexión…»/«sin emparejar» en un `status`) e `irAGestion(page, nombre)`; `TXT_SIN_CONEXION` = «Sin conexión con el sistema».
- ~25 specs: `getByText(TXT_CONECTADO…).toBeVisible()` → `esperarConectada(page)`; `getByRole('link',{name:'Configuración'|'Clientes'|'Compras'})` → `irAGestion`; `conexion.spec` y `teclas.spec` ajustadas; `productos-etiquetas` abre «Gestión» antes de ver el enlace Productos.
- `caja-diseno.spec.ts`: la prueba «sin MODAL» pasa a comprobar que no se ve (ver desvío 3).

### Verificación
Vitest 3033/3033, eslint y svelte-check sin errores. e2e: `caja-diseno`, `conexion`, `emparejar` 15/15; `caja-*` y `caracterizacion-*` (189 verdes; 2 fallos propios corregidos: la cabecera con `z-20` quedaba sobre el fondo del modal de fondo fijo y le sacaba el foco al campo → se quitó el z-index; y los enlaces del menú tenían `role=menuitem` y dejaban de ser `link` → se sacó el rol) y luego `caja-apertura` + `caja-clientes` verdes; las 21 specs tocadas más `caja-diseno` 115/115. La suite entera la corre el verificador en F5.

## Tanda 1: comparación con el lienzo (Caja1920.dc.html) y correcciones visuales

Se leyó el lienzo de Claude Design y se corrigió solo estilo y marcado; `data-testid`, textos leídos por las specs, foco y comportamiento quedaron igual.

Corregido:
- Cabecera: padding `0.75em`, separación `0.75em`, título `1.25em` con `tracking -0.01em`, espaciador flexible y grupo derecho con separación `0.4em`.
- Modo (`IndicadorModo`): píldora de `1.75em` con ícono de código de barras; Escaneo en azul claro (`info-fondo`/`info-texto`) y Búsqueda en ámbar sólido con texto blanco. Antes Escaneo era verde.
- Conexión (`IndicadorConexion`): aviso rojo sólido de `2.75em` con ícono de wifi tachado (ámbar si «Conectando…»). Mismos textos.
- Facturación y En espera: alto `2.75em`, radio 8 px, ícono de triángulo en facturación (textos iguales).
- Botón Teclas: cuadrado de `2.75em` solo con ícono de teclado (texto «Teclas» queda para lectores de pantalla), amarillo al estar fijado.
- Botones «Caja y cierres» y «Gestión»: alto `2.75em`, radio 8 px, ícono de líneas y de cuadrícula, sin flecha.
- Menús (`MenuCaja`): panel fijo de `48em` (arriba `3.75em`, derecha `0.75em`, radio 16 px) con grupos y rejilla de 4 columnas de baldosas de `4em`, más velo oscuro detrás. Antes era una lista angosta de `w-72`.
- Panel de teclas: centrado abajo (`bottom 7em`, `44em`), fondo oscuro con título «Teclas de la caja», leyenda y rejilla de 3 columnas. Antes estaba arriba a la izquierda.
- `CajaResumenTurno`: tamaño `0.8em`.
- `diseno/capturas.spec.ts`: usaba `TXT_CONECTADO`, que ya no existe desde la tanda 1 (`make capturas-diseno` fallaba); ahora usa `esperarConectada`.

Dejado, y por qué:
- Escala de tipografía: el lienzo usa base 20 px a 1920 (`escala` 1.25) y la caja usa 16 px; es de la grilla general de CajaPC, no de la cabecera (tanda posterior).
- Estilo global de `kbd` (fuente monoespaciada, borde inferior de 2 px, sombra) en `app.css`: fuera de la lista de archivos de esta corrección.
- «N sin facturar» del lienzo: se dejó el texto «Facturación pendiente (N)» porque lo leen las specs.
- Nombre de la pantalla y resumen del turno: el lienzo no los muestra, pero son la decisión 1 del Dueño.
- Panel «Caja y cierres» con grupos «Dinero de la caja / Ventas / Turno / Otros» y notas («pide PIN»): depende de los datos que arma CajaPC, no del componente.
- Las capturas de los menús abiertos no se generan en `capturas-diseno`, así que esos estilos se tomaron del lienzo y se probaron solo con las specs.

Verificación: vitest 3033 en verde, eslint y svelte-check sin errores; `make test-e2e` de caja-diseno, caja-modos, caracterizacion-atajos y caracterizacion-modales: 91 en verde.

## Tanda 2 — pruebas escritas (en rojo, sin tocar src)

| Prueba (`frontend/e2e/caja-diseno-ticket.spec.ts`, 11 casos) | Cubre | Motivo del rojo |
| :--- | :--- | :--- |
| Total = botón Cobrar (click, Espacio), «Falta cobrar» tras pago parcial | RF-06, RN-15 | `ticket-total` no está dentro de `boton-cobrar` |
| último destacado, fila seleccionada, quitar por fila, cabecera «N artículos · kg» | RF-60, RF-63 | sigue `item-destacado`; faltan `data-ultimo`, `quitar-item`, `ticket-cabecera` |
| pesables a >= 30 px (nombre y gramos) | decisión 2 | faltan `item-nombre` / `item-cantidad` |
| barra Cliente / Factura / En espera / Más, sin atajos, >= 56 px | decisión 3, ADR 0028 | no hay `barra-acciones` |
| menú «Más» (6 ítems, foco en Código); Seña y Cancelar ticket desde «Más» | decisión 3 | no hay `menu-mas` |
| cobros recibidos: botón con contador y ventana con Facturar / No es venta | decisión 5, RF-80, RN-23 | sigue `panel-cobros-recibidos` en la caja |
| búsqueda flotante bajo el campo, sin mover Total ni ticket | RF-01, RF-27 | `position: static` |
| 30 ítems a 1366x768 y 1920x1080: Total y Cobrar en el viewport | criterio 2 | el Total queda en y=3354 / 3367 |
| `3*` muestra `3×` a la izquierda dentro del campo | RF-60 | el chip está fuera del campo (x=32 vs mitad del campo) |
| limpieza: baja del PLU 392 | — | no falla |

Contrato (testids y nombres) en la cabecera del archivo. Supuestos a confirmar en la implementación: «artículos» = filas del ticket (2 Coca + 0,250 kg de queso = «2 artículos · 0,250 kg», `contador-unidades` = 3); el pago parcial del primer caso se hace por API con efectivo parcial y no llegó a ejecutarse (falla antes): si el backend lo rechaza, cambiarlo por un parcial QR como en `cobro-mixto-digital.spec.ts`. Usa un pesable propio (PLU 392) para no tocar el PLU 101. eslint limpio.

### Specs existentes que cambian de selector con la tanda 2 (sin editar todavía)

| Selector actual | Specs | Qué hay que tocar |
| :--- | :--- | :--- |
| `item-destacado` (franja oscura) | caja-ticket, caja-pesables, caja-espera | pasa a la fila `data-ultimo="true"` (texto «0,250 kg · $12.000/kg» ya no está junto: leer la fila) |
| `ticket-lista`, `pie-caja` | caja-ticket, caja-modos (`pie-caja` con «H Ayuda») | conservar los testids en los contenedores nuevos (lista y pie) |
| `contador-unidades` | caja-ticket, caja-pesables | se conserva en el DOM; si queda oculto, leerlo con `toHaveText` sin visibilidad |
| `ticket-total`, `ticket-restante`, `boton-cobrar` | todas las de cobro (ya conservados) | `boton-cobrar` pasa a contener el total y el nombre accesible deja de ser «Cobrar (Espacio)»: revisar `getByRole('button', { name: /Cobrar/ })` en ajustes-devoluciones, caja-balanza, caja-cierre, caja-cobro, caja-impresora, caja-modos y caracterizacion-atajos/cobro-errores/dedupe-qr (pasar a `getByTestId('boton-cobrar')`) |
| `btn-rapido-sena`, `btn-rapido-envase`, `btn-devolver-sena-envase` | ajustes-devoluciones, caracterizacion-modales, informe-ventas | abrir «Más» y elegir el ítem (helper `abrirMas(page, nombre)` en `ayudas.ts`) |
| `boton-asignar-cliente`, `boton-cobro-cc`, `boton-consultar-ventas`, nombres «Asignar cliente (W)», «Consultar ventas (Alt+T)» | caja-clientes, caja-cobro, caja-modos, facturacion, ajustes-devoluciones, caracterizacion-devolucion-errores | botón «Cliente» de la barra; Cobro de cuenta y Consultar ventas ya están en «Caja y cierres» (tanda 1): usar ese menú o el atajo |
| `boton-factura` | caracterizacion-atajos, caracterizacion-cobro-errores, cobros-recibidos-facturacion, facturacion | se conserva el testid en el botón «Factura»; revisar los textos de estado |
| `indicador-espera` (`En espera: 1 (Q)`) | caja-espera, caja-cierre, caja-clientes | sin atajo visible: texto con el contador solo |
| `panel-cobros-recibidos`, `cobro-recibido-item` | cobros-recibidos | primero abrir `boton-cobros-recibidos`; los items viven en la ventana (dialog «Cobros recibidos») |
| `panel-busqueda` / `resultado-busqueda` | caja-busqueda | testids se conservan; solo cambia la posición (flotante) |
| `multiplicador-activo` | caja-espera, caja-cierre | se conserva; verificar el texto `N×` |

## Tanda 2 — implementación

Hecho en `frontend/src`: `components/caja/CajaTicket.svelte` (tarjeta del ticket; lista de 3 columnas en un contenedor `flex-col-reverse` con una sola `ul` adentro, así el DOM sigue en orden de carga y las specs con `nth`/`first` no cambian; fila del último en `bg-destacado` con insignia «Último» y sin franja oscura; fila seleccionada con barra azul; botón quitar por fila; pesables en `text-3xl`; cabecera «N artículos · kg» con `lib/ticketResumen.ts`; Total = botón `boton-cobrar` con `ticket-total`, `ticket-restante` y «Falta cobrar»), `CajaAccionesTicket.svelte` (barra Cliente / Factura / En espera / Más; «Más» reusa `MenuCaja` con las variantes nuevas `variante="barra"`, `rolItem="menuitem"` y el snippet `disparador`), `VentanaCobrosRecibidos.svelte` (nueva), `PanelCobrosRecibidos.svelte` (acciones opcionales), `PanelBusqueda.svelte` (flotante), `PanelGenericos.svelte` (tokens, 2/3 columnas, scroll propio), `CajaCabecera.svelte` (sin el botón «En espera»: pasa a la barra) y `views/CajaPC.svelte` (columna de alto fijo con solo la lista con scroll, multiplicador dentro del campo, botón de cobros recibidos, ventana). `lib/modalesCaja.ts` y `stores/modalesCaja.svelte.ts`: bandera nueva `cobrosRecibidos`.

Desvíos y decisiones (para revisar):
1. **Fila nueva en la tabla de modales** (`cobrosRecibidos`, la 21): va al final de Esc (no mueve la prioridad de ninguna otra), `tipo: ignorar`, bloqueo de lectura `modal` (el lector suena error), Enter no actúa. Se actualizaron los oráculos de T-DIS-01 (`testdata/modalesCaja.referencia.ts`, `lecturaCaja.referencia.ts`, `modalesCaja.json` con la fila nueva y los nombres «2^21»): el barrido de 2^21 combinaciones sigue en verde. Los menús «Más», «Caja y cierres» y «Gestión» no son modales de la tabla (como en la tanda 1: se cierran con Esc por su propio oyente en captura).
2. **«Quitar» por fila quita la fila entera**: el backend solo tiene Supr (una unidad), así que la X repite Supr hasta que la fila desaparece (tope 200). Una fila x2 son 2 llamadas. El spec nuevo lo exige («la Coca sale»). Si se prefiere una sola llamada hace falta un endpoint nuevo (backend, fuera de esta tarea).
3. **«N artículos»** siempre en plural, también con 1 («1 artículos»): lo pide el spec nuevo. Mejorarlo a «1 artículo» es un cambio de una línea en `lib/ticketResumen.ts` y del spec.
4. **Botón «En espera»**: con ítems hace lo de F3 (deja el ticket en espera); con el ticket vacío y tickets en espera abre la lista (Q). El contador (`indicador-espera`, solo el número) es un `span` clickeable dentro del botón que abre la lista (Q), para no perder el camino con el mouse cuando hay ítems y tickets en espera. No es un `button` anidado.
5. **Botón Cliente**: siempre visible en la barra; sin cliente lleva `boton-asignar-cliente` y con cliente `boton-cliente` (así `caja-clientes` sigue viendo que «no se duplica»). La tarjeta del cliente (`cliente-ticket`, «Cambiar») se queda arriba del ticket. Con fiado apagado el botón queda deshabilitado.
6. **Botón de cobros recibidos**: arriba del panel lateral, visible si hay cuentas con `ver_cobros`; el contador cuenta los cobros en estado Recibido o A revisar de esas cuentas (`contarCobrosPendientes`, con prueba). La ventana reusa `PanelCobrosRecibidos` (se conserva `panel-cobros-recibidos` adentro) y suma «Facturar» y «No es venta» por cobro (mismas llamadas que la pantalla completa, `testid` `boton-facturar-cobro` y `boton-no-es-venta`). «Facturar» se ve deshabilitado, con el aviso de siempre, si falta rubro o supera el tope. `CajaSinTurno` conserva el panel (tanda 3).
7. **Pie de la caja**: `pie-caja` («H Ayuda») y los enlaces de pruebas quedan en una fila chica al pie. Los atajos de Factura, F3 y Cobrar salen del panel «Teclas» porque ahora tienen botón con su `kbd`.
8. **Specs**: solo selectores/helpers. `ayudas.ts` suma `abrirMas(page, id)` y `filaUltimo(page)`. `item-destacado` → `filaUltimo` (`caja-ticket`, `caja-espera`, `caja-pesables`; el texto combinado «0,250 kg · $12.000/kg» se partió en dos `toContainText`, la fila ya no lo junta); `btn-rapido-*` y `btn-devolver-sena-envase` → `abrirMas` (`ajustes-devoluciones`, `informe-ventas`, `caracterizacion-modales`); `indicador-espera` pasa a mostrar solo el número (`caja-espera`, `caja-cierre`, `caja-clientes`); en `caja-clientes` Cobro de cuenta y Consultar ventas se abren desde «Caja y cierres» (`menu-item-cobro-cuenta`, `menu-item-consultar-ventas`); `cobros-recibidos.spec.ts` abre la ventana con `boton-cobros-recibidos` antes de mirar el panel (el paso 5 cierra la ventana antes de escanear y mide el cobro nuevo con el contador mientras el modal de cobro está abierto, y cuenta los 9 al reabrirla).
9. **`caja-diseno-ticket.spec.ts`**, primer caso: el backend rechaza un parcial en efectivo por API (la suma debe igualar el total), como anticipó qa; en vez de un tramo QR real (ya cubierto por `cobro-mixto-digital.spec.ts`, que sigue leyendo `ticket-restante` dentro del botón) se completa la respuesta de `GET /api/caja/ticket` con `page.route` (`pagos_parciales`, `restante_centavos`).
10. Sin tocar: orden de los `$effect` y de los oyentes de `CajaPC.svelte` (solo se agregaron funciones, derivados y marcado), multiplicador y lectura del lector, `config/atajos.json`, backend.
11. `caracterizacion-modales.spec.ts` recorre `modalesCaja.json`: la fila nueva exigió un abridor (`ABRIR.cobrosRecibidos`: simula el listado con una cuenta «Ver cobros» y toca el botón); la fila del JSON lleva `dialogo: titulo-ventana-cobros` y `alLeer: 2`.

Verificación: `vitest` 3063 en verde (barrido de 2^21 banderas incluido), eslint y svelte-check sin avisos; `make test-e2e` con caja-diseno-ticket, caja-diseno, `caja-*`, `caracterizacion-*`, ajustes-devoluciones, `cobro-*`, `cobros-recibidos*`, productos-etiquetas, informe-ventas y facturacion: 277 casos (268 en verde a la primera, 1 salteado de siempre; los 3 rojos eran selectores viejos de `ajustes-devoluciones`, `caracterizacion-modales` y `cobros-recibidos`, corregidos y vueltos a correr en verde). Pendiente para el verificador (F5): suite completa, capturas contra el lienzo (la tarjeta del ticket, la barra y la ventana no se compararon a ojo) y la ayuda `H`/`CHANGELOG` de la tanda final.

## Ajuste de estilo contra el lienzo de Claude Design (Caja1920.dc.html)

Corregido (solo clases y marcado visual; mismos `data-testid`, textos, foco y comportamiento):

- Ticket: tarjeta con radio 12 y sin sombra; cabecera «N artículos» y encabezado de columnas en mayúsculas 0,8 em tinta-2; filas de 3,5 em con borde `#eceae4` y separación 0,75 em; fila seleccionada con barra interna `inset 4px` (ya no desplaza el contenido); detalle 0,8 em tinta-2; cantidad en negrita; pesables siguen en `text-3xl`.
- Total/Cobrar: etiqueta 1,125 em semibold, importe 2,75 em extrabold con flecha, tecla en verde oscuro; deshabilitado gris `superficie-2` con texto `tinta-3`.
- Barra de acciones: texto 0,9375 em; contador de «En espera» como píldora oscura.
- Menú «Más»: panel de 21 em con lista vertical de filas de 3,5 em, radio 14; «Cancelar ticket» en rojo suave y separado (`peligro` en `ItemMenuCaja`).
- Panel lateral: radio 12, sin sombra; pestañas de 3,15 em (0,875 em) blancas con borde y activa oscura; sin línea divisoria; baldosas de 4,5 em, radio 10, código sin fondo y sin recorte, notas 0,8 em.
- Búsqueda flotante: borde fino, radio 12, filas de 3 em con radio 8, fila elegida en `aviso-fondo` y negrita, campo con borde naranja.
- Campo Código: caja de 2,5 px con anillo (azul en Escaneo, naranja en Búsqueda), etiqueta «CÓDIGO» visible dentro, sin tarjeta alrededor; el multiplicador sigue dentro del campo.

Dejado como está (cambiaría comportamiento o textos que leen las specs):
- La marca «Último» y el botón de quitar en todas las filas (el diseño lo muestra solo en la seleccionada, con la tecla Supr).
- Cabecera y encabezado de columnas en dos franjas (el diseño las une); la cantidad sigue como «x2» en una columna de 6,5 em.
- «Descuento» sin la nota «pide PIN»; el menú «Más» conserva Seña, Envase y Devolver, que el lienzo no muestra.
- Ventana de cobros recibidos: no se leyó la variante del lienzo; sin cambios de estilo.
- CSP: no usar `style=""` (bloquea inline); se usan clases con `!`.

## Tanda 3 — pruebas en rojo (qa-pruebas, 2026-12-13)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `avisosCaja` (7 casos: orden, `prioridadAviso`, cada tipo gana a los menores, vacío, estable sin mutar) | Vitest | prioridad error de código > impresora > QR > tope > reimpresión > informativos | `frontend/src/lib/avisosCaja.test.ts` |
| código inexistente en la banda, 1 tono de error, foco en Código, Esc descarta | Playwright | RF-01, RF-31, CP-02, RN-15 | `frontend/e2e/caja-diseno-estados.spec.ts` |
| una sola banda: el error de código le gana a la impresora y, al descartarlo, aparece la impresora | Playwright | RF-39, RF-47 | ídem |
| tarjeta de vuelto (`aviso-ultima-venta`) dentro de `ticket-vacio`, fuera de la banda | Playwright | RF-20, CP-02 | ídem |
| sin turno (GET turno simulado con `page.route`): apertura con mouse/táctil, controles ≥ 44 px | Playwright | RF-20, ADR 0028 | ídem |
| «Sin conexión con el sistema» al cortar el WS, sin «Sin internet»; cobro en efectivo offline | Playwright | RNF-03, decisión 4 | ídem |

Rojo confirmado:
- Vitest: falla al importar `./avisosCaja` (módulo inexistente), sin casos corridos.
- Playwright (`make test-e2e SPEC=e2e/caja-diseno-estados.spec.ts`): 5 de 5 rojos por elemento inexistente: `banda-avisos` / `aviso-codigo-inexistente` / `aviso-impresora-ticket` dentro de la banda (casos 1 y 2), `ticket-vacio` (3 y 5), `caja-sin-turno` (4). El caso 5 pasó antes todo lo ya existente (indicador, corte del WS, escaneo, cobro en efectivo con el WS cortado) y cae recién en `ticket-vacio`.

Contrato nuevo (cabecera de la spec): `banda-avisos`, `aviso-codigo-inexistente` (hoy sin testid; texto «Ese código no existe.» + código + «Crear producto ahora» / «Descartar (Esc)»), `ticket-vacio`, `caja-sin-turno`; `src/lib/avisosCaja.ts` exporta `TipoAviso`, `PRIORIDAD_AVISOS`, `prioridadAviso`, `ordenarAvisos`, `avisoPrioritario`. Los testid `aviso-impresora(-ticket/-cajon/-caja)`, `aviso-qr-*`, `mensaje-reimpresion`, `aviso-caja` y `aviso-ultima-venta` se conservan.

Specs existentes que pueden cambiar de selector (sin editarlas; cada cambio se justifica en la implementación):
- `aviso-ultima-venta` pasa al estado vacío del ticket: `caja-cobro`, `cobro-qr`, `cobro-point`, `cobro-qr-serie`, `cobro-mixto-digital` siguen válidas por testid; revisar solo las que lo miran con ítems en el ticket (`toHaveCount(0)` sigue cumpliéndose).
- Banda única (si coinciden dos avisos solo se ve uno): `ajustes-devoluciones` (`aviso-caja`, l. 391 y 448), `cobro-mixto-digital` (`aviso-caja`, l. 292), `caja-impresora` (`mensaje-reimpresion` l. 159/205 y `aviso-impresora` con QR/código a la vez), `caracterizacion-dedupe-qr` y `cobro-qr` (`aviso-qr-*`). Si hoy coexisten dos avisos en un mismo paso, hay que cerrar o esperar el de mayor prioridad antes de mirar el otro.
- `caja-ticket` (CP-02, `getByText('Ese código no existe.')` y `Crear producto ahora`): sin cambios mientras el texto y los botones sigan; el aviso gana testid `aviso-codigo-inexistente`.
- `caja-apertura` (`Sin turno abierto`, `Abrir turno (F)`): sin cambios si se mantienen texto y nombre accesible; el restyle solo agrega `caja-sin-turno`.
- `conexion` y `ayudas.ts` (`esperarConectada`, `TXT_SIN_CONEXION`): ya reflejan la decisión 4; sin cambios.

## Tanda 3 — implementación

Hecho en `frontend/src`: `lib/avisosCaja.ts` (prioridad pura), `components/caja/CajaAvisos.svelte` (banda única `banda-avisos`), `CajaTicket.svelte` (estado vacío `ticket-vacio` con `aviso-ultima-venta` adentro), `CajaSinTurno.svelte` (`caja-sin-turno`, botón de 56 px), `AvisoTope.svelte` y `AvisoImpresora.svelte` (tokens, sin `mt-4`) y `views/CajaPC.svelte` (solo marcado: se reemplazaron los bloques de avisos por `<CajaAvisos>`; no se tocó ningún `$effect` ni oyente). `IndicadorConexion` ya cumplía la decisión 4: sin cambios.

Desvíos y decisiones (para revisar):
1. **Banda con un solo tipo a la vez**, como exige la spec de qa: los demás avisos siguen activos y aparecen apenas se resuelve o cierra el prioritario (no se pierde ninguno). Un «tipo» agrupa todos sus avisos (los 3 de impresora, los 3 de QR juntos). Con un modal abierto y un aviso de QR, el error de código y la impresora ceden al QR (la banda flota arriba como antes), para que «pagó y no hay venta» nunca quede tapado. Efecto conocido: sin modal, un error de código pendiente tapa al QR hasta descartarlo (Esc o «Descartar»).
2. **Tope**: el estado «descartado por turno y vencimiento» pasó de `AvisoTope` a `CajaAvisos` (misma clave de `localStorage`, misma regla); `AvisoTope` quedó solo de presentación. La banda sabe así si el recordatorio está activo para ordenarlo.
3. **Error de código**: el bloque salió de debajo del campo Código y vive en la banda (arriba del ticket), con `data-testid="aviso-codigo-inexistente"`, botones ≥ 44 px y mismos textos. El resto de los errores (`ticket.estado.error`) sigue bajo el campo.
4. **Última venta**: ya no ocupa una fila arriba; es una tarjeta dentro de `ticket-vacio` (vuelto en grande). Solo se ve con el ticket vacío; al cerrar el ticket con ítems no se ve, y vuelve si el ticket queda vacío y no se cerró.
5. **`avisosCaja.test.ts`**: se tipó `id: string` en el helper `aviso(...)` (svelte-check fallaba: `id = tipo` heredaba el tipo `TipoAviso`). Sin cambio de lógica.
6. **`caja-diseno-estados.spec.ts`**: un tono de error son 2 notas `sawtooth` (`audio.error()`), así que el contador sube 2 y no 1; se corrigió `antes + 1` por `antes + 2` (sigue siendo un solo sonido). Sin esto el caso 1 no podía pasar.
7. **Sin turno**: tarjeta centrada con ícono, título y botón de 56 px (el `mousedown` no roba foco). El panel de cobros recibidos sigue debajo, sin cambios. No quedó ninguna spec existente con selector cambiado en esta tanda.

Verificación: vitest 3074 en verde, eslint y svelte-check sin avisos; e2e en verde con `caja-diseno-estados`, `caja-diseno*` y `caja-*` (119 casos). Ver el cierre de abajo para el resto de las specs.
8. **`caracterizacion-dedupe-qr.spec.ts`** (Aprobado repetido): el Aprobado se simula por `/ws` y el backend no cobra, así que la recarga del ticket seguía trayendo el ítem y la tarjeta (ahora solo en el ticket vacío) no aparecía. La spec responde el `GET /api/caja/ticket` con `{ venta: null }` antes de enviar el Aprobado, como haría el backend real; no cambia ningún valor esperado.

Cierre de verificación: segunda corrida (`cobro-*`, `ajustes-devoluciones`, `conexion`, `caracterizacion-*`, `facturacion-pendiente`): 142 en verde, 1 salteado de siempre y 1 rojo (el de dedupe-qr, corregido arriba y vuelto a correr: 4 de 4 en verde).

## Correcciones de la revisión F4 (ronda 1)

Solo `frontend/` y esta carpeta.
1. **Alcance I-1**: `IndicadorConexion.svelte` suma `data-testid="indicador-conexion"` y `data-estado` (`conectado`, `conectando`, `sin-conexion`, `sin-emparejar`) en el `<p role=status>` siempre montado (sin texto visible cuando anda bien). `esperarConectada` (e2e/ayudas.ts) ahora espera `data-estado="conectado"` (condición positiva). Las specs que afirman ausencia de «Conectado» no cambian.
2. **Caja I-1**: la prioridad de la banda pasó a QR > error de código > impresora > tope > reimpresión > informativos (`lib/avisosCaja.ts`, `avisosCaja.test.ts` y comentario de `caja-diseno-estados.spec.ts` actualizados; el caso de esa spec, código vs impresora, no cambia). Se quitó de `CajaAvisos.svelte` el caso especial «con modal abierto el QR cede» (ya no hace falta: el QR siempre gana, y sigue flotando con un modal abierto). Insignia fija `avisos-ocultos` («+N avisos») cuando hay avisos tapados por prioridad (`avisosOcultos` en `lib/avisosCaja.ts`, con prueba).
3. **Caja I-2**: lógica pura nueva `lib/quitarFila.ts` (con `quitarFila.test.ts`): antes de cada vuelta espera que termine el envío en vuelo (tope 3 s) y, si la fila sigue (error, tope de 200 vueltas o envío trabado), la X de `CajaPC.svelte` muestra «No se pudo quitar el producto. Probá de nuevo.» en la banda (aviso informativo). Backend sin cambios.
4. **Caja I-3**: `MenuCaja.svelte` cierra el menú ante cualquier tecla que no sea solo modificador, sin consumirla (se cierra con `setTimeout(0)`, para que la ráfaga del lector que arranca vea el menú abierto), y ante la apertura de un modal (señal `cerrarMenusCaja` en `lib/menusCaja.svelte.ts`, disparada desde `CajaPC.svelte`). Mientras hay un menú abierto (`menusCaja.abiertos`), `destinoLectura` (`teclado/modos.ts`, parámetro nuevo `menu`) devuelve «ignorar» con `AVISO_MODAL`: la lectura suena a error como en un modal. No se tocó `modalesCaja.ts`. Pruebas: `modos.test.ts` y spec «menús: …» en `caja-diseno.spec.ts`.
5. **Caja M-4/M-5**: columnas de la fila del ticket (y de su encabezado) de `6.5em/8em` a `9.5em/11em`, para que «0,350 kg» a `text-3xl` y el importe a `text-2xl` no se pisen con el nombre ni con la X a 16 px y 20 px de base (spec nueva en `caja-pesables.spec.ts`, cajas de elementos a 1366 y 1600 de ancho). `min-h-[44px]` en el disparador de `MenuCaja` y en el botón «Cambiar» de `CajaTicket`.
6. **Caja M-7**: `PanelTeclas` subió de `bottom-[7em]` a `bottom-[11em]`; spec «el panel no tapa el botón Cobrar en 1366x768» en `caja-diseno.spec.ts`.

Nota técnica: los contadores de `menusCaja` se tocan con `untrack` (leer y escribir en un `$effect` daba `effect_update_depth_exceeded`).

## Corrección ronda 2 (F4)
- `lib/quitarFila.ts`: `DepsQuitarFila` suma `seleccionada()`, `modalAbierto()` y `cambio?()`. El bucle corta (false, sin suprimir) si la fila dejó de estar seleccionada o se abrió un modal, y si una vuelta no cambió la cantidad de la fila. `CajaPC.svelte` muestra «No se pudo quitar el producto. Probá de nuevo.» en esos casos. Pruebas nuevas en `quitarFila.test.ts`.
- `MenuCaja.svelte`: el `setTimeout(0)` de cierre por tecla solo cierra si esa apertura sigue vigente (bandera por ejecución del efecto).
- `CajaAvisos.svelte`: la insignia `avisos-ocultos` tiene `aria-label`/`title` con cantidad y tipos; `data-testid` sin cambios.
- Verificado: vitest (3084), eslint, svelte-check y las 4 specs e2e pedidas (36 pasan).
