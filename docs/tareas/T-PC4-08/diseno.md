# Diseño — T-PC4-08 Notas para el turno siguiente

Bocetos en `../pos-rediseno/bocetos/T-PC4-08/project/<Nombre>.dc.html`; PNG en `../pos-rediseno/bocetos/T-PC4-08/render/<Nombre>.png` (1366×768; `CajaNotasVarias1920` en 1920×1080). Generador: `gen/gen.py` (usa las bases de caja de `../T-PC4-02/gen/` y `gen/base-cierres.json`, el `CajaCierres` del lienzo expandido). Render: `make lienzo FRONTEND=/home/arod/Projects/pos/frontend LIENZO=../pos-rediseno/bocetos/T-PC4-08 PANTALLAS="CajaNota CajaNotasVarias CajaNotasVarias1920 CajaNotaLarga CajaNotaMarcada CajaNotasConAviso CajaAvisoTrasNotas CajaNotasConCliente CajaCierresNotas Notas NotasHechas NotasVacia NotasError NotaNueva NotaNuevaTope NotaNuevaError"`. Comparado con `CajaAvisosVarios` (T-PC4-04), `CajaClienteVencido` (T-PC4-07) y `Espera`. **Aprobado por el Dueño el 2026-12-15** con los cambios de abajo, ya aplicados.

| Artboard | Estado | Base | Guía |
| :--- | :--- | :--- | :--- |
| `CajaNota` | Turno recién abierto, 1 nota | `CajaOperadorCajero` + banda de T-PC4-04 | 2.2, 3.9 una línea |
| `CajaNotasVarias`, `…1920` | 3 notas: la más vieja + «Ver las 3» | ídem (+`1920`) | 3.9 |
| `CajaNotaLarga` | Nota de casi 200 letras, cortada con «…» | ídem | 3.9 |
| `CajaNotaMarcada` | Recién tocado «Hecha»: pasa a la siguiente | ídem | 3.9 |
| `CajaNotasConAviso` | Hay notas y un aviso de salud: se ve la nota | `CajaOperadorCajero` | 3.9 |
| `CajaAvisoTrasNotas` | Notas cerradas con ✕: botón «3 notas» + aviso de salud | `CajaAvisoAdvertencia` | 2.2, 3.9 |
| `CajaNotasConCliente` | Cliente asignado; notas en la cabecera | `CajaClienteVencido` | 2.2 |
| `CajaCierresNotas` | Menú «Caja y cierres» con «Notas» | `CajaCierres` | 3.11 |
| `Notas` | Lista de pendientes (760×620) | `Espera` | 2.3, 3.2 chips, 3.3 en modal |
| `NotasHechas` | Hechas, con la recién marcada arriba | ídem | 3.8 |
| `NotasVacia`, `NotasError` | Sin pendientes / no cargó | ídem + `CajaVacia`, `ResumenError` | 3.10, 3.9 |
| `NotaNueva`, `NotaNuevaTope`, `NotaNuevaError` | Alta vacía / 195 de 200 / no se guardó | `Cancelar` (640×460) + modal de motivo | 2.3, §9 |

## Decisiones
1. **La nota usa el lugar del aviso de una línea** (familia azul, «i»): texto en negrita, quién y cuándo, «Hecha», «Ver las N» si hay más de una y ✕. No es modal: el campo de código sigue con foco y el lector y Cobrar andan igual.
2. **Convivencia sin perder filas:** arriba del ticket hay una sola banda. La nota va primero: tapa al aviso de salud (T-PC4-04), que aparece cuando las notas se marcan hechas o se cierran con ✕ (y sigue en el Cierre Z). Un aviso de la caja (código inexistente, transferencia) la tapa mientras está. Con cliente asignado (T-PC4-07) o cerrada con ✕, la nota pasa a un botón azul «3 notas» en la cabecera, a la izquierda de «2 sin facturar», que abre la lista. Nunca están la banda de la nota y el botón a la vez.
3. **Varias notas:** siempre una línea, con la más vieja (la primera de la API). «Hecha» la saca y muestra la siguiente, sin cartel de confirmación; con la última, la banda desaparece.
4. **Nota larga:** en la banda se corta con «…»; entera, en la lista.
5. **El texto de la nota se muestra como se escribió**, sin punto agregado.
6. **Lista y alta en «Caja y cierres» → grupo Turno → «Notas»**, con «3 pendientes» en ámbar (como «pide PIN»). Sin tecla: `atajos.json` no trae una. El grupo queda con una segunda fila.
7. **Modal «Notas»:** chips «Pendientes · 3» y «Hechas»; cada tarjeta con el texto entero y «Dueño · ayer 21:05»; pendientes con «Hecha» (secundario de 56), hechas con la insignia «✓ Ana · hoy 8:12». Pie: «+ Nueva nota». La lista se desplaza adentro.
8. **Alta:** modal «Nueva nota» encima de la lista, área de texto con foco y contador «0 / 200». Vacía (o solo espacios): «Dejar nota» apagado, así «Escribí la nota.» no llega a verse. A los 200 no entra más. Al guardar vuelve a «Pendientes».
9. **Errores:** aviso rojo de una línea: «No se pudieron cargar las notas.» + «Reintentar»; «No se pudo guardar la nota.» (el texto queda y se reintenta con el mismo botón). Textos del frontend.
10. **Sin notas:** la caja queda como siempre (sin banda ni botón) y «Notas» del menú sin contador.
11. Combinaciones nuevas: aviso de la caja con dos botones; botón azul en la cabecera (forma de «2 sin facturar»); contador bajo un área de texto. En el boceto del menú, velo y menú van sobre el campo de código (en `CajaCierres` del lienzo el campo queda encima por su `z-index`).

## Decisiones del Dueño (2026-12-15)
1. La nota va primero en la banda (HU-06); el aviso de salud espera. Con cliente asignado, la nota va al botón «3 notas».
2. La ✕ esconde la nota hasta el próximo turno y deja el botón «3 notas».
3. «Notas» en el grupo Turno, sin tecla (las teclas salen del maestro §5).
4. Alcanza con que el aviso no bloquee el cobro.
5. Las hechas se ven todas, con desplazamiento.
6. Error al marcar: aviso rojo de la caja «No se pudo marcar la nota.» (sin artboard).
