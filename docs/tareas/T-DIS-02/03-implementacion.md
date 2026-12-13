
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
