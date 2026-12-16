# Guía de estilo «Mostrador»

> **Desde el 2026-12-16 manda `GUIA-ALMACEN.md`** en colores, letra y armado de la caja. Esta guía vale para todo lo demás.

Sale del lienzo de Claude Design (`../pos-rediseno/lienzo/project/*.dc.html`, exportado el 2026-12-12). Sirve para dibujar o programar una pantalla nueva que no se distinga de las del Dueño, sin abrir el lienzo. Manda el HTML del lienzo; los PNG de `lienzo/render/` son de una exportación anterior y algunos difieren (ver §8). Reglas de fondo: `CONTEXTO-CLAUDE-DESIGN.md` §4. Los estilos A, B y C (`Estilo*.dc.html`) fueron exploraciones: no son regla.

**Idea en una frase** (artboard `Sistema`): fondo cálido y neutro, tinta casi negra y un solo color de acción, el verde de Cobrar; negro para confirmar lo demás, rojo claro para lo que borra, azul solo para foco y selección. Fuentes del sistema, sombras mínimas, sin animaciones largas.

## 1. Tokens

Columna «@theme»: nombre en `frontend/src/app.css`. **FALTA** = el lienzo lo usa y no hay token; antes de usarlo se agrega a `@theme` con ese nombre propuesto (nunca un hex suelto).

### 1.1 Colores

| Lienzo | @theme → clase | Uso |
|---|---|---|
| `#F4F3EF` | `fondo` → `bg-fondo` | Fondo de pantalla; recuadros de dato dentro de un modal; botón ✕ del modal |
| `#FFFFFF` | `superficie` → `bg-superficie` | Paneles, tarjetas, modales, botones secundarios, navegación lateral |
| `#FAF9F6` | `suave` → `bg-suave` | Cabecera de tabla, pie de modal, teclas del teclado numérico, tarjetas dentro de un modal |
| `#ECEAE4` | `superficie-2` → `bg-superficie-2` | Presionado, sub-navegación activa, fondo del segmentado, deshabilitado, insignia neutra, línea entre filas (`border-superficie-2`) |
| `#D6D3CB` | `borde` → `border-borde` | Borde de tarjetas, tablas y botones secundarios |
| `#C9C5BB` | `borde-fuerte` → `border-borde-fuerte` | Borde de campos sin foco, borde punteado de «+ Agregar…» |
| `#1B1D1F` | `tinta` → `text-tinta`, `bg-tinta` | Texto, totales, botón primario, ítem activo de la navegación |
| `#3A3D40` | **FALTA** (`tinta-medio`) | Texto de apoyo fuerte: sub-navegación inactiva, instrucción del modal, insignia neutra (108 usos) |
| `#4A4D51` | `tinta-2` → `text-tinta-2` | Texto secundario, etiquetas, descripciones |
| `#6F7276` | `tinta-3` → `text-tinta-3` | Texto de botón deshabilitado, íconos de estado vacío |
| `#8C8B87` | **FALTA** (`apagado`) | Tecla de etapa futura en la Ayuda, borde del punto vacío del PIN. En los artboards de modal es además el fondo (simula la caja velada) |
| `#0F7F5C` / `#0A6247` | `cobrar` / `cobrar-oscuro` | Botón Cobrar y «Volver a la caja»; el oscuro, su hover y la tecla sobre verde |
| `#084B37` | **FALTA** (`cobrar-borde`) | Borde de la tecla sobre el botón verde |
| `#1F4FA3` / `#C9D8F2` | `foco` / `foco-halo` | Borde de campo con foco (2.5 px) y halo (4 px); aro de botón (3 px, separación 2); barra de fila elegida; barras del informe; círculo «i» |
| `#EEF3FC` | `seleccion` → `bg-seleccion` | Fila, chip o tarjeta elegida (con borde 2 px `foco` y texto `info-texto`) |
| `#E4ECFA` `#9DB6E3` `#163A7A` | `info-fondo` `info-borde` `info-texto` | Aviso informativo, insignia «En trámite / A revisar», modo ESCANEO, contador «2 nuevos» |
| `#E3F2EA` `#8CC8AE` `#0A5640` | `exito-fondo` `exito-borde` `exito-texto` | Vuelto, «✓ Conectada», «✓ Facturada», «✓ Dentro del límite», botón «Justo» |
| `#0E6B4F` | `exito` → `bg-exito` | Círculo «✓» de aviso |
| `#FCEFD9` `#E8A33D` `#7A4200` | `aviso-fondo` `aviso-borde` `aviso-texto` | Pendiente, deuda, diferencia de caja, «2 sin facturar» |
| `#B26A00` | `aviso` → `bg-aviso` | Círculo «!», modo BÚSQUEDA |
| `#FFF8EC` / `#F5D9A8` | **FALTAN** (`busqueda-fondo`, `aviso-halo`) | Campo de la caja en modo Búsqueda (fondo y halo) |
| `#FBE7E5` `#E3A39E` `#7E1A15` | `error-fondo` `error-borde` `error-texto` | Aviso de error, botón de peligro, ✕ de quitar línea |
| `#A4231C` | `error` → `text-error`, `bg-error` | Texto del botón de peligro, borde de campo inválido (2 px), círculo «✕», chip «Sin internet» |
| `#F2C9C5` | **FALTA** (`error-halo`) | Halo del campo de código inexistente |
| `#5B3BA3` / `#EEE9F8` | `factura` / `violeta-fondo` | Solo la marca «C · Factura pedida» |
| `#FFF1C2` | `destacado` → `bg-destacado` | Último ítem del ticket |
| `#FFE27A` / `#B08A00` | `tecla-fondo` / `tecla-borde` | Teclas visibles con Alt |
| `#B9B6AE` | **FALTA** (`tinta-inversa-2`) | Texto secundario sobre el panel negro de teclas |
| `rgba(27,29,31,0.35)` | `velo` (hoy `rgb(15 23 42 / 0.5)`, azulado: **no coincide**) | Velo detrás de menús y modales |

### 1.2 Tipografía

Familia: `font-caja` (del sistema; nunca fuentes web). Monoespaciada (`font-caja-mono`) solo en `kbd`. Todo número lleva `tabular-nums`. Solo dos pesos «fuertes»: 700 y 800; 600 para botones y navegación; 400 para texto corrido.

| Lienzo (px / peso) | @theme → clase | Uso |
|---|---|---|
| 44 / 800, tracking −0.02em | `text-importe-xl` (el token trae 700: **corregir a 800**) | Total de la caja, importe del pesable |
| 40 / 800, derecha | **FALTA** (`importe-l`) | Campo de importe con teclado numérico |
| 28–32 / 800 | **FALTA** (`cifra`, 28) | Cifra de tarjeta de resumen; totales de formulario (30–32) |
| 26 / 800, tracking −0.01em | **FALTA** (`titulo-pantalla`) | `h1` de gestión |
| 24 / 700 | `text-titulo` | Título de estado de espera, importe de fila destacada |
| 24 / 400 | `text-codigo` (el token trae 600: **no coincide**) | Campo de código de la caja |
| 22 / 700 | **FALTA** (`titulo-modal`) | `h2` de la cabecera de modal |
| 20 / 700 | `text-xl font-bold` | Título de sección (`h2` dentro de Configuración) |
| 18 / 700 | `text-lg font-bold` | Título de tarjeta de lista |
| 17 / 400–600 | `text-ticket` | Líneas del ticket, filas de lista, botón mediano |
| 16 / 400 | `text-cuerpo` | Texto base, filas de tabla |
| 15 / 400–600 | **FALTA** (`nota`) | Descripción bajo el título, botones de gestión, sub-navegación |
| 14 / 400–700 | `text-sm` | Segunda línea de tarjeta, insignias, botón chico |
| 13 / 700, MAYÚSCULAS, tracking 0.05em | `text-etiqueta` (trae 600: **corregir a 700**) + `uppercase tracking-[0.05em]` | Etiqueta de campo, cabecera de tabla, título de grupo |

### 1.3 Radios, sombras, espaciado, movimiento

| Lienzo | @theme → clase | Uso |
|---|---|---|
| 5–6 px | `rounded-tecla` | `kbd` |
| 8 px | **FALTA** (`chico`; hoy `rounded-lg`) | Botón chico (44), insignia, sub-navegación, pestañas, botones de la cabecera de la caja |
| 10 px | `rounded-boton` | Botones de 48–56, campos de gestión, teclas numéricas, navegación lateral |
| 12 px | `rounded-tarjeta` | Tarjetas, tablas, avisos, campos grandes (72), botón principal de modal (60), buscador |
| 14 px | `rounded-panel` | Menú flotante, panel de espera, recuadro de precio |
| 16 px | `rounded-modal` | Marco del modal, menú «Caja y cierres» |
| 999 px | `rounded-full` | Chips, contadores, modo de teclado, círculos de ícono, puntos del PIN |
| `0 1px 2px /.12, 0 12px 32px /.25` | `shadow-modal` | Modales **y menús flotantes** |
| `0 8px 24px /.18` | **FALTA** (`shadow-desplegable`; `shadow-menu` es otro valor que el lienzo no usa) | Lista de resultados bajo el buscador |
| `0 1px 2px /.15` | **FALTA** (`shadow-segmento`) | Opción activa del segmentado |

- **Espaciado:** escala de 4 px: 4, 8, 12, 16, 24, 32, 48. Entre tarjetas de una lista 10–12; entre bloques 16; relleno de tarjeta 16×18; relleno de pantalla 20×24. Las tarjetas y tablas **no llevan sombra**: se separan con borde de 1 px.
- **Movimiento:** solo transición de color de fondo, 120 ms. Nada más.
- **Íconos:** SVG en línea de trazo (`viewBox 0 0 24 24`, `stroke="currentColor"`, grosor 2 a 2.5, puntas redondas), 16 px en chips, 20 px en botones. Los estados usan un carácter en negrita 900, no un ícono: `✓` `…` `!` `✕` `i` `C`.
- **Medidas en código:** en la caja y los modales se escriben en `em` sobre `.caja` (px ÷ 16; por ejemplo 56 px → `h-[3.5em]`), así crecen solas (§2). Colores, nunca arbitrarios.

## 2. Esqueletos (1366×768 → 1920×1080)

### 2.1 Gestión (`Productos`, `Clientes`, `Compras`, `Configuracion`, `CobrosRecibidos`, `FacturacionPendiente`)

```
┌ nav 248 ─┬ main (relleno 20×24, separación 16) ───────────────┐
│ Volver   │ h1 26/800 + subtítulo 15        [sec] [sec] [PRIM] │ cabecera, mín. 48
│ ítems 48 │ (tarjetas de resumen, 2 o 3 columnas, separación 12)│ opcional
│ …        │ [buscador 52 ───────────] (chip)(chip)(chip)        │ opcional
│          │ ┌ tabla o lista: ocupa el resto, desplaza adentro ┐ │
│ Sesión   │ └────────────────────────────────────────────────┘ │
└──────────┴────────────────────────────────────────────────────┘
```

- **Navegación lateral:** 248 px, `bg-superficie`, borde derecho `borde`, relleno 12, separación 4. Arriba «← Volver a la caja»: 56 alto, radio 12, `bg-cobrar`, blanco, 17/700, margen inferior 12. Ítems: 48 alto, radio 10, relleno 0×14, 16/600; el activo `bg-tinta` blanco 700. Contador a la derecha: píldora 13/700, relleno 2×8 (azul `info` para novedades, ámbar `aviso` para pendientes). Al pie «Sesión: Dueño», 14 `tinta-2`. Orden: Productos, Clientes, Compras, Cobros recibidos, Facturación pendiente, Configuración.
- **Cabecera:** `h1` + subtítulo (cantidad «4.012 productos» o ruta «Productos › Ficha»); acciones a la derecha, 48 alto, la principal última y en negro («+ Nuevo producto»). Como mucho una primaria por pantalla.
- **Contenido:** ancho útil 1.070 px. Solo se desplaza la tabla o lista; cabecera, filtros y totales quedan fijos.
- **Sub-navegación (solo Configuración):** columna de 200 px a la izquierda del contenido, separación 16; ítems 44 alto, radio 8, 15/600 `tinta-medio`; activo `bg-superficie-2` `text-tinta`. A la derecha: fila con `h2` 20/700 + primaria de la sección, descripción 15 `tinta-2`, y debajo las tarjetas (separación 12). Secciones: Comercio, Impresora, Caja y teclas, Genéricos, PIN del Dueño, Cuentas de cobro, Cobros recibidos, Facturación. Una sección nueva se agrega al final.
- **Ficha / formulario** (`ProductoFicha`, `CompraNueva`): tarjeta blanca con el formulario (relleno 20, separación 14) y, si hay historial, una segunda de 300 px a la derecha. «Guardar» va en la cabecera, no al pie.
- **1920×1080:** el lienzo no tiene artboard de gestión grande. Por combinación con `Caja1920`: la misma pantalla con base 20 px (todo ×1,25: navegación 310, filas 70) desde 1600 px de ancho; la tabla gana filas visibles, no columnas. **A confirmar por el Dueño.**

### 2.2 Caja (`Main`, `Caja1920`, `CajaVacia`, `CajaBusqueda`, `CajaError`, `CajaSinRed`, `CajaTeclas`, `CajaMas`, `CajaCierres`)

- **Cabecera** 52 alto, blanca, borde inferior: «Caja» 20/700 + píldora de modo (28 alto, 13/800) | a la derecha, botones de 44 alto y radio 8: chip «Sin internet» (rojo lleno, solo sin red), «2 sin facturar» (ámbar), Teclas (44×44), «Caja y cierres», «Gestión».
- **Cuerpo** (relleno 12, separación 12): columna del ticket + panel derecho de 400 px.
  - Campo de código 64 alto (borde 2.5 `foco` + halo) + botón «Buscar».
  - Aviso de una línea, 52 alto (solo si hay).
  - Ticket: tarjeta con cabecera de tabla, filas de 56 mínimo (17 px; cantidad, nombre + detalle 14, importe 700, ✕ solo en la elegida), último ítem `bg-destacado`, elegida `bg-seleccion` + barra izquierda 4 px `foco`. Abajo, pegado, **el total es el botón Cobrar**: 76 alto, `bg-cobrar`, «Total» 18/600 a la izquierda e importe 44/800 + flecha a la derecha; con ticket vacío, `bg-superficie-2` `text-tinta-3`.
  - Acciones del ticket: 4 botones iguales de 60 alto, radio 12 (Cliente, Factura, En espera + contador negro, Más).
  - Panel derecho: pestañas (44 alto, radio 8, activa negra), grilla de 2 columnas de botones de 72 alto (`bg-suave`, nombre 700 + código y nota 13 `tinta-2`), y al pie «Cobros recibidos sin venta» 48 alto con contador.
- **1920×1080:** misma pantalla con base 20 px (×1,25): cabecera 65, total 95, filas 70; el panel derecho pasa de 25em a 30em (600 px) y de 2 a 3 columnas. Total y Cobrar siempre visibles; solo se desplaza la lista.

### 2.3 Modal (`Cobro`, `Cliente`, `Pesable`, `Movimiento`, `Ventas`, `Informe`, `CierreZ`, `Cancelar`, `PIN`…)

- **Velo** sobre toda la pantalla y **marco** centrado: `bg-superficie`, `rounded-modal`, `shadow-modal`, sin borde.
- **Cabecera** fija, 72 alto, relleno 0×16 a la derecha y 24 a la izquierda, borde inferior `superficie-2`: título 22/700 y, a la derecha, ✕ de 48×48, radio 10, `bg-fondo` (cierra; equivale a `Esc`).
- **Cuerpo**: relleno 20×24, separación 14. Es lo único que se desplaza.
- **Pie** fijo, 88 alto, `bg-suave`, borde superior `superficie-2`, relleno 0×24, separación 12, alineado a la derecha: secundarios (56–60 alto) y **una** acción principal última (60 alto, radio 12, 20/700, negra; verde con el monto y ✓ si cobra; roja llena si es irreversible). A la izquierda puede ir un fantasma («Vender sin cliente»). El lienzo **no dibuja «Cancelar»** en el pie. Un modal de consulta (`Ventas`, `Ayuda`, `Precio`) no lleva pie.
- **Tamaños** (ancho × alto en 1366×768): PIN 440×640 · confirmación 640×460 · consulta simple 760×520 · formulario con teclado numérico 820–860×600–620 · dos columnas 900–980×620–660 · cobro 1040×688 · tabla + detalle 1240×680–700. Nunca más de 1240×700.
- **Con teclado numérico:** cuerpo en dos columnas, contenido a la izquierda y teclado de 264 px a la derecha, separación 16.
- **1920×1080:** el lienzo no lo dibuja; lo ya implementado (`MarcoCobro.svelte`) escala en `em` con la base de 20 px (×1,25) y sigue centrado.

## 3. Patrones

### 3.1 Botones

| Tipo | Medidas | Colores | Ejemplo | Artboard |
|---|---|---|---|---|
| Cobrar (el monto es el botón) | 60 alto, radio 12, 24–26/800, ✓ a la derecha; en la caja 76 | `bg-cobrar` blanco | «$12.500 ✓», «Cobrar $12.500» | `Cobro`, `CobroCuenta`, `ClienteFicha` |
| Primario | gestión 48 / 15 / 700, radio 10 · modal 60 / 20 / 700, radio 12 | `bg-tinta` blanco | «+ Conectar cuenta», «Retirar $5.000» | `Configuracion`, `Movimiento` |
| Secundario | gestión 48 / 15 / 600 · modal y caja 56 / 16–17 / 600, radio 10 | `bg-superficie` + `border-borde` | «Probar», «Imprimir» | `Productos`, `Informe` |
| Chico (dentro de fila o tarjeta) | 44 alto, relleno 0×14, radio 8, 14/600 | igual al secundario | «Editar», «Facturar» | `Configuracion`, `CobrosRecibidos` |
| Peligro | 56 alto, radio 10, 17/700 | `bg-error-fondo` `text-error` | «Cancelar ticket» | `Sistema`, `CajaMas` |
| Peligro irreversible (pie de modal) | 60 alto, radio 12, 18/700 | `bg-error` blanco | «Cancelar ticket» | `Cancelar` |
| Peligro secundario | como secundario | `text-error` + `border-error-borde` | «Anular venta» | `Ventas` |
| Fantasma | 56 alto, 16–17/600, subrayado (separación 4) | transparente, `text-tinta` | «Vender sin cliente» | `Cliente` |
| Agregar (punteado) | 44–56 alto, borde 1 px punteado `borde-fuerte` | `bg-superficie` `text-tinta-medio` | «+ Nuevo cliente», «+ Agregar código» | `Cliente`, `ProductoFicha` |
| Deshabilitado | misma medida | `bg-superficie-2` `text-tinta-3`, sin borde | «Esperando $23.200…», «No cobrado» | `CobroQR`, `CobroSinRed` |
| De etapa futura | misma medida | deshabilitado + borde punteado + etapa en 12 px | «Stock Alt+S PC-6» | `Sistema` |

Estados: foco = aro 3 px `foco` a 2 px; presionado = `bg-superficie-2` + `border-borde-fuerte`. Alturas: 44 mínimo en gestión, 56 en caja y modales, 60–76 la acción principal. El texto del botón dice qué hace y con cuánto («Abrir turno con $20.000», «Imprimir 3 etiquetas», «Guardar compra · $45.000»). Si pide PIN, termina en « · PIN».

### 3.2 Selectores (tres, cada uno con su uso)

- **Chips** (filtros y opciones): píldora de 48 alto, relleno 0×16, 15/600, separación 8. Elegido: borde 2 px `foco`, `bg-seleccion`, `text-info-texto`. Texto: «Todos», «Con deuda», «A revisar · 2». `Productos`, `Movimiento`.
- **Segmentado** (cambia el modo de todo el modal): caja `bg-superficie-2` radio 12 con relleno 4; opciones de 48 alto, radio 9, 17 px; activa blanca 700 con `shadow-segmento`. «Retiro | Ingreso». `Movimiento`, `Informe`.
- **Pestañas negras** (solo el panel de productos de la caja): 44 alto, radio 8, 14/600, activa `bg-tinta` blanca. `Main`.
- **Casilla:** 24×24, `accent-color` tinta, con su texto de 16 al lado. `CompraNueva`, `Etiquetas`.

### 3.3 Lista de tarjetas (`Configuracion`, `FacturacionPendiente`, `Espera`)

Tarjeta: fila flexible, relleno 16×18, radio 12, `bg-superficie`, `border-borde`, separación interna 16; entre tarjetas 10–12. Contenido: (círculo de estado de 40 px, opcional) · título 18/700 + segunda línea 14–15 `tinta-2` (o del color del estado) · insignia · botones chicos de 44. Dentro de un modal la tarjeta va en `bg-suave` y mide 80 de alto. Texto típico: «Mercado Pago Adán» / «QR de la caja · Point · ve cobros sin venta» / «✓ Conectada» / «Probar» «Editar».

### 3.4 Tabla (`Productos`, `Clientes`, `CobrosRecibidos`, `Ventas`)

Contenedor: `bg-superficie`, `border-borde`, radio 12, ocupa el resto y desplaza adentro. Cabecera fija: `bg-suave`, relleno 12×18, 13/700 MAYÚSCULAS `tinta-2` (tracking 0.04em), borde inferior `borde`. Filas: grilla con las mismas columnas, 56 de alto mínimo, relleno 0×18, separación 16, 16 px, línea inferior `superficie-2`; texto que no entra se corta con «…». Importes a la derecha; estado como insignia; acciones como botones chicos en la última columna. Fila elegida: `bg-seleccion` + barra izquierda de 4 px `foco`. Sin rayas alternadas, sin líneas verticales. Dentro de un modal: filas de 52, relleno 0×14, separación 12.

**Tarjetas de resumen** sobre la tabla (`Clientes`, `Compras`, `ClienteFicha`): 2 o 3 columnas, relleno 14×18, radio 12; rótulo 14 y cifra 28/800. Blanca con borde por defecto; ámbar (`aviso-fondo`/`aviso-texto`) si es deuda o pendiente; verde (`exito-fondo`/`exito-texto`) si es saldo a favor. Dentro de un modal, `bg-fondo` sin borde (`Informe`).

**Barras** (`Informe`): fila de 48 con nombre 16/600 (140 px), barra de 20 alto radio 4 (`bg-superficie-2`, relleno `bg-foco`) e importe 16/700 a la derecha. Un solo color; sin ejes ni leyenda.

### 3.5 Formulario y campos (`ProductoFicha`, `CompraNueva`, `ProductoRapido`, `Sistema`)

- **Campo:** etiqueta arriba (13/700 MAYÚSCULAS `tinta-2`, separación 6) y recuadro blanco de 52 alto en gestión (56 en modal), relleno 0×14, radio 10, `border-borde-fuerte`, texto 17. Con foco: borde 2.5 px `foco` + halo 4 px `foco-halo` (no aro). Inválido: borde 2 px `error` y debajo «✕ El DNI tiene que tener 7 u 8 números.» en 14/600 `text-error`.
- **Campo de importe** (con teclado numérico): 72 alto, radio 12, 40/800 a la derecha.
- **Buscador:** 52 alto (64 en modal), radio 12, lupa de 20 px `tinta-2` y texto 17. Indicación: «Nombre o código».
- **Grillas:** 2 o 3 columnas con separación 14. Ayuda en una línea de 14–15 `tinta-2` debajo («Con costo y margen, el precio sugerido es $4.455; se redondea hacia arriba a $4.500.»).
- **Recuadro de dato** (resultado o dato leído): `bg-fondo`, radio 12, rótulo 15–16 `tinta-2` y valor grande (`Pesable`, `Ajuste`).
- **Elegido con «Cambiar»** (cliente, proveedor): tarjeta `bg-seleccion` con borde 2 px `foco`, círculo de iniciales de 44–48 (`bg-foco` blanco 800) y botón «Cambiar» de 48 (`CobroFiado`, `CobroCuenta`).

### 3.6 Teclado numérico (`Sistema`, `Cobro`, `Pesable`, `Movimiento`)

Grilla de 3×4, separación 8, 264 px de ancho, alto igual al contenido de al lado (teclas ≥ 60). Tecla: `bg-suave`, `border-borde`, radio 10, 26/700 tabular. Orden: `7 8 9 / 4 5 6 / 1 2 3 / 00 0 ⌫`. Al lado van los atajos de monto como secundarios de 56 («$1.000», «$2.000», «Justo» en verde claro, «100 g», «250 g»).

### 3.7 PIN del Dueño (`PIN`)

Modal de 440×640, título «PIN del Dueño». Cuerpo centrado: la acción en una sola línea 20/700, con mayúscula al inicio y sin «Para…» delante («Descuento al ticket», «Cobro a mano de $1.250,50»; decisión del Dueño, 2026-12-15, reemplaza el «Para hacer un / descuento al ticket» del artboard). Cuatro puntos de 20 px separados 16: lleno `bg-tinta`, vacío con borde 2 px `apagado`. Teclado propio que ocupa el resto: 3×4, radio 12, 28/700, orden `1 2 3 / 4 5 6 / 7 8 9 / (vacío) 0 ⌫`. Pie: «Aceptar» primario de 60 a todo el ancho. Dónde se anuncia antes: el botón termina en « · PIN» («Devolver $4.500 · PIN»), el ítem de menú lleva la nota «pide PIN», o una línea «El descuento pide el PIN del Dueño.».

### 3.8 Insignias de estado

Píldora de radio 8, relleno 4×10, 14/700, **siempre con símbolo o palabra, nunca solo color**:

| Estado | Colores | Texto |
|---|---|---|
| Bien | `exito-fondo` / `exito-texto` | «✓ Conectada», «✓ Facturada», «✓ Al día», «✓ Pagada» |
| En curso | `info-fondo` / `info-texto` | «… En trámite», «A revisar» |
| Pendiente | `aviso-fondo` / `aviso-texto` | «! Reintentando», «Debe $12.500», «A pagar» |
| Mal | `error-fondo` / `error` | «✕ Rechazada» |
| Neutro | `superficie-2` / `tinta-medio` | «Manual», «Sin factura», «No es venta» |
| Factura pedida | `violeta-fondo` / `factura` | «C Factura pedida» |

Contador: píldora redonda 13/700 («2», «2 nuevos»); negro con blanco sobre un botón de la caja. Modo de teclado: píldora de 28–32 alto, 13/800 MAYÚSCULAS (ESCANEO azul claro, BÚSQUEDA ámbar lleno, MODAL negro). Círculo de estado: 40 px (64 en el panel de espera), color lleno de la familia, símbolo blanco 900.

### 3.9 Avisos (`Sistema`, `Main`, `CajaError`, `CajaSinRed`)

Fila con borde 1 px, radio 12, fondo/borde/texto de la familia (info, éxito, aviso, error): círculo de 28–32 con el símbolo, texto y, a la derecha, un botón de 44 (blanco, borde `currentColor`, 14/700) y ✕ de 44 para cerrar. Dos formas: de una línea (52 alto: «**No existe el código 7790000000001.** No se agregó nada al ticket.» + «Crear producto») y de dos líneas (relleno 14×16: título 700 + detalle 14). Va arriba del contenido, dentro de la columna; no flota ni tapa. Nota fija sin acción: recuadro `bg-fondo` radio 12, 15 px («Al retomar uno, el ticket que tenés abierto pasa a espera.»).

### 3.10 Vacío, cargando, error y sin red

- **Vacío** (`CajaVacia`): dentro del mismo contenedor (la tabla conserva su cabecera), centrado: ícono de trazo de 28 px `tinta-3` + frase de 18 px `tinta-2` que dice cómo empezar («Escaneá un producto para empezar otra venta»). Para una lista de gestión, por combinación: misma frase + el botón punteado «+ Conectar cuenta» debajo. Sin ilustraciones.
- **Esperando / cargando** (`CobroQR`, `CobroTransferencia`; el lienzo no tiene «cargando» de gestión): panel `bg-fondo` radio 14 que ocupa el lugar del contenido, centrado: círculo de 64 `info-fondo` con «…» `foco`, título 24/700 («Esperando el pago»), detalle 16 `tinta-medio`, nota 14 `tinta-2`, y dos botones de 48. La acción principal queda deshabilitada con el motivo como texto («Esperando $23.200…»). En una fila: círculo azul de 40 con «…» + «En trámite. Espera la respuesta de ARCA.». Sin ruedas que giran ni esqueletos animados.
- **Error de una operación** (`CobroRechazado`, `CobroQRVencido`): el mismo panel con círculo lleno rojo «✕» o ámbar «!», qué pasó y qué hacer («El Point rechazó la tarjeta» / «No se cobró nada. Probá con otra tarjeta u otro medio.») y dos salidas («Elegir otro medio», «Probar otra tarjeta»). En una lista: tarjeta con círculo rojo y motivo en `error-texto` («ARCA la rechazó: el DNI del cliente no es válido.»).
- **Error del sistema:** aviso rojo de dos líneas con «Reintentar» («Sin conexión con el sistema» / «No se pueden agregar productos hasta que vuelva.»).
- **Sin red** (`CajaSinRed`, `CobroSinRed`): chip rojo lleno «Sin internet» en la cabecera (44 alto, radio 8, 14/700, ícono de wifi tachado) + aviso ámbar que tranquiliza («**Se puede seguir vendiendo.** Efectivo, fiado y carga a mano andan igual; las facturas salen cuando vuelva la conexión.»). En una operación que necesita red: panel con «!» ámbar, «Sin internet», y siempre una salida manual («Reintentar», «Ya llegó: cargar a mano»).

### 3.11 Menús flotantes y teclas (`CajaMas`, `CajaCierres`, `CajaTeclas`, `Ayuda`)

Menú: sobre el velo, `bg-superficie`, radio 14–16, `shadow-modal`, relleno 8–20. Ítems de 56 alto, radio 10, 17/600; el de peligro último, en rojo claro. Menú grande: grupos con título de etiqueta y grilla de 4 columnas de botones de 64 (`bg-suave`, radio 12). `kbd`: mono 0.75em/600, borde 1 px `borde-fuerte` (2 px abajo), radio 5, blanco; ocultas por defecto y amarillas (`tecla-fondo`) al mantener Alt. Panel de teclas: `bg-tinta` blanco, radio 14, 3 columnas.

## 4. Tono de los textos

- **Menos texto (decisión del Dueño, 2026-12-15; manda sobre las reglas de abajo):** una idea por aviso. No se repite lo que la pantalla ya muestra (quién opera, la hora de un botón, el título). No se explica cómo funciona el sistema ni qué hace cada rol. Sin descripciones debajo del `h2` ni subtítulos en filas que no agregan un dato. Si se puede decir en tres palabras («Demasiados intentos.», «PIN incorrecto.», «Todavía no hay cajeros.»), no se usan diez. «Qué hacer» y «primero tranquiliza» solo cuando el cajero no lo deduce solo y hay plata en juego. Toda línea empieza con mayúscula.
- **Voseo, imperativo y corto:** «Escaneá o escribí un código», «Elegí cuáles imprimir», «Contá el efectivo del cajón», «Decidí si es una venta para facturarla».
- **Qué pasó + qué hacer**, en dos frases con punto: «El QR venció sin pago. No se cobró nada. Podés generar otro o elegir otro medio.»
- **Primero tranquiliza:** «La venta quedó guardada.», «Se puede seguir vendiendo.», «Las ventas ya están cobradas; esto es solo el comprobante.»
- **Palabras del mostrador, sin jerga:** «plata», «fiado», «Te deben en total», «Le quedan $37.500», «ARCA no respondió. Se vuelve a probar sola.» Nunca «error 500», «timeout», «sincronizar», «endpoint», «token».
- **Avisa antes lo que no se deshace o tiene efecto:** «Cerrar el turno no se puede deshacer.», «Se abre el cajón al registrarlo.», «Queda registrado con el motivo.»
- **Títulos** con mayúscula solo al inicio («Cuentas de cobro»); las MAYÚSCULAS las pone el estilo de etiqueta, no el texto. Preguntas para confirmar: «¿Cancelar el ticket?».
- **Formato:** importes `$23.200` con punto de miles (centavos con coma solo si hay), nunca abreviados; resta con «−» («− $5.000»); separador «·» («Factura C · $6.100 · venta 0084 · 13:30»); alta con «+» («+ Nuevo producto»); fechas «12/12 13:41», «hoy», «hace 3 días»; números con ceros («venta 0086»); puntos suspensivos «…».

## 5. Lo que nunca aparece

- Colores fuera de la tabla 1.1: ni la paleta de Tailwind (`slate`, `amber`, `indigo`, `red-500`…) ni hex sueltos.
- Verde en algo que no cobra (única excepción del lienzo: «Volver a la caja»). Azul como color de botón de acción. Violeta fuera de la marca de factura.
- Sombras en tarjetas, tablas o botones; sombras de color; degradados; `backdrop-blur`; transparencias decorativas.
- Animaciones de más de 120–150 ms, ruedas de carga, esqueletos con brillo, contenido que entra deslizándose.
- Fuentes web, íconos de fuente, emojis, ilustraciones, fotos, logos. Íconos rellenos o de varios colores.
- Estado indicado solo con color; importes abreviados o en gris claro; texto de contenido más claro que `tinta-3`.
- Controles de menos de 44 px (56 en caja y modales); acciones que solo aparecen al pasar el mouse; funciones que solo tienen tecla.
- Teclas (`kbd`) siempre visibles; rayas alternadas o líneas verticales en tablas; dos botones primarios juntos; pie de modal que se desplaza.
- Indicaciones dentro del campo usadas como etiqueta; páginas largas con todo junto (Configuración va por secciones).

## 6. Impresos en papel (aparte de la pantalla)

Artboards `Impresos*`, `Cartel*`, `Etq*`, `Etiqueta*`, `Fiambre*`. No usan los tokens de pantalla.
- **Térmica 80 mm** (`Impresos`, `Impresos2`): 48 columnas, letra de la impresora (en el lienzo, monoespaciada), solo negrita y doble tamaño de la Epson, reglas de guiones, acentos por PC858, un corte por comprobante. Ticket, Factura C (CAE y QR), «COMPROBANTE EN TRÁMITE», movimientos con línea de firma y cierre Z.
- **Carteles y etiquetas** (`CartelGuia`, `CartelDatos`): solo negro puro (sin grises), una sola banda negra por cartel, jerarquía fija: precio, producto, condición, vigencia; precio anterior tachado; sin logos, dibujos ni frases. Márgenes de 10 mm en A4 y 5 mm en A6; corte punteado fino. Todo sale de los datos de la oferta: nada se escribe a mano.
- La térmica «como imagen» (`Etq80*`, `Cartel80*`) depende de `GS v 0`, que hoy no se implementa (`CLAUDE.md`, Hardware): la referencia vigente es «solo texto» (`CartelTermica`, `EtiquetaGondola`).
- La pantalla desde la que se imprime (`CartelImprimir`, `Etiquetas`) sí es un modal común (§2.3).

## 7. Receta: una pantalla nueva

1. Elegí el esqueleto (§2) y el artboard más parecido; copiá sus medidas.
2. Armá el contenido solo con patrones de §3; si falta uno, combiná dos y anotalo.
3. Escribí los textos con §4 y repasá §5.

**«Backup a Google Drive» en Configuración** (base: `Configuracion`): ítem «Backup» al final de la sub-navegación; `h2` «Backup a Google Drive» + primaria «+ Conectar Google Drive» (o secundaria «Desconectar» si ya está); descripción de 15 px; una tarjeta de lista por backup con «Backup del 12/12 21:10» / «Subido a la carpeta POS Backups» e insignia «✓ Subido», «… Subiendo» o «! Pendiente» + botón chico «Reintentar». Conectar: modal de 640×460 con el código en un recuadro de dato (cifra 40/800) y panel de espera «Esperando que autorices…». Sin red: aviso ámbar «El backup se sube cuando vuelva la conexión.».

**Desplegable** (combinación, bocetos de T-DIS-06): el lienzo no dibuja `select`. Se arma con el campo de §3.5 (52 en gestión, 56 en modal) y, a la derecha, un chevron de trazo de 20 px `tinta-2` (`m6 9 6 6 6-6`). Si cambia qué campos se ven (tipo de producto, % o $), va el segmentado de §3.2.

**Subpágina de gestión** (bocetos de T-DIS-06): lo que hoy es una pestaña pasa a página con miga («Productos › Categorías y rubros»), se entra con un secundario de la cabecera de la lista y vuelve con «Volver a la lista». Un formulario corto (cliente, proveedor) va en modal de 760×520; una ficha larga (producto), en página con «Guardar» en la cabecera.

**Informe de aperturas de cajón** (base: `Informe` + `Ventas`): modal de 960×660; chips «Hoy · Ayer · Esta semana»; tres tarjetas de resumen en `bg-fondo` («Aperturas», «Con venta», «Sin venta» en ámbar si hay); tabla de modal con Hora, Motivo, Usuario e insignia («Venta 0086» neutra, «! Sin venta» ámbar); pie con secundario «Imprimir».

## 8. Diferencias dentro del lienzo (las decide el Dueño)

1. **PNG viejos:** `render/*.png` es anterior al HTML. En `Configuracion` el PNG dice «2 nuevos», «! Revisar conexión» y un subtítulo; el HTML dice «2», «Manual» y no tiene subtítulo. `PIN.png` muestra `{{t}}` en vez del teclado. Hay que volver a renderizar.
2. **Sombra de modal:** `Sistema` la define `0 8px 24px /.10`; todos los modales usan `0 12px 32px /.25` (la de `@theme`).
3. **Botón primario:** `Sistema` 56/17 radio 10; modales 60/20 radio 12 (`Cliente`, 18 px); gestión 48/15. `Sistema` dice «S · 44 gestión», pero la cabecera de gestión usa 48 y solo los botones de fila usan 44.
4. **Peligro:** tres formas (rojo claro, rojo lleno, contorno rojo) sin regla escrita; la de §3.1 es una lectura.
5. **Insignias:** `Sistema` 32 de alto y texto `#0E6B4F` / `#A4231C`; gestión, relleno 4×10 (≈ 25 de alto) y `#0A5640` / `#A4231C`; los avisos usan `#7E1A15` para el rojo.
6. **Teclado numérico:** 24 px en `Sistema`, 26 en modales, 28 y radio 12 en el PIN; el PIN ordena 1-2-3 arriba y el resto 7-8-9.
7. **Campo con foco:** `Sistema` 64 alto / 32 px / radio 10; modales 72 / 40 / radio 12.
8. **Fila elegida:** con barra azul en modales (`Ventas`) y en el ticket; solo fondo en la tabla de gestión.
9. **Tarjeta de resumen:** 28 px en gestión e `Informe`, 26 en `CobroFiado`, 30 en `CierreZ`.
10. **Contador de «Cobros recibidos»:** «2» en la navegación de gestión, «2 nuevos» en la caja.
11. **Verde:** `Sistema` dice «verde solo para cobrar» y «Volver a la caja» es verde.
12. **Sin artboard:** gestión en 1920×1080, modales en 1920×1080, y los estados vacío, cargando y error de las pantallas de gestión (§2.1 y §3.10 los arman por combinación).
13. **Tokens que no coinciden con el lienzo:** `velo` (azulado y al 50 %; el lienzo, tinta al 35 %), `text-importe-xl` (700 / 800), `text-codigo` (600 / 400), `text-etiqueta` (600 / 700), `shadow-menu` (valor que el lienzo no usa).

## 9. Configuración, Cobros recibidos y Facturación pendiente sin artboard (bocetos de T-DIS-06, grupo 2)

Referencia: `../pos-rediseno/t-dis-06/bocetos/` (`Config*`, `Modal*`, `CobrosRecibidos*`, `Pendiente*`, `MenuGestion`; decisiones en `LEEME-2.md`).
- **Menú de Configuración** (reemplaza «una sección nueva se agrega al final» de §2.1): Comercio, Impresora, Impresión, Caja y teclas, Genéricos, Balanza, PIN del Dueño, Cuentas de cobro, Cobros recibidos, Facturación, Tope anual, Opciones. Una sección nueva va al lado de su pariente; si no tiene, antes de Opciones. El `h2` es el nombre del menú.
- **Sección:** fila `h2` + «Guardar · PIN» (primaria 48) arriba a la derecha; descripción 15 `tinta-2`; el formulario en una tarjeta blanca (relleno 20, separación 14). Una lista con botón por fila (Genéricos, CUITs) no lleva primaria arriba: el alta va en una tarjeta debajo («Nuevo genérico», etiqueta de grupo + campos de 48 + «Agregar») y la descripción avisa «Los cambios piden el PIN del Dueño.».
- **Opción de 2 o 3 valores fijos:** chips de §3.2 (mín. 72 de ancho), no desplegable.
- **Valor de solo lectura con etapa:** fila de tabla (48) con nombre, valor 600 y marca «desde PC-x» (12/700, borde punteado `borde-fuerte`, `bg-superficie-2`); los lógicos dicen «Sí/No».
- **Tecla editable:** fila de 56 con el nombre y la tecla como `kbd` de 44 (mono 15/600); esperando: foco de campo + «Apretá una tecla…».
- **Modal con dos formularios independientes** (datos fiscales, Mercado Pago): sin pie; cada formulario es una tarjeta `bg-suave` con título 18/700 y su botón 48 arriba a la derecha.
- **Modal de motivo:** descripción 16 `tinta-medio`, área de texto de 120 con foco, ayuda 14 debajo y nota «Queda registrado con el motivo.»; principal «Seguir · PIN» (roja llena si descarta).
- **Comparación lado a lado** (conflicto con ARCA): tabla de modal; la fila distinta en 700 + insignia «≠ Distinto» (`error`).
- **Lista de gestión con grupos** (Facturación pendiente): título de etiqueta (§1.2) + aclaración 14 en la misma línea, separación 10 entre tarjetas. Vacío: el contenedor blanco ocupa el resto con ícono de trazo 28 + texto 18 + ayuda 15.
