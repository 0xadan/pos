# T-PC5-11 — Comparación lado a lado (diseñador, trabajo C)

## disenador — T-PC5-11
Veredicto: CAMBIOS REQUERIDOS

Fecha: 2026-12-17 · rama `tarea/T-PC5-11` (cd6b45aa) · 1366×768.

- **Referencia:** los 15 dibujos Almacén de `../pos-rediseno/almacen/project/` (12 `Sinonimos*` y 3 `ConfigOpcionesBusqueda*`); todos los estados tienen dibujo, no hizo falta el boceto de `bocetos/T-PC5-11`.
- **App:** 15 capturas del build de esta rama (`frontend/dist` de las 21:42, copiado), en el mismo estado y con los mismos datos que cada dibujo. **Sin backend y sin `make test-e2e`** (el candado e2e estaba tomado): el build se sirve con `page.route` de Playwright y la API se responde con datos fijos; no abre puertos ni toca el candado.
- **Pares:** `../pos-rediseno/T-PC5-11/comparacion/ref/` y `app/` (mismo nombre), y `pares/` (dibujo arriba, app abajo, sin la barra lateral). Guiones en `comparacion/capturas/` (`capturar.mjs`, `medir-ref.mjs`; necesitan el enlace `node_modules` → `frontend/node_modules`). Medidas elemento por elemento en `capturas/medidas.json` (app) y `medidas-ref.json` (dibujo).
- **Diferencias deliberadas anotadas antes:** ninguna (`ESTADO.md` y `02-plan.md` no listan ninguna). Lo de abajo es todo corregible salvo lo de «Para el Dueño».
- No cuentan: la letra del dibujo (`Adwaita Sans`) contra Inter de la app, y la barra lateral (ver «Fuera de esta tarea»).

## Hallazgos

- [IMPORTANTE] `frontend/src/components/sinonimos/Sinonimos.svelte:204` — **Rótulo del desplegable.** Con «Una categoría» elegida el dibujo (`SinonimosAltaCategoria`, `SinonimosErrorCategoriaBaja`, `SinonimosErrorNoExiste`) rotula el campo **«CATEGORÍA»**; la app deja «EQUIVALE A». Propuesta: `etiqueta="Categoría"` en ese `CampoGestion`.
- [IMPORTANTE] `Sinonimos.svelte:151` y `:198` — **Flechas ↔ / →.** Dibujo: 22 px, peso 700, centradas en la fila y, en el alta, centradas con el campo (celda de 52 px desde y 679). App: 24 px, peso 400 (se ven finas y chicas), y en el alta la celda mide 78 px desde y 653 (`h-[3.25em]` se calcula sobre los 24 px del propio `span`), así que la flecha queda **13 px más arriba** que el centro del campo. Propuesta: 22 px / 700, y que la celda del alta mida 52 px (alto en `em` sobre un contenedor de 16 px, con el glifo adentro).
- [IMPORTANTE] `Sinonimos.svelte:181-190` — **Segmentado «Otra palabra | Una categoría».** Dibujo: botones de 48 px de alto, ancho mínimo 150, relleno 20, radio 9; el elegido en 700 y el otro en `#3B4139` (`tinta-suave`); conjunto 313×56. App: 46,8 px de alto, relleno 25,5 (154 y 166 px de ancho; conjunto 332×54,8), radio 8,5; **el elegido sale en 600** (la clase lleva `font-semibold` y `font-bold` a la vez y gana la primera) y el no elegido en `tinta-2` (`#50564D`, más claro). Propuesta: `h-[2.8235em]` (48/17), `min-w-[8.8235em]`, `px-[1.1765em]`, `font-bold` solo en el elegido y `text-tinta-suave` en el otro.
- [IMPORTANTE] `frontend/src/components/configuracion/Flags.svelte:252` — **Orden de las casillas de Opciones.** Dibujo (los tres `ConfigOpcionesBusqueda*`): segunda fila = «Integración con Mercado Pago · Terminales de tarjeta: Mercado Pago Point · **Búsqueda tolerante**» (la nueva va última). App: «Integración con Mercado Pago · **Búsqueda tolerante** · Terminales…». Propuesta: mover el bloque de `busqueda` después del de `terminales`.
- [IMPORTANTE] `Sinonimos.svelte:150` y `:152` — **Letra de la fila.** Dibujo: palabra 16 px / 600 y equivalente 16 px / 400. App: palabra 17 px / **700** y equivalente 17 px. La insignia «Categoría» hereda los 17 px y queda en 14,9 px (92×26,5 contra 87×25 del dibujo; todas las demás insignias miden 14). Propuesta: `text-[1em] font-semibold` en la palabra, `text-[1em]` en el equivalente (la insignia vuelve sola a 14 px).
- [IMPORTANTE] `Sinonimos.svelte:224` — **Símbolo del error del alta.** Dibujo (4 estados de error): «✕ Ese sinónimo ya está cargado.»; app: «× …» (signo de multiplicar). En Opciones el error del campo ya sale con «✕», igual al dibujo. Propuesta: usar «✕».
- [IMPORTANTE] `Sinonimos.svelte:145` (`EstadoVacio`) — **Ícono del vacío.** Dibujo `SinonimosVacia`: lupa de 28 px (círculo + mango). App: ícono de renglones (`icono` por defecto `'lista'`). `EstadoVacio` no tiene la lupa: hay que sumarla como opción (`'lupa'`) y usarla acá. Texto, tamaño y posición iguales.
- [MENOR] `Sinonimos.svelte:178` y `:194` — **Medidas del pie de alta.** Dibujo: separación 12 entre el renglón del segmentado y el de los campos, separación 16 entre columnas, borde de arriba `#EDE6D8` (`superficie-2`); pie de 175 px (205 con error). App: 14 y 14, borde `borde` (`#DCD3C1`); pie de 179,8 px (210,8 con error), o sea la lista pierde 5 px. Por la separación de 14, la columna «Equivale a» mide 352 px contra 359 (545 contra 557 con el desplegable). Propuesta: `gap-[0.75em]` en el `form`, `gap-[1em]` en la grilla (y en `COLS_LISTA`, ver abajo) y `border-superficie-2`.
- [MENOR] `Sinonimos.svelte:29-30` — **Grilla de la lista.** Dibujo: `220 · 40 · 1fr · 110 · 112` con separación 16 y cabecera de 41 px. App: `220 · 44 · 1fr · 120 · 104` con separación 14 y cabecera de 40 px. Las columnas caen en el mismo lugar (±2 px); se nota solo en la flecha (2 px a la izquierda). Propuesta: copiar los anchos del dibujo.
- [MENOR] `Sinonimos.svelte:214-217` — **Casilla «En los dos sentidos».** Dibujo: casilla de 24 px y rótulo de 16 px, en x 958. App: casilla de 25,5 px y rótulo de 17 px, en x 949. Propuesta: `text-[1em]` en el `label` (la casilla `size-[1.5em]` queda en 24).
- [MENOR] `Sinonimos.svelte:221` — **Botón «Agregar sinónimo».** Dibujo: 52 px de alto, alineado con los campos (y 679). App: 48,8 px (`h-[3.25em]` sobre los 15 px del botón) y arranca 3 px más abajo. Propuesta: `h-[3.4667em]` (52/15).
- [MENOR] `Sinonimos.svelte:154` — **Cuadradito del rubro.** Dibujo: 10,4 px, radio 3. App: 10,6 px, radio 2,1. Propuesta: `size-[0.65em] rounded-[0.1875em]` con la fila en 16 px.
- [MENOR] `components/gestion/Insignia.svelte` (compartido) — «✓ Activo» mide 75 px en la app y 80 en el dibujo: el tilde de Inter es más angosto y queda pegado a la palabra. No es de esta tarea; pasa en todas las pantallas con insignias.
- [MENOR] `components/gestion/AvisoGestion.svelte` (compartido) — en `SinonimosError` el aviso mide 52 px de alto (dibujo 54) y «Reintentar» queda 4 px más a la izquierda; en `ConfigOpcionesBusquedaReinicio` el círculo «!» y el texto arrancan 4 px más a la derecha. No es de esta tarea.

## Tabla por estado

| Estado | Resultado | Diferencias | Quién |
|---|---|---|---|
| Sinonimos | Diferencia | Flechas finas y chicas; palabra en 17/700; segmentado (peso, color, medidas); casilla y botón del alta; pie 5 px más alto | Corregible |
| SinonimosVacia | Diferencia | Ícono de renglones en vez de lupa; lo del pie de alta | Corregible |
| SinonimosAltaPalabra | Diferencia | Lo de `Sinonimos`. Foco del campo igual (borde azul 2 px + aro celeste) | Corregible |
| SinonimosAltaUnSentido | Diferencia | Lo de `Sinonimos`. Casilla destildada y «→» en el alta, como el dibujo | Corregible |
| SinonimosAltaCategoria | Diferencia | Rótulo «EQUIVALE A» en vez de «CATEGORÍA»; flecha del alta 13 px arriba; segmentado. Sin casilla y desplegable con flechita, como el dibujo | Corregible |
| SinonimosErrorRepetido | Diferencia | «×» en vez de «✕»; lo de `Sinonimos`. Texto, color (14/600 rojo) y ningún campo en rojo: igual | Corregible |
| SinonimosErrorDosPalabras | Diferencia | «×» en vez de «✕». Campo «Equivale a» con borde rojo de 2 px: igual | Corregible |
| SinonimosErrorCategoriaBaja | Diferencia | «×»; rótulo «EQUIVALE A». Desplegable con borde rojo de 2 px: igual | Corregible |
| SinonimosErrorNoExiste | Diferencia | Ídem `ErrorCategoriaBaja` | Corregible |
| SinonimosInactivo | Diferencia | Flechas y tamaño de letra. Fila en `tinta-2`, palabra en 600, «Inactivo» neutra y «Activar»: igual | Corregible |
| SinonimosError | Igual | Solo los 2 px del aviso compartido. Sin tabla ni alta, como el dibujo | — |
| SinonimosApagada | Diferencia | Lo de `Sinonimos`. Aviso ámbar: texto, color, alto (52) y lugar iguales | Corregible |
| ConfigOpcionesBusqueda | Diferencia | Orden de las casillas («Búsqueda tolerante» 5.ª en vez de 6.ª). Campo «Búsqueda: más vendidos (días)»: lugar, tamaño y rótulo iguales | Corregible |
| ConfigOpcionesBusquedaError | Diferencia | Orden de las casillas. Borde rojo de 2 px y «✕ Tiene que estar entre 1 y 365 días.» iguales | Corregible |
| ConfigOpcionesBusquedaReinicio | Diferencia | Orden de las casillas. Aviso «Se aplica al reiniciar el programa.» igual (±4 px del aviso compartido) | Corregible |

## Lo que coincide (medido)
Cabecera (título 28/800, miga, «Volver a la lista» 48 px), tarjeta de la lista (x 272, y 89, 1070 px, radio 12), filas de 57 px con borde `#EDE6D8`, botones de fila 44 px / 14 / 600, insignias (colores y radio 8), campos de 52 px (borde `#CFC4AE`, radio 10), rótulos 13/700 en mayúsculas, colores del error y del foco, y en Opciones los campos de 48 px y la grilla de dos columnas.

## Para el Dueño
Nada que decidir: ninguna diferencia cambia el comportamiento ni un texto aprobado. «CATEGORÍA» como rótulo del desplegable está en el dibujo y en el boceto aprobado; «Equivale a» sigue siendo el rótulo del campo de palabra y el título de la columna.

## Fuera de esta tarea
- Barra lateral: en las capturas no hay contadores (los datos fijos no traen cobros ni ofertas) y falta el ítem «Control»; «Conciliación» sale sin ícono. Es el marco de gestión, no esta pantalla; conviene mirarlo en la comparación del marco.

## No verificado
- 1920×1080 (los dibujos son de 1366×768; no se capturó la app en grande).
- La app contra el backend real: las capturas usan respuestas fijas con los textos del plan. Los mensajes del servidor los cubre `e2e/sinonimos.spec.ts`.
- Estados sin dibujo: error al activar o desactivar (`sinonimos-error-fila`), «Falta la palabra.», «Elegí la categoría.» y sin conexión.
