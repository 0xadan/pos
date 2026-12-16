# Diseño — T-PC6-05 Precios desactualizados y nota de vencimiento

Bocetos en `../pos-rediseno/bocetos/T-PC6-05/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC6-05/render/<Nombre>.png` (1366×768). Generador: `gen/gen.py` + `gen/base.py` (la misma copia que T-PC6-06). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC6-05 PANTALLAS="…"`. **Para aprobar** (nada aprobado todavía).

| Artboard | Estado |
| :--- | :--- |
| `ControlPrecios` · `ControlPreciosVacia` · `ControlPreciosError` | Pestaña «Precios desactualizados · 14» · vacío · no cargó |
| `ProductoNotaVacia` · `ProductoNotaEscribiendo` · `ProductoNota` | Ficha sin nota · escribiendo · guardada (insignia en la cabecera) |
| `ProductoNotaBorrar` · `ProductoNotaError` | Campo vaciado («Borrar nota») · 400 de 121 letras |
| `ProductosNota` | Listado con la nota bajo el nombre |
| `ConfigOpcionesPrecio` · `…Editando` · `…Error` · `…Pin` · `…Guardado` | Opciones con el campo · con foco · fuera de 1–365 · PIN · guardado |

Base: `Conciliacion` (ítem propio en Gestión, segmentado con contador, tabla con botón y flecha por fila), `DeudoresVacia`/`DeudoresError`, `ProductoFoto` (ficha vigente), `Productos`, `ConfigOpcionesBusqueda*` y `OfertaPin`. Guía: 2.1, 3.1 (chico, secundario, deshabilitado), 3.2 (segmentado), 3.4, 3.5 (campo, foco, inválido), 3.7, 3.8, 3.9, 3.10.

## Decisiones
1. **Dónde vive el panel del Dueño:** ítem «Control» en la navegación de Gestión, antes de Configuración, con dos pestañas: «Auditoría» (T-PC6-06, la que abre) y «Precios desactualizados». Motivo: Gestión ya suma un ítem por área del Dueño (`Ofertas`, `Conciliacion`) y se lo oculta al Cajero; las filas llevan a la ficha, que es de Gestión.
2. **Aviso del total:** el contador de la pestaña («Precios desactualizados · 14»), visible al abrir Control. Sin contador en la navegación ni aviso en la caja (el plan no toca `salud/avisos`).
3. **Tabla:** Producto · Categoría · Precio · Sin cambio («45 días», 700) y botón chico «Cambiar precio ›», que abre la ficha del producto. Orden de la API (más viejo primero). Pesables con «/ kg». Sin marca, rubro ni fecha.
4. Sobre la tabla, «Más de 30 días sin cambio» y el chico «Cambiar días», que lleva a Configuración › Opciones. En vacío queda solo el botón (el texto ya lo dice).
5. Con más de 100, «Ver más» al pie como en `AuditoriaVerMas` (no se dibujó). «Cargando» tampoco (es local).
6. **Nota:** última fila del formulario de la ficha, con contador «26 / 120» y su propio botón (la ruta es aparte del `PUT` de producto): «Guardar nota» → «✓ Guardada»; apagado si no hay cambios. Con nota guardada y el campo vacío dice «Borrar nota».
7. **Indicación:** en la ficha, insignia ámbar junto a la miga («! Vence 22/12, queda 1 pieza»); en el listado, segunda línea ámbar bajo el nombre. Siempre con «!», cortada con «…» si no entra.
8. `ProductoNotaError` se dibuja con el formulario desplazado al final (ya desplaza adentro): con el mensaje no entra en 768.
9. **Opciones:** campo «Precio desactualizado (días, de 1 a 365)» en una fila nueva, con la ayuda «Se aplica al instante.». Fuera de rango, el mensaje ya aprobado en T-PC5-11. El 403 de PIN y el 409 usan lo que ya existe (`PinDuenoMalo`, aviso de Configuración).
10. El Cajero no ve «Control» (`AuditoriaCajero` de T-PC6-06) y sí ve y edita la nota.
11. Combinaciones nuevas: insignia en la línea de la miga; campo con botón propio dentro de una ficha.

## Textos del contrato o de la entrada (tal cual)
«La nota de vencimiento puede tener hasta 120 letras.» (contrato) · «No hay productos con el precio sin tocar hace más de 30 días.» (entrada, con punto final) · «Guardado.» y «Guardar · PIN» (app actual).

## Preguntas
1. ¿El ítem se llama «Control»? Ya existe el modal «Informe de control» en «Caja y cierres». Sugerencia: «Control», y más adelante sumar ese informe como tercera pestaña.
2. HU-15 dice «abro el panel y veo» las dos cosas; con pestañas se ve una por vez y el total de la otra. Sugerencia: alcanza.
3. Con 4.000 productos el total puede ser de cientos. ¿Contador también en la navegación? Sugerencia: no.
4. ¿Nota con botón propio o que la guarde el «Guardar» de la ficha? Sugerencia: botón propio.
5. Rótulo del campo: la app hoy dice «Días para precio desactualizado». Sugerencia: el del boceto, con el rango como «Velocidad del lector».
6. «Queda registrado con PIN» lo cubre «Guardar · PIN»; ¿hace falta además un texto? Sugerencia: no.
7. Textos míos, ¿van?: «Más de 30 días sin cambio», «Cambiar días», «Cambiar precio», «Sin cambio», «No se pudieron cargar los precios.», «Guardar nota», «Borrar nota», «✓ Guardada», «Se aplica al instante.», «Guardar los cambios» (PIN).
