# Comparación con el diseño — T-PC6-05 (pantalla)

## disenador (trabajo C) — T-PC6-05
Veredicto: CAMBIOS REQUERIDOS (ronda 1) → ronda 2: IMPORTANTES corregidos

14 pares a 1366×768, 2026-12-18. Dibujos: `../pos-rediseno/T-PC6-05/dibujo/<Nombre>.png` (`make lienzo LIENZO=../pos-rediseno/almacen`). App: `../pos-rediseno/T-PC6-05/app/<Nombre>.png`.
- `ControlPrecios*` (3): `make test-e2e SPEC="e2e/panel-control-diseno.spec.ts"`.
- Las otras 11 **no las saca esa spec**: las saqué con una spec aparte, fuera del repositorio (`../pos-rediseno/T-PC6-05/capturas/nota-opciones.spec.ts`, misma base e2e y candado). Conviene pasarla a `frontend/e2e/panel-control-diseno.spec.ts`.
- Datos: backend e2e (sin foto, sin historial, sin insignias en la barra); no cuentan como diferencia.

## Hallazgos (no deliberados)
- [IMPORTANTE] `ProductoNota`, `ProductoNotaBorrar` — La insignia de la cabecera dice «! Con nota de vencimiento»; el dibujo muestra **el texto de la nota** («! Vence 22/12, queda 1 pieza»). Regla: `diseno.md` decisión 7. Propuesta: mostrar la nota, cortada con «…».
- [IMPORTANTE] `ProductoNota`, `ProductoNotaBorrar` — La insignia va en el renglón del título, a la derecha de «Jamón cocido» (y≈38); en el dibujo va en el renglón de la miga, después de «Productos › Ficha» (y≈64). Regla: decisión 7 («junto a la miga»). Propuesta: moverla al renglón de la miga.
- [IMPORTANTE] `ConfigOpcionesPrecio` y sus 4 estados — Orden de los campos: la app pone «Precio desactualizado» a la derecha de «Plazo de pago del fiado» y baja «Búsqueda: más vendidos» a un renglón propio; el dibujo deja «Búsqueda» a la derecha de «Plazo» y «Precio desactualizado» solo, a la izquierda, en un renglón nuevo. Además la ayuda «Se aplica al instante.» abre un hueco bajo «Plazo» y la tarjeta queda 12 px más alta (termina en y=660 contra 648). Regla: decisión 9 («en una fila nueva»). Propuesta: campo nuevo al final, como el dibujo.
- [MENOR] `ProductoNotaEscribiendo`, `ProductoNotaBorrar`, `ProductoNotaError` — El botón activo («Guardar nota» / «Borrar nota») mide 48 px y queda pegado arriba; el campo mide 52. En el dibujo los dos miden 52 (apagado y «✓ Guardada» sí dan 52 en la app). Propuesta: que el botón ocupe el alto del campo en todos los estados.
- [MENOR] `ControlPrecios`, `ControlPreciosVacia` — «Cambiar días» mide 133×48 con letra más grande; el dibujo, 118×44 (botón chico, guía 3.1). Por eso la tabla empieza 4 px más abajo (y=221 contra 217). Propuesta: botón chico de 44 px.
- [MENOR] `ControlPrecios` — La categoría sale en gris (tinta-2); en el dibujo va en tinta, como el precio. Propuesta: tinta.
- [MENOR] `ControlPrecios` — «Cambiar precio ›» mide 159 px de ancho con letra un punto más chica; en el dibujo, 155 px y la misma letra que «Cambiar días». Propuesta: mismo botón chico.
- [MENOR] `ControlPreciosError` — El aviso mide 52 px (dibujo 54) y «Reintentar» queda 4 px más a la izquierda. Propuesta: mismo relleno que `DeudoresError`.
- [MENOR] `ProductoNotaError` (comportamiento, visto al capturar) — Con 121 caracteres que terminan en espacio el contador dice «121 / 120» en rojo pero no sale el mensaje (el error cuenta sin el espacio). Propuesta: contar igual en los dos lados.

## Diferencias conocidas o preexistentes (no se corrigen acá)
- `ControlPrecios*`: sin pestaña «Auditoría» (llega con T-PC6-06); la pestaña sola ocupa todo el ancho.
- `ProductoNota*`: cabecera y formulario de la ficha preexistentes (botones «Imprimir etiqueta» en vez de «Agregar etiqueta a la cola», «Dar de baja» dentro del formulario y debajo de la nota, campo «Rubro», «+ Agregar código», sin «Sumar impuestos», importes a la izquierda). Por «Dar de baja» la nota no es la última fila.
- `ProductosNota`: el listado preexistente (nombres y precio en negrita, rubro en pastilla, «Más», «Dados de baja», «Filtros»). La línea de la nota coincide: ámbar, negrita, «! …», bajo el nombre, fila de 57 px.
- `ConfigOpcionesPrecioPin`: el teclado del PIN es el preexistente («Para guardar / los cambios» en dos renglones contra «Guardar los cambios» en uno; teclas de 77 px contra 82).
- `ConfigOpcionesPrecio*`: la sub-navegación de la app no muestra «Usuarios» (ajeno a esta tarea).
- Barra lateral: íconos y letra apenas distintos del dibujo en todas las pantallas (preexistente).

Verificado sin hallazgos: textos («Más de 30 días sin cambio», «No hay productos con el precio sin tocar hace más de 30 días.», «No se pudieron cargar los precios.», «Reintentar», «Nota de vencimiento», «26 / 120», «✓ Guardada», «Borrar nota», «✕ La nota de vencimiento puede tener hasta 120 letras.», «Precio desactualizado (días, de 1 a 365)», «Se aplica al instante.», «✕ Tiene que estar entre 1 y 365 días.», «Guardado.», «Guardar · PIN»); columnas, orden y «/ kg» de la tabla; contador en la pestaña; foco azul y borde rojo de los campos; contador rojo en negrita al pasarse; botón apagado sin cambios; ítem «Control» antes de Configuración.

## Ronda 2 (2026-12-18)
Corregidos los 3 IMPORTANTES: la insignia dice el texto de la nota («! <nota>») y va en el renglón de la miga (`insigniaMiga` en `CabeceraGestion`, sin mover las insignias de otras pantallas); «Precio desactualizado» va solo, a la izquierda, en una fila nueva al final; el contador no se pone rojo por espacios sobrantes. Prueba: `productos-nota-vencimiento.spec.ts` fija el texto de la insignia.

## Para el Dueño
- Sin pestaña «Auditoría» hasta T-PC6-06.
- Esc desde la ficha vuelve a Productos, no a Control.
- Cabecera y formulario de la ficha, listado y teclado del PIN son los de antes (no cambian acá).
- «Cambiar días» y «Guardar nota» son unos px más grandes que el dibujo; la categoría sale en gris; el aviso de error mide 2 px menos.
