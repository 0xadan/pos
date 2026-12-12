# Rediseño de la interfaz del POS — contexto para Claude Design

> Pegá este documento como primer mensaje en Claude Design y adjuntá la carpeta `capturas/` (índice en `capturas/INDICE.md`).
> Capturas tomadas al cerrar la etapa PC-3 (facturación), con datos de ejemplo. Las pantallas que se agreguen después (PC-4 a PC-6) se diseñan con el sistema que salga de acá.

## 1. Qué te pido

Rediseñá la interfaz de un **sistema de punto de venta (POS)** que ya funciona. No es un producto nuevo: la lógica, los flujos y los textos existen y están probados; lo que cambia es **cómo se ve y cómo se toca**.

Entregables, en este orden:

1. **Sistema de diseño**: paleta (con modo claro; oscuro opcional), tipografía, espaciado, radios, sombras, estados (normal, foco, presionado, deshabilitado, error, éxito, aviso) y componentes base: botón (primario, secundario, peligro, fantasma; tamaños), campo de texto y de importe, selector, casilla, pestañas, tarjeta, modal, aviso (banner y toast), indicador de estado, tabla/lista, insignia, menú de navegación, teclado numérico en pantalla.
2. **La pantalla de Caja** (la más importante: se usa todo el día) y el **modal de cobro** con todos sus pasos.
3. El resto de los modales de caja.
4. Las pantallas de gestión: Productos, Clientes, Compras, Configuración, Cobros recibidos, Facturación pendiente, Consultar ventas, Informe de ventas.

Para cada pantalla: el diseño en los **estados** que muestran las capturas (vacío, cargando, con datos, error, sin conexión) y cómo se ve con el **foco del teclado**.

## 2. El negocio y quién lo usa

- Un **almacén, verdulería y fiambrería** de barrio en Argentina. Reemplaza a StarPOS, un POS comercial que usaban antes.
- **Cajero apurado** con cola de clientes: escanea con lector de códigos de barras, cobra en segundos, da vuelto. Muchas ventas chicas por día.
- **El Dueño**: carga productos y precios, compras, mira informes, configura cuentas de cobro y facturación. Ciertas acciones piden su PIN.
- Idioma: **español rioplatense** (vos, «cobrá», «cargá»). Mensajes cortos, sin jerga técnica. Importes como `$1.250,50` (punto de miles, coma decimal).

## 3. El equipo donde corre (restricción fuerte)

- PC **todo en uno con pantalla táctil**, procesador de entrada, 8 GB de RAM, disco HDD. Linux Mint.
- La app corre en una ventana a pantalla completa (Tauri, un navegador embebido), siempre en primer plano.
- Resolución: **todavía no se sabe la exacta** de la pantalla del local. Las capturas están en **1366×768** y **1920×1080**.
- **Diseño adaptable (responsive)**, obligatorio:
  - Tiene que funcionar bien desde **1280×720** hasta **1920×1080**, incluidas las intermedias (1366×768, 1440×900, 1600×900). Diseñá primero para **1366×768**, que es la más exigente, y mostrá cómo se reacomoda en 1920×1080.
  - En la **caja**, en todas las resoluciones, el **total** y el botón **Cobrar** se ven siempre sin bajar, aunque el ticket tenga muchos productos. Lo único que se desplaza es la lista del ticket.
  - Los modales entran completos en 1366×768 sin bajar; si un contenido es largo, se desplaza solo esa parte y los botones de confirmar y cancelar quedan fijos.
  - Con más espacio (1920×1080) se aprovecha con letra e importes más grandes o un panel lateral extra, no estirando los botones a lo ancho.
  - Más adelante el mismo sistema se usa en **celular y tablet** (fase Android, como PWA). No hace falta diseñarlo ahora, pero los componentes tienen que poder pasar a una columna.
  - Indicá los puntos de corte que uses; se implementan con los de Tailwind (`sm`, `md`, `lg`, `xl`, `2xl`) o con unos propios en `@theme`.
- Se usa con **tres entradas a la vez**: lector de códigos (escribe como un teclado muy rápido), **teclado físico** y **dedo** sobre la pantalla. A veces mouse.

## 4. Reglas que el diseño no puede romper

1. **Todo se puede hacer tocando la pantalla** (decisión ADR 0028). Ninguna función puede quedar solo en un atajo de teclado. Objetivo táctil mínimo: **44×44 px**; para la caja, mejor 56 px o más. Hoy hay botones más chicos (ver sección 8).
2. **Los atajos de teclado se mantienen** como aceleradores, pero **no se muestran siempre** (decisión del Dueño, 2026-12-12: hacen ruido). Al mantener `Alt` o tocar el botón «Teclas» aparecen sobre cada botón y en un panel flotante con las que no tienen botón; `H` abre la ayuda completa. La lista está en la sección 6.
3. **Modos de teclado de la caja**, y tienen que verse siempre:
   - **Escaneo** (por defecto): el campo de código acepta números; las letras son comandos (`A` buscar, `W` cliente…).
   - **Búsqueda**: las letras escriben en el buscador; `Esc` vuelve a Escaneo.
   - **Modal**: hay un modal abierto; las teclas son las del modal.
   Hay un **indicador de modo** visible en la caja; tiene que seguir siéndolo.
4. **Lector de códigos**: una lectura entra al ticket en Escaneo y Búsqueda; en modales con campo de código llena ese campo; en el resto se ignora con un sonido de error. El foco tiene que estar **siempre** en el lugar correcto y verse con claridad.
5. **Sin internet**: nada de fuentes web, CDN ni imágenes remotas. **Fuentes del sistema** (o una fuente incluida en la app, liviana). Íconos en SVG incluidos.
6. **Liviano**: la PC es lenta. Evitar animaciones pesadas, desenfoques (`backdrop-blur`), sombras grandes animadas, imágenes de fondo. Transiciones cortas (≤ 150 ms) o ninguna.
7. **Velocidad visual**: escanear un producto tiene que mostrarse al instante; el **último ítem agregado se destaca** en el ticket.
8. **Dinero legible de lejos**: total, vuelto y restante en tamaño grande y alto contraste. Nunca abreviar importes.
9. **Estados de facturación y cobro** distinguibles sin depender solo del color (texto o ícono además del color).
10. Tecnología: **Svelte 5 + Tailwind CSS 4**. Diseñá con tokens que se puedan pasar a variables de Tailwind (`@theme`). Nada de librerías de componentes externas.

## 5. Inventario de pantallas (lo que existe hoy)

### Caja (pantalla principal)
- **Arriba**: nombre de la pantalla, resumen del turno (quién abrió y cuándo), indicador de conexión con el sistema, indicador de modo de teclado, indicador de tickets en espera, aviso de facturación pendiente, menú hacia las otras pantallas.
- **Centro**: campo **Código** (siempre con foco en Escaneo), multiplicador activo (`3*`), **ticket**: lista de ítems (artículo, cantidad, precio, subtotal), línea seleccionada, último ítem destacado, líneas de AJUSTE (recargo/descuento), SEÑA y ENVASE, cliente asignado, marca **Factura** cuando se pidió con `C`.
- **Pie**: total, unidades, restante (cuando hay un pago parcial), botón **Cobrar**, botones rápidos (seña, envase, buscar).
- **Panel lateral** con pestañas: Más usados, categorías y **genéricos** (productos de precio libre: «Verdura», «Fiambre»…), cobros recibidos.
- **Avisos**: impresora con falla, último ticket, QR pagado o no cobrado, deuda del cliente, tope de facturación cerca, lector.
- **Sin turno abierto**: pantalla de apertura con fondo fijo.

### Modales de la caja
| Modal | Para qué | Tecla |
| :--- | :--- | :--- |
| Cobro | Medios 1 Efectivo, 2 Transferencia, 3 QR, 4 Tarjeta, 5 Fiado; pagos mixtos; billetes rápidos F5–F8 y J (justo); cuenta de cobro; datos del receptor (DNI/CUIT) cuando hay factura; vuelto; confirmar con o sin imprimir | Espacio |
| Espera de QR / Transferencia / Point | Esperando el pago de Mercado Pago, con cancelar y pasar a manual | (dentro del cobro) |
| Pesable | Gramos ↔ importe, precio por kg | (al escanear un pesable) |
| Genérico con importe | Pide el importe de un producto de precio libre | `01`… + Enter |
| Búsqueda de artículos | Resultados por nombre o código | A / M / B |
| Consultor de precio | Ver precio sin sumar al ticket | V |
| Producto rápido | Crear un producto que no existe al escanearlo | (desde el aviso) |
| Asignar cliente | Buscar o crear cliente, ver deuda y límite | W |
| Cobro de cuenta corriente | Cliente paga su deuda, con receptor si corresponde | Alt+W |
| Tickets en espera | Lista y retomar | Q / F3 |
| Ajuste | Recargo o descuento (el descuento pide PIN) | E / D |
| Cancelar ticket | Motivo | F11 |
| Seña / Envase | Cobro de seña o devolución de envase | (botones) |
| Fondo fijo | Apertura del turno | F |
| Movimiento de caja | Retiro, ingreso de valores | R / Alt+I |
| Pago a proveedor | Con alta rápida de proveedor | Y |
| Declaración | Arqueo ciego | F2 |
| Cierre X / Cierre Z | Informe sin cerrar / cierre del turno | X / Z |
| Reimprimir cierre | | F6 |
| Abrir cajón | Pide PIN | G |
| Consultar ventas | Buscar ventas, reimprimir, anular, Nota de Crédito, comprobantes y entrega de la factura | Alt+T |
| Informe de ventas | Por día, medio, producto, rubro | Alt+Z |
| Etiquetas | Cola de etiquetas de góndola | Alt+E |
| Ayuda | Mapa de teclas; las de etapas futuras aparecen deshabilitadas | H |

### Otras pantallas
- **Emparejar**: primera vez en un equipo, pide el PIN del Dueño.
- **Productos**: lista y búsqueda, ficha (códigos, pesable/PLU, categoría y rubro, precio, historial de precios), aumento masivo, rubros y categorías, cola de etiquetas.
- **Clientes**: alta, límite de fiado, movimientos de cuenta corriente, lista de deudores, enviar saldo por WhatsApp.
- **Compras**: proveedores, lista de compras, carga manual de una compra, detalle.
- **Configuración** (secciones): datos del comercio, impresora e impresión, atajos, opciones (feature flags), genéricos, PIN del Dueño, cuentas de cobro y conexión con Mercado Pago, cobros recibidos, **fiscal** (CUITs, datos fiscales, certificados, rubros, tope anual).
- **Cobros recibidos**: transferencias que entraron sin venta: estado, facturar, «No es venta», pausa.
- **Facturación pendiente**: comprobantes que no salieron (sin CAE, rechazados, en conflicto) con sus acciones.

## 6. Teclas (se muestran en botones y en la ayuda `H`)

`Espacio` cobrar · `A` buscar artículo · `M` buscar por nombre · `B` buscar por referencia · `W` cliente · `C` ticket ↔ factura · `G` abrir cajón · `Q` ver espera · `F3` enviar a espera · `E` recargo · `D` descuento · `R` retiro · `Y` pago a proveedor · `F` fondo fijo · `F2` declaración · `X` cierre X · `Z` cierre Z · `F6` reimprimir cierres · `F11` cancelar ticket · `Alt+W` cobro de cuenta · `Alt+E` etiquetas · `Alt+T` consultar ventas · `Alt+Z` informes · `Alt+I` ingreso de valores · `P` reimprimir último · `V` consultar precio · `H` ayuda · `Supr` borrar ítem · `↑ ↓` elegir línea · `Alt+1…5` pestañas del panel · `Esc` / `Alt+V` volver.
En el cobro: `1`–`5` medios, `F5` $1.000, `F6` $2.000, `F7` $10.000, `F8` $20.000, `J` justo, `Enter` confirma sin imprimir, `P` confirma e imprime.
Futuras (se ven deshabilitadas): `U` cambiar usuario (PC-4), `Alt+S` stock (PC-6).

## 7. Cómo se ve hoy

- Tailwind por defecto: fondo `slate-100`, texto `slate-900`, tarjetas blancas y `slate-50`, oscuro `slate-900` para encabezados, `violet` para la acción principal y la factura, `amber` para avisos, `red` para errores, `emerald` para éxito, `sky` para información.
- Fuentes del sistema. Sin íconos (solo texto).
- Funcional pero plano: poca jerarquía visual, mucha información con el mismo peso, botones chicos en algunas zonas.

## 8. Problemas conocidos que el rediseño debería resolver

- **En 1366×768 la caja no entra en la pantalla**: con 4 ítems en el ticket, el botón **Cobrar** y los botones de abajo (seña, envase, cliente, consultar ventas) quedan debajo del borde y hay que bajar (comparar `04-caja-ticket` con `04b-caja-ticket-completa`). El encabezado (título «Caja» y la franja de fondo fijo, apertura, quién abrió) ocupa unos 200 px que el cajero casi no mira.
- El último ítem aparece dos veces: en la franja oscura de arriba y resaltado en la lista.
- Los atajos de la caja están en una línea de texto chico al pie; en el resto de la pantalla se mezclan dentro de los botones con formatos distintos («Cobrar (Espacio)», «Alt+1», «F5 · $1.000»).
- En las pantallas de gestión la navegación es solo «Volver a caja»; no se ve en qué sección se está ni cómo ir a otra.
- Configuración es una sola página muy larga con opciones de etapas futuras mezcladas (deshabilitadas con «desde PC-x»).

- Botones y casillas **menores a 44 px** en la caja y Configuración: «Cambiar medio», «Actualizar», «Ver todos», pestañas, menú, «Ver cobros», «Sonido».
- La caja concentra demasiado en una sola pantalla; falta jerarquía entre lo que se mira siempre (código, ticket, total) y lo ocasional.
- La navegación entre pantallas es poco visible.
- Muchos avisos compiten por el mismo espacio.

## 9. Lo que todavía no existe (para que el sistema lo contemple)

Pantallas futuras que tienen que entrar en el mismo sistema: usuarios Cajero y cambio de usuario, notas para el turno, salud del sistema y backups (PC-4); ofertas con plantillas de imagen, carteles A4, visor para el cliente en una segunda pantalla, analítica y ranking, asistente IA con conversación (PC-5); compras con IA, reposición, agenda de proveedores, stock, tablero de auditoría (PC-6). Más adelante, una **versión para celular** (PWA): el sistema tiene que poder adaptarse a pantalla chica.

## 10. Capturas

Carpeta `capturas/`, nombradas `NN-pantalla-estado-resolución.png`. El índice con qué muestra cada una está en `capturas/INDICE.md`.
