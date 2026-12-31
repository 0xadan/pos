# Piezas base del lienzo «POS desde cero» (T-CERO-01)

Muestra: `make dev` (o `pnpm exec vite`) y `#/muestra-base/s1` … `s4` (solo en desarrollo).

Las pantallas usan estas piezas y los tokens de `app.css`. No sumar estilos en `em` sobre la escala `.caja` (queda solo en `gestion/MarcoGestion`, que todavía le da la letra base a Gestión).

## Medidas: cómo pasar una lámina al código

- La raíz es `clamp(16px, min(1.0417vw, 1.852vh), 20px)`: 16 px a 1366 y 1024, 20 px a 1920 (×1,25).
- Se escribe **el número de la lámina / 16 en rem**, o el paso de Tailwind **px / 4** (36 px → `h-9`, padding 12 → `p-3`, ancho 190 → `w-47.5`). El ×1,25 sale solo. No multiplicar a mano, no `zoom`, no `px` sueltos.

## Tokens (`app.css`)

| Qué | Clases |
|---|---|
| Marca | `azul`, `azul-oscuro`, `azul-encima`, `amarillo` (solo total, precio y sección activa), `amarillo-claro`, `azul-claro` (elegido), `azul-muy-claro` (hover, info) |
| Neutros | `fondo`, `superficie`, `linea`, `linea-renglon`, `borde-control`, `tinta`, `tinta-suave`, `velo` |
| Estados | `listo`, `atencion`, `error` (cada uno con `-fondo` y `-borde`), `apagado`, `info-borde`, `error-contorno`, `error-encima` |
| Menú | `menu-texto`, `menu-linea`, `menu-aviso` |
| Rubros | `rubro-almacen`, `rubro-verduleria`, `rubro-fiambreria`, `rubro-panaderia` |
| Letra | `text-minimo` 12, `detalle` 12,5, `control` 13,5, `texto` 14, `panel` 16, `pantalla` 19, `titular` 22, `cifra` 26, `precio` 32, `n40`, `total` 44, `n54`, `n62`, `n76` |
| Esquinas | `rounded-etiqueta` 4, `rounded-control` 6, `rounded-bloque` 8, `rounded-ventana` 10 |

Sin sombras ni blur. El foco es global (anillo azul; amarillo dentro de `.sobre-azul`): no agregar anillos propios. `sin-aro` solo en un input cuyo recuadro ya marca el foco.

## Teclas

El botón no escribe la tecla: va en `atajo` y aparece al mantener Alt dentro de un contenedor `.con-teclas` (`stores/teclasVisibles`, que `Ventana` ya pone). Las teclas salen de `config/atajos.json`. `Tecla` es para mostrar una tecla siempre.

## Piezas

`?` = opcional. Todas aceptan `class`.

| Pieza | Para | Props |
|---|---|---|
| `Boton` | todo botón o enlace con forma de botón | `variante?` principal / secundario / fantasma / peligro / peligro-lleno / agregar; `tamano?` renglon 28, chico 30, encabezado 34, normal 36, codigo 40, grande 48, cobrar 62; `icono?`, `soloIcono?` + `nombre` (obligatorio), `atajo?`, `ocupado?` (mandando: conserva el color; el texto pasa a «Guardando…»), `sinFoco?`, `href?`, `bind:elemento`, children. Apagado (`disabled`) lo pinta la pieza: gris y borde punteado; el resto son atributos de `<button>` |
| `Campo` | campo con rótulo | `rotulo`, `rotuloOculto?`, `bind:value` (o `value` + `oninput`, controlado), `unidad?`, `error?`, `invalido?`, `ayuda?`, `tamano? 'grande'`, `derecha?`, `bind:elemento`, `junto?`, `final?` (botón pegado al borde derecho), children(`{id, describe}`) para otro control; atributos de `<input>` |
| `CampoCodigo` | código de la caja | `etiqueta?`, `bind:value`, `bind:elemento`, `prefijo?` (snippet), `testidCaja?`; atributos de `<input>` |
| `Buscador` | búsqueda con lupa | `etiqueta`, `bind:value`, `invalido?`, `bind:elemento`; atributos de `<input>` |
| `ListaElegir` | select | `rotulo?` o `etiqueta`, `bind:value`, `opciones? {id,nombre,deshabilitado?}[]` o children `<option>`, `error?`, `onchange?(valor)` |
| `CampoPin` | PIN (un solo campo) | `etiqueta?`, `bind:value`, `bind:elemento`; atributos de `<input>`. Para pedir el PIN usar `VentanaPin` (`stores/ventanaPin`), que ya cuida la ráfaga del lector |
| `FilaBotones` | una entre pocas; filtros | `opciones {id,nombre,icono?,atajo?,deshabilitado?}[]`, `elegido`, `onElegir`, `etiqueta`, `variante?` unida / pildoras / sueltas, `semantica?` radio / pestanas, `estirar?`, `altoCampo?` (al lado de un `Campo`: 34 en lugar de 36), `deshabilitado?`, `testid?` (opciones `{testid}-{id}`), `sinFoco?`, `tabFijo?` |
| `Circulos` | una entre varias, con detalle | `opciones {id,nombre,detalle?,deshabilitado?}[]`, `elegido`, `onElegir`, `rotulo`, `rotuloOculto?`, `horizontal?`, `deshabilitado?`, `testid?` |
| `Casilla` | sí o no | `bind:checked`, `indeterminate?`, `texto?` o children, `etiqueta?` (si no hay texto), `onchange?(marcada)` |
| `Llave` | prender o apagar | `prendida`, `onCambiar(prender)`, `texto`, `textoOculto?`, `palabras?` (['prendida','apagada']), `deshabilitado?`, `testid?`, `tamano?` normal 38×22 / media 34×20 / chica 30×16, `tono?` azul / listo. No cambia sola |
| `Tabla` | tabla con orden y selección | `altoFila?` (px de lámina, 36 por defecto), `columnas {id,titulo,ancho?,derecha?,ordenable?,tituloOculto?}[]` (`tabla.ts`), `filas`, `clave(f)`, snippet `celda(f, columna)`, `etiqueta`, `orden?`, `onOrdenar?`, `elegida?`, `onElegir?`, `seleccion?`, `onSeleccionar?`, `onSeleccionarTodas?`, `nombreFila?`, `vacio?`, `testid?`, `testidFila?` |
| `Lista` + `ItemLista` | lista con ficha al lado | `Lista`: `etiqueta`. `ItemLista`: `titulo`, `detalle?`, `importe?`, `elegido?`, `href?` u `onclick?`, snippets `inicio?` y `fin?`, `testid?` |
| `BloqueFicha` | bloque de una ficha | `titulo`, `acciones?`, children, `testid?` |
| `Panel` | panel blanco | `titulo?` o `etiqueta`, `ficha?` (título grande: ficha de cliente o proveedor), `acciones?`, `pie?`, children, `claseCuerpo?`, `testid?`, `bind:elemento` |
| `Ventana` | ventana modal | `titulo`, `tituloSufijo?`, `onCerrar`, children, `pie?`, `cabeceraExtra?`, `tamano?` (`max-w-115` por defecto = 460; cobro `max-w-195`; en gestión el velo y el centrado son sobre el contenido, a la derecha del menú; en la caja, toda la pantalla), `cabeceraGrande?`, `claseDialogo?`, `claseCuerpo?`, `clasePie?`, `alinearPie?`, `capa? 'encima'`, `escCierra?`, `cuidaFoco?`, `cerrarDeshabilitado?`, `testid?`, `testidCerrar?`, `ariaCerrar?`, `bind:dialogo`. Foco inicial: primer campo o `data-foco-inicial` |
| `VentanaPin` | PIN del Dueño | las de siempre (`pedido`, `onEnviandoChange`, `onTerminar`, `onCancelar`, …); `confirmar()` |
| `PinEnVentana` | PIN del Dueño dentro de una ventana que lo manda en su propio pedido (candado, para qué es, campo y error) | `bind:value`, `bind:elemento`, `texto?`, `error?`, `idError?`, `errorChico?`, `onEnter?`, `onRestaurar?(error)`; atributos de `<input>`. Deshace la ráfaga del lector |
| `Menu` | desplegable | `texto`, `items ItemMenu[]` (`menu.ts`: id, texto, icono?, href?, onElegir?, deshabilitado?, peligro?, detalle?, atajo?, separador?, testid?), `icono?`, `soloIcono?`, `variante?`, `tamano?`, `atajo?`, `alinear?`, `arriba?`, `testid?`, `deshabilitado?`. Como lista de un campo: `disparador` (snippet), `bind:abierto`, `bind:activo`, `idLista`, children (sin opciones); ítems con `nota?` y `marca?` |
| `Aviso` | qué pasó y a dónde ir | `tipo` info / listo / atencion / error / sin-internet / apagado, `titulo?`, `texto?`, children, `accion? {texto,onclick?,href?,testid?}`, `acciones?`, `onCerrar?`, `icono?`, `rol?`, `testid?` |
| `EstadoVacio` | sin datos | `titulo`, `texto?`, `icono?`, `accion?`, `testid?`. Sin recuadro. El título solo va en gris; con texto, ícono o botón, en seminegrita |
| `CampoFecha` | una fecha a mano, «dd/mm/aaaa» | `value` y `alCambiar` en «AAAA-MM-DD» (vacío si está a medias), `mal`, `max?`; el resto, de `Campo` |
| `ErrorCarga` | no se pudo leer: va en lugar de la lista, nunca un cero ni «No hay…» | `mensaje`, `texto?`, `onReintentar`, `ocupado?`, `sinFoco?` (caja), `testid?` (el botón es `{testid}-reintentar`) |
| `Estado` | estado con ícono y palabra | `tono` listo / atencion / error / apagado / info / espera, `texto`, `icono?`, `testid?`, `frase?` (se parte en renglones) |
| `Contador` | «2 nuevos» | `tono?` azul / claro, children |
| `EtiquetaRubro` | cuadrado con letra | `rubro`, `tamano?` 16 / 18 / 20 |
| `EtiquetaModo` | modo del teclado | `modo` escaneo / busqueda / ventana / pausa, `texto?`, `testid?` |
| `Tecla` | tecla escrita | `tecla` |
| `TarjetaNumero` | número grande | `rotulo`, `valor` (ya formateado), `amarilla?`, `tamano?` cifra / precio / total, children (estado), `accion?`, `testid?` |
| `Pestanas` | pestañas | `pestanas {id,nombre,href?,atajo?,testid?}[]`, `elegida`, `onElegir?`, `etiqueta`, `variante?` linea / llena, `sinFoco?`, `testid?`, snippet `extra(id)` |
| `EncabezadoPantalla` | título de cada pantalla | `titulo`, `idTitulo?`, snippets `junto?`, `pestanas?`, `acciones?` (la principal, última), `testid?`. De borde a borde: dentro de `MarcoGestion` usar `class="-mx-3 -mt-3"` |
| `MenuLateral` | menú (solo lo usa `marco/MenuPrincipal`) | `items`, `activa`, `marca`, `avisos?`, `usuario?`, `detalle?`, `pie?` |
| `Icono` | ícono de trazo | `nombre` (`iconos.ts`), `tamano?` (px de lámina, 16), `grosor?` |

## De la lámina a la pieza

- Encabezado de la pantalla con pestañas y botones → `EncabezadoPantalla` + `Pestanas` + `Boton tamano="encabezado"`.
- Lista a la izquierda y ficha a la derecha → `Panel` con `Lista`/`ItemLista`, y `Panel` con `BloqueFicha`.
- Precio o total sobre amarillo → `TarjetaNumero amarilla`.
- Chips de filtro → `FilaBotones variante="pildoras"`. Botones pegados → `variante="unida"`.
- «Más», «Caja y turno» → `Menu`. Recuadro punteado para sumar → `Boton variante="agregar"`.
- Franja de color con texto → `Aviso`. Palabra con ícono en una fila → `Estado`.
- Ícono que falta: sumarlo a `iconos.ts` con el `path` del `.dc.html`.
