
## Tanda 1 — pruebas
Escritas antes del código (agente qa). Contratos y nombres elegidos donde el plan no los fija:

| Archivo | Cubre | Estado hoy |
| :--- | :--- | :--- |
| `frontend/src/lib/rubros.test.ts` | `claveRubro` / `clasesRubro` (D2): 7 rubros, acentos/mayúsculas, neutro, clases literales (`bg-rubro-<clave>-tinte`, `border-rubro-<clave>/40`, `bg-rubro-<clave>`, `text-rubro-<clave>`; neutro `bg-superficie-2 border-borde bg-tinta-2 text-tinta-2`) | rojo: no existe `./rubros` |
| `lib/iconoProducto.test.ts` | `iconoDe` (D4): 12 nombres `fiambre pan facturas verdura huevos oferta almacen bebida lacteo perfumeria balanza etiqueta`; genéricos 01–06, pesable por rubro, rubro, tipo, reserva | rojo: no existe el módulo |
| `lib/precioPanel.test.ts` | `piePrecio` (D3): `$12.000/kg · $1.200/100 g`, Verdulería, redondeo mitad lejos de cero, «Sin precio/kg», «Importe libre», común | rojo: no existe el módulo |
| `lib/panelRubros.test.ts` | `agruparPorRubro` (D1, D10): mismo rubro en una píldora, orden de primera aparición, sin rubro solo en Más usados, no muta | rojo: no existe el módulo |
| `stores/panel.svelte.test.ts` | helper `categoria()` ahora es su propio rubro (`rubroId=id`); 2 pruebas nuevas: agrupa al cargar; `pestanaActiva` fuera de rango → 0 | 1 roja por aserción (3 píldoras en vez de 2); la otra ya pasa (el store acota igual) |
| `e2e/caja-diseno-armado.spec.ts` (nuevo, para no chocar con tanda 0 en `caja-diseno.spec.ts`) | izquierda/derecha en 1366 y 1920, sin tarjeta envolvente, 3 columnas, botón ≥ 4,5 em, píldora ≥ 44 px, activa `marca` (rgb 18,63,51), Alt+1..5 por orden, foco en Código | listadas (compilan); rojo por aserción esperado, sin correr (candado e2e de la tanda 0) |
| `e2e/caja-pesables.spec.ts` | el test de «> 5 pestañas» pasa a 5 píldoras (rubros): «Bebidas y Copetín» y «Rotisería» (rubro Almacén) van dentro de Almacén (Alt+5); Alt+2 en Búsqueda no cambia | sin correr |
| `diseno/capturas.spec.ts` | estado `04b caja main almacen` → `caja-main` (Jamón 101, Queso cremoso 102, Salame milán 103 inyectados en Más usados; ticket de 5 ítems, uno elegido) | sin correr |

Contrato asumido (para dev): grupo de rubro = `CategoriaPanel` con `categoriaId = rubroId`, `categoriaNombre = rubroNombre`, `atajo` de su primera categoría; «sin rubro» = `rubroId <= 0` o nombre vacío.

Pendiente de la tanda: estados de captura `caja-vacia-vuelto`, `caja-error-codigo`, `caja-busqueda-campo`, `caja-mas`, `caja-teclas`, `caja-cobros-iluminado`, `cobro-efectivo` (son de tandas 2–4), y ajustar `caja-balanza`, `caja-modos`, `caja-espera`, `caracterizacion-atajos` solo si fallan por selector (no usan nombres de píldora de categoría).
Diferencias con el dibujo `Main` para el Dueño: la semilla da a «Oferta» el rubro Almacén (en la app sale azul; el dibujo la muestra neutra), y el ticket de la captura usa los productos del e2e (Coca, pack de cerveza, Rexona), no los del dibujo.

## Tanda 0 — tokens e Inter (dev-frontend)
**Archivos:** `frontend/package.json` y `pnpm-lock.yaml` (`@fontsource-variable/inter` 5.3.2 exacta, devDependency); `frontend/src/app.css` (`@font-face` propio con `url('@fontsource-variable/inter/files/inter-latin-wght-normal.woff2')`, sin alias en Vite: resolvió solo; valores de la guía §1; `--color-marca` #123F33 y `--color-marca-oscuro` #0C2D24 (hover; el valor lo elegí yo, la guía no lo da); 7 rubros color/tinte + `--color-rubro-neutro*` (#50564D / #EDE6D8); `--font-caja` con Inter; radios tarjeta 16 y modal 20; cabecera «Almacén»); `CLAUDE.md`; `CHANGELOG.md`; `docs/licencias/inter-OFL.txt` (LICENSE del paquete); `frontend/e2e/ayudas.ts` (`esperarLetra`, llamada al final de `abrirEmparejada`); `frontend/e2e/caja-diseno.spec.ts` (prueba nueva de la letra); `frontend/e2e/offline.spec.ts`. Sin Go.

**Mediciones** (`make build`, gzip -9): JS 250.223 B (base 250.586; tope 263.115), CSS 13.610 B (base 13.457; tope 16.000), woff2 48.368 B (igual a lo medido). El build emite una sola woff2 (`inter-latin-wght-normal-*.woff2`). El binario sirve el woff2 con 200 sin tocar Go (e2e). RAM y latencia no se midieron aparte: `prueba-ram` pasó en la corrida completa.

**Ajustes de pruebas:**
- La prueba nueva mira `.caja` y no `body` para la familia: el `body` usa `--font-sans` (por plan no cambia) y solo `.caja` usa `font-caja`. Además de lo del plan, controla que haya un solo `.woff2`.
- `offline.spec.ts` esperaba cero `@font-face` («Fuentes del sistema»); ahora espera exactamente `['Inter']`. Lo que controla (nada remoto) sigue en los pedidos ajenos y en el bloqueo de red de esa spec.
- No hizo falta tocar `cobro-medios-diseno` ni specs de `boundingBox`: pasaron con Inter.

**Resultados:** `make test`: solo fallan las pruebas de la tanda 1 que ya escribió qa (`iconoProducto`, `panelRubros`, `precioPanel`, `rubros`, `panel.svelte.test`); el resto pasa (3670). `make lint`: los 12 errores son de esos mismos archivos de prueba de tanda 1 (módulos que no existen aún). `make test-e2e` completo: 329 pasan; fallan `caja-diseno-armado` (4) y `caja-pesables` «Más usados… 7 pestañas» (modificada por qa a 5 píldoras), todas de tanda 1, y `offline` (ya ajustada y verde: `offline` + `caja-diseno` 16/16).
**Capturas:** `../pos-rediseno/t-dis-07/t0/`. Revisadas caja con ticket, cobro y productos de gestión en 1366×768: sin desbordes. Anotado: el pesable del panel envuelve «$12.000/kg · $1.200/100 g» en dos líneas con Inter (el armado de la tanda 1 lo rehace).

## Tanda 2 — pruebas
Escritas antes del código (agente qa). Contrato: `boton-cobrar` pasa a ser un botón propio (sin `ticket-total` adentro); `ticket-total` y `ticket-restante` quedan en la tarjeta del Total; comunes con `item-restar`/`item-sumar` (48 px, sin `quitar-item`); pesable, ajuste, seña y envase con `quitar-item` («Quitar»).

| Archivo | Cubre | Estado hoy |
| :--- | :--- | :--- |
| `src/lib/lineaTicket.test.ts` | `controlesLinea` (D5): común y pack `'pasos'`; pesable, genérico, ajuste, seña, envase y sin `productoId` `'quitar'` | rojo: `controlesLinea` no existe (confirmado con vitest) |
| `e2e/caja-diseno-ticket-almacen.spec.ts` (nuevo, 5 pruebas) | último más grande, 700 y sin fondo; filas ≥ 56; `−`/`+` con `/sumar` y `/supr` (− con 1 quita, foco en Código); «Quitar» en pesable/ajuste/seña/envase; tarjeta Total, acciones radio 12, Cobrar ≥ 72 px radio 16 y deshabilitado vacío; «Falta cobrar» en la tarjeta (D7) | listadas y con eslint limpio; rojo por aserción esperado, sin correr |
| `e2e/caja-diseno-ticket.spec.ts` (3 pruebas ajustadas) | Total ya no es el botón; `Falta cobrar` fuera de `boton-cobrar`; el último sin `rgb(255,241,194)` (ahora transparente); `−` reemplaza la ✕ del común; `item-restar` 48 px; «Quitar» en pesable y genérico | sin correr |
| `diseno/capturas.spec.ts` | prueba nueva `03b` → `caja-vacia-vuelto`: cobra la Coca en efectivo con F8 y captura el ticket vacío con la tarjeta del vuelto (no toca `04b caja main`, de la tanda 1) | sin correr |

Specs que no cambian (`ticket-total` y `boton-cobrar` siguen existiendo por separado): `caja-cobro`, `cobro-mixto-digital`, `validacion-cobro`, `ajustes-devoluciones`, `caracterizacion-*`.
No cubierto: píldora `bg-marca` de En espera (necesita un ticket en espera; la mira la comparación con `Main`) y `caja-diseno` con 30 ítems (ya verifica Total y Cobrar sin scroll; solo hay que correrla).
Rojo de e2e por confirmar: el orquestador lo corre cuando el candado esté libre y la tanda 1 en verde.

## Tanda 1 — armado y panel de productos (dev-frontend)
**Archivos:** `lib/{rubros,iconoProducto,precioPanel,panelRubros}.ts`; `stores/panel.svelte.ts` (1 línea: `agruparPorRubro` al cargar); `components/caja/{CajaColumnaProductos,BotonProducto,IconoProducto}.svelte` (nuevos); `components/PanelGenericos.svelte` (sin tarjeta, píldoras de rubro con punto, grilla 3 columnas, botones por `BotonProducto`; se quitó la leyenda «no tiene pesables cargados», que el lienzo no dibuja); `views/CajaPC.svelte` (columnas invertidas: productos `1fr` a la izquierda con código, avisos y pie; ticket + acciones a `34,25em` a la derecha; gap y padding 1 em; el pie de cobros y su snippet pasaron a `CajaColumnaProductos`; `CajaPC` queda ~10 líneas más corta). Sin Go ni `teclado/`. Comportamiento igual: foco en Código, `tabindex=-1` y `mousedown` sin foco, Alt+N por posición de píldora.
**Ajustes de pruebas (justificados):**
- `precioPanel.test.ts`: el caso `1` esperaba `$0,00/100 g`; la única función de formato (`formatearPantalla`) da `$0` para cero. Corregido a `$0/100 g`.
- `caja-diseno-estados.spec.ts` (código inexistente): el aviso ya no está a la izquierda del panel sino sobre él, en la columna de productos; ahora se verifica `aviso.y+alto ≤ panel.y` y `aviso.x+ancho ≤ ticket.x`. Cambia la posición, no lo que verifica.
- Supuesto de qa «sin rubro = `rubroId <= 0` o nombre vacío»: implementado también con nombre solo de espacios. Compatible con la semilla (los genéricos de «Otros» tienen rubro 0).
**Mediciones** (`vite build`, gzip -9): JS 252.104 B (t0 250.223; tope 263.115), CSS 14.203 B (tope 16.000), woff2 48.368 B. RAM y latencia: sin cambio medible esperado, las corre la tanda 4.
**Resultados:** Vitest 3712 verdes salvo `lineaTicket.test.ts` (tanda 2, de qa; `controlesLinea` aún no existe, también lo marca `svelte-check`, único error de `make lint`). `make test-e2e` completo: pasa todo salvo las specs de ticket de la tanda 2 (`caja-diseno-ticket`, `caja-diseno-ticket-almacen`); `caja-diseno-armado`, `caja-pesables` y `caja-diseno-estados` verdes. Capturas en `../pos-rediseno/t-dis-07/t1/` (`04-caja-main-*`).
**Diferencias abiertas contra `Main`/`Caja1920` (columna izquierda):** fotos de Queso cremoso, Jamón y Salame (el lienzo muestra imágenes; D4: íconos hasta T-PC5-04); «Oferta» sale azul (semilla le da rubro Almacén; el dibujo la muestra neutra); falta la franja de pagos al pie (la captura no tiene cuentas con `ver_cobros`; el rótulo y el estilo son de la tanda 3); el aviso rojo «Abrí la caja con F» de la captura es de la semilla, no del armado. Cabecera, ticket, Total, Cobrar y «2 sin facturar» son de las tandas 2 y 3.

## Tanda 3 — pruebas
Escritas antes del código (agente qa). Contratos que fijo donde el plan no: `estadoBotonCobros(pendientes: number, resaltados: number)` recibe cantidades; el botón sigue con `boton-cobros-recibidos` y `contador-cobros-recibidos`; el estado «Sin conexión» es `indicador-conexion` (el texto no cambia a «Sin internet» como dibuja el lienzo: la spec vigente lo prohíbe).

| Archivo | Cubre | Estado hoy |
| :--- | :--- | :--- |
| `src/lib/cobrosRecibidosBoton.test.ts` | `estadoBotonCobros` (D11): (0,0) y (3,0) reposo; (3,3), (5,2), (0,1) iluminado | rojo: no existe la función (confirmado con vitest, 4 de 4) |
| `e2e/caja-diseno-almacen-estados.spec.ts` (nuevo, 6) | pie de cobros: rótulo `TXT_BOTON_COBROS`, ancho completo bajo el panel, ≥ 44 px, `tabindex=-1`, reposo blanco/borde `#DCD3C1`, iluminado (borde foco 2 px, fondo info, píldora foco, suena), sin aviso flotante, vuelve a reposo a los 15 s con «3 nuevos»; cabecera `marca` 60 px, chip, Teclas ícono 44 px, menú transparente, Búsqueda ámbar; banda de error 52 px; sin conexión rojo lleno; menú Más filas ≥ 56 px; panel Teclas `marca` | listadas y con eslint limpio; sin correr (candado e2e ocupado) |
| `e2e/caja-diseno-estados.spec.ts` | «Teclas»: el botón en reposo pasa de blanco `rgb(255,255,255)` a transparente `rgba(0,0,0,0)` (plan tanda 3) | sin correr |
| `e2e/ayudas.ts` | constante `TXT_BOTON_COBROS = 'Pagos que no pasaron por la caja'` | — |
| `diseno/capturas.spec.ts` | `39`…`44` al final: `caja-error-codigo`, `caja-busqueda-campo`, `caja-mas`, `caja-teclas`, `caja-sin-conexion`, `caja-cobros-iluminado` (+ `caja-cobros-reposo`); 03b/04b intactos | sin correr |

Para el orquestador: `caja-diseno-ticket.spec.ts` línea ~349 espera `/^Cobros recibidos sin venta/`; es de la tanda 2 y no la toqué: pasa a `TXT_BOTON_COBROS` (si no, queda roja por el rótulo). Rojo de e2e por confirmar cuando el candado esté libre.

## Tanda 2 — ticket, Total, acciones y Cobrar (dev-frontend)
**Archivos:** `lib/lineaTicket.ts` (`controlesLinea`); `components/caja/CajaCobrar.svelte` (nuevo: «Cobrar →» 72 px, radio 16, `boton-cobrar`, `kbd` Espacio, misma condición `puedeAbrirCobro`/`enviando`); `CajaTicket.svelte` (tarjeta radio 16; encabezado `4em/1fr/7.4em`; filas con borde `superficie-2`; último con nombre e importe a 1,15 em y negrita, sin fondo; elegida con `bg-seleccion` + barra `foco`, «− cantidad +» de 48 px (`item-restar`, `item-cantidad` entre los botones, `item-sumar`) o «Quitar» (`quitar-item`); tarjeta Total con borde superior punteado, importe 3,25 em y «Falta cobrar» + `ticket-restante` chico (D7); ya no recibe `teclaCobrar` ni `onCobrar`); `CajaAccionesTicket.svelte` (altura 3,5 em del contenedor, píldora de En espera `bg-marca`); `views/CajaPC.svelte` (`onRestarItem` = guardia de `onSumarItem` + `seleccionarItem` + `suprimirSeleccionado`, o sea Supr; monta `CajaCobrar`). Sin Go ni `teclado/`.
**Ajustes de pruebas (justificados):**
- En el renglón elegido de un común, `item-cantidad` es el número entre − y + (el dibujo muestra «3», no «3×», y no hay columna de cantidad); `caja-diseno-ticket-almacen` y `caja-diseno-ticket` esperaban «3×»/«» y pasan a «3»/«1» (con la fila elegida). Sin elegir, sigue «2×» y vacío con uno.
- `caja-diseno-ticket`: tras `ArrowUp` se esperaba un `quitar-item`; ahora una sola fila con `quitar-item` o `item-restar` (depende de qué fila elige la flecha). 30 ítems: `ticket-total` se mide fuera de `boton-cobrar`.
- Altura de la barra de acciones: la fijé en el contenedor (3,5 em = 56 px, como el dibujo) y los botones `h-full`; antes cada botón medía 4 em × 0,9375.
**Mediciones** (`vite build`, gzip -9): JS 252.385 B (tope 263.115), CSS 14.324 B (tope 16.000).
**Resultados:** `make test`: solo falla `cobrosRecibidosBoton.test.ts` (4, tanda 3, de qa). `make lint`: único error, ese mismo archivo. `make test-e2e` completo: todo verde salvo `cobro-qr` «429_60s», que falló una vez por `indicador-conexion` y pasa sola (14/14, flaky de conexión, no del ticket). Capturas en `../pos-rediseno/t-dis-07/t2/`.
**Diferencias abiertas contra `Main`/`CajaVacia`/`Caja1920` (columna derecha):** la columna Cant. muestra «2×» solo con más de uno y vacío con uno o pesable (el dibujo muestra «1», «0,250»; lo fijan `cantidadVisible` y varias specs desde T-DIS-05: decisión del Dueño si se cambia); la barra del encabezado del ticket en el dibujo scrollea desde abajo (column-reverse), la app de arriba hacia abajo (pedido del Dueño, T-DIS-05); sin la tecla visible (`kbd`) hasta tocar Alt, igual que antes. De otras tandas: cabecera verde y «2 sin facturar», pie de cobros, fotos del Queso cremoso/Jamón/Salame, «En espera» sin ticket de la captura (la captura no tiene uno en espera, por eso no se ve la píldora).
