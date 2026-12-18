# Plan de la pantalla — T-PC6-18 (modo frontend)

Base: contrato en `02-plan.md` («Contrato de la API») y entrada de `FRONTEND-PENDIENTE.md`; diseño aprobado en `diseno.md` (18 artboards en `../pos-rediseno/bocetos/T-PC6-18/render/`). Lo ya hecho por T-PC5-03 (modal «Cartel», lote, «Lista de ofertas», errores del pie del modal vía `lib/cartelesModal.ts`) no se toca salvo el tope de copias (artboard `CartelCopiasTope`) si falta.

## Alcance (solo frontend/, sin backend)
1. **Contenido neto en la ficha** (`productos/FormProducto.svelte`, `lib/productosApi.ts`, `lib/formProducto.ts`): `contenido_milesimas` y `unidad_contenido` (`G`|`ML`|null) en el mapeo (camelCase `contenidoMilesimas`, `unidadContenido`) y en el cuerpo de POST/PUT. Tercer campo de la fila Costo · Precio, solo con tipo «Por unidad»; unidad en desplegable (`g` por defecto, `ml`); si se pasa a pesable o precio libre se oculta y se manda vacío (null/null). Cargado a la vista en g/ml enteros (1 = 1 g o 1 ml); vacío = ninguno. Texto de ayuda «Para el precio por kilo del cartel.» (o «por litro» con ml). Error 400 del contrato «El contenido neto no es válido.» se muestra en el campo. Artboards `ProductoContenidoNeto*`.
2. **`Alt+E` «Etiquetas y carteles»** (`components/ModalEtiquetas.svelte`, nuevo `components/carteles/ColaCarteles.svelte`, `lib/cartelesApi.ts`): solo si el rol es DUENO, título «Etiquetas y carteles», segmentado «Etiquetas · N» / «Carteles · N» (modal de 620 de alto); el Cajero ve la cola de etiquetas de siempre, sin pestaña ni título nuevo. Pestaña Carteles: chips «Pendientes · N», «Impresos», «Descartados» (`GET /api/carteles?estado=`), filas con descripción, «N copias · hoy HH:MM», «Reintentar» (`POST /api/carteles/{id}/imprimir`) y «Descartar» (`POST /api/carteles/{id}/descartar`); línea ámbar «Puede haber salido: revisá la impresora.» cuando `puede_haber_salido`; `mensaje` del cartel (impresora sin responder) en la fila; 409 `cartel_desactualizado` («La oferta cambió. Revisá el cartel.») y `oferta_no_imprimible` dejan la fila solo con «Descartar»; vacío «No hay carteles pendientes.»; error «No se pudieron cargar los carteles.»; «✓ Impreso» / «Descartado» en los chips de impresos y descartados. Sin casillas ni pie. Las teclas de `Alt+E` (Enter, Supr, lector) siguen valiendo solo en la pestaña Etiquetas.
3. **Tope de copias** del modal «Cartel»: ya existe (`ContadorCopias.svelte`) y está probado (`e2e/carteles.spec.ts`); sin cambios.

## Reglas
Sin plata calculada en pantalla (las copias y textos vienen del backend). Táctil 44/56 px, sin depender del color (la línea ámbar lleva texto). Atajos: no se agregan teclas (`config/atajos.json` intacto). Offline: la cola es local (el backend no sale a la red al listar). Mensajes en rioplatense, los de `diseno.md`.

## Pruebas (primero)
- Vitest: mapeo y cuerpo de producto (`productosApi.test.ts`, `formProducto.test.ts`: ocultar/vaciar al pasar a pesable, g/ml, contenido sin unidad); `cartelesApi.test.ts` (`cola(estado)`, `reintentar`, `descartar`, errores 409/403); lógica de la fila (`lib/colaCarteles.ts`: botones por estado, texto de copias y hora, línea ámbar).
- Playwright (`e2e/carteles-cola.spec.ts`, `e2e/productos-contenido-neto.spec.ts`): Dueño ve la pestaña y reintenta un cartel pendiente (sale `GS v 0` en la impresora falsa), descarta, ve impresos; Cajero no ve pestañas; ficha guarda 400 g y reaparece, y pasa a pesable lo vacía.
- Escenarios Gherkin: RF-16 no tiene escenario `@PC-6` propio; CP-73 ya cubierto por el backend; se cita RF-16 y RN-21 en las pruebas.

## Cambios de la Parada 1 (Dueño delegado, aplicados)
1. Una prueba nombrada por cada estado de `Alt+E`: Etiquetas, Carteles, SinImpresora (`mensaje` en la fila), Desactualizado y NoImprimible (tras el 409 la fila queda solo con «Descartar»; «La oferta cambió. Revisá el cartel.» por `codigo`), Vacia, Error, Impresos, Descartados.
2. Contenido neto: pruebas de `Ml` (2.250 ml, ayuda «por litro»), `Vacio` (manda null/null) y `Error` (400 «El contenido neto no es válido.» en el campo).
3. Lector (RN-15): con la pestaña Carteles activa, una lectura se ignora con sonido de error y no suma etiquetas; con prueba.
4. 409 `cartel_no_pendiente` al reintentar o descartar: se muestra el mensaje del contrato en la fila y se recarga la lista; con prueba.
5. Hora de la fila: «hoy HH:MM»; otro día «dd/mm HH:MM», hora de Buenos Aires (Impresos y Descartados); probado en `lib/colaCarteles.ts`.
6. Punto 3: sin cambios.

## Comparación y cierre
Capturas lado a lado contra los artboards (rol diseñador, `comparacion.md`); `make test-frontend` por tanda; al cierre `make test`, `make lint` y e2e de las specs afectadas (`specs_afectadas.py`). Riesgo: bajo (pantalla; sin dinero ni backend).

Plan aprobado: sí (Dueño delegado, 2026-12-17, con los 6 cambios de arriba).
