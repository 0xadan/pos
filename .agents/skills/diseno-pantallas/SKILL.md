---
name: diseno-pantallas
description: Diseño vigente del POS, el lienzo «POS desde cero» (docs/diseno/desde-cero). Qué documento leer, prefijos de las láminas, tokens de frontend/src/app.css, piezas de components/base que hay que reutilizar, cómo pasar medidas al código, reglas que no se rompen, comparación lado a lado y qué hacer sin lámina. Usala en toda tarea que cree o cambie algo visible en frontend/.
---

# Diseño de pantallas: «POS desde cero»

Aprobado por el Dueño el 2026-12-23 y ya programado en `frontend/src`. Vive en `docs/diseno/desde-cero/`. Las láminas son HTML largos: abrí solo la que necesitás; `.ignore` las saca de las búsquedas generales (para buscar adentro, `grep -rl` en `project/`). Se piensa para **mouse y teclado**, no para táctil.

## Qué leer
| Para | Documento |
| :--- | :--- |
| Usar o cambiar una pieza, y pasar medidas al código | `frontend/src/components/base/LEEME.md` (props de cada pieza) |
| Colores, letra, medidas y reglas | `SISTEMA.md`. Si se contradice, vale la última sección, «Después de la crítica formal» |
| Qué lámina cubre un requisito | `RF-PANTALLA.md`. Si nombra una `-1024` o `-1366` que no está, buscá la `-1920` |
| Qué son las marcas «NUEVO» | `FUNCIONES-NUEVAS.md`. Su tabla de estado es del 2026-12-23: confirmá en el código |
| Cómo fue el encargo | `PROMPT-FRONTEND.md`, histórico. Ya no vale su «gana el backend» |
| La lámina | `project/<Lámina>.dc.html` (medidas y textos exactos) y `preview/<Lámina>.png` |

Prefijos: `S1`–`S4` sistema · `C-` caja · `K-` cobro · `Z-` turnos y cierres · `P-` productos, ofertas, etiquetas y carteles · `Q-` compras · `L-` clientes · `I-` Hoy, informes, cobros y facturas · `H-` configuración, asistente y primer arranque · `F-` faltantes (notas de crédito, importador, impuestos y stock). Las `A-` son la dirección elegida, solo de referencia.

## Qué manda
1. Seguridad, PIN, idempotencia, centavos y que el cajero no vea costos ni márgenes: no se tocan por un dibujo.
2. Lo que se aprobó **después** del 2026-12-23 (maestro, `docs/propuestas/`, ADR) le gana a la lámina. Ejemplos: el cobro con varios medios se carga una sola vez (0142), «Se acabó» no va en la caja (0147), no se ofrece deshacer un renglón quitado (0149), y los cambios de 0160 y 0161.
3. La lámina le gana al backend: si falta un dato o una ruta, se programa; no se recorta la pantalla.

## Medidas
Las láminas `-1920` están dibujadas a 1536×864 con `zoom: 1.25`. En el código ese ×1,25 lo da la raíz de `app.css` (20 px a 1920×1080, 16 px a 1366 y 1024). Se escribe **el número de la lámina / 16 en rem**, o el paso de Tailwind **/ 4**: 36 px → `h-9`. No multipliques a mano, no uses `zoom` ni `px` sueltos.

## Tokens (`@theme` en `frontend/src/app.css`)
- **Marca:** `azul`, `azul-oscuro`, `azul-encima`, `amarillo`, `amarillo-claro`, `azul-claro` (elegido), `azul-muy-claro` (mouse encima, avisos).
- **Neutros:** `fondo`, `superficie`, `linea`, `linea-renglon`, `borde-control`, `tinta`, `tinta-suave`, `velo`.
- **Estados:** `listo`, `atencion`, `error` y `apagado`, con `-fondo` y `-borde`. **Rubros:** `rubro-almacen`, `rubro-verduleria`, `rubro-fiambreria`, `rubro-panaderia`.
- **Letra (Inter):** `text-minimo` 12, `detalle` 12,5, `control` 13,5, `texto` 14, `panel` 16, `pantalla` 19, `titular` 22, `cifra` 26, `precio` 32, `n40`, `total` 44, `n54`, `n62`, `n76`.
- **Esquinas:** `rounded-etiqueta` 4, `rounded-control` 6, `rounded-bloque` 8, `rounded-ventana` 10.

## Piezas (`frontend/src/components/base/`)
- **Acciones y campos:** `Boton`, `Campo`, `CampoCodigo`, `CampoPin`, `Buscador`, `ListaElegir`, `FilaBotones`, `Circulos`, `Casilla`, `Llave`, `Menu`.
- **Contenido:** `Panel`, `BloqueFicha`, `Tabla`, `Lista` + `ItemLista`, `TarjetaNumero`, `Pestanas`, `EncabezadoPantalla`.
- **Avisos y estados:** `Aviso`, `Estado`, `EstadoVacio`, `ErrorCampo`, `Cargando`, `Contador`, `EtiquetaRubro`, `EtiquetaModo`, `Tecla`, `Icono` (un ícono nuevo va en `iconos.ts`).
- **Ventanas:** `Ventana`, `VentanaPin`, `PinEnVentana`.
- **Marco:** `components/gestion/MarcoGestion.svelte` en Gestión y `components/marco/MenuPrincipal.svelte` para el menú.

Si una pieza no alcanza, se amplía esa pieza; no se copia. Se ven todas en `make dev`, `#/muestra-base/s1` a `s4`.

## Reglas que no se rompen
- Solo tokens: nada de hex, `text-[13px]` ni colores de Tailwind (`bg-blue-500`). `frontend/diseno/consistencia.test.ts` lo controla.
- Amarillo: un solo importe por pantalla, el que se dice en voz alta, y la sección activa del menú. Nunca en botones ni avisos.
- Un botón principal por pantalla o ventana, más el de crear de cada lista. Lo irreversible confirma con `peligro-lleno`.
- Ningún estado va solo con color: ícono y palabra.
- El foco es global y siempre visible: no agregues anillos. La fila elegida lleva fondo y barra azul; el anillo es solo del foco.
- Fichas con todo a la vista, sin plegables ni «Más datos».
- Toda acción tiene un control visible (ADR 0028). La tecla no se escribe en el botón: va en `atajo` y se ve con `Alt`.
- Sin sombras, desenfoques ni recursos remotos. Transiciones de hasta 150 ms, solo de color y opacidad.
- Tiene que andar a 1920×1080, 1366×768 y 1024×768. En la caja, el total y Cobrar siempre a la vista.
- Lo violeta en cursiva («Nota de diseño · no va en la pantalla») no se muestra, pero los estados que describe se programan.

## Comparar la app con una lámina
1. **Lámina:** `preview/<Lámina>.png` (no va a git; si falta, se regenera) (las `S`, `S1-Tokens-1366.png`…). Para renderizarla de nuevo, desde la raíz del repo: `make lienzo PANTALLAS="C-Venta-1920" SALIDA=<carpeta temporal>`. Sin `PANTALLAS`, lista los nombres.
2. **App:** `make dev` y una captura con Playwright a 1920×1080, en el mismo estado y con datos parecidos. `make capturas-diseno CAPTURAS=<carpeta>` recorre muchas pantallas a 1366×768 y 1920×1080.
3. El rol `disenador` recibe los dos PNG, sin el razonamiento de quien programó, y lista cada diferencia.
4. Cada diferencia se corrige o se anota con su motivo en el registro de la tarea.

`make comparar-capturas` es para antes y después de la app, no para láminas.

## Si no hay lámina
1. Buscala en `RF-PANTALLA.md` y en `project/`: puede ser un estado de otra lámina o una nota violeta.
2. Un cambio chico se arma con las piezas base, copiando la pantalla más parecida, y se avisa.
3. Una pantalla o ventana nueva la dibuja antes el rol `disenador`. **Caja, cobro, ofertas y cierre los aprueba solo el Dueño.**

## Diseños viejos: no usar
Mostrador y Almacén: `docs/diseno/CONTEXTO-CLAUDE-DESIGN.md` (solo sirve por el contexto del negocio) y, en `../pos-rediseno/`, las carpetas `lienzo/`, `almacen/`, `bocetos/` y `flujos*/`. Tampoco `desde-cero/fase1/` (direcciones descartadas). El celular tiene su diseño aparte, en `docs/diseno/android/`.
