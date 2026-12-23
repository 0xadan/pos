# Guía de estilo «Almacén»

El Dueño la eligió el 2026-12-16 (ADR 0076). **Reemplaza a «Mostrador» en colores, letra y armado de la caja.** Todo lo que no figura acá (esqueletos de gestión, botones, tablas, avisos, tono de los textos) sigue como en `GUIA-MOSTRADOR.md`.

Dibujos: `../pos-rediseno/almacen/project/*.dc.html` (553 pantallas). Para verlos o compararlos: `make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="Main Cobro"`. El lienzo viejo queda solo como origen.

Lienzo «POS — Todas las pantallas y flujos» (222 pantallas enlazadas como prototipo, https://claude.ai/artifact/37fHgsffidqXYZhx7BAJmX): copia local de la versión vigente (00f4, 2026-12-19, ya programada en el frontend) en `../pos-rediseno/flujos-00f4/project/`; la anterior queda en `../pos-rediseno/flujos/project/`. Se ve igual: `make lienzo LIENZO=../pos-rediseno/flujos-00f4 PANTALLAS="CobroQR"`. Lo que el lienzo dibuja y todavía no tiene backend está en `docs/tareas/BACKEND-PENDIENTE.md`.

## 1. Colores
Se cambian los valores en `@theme` (`frontend/src/app.css`); los nombres no cambian.

| Token | Antes | Ahora |
|---|---|---|
| `fondo` | `#F4F3EF` | `#F3EEE3` |
| `superficie-2` | `#ECEAE4` | `#EDE6D8` |
| `suave` | `#FAF9F6` | `#FAF7F0` |
| `borde` | `#D6D3CB` | `#DCD3C1` |
| `borde-fuerte` | `#C9C5BB` | `#CFC4AE` |
| `tinta` | `#1B1D1F` | `#20251F` |
| `tinta-suave` | `#3A3D40` | `#3B4139` |
| `tinta-2` | `#4A4D51` | `#50564D` |
| `tinta-3` | `#6F7276` | `#656B61` |
| `punto-vacio` | `#8C8B87` | `#868C82` |
| `marca` (nuevo) | — | `#123F33`: cabecera de la caja, menú lateral, botón primario, pestaña activa |

- `cobrar` `#0F7F5C` ya no pinta el botón «Cobrar →» de la caja: el lienzo 00f4 lo cambió a `marca` (`#123F33`). `cobrar` queda para «Volver a la caja» y los botones de confirmar de las esperas y del PIN. `foco`, `info`, `exito`, `aviso` y `error` no cambian.
- `destacado` (amarillo) no se usa más en el último ítem del ticket.

**Rubros** (color / tinte). El color acompaña siempre al nombre, nunca solo.

| Rubro | Color | Tinte |
|---|---|---|
| Fiambrería | `#B94F78` | `#F9E9F0` |
| Panadería | `#A06A1F` | `#F7EDDC` |
| Verdulería | `#6F8222` | `#F0F3DD` |
| Almacén | `#4A6FA5` | `#E8EFF8` |
| Bebidas | `#24808D` | `#E0F1F3` |
| Lácteos | `#7563B0` | `#EEEBF8` |
| Perfumería | `#7B706A` | `#EFECE9` |

Los rubros los crea el Dueño: uno sin color propio usa `superficie-2` y `tinta-2`.

## 2. Letra y formas
- **Inter**, incluida en la app (ADR 0076). Nunca se baja de internet; si falta el archivo, sigue la letra del sistema.
- Radios: modal 20, ticket, botones de producto y Cobrar 16, campos y botones 10 a 12, filtros en píldora.

## 3. Caja
- Cabecera `marca`. A la izquierda código, filtros por rubro y productos en 3 columnas; a la derecha el ticket (34,25em) con el total, Cliente / Factura / En espera / Más, y **Cobrar** abajo.
- **Botón de producto:** tinte del rubro, foto o dibujo, nombre, código y precio. Los pesables llevan precio por kilo y por 100 g.
- **Ticket:** el último ítem va más grande y en negrita (RF-68), sin cartel ni color. El renglón elegido muestra **− cantidad +** (`/sumar` y `/supr`, que ya existen); uno por peso muestra «Quitar».
- **Pagos que no pasaron por la caja:** un solo botón al pie. No hay aviso arriba. Cuando entra un pago se ilumina (borde `foco`, fondo `info`, «N nuevos») y suena según RF-80.
- El botón final del cobro lleva el importe: «Cobrar $23.200».

## 4. Gestión
- Menú lateral en `marca`, con el ítem activo en blanco.
- Informes con una barra fina por fila, proporcional al mayor, siempre junto al número.
- En las listas, el nombre y el importe van en negrita; el resto en `tinta-2`.

## 5. Ofertas para WhatsApp (RF-57, RF-73)
Fondos fuertes (verde, amarillo, crema, bordó), foto grande, precio enorme, «Antes» tachado, «Ahorrás $…» y vigencia. Posteo 1080×1350 y estado 1080×1920. Sin foto, el nombre ocupa su lugar.

## 6. Aprobación
El Dueño aprobó el estilo y las mejoras mirando la galería. Al programar cada pantalla se compara contra su dibujo, como pide `diseno-mostrador`.

## 7. Accesibilidad (todas las pantallas)
Valen para todo dibujo nuevo y para todo lo que se programe. Se aplicaron al lienzo «POS — Todas las pantallas y flujos» el 2026-12-19, después de una auditoría con las pautas de interfaz web de Vercel. En reposo no cambian cómo se ve nada.

- **Foco con teclado.** Todo lo que se toca (botones, links, filtros, filas, selectores) muestra un aro de 3 px a 2 px de separación, con un filete blanco de 2 px entre el aro y el control, para que se vea también sobre la cabecera `marca`. Solo con teclado (`:focus-visible`), nunca al tocar o hacer clic. Los campos no llevan aro: su foco es el borde de 2,5 px + halo de 4 px de `GUIA-MOSTRADOR.md` §Campos. Nunca `outline: none` sin otro foco que lo reemplace.
- **Pendiente de decidir (Dueño): color del foco.** Según el §1 `foco` sigue siendo azul `#1F4FA3` (halo `#C9D8F2`), y así está en `app.css`. El lienzo «Todas las pantallas y flujos» usa verde `marca` `#123F33` con halo `#CFE0D8` en sus campos y en el aro. Mientras no se decida, se programa con el token `foco`, sin escribir el color a mano.
- **Hover.** Botones y links se oscurecen un 5 % al pasar el mouse. Sin cambiar tamaño ni borde.
- **Toque.** Botones, links, etiquetas y campos llevan `touch-action: manipulation`: sin zoom ni demora por doble toque en la pantalla táctil.
- **Etiquetas.** Cada campo tiene su etiqueta visible unida (`<label for>` o el campo dentro del `<label>`). Tocar la etiqueta enfoca el campo. Si no hay etiqueta visible (buscadores, importe grande), `aria-label` con el mismo texto que se ve cerca.
- **Teclado en pantalla según el dato** (`inputmode`), pensado para la pantalla táctil y la fase Android:
  - `numeric`: PIN, DNI, cuotas, lote, cupón, cantidades en días o en gramos.
  - `decimal`: importes en pesos y porcentajes.
  - `tel`: teléfonos.
  - Ninguno: claves que no son PIN (frase del Dueño, tokens, claves de Google o de la IA), códigos de barras y textos.
- **Estados que cambian solos.** Un bloque que cambia sin que el usuario toque nada («Esperando el pago», «Mercado Pago no responde», «Leyendo la boleta», el asistente respondiendo) lleva `role="status"`, para que se anuncie el cambio.
- **Íconos.** Un ícono que acompaña a un texto (lupa del buscador, dibujo de foto vacía) lleva `aria-hidden="true"`. Un botón que es solo un ícono lleva `aria-label` («Cerrar» en la ✕ de los modales).
- **Acción o navegación.** Lo que hace algo (exportar, imprimir, guardar) es un `<button>`, aunque esté en un menú. Lo que lleva a otra pantalla es un `<a href>`. Nunca un `<a>` sin destino ni un `<div>` que se toca.
- **Movimiento.** Toda animación termina bajo `prefers-reduced-motion: reduce` (como el cobro en curso).

## 8. Escala y tamaño por equipo
Decisión del Dueño (2026-12-20), después de la auditoría de densidad. Vive en `frontend/src/app.css` y `frontend/src/lib/densidad.ts`.

- **La letra base mira ancho y alto.** Todo se mide en em sobre `--caja-base`: la letra más grande con la que entra el dibujo de 1366×768 a 16 px, entre 14 px y un tope. En 1280×720 da 15 px. Ya no existe el salto a 20 px desde 1600 px de ancho.
- **Tope por zona.** Caja, cobro y visor: 18 px (una pantalla grande suma columnas de productos, cada botón mide al menos 14 em). Gestión: 16 px (una pantalla grande muestra más filas).
- **Tamaño por equipo**, en Configuración › Local y equipos › «Esta pantalla» (`localStorage`, sin PIN):
  - **Compacto** (por defecto): Gestión a 15 px y piezas compartidas más bajas (fila 40, fila de lista 48, campo 40, botón 40 y 36, buscador 40, píldoras y pestañas 36, título 22; medidas a base 16). La caja no cambia.
  - **Normal**: las medidas del lienzo. Es el que comparan las pruebas de diseño.
  - **Grande**: tope de 20 px en todo, como se veía antes en pantallas grandes.
- Las medidas de Compacto están en un solo bloque de `app.css`; las piezas llevan una marca `g-…`. Una pieza nueva de Gestión se dibuja en Normal y, si es compartida, suma su marca.
- **Informes** (página): vista, período y acciones en una sola barra, sin pie. La ventana de la caja (`Alt+Z`) sigue con su pie.
- **Caja y teclas**: tarjetas en columnas de 18 em como mínimo (3 en 1366×768, 4 en pantallas anchas); una tarjeta larga sigue en la columna de al lado y un renglón nunca se parte.
- **Ticket**: renglón de 56 px como mínimo (3,3 em sobre letra de 17).
- **Carga por pantalla**: cada pantalla de Gestión es un archivo aparte que se baja al abrirla (`components/VistaDiferida.svelte`). No se adelantan: la caja no pierde tiempo mientras se escanea.

## 9. Consistencia de la caja
Decisión del Dueño (2026-12-20).

- **Renglón del ticket:** un solo formato para todo, de alto fijo (3,5 em sobre letra de 17). Elegirlo no cambia su alto ni su forma. El último agregado sigue en negrita y más grande (RF-68).
- **Controles del renglón elegido:** «− cantidad +» en la columna de la cantidad (solo comunes y packs) y un único tacho a la derecha (`quitar-item`, 48 px, sin texto) para todos los tipos.
- **Botones que piden PIN:** candado (`configuracion/Candado.svelte`) y el verbo; « · PIN» va solo en el nombre accesible.
- **Listas vacías:** siempre con `gestion/EstadoVacio.svelte`, y distinguen «todavía no hay» de «no coincide».

## 10. Consistencia de Compras
Decisión del Dueño (2026-12-20): «que sea todo consistente» y sin ventanas redundantes.

- **Vistas hermanas de una pestaña:** siempre con `gestion/SubVistas.svelte` (segmentado de enlaces, arriba a la derecha de la cabecera). Lo usan «A mano | Con foto de la boleta», «Para reponer | Pedidos» y «Por pagar | Pagos cerrados». El título de la página sigue siendo «Compras» y la pestaña queda marcada: no se cambia el `h1` al entrar a una vista hermana.
- **Elecciones de dos opciones que valen para toda la compra:** van en la misma pantalla, como segmentado con sus campos al lado, y se aplican al toque. Así están «Impuestos de la boleta» (`costo/FranjaImpuestos.svelte`) y «Pago» (`compras/PagoDeCompra.svelte`). No se abre un modal para elegir entre dos opciones.
- **Pago de la compra:** por defecto «Ya la pagué». «Queda a pagar» pide «Vence» y avisa «Se anota en la Agenda de pagos.». La pantalla no crea el pago: lo hace el backend junto con la compra (propuesta 0066).
- **Período:** las píldoras de `gestion/Chips.svelte` aceptan `enlace: true` para «Otro rango», que va subrayado y sin borde, igual que en Informes.
- **Nada de «Todavía no está disponible» en Compras:** «Aplicar N precios», «Lo que le comprás», «Pedido mínimo» y «Quedan» ya tienen backend.

## 11. Interacción y estado (toda la interfaz)
Decisión del Dueño (2026-12-20), tras la auditoría de interacción. Lo resuelven las piezas compartidas: una pantalla nueva no lo rehace a mano.

- **Lo que no se deshace, pregunta antes.** Bajas, notas de crédito, desconectar o borrar: confirmación con `marco/MarcoModal.svelte`, la salida segura («Cancelar» / «Volver») a la izquierda y marcada con `data-foco-inicial`, y el verbo a la derecha (`boton-peligro` si destruye). Con PIN: `configuracion/ModalPIN.svelte` recibe `confirmar` (o el tercer argumento de `pedirPin`), porque con el Dueño ya verificado la ventana del PIN no aparece. Confirmaciones simples: `components/ModalConfirmarSimple.svelte`.
- **Foco de los modales (Gestión):** lo cuida `MarcoModal`: foco inicial en `data-foco-inicial` o en el primer campo, Tab no sale del diálogo y al cerrar el foco vuelve a donde estaba. En la caja el foco sigue siendo de `teclado/caja.ts` (RN-15); ahí Enter sobre un botón enfocado activa ese botón (`teclado/botonEnfocado.ts`).
- **Cambios sin guardar:** una ficha se anota con `anotarSinGuardar` (`stores/sinGuardar.svelte.ts`; para formularios, `lib/vigiaCambios.ts`). Salir con cambios muestra «Tenés cambios sin guardar» (`gestion/ModalSinGuardar.svelte`) con «Seguir editando» elegido. Tras guardar, la ficha limpia su marca antes de navegar.
- **Avisos:** siempre `gestion/AvisoGestion.svelte` (en Configuración, `configuracion/Resultado.svelte`). El de éxito se va solo a los 6 s si no tiene un botón adentro; todos llevan ✕. Un solo aviso de acción vigente por pantalla; se limpia al cambiar de filtro o al corregir el campo.
- **Buscadores:** `gestion/Buscador.svelte`, que ya trae la ✕ y Esc para borrar.
- **Listas:** tres estados distintos y con palabras: «Cargando…», «Todavía no hay…» y «No hay … con ese filtro.». Un fallo de carga se muestra como error con «Reintentar», nunca como lista vacía (en la caja, `caja/ErrorCarga.svelte`).
- **Sin backend, no se muestra:** un control que todavía no hace nada se oculta con su bandera en `lib/pendientesGestion.ts` o `lib/pendientesProductos.ts` (y sigue anotado en `docs/tareas/BACKEND-PENDIENTE.md`). No se deja un botón que termina en «Todavía no está disponible».
- **Selectores del marco** (`Pildoras`, `Segmentado`, `PildorasPeriodo`): en Gestión se alcanzan con Tab (`lib/focoZona.svelte.ts`); en la caja no toman el foco.
- **Compras:** «Cargar compra» y «Leer boleta» son subpantallas con su propio título; la regla del título «Compras» de §10 vale para las vistas hermanas de una pestaña.
