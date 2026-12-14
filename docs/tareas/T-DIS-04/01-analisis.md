# Análisis — T-DIS-04 Aplicar el diseño Mostrador a los modales de la caja

Estado: **borrador (solo análisis; sin código tocado)**. Fuentes: lienzo de Claude Design (`../pos-rediseno/lienzo/project/*.dc.html`, renders en `../lienzo/render/`, generadores `gen/modales.py` y `gen/modales2.py`), `Sistema.dc.html`, el código de T-DIS-01/02/03 (`components/Modal*.svelte`, `cobro/MarcoCobro.svelte`, `app.css`), las decisiones del Dueño de T-DIS-03 (siguen valiendo: textos de hoy, atajos visibles con Alt, nada que cambie comportamiento, sin teclado numérico en pantalla) y el documento maestro solo para no contradecirlo (RF-02, RF-20, RF-29, RF-33, RF-35, RN-06, RN-15, RN-21, RN-22, §5 y §10).

**Pendiente antes de aprobar el plan:** la nota del Dueño en `ESTADO.md` («hay cosas que después vamos a tener que cambiar que no me gustaron» de T-DIS-02/03). Si alguna toca el marco común (✕, pie, foco, Alt), conviene saberla antes de la tanda 0, porque este marco se repite en 20 modales.

## 1. Correspondencia lienzo ↔ código

El lienzo tiene **19 modales de caja** (los 18 pedidos más `Etiquetas`, que el generador dibuja como modal de `Alt+E`). El código tiene **20 componentes `Modal*`** fuera del cobro y el cobro de cuenta. Quedan afuera, por ser Gestión u otra tarea: `Productos`, `ProductoFicha`, `Clientes`, `ClienteFicha`, `Compras`, `CompraNueva`, `Configuracion`, `FacturacionPendiente`, `CobrosRecibidos`, los carteles/etiquetas impresas y `components/pendientes/*` + `configuracion/ModalPIN.svelte` (solo se usan en Gestión).

| Lienzo | Componente de hoy | Abre con | Specs |
| :--- | :--- | :--- | :--- |
| `Pesable` (860×600) | `ModalPesable.svelte` | lector / elegir pesable | 3 |
| `Generico` (820×500) | `ModalGenericoImporte.svelte` | código genérico | 1 (+ `caracterizacion-modales`) |
| `ProductoRapido` (860×600) | `ModalProductoRapido.svelte` | «Crear producto ahora» tras código inexistente | 7 |
| `Cliente` (840×640) | `ModalAsignarCliente.svelte` | `W` | 6 |
| `Espera` (780×520) | `ModalEspera.svelte` | `Q` | 4 |
| `Cancelar` (640×460) | `ModalCancelarTicket.svelte` | `F11` | 4 |
| `Ajuste` (860×600) | `ModalAjuste.svelte` (recargo `E` / descuento `D`) | `E`, `D` | 1 |
| `Movimiento` (860×620) | `ModalMovimientoCaja.svelte` (retiro / ingreso) | `R`, `Alt+I` | 1 |
| `Proveedor` (860×620) | `ModalPagoProveedor.svelte` | `Y` | 2 |
| `FondoFijo` (820×600) | `ModalFondoFijo.svelte` | `F` | 4 |
| `Declaracion` (860×680) | `ModalDeclaracion.svelte`, `modo='declaracion'` | `F2` | 2 (compartidas con Z) |
| `CierreZ` (980×660) | `ModalDeclaracion.svelte`, `modo='cierre_z'` (+ `ResumenCierre.svelte`) | `Z` | 1–2 |
| `Informe` (960×660) | `ModalInformeVentas.svelte` (+ `FiltroPeriodo`) | `Alt+Z` | 2 |
| `Ventas` (1240×592) | `ModalConsultarVentas.svelte` (+ `ConsultarListaVentas`, `FiltroPeriodo`) | `Alt+T` | 10 |
| `Devolucion` (900×620) | **sin componente propio**: es el panel `panel-devolucion` dentro de `ModalConsultarVentas` | desde Consultar ventas | 6 (dentro de las 10) |
| `Precio` (760×432) | `ModalConsultor.svelte` | `V` | 1 |
| `Etiquetas` (820×560) | `ModalEtiquetas.svelte` (envuelve `productos/ColaEtiquetas.svelte`, **compartido con Productos**) | `Alt+E` | 1 |
| `Ayuda` (1240×612) | `ModalAyuda.svelte` | `H` | 5 |
| `PIN` (440×640) | **sin modal en la caja**: hoy el PIN es un campo dentro de `ModalAjuste` (descuento), `ModalAbrirCajon`, la devolución de `ModalConsultarVentas` y la devolución de `ModalSenaEnvase` | — | ~4 de caja |

**Sin par en el lienzo** (se estilan por analogía con el marco común): `ModalCierreX.svelte` (el lienzo solo tiene un botón «Solo imprimir (cierre X)» dentro de `CierreZ`), `ModalReimprimirCierre.svelte`, `ModalAbrirCajon.svelte` (`G`, con PIN) y `ModalSenaEnvase.svelte` (agregar seña/envase y devolverlos, con PIN).

## 2. Qué trae el diseño

### Común a todos (marco)
- Es el **mismo marco** que T-DIS-03 ya construyó en `MarcoCobro.svelte`: velo, diálogo radio 16 con sombra doble, **cabecera de 72 px** con título 22/700 y ✕ de 48 px (`aria-label="Volver a la caja"`), **cuerpo** con padding 20/24 y separación 14, **pie de 88 px** fondo `suave` con los botones a la derecha. Sin pie, el modal es 88 px más bajo (Ventas, Precio, Ayuda).
- Todo en **px fijos a 1366×768** (se pasa a `em` ÷ 16, como en el cobro).
- **Botones** (regla de `Sistema`: verde solo para cobrar, negro para confirmar, rojo para lo que borra): primario negro 60 px 20/700; secundario blanco con borde 56 px 16/600; rojo sólido 60 px (solo en Cancelar ticket). **No hay botón «Cancelar» en el pie**: se cierra con la ✕.
- **Campo grande**: 72 px, cifra 40/800 a la derecha, foco 2,5 px azul + halo 4 px (`.marco-cobro` ya lo hace). Campo chico: 56 px, 20/400. Etiqueta 13/700 mayúsculas.
- **Control segmentado** (`role="tablist"`, 48 px, fondo `superficie-2`, la elegida blanca con sombra) y **píldoras** (48 px, radio 999, elegida con borde azul y fondo `seleccion`).
- **Tablas** con cabecera 13/700 mayúsculas, filas de 52 px, fila elegida con fondo `seleccion` y barra azul de 4 px a la izquierda; **insignias** de estado con ícono + texto (✓ Facturada, … En trámite, ! Reintentando, Sin factura).
- **Teclado numérico de 264 px** a la derecha en Pesable, Genérico, Movimiento, Proveedor, Fondo fijo y Ajuste, y como cuerpo entero del PIN. (Decisión 4 de T-DIS-03: no entra.)
- Ningún atajo dibujado (coincide con «atajos con Alt»). Tokens: todos existen ya en `app.css` (`foco-halo`, `velo`, `radius-modal`, `shadow-modal`, `info-*`, `exito-*`, `aviso-*`, `error-*`); no hace falta ninguno nuevo salvo quizá el rojo de botón destructivo (`--color-error` ya está).

### Particular de cada uno
| Modal | Qué dibuja |
| :--- | :--- |
| **Pesable** | Título = nombre del producto; «$12.000 el kilo»; segmentado **Por peso / Por importe**; campo «Gramos» grande con «g»; atajos **100 g, 250 g, 500 g, 1 kg**; recuadro «Importe $3.000» 44/800; teclado; pie «Agregar». |
| **Genérico** | Título «Fiambres · importe libre»; campo «Importe» grande; atajos **$500, $1.000, $2.000**; teclado; pie «Agregar». |
| **Producto rápido** | «Producto nuevo»; banda «Código leído 7790…» (solo lectura); «Nombre» y «Precio» lado a lado; **Rubro** en píldoras; nota «El resto de la ficha se completa después en Productos.»; pie «Crear y agregar al ticket». |
| **Cliente** | «Cliente de la venta»; buscador grande «Buscá por nombre o teléfono»; filas de 72 px con avatar de iniciales, nombre, «Límite de fiado $50.000» / «Sin fiado» e insignia «Debe $12.500» (ámbar) o «✓ Al día» (verde); «+ Nuevo cliente»; pie «Vender sin cliente» y «Asignar a María Gómez». |
| **Espera** | Filas de 80 px: hora, «4 artículos · Rexona, Coca-Cola y 2 más», total 24/800 y botón **«Retomar» por fila**; nota «Al retomar uno, el ticket que tenés abierto pasa a espera.»; pie **«Guardar el actual en espera»**. Sin panel de detalle. |
| **Cancelar** | «¿Cancelar el ticket?»; «Se borran los 9 artículos ($23.200).»; «¿Por qué?» con píldoras **El cliente no lo lleva / Error de carga / Otro**; «Queda registrado con el motivo.»; pie rojo «Cancelar ticket». |
| **Ajuste** | «Ajuste del ticket»; segmentado **Recargo / Descuento**; píldoras Porcentaje / Importe; campo «Cuánto»; recuadro «$23.200 − $2.320 / **Nuevo total $20.880**»; «El descuento pide el PIN del Dueño.»; teclado; pie «Aplicar descuento». Sin alcance «Ítem seleccionado» ni descripción. |
| **Movimiento** | «Movimiento de caja»; segmentado **Retiro / Ingreso**; campo «Importe»; «Motivo» en píldoras (Pago de un servicio / Cambio / Otro); «Se abre el cajón al registrarlo.»; teclado; pie «Retirar $5.000». |
| **Proveedor** | Proveedor elegido como botón azul «Distribuidora Sur · Cambiar» + «+ Nuevo»; campo «Importe»; campo chico **«Factura del proveedor (opcional)»**; teclado; pie «Pagar $45.000». En un solo paso. |
| **Fondo fijo** | «Abrí el turno para vender»; «El último turno cerró ayer a las 21:10.»; campo «¿Con cuánto efectivo arranca el cajón?»; píldoras **$10.000 / $20.000 / $30.000**; teclado; pie «Abrir turno con $20.000». |
| **Declaración** | «Contá el efectivo del cajón»; tabla **por billete** ($20.000…$500, Monedas) con cantidad y subtotal; «Contado $112.000»; pie «Declarar». Sin esperado (arqueo ciego). |
| **Cierre Z** | «Cierre del turno»; dos tarjetas: **Ventas por medio** (5 medios + «Total vendido · 87 ventas») y **Efectivo en el cajón** (fondo, efectivo de ventas, retiros, pagos, ingresos, «Debería haber»); «Declarado» y «! Diferencia Faltan $300» (ámbar); «Cerrar el turno no se puede deshacer.»; pie **«Solo imprimir (cierre X)»** y «Cerrar turno (cierre Z)». |
| **Informe** | Segmentado Por día / Por medio / Por producto / Por rubro; tres cifras **Vendido hoy, Ventas, Ticket promedio**; **barras horizontales** por medio; pie «Imprimir». Sin filtro de fechas ni CSV. |
| **Ventas** | Buscador «Número o importe» + píldoras **Hoy / Ayer / Esta semana**; tabla Nº, Hora, **Medio**, Total, **Factura** (insignia); panel derecho de 340 px con «Venta 0086 $8.300», insignia de la factura, ítems y botones «Reimprimir ticket y factura», «Devolver productos», **«Anular venta»** (rojo claro). Sin pie. |
| **Devolución** | Ventana propia «Devolver de la venta 0086»; filas con «Compró 1 · $4.500», **− / +** de 48 px y subtotal; resumen «Se devuelven $4.500 por QR…» / «Sale la Nota de Crédito C por $4.500 contra la factura…»; pie «Devolver $4.500 · PIN». |
| **Precio** | Campo «Código o nombre»; recuadro con nombre 22/700 y precio **64/800**; «No se suma al ticket.». Sin pie. |
| **Etiquetas** | «Etiquetas pendientes»; filas con casilla, nombre, **precio anterior tachado** y precio nuevo; pie «Quitar de la lista» e «Imprimir 3 etiquetas». |
| **Ayuda** | «Teclas de la caja»; texto «Son atajos: todo se puede hacer tocando la pantalla. Mantené Alt…»; **cuatro columnas temáticas** (Venta, Cobro y panel, Turno y dinero, Otros) con `<kbd>`; las de etapas posteriores en gris con «· PC-4». Sin pie. |
| **PIN** | Ventana chica 440×640 «PIN del Dueño», «Para hacer un / descuento al ticket», **4 puntos** de progreso, teclado de 12 teclas de 28/700 y «Aceptar» a lo ancho. |

## 3. Qué cambia respecto de hoy (breve)

Común a todos: hoy cada modal arma su propio velo `bg-slate-900/50`, caja `max-w-md`…`max-w-5xl` con paleta slate, línea de ayuda «Enter … · Esc cerrar» bajo el título y pie con «Cancelar (Esc)» / «Confirmar (Enter)». Pasan al marco común (cabecera 72, ✕, pie 88), paleta cálida, campos grandes con halo, atajos en `<kbd>` visibles con Alt y la línea de ayuda oculta salvo con Alt.

| Modal | Cambio principal |
| :--- | :--- |
| Pesable | Hoy los dos campos (Gramos e Importe) a la vez, bidireccionales, con PLU y $/100 g; diseño con pestañas y atajos de gramos. |
| Genérico | Título hoy «{código} — {nombre}» con ×N; diseño con atajos de importe. |
| Producto rápido | Hoy Código editable, Nombre, Precio de venta, **Categoría** (lista), Marca, Costo, aviso EAN y atribución de Open Food Facts; diseño con Rubro en píldoras y sin Marca, Costo ni avisos. |
| Cliente | Mismos datos (saldo, límite / «Sin tope»), filas más altas con avatar; «Quitar cliente» → «Vender sin cliente»; hoy hay «Administrar clientes» (link a Gestión), no «Nuevo cliente». |
| Espera | Hoy lista + panel de detalle con ítems y «Retomar (Enter)» abajo; diseño con «Retomar» por fila y sin detalle. |
| Cancelar | Hoy motivo de texto libre obligatorio (1–500) y «Volver (Esc)» / «Confirmar cancelación (Enter)»; diseño con píldoras de motivo y botón rojo. |
| Ajuste | Hoy el tipo lo fija la tecla (`E` / `D`), con selects Alcance (Total / Ítem) y Modo, Valor, Descripción y PIN en el mismo modal; diseño con pestañas, sin alcance ni descripción, con nuevo total calculado y PIN aparte. |
| Movimiento | Hoy el tipo lo fija la tecla (`R` / `Alt+I`), con Monto y Concepto libre; diseño con pestañas y motivo en píldoras. |
| Proveedor | Hoy tres pasos (buscar → alta → monto y concepto); diseño en un paso, con «Factura del proveedor» en lugar de Concepto. |
| Fondo fijo | Hoy un campo con vista previa; diseño con dato del turno anterior y atajos de monto. |
| Declaración | Hoy un solo campo «Efectivo contado» y después resumen (esperado, contado, diferencia); diseño cuenta por billete. |
| Cierre Z | Hoy pasos contado → resumen (`ResumenCierre`: apertura, operador, medios, CC, ingresos, retiros, pagos, gastos, devoluciones, ventas por cuenta, lotes de tarjeta) → confirmar, con **conciliación de lotes de tarjeta**; diseño en una pantalla con dos tarjetas y botón de cierre X. |
| Informe | Hoy filtro de fechas, «Neto · N tickets», tablas iguales al CSV y «Descargar CSV»; diseño con cifras, barras e «Imprimir». |
| Ventas | Hoy filtro por Nº y fechas, lista con ticket, total, fecha, estado y cliente; detalle con comprobantes, reimprimir, reintentar facturas y la devolución en el mismo modal. |
| Devolución | Hoy panel dentro de Ventas con cantidad por ítem (campo), elección de factura por medio para la NC, «Devolución total (anular venta)» y PIN; diseño en ventana aparte con − / +. |
| Precio | Hoy muestra rubro, categoría, código, pesable $/kg y $/100 g, pack y unidad; diseño solo nombre y precio grande. |
| Etiquetas | Hoy «Imprimir tildadas (N)» y «Descartar», sin precio anterior. |
| Ayuda | Hoy agrupada **por modo** (Teclas fijas, Caja (Escaneo), Búsqueda, Dentro del cobro, En todas las pantallas) + eliminadas, reservadas y bloqueadas, leída de `config/atajos.json`; diseño agrupado **por tema** en cuatro columnas. |
| Cierre X, Reimprimir cierre, Abrir cajón, Seña/Envase | Sin diseño: solo marco, colores y tamaños. |

## 4. Cosas del diseño que no existen o cambiarían el comportamiento (señaladas, no resueltas)

1. **PIN como ventana aparte.** Hoy el PIN del Dueño es un campo dentro de Ajuste (descuento), Abrir cajón, la devolución y la devolución de seña/envase, validado junto con el resto (RN-21). Una ventana de PIN después del botón cambia el flujo, el foco, el manejo de errores (`r.foco === 'pin'`) y los selectores `getByLabel('PIN del Dueño')` (~4 specs de caja). El texto «Para hacer un descuento al ticket» tampoco existe.
2. **Teclado numérico en pantalla** (Pesable, Genérico, Movimiento, Proveedor, Fondo fijo, Ajuste, PIN): función nueva; ya decidido «no» en T-DIS-03 (decisión 4).
3. **Atajos de valores nuevos**: gramos 100/250/500/1 kg, importes $500/$1.000/$2.000, fondo $10.000/$20.000/$30.000. No existen; son funciones nuevas (y los valores, ¿de dónde salen?: no hay configuración).
4. **Motivos en píldoras** (Cancelar: «El cliente no lo lleva / Error de carga / Otro»; Movimiento: «Pago de un servicio / Cambio / Otro»). Hoy el motivo de cancelación es texto libre obligatorio y el concepto del movimiento es libre (opcional en retiro). Lista fija de motivos = regla nueva.
5. **Pestañas Recargo / Descuento y Retiro / Ingreso.** Hoy el tipo lo fija la tecla y el componente se recrea con `{#key}`. Cambiar de tipo dentro del modal cambia el PIN pedido (RN-21: descuento sí, recargo no), el título que buscan las specs («Aplicar recargo», «Retiro de caja») y la auditoría.
6. **Ajuste sin alcance «Ítem seleccionado» ni descripción**: hoy existen (RF de ajustes por ítem, `selectOption('ITEM')` en specs). «Nuevo total $20.880» es una cifra nueva: el total real sale del backend (prorrateo RN-08); calcularla en el frontend podría no coincidir.
7. **Pesable con pestañas**: hoy ambos campos se ven y el último editado decide qué se envía (RN-06). Con pestañas se ve uno solo; mismo envío, pero cambia la lectura y el foco.
8. **Proveedor en un paso con «Factura del proveedor»**: el dato no existe en el movimiento (hoy es «Concepto»); unir los tres pasos cambia el orden de teclas (`↑ ↓`, `Enter seguir`).
9. **Producto rápido sin Marca, Costo, aviso de EAN ni atribución de Open Food Facts** (ADR 0021; la atribución es obligación de la licencia de OFF). «Rubro» en vez de **Categoría** (hoy se elige categoría y el rubro sale de ella). El código como texto fijo impide corregirlo a mano (hoy es editable y la lectura lo reemplaza, RN-15 `campo_codigo`).
10. **Espera: «Guardar el actual en espera»** desde el modal (hoy es `F3` en la caja) y «Retomar» por fila sin panel de detalle. La nota «Al retomar uno, el ticket abierto pasa a espera» **sí es cierta** (el backend pausa solo el que está en curso) pero hoy no se dice.
11. **Cliente: «+ Nuevo cliente»** desde la caja no existe (hoy «Administrar clientes» lleva a Gestión). «Teléfono» en la búsqueda: hay que confirmar que el backend busque por teléfono.
12. **Fondo fijo: «El último turno cerró ayer a las 21:10»** no viene en la API de hoy.
13. **Declaración por billete** (tabla de denominaciones con cantidades): función nueva; hoy es un importe. El maestro habla de «arqueo ciego» sin denominaciones.
14. **Cierre Z en una pantalla** con «Solo imprimir (cierre X)»: hoy X y Z son modales distintos (`X` y `Z`) y el X **no muestra esperado ni diferencia** (maestro §10, arqueo ciego). Poner el X dentro de la pantalla que muestra «Debería haber» mezcla las dos cosas. Además el diseño **no dibuja la conciliación de lotes de tarjeta**, el aviso de tickets en espera que pasan al turno siguiente (RF-20), cobros de cuenta, devoluciones en efectivo, gastos ni ventas por cuenta, que hoy están.
15. **Informe**: «Ticket promedio» es cifra nueva; las barras se podrían dibujar con los importes que ya llegan; «Imprimir» el informe no existe (hoy «Descargar CSV»); falta el filtro de fechas (`FiltroPeriodo`) y las tablas «iguales al CSV» de Día, Producto y Rubro.
16. **Ventas: columnas Medio y Factura** en la lista y los ítems en el panel: `VentaResumen` no trae medio ni estado fiscal (hace falta API). Buscar **por importe** y píldoras Hoy / Ayer / Esta semana no existen (hoy Nº de ticket y rango de fechas). **«Anular venta»** como botón propio: hoy es «Devolución total (anular venta)» dentro de la devolución.
17. **Devolución en ventana aparte con − / +**: hoy es un panel del mismo modal, con la **elección de factura por medio para la NC** (`nc-eleccion-*`, «Sin nota de crédito», ADR 0044) que el diseño reduce a un texto. El texto «Se devuelven $4.500 por QR a la cuenta del cliente» afirma un reintegro que el sistema no hace solo (la devolución de un pago digital no llama a Mercado Pago).
18. **Precio sin datos de pesable / pack / rubro** y con «Código o nombre»: hoy el consultor busca por código; por nombre sería función nueva.
19. **Etiquetas: precio anterior tachado** no viene en la cola; y `ColaEtiquetas` es el mismo componente de Productos (Gestión): restilarlo cambia también esa pantalla.
20. **Ayuda por tema**: la agrupación hoy sale del `modo` de cada atajo en `config/atajos.json`; agrupar por tema necesita una clasificación nueva que no está en la configuración. El diseño además lista «Pestañas del panel Alt+1…5» y otras teclas que hay que verificar contra el mapa real; nada se escribe a mano.
21. **Títulos del lienzo distintos de los de hoy**, que las specs usan como nombre del diálogo: «Producto nuevo» (hoy «Crear producto ahora», 7 usos), «Abrí el turno para vender» («Abrir turno», 5), «Cliente de la venta» («Asignar cliente», 10), «¿Cancelar el ticket?» («Cancelar ticket», 4), «Ajuste del ticket» («Aplicar recargo/descuento»), «Movimiento de caja» («Retiro de caja», «Ingreso a caja»), «Contá el efectivo del cajón» («Declaración de caja»), «Cierre del turno» («Cierre Z»), «Teclas de la caja» («Ayuda de teclas», 7), «Fiambres · importe libre» (hoy código y nombre).
22. **Sin «Cancelar» en el pie**: solo la ✕. Mismo efecto que hoy (Esc), pero cambia el nombre accesible que buscan las specs: «Cancelar (Esc)» (8 usos en 5 specs), «Volver (Esc)» (5 en 4), «Cerrar (Esc)» (2), «Confirmar (Enter)» (12 en 8; parte del cobro).
23. **Datos de ejemplo** («María Gómez», «Distribuidora Sur», «$23.200», «0086»): son ilustrativos; todo sale de la API con `formatearPantalla`.

## 5. Preguntas para el Dueño

1. **Alcance de cada modal.** ¿(a) Marco, colores, tamaños y disposición del diseño, **conservando todos los campos, pasos y datos de hoy** (como se hizo con el cobro de cuenta), sin las funciones nuevas del §4 (puntos 3, 4, 8, 10–13, 15–18), que van a `docs/ideas.md`; (b) además adoptar la estructura del lienzo donde no hace falta API (pestañas en Pesable, Espera sin panel de detalle, Proveedor en un paso); o (c) como el lienzo, con los cambios de API que pida? **Recomendación: (a).**
2. **PIN del Dueño.** ¿(a) El PIN sigue siendo un campo dentro de cada modal (descuento, abrir cajón, devolución, devolución de seña), con un estilo común (campo grande, `type="password"`) y sin teclado; (b) una ventanita de PIN como la del lienzo, que se abre al apretar el botón, solo con el teclado físico; o (c) como el lienzo, con teclado numérico en pantalla? **Recomendación: (a).**
3. **Recargo/Descuento y Retiro/Ingreso.** ¿(a) El tipo lo sigue fijando la tecla (`E`/`D`, `R`/`Alt+I`) y se muestra como título, sin pestañas; Alcance y Modo quedan como hoy (selects con estilo nuevo); (b) pestañas que cambian el tipo dentro del modal (cambia el PIN pedido y la auditoría)? **Recomendación: (a).**
4. **Consultar ventas y devolución.** ¿(a) Mismo modal en dos columnas (lista a la izquierda, detalle a la derecha), con la devolución dentro del panel derecho como hoy, cantidad por campo y elección de factura para la NC; (b) igual que (a) pero con botones − / + al lado del campo de cantidad (mismo valor, más cómodo con el dedo); o (c) devolución en ventana aparte y columnas Medio/Factura (pide API)? **Recomendación: (b)** si te sirve en la pantalla táctil; si no, (a).
5. **Cierres.** ¿(a) Cierre X y Cierre Z siguen separados y con sus pasos (contado → resumen → confirmar), con las dos tarjetas del diseño («Ventas por medio» y «Efectivo en el cajón») armando el resumen que ya existe, conciliación de lotes incluida; la declaración sigue siendo un importe; (b) además conteo por billete en la declaración (función nueva); o (c) como el lienzo, con el X adentro del Z? **Recomendación: (a).**
6. **Títulos, textos y ayuda.** ¿(a) Se mantienen los títulos y textos de hoy («Crear producto ahora», «Abrir turno», «Asignar cliente», «Ayuda de teclas»…) y la ayuda sigue agrupada por modo, solo con el estilo nuevo (cuatro columnas, `<kbd>`, teclas de etapas futuras en gris); (b) títulos del lienzo y ayuda por tema (cambia ~35 usos en specs y pide una clasificación nueva de las teclas)? **Recomendación: (a).** Las frases nuevas que son ciertas y ayudan («Al retomar uno, el ticket abierto pasa a espera», «Se abre el cajón al registrarlo», «No se suma al ticket») se pueden agregar si querés.

## 6. Tandas propuestas

Reglas de todas (como T-DIS-03): solo presentación; testids y textos de hoy conservados; atajos a `<kbd>` con Alt; nada de `style=`; controles ≥ 44 px (56 en botones de modal, 60 en el pie); en cada tanda `make test`, `make lint`, specs de la tanda + `caracterizacion-*` (modales, ráfaga, lectura, latencia), `make capturas-diseno` + `comparar-capturas` (solo cambian los modales de la tanda) y `gzip` del JS.

| Tanda | Contenido | Specs que toca |
| :--- | :--- | :--- |
| **0. Marco común** | Generalizar `MarcoCobro` a un marco de modal (o un `MarcoModal` que lo envuelva) con variantes de tamaño y pie opcional; componentes de presentación compartidos: campo grande, botón primario/secundario/rojo, fila de tabla, insignia de estado, `CampoPin`. Nadie cambia todavía. Línea base de capturas, latencia y `gzip`. | 0 (guardas: `caracterizacion-modales`, `caracterizacion-latencia`) |
| **1. Ventas en curso** | Pesable, Genérico, Producto rápido, Cliente, Espera, Cancelar, Ajuste, Seña/Envase. | **19** (`caja-busqueda`, `caja-espera`, `caja-pesables`, `caja-ticket`, `caja-balanza`, `caja-modos`, `caja-clientes`, `caja-cobro`, `ajustes-devoluciones`, `caracterizacion-modales`, `caracterizacion-lectura`, `productos-etiquetas`…). Conviene partirla en 1a (Pesable, Genérico, Producto rápido) y 1b (resto). |
| **2. Dinero de la caja** | Fondo fijo, Retiro/Ingreso, Pago a proveedor, Abrir cajón. | **6** (`caja-apertura`, `caja-cierre`, `caja-diseno-estados`, `caja-modos`, `compras`, `ajustes-devoluciones`) |
| **3. Cierres e informes** | Declaración, Cierre Z (+ `ResumenCierre`), Cierre X, Reimprimir cierre, Informe. | **5** (`caja-cierre`, `ajustes-devoluciones`, `caja-cobro`, `informe-ventas`, `offline`) |
| **4. Consultas y ayuda** | Consultar ventas + devolución, Consultor de precio, Etiquetas (cuidando `ColaEtiquetas` en Productos), Ayuda. | **16** (las 10 de ventas: `consultar-ventas`, `consultar-ventas-factura`, `nota-credito`, `caracterizacion-devolucion-errores`, `caracterizacion-rafaga`, `facturacion-pendiente`…; más `caja-busqueda`, `productos-etiquetas` y las 5 de ayuda) |
| **5. PIN** | Unificar el campo de PIN de Ajuste, Abrir cajón, devolución y Seña/Envase en `CampoPin` (según la pregunta 2). Puede ir dentro de 1, 2 y 4 si se elige (a). | **~4** (`ajustes-devoluciones`, `caracterizacion-devolucion-errores`, `caracterizacion-rafaga`, `nota-credito`) |

Cierre: `make test-e2e` completo (52 specs) en la última tanda. Estimación: 4 a 5 sesiones.

## 7. Riesgos

| Riesgo | Detalle y mitigación |
| :--- | :--- |
| **CSP** | El backend sirve `default-src 'self'` sin `style-src`: el lienzo es todo estilos en línea y estilos armados en JS (`c.fila`, `c.avatar`, anchos de barras `width: 59%`). Se traducen a clases Tailwind en `em` y mapas de clases por estado. Las barras del informe (si entran) no pueden usar `style:width`: se dibujan con una escala de clases fijas (p. ej. 20 pasos) o con `<meter>`/`<progress>`. |
| **RN-15, lector, por modal** | Tipos de hoy (`lib/modalesCaja.ts`): **campo de código** = Producto rápido y Etiquetas (la lectura llena el campo Código); **consultor** = Precio (llena el campo y consulta); **pesable** = se ignora con error; **ignorar** con sonido de error = todos los demás (Genérico, Fondo, Cliente, Espera, Cancelar, Ajuste, Seña, Movimiento, Proveedor, Declaración, Z, X, Reimprimir, Cajón, Ventas, Informe, Ayuda). No se toca `esDeRafaga`, `crearGuardaRafaga`, `restaurarSiRafaga`, ni el orden audio → mensaje → foco. Si «Código leído» de Producto rápido pasa a texto fijo (§4.9) se rompe el campo de código: debe seguir siendo un `input`. Botones, píldoras y filas nuevas con `tabindex="-1"` y `onmousedown` con `preventDefault` (Fondo fijo ya depende de que tocar el modal no saque el foco del campo, F4 ronda 1 de T-PC1-09). `caracterizacion-modales`, `caracterizacion-rafaga` y `caracterizacion-lectura` tienen que pasar sin cambiar su lógica. |
| **Foco y teclas** | Cada modal maneja `Enter`/`Esc`/`↑ ↓`/`← →` desde `teclado/caja.ts`; la ✕ no debe robar el foco. Alt dentro de los modales usa la instancia local de `crearTeclasVisibles` del marco; no debe tapar `Alt+V` (volver) ni `Alt+1…5`. |
| **Selects** | Las specs usan `selectOption` en Ajuste (Alcance, Modo) y Seña (Tipo). Reemplazarlos por segmentados o píldoras rompe esos selectores y el teclado: quedan `<select>` con estilo nuevo (igual que la cuenta de cobro en T-DIS-03). |
| **Nombre accesible** | Pasar «(Esc)» / «(Enter)» a `<kbd>` ocultos cambia el nombre de botones que usan las specs (§4.22, ~27 usos en ~10 specs); se cambian por constante en `e2e/ayudas.ts`, no la lógica. Mantener los títulos de hoy evita ~35 cambios más. |
| **Altura a 1366×768** | Declaración (680), Cierre Z e Informe (660) y Cliente y PIN (640) casi llenan los 768 px; con lotes de tarjeta, NC por medio o muchos ítems no entran: cuerpo con scroll interno y pie siempre visible. |
| **Componentes compartidos** | `ColaEtiquetas` (Productos), `FiltroPeriodo` (Informe y Ventas), `ResumenCierre` (X y Z): restilarlos cambia más de un lugar; las capturas de Gestión tienen que quedar iguales o el cambio va por prop. |
| **Latencia** | Los modales tienen que pintarse igual de rápido en la PC de entrada (HDD, CPU básica): sin `backdrop-blur`, sombras animadas ni transiciones > 150 ms. Medir `caracterizacion-latencia` antes y después (sobre todo Pesable, Genérico y Cliente, que se abren en plena venta). |
| **Tamaño del JS** | Base: `gzip` 199.718 B al cierre de T-DIS-03 (+0,8 %). Unificar el marco puede **bajar** el tamaño (20 velos y pies repetidos); las funciones nuevas (teclado, PIN aparte, barras) lo suben. Tope por tanda: +5 % sobre la base de T-DIS-04. `ModalConsultarVentas.svelte` (907 líneas) se parte en componentes de presentación sin agregar lógica. |
| **Dinero** | Ninguna cifra nueva sin aprobación (Nuevo total, Ticket promedio, Faltan $300); si entran, en centavos enteros con funciones puras y Vitest, nunca en la plantilla. «Faltan / Sobran» ya sale de `textoDiferencia`. |
