# POS en el celular · Paso 3 · Sistema de diseño

> Entregable 3 de `docs/diseno/CONTEXTO-ANDROID.md` (sección 7). Las piezas dibujadas en claro y oscuro están en `03-sistema.html`; los estilos reutilizables, en `sistema.css`; los íconos, en `iconos.js`.
> Dirección aprobada por el Dueño el 2026-12-26: **A · Mostrador de bolsillo, con préstamos de B** (botón principal de 56 px y placa del precio grande cuando hay un solo producto).

## 1. De dónde sale

Es el sistema de la PC (`docs/diseno/desde-cero/SISTEMA.md`) pasado a las piezas de Android (Material 3). Se mantiene: azul `#13315C`, amarillo `#FFC627` solo para el precio que se dice en voz alta, Inter, estados con ícono y palabra, textos en rioplatense. Cambia: hay tema oscuro, todo se toca con el pulgar (48 px como mínimo) y la navegación es la de Android.

Escena que decide claro u oscuro: de día, de pie en la góndola o en el mayorista con luz fuerte → **claro por defecto**. De noche, en casa, mirando cómo fue el día → **oscuro**. La app arranca con el tema del sistema y se cambia en Más › Tema y sonidos.

## 2. Color (roles)

| Rol | Claro | Oscuro | Se usa para |
|---|---|---|---|
| Primario / sobre primario | `#13315C` / `#FFFFFF` | `#A9C7F5` / `#0E2647` | Botón lleno, botón Escanear, íconos de renglón, enlaces |
| Contenedor primario | `#E3ECF8` / `#0E2647` | `#27456F` / `#E8EEF7` | Pestaña activa, renglón elegido, botón tonal, franja «Al día» |
| **Precio** | `#FFC627` / `#0E2647` | igual | **Solo** la placa del precio. Uno por pantalla |
| Precio recién cambiado | `#FFF3C7` | `#4A3A08` | Fondo de un renglón cuyo precio cambió en esta sesión |
| Fondo | `#EEF1F5` | `#0B1626` | Detrás de todo |
| Nivel 1 (panel) | `#FFFFFF` | `#14243B` | Paneles, renglones, campos |
| Nivel 2 (hoja, barras) | `#F6F8FB` | `#1A2E4A` | Hoja, diálogo, barra de abajo, riel |
| Nivel 3 (relleno) | `#E6EAF0` | `#223A5C` | Campo apagado, esqueleto de carga |
| Tinta / tinta suave | `#14202E` / `#4A5766` | `#E8EEF7` / `#A9B6C8` | Texto principal / secundario |
| Línea / línea suave | `#D3DAE3` / `#E6EAF0` | `#2A3D58` / `#223349` | Borde de panel / entre renglones |
| Borde de control | `#74808F` | `#7F92AC` | Campos, casillas, botón con borde (3:1 o más) |
| Listo | `#1B6E3C` · cont. `#E4F3EA` | `#7FD6A0` · cont. `#123A24` | Guardado, impreso, cobrado, subido |
| Atención | `#8A4B00` · cont. `#FCEFD9` | `#FFB95C` · cont. `#3A2A00` | Sin imprimir, por vencer, datos viejos, más caro |
| Error | `#B3261E` · cont. `#FBE9E7` | `#FFB4AB` · cont. `#5C1A14` | Falló, vencido, rechazado, botón de peligro |
| Apagado | `#5B6573` · cont. `#E6EAF0` | `#A9B6C8` · cont. `#1A2E4A` | Sin conexión, dado de baja, función apagada |
| Foco | `#13315C` | `#FFC627` | Anillo de 2 px a 2 px del control; por dentro en los renglones de un panel |

Reglas:

- En oscuro la altura se dice con **tono** (niveles 1 a 3), no con sombra. Solo llevan sombra el botón Escanear y el aviso.
- Un panel se separa con línea **o** con tono, nunca las dos cosas más sombra.
- La barra de arriba es azul en claro; en oscuro es el fondo (un azul lleno de noche encandila).
- Contraste comprobado: todo texto ≥ 4,5:1 (el más justo, apagado sobre blanco, 5,9:1); bordes de control ≥ 3:1.
- El amarillo no es botón, ni aviso, ni pestaña. La única excepción es el globito con el número de avisos sin ver en la barra de arriba y la palabra «Deshacer» del aviso en claro, que es texto sobre fondo oscuro.

## 3. Letra

Inter (embebida, ADR 0076), números tabulares. Tamaños en `rem` para que sigan el tamaño de letra de Android; ninguna caja tiene alto fijo que recorte el texto agrandado.

| Uso | Tamaño / peso | Interletra |
|---|---|---|
| Importe (total del ticket, placa grande) | 40 / 900 | −0,03em |
| Precio (placa) | 32 / 900 | −0,03em |
| Título grande | 22 / 800 | −0,02em |
| Título de pantalla y de hoja | 19 / 800 | −0,01em |
| Texto, botón principal, campo | 16 / 400–800 | 0 |
| Renglón, botón, ficha para elegir | 14 / 600–700 | 0 |
| Rótulo, detalle, barra de abajo, franja | 12 / 600–700 | 0 |

Piso: 12. Los nombres largos se cortan con «…» en una línea dentro de los renglones y se muestran enteros en la ficha.

## 4. Medidas

- **Espacios:** 4, 8, 12, 16, 24, 32. Margen de pantalla: 16.
- **Esquinas:** 8 control, 12 panel y botón, 16 botón Escanear, 28 hoja y diálogo, pastilla para el indicador de la pestaña.
- **Alturas:** toque mínimo 48 con 8 de separación; botón 48; **botón principal 56**; campo 56; renglón 56 como mínimo; barra de arriba 56; barra de abajo 80; botón Escanear 56; franja de estado 28 cuando está al día (solo informa) y 48 cuando hay algo para mirar (se toca).
- **Bordes del sistema:** la barra de arriba suma `env(safe-area-inset-top)`, la de abajo y las hojas `env(safe-area-inset-bottom)`. Con el teclado abierto, el pie de la hoja queda arriba del teclado.
- **Anchos:** hasta 599 px, barra de abajo y una columna. Desde 600 px, riel a la izquierda y lista + ficha lado a lado. El contenido no pasa de 840 px de ancho.

## 5. Piezas

| Pieza | Regla |
|---|---|
| **Barra de arriba** | Título de la pantalla y hasta dos acciones con ícono (con nombre para lectores de pantalla). La flecha hace lo mismo que el gesto Atrás |
| **Franja de estado** | Seis estados: al día · sin conexión · sin conexión con cambios · subiendo · datos viejos · cambio rechazado. Solo los dos últimos van en ámbar. Al día es una línea fina; con algo para mirar crece, se toca y abre «Datos en el celular» |
| **Barra de abajo / riel** | Inicio · Productos · Compras · Imprimir · Más. La activa lleva pastilla y negrita, no solo color |
| **Botón Escanear** | El único flotante. Siempre azul, con ícono y la palabra |
| **Placa del precio** | Rótulo, importe y una línea de detalle. Chica en listas y sobre la cámara; grande en la ficha. Cuando el precio cambia, «sella» (220 ms) |
| **Botones** | Lleno (uno por pantalla u hoja) · tonal · con borde · de texto · peligro (solo para confirmar lo que no se deshace). Estados: normal, presionado, con foco, guardando («Guardando…» con rueda), deshabilitado |
| **Renglón** | Ícono, nombre, un detalle, importe a la derecha. Con casilla cuando se tilda; el tildado tacha el nombre |
| **Campo** | Rótulo arriba siempre visible, 56 px. Importes con `inputmode="decimal"`, alineados a la derecha, sin bloquear pegar. Error: borde rojo, ícono y una frase que dice cómo arreglarlo |
| **Llave** | Con la palabra «Prendido» o «Apagado» al lado |
| **Fichas para elegir** | Filtros de lista y modos de la cámara. 32 de alto a la vista, 48 de toque |
| **Hoja** | Edición corta. Se cierra con Atrás, tocando afuera, bajándola o con la ✕. Botones fijos abajo. No se usa para lo que entra en la misma pantalla |
| **Aviso con «Deshacer»** | Confirma algo ya hecho y reversible. 5 s. Uno a la vez. Nunca es el único lugar donde se lee un error |
| **Diálogo** | Solo lo irreversible o una decisión previa. Título = qué va a pasar; botón = el mismo verbo |
| **Vacío** | Qué falta y cómo empezar, con el botón ahí. Sin dibujos |
| **Cargando** | La silueta de lo que viene, latiendo. Texto «Cargando…» para lectores de pantalla |
| **Sello «Backend futuro»** | Punteado violeta. Solo en las láminas, para marcar lo que hoy no existe |

Fichas con todo a la vista (regla del Dueño): en el celular «a la vista» quiere decir **en la misma pantalla, bajando con el dedo**; no hay «Ver más» ni secciones plegadas.

## 6. Respuesta: sonido, vibración y movimiento

| Momento | Se ve | Suena | Vibra |
|---|---|---|---|
| Lectura buena | Sube la hoja con la placa | Tono corto agudo | 1 toque corto (30 ms) |
| Código que no existe | Hoja «No está cargado» | Tono grave | 2 toques (60 ms) |
| Guardado | Aviso con «Deshacer»; la placa sella | — | 1 toque muy corto (20 ms) |
| Tildar en la lista | Casilla marcada y nombre tachado | — | 1 toque muy corto |
| Venta cobrada | Pantalla «Venta hecha» | Tono de dos notas | 1 toque largo (80 ms) |
| Error | Texto con qué hacer | Tono grave | 2 toques |

- Sonido y vibración se apagan por separado en Más › Tema y sonidos. Nunca son la única señal.
- Movimiento: 150 ms para estados, 250 ms para la hoja, curva de salida `cubic-bezier(.2, 0, 0, 1)`. Solo `transform` y `opacity`. Todo se puede interrumpir. Con «reducir movimiento», nada se desliza: aparece.
- Un solo gesto propio: la placa que sella. No hay animaciones de entrada de pantalla ni adornos.

## 7. Cámara (interfaz sobre el visor)

- Visor a pantalla completa, siempre oscuro (también en tema claro).
- Arriba: cerrar, linterna, «Escribir el código». Abajo: los modos como fichas. En el centro, un marco fino que marca dónde poner el código.
- El resultado no tapa el visor: sube una hoja baja (un tercio de la pantalla) con la placa. El texto sobre la imagen siempre va sobre una banda oscura, nunca suelto.

## 8. Para programar

- Un `h1` por pantalla (el título de la barra), `h2` por hoja o bloque, `main` para el cuerpo, `nav` para la barra de abajo.
- Botones de solo ícono con `aria-label`; íconos decorativos con `aria-hidden`.
- La franja de estado y el aviso son `role="status"` (`aria-live="polite"`).
- `touch-action: manipulation` en toda la app; `overscroll-behavior: contain` en hojas y listas.
- Listas de más de 50 renglones: `content-visibility: auto` o virtualizar.
- Importes y fechas con `Intl.NumberFormat('es-AR')` e `Intl.DateTimeFormat('es-AR')`.
- Sacar `user-scalable=no` de `frontend/index.html`; `theme-color` igual al fondo de cada tema.

## Piezas sumadas con la tanda 2 (aprobadas 2026-12-27)

| Pieza | Clase | Para qué | Reglas |
|---|---|---|---|
| Caja de aviso | `.caja-aviso` + `.aten` `.listo` `.info` `.apagado` | Un aviso que queda en la pantalla (no se va solo): boleta con renglones para revisar, «Esto no registra la venta», «Volvió el sistema» | Título con ícono y una o dos líneas. Lleva `role="status"`. Nunca más de una por pantalla |
| Globo | `.globo.yo` / `.globo.ia` | Conversación con el asistente | El del asistente puede llevar datos (`.dato`) y un botón. Mientras busca, lo dice con palabras |
| Barra para escribir | `.escribir` | Pregunta al asistente | Campo de 48 px, cámara a la izquierda, enviar a la derecha; enviar pasa a «Cancelar» mientras busca |
| Contador | `.contador` | Sumar y restar de a uno (bultos, conteo) | Dos botones de 48 px con nombre; el número en el medio. Si el nombre del renglón no entra, el contador baja a otra línea |
| Vista previa de cartel | `.cartel-prev` | Cómo sale un cartel u oferta antes de imprimir o compartir | Siempre blanco con tinta azul, también en tema oscuro: es papel |

## Vista simple (RF-99) · aprobada por delegación del Dueño el 2026-12-30 (T-AND1-04)

Es un modificador de la raíz, `<div class="app simple">`: cambia los tokens de letra y de alto, y las piezas son las mismas. Láminas en `04f-pantallas.html`.

| Qué | Común | Simple |
|---|---|---|
| Letra: rótulo chico · rótulo · texto · título · título grande · precio · importe | 12 · 14 · 16 · 19 · 22 · 32 · 40 | 14 · 17 · 18 · 22 · 26 · 36 · 44 |
| Alto: botón · botón principal · campo · renglón | 48 · 56 · 56 · 56 | 56 · 64 · 64 · 64 |
| Texto de botones y renglones | Una línea, se corta con «…» | Baja de renglón; nunca se corta |

| Pieza | Clase | Reglas |
|---|---|---|
| Pie fijo | `.pie-simple` | Reemplaza a la barra de abajo. «Volver» a la izquierda e «Inicio» a la derecha, siempre. En el Inicio (`.persona`) muestra quién está y «Cambiar de persona». La barra de arriba no lleva flecha |
| Acción de la pantalla | `.accion-simple` | Un solo botón principal, justo encima del pie |
| Botón grande | `.botones-grandes` > `.boton-grande` | Ícono, palabra y flecha. Con `.llena` se reparten el alto (Inicio). Como opción (`role="radio"`), la elegida lleva fondo, borde y tilde |
| Pregunta y paso | `.pregunta`, `.paso`, `.sobre` | Una pregunta por pantalla; «Paso 2 de 4» arriba; `.sobre` dice de qué producto se habla |
| Antes y ahora | `.antes-ahora` | Los dos importes lado a lado, con sus palabras; el nuevo más grande. Sin amarillo |

