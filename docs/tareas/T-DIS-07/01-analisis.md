# Análisis — T-DIS-07 Estilo «Almacén»: caja

## Tarea (del plan)
> Aplicar Almacén (ADR 0076, `GUIA-ALMACEN.md`) a los tokens de `app.css` (con `marca` y colores por rubro), la letra Inter incluida y la caja: cabecera `marca`, productos en 3 columnas con filtros por rubro a la izquierda, ticket a la derecha con Cobrar abajo, último ítem más grande sin color, − cantidad + en el renglón elegido, botón de cobros recibidos al pie que se ilumina. Sin cambiar el comportamiento. *Acepta:* comparación lado a lado contra `pos-rediseno/almacen/` sin diferencias abiertas salvo las deliberadas de `ESTADO.md`; `make test` y `make test-e2e` en verde (solo cambian selectores); controles ≥ 44 px; peso de la letra medido.

Marcas: ninguna. Modo `frontend` (Dueño, 2026-12-16). Diseño aprobado. Zona `pantalla-caja`.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| ADR 0076 | Tokens nuevos, Inter woff2 local, cobros recibidos sin aviso flotante | total |
| GUIA-ALMACEN §1-3 | Valores de `@theme`, `marca`, 7 rubros, radios, armado de caja | total (§4 gestión y §5 ofertas: solo por tokens) |
| RF-68 | Contador de unidades y último ítem en grande | solo estilo: más grande, negrita, sin amarillo |
| RF-63 / RF-28 | Panel: Más usados + categorías, botones con nombre, kg y 100 g, PLU, foto opcional | solo presentación (ver 3) |
| RF-80 | Panel de cobros recibidos; resalta y suena; el aviso no tapa el ticket | el botón al pie se ilumina; el sonido ya existe |
| RNF-09 / ADR 0028 | Operable con mouse/táctil, ≥ 44 px | aplica a − + y botones |
| RN-15 | Nada roba el foco; lector solo a Código | los controles nuevos llevan `tabindex=-1` y `mousedown` sin foco |
| RF-39/47, RN-13 | Cobro, impresos | sin cambios |

### Pantallas de referencia (dibujos Almacén) que entran
- Caja armada: `Main`, `CajaVacia` (con tarjeta de vuelto), `Caja1920`, `CajaBusqueda`, `CajaError` (código inexistente), `CajaSinRed`, `CajaMas` (menú Más), `CajaTeclas`.
- Cobro y modales de caja que ya existen (T-DIS-03/04): `Cobro`, `CobroMixto`, `CobroFiado`, `CobroQR`, `CobroTarjeta`, `CobroTransferencia`, `CobroRechazado`, `CobroSinRed`, `Pesable`, `Espera`, `Cancelar`, `PIN`, `CobrosRecibidos` y los demás de caja ya programados: **solo se verifican** (heredan por tokens; la única diferencia visible es el verde `marca` del primario y los crema).
- Conservar lo que el dibujo no cambia: «sin facturar», «Teclas», menús «Caja y cierres» y «Gestión», avisos de caja (`CajaAvisos`).

### Hereda solo por tokens (sin tocar el componente)
Modales (`marco-modal`), gestión (`components/gestion`, `Clientes`, `Productos`, etc.), cobro de cuenta, ayuda `H`. Las clases hardcodeadas en `PanelCobrosRecibidos.svelte` (`slate-*`, `emerald-*`) y las `#hex` sueltas (ver Riesgos) no cambian con los tokens.

### Fuera de alcance
- `CajaAviso*`, `CajaNota*`, `CajaOperador*`, `CajaOferta*`, `CajaCruzada*`, `CajaPesablesFoto*`, `CajaBusquedaStock*`, `CajaClienteVencido`, `CajaSinPermiso`, `CajaCierresNotas/Asistente` → tareas de PC-4 a PC-6 (ya en espera de T-DIS-07).
- Foto del producto en el botón → T-PC5-04 frontend + `CajaPesablesFoto`.
- Pantallas de gestión nuevas (~29 de PC-4 a PC-6) → cada tarea.
- Impresos: no cambian.

## 2. Diferencias caja actual vs dibujo
| Pieza | Hoy | Dibujo Almacén |
| :--- | :--- | :--- |
| Columnas | Izquierda: código + ticket + acciones (25em/30em); derecha: panel 2/3 col. | **Invertido**: izquierda código, filtros y productos (3 col.); derecha ticket 34,25em (548 px a 16 px, 685 px a 20 px) con Total, Cliente/Factura/En espera/Más y Cobrar. Código en `CajaPC.svelte` 810-960 se reordena. |
| Cabecera | `bg-superficie`, borde | `marca` (`#123F33`), texto blanco; chip de modo blanco con ícono (Búsqueda: ámbar); botones «Caja y cierres»/«Gestión»/Teclas transparentes con borde claro; «sin facturar» ámbar claro; «Sin internet» rojo lleno. Afecta `CajaCabecera`, `IndicadorModo`, `IndicadorConexion`, `IndicadorFacturacion`, `MenuCaja` (disparador). |
| Código | borde `foco` 2,5 px + halo | igual (radio 16); error rojo; Búsqueda borde ámbar con fondo crema |
| Filtros | pestañas rectangulares `tinta`, una por categoría, `kbd` Alt+N | **píldoras** con punto de color del rubro, activa en `marca`; «Más usados» primero; el `kbd` Alt+N solo con Teclas visibles |
| Botón de producto | `suave`, 2/3 col. según ancho, sin ícono | tinte y borde del rubro (radio 16), recuadro blanco con ícono (o foto) arriba-izq., nombre 17 px en negrita, código/PLU arriba-der., pie «Importe libre» o `$X/kg · $Y/100 g` |
| Ticket (lista) | fila amarilla `bg-destacado` para el último; botones +/× a la derecha de la fila elegida | último: más grande (≈ 1,25×), negrita, sin fondo ni cartel; fila elegida: fondo `seleccion`, barra `foco`, **− cantidad +** en lugar de la cantidad; ✕ y «Quitar» ver 4 |
| Total | botón Cobrar verde que incluye el Total | **Total** (rótulo + importe enorme 48 px, borde punteado arriba) como tarjeta dentro del ticket; **Cobrar →** botón verde propio de 16 px de radio bajo las acciones, deshabilitado en `superficie-2`. Cobrar sigue siendo el único botón con `cobrar`. |
| Acciones | 4 botones 4 em | iguales en contenido; radio 12, borde `borde`, sobre `fondo`; «En espera» con píldora `marca` |
| Pie de cobros | franja blanca bajo el panel | botón único ancho al pie de la columna izquierda: «Pagos que no pasaron por la caja»; en reposo blanco + píldora «N nuevos»; con novedades borde `foco`, fondo `info`, texto azul. Cambia el rótulo (hoy «Cobros recibidos sin venta»). |
| Aviso de cobro nuevo | no hay aviso flotante en `CajaPC` hoy (solo resaltado en lista) | confirmar que no queda ninguno (ADR 0076 punto 4) |
| Letra | `system-ui` (`--font-caja`) | Inter woff2 vía `@font-face` local; `--font-caja` pasa a `Inter, system-ui…`; fallback a la del sistema |
| Cobro (modal) | ya «Cobrar $X ✓» (`CobroPie`) | mismo texto; cambia el color del medio elegido (`marca`), teclas `suave`, vuelto verde claro; solo tokens + revisar clases hardcodeadas |

## 3. Datos
- **Rubro por botón:** ya está. `GET /api/caja/panel` da `rubro_id` y `rubro_nombre` por producto y por categoría (`ProductoPanel`, `CategoriaPanel`). Sin cambios de Go.
- **Filtros por rubro vs por categoría:** el panel agrupa por **categoría** (solo PRECIO_LIBRE y PESABLE activos) y el dibujo muestra **rubros** (Fiambrería, Panadería, Verdulería, Almacén). En la base inicial coinciden (categoría = rubro salvo `Almacén/General`). Opción conservadora: agrupar en el frontend por `rubroId` desde `masUsados` + `categorias` (sin Go); el atajo Alt+2..5 sigue por orden de aparición. Ver pregunta 1.
- **Más usados:** `masUsados` ya viene (16, RF-63) con `posicion`. Nada que agregar.
- **Color del rubro:** no hay campo en `rubro`. La guía da 7 colores por nombre. Opción conservadora: tabla en el frontend nombre normalizado (sin acentos, minúsculas) → color/tinte; rubro no listado → `superficie-2` + `tinta-2`. Sin migración. Ver pregunta 2.
- **Precio por kilo:** ya viene (`precioKgCentavos`) y `precioCada100g` existe. Hoy el `/100 g` solo se muestra si el rubro es «Fiambrería»; el dibujo lo muestra en todo pesable y la guía dice «los pesables». Cambia una regla de visualización (pregunta 3).
- **Ícono del producto:** no hay dato (ni ícono ni foto en el panel; `fotosPorProducto` no se pasa hoy desde `CajaPC`). Hay `GET /api/productos/{id}/foto` (T-PC5-04, backend) pero el panel no dice quién tiene foto. Opción conservadora: ícono SVG por nombre de genérico conocido (01–06) y por rubro/tipo (balanza para pesable, etiqueta para precio libre sin otro), sin fotos hasta T-PC5-04/`CajaPesablesFoto`. Ver pregunta 4.
- **Último ítem:** `venta.ultimoItemId` ya existe.
- **Cobros nuevos:** `cobrosPendientes` y `resaltados` ya existen en `CajaPC`; el sonido (RF-80, `sonidoCobros`) está en el store. Falta solo que el botón se ilumine cuando hay pendientes (hoy solo muestra la píldora).

## 4. Comportamientos que cambia el dibujo
- **− cantidad +:** `+` ya usa `POST …/items/{id}/sumar`; `−` usa `POST …/items/{id}/supr` (una unidad por vez; en la última unidad borra la fila). Esas rutas existen y no cambian. Lo nuevo es un `−` visible; hoy solo hay `+` y ✕ (que repite `supr` hasta vaciar con `quitarFilaCompleta`).
- **Pesable en el renglón elegido:** `puedeSumar` es falso para pesables, ajustes, seña y envase → mostrar «Quitar» (la acción de `quitarFila`, que repite `supr`; el `supr` de un pesable lo borra entero). Mantiene el `data-testid="quitar-item"` y su `kbd` de `teclaBorrar`.
- **¿Se pierde el ✕ en productos comunes?** El dibujo no lo dibuja: la guía solo da `−` y `+`. Con 1 unidad `−` quita la fila. Mantener `Supr`/F-tecla igual (RN-15 intacto).
- **Ticket de arriba hacia abajo:** T-DIS-05 lo dejó así por pedido del Dueño y el dibujo lo muestra así (último abajo). Sin cambio.
- **Total vs Cobrar:** hoy el Total es el botón; ahora son dos piezas. El «Falta cobrar» (venta con pago parcial, `ticket-restante`) no está dibujado: se conserva dentro de la tarjeta de total. Cobrar mantiene `data-testid="boton-cobrar"` y `aria-label «Cobrar $X»`.
- **Teclas en `kbd`:** `.con-teclas kbd` ya pinta amarillo `#ffe27a`; los dibujos lo conservan (`CajaTeclas`). No cambia.
- **Sin choques:** RN-15 (controles con `tabindex=-1` y sin tomar foco), RF-68 (último ítem sigue destacado, por tamaño y peso), RF-80 («no tapa el ticket»: el botón no es modal), ADR 0028 (todo con mouse). Táctil: filas ≥ 56 px (dibujo 59-60), − + ≥ 44 px (dibujo 48), Cobrar 72 px, píldoras ≥ 44 px (hoy `min-h-[3.15em]` ≈ 44).

## 5. Pruebas afectadas
- **Selectores y rótulos que cambian:** `boton-cobros-recibidos` (texto «Cobros recibidos sin venta» → «Pagos que no pasaron por la caja»; `cobros-recibidos.spec.ts`, `cobros-recibidos-facturacion.spec.ts`, caracterización de ayudas), pestañas `role=tab` por categoría (`caja-pesables`, `caja-balanza`, `caja-modos`, `caracterizacion-atajos`, `caja-espera`, `ayudas.ts`), `boton-panel`, `item-sumar` (+ nuevo `item-restar`), `quitar-item`, `boton-cobrar`, `ticket-total`, `ticket-restante`.
- **Colores y medidas (cambian de valor):** `caja-diseno-ticket.spec.ts:170` (`rgb(255,241,194)` del último ítem: pasa a «sin fondo, más grande»; test de orden/«amarillo #FFF1C2» a reescribir); `caja-diseno-estados.spec.ts` líneas 99, 335, 363, 380-384 (rojo, ámbar, `rgb(255,255,255)` del botón Teclas, amarillo de teclas; el botón Teclas pasa a transparente sobre `marca`); `caja-diseno.spec.ts`, `cobro-*-diseno.spec.ts`, `modales-diseno-b/c/d`, `gestion-diseno-a/c/d`, `gestion-marco`, `marco-modal`, `cuentas-mp`, `facturacion-pendiente`, `validacion-cobro` (usan `rgb`, `#hex` o `boundingBox`): revisar cada una por tokens y por la nueva posición de columnas (el ticket pasa a la derecha: tests que miran `x`, `width`, orden DOM).
- **Estructura:** `caja-diseno.spec.ts` y `caja-diseno-ticket.spec.ts` (alto de filas, columna de 25/30 em → 34,25 em), `prueba-ram.spec.ts` (`data-destacado`/`data-item`, vista aparte, sin cambios).
- **Vitest:** `panel.svelte.test.ts` (si el agrupado pasa a rubros: nueva función pura con prueba), `cobrosRecibidos` (rótulo), no hay tests de `app.css`. Tests nuevos: mapa rubro→color, ícono, `precioCada100g` en todo pesable, estado «iluminado».
- **Caracterización:** `caracterizacion-*` miran comportamiento (lectura, ráfaga, foco): no deben cambiar salvo selectores; si cambian de comportamiento, es un defecto.

## Dependencias
- Previas: T-DIS-02 a 06 (caja, cobro, modales en Mostrador) y la guía Almacén ya aprobada. `PanelCobrosRecibidos` y `VentanaCobrosRecibidos` (modal de cobros) ya existen.
- Deja preparado: tokens `marca`, `--color-rubro-*`, Inter y la caja para que las 29 pantallas de PC-4 a PC-6 se programen encima.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | Bloquea |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Los filtros son rubros (dibujo) y el panel agrupa por categoría. ¿Agrupar por rubro? | a) por rubro en el frontend, atajos Alt+2..5 por orden b) por categoría con el nombre del rubro c) cambiar Go | a | no |
| 2 | ¿De dónde sale el color del rubro? Los rubros los crea el Dueño y no tienen color | a) tabla fija por nombre en el frontend, resto `superficie-2` b) campo `color` en `rubro` (migración + API + pantalla de Rubros) | a (b, más adelante si el Dueño lo pide) | no |
| 3 | `$/100 g` ¿en todo pesable (dibujo) o solo Fiambrería (hoy)? | a) todo pesable b) solo Fiambrería | a | no |
| 4 | Ícono del botón: no hay dato. ¿Ícono por rubro/tipo y genéricos conocidos, y foto cuando exista? | a) íconos fijos del dibujo para 01–06 y por tipo/rubro para el resto b) sin ícono hasta tener campo c) campo `icono` en producto | a | no |
| 5 | «Quitar» en pesable, ajuste, seña y envase; ¿se saca la ✕ de los comunes? | a) ✕ solo donde no hay −/+ (= «Quitar»), comunes solo −/+ b) mantener ✕ en todos | a (como el dibujo) | no |
| 6 | `−` en 1 unidad: ¿quita la fila directo o pide confirmar? | a) quita (igual que Supr hoy) b) confirma | a | no |
| 7 | «Falta cobrar» en venta con pago parcial: el dibujo no lo muestra | a) línea chica sobre el Total en la tarjeta b) en el botón Cobrar | a | no |
| 8 | Rótulo del pie: «Pagos que no pasaron por la caja» ¿también en `CobrosRecibidos` y el menú de Gestión? | a) solo el botón de la caja (dibujo) b) renombrar en todos lados | a (la pantalla de gestión se renombra con su tarea) | no |
| 9 | Inter: ¿qué pesos y versión? (peso al binario, se mide) | a) Inter variable `wght` 400-800, subset latin (≈ 100-300 kB) b) 4 estáticos 400/500/600/700/800 | a; anotar versión en `CLAUDE.md` y medir (Acepta) | no |
| 10 | Si faltan datos de rubro de un producto de Más usados (genéricos de «Otros») ¿en qué filtro caen? | a) solo en Más usados y «Todos» b) rubro «Otros» | a | no |

## Riesgos
- Reordenar columnas toca `CajaPC.svelte` (1312 líneas, ya grande): extraer `CajaProductos`/`CajaTotalCobrar` para no engordarlo.
- Colores `#hex` sueltos (`#eceae4` en filas, `#c9d8f2`, `#f2c9c5`, teclas): no siguen a los tokens; hay que migrarlos a variables o quedan «Mostrador».
- `PanelCobrosRecibidos` usa `slate/emerald/sky` de Tailwind fuera de la paleta: se ve fuera de estilo en la ventana y en sin-turno (no es caja armada: pregunta aparte si el Dueño lo quiere ahora).
- Memoria/peso: la letra y 36+ SVG se miden con `medir-ram` y el binario.
- Dos espacios de píxeles (1366 y 1920 con base 16/20) para comparar: capturar ambos.
