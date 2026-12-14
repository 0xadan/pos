# T-DIS-06 — Relevamiento lado a lado: pantallas de gestión (lienzo vs app)

## Cómo se hizo

- Base: `main` en 8757fb4. Inventario en `../pos-rediseno/t-dis-06/inventario.md` (44 pantallas o estados; 12 con artboard).
- Se miraron las 14 imágenes `../pos-rediseno/t-dis-06/lado-a-lado/lado-*.png` (lienzo a la izquierda, app a la derecha, 1366×768) y se contrastaron con el HTML del lienzo (`../pos-rediseno/lienzo/project/<Artboard>.dc.html`, de ahí salen los px), con `docs/diseno/GUIA-MOSTRADOR.md` y con el código de `frontend/src/views/` y `frontend/src/components/{productos,compras,configuracion,pendientes,marco}/`.
- Cada diferencia lleva una marca:
  - **[VISUAL]**: solo cambia cómo se ve o dónde está. No cambia el comportamiento.
  - **[FUNCIÓN]**: el diseño pide algo que hoy no existe. Se dice si necesita API.
  - **[REGLA]**: el diseño choca con el documento maestro, `CLAUDE.md` o un ADR. Se dice con cuál y qué se hace en su lugar.
- **[CONSERVAR]** marca lo que la app tiene y el lienzo no dibuja: no se pierde, se dice dónde queda.
- No se verificó nada corriendo la app: lo que sigue sale de las capturas y de leer el código.

## (a) Marco de gestión común

Las seis pantallas del lienzo comparten el mismo esqueleto (guía §2.1). Hoy la app no lo tiene: es lo primero que hay que construir, una sola vez.

### a.1 Lienzo vs app

| Pieza | Lienzo (px exactos) | App hoy |
| :--- | :--- | :--- |
| Fondo | `#F4F3EF` (`bg-fondo`), toda la pantalla, sin desplazamiento de página | `bg-slate-100`; la página entera se desplaza |
| Barra lateral | 248 px, `bg-superficie`, borde derecho `borde`, relleno 12, separación 4. «← Volver a la caja»: 56 alto, radio 12, `bg-cobrar`, 17/700, margen inferior 12. Ítems: 48 alto, radio 10, relleno 0×14, 16/600; activo `bg-tinta` blanco 700. Contador: píldora 13/700, relleno 2×8 (azul `info` en Cobros recibidos, ámbar `aviso` en Facturación pendiente). Al pie «Sesión: Dueño», 14 px `tinta-2`, relleno 10×14 | No existe. Cabecera blanca de ~54 px con «Caja PC» y un botón chico «Volver a (la) caja» (el texto cambia según la pantalla) |
| Contenido | `main` con relleno 20×24, separación 16, ancho útil 1.070 px. Solo se desplaza la tabla o la lista | Columna centrada `max-w-6xl` (~1.050 px) con márgenes a los lados |
| Cabecera de pantalla | Fila de 48 mínimo: `h1` 26/800 (tracking −0.01em) + línea de 15 px `tinta-2` (contador o miga «Productos › Ficha») + botones a la derecha | `h1` ~30 px bold slate; debajo una fila de pestañas (`role=tab`) |
| Subpantallas | Página propia con miga bajo el título | Pestañas y formularios que reemplazan la lista |
| Botones de cabecera | 48 alto, relleno 0×18, radio 10, 15 px. Secundario: blanco + `border-borde`, 600. Primario: `bg-tinta` blanco, 700. Cobrar: `bg-cobrar`, 18/800 | Primario `bg-slate-900`, ~40–44 alto, radio 8; secundario blanco con borde slate |
| Botón de fila | 44 alto, relleno 0×14, radio 8, 14/600, blanco + `border-borde` | ~30–36 px de alto (**por debajo de los 44 px** que pide la aceptación), varios por fila, «Dar de baja» en rojo |
| Buscador | 52 alto, radio 12, `border-borde-fuerte`, lupa de 20 px, texto 17. Con foco: borde 2.5 px `foco` + halo 4 px | `input` de ~40 px, radio 8, borde slate, sin lupa |
| Filtros | Píldoras de 48 (radio 999, 15/600); elegida con borde 2 px `foco`, fondo `seleccion`, texto `info-texto` | `select`, casillas («Mostrar dados de baja») y campos de fecha nativos |
| Tarjetas de resumen | 2 o 3 columnas, separación 12; relleno 14×18, radio 12; rótulo 14, cifra 28/800. Blanca con borde; ámbar si es deuda; verde si es saldo a favor | No existen |
| Tabla | Contenedor radio 12, `border-borde`, sin sombra. Cabecera fija `bg-suave`, relleno 12×18, 13/700 MAYÚSCULAS `tinta-2`, tracking 0.04em. Filas de 56 mínimo, relleno 0×18, separación 16, 16 px, línea `superficie-2`; texto largo con «…» | `<table>` con sombra, cabecera 14 px sin mayúsculas, filas de 44–52, líneas `slate-700` (oscuras) en Clientes y Cobros |
| Campo de formulario | Etiqueta 13/700 MAYÚSCULAS `tinta-2` (separación 6) + recuadro de 52, relleno 0×14, radio 10, `border-borde-fuerte`, texto 17 | Etiqueta 14 px normal; campo ~40 px, radio 8, borde slate |
| Insignia | Relleno 4×10, radio 8, 14/700; verde «✓ Al día / Pagada / Conectada / Facturado», ámbar «Debe $… / A pagar», azul «A revisar», neutra «Manual / No es venta» | Píldoras `rounded-full` de 12 px con colores de Tailwind (amber, emerald, slate), o texto de color sin fondo |
| Tarjeta de lista | Relleno 16×18, radio 12, borde, separación 10; título 18/700 + segunda línea 14–15; círculo de estado de 40 px opcional | Tarjetas con sombra y borde izquierdo rojo |
| Tipografía | `system-ui` (`--font-caja`), base 16 | La misma familia, pero con tamaños y pesos de Tailwind |
| Colores | Solo los tokens de la guía §1.1 | Paleta `slate`, `amber`, `emerald`, `red` de Tailwind: la guía §5 la prohíbe |

### a.2 Qué se reutiliza de `components/marco/` y `app.css`

| Pieza | ¿Sirve como está? | Uso en gestión |
| :--- | :--- | :--- |
| `MarcoModal.svelte` | Sí | Todos los modales de gestión: PIN, Etiquetas (820×560), alta y edición de cliente, cuenta de cobro, proveedor, Datos fiscales, Rubros del CUIT, Conexión Mercado Pago, Reenviar a ARCA, motivo, conflicto ARCA, número repetido. Cabecera 72, pie 88 |
| `VentanaPin.svelte` + `TecladoNumerico.svelte` + `stores/ventanaPin.svelte.ts` | Sí, con un adaptador | Reemplaza a `configuracion/ModalPIN.svelte` (ver sección PIN). `ModalPIN` recibe `accion` y `alTerminar`; `VentanaPin` recibe un `PedidoPin`. El adaptador va en la tanda 0 porque lo usan tres pantallas |
| `Pildoras.svelte` | Sí | Filtros: Todos / Pesables, Todos / Con deuda, estados de Cobros recibidos. Ya mide 48, radio 999, 15/600. Hoy no toma el foco (`tabindex=-1`): en gestión conviene que sí se pueda llegar con Tab |
| `PildorasPeriodo.svelte` | No directo | Trae Hoy / Ayer / Esta semana. Compras pide Este mes / Mes pasado / Todo: se arma con `Pildoras` y `lib/periodo.ts`, más «Otro rango» para no perder Desde / Hasta |
| `Segmentado.svelte` | Sí | «Por unidad / Por pack» de la línea de compra; tipo de producto |
| `CampoGrande.svelte` | Solo en modales | Importe del cobro de cuenta corriente (72 de alto). Los campos de gestión miden 52: hace falta una pieza nueva |
| Clases de `app.css` (`boton-primario`, `boton-secundario`, `boton-peligro`, `boton-peligro-claro`, `etiqueta-campo`, `nota-modal`, `campo-chico`, `recuadro-resultado`, `aro-foco`, `sin-flechas`) | Sí, dentro de modales | Miden 56–60 (medidas de modal). Para la página faltan las de 48 y 44 |
| Escala `.caja` (`--caja-base` 16 → 20 px desde 1600 px) | Sí | El marco de gestión va dentro de la misma clase y se mide en `em`, así escala ×1,25 en 1920 igual que la caja (pregunta 5) |

### a.3 Qué falta crear (tanda 0)

- **Tokens** en `@theme` (hoy faltan o tienen otro nombre): `titulo-pantalla` (26/800), `cifra` (28/800), `nota` (15), radio `chico` (8). Corregir `text-etiqueta` a 700. `tinta-suave` (`#3A3D40`) y `punto-vacio` (`#8C8B87`) ya están, con otro nombre que el que propone la guía.
- **Clases de página** en `app.css`: `boton-gestion` (48, primario y secundario), `boton-fila` (44), `campo-gestion` (52) con su etiqueta, `insignia` (verde, ámbar, azul, neutra, roja).
- **Componentes nuevos** en `components/gestion/`: `MarcoGestion` (barra lateral + `main`), `CabeceraGestion` (título, miga, botones), `Buscador`, `TarjetaResumen`, `TablaGestion` (grilla con cabecera fija), `TarjetaLista`, `SubNavegacion` (Configuración), `Insignia`, `EstadoVacio`.
- **`configuracion/comun.ts`** (`CLASE_BOTON`, `CLASE_BOTON_SUAVE`, `CLASE_CAMPO`, `CLASE_TITULO`): lo usan todas las secciones de Configuración y `ModalPIN`. Cambiar esas cuatro constantes a los tokens en la tanda 0 arregla buena parte de Configuración de una vez.
- **Estados sin artboard** (guía §3.10): vacío, cargando y error de cada pantalla se arman por combinación; los boceta el rol `disenador`.

## (b) Pantallas con artboard

En todas vale la sección (a): barra lateral, cabecera, tokens, tabla, botones y campos. Abajo va solo lo propio de cada una.

### b.1 Productos — `lado-Productos.png`, artboard `Productos`

Componentes: `views/Productos.svelte`, `ListaProductos.svelte`, `ExportarPLU.svelte`.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 1.1 | Bajo el título, «4.012 productos» (15 px) | No hay contador | [FUNCIÓN] | Sin API si `GET /api/productos` devuelve todo (se cuenta en pantalla). A verificar en el plan si la lista tiene tope; si lo tiene, hace falta un total en la respuesta |
| 1.2 | Cabecera: «Aumento por porcentaje», «Etiquetas · 3», «+ Nuevo producto» | Cuatro pestañas (Productos, Categorías y rubros, Aumento, Etiquetas), «Exportar a la balanza» suelto arriba y «Nuevo producto» sobre la tabla | [VISUAL] | Las pestañas pasan a botones de cabecera y subpantallas (ver c.3) |
| 1.3 | «Etiquetas · 3» con la cantidad pendiente | Pestaña sin número | [FUNCIÓN] | Sin API nueva: `GET /api/etiquetas` ya da la cola |
| 1.4 | Buscador «Nombre o código» + píldoras Todos / Pesables / Sin rubro | Buscador + `select` de categoría, rubro y proveedor, campo Marca y casilla «Mostrar dados de baja» | [VISUAL] + [CONSERVAR] | Píldoras a la vista; los filtros de categoría, rubro, marca y proveedor pasan a un botón «Filtros» que los despliega. No se pierde ninguno |
| 1.5 | Píldora «Pesables» | No hay filtro por tipo | [FUNCIÓN] | `FiltroProductos` no tiene tipo. API: parámetro `tipo` en `GET /api/productos` (o filtrar en pantalla si la lista llega entera) |
| 1.6 | Píldora «Sin rubro» | — | [REGLA] | No puede existir: el rubro es de la categoría y `categoria.rubro_id` es `NOT NULL` (migración 0002). En su lugar, la tercera píldora es «Dados de baja» (reemplaza la casilla de hoy) |
| 1.7 | Columnas: Código, Producto, Rubro, Precio, Precio cambiado (150 / 1fr / 130 / 130 / 140) | Nombre, Marca, Categoría, Costo, Precio, botón «Editar» | [FUNCIÓN] | **Código**: `Producto` no trae códigos. API: campo `codigo_principal` en la lista (PLU para pesables). **Rubro**: sale de la categoría, sin API. **Precio cambiado**: `precioActualizadoEn` ya viene; se muestra «hoy / ayer / hace 3 días» |
| 1.8 | No hay Marca, Categoría ni Costo en la tabla | Están | [CONSERVAR] | La marca va en gris al lado del nombre; categoría y costo quedan en la ficha. A confirmar en el boceto si el Dueño quiere el costo a la vista |
| 1.9 | Pesable: «$12.000 / kg» | Precio por kilo en la misma columna | [VISUAL] | Mismo dato, formato del lienzo |
| 1.10 | La fila entera abre la ficha, sin botón | Botón «Editar» de ~30 px | [VISUAL] | Fila clicable de 56 px (es un botón: cumple ADR 0028) |
| 1.11 | «Precio libre» no aparece en el lienzo | Los genéricos muestran «Precio libre» en negrita | [CONSERVAR] | Se muestra en la columna Precio, en `tinta-2` |

### b.2 Ficha de producto — `lado-ProductoFicha.png`, artboard `ProductoFicha`

Componentes: `FormProducto.svelte`, `CodigosProducto.svelte`, `HistorialPrecio.svelte`. Sirve también para el alta (ficha vacía) y para el pesable.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 2.1 | Página propia: `h1` con el nombre del producto y miga «Productos › Ficha» | Título «Productos», pestañas y una tarjeta «Editar producto» con «Volver a la lista» | [VISUAL] | Subpantalla con miga; la miga «Productos» vuelve a la lista. Alta: `h1` «Nuevo producto» |
| 2.2 | «Guardar» (primario) e «Imprimir etiqueta» en la cabecera | «Guardar», «Agregar etiqueta a la cola» y «Dar de baja» al pie del formulario | [VISUAL] | Botones a la cabecera |
| 2.3 | «Imprimir etiqueta» | «Agregar etiqueta a la cola» (no imprime) | [FUNCIÓN] | Sin API nueva: `POST /api/etiquetas` y después `POST /api/etiquetas/imprimir`. Si la impresora falla queda en la cola, como hoy (ADR 0021). Si el alcance es «sin cambiar el comportamiento», queda el texto de hoy |
| 2.4 | Dos columnas: formulario (flexible) e «Historial de precios» a la derecha (280 px) | Historial y códigos debajo del formulario, hay que desplazar | [VISUAL] | Como el lienzo |
| 2.5 | Historial: fecha («Hoy», «20/11») y precio en negrita | Tabla con más columnas (campo, anterior, nuevo, origen) | [VISUAL] + [CONSERVAR] | Lista corta como el lienzo; los cambios de costo y el origen quedan en una segunda línea gris |
| 2.6 | Códigos como chips de 44 con ✕ y «+ Agregar código» punteado | Tarjeta aparte con tabla (código, unidades por pack, precio del pack) | [VISUAL] + [CONSERVAR] | Chips; el pack se lee en el chip («7790… · pack ×6 · $8.400»). «+ Agregar código» despliega los tres campos de hoy. El lector llena el campo de código (RN-15) |
| 2.7 | Campo «Rubro» editable al lado de «Categoría» | Solo Categoría (el rubro es de la categoría) | [REGLA] | Modelo 7.2: el producto no tiene rubro propio. Se muestra el rubro de la categoría elegida como dato fijo (recuadro gris), no como campo |
| 2.8 | Costo · Margen · Precio de venta en una fila; precio en 22 px | Costo y Precio; «Margen estimado (%)» más abajo y botón «Calcular con el margen de la categoría» | [VISUAL] | Los tres en fila. El botón de calcular queda como botón chico junto al margen |
| 2.9 | Nota: «Con costo y margen, el precio sugerido es $4.455; se redondea hacia arriba a $4.500.» | La sugerencia aparece al tocar el botón | [VISUAL] | Mismo texto (`textoSugerencia`), mismo cálculo del backend (RF-40, redondeo hacia arriba) |
| 2.10 | Casilla «Se vende por peso» | `select` Tipo con tres valores: Por unidad, Pesable, Precio libre | [REGLA] | Hay tres tipos (`TipoProducto`), no dos. Se usa `Segmentado` con los tres. Con Pesable aparecen PLU y precio por kilo, como hoy |
| 2.11 | No están Marca, Proveedor, Referencia, PLU, «Dar de baja» | Están | [CONSERVAR] | Marca, Proveedor y Referencia en una fila más del formulario. «Dar de baja» como `boton-peligro-claro` al pie de la tarjeta |
| 2.12 | Importes con formato («$3.300», «35 %») | Números sueltos («3300») con «($)» en la etiqueta | [VISUAL] | Prefijo «$» y sufijo «%» fijos dentro del recuadro; el valor se sigue escribiendo igual |

### b.3 Clientes — `lado-Clientes.png`, artboard `Clientes`

Componente: `views/Clientes.svelte` (836 líneas: conviene partirlo en `components/clientes/`).

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 3.1 | Título «Clientes» | «Clientes y cuenta corriente» | [VISUAL] | Como el lienzo |
| 3.2 | Tres tarjetas: «Te deben en total $15.700» (ámbar), «Clientes con deuda 2», «Clientes 48» | No existen | [FUNCIÓN] | Sin API: se suma en pantalla sobre `GET /api/clientes` (saldo y cantidad). Solo clientes activos |
| 3.3 | Píldoras Todos / Con deuda | Pestaña «Lista de deudores» y casilla «Mostrar dados de baja» | [VISUAL] + [CONSERVAR] | «Con deuda» usa `GET /api/clientes/deudores` y conserva sus datos (días de deuda, último movimiento) en una columna más. Tercera píldora «Dados de baja» |
| 3.4 | Buscador «Nombre o teléfono» | «Buscar por nombre, DNI o teléfono» | [CONSERVAR] | Sigue buscando por DNI; el texto lo dice |
| 3.5 | Columnas: Cliente, Teléfono, Límite de fiado, Saldo, acción (1fr / 150 / 150 / 170 / 150) | Cliente, Teléfono, Límite, Saldo, Acciones | [VISUAL] | Nombre sin negrita, como el lienzo |
| 3.6 | Saldo como insignia: «Debe $12.500» (ámbar) o «✓ Al día» (verde) | Importe suelto; con deuda, en naranja | [VISUAL] | Insignias |
| 3.7 | «Sin fiado» cuando no tiene límite | «Sin tope» | [REGLA] | No es lo mismo: hoy `limiteCentavos` 0 es «sin tope», no «no se le fía». Queda «Sin tope» |
| 3.8 | Botón «Enviar saldo» solo en los que deben | El WhatsApp está en la cuenta del cliente | [FUNCIÓN] | Sin API: `lib/whatsapp.ts` ya arma el mensaje. Sin teléfono, el botón no aparece |
| 3.9 | No hay «Ver movimientos», «Editar» ni «Dar de baja» por fila | Tres botones de ~30 px por fila | [VISUAL] + [CONSERVAR] | La fila abre la cuenta del cliente; «Editar» está en la ficha (b.4) y «Dar de baja» dentro de la edición |
| 3.10 | Alta: «+ Nuevo cliente» en la cabecera | «Nuevo cliente» a la derecha del buscador; formulario en línea | [VISUAL] | Alta y edición en un `MarcoModal` (base: artboard `Cliente`); boceto del `disenador` |

### b.4 Cuenta del cliente — `lado-ClienteFicha.png`, artboard `ClienteFicha`

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 4.1 | `h1` con el nombre y miga «Clientes › Movimientos de la cuenta» | Pestaña «Movimientos» con una tarjeta | [VISUAL] | Subpantalla con miga |
| 4.2 | Tres tarjetas: «Debe $12.500» (ámbar), «Límite de fiado $50.000», «Le quedan $37.500» (verde) | «Saldo actual $13.100» a la derecha del nombre | [FUNCIÓN] | Sin API: «Le quedan» = límite − saldo. Sin tope: «Sin tope» y la tercera tarjeta no va. Al día: la primera en blanco con «Al día» |
| 4.3 | Botón verde «Cobrar $12.500» en la cabecera | Formulario en línea «Cobrar cuenta corriente (efectivo)»: monto, efectivo recibido, nota, vuelto, «Registrar cobro» | [VISUAL] | El botón abre un `MarcoModal` con el mismo formulario (`CampoGrande` + `TecladoNumerico`), solo efectivo como hoy y con el mismo `POST /api/clientes/{id}/pagos`. Los otros medios siguen en la caja con `Alt+W`. Es el único botón verde de la pantalla |
| 4.4 | «Enviar saldo por WhatsApp» (secundario) | «Enviar recordatorio WhatsApp» en verde | [VISUAL] | Secundario blanco: el verde es solo de Cobrar |
| 4.5 | «Editar» en la cabecera | «Editar» está en la lista | [VISUAL] | Abre el modal de edición |
| 4.6 | Columnas: Fecha, Movimiento, Compra, Pago, Saldo (130 / 1fr / 120 / 120 / 120) | Fecha y hora, Tipo, Detalle, Importe (los pagos en verde con signo menos) | [FUNCIÓN] | Sin API: Compra y Pago salen del tipo de movimiento; el saldo corrido se calcula en pantalla si la lista trae todos los movimientos (a verificar; si viene cortada hace falta el saldo en la respuesta) |
| 4.7 | «Compra · ticket 0081», «Pago en efectivo» | «Cargo fiado · Venta #2», «Pago», «Saldo inicial» | [FUNCIÓN] | El movimiento trae `ventaId`, no el número de ticket. API: `venta_numero_ticket` en `GET /api/clientes/{id}/movimientos`. Sin eso queda «venta 2». «Saldo inicial», ajustes y la nota se conservan |
| 4.8 | Fecha corta «12/12 13:41» | «14/12/2026, 17:06» | [VISUAL] | Formato corto, hora de Buenos Aires |
| 4.9 | No hay teléfono a la vista | Teléfono bajo el nombre | [CONSERVAR] | Va en la línea de la miga |

### b.5 Compras — `lado-Compras.png`, artboard `Compras`

Componentes: `views/Compras.svelte`, `ListaCompras.svelte`, `DetalleCompra.svelte`.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 5.1 | Cabecera: «Proveedores» y «+ Cargar compra» | Pestañas Compras / Nueva compra / Proveedores | [VISUAL] | Botones de cabecera y subpantallas |
| 5.2 | Tarjeta «Comprado este mes $221.000» | No existe | [FUNCIÓN] | Sin API: suma de `GET /api/compras?desde&hasta` del mes |
| 5.3 | Tarjeta «A pagar $28.300» y columna Estado («✓ Pagada» / «A pagar») | No existe | [REGLA] | No hay dónde guardarlo: `compra` (migración 0011) no tiene estado de pago y RF-65 no habla de cuentas a pagar. El pago a proveedor (`Y`) es un movimiento de caja que no se vincula a una compra. Es un requisito nuevo: va a `docs/ideas.md` o a una propuesta. En su lugar: sin columna Estado y segunda tarjeta «Compras del mes: 4» (pregunta 3) |
| 5.4 | Buscador «Proveedor o número de factura» | `select` «Filtrar por proveedor» | [FUNCIÓN] | Sin API: se filtra en pantalla sobre el período cargado (nombre del proveedor y número) |
| 5.5 | Píldoras Este mes / Mes pasado / Todo | Campos Desde / Hasta | [VISUAL] + [CONSERVAR] | Píldoras con `Pildoras` y «Otro rango» que despliega Desde / Hasta |
| 5.6 | Columnas: Fecha, Proveedor, Factura, Total (90 / 1fr / 190 / 130) | Fecha, Proveedor, Número, Total (a la izquierda), botón «Ver» | [VISUAL] | Total a la derecha; fecha «12/12»; la fila abre el detalle |
| 5.7 | Totales sin centavos («$28.300») | «$28.299,96» | [REGLA] | El lienzo usa datos de ejemplo. No se redondea: se muestran los centavos cuando los hay (`shared/dinero`) |
| 5.8 | Detalle de una compra: sin artboard | `DetalleCompra.svelte` | — | Boceto del `disenador` (subpantalla «Compras › Compra del 12/12») |
| 5.9 | Proveedores: sin artboard | Pestaña con lista y edición | — | Boceto: subpantalla «Compras › Proveedores», tabla + modal |

### b.6 Cargar compra — `lado-CompraNueva.png`, artboard `CompraNueva`

Componente: `FormCompra.svelte` (465 líneas).

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 6.1 | `h1` «Cargar compra», miga «Compras › Nueva» | Pestaña «Nueva compra» | [VISUAL] | Subpantalla |
| 6.2 | «Guardar compra · $45.000» en la cabecera | «Guardar compra» al pie, con «Total: $45.000» a la izquierda | [VISUAL] | El botón dice el total (guía §3.1) |
| 6.3 | Proveedor · Factura · Fecha (1.4fr / 1fr / 1fr) | Proveedor · Fecha · «Número de comprobante (opcional)» | [VISUAL] | Orden del lienzo; la etiqueta sigue diciendo que es opcional |
| 6.4 | Buscador ancho con lupa: «Escaneá o buscá el producto para sumarlo» | Campo «Código o nombre»: «Escaneá o escribí y Enter» | [VISUAL] | Mismo campo, mismo comportamiento del lector (RN-15: en compras la lectura llena el campo de código) |
| 6.5 | Tabla: Producto, Cantidad, Costo unitario, Subtotal, números a la derecha | Producto, Cantidad, Costo unitario, Importe (a la izquierda), botón «Quitar» | [VISUAL] + [CONSERVAR] | Como el lienzo. «Quitar» queda como ✕ de 44 al final de la fila (el lienzo no muestra cómo se saca una línea) |
| 6.6 | No se ve cómo se cargan cantidad y costo | Formulario de línea: Por unidad / Por pack, cantidad, costo, unidades por pack | [CONSERVAR] | Se conserva, entre el buscador y la tabla, con `Segmentado` y campos de 52. Boceto del `disenador` |
| 6.7 | Barra de abajo: casilla «Actualizar el costo de los productos» (tildada) + «Total $45.000» (30/800) | Solo el total | [REGLA] | RF-65: la compra **actualiza costo e historial** siempre (`RegistrarCompra` lo hace en la misma transacción). Destildar sería un comportamiento nuevo y una API nueva (`actualizar_costos`). En su lugar: el texto fijo «Al guardar se actualiza el costo de los productos» y el total (pregunta 3) |
| 6.8 | Sin artboard: código inexistente → «Crear producto», modal «Nuevo producto», modal «Número repetido» | Existen | [CONSERVAR] | Boceto: aviso bajo el buscador (guía §3.9) y dos `MarcoModal` (base: `ProductoRapido` y una confirmación de 640×460) |

### b.7 Configuración · Cuentas de cobro — `lado-Configuracion.png`, artboard `Configuracion`

Componentes: `views/Configuracion.svelte`, `CuentasCobro.svelte` (y las otras 11 secciones, sin artboard).

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 7.1 | Menú de secciones a la izquierda (200 px; ítems de 44, radio 8, 15/600; activo `bg-superficie-2`) y una sección por vez | Página larga con 12 tarjetas una debajo de otra | [VISUAL] | Ver (c.4). Es el cambio más grande de la pantalla |
| 7.2 | `h2` de sección 20 px + primario «+ Conectar cuenta» | Alta en línea al pie de la lista (Nombre, CUIT, Alias, CVU, medios, «Agregar») | [VISUAL] | El alta pasa a un `MarcoModal` con los mismos campos |
| 7.3 | Descripción de 15 px bajo el título | No hay | [VISUAL] | Texto del lienzo |
| 7.4 | Una tarjeta por cuenta: nombre 18/700 + «QR de la caja · Point · ve cobros sin venta» | Fila con nombre, CUIT en monoespaciada y tres botones chicos | [VISUAL] | La segunda línea se arma con los datos de hoy (medios, caja, terminal, `ver_cobros`) y suma el CUIT |
| 7.5 | Insignia «✓ Conectada» / «Manual» | Texto «Mercado Pago conectado» solo si hay token | [VISUAL] | Sale de `estadoMP()`: con token «✓ Conectada», sin token «Manual» |
| 7.6 | Botón «Probar» por cuenta | La verificación está dentro del modal de Mercado Pago | [FUNCIÓN] | Sin API nueva: `POST /api/cuentas-cobro/{id}/mp/verificar`. Si falla, insignia ámbar «! Revisar conexión». En una cuenta Manual no hay nada que probar: el botón no va (el lienzo lo dibuja igual) |
| 7.7 | Botón «Editar» | «Conectar Mercado Pago», «Editar», «Dar de baja» | [VISUAL] + [CONSERVAR] | «Editar» abre un modal con los datos, la conexión de Mercado Pago (`ConexionMP`), cobros recibidos (ver y sonido), facturación automática (rubro, activar, pausar, reanudar) y «Dar de baja». Todo sigue pidiendo PIN |
| 7.8 | No se ven las cuentas dadas de baja | Se listan con «Reactivar» | [CONSERVAR] | Al final, tarjetas en gris con insignia «Dada de baja» y «Reactivar» |

### b.8 Cobros recibidos — `lado-CobrosRecibidos.png`, artboard `CobrosRecibidos`

Componente: `views/CobrosRecibidos.svelte`.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 8.1 | Descripción: «Plata que entró a las cuentas sin pasar por la caja. Decidí si es una venta para facturarla.» | No hay | [VISUAL] | Texto del lienzo |
| 8.2 | Píldoras «A revisar · 2», Facturados, No es venta, Todos | `select` Cuenta y `select` Estado en una tarjeta | [VISUAL] + [CONSERVAR] | Píldoras sobre el mismo filtro de estado (`ARevisar`, `AFacturar`, `NoEsVenta`, todos). «Recibido» se ve solo en «Todos». El filtro por cuenta queda como `select` chico a la derecha, si hay más de una cuenta |
| 8.3 | «Pausar la facturación» en la cabecera | Se pausa por cuenta en Configuración, con PIN | [FUNCIÓN] | Sin API nueva: `PUT /api/cuentas-cobro/{id}/facturacion` por cada cuenta activa, con un solo PIN. El botón dice «Pausar la facturación · PIN» y cambia a «Reanudar». ADR 0047: pausar no factura nada. Si el alcance es «sin cambiar el comportamiento», el botón no va |
| 8.4 | No hay «Actualizar» | Botón primario «Actualizar» | [CONSERVAR] | Secundario en la cabecera |
| 8.5 | Columnas: Hora, Cuenta, Detalle, Monto, Estado, acciones (64 / 170 / 1fr / 100 / 130 / 250) | Fecha y hora, Cuenta, Tipo, Operación, Monto, Estado, Facturación | [VISUAL] | Tipo y número de operación se juntan en «Detalle» (la operación en una segunda línea de 14 px). Los de otro día muestran «12/12 13:52» |
| 8.6 | Detalle «Transferencia de L. Fernández» | «Transferencia CVU» + número de operación | [REGLA] | RNF-03, RNF-04 y CP-51 (ADR 0033): nunca se lee ni se guarda el nombre de quien paga. Queda «Transferencia», «Envío de Mercado Pago» u «Otro ingreso» |
| 8.7 | Insignias «A revisar» (azul), «✓ Facturado» (verde), «No es venta» (neutra) | «A revisar» ámbar, «A facturar» verde, «No es venta» gris | [VISUAL] | Colores del lienzo. «✓ Facturado» solo cuando el comprobante tiene CAE; sin CAE, «A facturar» en azul. No se agregan estados a la máquina (7.4) |
| 8.8 | Botones «Facturar» y «No es venta» de 44 en la fila | «No es venta» siempre; «Facturar» solo si la cuenta tiene rubro y el monto no llega al tope; avisos de texto arriba del botón | [VISUAL] + [CONSERVAR] | Mismas reglas (`accionesCobro`). Cuando no se puede facturar, el motivo va bajo el Detalle en 14 px ámbar |
| 8.9 | No hay «Nota de crédito» ni «Volver a revisar» | Están (la nota de crédito pide PIN) | [CONSERVAR] | Botones de fila de 44: «Nota de crédito · PIN» y «Volver a revisar». El número de factura va en el Detalle |
| 8.10 | Sin artboard: estado de la consulta por cuenta (sin conexión, token rechazado), lista vacía | Existen | [CONSERVAR] | Aviso de la guía §3.9 sobre la tabla; vacío de §3.10 |

### b.9 Facturación pendiente — `lado-FacturacionPendiente.png`, artboard `FacturacionPendiente`

Componentes: `views/FacturacionPendiente.svelte`, `components/pendientes/*`.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 9.1 | Descripción: «Facturas que todavía no tienen CAE. Las ventas ya están cobradas; esto es solo el comprobante.» | «Antes de cambiar el punto de venta, resolvé la facturación pendiente.» | [VISUAL] + [CONSERVAR] | Texto del lienzo; el aviso del punto de venta queda como aviso informativo cuando hay pendientes |
| 9.2 | Lista de tarjetas sin subtítulos | Tres secciones: Comprobantes, Eventos de facturación, Ventas sin factura | [CONSERVAR] | Las tres siguen, con título de grupo (13/700 mayúsculas) y el mismo tipo de tarjeta |
| 9.3 | Círculo de estado de 40 px: «!» ámbar, «✕» rojo, «…» azul | Borde izquierdo rojo y estado como texto de color | [VISUAL] | Círculos. «Serie trabada» y «Vencido» (ADR 0045) llevan «✕» rojo |
| 9.4 | Título: «Factura C · $6.100 · venta 0084 · 13:30» | «Factura C 0003-00000045 · $6.100» + línea con CUIT, punto de venta, venta, antigüedad, intentos y cliente | [VISUAL] | Título del lienzo; lo técnico pasa a «Ver detalle» (9.6) |
| 9.5 | Segunda línea en lenguaje llano, del color del estado: «Reintentando: ARCA no respondió. Se vuelve a probar sola.» | «Serie trabada», «Rechazado por ARCA», «En trámite» + caja rosa «ARCA dice (10015): …» | [VISUAL] | Una frase por estado; el código de ARCA queda en el detalle. Los textos los boceta el `disenador` para todos los estados, no solo los tres del lienzo |
| 9.6 | Botón «Ver detalle» | Todo a la vista | [VISUAL] | Despliega en la misma tarjeta: número, CUIT, punto de venta, intentos, cliente enmascarado, mensaje y código de ARCA. Sin API |
| 9.7 | «Corregir y reenviar · PIN» (primario) | «Reenviar» | [VISUAL] | Mismo flujo (`ModalReceptorReenvio` + PIN) |
| 9.8 | «Reintentar ahora» en el comprobante que ARCA no respondió | No existe: el worker reintenta solo | [FUNCIÓN] | **Necesita API nueva**: `POST /api/fiscal/pendientes/{id}/reintentar`, que solo despierta al worker de esa serie. El worker sigue consultando `FECompConsultar` antes de reenviar (ADR 0039, ADR 0043); nunca reenvía a ciegas. Toca el módulo fiscal: revisor fiscal obligatorio (pregunta 4) |
| 9.9 | No hay «Descartar» ni «Destrabar» | Están (PIN y motivo, auditados) | [CONSERVAR] | ADR 0045. «Destrabar · PIN» es el primario de una serie trabada; «Descartar · PIN» va como `boton-peligro-claro` dentro del detalle |
| 9.10 | No hay «Actualizar» | Está | [CONSERVAR] | Secundario en la cabecera |
| 9.11 | Sin artboard: modales Reenviar (receptor), motivo, conflicto ARCA; lista vacía | Existen | [CONSERVAR] | `MarcoModal`; boceto del `disenador` |

### b.10 Etiquetas pendientes — `lado-Etiquetas-pestana.png`, artboard `Etiquetas`

Componente: `ColaEtiquetas.svelte` (variantes `gestion` y `caja`).

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 10.1 | Modal de 820×560 «Etiquetas pendientes», se abre con «Etiquetas · 3» | Pestaña «Etiquetas» dentro de Productos (variante `gestion`) | [VISUAL] | El botón de cabecera abre un `MarcoModal` con la variante `caja`, que T-DIS-04 ya hizo igual al lienzo (filas de 60, casilla de 24, precio anterior tachado, precio nuevo 18/700). La variante `gestion` se borra |
| 10.2 | Pie: «Quitar de la lista» + «Imprimir 3 etiquetas» | «Descartar» por fila e «Imprimir tildadas (3)» | [VISUAL] | Ya resuelto en la variante `caja` |
| 10.3 | No se ve cómo agregar un producto a mano | «Agregar producto» por código | [CONSERVAR] | La variante `caja` ya lo tiene arriba de la lista; el lector llena ese campo (RN-15) |
| 10.4 | No se ve el motivo | «Cambio de precio» / «Agregada a mano» | [CONSERVAR] | A verificar en la variante `caja`; si no está, va en gris junto al nombre cuando no hay precio anterior |

### b.11 Etiqueta impresa — `lado-EtiquetaGondola.png`, `lado-Etq80Horizontal.png`, `lado-Etq80Lote.png`

No es una pantalla: es el papel que sale de `hardware/dominio` (ESC/POS), comparado contra los golden `testdata/escpos/etiqueta-*-48.txt`.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 11.1 | `Etq80Horizontal` y `Etq80Lote`: marco redondeado, cabecera negra con «PRECIO / OFERTA / PROMO» y el nombre del comercio, centavos chicos arriba, código de barras al lado del precio | Texto centrado: nombre, precio, «Precio al dd/mm/aaaa», código de barras abajo | [REGLA] | El marco y la cabecera son dibujo: piden imprimir una imagen, y hoy todo es texto ESC/POS (`CLAUDE.md` Hardware, ADR 0021). Además toca backend y golden, y la entrada del plan habla de pantallas. Fuera de T-DIS-06 |
| 11.2 | `EtiquetaGondola` («solo texto, alternativa»): nombre en mayúsculas, presentación, fecha, código de barras a la izquierda y precio grande a la derecha | Lo de arriba | [FUNCIÓN] | Más cerca de lo posible, pero poner el código al lado del precio pide modo página de la impresora: hay que probarlo en la TM-T20II real (paso [Persona]). Fuera de T-DIS-06 |
| 11.3 | «Precio por kilo $2.600», «Precio por litro» | Solo en pesables (`$/kg` y `$/100 g`) | [FUNCIÓN] | Hace falta el contenido neto de cada producto: dato nuevo, migración y propuesta al maestro |
| 11.4 | Oferta, promo 2x1, combo, lleva 3, vence pronto, bajó de precio | No existen | [REGLA] | Ofertas es PC-5 (T-PC5-01): no se adelanta |
| 11.5 | Precio sin centavos («$1.300») | «$3.300,00» | [VISUAL] | Se podría cambiar con el resto, en la tarea de impresos |

**Recomendación:** dejar los tres artboards fuera de T-DIS-06 y anotarlos como tarea aparte de impresos (pregunta 2).

### b.12 PIN del Dueño — `lado-PIN-configuracion.png`, artboard `PIN`

Componente: `configuracion/ModalPIN.svelte`, usado por Configuración, Cobros recibidos y Facturación pendiente.

| # | Lienzo | App hoy | Tipo | Qué se hace |
| :--- | :--- | :--- | :--- | :--- |
| 12.1 | Modal de 440×640 con cabecera de 72, ✕ de 48, cuatro puntos de 20 px, teclado de 3×4 (teclas 28/700, radio 12, `bg-suave`) y «Aceptar» de 60 a todo el ancho | Modal de ~420×215 con un campo de texto «PIN», «Cancelar» y «Confirmar» | [VISUAL] | Reemplazar `ModalPIN` por `VentanaPin` (la caja ya la usa desde T-DIS-04) con un adaptador `accion` / `alTerminar` → `PedidoPin`. La validación y la auditoría siguen en el backend (RN-21) |
| 12.2 | «Para hacer un / **descuento al ticket**»: dice para qué es | No dice para qué | [VISUAL] | Cada llamada pasa su motivo («Para guardar / los datos del comercio», «Para hacer / la nota de crédito») |
| 12.3 | — | PIN incorrecto: el modal sigue abierto; el lector se ignora con sonido | [CONSERVAR] | `VentanaPin` ya lo hace (RN-15, guarda de ráfaga) |

## (c) Cómo cambia la navegación

### c.1 Barra lateral

Fija, en las seis pantallas, en este orden (el del lienzo): **Volver a la caja** (verde) · Productos · Clientes · Compras · Cobros recibidos (contador azul) · Facturación pendiente (contador ámbar) · Configuración · al pie «Sesión: Dueño».

- Contadores: salen de los stores que ya existen (`cobrosRecibidos.svelte.ts`, `facturacionPendiente.svelte.ts`), los mismos que alimentan el aviso y el indicador de la caja. Sin API nueva. Con 0, el contador no se muestra.
- «Sesión: Dueño»: hoy es fijo. Con T-PC4-02 (usuarios Cajero) mostrará el operador.
- El indicador de conexión que hoy está en la cabecera pasa al pie de la barra, sobre «Sesión».

### c.2 Cómo se entra desde la caja

- Sigue el menú «Gestión» de la caja (Clientes, Productos, Compras, Configuración): **no se toca** (T-DIS-05 cerrada). Cobros recibidos y Facturación pendiente se siguen abriendo desde el aviso y el indicador de la caja; ahora además se llega a las dos desde la barra lateral de cualquier pantalla de gestión.
- «Volver a la caja» y `Esc` (`lib/volver.ts`) vuelven a `#/`, como hoy. Desde una subpantalla, `Esc` vuelve primero a la lista.
- «Prueba de memoria» y «Prueba de teclas» no cambian (no son de gestión).

### c.3 Subpantallas en vez de pestañas

Se agregan subrutas a `stores/ruta.svelte.ts`. Las rutas de hoy siguen andando.

| Hoy (pestaña o formulario en línea) | Pasa a |
| :--- | :--- |
| Productos · lista | `#/productos` |
| Productos · «Editar producto» | `#/productos/<id>`, miga «Productos › Ficha» |
| Productos · «Nuevo producto» | `#/productos/nuevo` |
| Productos · pestaña Aumento | `#/productos/aumento`, desde el botón «Aumento por porcentaje» |
| Productos · pestaña Etiquetas | Modal, desde el botón «Etiquetas · N» |
| Productos · pestaña Categorías y rubros | `#/productos/categorias`. **El lienzo no le da entrada**: botón «Más» en la cabecera, con «Categorías y rubros» y «Exportar a la balanza» (menú flotante de la guía §3.11) |
| Productos · «Exportar a la balanza» y su resultado | En el menú «Más»; el resultado, como aviso bajo la cabecera |
| Clientes · pestaña Lista de deudores | Píldora «Con deuda» |
| Clientes · pestaña Movimientos | `#/clientes/<id>`, miga «Clientes › Movimientos de la cuenta» |
| Clientes · alta y edición en línea | Modal |
| Compras · pestaña Nueva compra | `#/compras/nueva` |
| Compras · pestaña Proveedores | `#/compras/proveedores` |
| Compras · detalle | `#/compras/<id>` |
| Configuración · página larga | `#/configuracion/<sección>` |

### c.4 Configuración por secciones

El lienzo trae 8 secciones y dibuja solo «Cuentas de cobro». Hoy hay 12 tarjetas. Reparto propuesto, sin perder ninguna:

| Sección del menú | Qué contiene (componentes de hoy) | ¿Está en el lienzo? |
| :--- | :--- | :--- |
| Comercio | `Comercio.svelte` (datos del encabezado) | Sí |
| Impresora | `Impresora.svelte` (columnas, pin del cajón) + **`Impresion.svelte`** (modo de impresión), en dos tarjetas | Sí; Impresión no |
| **Balanza** | `Balanza.svelte` (formato y carpeta del PLU) | **No: ítem nuevo**, después de Impresora |
| Caja y teclas | `Atajos.svelte` + **`Flags.svelte`** (Opciones), en dos tarjetas | Sí; Opciones no |
| Genéricos | `Genericos.svelte` | Sí |
| PIN del Dueño | `PinDueno.svelte` | Sí |
| Cuentas de cobro | `CuentasCobro.svelte` + modal `ConexionMP` | Sí (dibujada) |
| Cobros recibidos | `ConfigCobrosRecibidos.svelte` (intervalo) | Sí |
| Facturación | `Cuits.svelte` + **`TopeAnual.svelte`** + modales `DatosFiscalesCuit` y `RubrosCuit` | Sí; Tope anual no |

- Quedan 9 ítems (8 del lienzo + Balanza). Los que vengan después («Backup», guía §7; «Usuarios», T-PC4-02) se suman al final.
- Entra por «Comercio». La sección se recuerda en la ruta.
- Cada cambio sigue pidiendo PIN (RN-21) y el aviso de «configuración cambiada» (409) sigue recargando.
- Las secciones sin artboard se arman con la receta de la guía §7 (`h2` 20 px + descripción de 15 px + tarjetas con campos de 52 + «Guardar · PIN»); las boceta el `disenador`.

## (d) Preguntas para el Dueño

1. **Alcance.** La entrada del plan dice «sin cambiar el comportamiento»; en T-DIS-04 y T-DIS-05 se hizo «todo como el diseño, incluidas las funciones nuevas».
   **Recomendación: término medio.** Hacer todo lo visual y la navegación, más las funciones nuevas que salen con las API de hoy o con un campo más en una respuesta: contador de productos, «Etiquetas · N», píldora Pesables, columnas Código / Rubro / Precio cambiado (1.1, 1.3, 1.5, 1.7), «Imprimir etiqueta» (2.3), tarjetas de resumen de Clientes, de la cuenta y de Compras (3.2, 4.2, 5.2), «Enviar saldo» por fila (3.8), saldo corrido y número de ticket (4.6, 4.7), buscador de compras (5.4), «Probar» por cuenta (7.6), «Pausar la facturación» (8.3) y «Ver detalle» (9.6). Dejar afuera lo que pide datos o reglas nuevas (preguntas 2, 3 y 4).
2. **Etiqueta impresa** (b.11). ¿Va en esta tarea? **Recomendación: no.** Es papel, toca el backend y los golden, pide imprimir imágenes y una prueba en la impresora real, y la mitad de los modelos son de Ofertas (PC-5). Anotarla como tarea aparte de impresos.
3. **Compras: «Pagada / A pagar» y la casilla «Actualizar el costo»** (5.3, 6.7). Las dos piden un requisito nuevo (cuentas a pagar; compra que no actualiza el costo). **Recomendación: no hacerlas ahora** y anotarlas en `docs/ideas.md`; en la pantalla, la segunda tarjeta dice «Compras del mes» y la barra de abajo avisa que el costo se actualiza.
4. **«Reintentar ahora»** en Facturación pendiente (9.8). Es la única función que necesita una ruta nueva en el módulo fiscal. **Recomendación: hacerla**, porque es chica (solo despierta al worker, que consulta antes de reenviar) y le da al Dueño algo para hacer cuando ARCA vuelve. Si se prefiere no tocar lo fiscal en una tarea de diseño, el botón no va y la tarjeta dice «Se vuelve a probar sola».
5. **Pantalla de 1920×1080.** El lienzo no tiene gestión en grande. **Recomendación:** lo mismo que la caja: todo ×1,25 desde 1600 px de ancho (guía §2.1, «a confirmar por el Dueño»).
6. **Configuración.** ¿Está bien el reparto de (c.4): Impresión dentro de Impresora, Opciones dentro de «Caja y teclas», Tope anual dentro de Facturación y Balanza como ítem nuevo? **Recomendación: sí.**

Tres cosas del lienzo no se preguntan porque chocan con una regla y ya tienen reemplazo: el nombre de quien transfiere (8.6), «Sin rubro» (1.6) y «Sin fiado» (3.7).

## (e) Resumen y carriles

### e.1 Tabla resumen

| Pantalla | Artboard | [VISUAL] | [FUNCIÓN] | [REGLA] | [CONSERVAR] | API nueva | Bocetos que faltan |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Marco y navegación | los seis | todo | contadores (sin API) | — | indicador de conexión | No | Vacío, cargando y error |
| Productos · lista | `Productos` | 1.2, 1.4, 1.9, 1.10 | 1.1, 1.3, 1.5, 1.7 | 1.6 | 1.4, 1.8, 1.11 | `codigo_principal` y `tipo` en `GET /api/productos` | Categorías y rubros, Aumento, resultado de exportar |
| Ficha de producto | `ProductoFicha` | 2.1, 2.2, 2.4–2.6, 2.8, 2.9, 2.12 | 2.3 | 2.7, 2.10 | 2.5, 2.6, 2.11 | No | Alta, pesable |
| Clientes · lista | `Clientes` | 3.1, 3.3, 3.5, 3.6, 3.9, 3.10 | 3.2, 3.8 | 3.7 | 3.3, 3.4, 3.9 | No | Alta y edición (modal) |
| Cuenta del cliente | `ClienteFicha` | 4.1, 4.3–4.5, 4.8 | 4.2, 4.6, 4.7 | — | 4.9 | `venta_numero_ticket` en movimientos | Modal de cobro |
| Compras · lista | `Compras` | 5.1, 5.5, 5.6 | 5.2, 5.4 | 5.3, 5.7 | 5.5 | No | Detalle, Proveedores |
| Cargar compra | `CompraNueva` | 6.1–6.5 | — | 6.7 | 6.5, 6.6, 6.8 | No | Línea de compra, código inexistente, número repetido |
| Configuración | `Configuracion` | 7.1–7.5, 7.7 | 7.6 | — | 7.7, 7.8 | No | Las otras 8 secciones y 3 modales |
| Cobros recibidos | `CobrosRecibidos` | 8.1, 8.2, 8.5, 8.7, 8.8 | 8.3 | 8.6 | 8.2, 8.4, 8.8–8.10 | No | Avisos de consulta, vacío |
| Facturación pendiente | `FacturacionPendiente` | 9.1, 9.3–9.7 | 9.8 | — | 9.1, 9.2, 9.9–9.11 | `POST /api/fiscal/pendientes/{id}/reintentar` | Eventos, ventas sin factura, 3 modales |
| Etiquetas pendientes | `Etiquetas` | 10.1, 10.2 | — | — | 10.3, 10.4 | No | — |
| Etiqueta impresa | `EtiquetaGondola`, `Etq80Horizontal`, `Etq80Lote` | 11.5 | 11.2, 11.3 | 11.1, 11.4 | — | Fuera de alcance | — |
| PIN del Dueño | `PIN` | 12.1, 12.2 | — | — | 12.3 | No | — |

De las 32 pantallas sin artboard, todas quedan cubiertas por un boceto del `disenador` dentro del carril de su pantalla.

### e.2 Tandas y carriles

**Tanda 0 — en serie, antes que todo** (zona `marco-gestion`):

- `frontend/src/app.css`: tokens y clases de página (a.3).
- `frontend/src/components/gestion/*` (nuevo): `MarcoGestion`, `CabeceraGestion`, `Buscador`, `TarjetaResumen`, `TablaGestion`, `TarjetaLista`, `SubNavegacion`, `Insignia`, `EstadoVacio`.
- `frontend/src/App.svelte` y `frontend/src/stores/ruta.svelte.ts`: marco alrededor de las seis vistas y subrutas (c.3).
- `frontend/src/components/configuracion/ModalPIN.svelte` → adaptador a `VentanaPin`; `configuracion/comun.ts` con los tokens.
- Ayudas de e2e compartidas (entrar a una pantalla de gestión, PIN con teclado en pantalla).
- Backend, si el Dueño acepta la pregunta 1 y la 4: los dos campos nuevos (`codigo_principal` y filtro `tipo`; `venta_numero_ticket`) y la ruta `reintentar`. En serie y con sus revisores (datos; fiscal para `reintentar`), para que ningún carril toque `backend/`.
- Bocetos del `disenador` de lo que no tiene artboard, en paralelo con lo anterior.

Al terminar la tanda 0 las seis pantallas ya tienen barra lateral y fondo nuevos, con el contenido viejo adentro.

**Carriles en paralelo, sin archivos en común:**

| Carril | Zona | Archivos (solo de este carril) | Pantallas del inventario |
| :--- | :--- | :--- | :--- |
| A · Productos | `pantalla-productos` | `views/Productos.svelte`, `components/productos/*`, `lib/formProducto.ts`, `lib/aumento.ts`, `lib/productosApi.ts`, `lib/etiquetasApi.ts`, e2e de productos, aumento, etiquetas y PLU | 2 a 9 |
| B · Clientes y Compras | `pantalla-clientes`, `pantalla-compras` | `views/Clientes.svelte` (se parte en `components/clientes/*`, nuevo), `lib/clientesApi.ts`, `views/Compras.svelte`, `components/compras/*`, `lib/compra.ts`, `lib/comprasApi.ts`, `lib/proveedores.ts`, sus e2e | 11 a 20 |
| C · Configuración | `pantalla-configuracion` | `views/Configuracion.svelte`, `components/configuracion/*` menos `ModalPIN.svelte` y `comun.ts` (tanda 0), `lib/configuracionVista.ts`, `lib/cuentasMP.ts`, sus e2e | 21 a 33, 35 a 37 |
| D · Cobros recibidos y Facturación pendiente | `pantalla-cobros-recibidos`, `pantalla-facturacion-pendiente` | `views/CobrosRecibidos.svelte`, `views/FacturacionPendiente.svelte`, `components/pendientes/*`, `lib/cobrosFacturacion.ts`, `lib/pendientes.ts`, `lib/pendientesApi.ts`, sus e2e | 38 a 44 |

Cuidados:

- `ColaEtiquetas.svelte` es del carril A, pero la caja usa su variante `caja` (`Alt+E`): el carril A no cambia esa variante, solo borra la de gestión, y corre el e2e de etiquetas de la caja.
- `CuentasCobro.svelte` (carril C) usa `lib/cobrosFacturacion.ts` (carril D): C solo lo lee. «Pausar la facturación» (8.3) lo hace D con la función que ya existe.
- El carril B es el más pesado (`Clientes.svelte` tiene 836 líneas y `FormCompra.svelte` 465). Si hay un carril de más, se parte en B1 Clientes y B2 Compras: no comparten archivos.
- `CHANGELOG.md`, `ESTADO.md` y el tilde del plan los escribe el orquestador al integrar, no los carriles.
- Ningún carril toca `views/CajaPC.svelte`, `components/marco/*`, `components/gestion/*` ni `app.css`: si a un carril le falta una pieza, la pide y se agrega en serie.
- Aceptación por carril: lado a lado contra el artboard o el boceto, `make test`, `make lint` y `make test-e2e SPEC=…` de sus specs; al integrar, `make test-e2e` completo.
