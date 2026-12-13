# Plan — T-DIS-02 Aplicar el diseño Mostrador a la caja y el ticket

Estado: **borrador (a aprobar por el Dueño)**. Depende de las respuestas a las preguntas del final (las tandas 0 y 1 no dependen de ellas).

## Resumen (lo que ve el Dueño)
La pantalla de caja pasa al diseño «Mostrador»: cabecera mínima con menús «Caja y cierres» y «Gestión», campo de código grande, ticket con el último ítem resaltado, el **Total como botón de cobrar**, acciones Cliente / Factura / En espera / Más, panel lateral de productos rápidos, y los atajos ocultos hasta mantener Alt o tocar «Teclas». No cambia ninguna regla, ningún modal ni el cobro. Se hace en 4 tandas, cada una un commit con `make test`, `make lint` y `make test-e2e` en verde y capturas antes/después.

## Reglas de todas las tandas
- **Solo presentación**: no se tocan `stores/`, `lib/`, `teclado/` (salvo el store nuevo de teclas visibles) ni backend. Mismos `data-testid`, mismo texto de los mensajes, mismo orden de oyentes y de efectos (audio → mensaje → foco).
- `bind:this` del campo Código, `alTeclear` de `window` y los `{#if modal}` quedan en `CajaPC.svelte`. Los componentes nuevos reciben props y callbacks; nunca mutan props.
- Tope de ~600 líneas de `<script>` por archivo; sin dependencias nuevas; nada de `backdrop-blur` ni transiciones > 150 ms.
- Todo lo que hoy se hace se sigue pudiendo hacer **con el dedo**: si un botón sale de la pantalla, tiene que estar en un menú (ADR 0028).
- Ideas fuera de alcance → `docs/ideas.md`.

## Tandas

**Tanda 0 — tokens, fuentes y base (sin cambio visible).** `frontend/src/app.css`: `@theme` con colores, fuentes, texto y radios (`01-analisis.md` §5), `:focus-visible` global, utilidades `.sin-teclas/.con-teclas`, variable de escala de la caja. Ningún componente los usa todavía. Línea base: `make capturas-diseno` dos veces (`antes-1`, `antes-2`) en `../pos-rediseno/t-dis-02/` y latencia de escaneo. Criterio: `make comparar-capturas` de la herramienta de T-DIS-01 sin diferencias (salvo, si se acepta, el cambio de pila de fuentes: se compara y se anota). Estimación: **media sesión**.

**Tanda 1 — cabecera, resumen del turno y teclas visibles.**
| Archivo | Cambio |
| :--- | :--- |
| `components/caja/CajaCabecera.svelte` | Marcado nuevo (3,25 em, título + modo, avisos de red/facturación, Teclas, menús) |
| `components/IndicadorModo.svelte`, `IndicadorConexion.svelte`, `IndicadorFacturacion.svelte` | Restyle; mismos `data-testid` y textos que las specs esperan |
| `components/caja/MenuCaja.svelte` (nuevo) | Menú de grupos de botones reutilizable (Gestión, Caja y cierres, Más); sin tomar foco (`tabindex=-1`, `onmousedown preventDefault`); cierra con `Esc`/toque afuera y devuelve el foco a Código |
| `stores/teclasVisibles.svelte.ts` (+ Vitest), `components/caja/PanelTeclas.svelte` (nuevo) | Alt mantenido o botón → teclas amarillas y panel con las acciones sin botón; se apaga al soltar Alt, `blur` de la ventana y al abrir un modal |
| `components/caja/CajaResumenTurno.svelte` | Según respuesta (pregunta 1): chip en cabecera o sección de «Caja y cierres» |
| `views/CajaPC.svelte` | Contenedor `h-screen` flex columna, quita título «Caja» grande y `max-w`; mantiene `<h1>Caja</h1>` (la spec lo busca) |
Estimación: **1 sesión** (la más delicada por foco y Alt).

**Tanda 2 — ticket y acciones.**
| Archivo | Cambio |
| :--- | :--- |
| `components/caja/CajaTicket.svelte` | Lista de 3 columnas con `column-reverse`, fila del último, fila seleccionada, botón quitar, pesables 3xl, cabecera «N artículos · kg»; fuera la franja oscura; Total = botón Cobrar (`boton-cobrar`, `ticket-total`, «Falta cobrar», `contador-unidades` se conservan) |
| `components/caja/CajaAccionesTicket.svelte` | Barra Cliente / Factura / En espera / Más; Seña, Envase, Devolver y Cobro de cuenta dentro de «Más» o «Caja y cierres» (pregunta 3) |
| `components/PanelBusqueda.svelte` | Lista de resultados flotante bajo el campo |
| `components/PanelGenericos.svelte` | Restyle de pestañas y tarjetas, 2/3 columnas por ancho |
| Campo Código en `CajaPC.svelte` | Clases nuevas, multiplicador `3×` a la izquierda, botón «Buscar» con ícono |
Estimación: **1 a 1,5 sesiones** (la mitad de los selectores de las specs cae acá).

**Tanda 3 — estados vacío, sin turno, sin red, error y avisos.**
| Archivo | Cambio |
| :--- | :--- |
| `components/caja/CajaAvisos.svelte` (nuevo) | Una banda con prioridad (error de código > impresora > QR > tope > reimpresión > informativos); conserva los `data-testid` y los textos |
| `CajaTicket.svelte` (estado vacío) | Tarjeta de vuelto de la última venta (`aviso-ultima-venta` dentro) |
| `CajaSinTurno.svelte`, apertura | Restyle con tokens (el diseño no lo dibuja) |
| `IndicadorConexion.svelte` | Estados «conectando», «sin conexión con el sistema» y (si se aprueba) «sin internet» |
| Cobros recibidos | Botón con contador que abre lo que hoy es el panel (pregunta 5) |
Estimación: **1 sesión**.

**Total: 3,5 a 4 sesiones** (una tarea de «una sesión» del CLAUDE.md es la tanda 1 + tanda 0). Cada tanda deja la caja usable y commiteada.

## Pruebas

- **Los 8 `caracterizacion-*.spec.ts` verifican comportamiento y no deben cambiar su lógica.** Solo selectores, y con este orden de preferencia: (1) mantener el `data-testid` en el elemento nuevo → cero cambios; (2) si el texto visible cambia, actualizar la constante en `caracterizacion-ayudas.ts` / `ayudas.ts`, **no** la spec. Previsto: `ayudas.ts` (`TXT_CONECTADO`, `resumen-turno`) y `caracterizacion-ayudas.ts` según preguntas 1 y 4; `caracterizacion-modales` (`Ese código no existe.`, `btn-rapido-sena`) en tanda 2/3; `caracterizacion-atajos` (`getByRole('tab')`, foco de Código) solo si cambia el rol de las pestañas. Las otras 6 (`cobro-errores`, `dedupe-qr`, `devolucion-errores`, `latencia`, `lectura`, `rafaga`) deberían pasar sin tocarlas (solo usan ayudas).
- **Specs viejas de caja** (`caja-ticket`, `caja-pesables`, `caja-espera`, `caja-busqueda`, `caja-modos`, `caja-cierre`, `caja-clientes`, `caja-apertura`, `caja-cobro`, `caja-impresora`, `ajustes-devoluciones`, `informe-ventas`): cambian selectores (`ticket-lista`, `item-destacado`, `pie-caja`, `indicador-espera`, `contador-unidades`, nombres de botones «Cobrar (Espacio)», «Asignar cliente (W)»…). Cada cambio se justifica en `03-implementacion.md`; no se cambia ningún valor esperado de negocio.
- **Vitest nuevo**: `teclasVisibles` (Alt, blur, modal), prioridad de avisos, selector de columnas.
- **Pruebas nuevas e2e** (una spec `caja-diseno.spec.ts`): Total y Cobrar visibles sin scroll con 30 ítems a 1366×768 y 1920×1080; foco de Código tras abrir/cerrar cada menú; mantener Alt muestra las teclas y soltar las oculta sin romper Alt+1…5, Alt+W, Alt+T; pesable con 3xl no desborda; todo botón de la caja ≥ 44 px (≥ 56 en acciones).
- **Capturas** (`make capturas-diseno`, `../pos-rediseno/t-dis-02/antes` y `/despues-tN`): 03, 04, 04b/c/d, 05, 27, 29, 19 y las de pesables, en 1366×768 y 1920×1080 (+1440×900 y 1280×720 a mano). Se comparan a ojo contra `Main` / `Caja1920` del lienzo; las demás pantallas (gestión, modales) se verifican con `comparar-capturas` para confirmar que **no cambiaron**.
- `make test`, `make lint`, `make test-e2e` en cada tanda; latencia de escaneo (`caracterizacion-latencia`) igual o mejor que la línea base; peso `gzip` del JS sin crecer > 5 %.

## Criterio de aceptación
1. La caja se ve como `Main` (1366×768) y `Caja1920` (1920×1080) en sus 7 estados, salvo las diferencias que el Dueño apruebe en las preguntas.
2. **Total y Cobrar visibles sin bajar** con cualquier cantidad de ítems; solo se desplaza la lista.
3. Todas las acciones de hoy siguen alcanzables con mouse/táctil (ADR 0028) y con sus atajos (RN-15); atajos ocultos y visibles con Alt o «Teclas».
4. El foco vuelve siempre al campo Código; el lector funciona igual (RN-15) y no suma ráfaga por los menús.
5. Pesables con nombre y gramos en `text-3xl` (pedido del Dueño).
6. Modo de teclado visible siempre; estados de factura y avisos con texto además del color.
7. Funciona offline (sin fuentes ni imágenes remotas); sin `backdrop-blur`; dinero en centavos y `formatearPantalla` sin cambios.
8. Las 8 `caracterizacion-*.spec.ts` pasan con cambios solo de selector justificados; las demás pantallas no cambian (capturas idénticas).
9. `CHANGELOG.md` y la ayuda `H` actualizados (la ayuda explica Alt/Teclas); sin tocar el documento maestro.

## Qué NO se hace en esta tarea
Modales (cobro, pesable, búsqueda, cliente, cierre, ajuste, consultar ventas, etc.), el modal de cobro y sus pasos, pantallas de gestión (Productos, Clientes, Compras, Configuración, Cobros recibidos, Facturación pendiente, Informe), Emparejar, teclado numérico en pantalla, visor de cliente, ofertas/etiquetas/carteles, y cualquier cambio de backend, API, reglas o `config/atajos.json`. Tampoco se agrega detección de «sin internet» en el backend ni se escriben textos operativos nuevos sin aprobación.

## PREGUNTAS PARA EL DUEÑO
1. **Resumen del turno** (fondo fijo, hora de apertura, quién abrió, nombre de la pantalla): el diseño no lo dibuja. ¿Lo dejamos en la cabecera como un dato chico («Abrió Dueño · 00:54»), dentro del menú «Caja y cierres», o lo sacamos de la caja?
2. **Pesables:** ¿mantenemos el nombre y los gramos grandes (como pidió) aunque el resto de las filas del diseño sean más chicas? (Propuesta: sí, solo para pesables.)
3. **Seña, Envase y Devolver seña/envase:** el diseño no los dibuja. ¿Los ponemos en el menú «Más» junto a Recargo, Descuento y Cancelar ticket?
4. **Estado de la conexión:** hoy dice «Conectado» siempre. El diseño solo avisa cuando falla («Sin internet»). ¿Aceptás que no diga nada cuando todo anda bien? Y «Sin internet» es una señal nueva (hoy solo sabemos si falla el sistema local): ¿la agregamos en otra tarea o mostramos solo «Sin conexión con el sistema»?
5. **Cobros recibidos sin venta:** el diseño lo reduce a un botón con contador. ¿Ese botón abre la lista (y las acciones «Facturar», «No es venta») en una ventana? ¿O queda el panel de hoy debajo de los productos rápidos?
6. **Etiqueta MODAL y nombres de botones:** el sistema de diseño define MODAL pero tu decisión fue no mostrarla. ¿La sacamos del todo (en un modal abierto se ve el modal y ya) o la dejamos mientras haya una ventana abierta? Y el diseño quita el «(Espacio)», «(W)», etc. de los botones: ¿ok que solo se vean con Alt o con «Teclas»?
