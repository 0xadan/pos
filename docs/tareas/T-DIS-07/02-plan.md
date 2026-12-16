# Plan — T-DIS-07 Estilo «Almacén»: caja

Estado: **borrador (a aprobar por el Dueño)**. Base `74af3394`. Fuente: `01-analisis.md` (las preguntas 1–10 se toman con la recomendación del analista: decisiones provisorias D1–D10, abajo), ADR 0076 y `docs/diseno/GUIA-ALMACEN.md`.

## Resumen (lo que ve el Dueño)
La caja pasa al estilo Almacén: cabecera verde `marca`, letra Inter, productos a la izquierda en 3 columnas con píldoras por rubro y botones con el tinte del rubro, ícono, código y precio (pesables con $/kg y $/100 g); ticket a la derecha con el último ítem más grande y en negrita sin amarillo, **− cantidad +** en el renglón elegido, Total en tarjeta y **Cobrar** como botón propio abajo; al pie, «Pagos que no pasaron por la caja», que se ilumina cuando entra un pago. Ninguna regla, ruta, atajo ni lectura del lector cambia. Sin Go. 5 tandas, un commit cada una, cada una comparada lado a lado contra los dibujos.

## Decisiones provisorias (las confirma el Dueño al aprobar)
| # | Decisión |
| :--- | :--- |
| D1 | Filtros por **rubro**, agrupando en el frontend las categorías del panel por `rubroId` (orden de primera aparición, que respeta la prioridad de Go). Alt+1 = Más usados, Alt+2..5 por orden. |
| D2 | Color del rubro: tabla fija por nombre normalizado (sin acentos ni mayúsculas) con los 7 de la guía; otro rubro → `superficie-2` + `tinta-2`. Sin migración. |
| D3 | `$/100 g` en todo pesable del panel (hoy solo Fiambrería). El consultor (`V`) no cambia. |
| D4 | Ícono: dibujos del lienzo para los genéricos conocidos (fiambres, pan, facturas, verdura, huevos, oferta) y uno por rubro/tipo para el resto; sin fotos hasta T-PC5-04. |
| D5 | Renglón elegido: comunes con **− cantidad +**; pesable, ajuste, seña y envase con «Quitar». Los comunes pierden la ✕ (`−` en 1 unidad quita la fila). |
| D6 | `−` en 1 unidad quita sin confirmar (igual que `Supr` hoy). |
| D7 | «Falta cobrar» (pago parcial) como línea chica dentro de la tarjeta del Total. |
| D8 | Rótulo nuevo solo en el botón de la caja; la ventana y Gestión conservan «Cobros recibidos» (se renombran con su tarea). |
| D9 | Inter variable `wght`, solo subset latin (ver «Letra»). |
| D10 | Productos sin rubro (genéricos de «Otros») solo en Más usados. |
| D11 | «Iluminado» = hay cobros resaltados (los 15 s de `RESALTE_MS`, ya existente); después, reposo blanco con la píldora «N nuevos» (como `Main` vs `CajaVacia`). |

## Letra: elección y medición
- **Elegido: `@fontsource-variable/inter` 5.3.2 exacta** (OFL-1.1; `devDependency` como el resto: solo se usa al compilar, nada se baja en tiempo de ejecución), lockfile con hash `sha512`. Se anota en `CLAUDE.md` (stack del frontend).
- **No** se importa `wght.css` del paquete: declara 7 `@font-face` (cirílico, griego, vietnamita, latin-ext…) y Vite copiaría las 7 woff2 al binario (~400 KB). Se escribe un `@font-face` propio en `app.css` con **solo** `files/inter-latin-wght-normal.woff2` y su `unicode-range` (U+0000-00FF cubre á é í ó ú ñ ü ¿ ¡; incluye U+2212 «−»), `font-weight: 100 900`, `font-display: swap`, familia `'Inter'`. Si Vite no resuelve el especificador del paquete en `url()`, alias `@inter` en `vite.config.ts`.
- **Medido** (paquete bajado a un temporal, 2026-12-16): `inter-latin-wght-normal.woff2` = **48.368 B** (gzip no la achica: 48.400 B). Binario +≈ 48 KB; primera carga +48 KB servidos desde `/assets/` (caché `immutable`).
- Descartado: woff2 copiado al repo — mismo archivo, pero sin versión ni hash verificables y con copia manual de licencia; subsetear a mano exige `pyftsubset` (fuera del stack).
- **Fallback:** `--font-caja: 'Inter', system-ui, 'Segoe UI', Ubuntu, Cantarell, 'Noto Sans', sans-serif`. Sin el archivo, sigue la del sistema. `--font-sans` no cambia (la caja y gestión ya usan `font-caja`).
- Servido por `web.go` sin tocar Go: CSP `default-src 'self'` permite la fuente; `.woff2` no está en la tabla de Go y toma `/etc/mime.types` (o `application/octet-stream`, que Chromium acepta para fuentes del mismo origen). Lo verifica un e2e (`document.fonts.check`). Si fallara, se para y se pregunta (sería cambio de Go).
- Licencia: la woff2 lleva la OFL en sus metadatos; se copia `LICENSE` del paquete a `docs/licencias/inter-OFL.txt`.
- **Topes:** base gzip JS **250.586 B** y CSS **13.457 B** (`make build`, `gzip -9c dist/assets/*.{js,css} | wc -c`). JS ≤ +5 % (263.115 B) con íconos; CSS ≤ 16.000 B; letra 48.368 B. RAM con `prueba-ram.spec.ts` / `medir-ram`, ≤ base + 5 MB. Latencia `caracterizacion-latencia` ≤ base (< 300 ms).

## Reglas de todas las tandas
- **Solo capa visual.** Sin Go, sin rutas, sin `config/atajos.json`, sin `teclado/`. Lógica nueva = funciones puras en `frontend/src/lib/` con Vitest; componentes de presentación con props + callbacks. Mismo orden audio → mensaje → foco.
- **CSP:** nada de `style=`; colores por rubro con tokens `--color-rubro-<nombre>` y `--color-rubro-<nombre>-tinte` en `@theme` y **mapas de clases literales** (`bg-rubro-fiambreria-tinte border-rubro-fiambreria/40`) para que Tailwind las emita.
- **RN-15:** todo control nuevo (`−`, píldoras, botón de producto, Cobrar, pie de cobros) con `tabindex=-1` y `onmousedown` `preventDefault`; el foco vuelve a Código; lector y ráfaga sin cambios.
- **ADR 0028:** controles ≥ 44 px; filas del ticket ≥ 56 px, `−`/`+` 48 px, píldoras 3,4 em, Cobrar ≥ 72 px, botón de producto ≥ 4,5 em.
- `CajaPC.svelte` (1.312 líneas, 743 de `<script>`) **no crece**: se extraen piezas (abajo). Sin `backdrop-blur`, transiciones ≤ 150 ms.
- **Specs:** solo cambian selectores, textos visibles y valores de diseño; las `caracterizacion-*` cambian solo selectores (si cambia lo que verifican, es un defecto: se para). Textos repetidos a constantes de `e2e/ayudas.ts` (`TXT_BOTON_COBROS`). Cada cambio, justificado en `03-implementacion.md`.
- **Salida de cada tanda:** (1) comparación lado a lado (ver «Comparación») sin diferencias abiertas salvo las deliberadas anotadas en `ESTADO.md`; (2) `make test` y `make lint`; (3) `make test-e2e SPEC="…"` con las specs de la tanda; la tanda 4 corre `make test-e2e` completo.

## Comparación lado a lado (todas las tandas)
- Dibujos: `make lienzo LIENZO=../pos-rediseno/almacen SALIDA=../pos-rediseno/t-dis-07/lienzo PANTALLAS="Main CajaVacia Caja1920 CajaBusqueda CajaError CajaSinRed CajaMas CajaTeclas Cobro …"` (reemplaza a `lienzo/render/shot.mjs`; los PNG de `almacen/render/` sirven de referencia rápida).
- App: `make capturas-diseno CAPTURAS=../pos-rediseno/t-dis-07/tN` (1366×768 y 1920×1080, adaptadores falsos, con el candado e2e). Se suman a `diseno/capturas.spec.ts` los estados que faltan, con los datos del dibujo (Fiambres 01 … Oferta 06, Jamón cocido 101, Queso cremoso 102, Salame milán 103; ticket de 9 artículos con Leche ×3 elegida y Rexona último; 1 en espera; 2 sin facturar; 2 cobros recibidos): `caja-main`, `caja-vacia-vuelto`, `caja-error-codigo`, `caja-busqueda-campo`, `caja-mas`, `caja-teclas`, `caja-sin-conexion`, `caja-cobros-iluminado`, `cobro-efectivo`.
- Comparador: rol `disenador` (trabajo C) con solo los pares PNG; pares guardados en `../pos-rediseno/t-dis-07/tN/pares/`.
- Ojo: los dibujos se renderizaron con `'Adwaita Sans'` (derivada de Inter, instalada en esta PC) primera en la pila; la app usa Inter. Diferencias de ±1–2 px de ancho de texto no cuentan; de tamaño, peso o corte de línea, sí.

## Tanda 0 — tokens e Inter (sin cambio de armado)
| Archivo | Cambio |
| :--- | :--- |
| `frontend/package.json`, `pnpm-lock.yaml` | `@fontsource-variable/inter` 5.3.2 exacta |
| `frontend/src/app.css` | `@font-face` latin; valores de la guía §1 (`fondo`, `superficie-2`, `suave`, `borde`, `borde-fuerte`, `tinta`, `tinta-suave`, `tinta-2`, `tinta-3`, `punto-vacio`); nuevos `--color-marca` y `--color-marca-oscuro` (hover), 14 tokens de rubro (color/tinte) y `--color-rubro-neutro*`; `--font-caja` con Inter; radios: `--radius-modal` 20, `--radius-tarjeta` 16 (ticket, producto, Cobrar). Comentario de cabecera actualizado («Almacén») |
| `CLAUDE.md`, `docs/licencias/inter-OFL.txt`, `CHANGELOG.md` | versión de la letra, licencia, entrada |
| `frontend/e2e/ayudas.ts` | `esperarLetra(page)` (`document.fonts.ready`) en la ayuda de entrada a la caja, para que las medidas no dependan del cambio de letra |
Pruebas: e2e nuevo en `caja-diseno.spec.ts`: Inter cargada (`document.fonts.check('700 16px Inter')`), `getComputedStyle(body).fontFamily` empieza con Inter, respuesta del `.woff2` 200 y sin pedidos fuera de `127.0.0.1`. Specs que cambian valores: `cobro-medios-diseno` (tokens viejos) y las de `boundingBox` que se muevan por el ancho de Inter (`caja-diseno*`, `marco-modal`, `gestion-*`). Comparación: capturas `antes` (base) y `t0` de todas las pantallas; se revisa que gestión y modales no desborden con Inter; caja contra `Main` solo en colores y letra. Peso medido y anotado. **½ sesión.**

## Tanda 1 — armado y panel de productos
| Archivo | Cambio |
| :--- | :--- |
| `views/CajaPC.svelte` | Columnas invertidas: izquierda `minmax(0,1fr)` (código + Buscar, avisos, filtros, productos, pie), derecha `34.25em` (ticket, acciones, Cobrar); gap y padding 1 em. Se mueven bloques, no lógica |
| `components/caja/CajaColumnaProductos.svelte` (nuevo) | Contenedor de filtros + grilla + pie (snippet); saca ~60 líneas de `CajaPC` |
| `components/PanelGenericos.svelte` | Sin tarjeta envolvente; píldoras 3,4 em, radio 999, punto del rubro, activa `bg-marca text-white`; `kbd` Alt+N solo con teclas; grilla `repeat(3,minmax(0,1fr))`, filas `minmax(4.5em,7.8em)`, desplazable; mantiene `role=tab`, `tabpanel`, `data-testid` |
| `components/caja/BotonProducto.svelte` (nuevo) | Tinte y borde del rubro (radio 16), recuadro blanco 3 em con `IconoProducto`, nombre 1,12 em negrita, PLU/código arriba a la derecha, pie de precio; ≥ 4,5 em |
| `components/caja/IconoProducto.svelte` (nuevo) | ≤ 12 SVG en línea (trazos del lienzo), color del rubro |
| `lib/rubros.ts` (+ test) | `claveRubro(nombre)`, `clasesRubro(nombre)` → `{ tinte, borde, punto, icono }` literales; neutro para desconocidos |
| `lib/iconoProducto.ts` (+ test) | `iconoDe(producto)` → nombre de ícono (genérico conocido > pesable por rubro > rubro > tipo > «etiqueta») |
| `lib/precioPanel.ts` (+ test) | `piePrecio(producto)`: «Importe libre», «$12.000/kg · $1.200/100 g» en **todo** pesable (con `precioCada100g`, centavos enteros), «Sin precio/kg», o el precio |
| `lib/panelRubros.ts` (+ test); `stores/panel.svelte.ts` (1 línea al cargar) | `agruparPorRubro(panel)`: mismas formas (`PanelLateral`), categorías = rubros en orden de aparición; sin rubro → solo Más usados (D1, D10) |
Pruebas: Vitest nuevos — mapa de color de rubro (los 7, acentos/mayúsculas/espacios, desconocido → neutro, clases literales completas), ícono (genéricos 01–06 por nombre, pesable de Fiambrería, Verdulería, tipo precio libre sin coincidencia, desconocido), `$/100 g` (Fiambrería y Verdulería, $12.000 → $1.200, $9.800 → $980, sin precio/kg, precio libre), agrupado (dos categorías del mismo rubro, orden, sin rubro, `pestanaActiva` fuera de rango vuelve a 0). e2e: `caja-pesables`, `caja-balanza`, `caja-modos`, `caja-espera`, `caracterizacion-atajos` (Alt+1..5 por orden de píldora), `caja-diseno` (3 columnas, botón ≥ 4,5 em, píldora ≥ 44 px, ticket a la derecha: cambian `x`/orden). Comparación: `Main`, `Caja1920` (solo columna izquierda). **1 sesión.**

## Tanda 2 — ticket, total, acciones y Cobrar
| Archivo | Cambio |
| :--- | :--- |
| `components/caja/CajaTicket.svelte` | Tarjeta radio 16; filas ≥ 56 px con borde `borde`; último más grande (≈ 1,18 em) y negrita, **sin** `bg-destacado`; elegida `bg-seleccion` + barra `foco` con **− cantidad +** (48 px, `item-restar` nuevo, `item-sumar`) o «Quitar» (`quitar-item`, su `kbd`); fuera el botón-total: tarjeta **Total** (borde superior punteado, importe 3 em, `ticket-total`, «Falta cobrar» + `ticket-restante` chico, D7); vacío con la tarjeta de vuelto (`CajaVacia`) |
| `lib/lineaTicket.ts` (+ test) | `controlesLinea(item)` → `'pasos'` / `'quitar'` (reusa `puedeSumar`) |
| `components/caja/CajaCobrar.svelte` (nuevo) | «Cobrar →» 72 px, radio 16, `bg-cobrar`; deshabilitado `bg-superficie-2 text-tinta-3`; mantiene `boton-cobrar`, `aria-label «Cobrar $X»`, `kbd` Espacio, misma condición (`puedeAbrirCobro`, `enviando`) |
| `components/caja/CajaAccionesTicket.svelte` | 4 botones radio 12, `border-borde`, `bg-superficie`; píldora de En espera `bg-marca` |
| `views/CajaPC.svelte` | `onRestarItem` = mismo guardia que `onSumarItem` + `seleccionarItem(id)` + `suprimirSeleccionado()` (lo mismo que `Supr`); monta `CajaCobrar` bajo las acciones |
Pruebas: Vitest `controlesLinea` (común, pack, pesable, ajuste, seña, envase, genérico). e2e: `caja-diseno-ticket` (último: sin fondo, más grande y negrita en vez de `rgb(255,241,194)`; `−` resta y en 1 quita; `+` igual; «Quitar» en pesable; filas ≥ 56 px), `caja-ticket`, `caja-cobro`, `caja-diseno` (Total y Cobrar visibles sin scroll con 30 ítems en las dos resoluciones), `ajustes-devoluciones`, `validacion-cobro`, `cobro-mixto-digital` (`ticket-restante`), `caracterizacion-modales`. Comparación: `Main`, `CajaVacia`, `Caja1920` (columna derecha). **1 sesión.**

## Tanda 3 — pie de cobros, cabecera y estados
| Archivo | Cambio |
| :--- | :--- |
| `components/caja/BotonCobrosRecibidos.svelte` (nuevo, sale de `CajaPC`) | «Pagos que no pasaron por la caja», ancho completo al pie de la izquierda; reposo blanco + píldora `info`; iluminado `border-foco bg-info-fondo text-info-texto`; mantiene `boton-cobros-recibidos` y `contador-cobros-recibidos`; sin aviso flotante (ADR 0076.4) |
| `lib/cobrosRecibidos.ts` (+ test) | `estadoBotonCobros(pendientes, resaltados)` → `'reposo' | 'iluminado'` (D11) |
| `components/caja/CajaCabecera.svelte`, `IndicadorModo`, `IndicadorConexion`, `IndicadorFacturacion`, `MenuCaja` (disparador) | Cabecera 3,75 em `bg-marca` texto blanco; chip de modo blanco con ícono (Búsqueda ámbar); «Teclas» solo ícono 2,75 em, borde blanco 32 %, amarillo con teclas; «sin facturar» ámbar claro; menús transparentes con borde claro; «Sin conexión» rojo lleno |
| Campo Código en `CajaPC.svelte`, `PanelBusqueda.svelte` | Radios y halos con tokens (`foco-halo`, `error-halo`, nuevo `aviso-halo`/`busqueda-fondo` en vez de `#f5d9a8`/`#fff8ec`) |
| `CajaAvisos.svelte`, `PanelTeclas.svelte`, `MenuCaja.svelte` (Más) | Error de código como `CajaError`; panel de teclas `bg-marca`; menú Más como `CajaMas` |
Pruebas: Vitest `estadoBotonCobros` (0, pendientes sin resaltar, con resaltados). e2e: `cobros-recibidos`, `cobros-recibidos-facturacion`, `caja-diseno-ticket` (rótulo vía `TXT_BOTON_COBROS`; se ilumina al llegar un cobro por WS y vuelve a reposo), `caja-diseno-estados` (Teclas transparente sobre `marca` en vez de `rgb(255,255,255)`; rojo/ámbar/amarillo sin cambio), `caja-busqueda`, `caja-modos`, `teclas`, `caracterizacion-lectura`, `caracterizacion-rafaga`. Comparación: `Main` (iluminado), `CajaVacia` (reposo), `CajaBusqueda`, `CajaError`, `CajaSinRed`, `CajaMas`, `CajaTeclas`. **1 sesión.**

## Tanda 4 — 1920, barrido de hex sueltos y verificación del cobro
- `app.css`: `#ffe27a`/`#b08a00`/`#1b1d1f` de `.con-teclas kbd` → `tecla-fondo`, `tecla-borde`, `tinta`; `#757575` → token; fallbacks `var(--color-foco, #1f4fa3)` sin hex.
- Hex sueltos → tokens: `CajaTicket` (`#eceae4`, `#6F7276`, `#084b37`), `CajaPC` (`#f2c9c5`, `#c9d8f2`), `PanelTeclas` (`#b9b6ae`), `cobro/ResumenMedio`, `CobroSumar`, `MediosEspera`, `EstadoEspera` (`#3a3d40` → `tinta-suave`), `PanelBusqueda`. Paleta cruda de Tailwind en lo que se ve desde la caja (`PanelGenericos` `amber-700`, `CajaAvisos`, `PanelTeclas`, `CajaPC` `red-700`/`slate-600`, `PanelCobrosRecibidos` `slate/emerald/sky`, `ModalCobro`) → tokens. Primario `bg-tinta` → `bg-marca` donde el dibujo lo pide: medio elegido (`CobroSelector`, `MediosEspera`), `VentanaPin`, `ModalEspera`, `CajaSinTurno`.
- 1920: escala ×1,25 ya existente; se ajusta lo que difiera de `Caja1920` (ticket 685 px, filas, píldoras). 1280×720 y 1440×900 a mano: sin superposición.
- Verificación (sin rediseñar): modales de caja ya programados contra su dibujo Almacén (`Cobro`, `CobroMixto`, `CobroFiado`, `CobroQR`, `CobroTarjeta`, `CobroTransferencia`, `CobroRechazado`, `CobroSinRed`, `Pesable`, `Espera`, `Cancelar`, `PIN`, `CobrosRecibidos`): solo se corrige color/radio que no siga a los tokens.
- Prueba e2e nueva `caja-diseno.spec.ts`: ningún `rgb` de la paleta vieja (`#F4F3EF`, `#1B1D1F`, `#FFF1C2` en ítems) en la caja armada; todo botón visible de la caja ≥ 44 px.
Pruebas: `make test-e2e` completo; `cobro-*-diseno`, `modales-diseno-*`, `marco-modal`, `cuentas-mp`, `facturacion-pendiente`. Peso, RAM y latencia finales contra los topes. `CHANGELOG.md`, ayuda `H` (rótulo del pie). Comparación final: las 9 pantallas de caja + 13 modales, en las dos resoluciones. **1 sesión.**

**Total: 4½ sesiones** (la tarea no cabe en una: cada tanda deja la caja usable y commiteada).

## Diferencias deliberadas posibles (para el Dueño)
1. Dibujos de producto (jamón, queso con foto, salame): ícono por rubro/tipo hasta que haya foto (T-PC5-04 / `CajaPesablesFoto`).
2. `CajaSinRed`: el chip «Sin internet» y el aviso «Se puede seguir vendiendo» necesitan detectar internet (backend; decisión 4 de T-DIS-05). Se compara contra «Sin conexión con el sistema».
3. Grilla: el dibujo corta en 9 botones; Más usados trae 16 y la app desplaza.
4. «Falta cobrar» en la tarjeta del Total (D7): no está dibujado.
5. Iluminado por 15 s (D11); después reposo con «N nuevos».
6. Rubros nuevos sin color (D2): gris neutro.
7. Glifos fuera del subset latin (→, ✓, ✕) salen con la letra del sistema; en la caja son SVG.
8. Gestión: menú lateral en `marca` (guía §4) no entra; es una línea en `BarraGestion` si el Dueño lo quiere ahora.
9. Ventana «Cobros recibidos» y el consultor conservan su rótulo/regla de `$/100 g` (D3, D8).

## Contrato de la API
Sin cambios: usa `GET /api/caja/panel` (`rubro_id`, `rubro_nombre`, `precio_kg_centavos`), `POST /api/caja/ticket/items/{id}/sumar` y `…/supr`, y el WS de cobros recibidos tal como están.

## Verificación
- `make test`, `make lint`, `make test-e2e` (completo en la tanda 4), `make build` + medición de peso.
- Criterio para el Dueño: abrir la caja a 1366×768 y 1920×1080, mirar los pares de `../pos-rediseno/t-dis-07/final/pares/` y la lista de diferencias deliberadas de `ESTADO.md`.

## Revisores previstos (F4)
`revisor-alcance` y `verificador` (siempre); `disenador` trabajo C (comparación por tanda); `revisor-caja` (foco, `tabindex`, lector, Alt+N, `−`, clases y tokens); `revisor-rendimiento` (vista principal de caja: peso, RAM, latencia); `revisor-dinero` (pie de precio con `precioCada100g` y `formatearPantalla`, sin cálculo nuevo); `revisor-pruebas` (volumen de specs y Vitest nuevos).

## Riesgo y carriles
- **Riesgo: normal** (solo frontend; sin dinero nuevo, cobro, estados, outbox, migraciones ni secretos).
- Zonas calientes: `pantalla-caja` (tomada), `caja`, `cobro` (tanda 4, solo colores). Números a reservar: ninguno (sin migración, ADR ni propuesta; ADR 0076 cubre la letra).

## Fuera de alcance
Pantallas de PC-4 a PC-6 (`CajaAviso*`, `CajaNota*`, `CajaOferta*`…), fotos en botones, rediseño de gestión (§4) y ofertas (§5), impresos, color de rubro editable, detección de «Sin internet».

## Riesgos
- Inter es más ancha que la letra de Mint: textos que hoy entran justo pueden cortar (gestión, modales). Tanda 0 mira todas las capturas antes de seguir.
- Cambio de letra al cargar (`swap`) mueve medidas en e2e: `esperarLetra` en la ayuda de entrada.
- Reordenar columnas cambia `x` y orden DOM: specs de `boundingBox` (22) se revisan una por una; ningún valor de negocio cambia.
- Clases por rubro dinámicas que Tailwind no emite: mapa con literales completos y test que las enumera.
- `−` nuevo es la única acción táctil nueva: usa exactamente `Supr`; lo cubre `caja-diseno-ticket` y `caracterizacion-modales`.
- Descartado: color en la tabla `rubro` (migración + API: fuera de modo frontend); importar `wght.css` completo (7 archivos al binario).
