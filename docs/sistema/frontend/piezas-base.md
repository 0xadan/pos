# Piezas base y estilos

Qué pieza de `components/base/` usar para cada cosa, y qué controla que todas las pantallas se vean iguales. Leelo
antes de dibujar algo. Las propiedades de cada pieza, los colores y las medidas están en
[LEEME.md](../../../frontend/src/components/base/LEEME.md): no se repiten acá. El dibujo a respetar es el lienzo
(`docs/diseno/desde-cero/`).

## Antes de escribir una pieza nueva

| Necesito | Usar | No confundir con |
| :--- | :--- | :--- |
| Un botón, o un enlace con forma de botón | `Boton` (con `href` es enlace); mientras guarda, `ocupado` y no `disabled` | Un `<button>` propio |
| Escribir un dato | `Campo`, que ya trae rótulo, unidad, ayuda y error | `CampoCodigo` (el de la caja) y `Buscador` (con lupa) |
| Elegir uno entre pocos | `FilaBotones` | `Circulos`, si cada opción lleva un detalle; `ListaElegir`, si son muchas |
| Sí o no dentro de un formulario | `Casilla` | `Llave`, que prende o apaga una función |
| Una ventana encima | `Ventana` | Un `<dialog>` propio: perdería el foco, el `Tab` y, en Gestión, `Esc` |
| «¿Seguro?» antes de algo que no se deshace | `components/ModalConfirmarSimple.svelte` | Una `Ventana` nueva |
| Decir qué pasó | `Aviso` | `Estado`, una palabra con ícono dentro de una fila |
| Error de un campo | La propiedad `error` de `Campo`, o `ErrorCampo` | `Aviso`, que es para toda la pantalla |
| Todavía no hay datos | `EstadoVacio`: el texto centrado, sin recuadro, con el botón para empezar abajo | `Cargando`, que es solo mientras se lee |
| No se pudo leer | `components/base/ErrorCarga.svelte`, en lugar de la lista o la tabla. Nunca un cero ni un «No hay…» | `Aviso` pelado |
| Una fecha a mano | `CampoFecha`: se escribe «dd/mm/aaaa» | El calendario del navegador |
| Una ficha (cliente, proveedor) | `Panel` con `ficha`: título del tamaño del de un producto | |
| Una lista con columnas | `Tabla` | `Lista` con `ItemLista`, para lista a la izquierda y ficha a la derecha |
| El título de una pantalla | `EncabezadoPantalla`, con `Pestanas` adentro | |
| Un número grande | `TarjetaNumero`; en informes, `components/control/Tarjeta.svelte` | |
| Pedir el PIN | Nunca un campo suelto: ver [el PIN en la pantalla](gestion-comun.md#el-pin) | |

`Ventana` la usan más de 100 archivos y `Boton` más de 200. Un cambio ahí se ve en toda la app: revisá la caja, el
cobro y una pantalla de Gestión antes de darlo por bueno.

`#/muestra-base`, solo con `make dev`, muestra casi todas.

## Cómo se evita que cada pantalla sea distinta

- **Tokens.** Colores, tamaños de letra y esquinas tienen nombre en `app.css`. Se usa el nombre (`text-control`,
  `bg-azul-claro`), nunca el valor.
- **La medida de la lámina se escribe en `rem`.** La raíz crece sola con la pantalla: 16 px en 1366 y 20 px en 1920.
- **El control.** `frontend/diseno/consistencia.test.ts` busca colores crudos, letra en píxeles, desenfoques y
  animaciones largas en los archivos `.svelte`; una clase armada en un `.ts` no la ve. Lo que ya estaba mal figura en la
  `DEUDA_CONOCIDA` de algunas pruebas; si corregís uno, hay que sacarlo de ahí o falla. Así la lista solo se achica.
- **Comparar contra el lienzo.** `make capturas-diseno` saca capturas de la app y `make lienzo` pasa las láminas a
  imagen, para mirarlas lado a lado. `make comparar-capturas` compara capturas de antes y después de un cambio. No
  corren con las pruebas.

## La zona cambia el tamaño

`App.svelte` pone `data-zona` en `<html>`. Lo medido en `rem`, como las piezas base, es igual en las dos zonas. Lo medido
en `em` no: en Gestión parte de `--caja-base` (de 14 a 15 px, en `app.css`), que solo rige dentro de la clase `.caja`, y
hoy la pone únicamente `MarcoGestion`. Una pieza en `em` hay que mirarla en las dos.

En Gestión, `Ventana` se centra sobre el contenido y deja el menú a la vista. Para eso busca el menú por su
`data-testid`; si cambia ese nombre, las ventanas se corren.

## Trampas

- **Las teclas no van en el texto del botón.** Van en `atajo` y se ven al mantener `Alt`, pero solo
  en la caja y adentro de una `Ventana`: son las que ponen la clase `con-teclas`.
- **El foco ya está resuelto**, con un anillo igual para todos. `sin-aro` es solo para un campo cuyo recuadro ya lo
  marca.
- **El amarillo es del total, el precio y la sección activa.** Para llamar la atención sobre otra cosa hay otros tonos.
- **Un `style="…"` fijo en el HTML no anda.** Lo bloquea la política de seguridad de la página (CSP, en
  `backend/internal/shared/web/web.go`). Usá clases; para un ancho que depende de un dato, `lib/barras.ts` o
  `style:width`.
- **Las imágenes de vista previa van como `data:`.** La misma política no deja usar `blob:` en una imagen (para
  descargar sí se usa).
- **`Ventana` lleva su propia cuenta de «teclas a la vista».** Una ventana hecha a mano no las mostraría.

## Dónde tocar

| Cambio | Dónde |
| :--- | :--- |
| Un color, la letra, una esquina | `app.css` |
| Un ícono | `components/base/iconos.ts`, con el trazo de la lámina |
| Cómo se ve o se cierra una ventana | `components/base/Ventana.svelte`; en la caja, `Esc` lo resuelve `teclado/caja.ts` |
| El menú de la izquierda | Qué muestra, `components/marco/MenuPrincipal.svelte` y `lib/gestion.ts`; el dibujo, `components/base/MenuLateral.svelte` |
| Qué se permite por fuera de los tokens | `frontend/diseno/consistencia.test.ts` |

## Pruebas que lo cuidan

- `frontend/diseno/consistencia.test.ts` y `components/base/piezasEstado.test.ts`.
- `frontend/e2e/`: `marco-modal.spec.ts` (la ventana del PIN en la caja), `densidad.spec.ts` (tamaños por zona) y las
  `*-diseno*.spec.ts`.
