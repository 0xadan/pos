# Relevamiento completo del rediseño contra el lienzo (2026-12-14)

Pedido del Dueño al cerrar T-DIS-01 a T-DIS-06. Se compararon 98 pantallas y estados, cada una con la referencia a la izquierda (artboard del lienzo o boceto aprobado) y la app a la derecha, a 1366×768. La caja, el cobro y Productos se compararon también a 1920×1080. Las imágenes y el índice están en `../pos-rediseno/relevamiento/` (`INDICE.md`).

Revisaron cuatro comparadores Fable, uno por grupo. Las diferencias ya aprobadas o declaradas en `docs/tareas/T-DIS-0*/` no se cuentan.

Quedaron fuera las referencias que no son pantallas de la app:
- EstiloA/B/C, descartados;
- Sistema;
- los carteles y etiquetas de oferta, que son de PC-5;
- Impresos e Impresos2, que son papel.

## Resumen

| Grupo | Pantallas | Coinciden | Alta | Media | Baja |
|---|---|---|---|---|---|
| G1 Caja y modales | 20 | 8 | 1 (en 8 pantallas) | 6 | 13 |
| G2 Cobro y cuenta corriente | 23 | 18 | 1 | 2 | 6 |
| G3 Cierres, informes, cobros, pendientes, compras | 28 | 17 | 1 (declarada, sin resolver) | 2 | 8 |
| G4 Productos y configuración | 27 | 16 | 0 | 4 | 6 |

## Alta
1. **Botón de cobros recibidos en la caja** (01–08).
   - El lienzo lo pone al pie del panel de productos: 48 px, «Cobros recibidos sin venta» y una píldora azul «2 nuevos».
   - La app lo muestra como una tarjeta ámbar arriba del panel, de 56 px, que empuja las pestañas 63 px hacia abajo.
   - Figura solo como nota en `T-DIS-02/03-implementacion.md` §6.
   - Archivo: `CajaPC.svelte` ~930–947.
2. **«Nuevo producto» desde Cargar compra** (68). Mete `FormProducto` entero dentro del modal, así que repite el título, muestra «Volver a la compra», agrega Rubro y Margen, no tiene «Calcular…» y deja el pie «Guardar» oculto debajo del scroll. Quedó pendiente en `T-DIS-06/03-b.md` §5. Archivos: `FormCompra.svelte:477` y `FormProducto.svelte`.
3. **Miga de la cuenta del cliente** (43). Suma « · 11 5555-1234» (y el DNI o CUIT), que el lienzo no tiene. Archivo: `ClienteFicha.svelte:45-48`.

## Media
- **Marco de la caja** (01–08):
  - Las 4 acciones del ticket no son iguales (235 / 234 / 235 / 210): corresponde `grid-cols-4` en `CajaAccionesTicket.svelte` y `MenuCaja.svelte`.
  - El panel lateral mide 392 px y debe medir 400 (`CajaPC.svelte:810`, 24.5em → 25em).
- **Tecla `Espacio` del Total**: va a la derecha del monto y no junto al rótulo (03, `CajaTicket.svelte:274`).
- **Último renglón tapado** con la banda de error (06): falta volver a correr al final cuando aparece o desaparece una banda (`CajaTicket.svelte`, `CajaAvisos.svelte`).
- **Menú «Más»**: mide 336 px y debe medir 352 (07, `MenuCaja.svelte`, `w-[22em]`).
- **Menú «Caja y cierres»**: es 18 px más alto, porque a los rótulos les falta `leading-[normal]` (44, `MenuCaja.svelte:161`). Pasa lo mismo con el interlineado del menú Gestión (20).
- **Texto del vuelto** (05): la app dice «Cobrado $11.400» (el total) y el lienzo dice «Cobrado $15.700 en efectivo» (lo recibido). **Lo decide el Dueño.**
- **Paneles previos al cobro con Mercado Pago** (23, 27, 31): el pie tiene 3 botones y el lienzo 2. «Confirmar a mano» iba como enlace o dentro del panel (T-DIS-05, relevamiento 12.5 y 14.6), y el botón verde va sin «✓» y con letra más chica (`CobroPie.svelte`).
- **Cobrar la cuenta desde Clientes** (38): no usa la disposición del artboard CobroCuenta ni la del modal de la caja (37). Le faltan los chips «Con» y el «Vuelto», y la nota va en el cuerpo (`clientes/ModalCobroCuenta.svelte`).
- **✕ de los avisos de Gestión**: mide 49,5 px y debe medir 44, y por eso el aviso queda 6 px más alto (67, 74, 75; `AvisoGestion.svelte:42`, `size-[2.4444em]`).
- **Importes de la ficha de producto**: aparecen sin separador de miles, «$3300» donde va «$3.300» (76, 77; `CampoConUnidad.svelte`, `lib/formProducto.ts`). No está declarado.
- **Teclas en Configuración → Caja y teclas**: llevan otra tipografía (89). Corresponde `font-caja-mono text-[0.9375em] font-semibold` en `Atajos.svelte:129`.
- **«Vigente desde» del tope anual**: es el campo de fecha nativo del navegador y el boceto pide un campo «dd/mm/aaaa» (95, `TopeAnual.svelte:147`).

## Baja (resumen)
- **Caja**:
  - La cabecera mide 1 px menos.
  - La píldora de modo es 7 px más corta.
  - El contador de «En espera» es un círculo y no una píldora, y va en otro orden.
  - El ✕ de la banda de error es más chico.
  - El botón «Más» abierto tiene fondo gris.
- **Teclado del PIN**: falta el recuadro vacío.
- **Ayuda**: las teclas usan `font-mono` y no la pila de `app.css`, así que salen más chicas.
- **Precio**: el campo mide 63 px y debe medir 60.
- **Etiquetas**: la casilla queda 4 px corrida.
- **Cobro**: hay corrimientos de 1 px por la métrica de la fuente, ya declarados.
  - El panel de Point queda alineado arriba, mientras QR y transferencia van centrados.
  - El rótulo «Terminal» aparece sobre una cuenta Manual.
- **Campos de Gestión**:
  - El texto queda 2–3 px a la izquierda: falta el padding nativo del input en `.campo-gestion` y en `Buscador`.
  - El aro de foco crece hacia afuera, y el boceto lo dibuja hacia adentro.
- **Informe**:
  - El ticket promedio sale con centavos.
  - El orden de los medios no es el del Z.
- **Cobros recibidos**:
  - La línea «Op. …» se corta.
  - El vacío tiene 4 px menos entre título y subtítulo.
- **Modales Descartar/Destrabar**: el texto guía queda 2 px más arriba.
- **Proveedores**: hay 10 px entre «Editar» y «Dar de baja», contra 15.
- **Ficha pesable**: la alineación de los importes no es la del boceto.
- **Mercado Pago conectada**: los desplegables miden 44 y el boceto 48.
- **Atajos**:
  - Las filas miden 1 px menos.
  - En Genéricos la columna queda corrida 4 px y el margen dice «30 %».
- **Balanza**: la ayuda queda 8 px más abajo. Los bocetos no coinciden entre sí.
- **Rubros habilitados**: con 7 rubros, el aviso «Marcá al menos un rubro.» queda fuera de la vista (`RubrosCuit.svelte:115`).
- **Menú lateral de Configuración**: queda 1 px más arriba.

## Causas compartidas
- `CajaPC.svelte`, `CajaAccionesTicket.svelte` y `CajaCabecera.svelte`: arreglando estos tres archivos se resuelve lo de 01–08.
- `MenuCaja.svelte`: el ancho de «Más» y los interlineados de Caja y cierres y de Gestión.
- `AvisoGestion.svelte`: el ✕.
- `.campo-gestion`, `Buscador` y el aro de foco de gestión, en `app.css`.
- Las dos pilas de fuente para las teclas: `.con-teclas kbd` frente a `font-mono` en `ModalAyuda.svelte` y `Atajos.svelte`.
- `CobroPie.svelte`: el pie de los paneles previos.
- Dos modales distintos para el mismo artboard CobroCuenta: `ModalCobroCC.svelte` y `clientes/ModalCobroCuenta.svelte`.

## Estados que no se pudieron reproducir
- **«Sin internet» en la caja y en el cobro**: la app no distingue ese estado. Se capturó «Sin conexión con el sistema» y «Mercado Pago no responde». Queda para el tema «Sin internet».
- **Aviso «Llegó una transferencia»** (Main): no existe en la app.
- **Exportar PLU «Listo»**: se simuló.
- **Aumento masivo sin filtros**: la app exige un filtro.
- **Mercado Pago sin conectar**: se capturó sobre la cuenta Manual.
- **Cobros recibidos con una cuenta sin rubro**: no se comparó.

## Decisiones del Dueño (2026-12-14)
1. Se corrigen las diferencias altas y medias. Las bajas se corrigen solo cuando caen en el mismo archivo. Se trabaja en carriles en paralelo, con comparación de Fable y la suite completa al final.
2. El botón de cobros recibidos de la caja va como el diseño: franja al pie del panel de productos, «Cobros recibidos sin venta» y la píldora azul «N nuevos».
3. La caja vacía muestra lo recibido: «Cobrado $15.700 en efectivo · Vuelto $4.300».
4. «Confirmar a mano» pasa a ser un enlace dentro del panel previo, y el pie queda con 2 botones, como el diseño.

## Correcciones
| Carril | Rama | Alcance |
|---|---|---|
| Caja | rel-caja | Decisiones 2 y 3, M1–M5, interlineados de `MenuCaja` y fuente de las teclas; bajas de esos archivos |
| Cobro | rel-cobro | Decisión 4, botón verde, cobro de cuenta en Clientes como el artboard CobroCuenta, panel Point y rótulo «Terminal» |
| Gestión | rel-gestion | Nuevo producto desde la compra, miga del cliente, ✕ de los avisos, miles en la ficha, teclas en Atajos, fecha del tope, padding y foco de los campos, aviso de Rubros; bajas de esos archivos |

## Carril caja
Rama `rel-caja`. Lado a lado nuevos en `../pos-rediseno/relevamiento/correcciones/caja/` (01–08, 14, 16, 20, 44).

Corregido:
- **Decisión 2**: «Cobros recibidos sin venta» es una franja al pie del panel de productos (3 em, `PanelGenericos` con `pie`). Lleva la píldora azul «N nuevos» (`info-fondo`/`info-texto`, `textoCobrosNuevos`), que no se ve sin pendientes. Se mantienen el testid, el comportamiento y el deshabilitado con un modal abierto.
- **Decisión 3**: la tarjeta de la caja vacía muestra el vuelto y «Cobrado $15.700 en efectivo · hh:mm». Lo recibido es `efectivo_recibido_centavos`, que devuelve el backend al cobrar. Si falta el dato, se usa el total más el vuelto (`lib/ultimaVenta.ts`).
  - Mixto con efectivo: «Cobrado $total · recibido $X en efectivo».
  - Sin efectivo: queda «Venta #N cobrada» con el total.
- **M1**: las acciones del ticket son una grilla de 4 columnas iguales; el envoltorio de `MenuCaja` es una celda.
- **M2**: panel lateral de 25 em.
- **M3**: la tecla `Espacio` va a la derecha del monto, después de la flecha.
- **M4**: un `ResizeObserver` vuelve a mostrar la fila elegida, o la última, cuando la lista cambia de alto.
- **M5**: el menú «Más» mide 22 em. Los rótulos y las baldosas de `MenuCaja` usan `leading-[normal]`, así que Caja y cierres y Gestión quedan con la altura del lienzo.
- **Teclas**: `.con-teclas kbd` usa `var(--font-caja-mono)`. En la Ayuda las teclas van con `font-caja-mono`, 13 px y 24 px de alto.
- **Bajas**:
  - Cabecera de 53 px.
  - Píldora de modo: 1,75 em, relleno de 0,65 em y texto de 0,8 em.
  - Contador de En espera: es una píldora y va antes de F3.
  - Ícono ✕ de la banda: 1,75 em. La banda de error mide 3,25 em más el borde.
  - «Más» abierto: sin fondo gris.
  - Teclado del PIN: el hueco es una tecla vacía, solo en la variante `pin`.

No corregido: nada del alcance. Lo que difiere en las capturas viene de los datos y de desvíos ya aprobados: el aviso de transferencia, «Facturación pendiente», los pesables del panel y el menú Gestión con más pantallas.

Specs ajustadas:
- `caja-diseno-estados`: texto de lo recibido, y una prueba nueva del M4.
- `caja-cobro`: $5.000 recibidos.
- `caja-diseno-ticket` y `cobros-recibidos`: «N nuevos» y el nombre accesible.

## Carril cobro (rel-cobro)
Corregido:
- **Decisión 4** (23, 27, 31): «Confirmar a mano» es un enlace dentro del panel previo (`cobro/EnlaceAMano.svelte`, 44 px de alto, sin robar el foco) y el pie queda con «Cobrar con … e imprimir» y el verde. Mismo comportamiento (`confirmar(false, true)`; con Point pide primero los datos de la tarjeta); no tenía tecla. En un mixto cuyo tramo visible no es el de Mercado Pago, el enlace va al pie de la columna del tramo, para que siga a mano.
- **Botón verde** con Mercado Pago: «Cobrar con QR $X ✓» (texto aprobado) con el «✓» y la letra del lienzo (26 px, 60 px de alto), igual que el de efectivo (`CobroPie.svelte`).
- **Panel previo de Point** centrado como QR y transferencia; los campos y el total siguen a todo el ancho. El recuadro (`ResumenMedio`) pasa a 20 px arriba y abajo en todos los medios, para que el enlace entre sin empujar «Identificar cliente».
- **Rótulo «Terminal»** solo si alguna cuenta de la lista cobra con Point; si no, «Cuenta que cobra» (`rotuloCuentaTarjeta` en `lib/tramosCobro.ts`).
- **Cobrar la cuenta desde Clientes** (38) con la disposición de la caja (37) y sus piezas: `TarjetaClienteCC` (sin «Cambiar»: `onCambiar` opcional), `ChipsCC` en «Con», `RecibidoVueltoCC` (nuevo, compartido; el vuelto sale de `vueltoTextoCC`, movido de `ModalCobroCC`) y la nota en el pie. En «Con» va solo el chip Efectivo, con «Para otro medio, usá la caja (Alt+W).» al lado: Gestión cobra solo efectivo (T-DIS-06/03-b) y mostrar Transferencia, QR o Tarjeta deshabilitados sugeriría que se pueden prender ahí. La línea de estado ya no repite el vuelto. La guarda del lector de `Clientes.svelte` (RN-15) no cambia. El modal de la caja no cambia de comportamiento.

Lado a lado nuevos: `../pos-rediseno/relevamiento/correcciones/cobro/lado-{23,27,31,32,37,38}-*.png`.

No corregido: los corrimientos de 1 px por la métrica de la fuente (bajas ya declaradas).

Specs ajustadas: `cobro-medios-diseno` (tarjeta con cuenta Manual: «Cuenta que cobra»), `gestion-diseno-b` (estado sin «Vuelto:», recuadro del vuelto, chip Efectivo y nota en el pie) y `cobro-qr` (enlace dentro del panel, pie sin «Confirmar a mano», verde con «✓» y 26 px). Vitest: `rotuloCuentaTarjeta` y `vueltoTextoCC`.

Ajustes tras la comparación de Fable: el cobro de cuenta de Clientes mide 900 px como el de la caja; «Confirmar a mano» se alcanza con Tab y Enter confirma a mano (sin tecla nueva; e2e `cobro-qr` «teclado»); en mixto queda un solo enlace en el DOM (e2e `cobro-mixto-digital`); `CobroPie` ya no recibe `aMano`; en Clientes el error del servidor se muestra sin borrar la línea de estado. Los 2 chips de la primera captura 37 eran dato de la captura (solo había una cuenta de tarjeta activa); con cuentas de los tres medios salen los 4.
