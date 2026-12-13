# Análisis — T-DIS-02 Aplicar el diseño Mostrador a la caja y el ticket

Estado: **borrador (solo análisis; sin código tocado)**. Fuente: lienzo de Claude Design (`Sistema`, `Main`/`Caja1920` y variantes `CajaVacia`, `CajaBusqueda`, `CajaError`, `CajaMas`, `CajaSinRed`, `CajaTeclas`, `CajaCierres`), `docs/diseno/CONTEXTO-CLAUDE-DESIGN.md`, `CLAUDE.md` y el código de T-DIS-01.

## 1. Qué trae el diseño

Las 9 pantallas de caja son **un solo componente** con una propiedad `estado` (`ticket`, `vacia`, `busqueda`, `error`, `mas`, `cierres`, `sinred`) más `teclas` (true/false) y `escala`. `Main` es la misma caja a 1366×768 (escala 1, base 16 px) y `Caja1920` a 1920×1080 (escala 1.25, base 20 px, panel de 30 em y 3 columnas; a 1366 panel de 25 em y 2). **No hay diferencias de estructura entre variantes**, solo de estado. Todo el tamaño va en `em` a partir de un `font-size` base: eso es la forma de «escalar» entre resoluciones.

### Sistema «Mostrador» (Sistema.dc.html)
- **Colores** (13): fondo `#F4F3EF`, superficie `#FFFFFF`, superficie-2 `#ECEAE4`, borde `#D6D3CB`, tinta `#1B1D1F`, tinta-2 `#4A4D51`, cobrar `#0F7F5C`, éxito `#0E6B4F`, foco/modo `#1F4FA3`, aviso `#B26A00`, error `#A4231C`, factura `#5B3BA3`, destacado `#FFF1C2`. En los componentes aparecen además tintes sin token: azul `#E4ECFA/#9DB6E3/#163A7A`, verde `#E3F2EA/#8CC8AE/#0A5640`, ámbar `#FCEFD9/#E8A33D/#7A4200`, rojo `#FBE7E5/#E3A39E/#7E1A15`, violeta `#EEE9F8`, tecla amarilla `#FFE27A/#B08A00`, gris deshabilitado `#6F7276`, borde fuerte `#C9C5BB`, fondo suave `#FAF9F6`, selección `#EEF3FC`.
- **Tipografía**: fuentes del sistema (`system-ui, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans'`), cifras tabulares (`.num`), teclas en monoespaciada. Escala: importe-xl 44/800, título 24/700, código 24/400, ticket 17/400, cuerpo 16, etiqueta 13/700 mayúsculas.
- **Espaciado**: escala de 4 px (4, 8, 12, 16, 24, 32, 48). Radios 6 (teclas), 10 (botones), 14 (paneles), 12 en casi todo lo de la caja. Sombra solo en modal/menús. Transiciones de 120 ms solo en color.
- **Botones**: Cobrar (verde, el monto es el botón), primario negro, secundario blanco con borde, peligro rojo claro, fantasma subrayado, deshabilitado punteado con etapa (`Stock Alt+S PC-6`). Tamaños S 44 / M 56 / L 72. Foco = contorno 3 px azul, offset 2.
- **Modo de teclado**: píldoras ESCANEO (azul claro), BÚSQUEDA (ámbar sólido), MODAL (negro; **el Dueño ya decidió no mostrarla**, ver §3).
- **Estado de factura**: ícono + texto (✓ Facturada · CAE, … En trámite, ! Sin CAE, ✕ Rechazada, C Factura pedida).
- **Avisos** (info, éxito, aviso, error) con ícono redondo, título, texto y un botón de acción de 44 px. Campos con foco azul de 2.5 px + halo de 4 px; error rojo con ✕ y texto. Teclado numérico en pantalla. Pestañas (44 px) y tarjeta de producto. Fila «último» con insignia ÚLTIMO.
- **Teclas**: `<kbd>` ocultas por defecto (`.sin-teclas kbd{display:none}`); con `teclas` (Alt mantenido o botón) se ponen amarillas y aparece un panel oscuro con las que no tienen botón.

### Caja (layout)
1. **Cabecera** de 3,25 em: título «Caja» + píldora de modo; a la derecha «Sin internet» (solo sin red, rojo), «N sin facturar» (ámbar), botón Teclas (ícono), «Caja y cierres» (menú), «Gestión» (menú).
2. **Columna principal**: campo Código (4 em de alto, texto 1,5 em, foco azul / ámbar en búsqueda / rojo en error) + botón «Buscar A»; lista de resultados flotante en búsqueda (4 filas, la primera resaltada); **banda de aviso** de una línea (info, error, sin red) con acción y cerrar; **tarjeta Ticket** (cabecera «9 artículos · 0,250 kg» / columnas Cant., Artículo, Importe; filas de 3,5 em; lista que se llena de abajo hacia arriba con `column-reverse`; fila del último en `#FFF1C2` y negrita, fila seleccionada en azul claro con botón rojo de quitar y `Supr`; **el Total es el botón Cobrar** de 4,75 em pegado al pie de la tarjeta, 2,75 em de monto); **barra de 4 acciones**: Cliente `W`, Factura `C`, En espera `F3` (contador), Más.
3. **Panel lateral** (30/25 em): pestañas Alt+1…5, grilla de genéricos/pesables (tarjetas de 4,5 em, 3 o 2 columnas) y botón «Cobros recibidos sin venta · 2 nuevos».
4. **Menú «Más»** (Recargo, Descuento «pide PIN», Cancelar ticket en rojo) y **menú «Caja y cierres»** (4 grupos × 4: Dinero de la caja, Ventas, Turno, Otros).
5. **Estado vacío**: tarjeta verde con «Vuelto $4.300» enorme (4 em) y «Reimprimir P», más «Escaneá un producto para empezar otra venta»; Total gris deshabilitado `$0`.

## 2. Qué cambia respecto de hoy

| Hoy | Diseño |
| :--- | :--- |
| Cabecera clara con 4 enlaces (Clientes, Productos, Compras, Configuración), píldora de modo verde/azul/gris, «En espera: N (Q)» y «Conectado» | Cabecera mínima; navegación detrás de «Gestión» y «Caja y cierres»; sin «Conectado» (solo falla) |
| Título «Caja» centrado 3xl + franja `CajaResumenTurno` (fondo fijo, apertura, abrió, pantalla) ≈ 200 px | **No existe en el diseño** (ver §3) |
| Franja oscura con el último ítem **y** fila resaltada (problema §8 del contexto) | Solo la fila resaltada con insignia/negrita; sin franja |
| Tabla Artículo / Cant. / Precio / Subtotal, Total en la pie de la tabla, «Cobrar (Espacio)» abajo | Lista de 3 columnas (sin precio unitario, que baja a un detalle chico), **Total = botón Cobrar** |
| Pesables en `text-3xl` (pedido del Dueño) | Pesable como el resto (17 px) con detalle chico `0,250 kg × $12.000/kg` (ver §3) |
| «Ticket / Factura (C)», «+ Seña», «+ Envase», «Devolver seña/envase», «Asignar cliente», «Cobro de cuenta», «Consultar ventas», línea de atajos y «H Ayuda» | 4 acciones (Cliente, Factura, En espera, Más) + 2 menús; sin línea de atajos ni «H Ayuda» (queda en el menú Otros) |
| Atajos escritos dentro de los botones («Cobrar (Espacio)») | Ocultos; aparecen con Alt o con el botón Teclas |
| Avisos apilados como bloques sueltos (impresora, tope, QR, ticket, error, código inexistente) | Una sola banda de 3,25 em bajo el campo |
| Panel de cobros recibidos completo en la columna lateral | Un botón con contador |
| Fuentes del sistema sin pila definida, slate/violet/amber/emerald | Pila explícita, paleta cálida y tokens `--color-*` |
| `max-w-7xl` centrado con scroll de página | Pantalla completa de alto fijo (`height: 100vh`), solo la lista del ticket se desplaza |

## 3. Cosas del diseño que NO existen en el sistema o contradicen reglas (señaladas, no resueltas)

1. **Resumen del turno ausente.** `resumen-turno` (fondo fijo, apertura, quién abrió, pantalla) no está dibujado y los 4 e2e de caracterización + `ayudas.ts` lo usan como señal de «caja abierta» (`getByTestId('resumen-turno')`). Hay que decidir dónde vive o si sale de la caja (sección de «Caja y cierres» o un indicador chico).
2. **Pesables y `text-3xl`.** Pedido explícito del Dueño (nombre y gramos grandes) vs. fila de 17 px del diseño. En el diseño el pesable es una fila común con subtítulo.
3. **Falta «Sin internet» como señal real.** El indicador actual es la conexión WebSocket con **nuestro backend** («Sin conexión con el sistema. Reintentando…»), no internet. No hay detección de internet en el frontend (no hay `navigator.onLine` ni sondeo). El diseño muestra «Sin internet» + «Se puede seguir vendiendo» (RF offline, CLAUDE.md «Offline primero»), que sería un estado nuevo (¿backend informa si Mercado Pago/ARCA no responden?). Además el diseño no dibuja el caso «backend caído», que es más grave y hoy sí existe (`IndicadorConexion`: conectando / sin emparejar / sin conexión).
4. **«Conectado» desaparece**: hoy es un texto afirmativo y **las specs lo esperan** (`TXT_CONECTADO` en `ayudas.ts`, 5 usos). Si el diseño lo quita, cambia la señal de «listo» de todas las e2e.
5. **MODAL.** El contexto dice «sin etiqueta MODAL», pero Sistema lo define y `IndicadorModo` + 2 specs (`indicador-modo`) lo verifican con el texto MODAL. RN-15/RF-27: «hay un indicador de modo visible». Habrá que ajustar o mantener el texto para esos 2 tests (decisión del Dueño).
6. **Botones que desaparecen sin reemplazo visible**: «+ Seña», «+ Envase», «Devolver seña/envase» (`btn-rapido-sena` lo usa 1 spec), «Cobro de cuenta» (Alt+W, aparece como «Cobro de cuenta» en Caja y cierres: ok), «Consultar ventas» (en Ventas: ok), «Asignar cliente» (Cliente: ok), «Pantalla/Etiquetas» (Otros: ok). **Seña y envase no están en ningún menú del diseño** (ADR 0028: todo operable con mouse/táctil). También faltan los enlaces a «Prueba de memoria / de teclas» (secundarios) y «Compras / Productos / Clientes / Configuración» (suponemos «Gestión», cuyo menú no está dibujado).
7. **Cliente asignado y deuda**: el diseño solo tiene el botón Cliente («Asignar a María» aparece en Sistema como botón negro). No dibuja el bloque con límite de fiado superado, que hoy es un aviso con `data-testid="aviso-deuda-cliente"` (y una regla de negocio visible: deuda / límite).
8. **Multiplicador `3*`** (`multiplicador-activo`) no está en el diseño del campo Código. Hay que ubicarlo (probablemente a la izquierda del input, como hoy).
9. **«Falta cobrar» (pago parcial, `ticket-restante`)** no existe en el diseño; el botón Total solo muestra el total. Con un cobro mixto parcial el restante es lo que importa (RN-08/CP de cobro mixto).
10. **Unidades** (`contador-unidades`): el diseño las reemplaza por «9 artículos · 0,250 kg» (cuenta distinta: artículos ≠ unidades). Los e2e leen `contador-unidades` (hoy en `caja-ticket`, `caja-pesables`).
11. **«Factura» como estado del ticket**: la marca `ticket-factura-marca` (2 specs) pasa a ser el botón Factura activado; el diseño no dibuja su estado activo (se supone violeta `--color-factura`).
12. **Indicador de facturación pendiente**: hoy «Facturación pendiente (N)» **rojo** con enlace a una ruta; el diseño tiene «2 sin facturar» **ámbar**. Distinto texto, color y gravedad (ADR 0028: no depender solo del color: tiene texto).
13. **Botón «Teclas» y «mantener Alt» no existen**: hay que construir el estado global `teclasVisibles` (Alt sostenido + botón), el panel oscuro con 15 acciones y la ocultación de `kbd`. Hoy no hay nada parecido (se imprimen en los textos de los botones y en la ayuda `H`). Riesgo con RN-15 y el lector (Alt/teclas durante el escaneo).
14. **Panel de cobros recibidos** reducido a un botón: ¿abre un modal/pantalla? El diseño no dibuja a dónde lleva (hoy el panel permite «Facturar», «No es venta», pausa dentro de la caja, ver ADR 0047).
15. **Teclado en pantalla** (numérico) está en Sistema pero no en la caja: no entra en esta tarea.
16. **Lista de ticket en orden inverso (`column-reverse`)**: la fila nueva queda abajo, pegada al Total, y la lista crece hacia arriba. Cambia el orden visual si hay pocos ítems (hoy son arriba-abajo). `ticket-item` se localiza con `nth` en las specs: depende del orden en el DOM, no del visual (a validar).
17. **Datos de ejemplo que contradicen el sistema**: «Cerveza Quilmes lata 473 ml, Pack de 6» como detalle; «Pan — Importe libre» con cantidad 1; «3×» con precio de lista. Son ilustrativos, pero «0,250» y «×» con coma hay que ajustarlos a `formatearKg` y a `x3` del sistema. Texto «No existe el código … No se agregó nada al ticket.» cambia el actual «Ese código no existe.» que usa `caracterizacion-modales.spec.ts` (`getByText('Ese código no existe.')`).
18. **Cabecera a 3,25 em con botones de 3,15 em (≈ 44 px a 14 px de base)**: cumple 44 px a base 16, pero a 20 px la barra queda grande. El diseño no fija un mínimo de 56 px para las acciones de la caja (CLAUDE.md pide «mejor 56 px o más» en caja): los botones del tablero son 3,75 em × 16 = 60 px a escala 1, OK; el Cliente/Factura sí cumplen, las pestañas (3,15 em) quedan en 50 px.
19. **«Sin red» muestra «Efectivo, fiado y carga a mano andan igual»**: afirmación operativa que hay que verificar contra RF (los medios en modo Manual andan offline; transferencia/QR/tarjeta automática no). El texto del diseño no lo distingue.
20. **Escala `em` por `font-size` base**: no coincide con Tailwind (`rem`). Ver §5.

## 4. Tabla diseño → componente Svelte

| Pieza del diseño | Componente / archivo actual | Acción |
| :--- | :--- | :--- |
| Contenedor 100vh, flex columna | `CajaPC.svelte` (raíz hoy `<section max-w-7xl>`) | Nuevo `CajaLayout` o clases en la raíz; `app.css` base |
| `header` (título, modo, avisos, Teclas, menús) | `caja/CajaCabecera.svelte` | Reescribir marcado; mismas props más `facturacionPendiente`, menús |
| Píldora de modo | `IndicadorModo.svelte` | Cambiar clases (mismo `data-testid`, mismo texto) |
| «Sin internet» / «Sin conexión» | `IndicadorConexion.svelte` | Pasa a ícono + texto en la cabecera solo si falla; **«Conectado» queda oculto pero accesible** (ver preguntas) |
| «N sin facturar» | `IndicadorFacturacion.svelte` | Restyle (el store no cambia) |
| Botón Teclas / Alt | nuevo `stores/teclasVisibles.svelte.ts` + `caja/PanelTeclas.svelte` | Nuevo (lo que sigue de §3.13) |
| «Caja y cierres», «Gestión», «Más» | nuevo `caja/MenuCaja.svelte` (genérico: grupos de botones) | Nuevo; las acciones ya están en `ops`/`modales` |
| Campo Código + Buscar | inline en `CajaPC` (input con `bind:this`, no se mueve) | Cambiar clases; `bind:this` y `oninput`/`onkeydown` quedan |
| Resultados de búsqueda | `PanelBusqueda.svelte` | Pasa de bloque en flujo a lista flotante (`position:absolute`) |
| Banda de aviso | `AvisoImpresora`, `AvisoTope`, `AvisoLector`, mensaje reimpresión, `avisoActivo`, 3 avisos QR, `codigoInexistente`, `ticket.estado.error` en `CajaPC` | **Una** `caja/CajaAvisos.svelte` que decide cuál mostrar por prioridad; los `data-testid` quedan |
| Cliente asignado / deuda | `CajaTicket.svelte` (bloque `cliente-ticket`) | Mover a la barra de acciones o debajo del campo (pendiente §3.7) |
| Cabecera del ticket + filas | `caja/CajaTicket.svelte` (tabla) | Reescribir como lista de 3 columnas; `ticket-item`, `data-tipo`, `data-seleccionado` quedan |
| Total = Cobrar | `CajaTicket` (total) + `CajaAccionesTicket` (`boton-cobrar`) | Unir en un botón; `boton-cobrar` y `ticket-total` quedan como testids dentro |
| Falta cobrar | `CajaTicket` (`ticket-restante`) | Mantener (pendiente §3.9) |
| Acciones (Cliente, Factura, En espera, Más) | `caja/CajaAccionesTicket.svelte` | Reescribir; Seña/Envase/Cobro de cuenta/Consultar ventas pasan a menús |
| Panel de pestañas y genéricos | `PanelGenericos.svelte` | Restyle; columnas 2/3 por ancho |
| «Cobros recibidos sin venta» | `PanelCobrosRecibidos.svelte` (+ `CajaSinTurno`) | Fuera de esta tarea el panel completo: solo el botón de entrada |
| Estado vacío con vuelto | `modales.ultimaVentaAviso` + `CajaTicket` vacío | Nuevo bloque en `CajaTicket`; el aviso `aviso-ultima-venta` queda dentro |
| Sin turno | `caja/CajaSinTurno.svelte` | Restyle (no dibujado en el diseño; se decide con el sistema) |
| Resumen del turno | `caja/CajaResumenTurno.svelte` | **Sin diseño** (§3.1) |
| Tokens | `src/app.css` | Nuevo `@theme` |

## 5. Tokens a crear y dónde viven

Un solo lugar: **`frontend/src/app.css`** (hoy 13 líneas; solo importa Tailwind) con un bloque `@theme` de Tailwind 4, para que existan utilidades (`bg-fondo`, `text-tinta`, `bg-cobrar`, `border-borde`, `rounded-boton`…). Sin `@font-face` (offline).

- **Colores** (`--color-*`): los 13 del sistema (`fondo`, `superficie`, `superficie-2`, `borde`, `borde-fuerte`, `tinta`, `tinta-2`, `tinta-3` `#6F7276`, `cobrar`, `cobrar-oscuro` `#0A6247`, `exito`, `foco`, `aviso`, `error`, `factura`, `destacado`, `seleccion` `#EEF3FC`, `suave` `#FAF9F6`) y los **tintes de aviso por familia** (fondo / borde / texto de info, éxito, aviso, error, violeta, tecla) para no repetir hex sueltos.
- **Fuente**: `--font-sans: system-ui, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif;` y `--font-mono: ui-monospace, 'DejaVu Sans Mono', monospace`. **Estos `font-family` sí se aplican a toda la app** (hoy usa la fuente por defecto de Tailwind, que es casi la misma pila): verificar con capturas que no cambia el ancho del texto de las pantallas de gestión.
- **Texto** (`--text-*` con tamaño y `--text-*--line-height/weight`): `importe-xl` 44, `titulo` 24, `codigo` 24, `ticket` 17, `cuerpo` 16, `etiqueta` 13.
- **Espaciado y radios**: Tailwind 4 ya usa 4 px (`--spacing: 0.25rem`): no hace falta token. Radios `--radius-tecla` 6, `--radius-boton` 10, `--radius-tarjeta` 12, `--radius-panel` 14. Sombras `--shadow-menu` (la del modal, la única).
- **Escala `em`**: el diseño dimensiona todo en `em` sobre un `font-size` base (16 en 1366, 20 en 1920). Dos opciones (pregunta técnica, la resolvemos en el plan sin molestar al Dueño): (a) mantener `em` en un contenedor `.caja` con `font-size` por media query (fiel al diseño, un solo punto de ajuste, pero choca con utilidades `rem` de Tailwind), o (b) traducir a `rem` y subir `html{font-size}` por `@media` (afecta **todas** las pantallas). Recomendación: **(a)**, solo dentro de la caja, con `--caja-base` por breakpoint propio (`@theme { --breakpoint-caja: 100rem }` o `@media (min-width: 1600px)`), el mismo corte `grande = ancho ≥ 1600` del diseño.
- **Foco**: `:focus-visible` global con `outline: 3px solid var(--color-foco); outline-offset: 2px`. Ojo: hoy casi todo tiene `tabindex="-1"` (el foco se queda en Código), así que el aro se ve casi solo ahí.
- **Teclas**: clases `.sin-teclas kbd{display:none}` / `.con-teclas kbd{…}` en `app.css` (o `data-teclas` en la raíz de la caja).
- **Bordes del lector y modo**: colores de modo (`foco`, `aviso`) como utilidades `bg-modo-*`.

## 6. Riesgos

| Riesgo | Detalle y mitigación |
| :--- | :--- |
| **Foco del campo Código** | Hoy `enfocarCampo()` se llama tras cada acción y los botones tienen `tabindex="-1"` + algunos `onmousedown preventDefault`. Menús nuevos (Más, Caja y cierres, Gestión) y el botón Teclas **no deben robar el foco** y, al cerrarse, **devolverlo** al campo. Los `{#if}` de menús van en `CajaPC`, no dentro de componentes que muevan el foco. Test: `caracterizacion-atajos` («Código» enfocado tras cerrar modal) en cada tanda. |
| **Orden de oyentes** | `<svelte:window onkeydown={alTeclear}>` + `onkeydown` del input + `guarda de ráfaga` de los modales. El oyente nuevo de Alt (keydown/keyup en `window`) **debe registrarse sin `preventDefault` y sin cambiar `alTeclear`**: Alt+1…5, Alt+W, Alt+T ya son atajos reales (`caracterizacion-atajos`). Alt solo (sin otra tecla) en Linux/WebKit puede mover el foco al menú del navegador: probar en Tauri y Chromium. Soltar Alt o `blur` de la ventana debe apagar «teclas visibles» (si no, queda pegado). |
| **Lector y ráfaga** | Cambiar el campo Código de lugar o de estilo no debe cambiar su `oninput`/`onkeydown` ni su `bind:this`. El panel de teclas y los menús no pueden capturar `Enter` ni letras (modo MODAL del store `modales` si abren como modal; el diseño los muestra como popovers sin escrito: preguntar cuál modo). `caracterizacion-rafaga` y `-lectura` tienen que pasar sin tocar. |
| **Destacado del último ítem** | Hoy `ultimoItemId` va a la franja oscura **y** al resaltado de la selección (la fila seleccionada gana color). En el diseño, último = amarillo y seleccionado = azul con barra a la izquierda: cuando coinciden hay que definir cuál gana (propuesta: azul + insignia ÚLTIMO). Sin franja, el cajero ve el último solo si la lista lo muestra: con `column-reverse` queda abajo, siempre visible. |
| **Pesables `text-3xl`** | Pedido del Dueño; la fila del diseño es 17 px. Mantener 3xl solo para `tipo === 'PESABLE'` (nombre y gramos) rompe la altura fija de 3,5 em: filas con altura mínima y `line-clamp-2` como hoy. Verificar con una balanza de 20 pesables seguidos y con nombres largos a 1366×768. |
| **1366×768** | Cabecera 3,25 em + padding + campo 4 em + aviso 3,25 em + 4,75 em de Total + barra 3,75 em + 3 gaps = ~ 20 em ≈ 320 px; quedan ~ 440 px para la lista (≈ 7 filas a 3,5 em × 16 = 56 px). Con **banda de aviso y menú abierto** es justo. Objetivo explícito del contexto: Total y Cobrar siempre visibles, sin scroll de página. |
| **1920×1080** | `escala 1,25` ⇒ base 20 px; la tarjeta del ticket se estira a lo ancho. Con pantallas de 1920 de 24″ la letra de 28 px de importes es legible. Verificar 1600×900 y 1440×900 (el diseño cambia a 3 columnas en ≥ 1600). |
| **Táctil** | Pestañas de 3,15 em = 50 px y botones de cabecera de 44 px: no llegan a los 56 px que pide el contexto para la caja. «Quitar línea» solo aparece con la línea seleccionada: **hay que seleccionar por toque** antes de quitar (hoy se hace con ↑ ↓ + Supr o click en la fila; en táctil sin teclado, `Supr` es el botón). El teclado numérico en pantalla no se agrega en esta tarea. |
| **Estado global de teclas visibles** | `kbd` ocultas por CSS siguen en el DOM y las lee un lector de pantalla; `getByRole('button', { name: 'Cobrar con QR (Enter)' })` (specs de cobro) busca el **nombre accesible**: si ocultamos la tecla con `display:none`, el nombre accesible **cambia**. Esta tarea no toca esos botones (son del modal de cobro), pero en la caja los nombres de los botones **sí** cambian (p. ej. «Cobrar (Espacio)»): hay que revisar los specs que buscan por nombre. |
| **Rendimiento (RNF)** | PC de entrada, HDD, 8 GB: nada de `backdrop-blur`; `column-reverse` con 50 ítems está bien; un listener de Alt global es barato. Medir `latencia` (spec `caracterizacion-latencia`) antes y después. |
| **Anchura de la pantalla de gestión** | Cambiar `app.css` (fuente) afecta a Productos/Clientes/etc. Mantener el cambio de fuente tras una bandera de clase en la raíz de la caja o verificar las 112 capturas. |
| **Datos / negocio** | El nuevo texto «Se puede seguir vendiendo» es una afirmación de producto; no se agrega sin confirmar con el Dueño. |

## 7. Specs afectadas

- Las 8 `caracterizacion-*.spec.ts` (`atajos`, `cobro-errores`, `dedupe-qr`, `devolucion-errores`, `latencia`, `lectura`, `modales`, `rafaga`) y `ayudas.ts` / `caracterizacion-ayudas.ts` dependen de: `resumen-turno`, el texto `Conectado`, `indicador-modo`, `boton-factura`, `ticket-factura-marca`, `boton-cobrar`, `ticket-total`, `ticket-item`, `aviso-lector`, `aviso-ultima-venta`, `btn-rapido-sena` (`caracterizacion-modales`), `aviso-qr-*`, `Ese código no existe.`, `getByLabel('Código')`, `getByRole('tab')` y `getByRole('heading', { name: 'Caja', exact: true })`.
- **Las specs viejas de caja también miran el DOM de la zona** (no solo las de caracterización): `caja-ticket`, `caja-pesables`, `caja-espera`, `caja-busqueda` (`contador-unidades`), `caja-modos`, `caja-cierre`, `caja-clientes`, `caja-apertura`, `caja-cobro`, `caja-impresora` (`ticket-lista`, `item-destacado`, `pie-caja`, `indicador-espera`, `resumen-turno`, `Conectado`) y `ajustes-devoluciones` / `informe-ventas` (`btn-rapido-sena`). Son las que más selectores van a necesitar.
