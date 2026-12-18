# T-PC5-03 — Comparación lado a lado (diseñador, trabajo C)

## disenador — T-PC5-03
Veredicto: CAMBIOS REQUERIDOS

Fecha: 2026-12-17 · rama `tarea/T-PC5-03` (071ec3c8) · 1366×768.

- **Referencia:** dibujos Almacén de `../pos-rediseno/almacen/project/` (los 20 estados tienen dibujo; no hizo falta el boceto). Renderizados con `make lienzo LIENZO=../pos-rediseno/almacen`.
- **App:** 15 capturas de `frontend/e2e/carteles.spec.ts` (10/10 en verde) y 5 que la spec no adjunta (`CartelCargando`, `CartelGondola`, `CartelGondolaSinNeto`, `CartelEstante`, `CartelEnCola`), sacadas con una spec aparte, fuera del repo, contra el mismo backend e2e.
- **Pares:** `../pos-rediseno/T-PC5-03/comparacion/ref/` y `app/` (mismo nombre de archivo). Spec de las 5 faltantes: `comparacion/capturas/` (para correrla hace falta un enlace `node_modules` → `frontend/node_modules` en esa carpeta).
- No se repiten las diferencias ya listadas en `03-pantalla.md`. Los datos de ejemplo (títulos, precios, comercio, fechas) no cuentan como diferencia.

## Hallazgos

- [BLOQUEANTE] `frontend/src/lib/cartelesLetras.ts:26` (`instalarLetrasPagina`) — **La vista previa y las miniaturas salen con letra con serifa en todos los moldes**; en el dibujo son de palo seco (nombre, precio, franjas, «100 g», «3 x $2.500»…). Se ve en los 14 estados con molde. Causa comprobada en el backend e2e: la CSP (`default-src 'self'`, sin `style-src`) bloquea el `<style>` que se crea en línea; la consola dice «Applying inline style violates… default-src 'self'», la hoja queda sin reglas y `document.fonts` no tiene ninguna cara `Cartel*` (`comparacion/letras.json`). Con `make dev` (Vite, sin CSP) no se nota. Lo impreso usa las letras incrustadas en el SVG, así que **lo que se ve no es lo que sale**. Consecuencias visibles: precio cortado en la miniatura «Antes y ahora» («2.50»), cinta «LLEVANDO 3» encimada con el nombre, tachado del «Antes» más largo que el texto. Regla: fidelidad al lienzo (skill §2) y plan decisión 1 («nunca una letra del sistema»). Propuesta: cargar las cinco letras con `new FontFace(familia, 'url(...)', { weight, style })` + `document.fonts.add()` (entra en `font-src 'self'`, no toca la CSP) y sumar al e2e una comprobación de que `document.fonts` tiene `CartelSans 700` cargada.
- [IMPORTANTE] `components/carteles/GaleriaModelos.svelte` — En **Góndola** el dibujo pone las miniaturas en **2 columnas** (tarjetas de ~166 px, moldes apaisados legibles); la app usa 3 columnas de ~108 px, como en Mostrador, y las miniaturas quedan a la mitad. Propuesta: 2 columnas cuando el molde es `horizontal80`.
- [IMPORTANTE] `components/carteles/ModalCartel.svelte` (estado cargando) — Dibujo `CartelCargando`: no hay columna «Modelo»; el panel crema ocupa todo el ancho de galería + vista (x 337–1279), con un círculo celeste con «…» en azul y debajo «Cargando…» en negrita ~20 px `tinta`; las cuatro tarjetas de «Dónde va» se ven normales con Mostrador elegido. App: rótulo «MODELO» con la galería vacía, panel solo en la columna derecha, «Cargando…» chico y gris, sin ícono, y las cuatro tarjetas atenuadas.
- [IMPORTANTE] `components/carteles/PieCartel.svelte` / `.boton-primario` — **«Imprimir» apagado**: en el dibujo (`CartelCargando`, `CartelNoExiste`, `CartelError`, `CartelNoImprimible`, `CartelSinPermiso`) es crema (`superficie-2`) con texto `tinta-3`; en la app es verde `marca` lavado con texto blanco.
- [IMPORTANTE] `components/carteles/PieCartel.svelte` — **Tamaño de letra del botón del pie**: dibujo ~20 px negrita («Imprimir» mide 134 px de ancho; «Imprimir 3 carteles», 236 px); app ~18 px (124 px y 215 px). Mismo alto (60 px).
- [IMPORTANTE] `components/ofertas/ListaOfertas.svelte` — **Orden de los botones de la fila**: dibujo `OfertasSeleccion` = «Cartel · Publicar · Editar»; app = «Publicar · Cartel · Editar».
- [IMPORTANTE] `components/ofertas/ListaOfertas.svelte` — **Barra «N elegidas»**: el dibujo no lleva ícono (el texto arranca en el borde, x 289); la app pone el círculo azul «i» delante.
- [IMPORTANTE] `components/ofertas/ListaOfertas.svelte` — **Fila elegida**: en el dibujo solo cambia el fondo (tinte celeste); la app suma una barra azul de 4 px a la izquierda, y la primera fila elegida de la captura (venta cruzada) lleva la barra pero no el tinte.
- [MENOR] `components/carteles/ModalCartel.svelte` — «Por hoja» en Fiambrería: el dibujo `CartelFiambre` muestra «1 · 2 · 4»; la app muestra solo «1 · 2» (la opción desaparece en vez de quedar apagada, como hace «Horizontal»).
- [MENOR] `components/marco/Segmentado.svelte` (uso en el modal) — segmentado «Por hoja» de 56 px de alto; en el dibujo 52 px (las píldoras Vertical/Horizontal bajan 3 px).
- [MENOR] `components/carteles/ContadorCopias.svelte` — botón apagado del contador: dibujo = crema con borde y signo `tinta-3` (`CartelCopiasTope`); app = casi blanco translúcido, sin borde visible.
- [MENOR] `components/ofertas/ListaOfertas.svelte` — casilla y título 9–14 px más a la derecha que en el dibujo (casilla en x 301 contra 292; título en 351 contra 337); filas de 57 px contra 65 px del dibujo.

## Tabla por estado

| Estado | Resultado | Diferencias | Quién |
|---|---|---|---|
| OfertasSeleccion | Diferencia | Orden «Cartel · Publicar · Editar»; ícono «i» de más en la barra; barra azul lateral en las filas elegidas y primera fila sin tinte; casilla/título corridos y filas más bajas | Corregible |
| OfertaGuardada | Igual | Solo lo ya listado («✓ Oferta guardada.») | — |
| CartelMostrador | Diferencia | Letra con serifa en molde y miniaturas; botón del pie con letra más chica; orden de modelos (ver «Para el Dueño») | Corregible (orden: Dueño) |
| CartelImpreso | Diferencia | Ídem Mostrador. Insignia «✓ Impreso» igual | Corregible |
| CartelEnCola | Diferencia | Ídem Mostrador. «! En cola» + «La impresora no responde.» igual | Corregible |
| CartelGondola | Diferencia | Galería en 3 columnas en vez de 2; letra con serifa | Corregible |
| CartelGondolaSinNeto | Diferencia | Ídem Góndola. Sin «Precio por kilo», como el dibujo | Corregible |
| CartelEstante | Diferencia | Letra con serifa. Marco, tarjeta única de modelo y vista iguales. Contenido del modelo: ver «Para el Dueño» | Corregible / Dueño |
| CartelVidriera | Diferencia | Letra con serifa; «Por hoja» 4 px más alto. «Guardar PDF», «Destacar» y píldoras iguales | Corregible |
| CartelFiambre | Diferencia | «100 g» y precio con serifa (en el dibujo solo los nombres la llevan); «Por hoja» sin el «4»; orden de modelos | Corregible (orden: Dueño) |
| CartelLote | Diferencia | Miniaturas con serifa; «Imprimir N carteles» con letra más chica. Lista, rótulo del modelo y Copias iguales | Corregible |
| CartelLista | Diferencia | Letra con serifa. Con una sola oferta la tira queda centrada; no se pudo comparar con 7 ofertas (en el dibujo la tira se sale del panel por arriba y pisa «Copias») | Corregible / a ver con más ofertas |
| CartelCargando | Diferencia | Panel angosto, sin ícono «…», texto chico y gris, rótulo «MODELO» de más, tarjetas atenuadas, «Imprimir» apagado en verde | Corregible |
| CartelNoExiste | Diferencia | Solo «Imprimir» apagado en verde (dibujo: crema). Aviso igual | Corregible |
| CartelError | Diferencia | Ídem NoExiste. Aviso y «Reintentar» iguales | Corregible |
| CartelDesactualizado | Diferencia | Solo letra del molde y del botón. Mensaje del pie igual | Corregible |
| CartelNoImprimible | Diferencia | «Imprimir» apagado en verde; letra del molde. Mensaje igual | Corregible |
| CartelSinPermiso | Diferencia | Ídem NoImprimible | Corregible |
| CartelColaLlena | Diferencia | Solo letra del molde y del botón. Mensaje igual, «Imprimir» prendido | Corregible |
| CartelCopiasTope | Diferencia | «+» apagado más claro y sin borde; letra del molde | Corregible |

## Para el Dueño (no las corrige un dev-frontend sin decisión)

1. **Orden de los modelos.** Dibujo: Precio gigante · Estrella · Antes y ahora · Cinta · De la semana; y en un combo la Fiambrería va primera y elegida. App (orden de `Partes.modelos` del backend): Precio gigante · De la semana · Estrella · Antes y ahora · Cinta; Fiambrería última. Cambia cuál sale elegido por defecto. Recomendado: como el dibujo.
2. **Estante con oferta de precio.** Para cualquier oferta de tipo Precio el único modelo de tira es «Verdulería», con el panel «HOY EN VERDULERÍA»: una yerba sale con ese cartel. El dibujo `CartelEstante` muestra el 2x1; no hay dibujo de una tira de precio para almacén.
3. **Formato de importes y vigencia en los moldes.** Dibujo: «Antes $ 4.500,00», «AHORRÁS $ 500», «Precio por kilo $ 6.500,00», «VÁLIDO DEL 14/12 AL 19/12…». App: «Antes $4.500», «AHORRÁS $500», «Precio por kilo $3.990» (centavos solo si no son cero), «DEL 16/12/2026 AL 22/12/2026…» (sin «Válido», con el año).
4. **«−» apagado con 1 copia.** El dibujo lo muestra prendido en todos los estados; la app lo apaga en 1 (lo pide el plan: topes 1 y 10).
5. **Fondo detrás del modal.** El dibujo es un plano liso; la app deja ver Ofertas oscurecida (es el marco común de los modales).
6. **Fuera de esta tarea:** en las capturas de Ofertas el menú lateral es blanco con el ítem activo negro y los botones primarios («+ Nueva oferta», «Guardar») son negros; el dibujo los tiene en `marca`, con íconos y contadores en el menú. Es el esqueleto de gestión, que espera su pasada a Almacén.

Verificado sin hallazgos: marco del modal (1240 × 700, radio, cabecera, ✕, pie fijo), título «Cartel · …» / «Carteles · N ofertas» / «Lista de ofertas», tarjetas «Dónde va» (medidas, íconos, textos, elegida), rótulos, panel crema de la vista y tamaño del molde en Mostrador, Góndola, Estante y A4, fila «Copias», fila «Destacar», «Guardar PDF», píldoras Vertical/Horizontal, insignias «✓ Impreso» y «! En cola», mensajes de error del pie y avisos de «Esa oferta no existe.» / «Algo falló. Probá de nuevo.» con «Reintentar», cabecera de Ofertas con «Lista de ofertas», botón «Cartel» en la ficha y aviso con «Imprimir cartel».
