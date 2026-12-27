# Caja: tablero del cajero y armar una venta — evaluación de uso

Fecha: 2026-12-26. Rama `frontend/desde-cero`, con los cambios sin commitear.

**Cómo se hizo.** Aplicación propia en `127.0.0.1:7401`, compilada desde una copia fuera del repo, datos temporales y todo falso (Mercado Pago, ARCA, códigos, Drive, IA, impresora). Manejada con Playwright a 1920×1080 y repetida a 1366×768, como Dueño y como una cajera de prueba. Lector simulado con ráfagas de 5 ms; lo escrito «a mano», a 120 ms por tecla. Cargué 37 productos, 2 pesables, 3 clientes, 1 oferta y 1 nota. Miré las capturas una por una: están en `capturas/caja-venta/` (los nombres van entre paréntesis). No se corrieron las suites. Mi proceso quedó cerrado y los puertos libres.

## Veredicto

- **¿Es tosca? No.** Vender, buscar, pesar, mandar a espera, poner cliente y consultar un precio están al mínimo de pasos y el foco vuelve siempre al campo de código. Lo tosco está en los bordes: el alta rápida como Dueño, sumar uno o borrar un renglón sin mouse, y el descuento que no dice a qué producto se le hizo.
- **¿Es redundante? Poco.** Lo que se repite es chico: «caja cerrada» tres veces, «sin conexión» dos veces, tres teclas para un mismo buscador.
- **¿Estorba? Sí, en un punto concreto: los avisos.** Hay tres lugares distintos donde aparecen carteles arriba de los botones del ticket; cada uno le saca un renglón al ticket y lo corre. El del certificado de ARCA lo ve también la cajera, en medio de una venta. «Cajón abierto.» y «Ticket cancelado.» salen en amarillo de advertencia y no se van solos.
- **Jerarquía: bien.** El total en la banda amarilla es lo que más se ve y está pegado a «Cobrar». El último renglón se marca, pero suave; a 1366×768 con un aviso y un cliente con deuda entran 9 renglones.
- **Espacio:** la columna de productos rápidos ocupa el 31 % de la pantalla (598 px de 1920) y con 6 botones queda casi toda en blanco; el ticket de 30 ítems muestra 13 renglones.

## La pantalla principal, mirada

Medidas a 1920×1080: menú lateral 185 px (10 %), encabezado 65 px, ticket 1.090 px de ancho, columna de rápidos 598 px (31 %).

| Estado | Qué ve primero el ojo | Total y último ítem | Lo que el cajero no usa durante la venta |
|---|---|---|---|
| Vacío (`05-caja-vacia-1920`) | El menú azul y el botón amarillo «Caja»; después el campo de código. El total sale gris: correcto, no hay nada que cobrar. | — | Menú lateral (12 entradas de gestión), aviso de ARCA, columna de rápidos casi vacía. |
| 3 ítems (`07-tres-items-1920`) | La banda amarilla del total y «Cobrar». | Total: 46 px, negro sobre amarillo, bien. Último ítem: fondo celeste y nombre en negrita, a 500 px del total; alcanza. | Entre el último renglón y el total queda el aviso de ARCA: es lo segundo que más contrasta. |
| 30 ítems (`75-treinta-items-1920`, `-1366`) | Igual. | El último renglón queda pegado al aviso, sin aire; a 1366 el aviso tapa medio renglón (`76-treinta-repetido-arriba-1366`). | Se ven 13 de 37 renglones (11 a 1366). No hay señal de que hay más arriba. |

Cosas de más en cada renglón: la insignia de rubro (un cuadradito con una letra, casi siempre «A») ocupa la primera columna y no tiene título; el «1» en la columna Cantidad de los renglones de descuento no significa nada.

## Tareas

### 1. Abrir la caja y cambiar de operador

```mermaid
flowchart LR
  A[Caja cerrada] -->|F o «Abrir turno»| B[Ventana: efectivo inicial]
  B -->|importe o $10/20/30 mil + Enter| C[Caja abierta, foco en código]
  C -->|U| D[Ventana: usuarios + PIN]
  D -->|PIN + Enter| C
```

- Abrir: 3 acciones, 1 ventana (`03-abrir-turno-modal`, `04-abrir-turno-con-fondo`). Cambiar de operador: `U`, PIN, `Enter`; ya viene elegido el otro usuario (`69-cambiar-usuario`). Bien las dos.
- **Redundante:** «Caja cerrada» en el encabezado, «La caja está cerrada» en el centro, «Sin turno abierto» abajo a la izquierda y «Abrí la caja para escanear» en el campo (`01-sin-turno-1920`). Se ve una vez por día: molesta poco.
- **Tosco:** «Abrir turno» no está en el menú «Caja y turno», donde sí está «Cerrar el turno» (`02-menu-caja-turno-sin-turno`).
- **No se ve:** «Salir del modo Dueño» no cambia nada en pantalla; abajo sigue diciendo «Dueño» (`91-salir-modo-dueno`). El texto «Dueño · sin verificar» existe pero está oculto.
- Cosmético: «Dueño · Dueño» en la lista de usuarios.

### 2. Vender 8 productos escaneando

```mermaid
flowchart LR
  A[Foco en código] -->|lectura| B[Renglón nuevo, marcado]
  B -->|misma lectura| C[Suma 1 al renglón que ya estaba y lo marca]
  C --> A
```

- 8 lecturas, 0 ventanas, 0 teclas extra. Los repetidos se agrupan y el renglón que cambió queda marcado aunque esté arriba (`08-repetido-1920`, `09-ocho-escaneos-1366`). Con 30 ítems la lista salta sola hasta ese renglón (`76-treinta-repetido-arriba-1920`). Bien.
- Varios iguales: `4*` y la lectura; aparece una etiqueta «4×» en el campo (`33-multiplicador-escrito`). Muy claro. En la ayuda figura como «N*», que no se entiende sin probar.

### 3. Buscar por nombre

```mermaid
flowchart LR
  A[Modo Escaneo] -->|M o «Buscar»| B[Modo Búsqueda: la lista tapa el ticket]
  B -->|letras| C[Resultados, el primero marcado]
  C -->|Enter| D[Agregado; vuelve a Escaneo]
  B -->|Esc| A
```

- `M`, letras, `Enter`: 3 pasos, sin ventana (`15-busqueda-yerb`). El pie «El ticket sigue con sus 6 productos» tranquiliza. Bien.
- **Redundante:** `A`, `M` y `B` abren el mismo campo con el mismo texto «Nombre, marca o código» (`18-tecla-A`); en pantalla no se nota en qué se diferencian. Además la ayuda dice «Buscar por código» para `A` y Configuración dice «Buscar producto (nombre o código)».
- **Callejón:** «No hay resultados» no ofrece crear el producto (`17-busqueda-sin-resultados`).
- Dos palabras para contar: «6 productos» en el pie de la búsqueda y «10 artículos» en el total, en la misma pantalla.

### 4. Pesable: etiqueta de balanza y a mano

```mermaid
flowchart LR
  A[Código] -->|etiqueta de balanza| B[Renglón con kilos e importe]
  A -->|PLU + Enter, o buscar, o botón de la pestaña| C[Ventana: gramos]
  C -->|gramos o 100/250/500/1 kg + Enter| B
```

- Etiqueta: 1 lectura (`19-pesable-etiqueta`). A mano: PLU, `Enter`, gramos, `Enter` (`22-modal-pesable-250`). Bien.
- Una lectura con la ventana abierta se ignora con el cartel «Cerrá esta ventana antes de escanear.» (`22b-pesable-lectura-ignorada`). Bien resuelto.
- **Inconsistente:** el botón rápido dice «$1.200/100 g» y el ticket «$12.000 el kilo» para el mismo producto (`25-panel-fiambreria`).

### 5. Producto que no existe: alta rápida

```mermaid
flowchart LR
  A[Lectura desconocida] --> B[Aviso rojo + «Crear producto»]
  B -->|solo con mouse| C[Ventana Producto nuevo]
  C -->|Cajero: nombre, Tab, precio, Enter| D[Creado y en el ticket]
  C -->|Dueño: nombre, Tab, costo, Tab, margen, Enter| D
```

- **Tosco (lo peor del área):** como Dueño, después del nombre el `Tab` cae en Costo, no en el precio. Si escribe el precio ahí y da `Enter`, sale «Ingresá un precio mayor a $0», el margen muestra «−100» y el precio «$0» (`12b-alta-rapida-tras-enter`). El precio de venta es un campo, pero está dibujado como un cartel amarillo y no parece editable (`12c-alta-rapida-costo-margen`). Con el cliente esperando, el Dueño quiere nombre y precio.
- **Tosco:** «Crear producto» no tiene tecla; `Enter` sobre el aviso no hace nada. Hay que agarrar el mouse.
- La cajera ve solo código, categoría, nombre y precio (`74-alta-rapida-cajera`): esa versión está bien.

### 6. Corregir

```mermaid
flowchart TD
  T[Ticket] -->|↑ ↓| R[Renglón elegido]
  R -->|Supr| M1[Resta 1]
  R -->|botones − + ✕, solo mouse| M2[Resta, suma, borra el renglón]
  T -->|D o E| V[Ventana Descuento o recargo]
  V -->|valor + Enter| T
  T -->|F11| X[Ventana Cancelar: motivo obligatorio]
  X -->|Tab, Espacio, Enter| T0[Ticket vacío + aviso]
```

- **Tosco:** sumar uno solo con el mouse (o volviendo a escanear); `+` y `−` no hacen nada. Borrar un renglón de 3 unidades por teclado son 3 `Supr`. «Quitar uno» (`Supr`) y «Quitar Yerba…» (la ✕, que borra todo el renglón) usan la misma palabra para dos cosas.
- Descuento: `D`, valor, `Enter`: 3 pasos, y el nuevo total se ve antes de aplicar (`40-descuento-10`). Bien.
- **No se entiende después:** el descuento a un producto queda como un renglón «1 Descuento AJUSTE −$500», igual al del ticket entero y sin decir de qué producto es (`43-ticket-dos-descuentos`). «AJUSTE» es palabra del sistema.
- **Fácil de errarle:** apliqué 10 % a «Todo el ticket» con $26.800 y seguí escaneando hasta $138.320: el descuento siguió en −$2.680 y quedó perdido en el medio de la lista (`76-treinta-repetido-arriba-1366`). Si es a propósito, la ventana tendría que decirlo.
- Con un renglón de descuento marcado, la ventana ya no muestra «Se aplica a» y no explica por qué (`44-descuento-reabierto`).
- Cancelar: confirmación con motivo, correcta porque no se deshace (`85-cancelar-ticket`). `Enter` sin motivo da error; por teclado hay que hacer `Tab` y `Espacio` (`86-cancelar-tras-enter`).
- A la cajera el descuento le pide el PIN en la misma ventana (bien), pero el error rojo «Ingresá el PIN del Dueño.» sale antes de que pueda escribirlo (`73-descuento-pin-cajera`).

### 7. En espera, atender a otro, retomar; con seña

```mermaid
flowchart LR
  A[Ticket A] -->|F3| B[Vacío · «En espera · 1»]
  B -->|escanear| C[Ticket B]
  C -->|Q| D[Ventana Tickets en espera]
  D -->|1…9| E[Vuelve A; B queda guardado solo]
  D -->|Tab + texto + Enter| D
```

- Mandar: 1 tecla. Retomar: `Q` y el número. Retomar con otro ticket abierto los intercambia sin preguntar (`47-espera-lista-con-ticket-abierto`, `54-retomado`). Es lo mejor resuelto del área.
- **Una palabra, dos cosas:** acá «seña» es una marca para reconocer al cliente («campera roja»); en «Más › Seña o envase» es plata que deja el cliente (`51-espera-sena-escribiendo`, `80-sena-envase`).
- El botón del pie dice «Retomar el de las 16:16»; con dos tickets del mismo minuto no dice cuál (`50-espera-dos-ticket-vacio`).
- «En espera · 1» es chico y gris para algo que es un cliente esperando.

### 8. Cliente en el ticket; con deuda vencida

```mermaid
flowchart LR
  A[Ticket] -->|W| B[Ventana: buscar, lista, cliente nuevo]
  B -->|letras + Enter| C[Botón con nombre, deuda y vencido]
```

- `W`, letras, `Enter`. El botón principal dice a quién va a asignar («Asignar a Marta Deudora»), y el alta de un cliente nuevo está en la misma ventana (`58-cliente-buscando`). Bien.
- La deuda vencida no frena: queda en el botón del cliente con un triángulo (`61-cliente-vencido`). Bien. La deuda vencida la simulé parchando la respuesta, igual que la prueba automática.
- **Estorba a 1366:** con cliente con deuda, la fila de botones pasa a dos renglones, el ticket pierde uno y el nombre se corta a «Marta …» mientras la deuda sale entera (`61-cliente-vencido-1366`).
- Orden de la lista: «Marta» sale antes que «María» (los nombres con acento van al final). Escribí «mar» + `Enter` y asignó a Marta.

### 9. Consultar un precio

```mermaid
flowchart LR
  A[Ticket] -->|V| B[Ventana Consultar precio]
  B -->|lectura| C[Nombre y precio grande]
  C -->|otra lectura| C
  C -->|Esc| A
```

- `V`, lectura, `Esc`; se pueden consultar varios seguidos (`27-consultor-resultado`). Bien.
- **De más:** tres renglones que casi siempre dicen nada: «Stock: No se controla», «Oferta vigente: No tiene», «Grupo de precio: No tiene».

### 10. Movimientos de plata

```mermaid
flowchart LR
  A[Ticket] -->|R| B[Retiro: importe + Enter] --> A
  A -->|Alt+I| C[Ingreso: importe + motivo + Enter] --> A
  A -->|Y| D[Proveedor: elegir + Enter] --> E[Importe + Enter] --> A
  A -->|G| F[Cajón abierto, aviso que queda]
```

- Retiro 3 pasos, ingreso 4, pago a proveedor 5 en una sola ventana, cajón 1. Las ventanas muestran «Efectivo en el cajón ahora» y «Queda después» (`63-retiro`). Bien.
- **Sin respuesta:** registrar un retiro o un ingreso cierra la ventana y no deja nada en pantalla (`65-retiro-150ms`, `64-retiro-tras-enter`). Si el cajón no se abre, el cajero no sabe si quedó anotado y puede cargarlo dos veces.
- **Queda cuando ya no es cierto:** «Cajón abierto.» sigue ahí a los 6 segundos y después de escanear otro producto; se va con `Esc` o con «Cerrar» (`68-abrir-cajon`). Sale en amarillo con triángulo, como si fuera un problema, y «Cerrar» al lado de «Cajón abierto» se lee como cerrar el cajón.
- El rótulo «Motivo (opcional: no viene ninguno marcado)» explica el sistema; alcanza con «Motivo (opcional)».

### 11. Menú «Más», ayuda de teclas y modos

- **Modos:** la etiqueta al lado de «Caja» dice «Modo Escaneo», «Modo Búsqueda», «Ventana abierta» o «Lector en pausa». Se entiende. Pero «Ventana abierta» sale solo en el alta rápida y el consultor; en todas las demás ventanas y con un menú abierto dice «Lector en pausa». Para el cajero son la misma situación con dos nombres.
- **Ayuda (`H` o «Teclas»):** agrupada en 5 columnas, con buscador; entra entera a 1366 (`28-ayuda-H-1366`). Bien. Dos detalles: `F6` figura para «Reimprimir cierres» y para «Billete de $2.000»; y no dice en ningún lado que **manteniendo `Alt` se ven las teclas sobre cada botón** (`90-alt-teclas-visibles-1366`), que es la mejor ayuda que tiene la caja.
- **Menús:** «Más» y «Caja y turno» no muestran teclas salvo con `Alt` (`30-menu-mas`, `31-menu-caja-turno`). «Más» se abre encima de los últimos renglones del ticket; dura un instante. «Cobrar una cuenta» (cobrar un fiado) está ahí adentro, entre cosas que se usan mucho menos.

### 12. Avisos durante una venta

Hay cuatro lugares donde aparecen:

| Lugar | Qué sale | Opinión |
|---|---|---|
| Banda sobre los botones, de a uno, con «Ver N avisos más» | Código inexistente, impresora, cobros, tope, retiro sugerido, ARCA, «Cajón abierto», «Ticket cancelado» | La idea de uno por vez está bien (`77-avisos-tras-recargar`). |
| Segunda banda roja, encima de la anterior | «No hay un CUIT listo para facturar.» al tocar `C`; «Sin conexión con el sistema.» | Se apila con la otra y corre el ticket (`82-pedir-factura-C`). |
| Tercera banda, debajo | Oferta: «Llevando 1 más…» con «Agregar 1 más» | Útil, pero queda debajo del aviso de ARCA (`88-oferta-falta-una-1366`). |
| Cartel rojo arriba, al centro | «Cerrá esta ventana antes de escanear.» | Bien. |

- **Hace falta siempre:** modo, sin conexión, código inexistente, impresora, plata cobrada sin ticket.
- **Estorba en medio de una venta:** el certificado de ARCA (lo vio la cajera, que no puede hacer nada: `71-caja-como-cajera-1366`) y «Conviene hacer un retiro» (apareció con 30 ítems cargados: `79-avisos-todos-1366`). Los dos pueden esperar al ticket vacío.
- **Se pisan:** ARCA arriba de la oferta; a 1366 las dos bandas juntas ocupan 118 px con un solo producto en el ticket. Cada banda que aparece o se va mueve la lista un renglón.
- **Repetido:** sin conexión sale en la etiqueta roja del encabezado y otra vez en una banda, que además no dice qué hacer (`93-sin-conexion-escaneo-1366`).
- **Tres formas de cerrar en el mismo lugar:** ✕, «Cerrar» y «Entendido».
- Con un CUIT sin preparar, «Pedir factura» está siempre a la vista y al tocarlo da error: mejor apagado.

## Evaluación heurística

Gravedad 0–4 (Nielsen).

| Pantalla | Heurística | Problema | Grav. | Captura | Qué haría |
|---|---|---|---|---|---|
| Alta rápida (Dueño) | 5, 7 | El `Tab` va a Costo y el precio parece un cartel | 3 | `12b-…`, `12c-…` | Precio después del nombre y con forma de campo |
| Movimientos | 1 | Retiro e ingreso no dejan ninguna respuesta | 3 | `65-retiro-150ms` | Aviso verde «Retiro de $5.000 anotado», que se va solo |
| Avisos | 8 | ARCA y retiro sugerido en medio de la venta, también al cajero | 3 | `71-…-1366`, `79-…-1366` | Solo con el ticket vacío; ARCA solo al Dueño |
| Ticket | 2, 6 | Descuento a un producto: «Descuento AJUSTE», sin decir cuál | 3 | `43-…` | «Descuento en Leche…» y sacar «AJUSTE» y el «1» |
| Descuento | 5 | El % al ticket queda fijo en pesos si se sigue escaneando | 2–3 | `76-…-1366` | Que siga al total, o avisarlo en la ventana |
| Avisos | 1, 4 | «Cajón abierto.» y «Ticket cancelado.» en amarillo y fijos | 2 | `68-…`, `87-…` | Verde, y que se vayan solos o con la próxima lectura |
| Avisos | 8, 4 | Tres bandas que se apilan y corren el ticket | 2 | `82-…`, `88-…-1366` | Una sola zona; la oferta gana sobre ARCA |
| Ticket | 7 | Sumar uno y borrar un renglón, solo con mouse | 2 | `35-…` | `+` suma al renglón marcado; `Mayús+Supr` borra el renglón |
| Código inexistente | 7 | «Crear producto» sin tecla | 2 | `10-…` | `Enter` con el aviso a la vista abre el alta |
| Encabezado | 1 | «Salir del modo Dueño» no se nota | 2 | `91-…` | Mostrar «Dueño · sin verificar» donde hoy dice «Dueño» |
| Cliente (1366) | 8 | La fila de botones pasa a dos renglones y corta el nombre | 2 | `61-…-1366` | Cortar la deuda antes que el nombre; una sola fila |
| En espera / Más | 2, 4 | «Seña» quiere decir dos cosas | 2 | `51-…`, `80-…` | En espera, «Nota» o «Cómo reconocerlo» |
| Ayuda | 10, 6 | No dice que `Alt` muestra las teclas; «N*» no se entiende | 2 | `28-…`, `90-…` | Una línea arriba de la ayuda; «3* y el código» |
| Modos | 4 | «Ventana abierta» y «Lector en pausa» para lo mismo | 1 | `39-…`, `11-…` | Dejar una sola |
| Búsqueda | 4, 8 | Tres teclas, un mismo campo; no ofrece crear | 1–2 | `17-…`, `18-…` | Mostrar en el campo qué busca; «Crear producto» sin resultados |
| Consultor | 8 | Tres renglones de «No tiene» | 1 | `27-…` | Mostrarlos solo cuando hay algo |
| Sin conexión | 9, 8 | Dicho dos veces y sin decir qué hacer | 1 | `93-…-1366` | Una sola vez: «…La venta en efectivo sigue andando» si es cierto |
| Sin turno | 8 | «Caja cerrada» tres veces | 1 | `01-…` | Sacar la etiqueta del encabezado |
| Rápidos / ticket | 4 | $/100 g en el botón y $/kilo en el ticket | 1 | `25-…` | Lo mismo en los dos |
| Cancelar ticket | 7 | Elegir el motivo por teclado pide `Tab` y `Espacio` | 1 | `86-…` | `1`, `2`, `3` eligen el motivo |
| Ticket largo | 1 | No hay señal de renglones ocultos arriba | 1 | `75-…` | «37 renglones» en el encabezado de la tabla |

## Lo que dicen los informes hechos leyendo código

**Confirmo viendo la pantalla:** FUX-10 (caja cerrada repetida; en la práctica molesta poco), FUX-12 (el botón «Pedir factura» sobre el total existe además de la casilla del cobro; lo que molesta es que dé error sin CUIT), FUX-20 (un «Retomar» por renglón más el del pie; no molesta, pero el del pie no dice cuál con dos tickets del mismo minuto), el rótulo largo del motivo del retiro, FCON-10 («Volver» en casi todas, «Cancelar» en la nota del ticket, «Cerrar» en consultor, notas y ayuda, «Seguir vendiendo» al cancelar) y FCON-12 («Quitar» para restar uno y para borrar el renglón).

**En la práctica no molestan:** FUX-15 (tres entradas para contar, mirar y cerrar: están juntas y con nombre claro), FUX-03 en la caja (el grupo «Movimientos» del menú se entiende solo), FCON-10 mientras `Esc` cierre todas.

**No lo pude ver:** FUX-11 (indicadores de cobros recibidos) y FUX-19 («Ver ventas» y «Devolver una venta»: vi las dos entradas, no las abrí).

## Qué sacaría, qué juntaría, qué movería

Ordenado por lo que más alivia con el cambio más chico.

| # | Dónde | Antes → después | Esf. | Riesgo |
|---|---|---|---|---|
| 1 | `frontend/src/components/caja/CajaAvisos.svelte:184` y `views/CajaPC.svelte:1279-1282` | ARCA y «Conviene un retiro» salen en plena venta y a cualquiera → solo con el ticket vacío; ARCA solo con el Dueño operando | S | Bajo: siguen en «Hoy» y en «Cómo está el sistema» |
| 2 | `frontend/src/stores/modalesCaja.svelte.ts:154`, `stores/operacionesCaja.svelte.ts:375,406` | «Cajón abierto.» y «Ticket cancelado.» amarillos y fijos → verdes (ya existe `avisoBueno`) y se van con la próxima lectura | S | Bajo |
| 3 | `frontend/src/views/CajaPC.svelte:1780,1787` | Retiro, ingreso y pago cierran sin decir nada → el mismo aviso verde: «Retiro de $5.000 anotado.» | S | Bajo |
| 4 | `frontend/src/components/ModalProductoRapido.svelte:295-345` | Dueño: nombre → costo → margen → precio (cartel) → nombre → **precio** (campo común) → costo y margen | S | Medio: mirar que el cálculo costo+margen siga andando |
| 5 | `frontend/src/components/caja/CajaTicket.svelte:117-121,249` | «1 Descuento AJUSTE» → «Descuento en Leche La Serenísima» o «Descuento al ticket», sin «1» ni «AJUSTE» | S | Bajo (solo pantalla) |
| 6 | `frontend/src/components/caja/CajaAvisos.svelte:257` + `views/CajaPC.svelte:1125` | «Crear producto» solo con mouse → `Enter` con el aviso a la vista y el campo vacío abre el alta | S | Medio: no chocar con `Q`+`Enter` ni con el lector |
| 7 | `frontend/src/components/ModalAyuda.svelte:87` | La ayuda no nombra `Alt` → primera línea: «Mantené Alt y las teclas se ven sobre cada botón.» | S | Ninguno |
| 8 | `frontend/src/components/caja/CajaCabecera.svelte:97` y `components/marco/MenuPrincipal.svelte:86` | «Dueño» siempre → «Dueño · sin verificar» visible después de salir del modo Dueño | S | Bajo |
| 9 | `frontend/src/components/caja/CajaAccionesTicket.svelte:116-125` | A 1366 el nombre se corta y la fila pasa a dos renglones → cortar primero «debe $…», dejar el nombre y el triángulo | S | Bajo |
| 10 | `frontend/src/components/ModalEspera.svelte:107,126,193` | «Seña» / «Poner una seña» → «Nota» / «Poner una nota» («seña» queda para la plata) | S | Medio: es costumbre del Dueño; preguntarle |
| 11 | `frontend/src/components/base/EtiquetaModo.svelte:18-19` | «Ventana abierta» y «Lector en pausa» → una sola etiqueta | S | Bajo; toca pruebas |
| 12 | `frontend/src/components/ModalMovimientoCaja.svelte:201` | «Motivo (opcional: no viene ninguno marcado)» → «Motivo (opcional)» | S | Ninguno |
| 13 | `frontend/src/components/ModalConsultor.svelte:176` | Tres renglones fijos → cada uno solo si tiene algo | S | Bajo |
| 14 | `frontend/src/components/caja/CajaCabecera.svelte:79` | Sacar la etiqueta «Caja cerrada» del encabezado | S | Toca pruebas que la esperan |
| 15 | `frontend/src/views/CajaPC.svelte:1245-1300` | Tres zonas de avisos → juntar la banda roja suelta y la de oferta en la misma zona, con la oferta por encima de ARCA | M | Medio |
| 16 | `frontend/src/teclado/caja.ts:237` y `config/atajos.json` | Sumar y borrar renglón solo con mouse → `+` suma uno al renglón marcado, `Mayús+Supr` lo borra | M | Medio: tecla nueva, pasa por el Dueño |
| 17 | `frontend/src/components/ModalAjuste.svelte:84-101` | El % al ticket queda fijo → o sigue al total, o la ventana dice «Se calcula sobre lo cargado hasta ahora» | S el texto / L el cálculo | Alto si se cambia el cálculo: decide el Dueño |
| 18 | `frontend/src/views/CajaPC.svelte:1313` | Columna de rápidos fija de 598 px → más angosta cuando tiene pocos botones, para que el ticket muestre más | M | Medio: es disposición general |

## Lo que está bien y no hay que tocar

- El foco vuelve siempre al campo de código después de cualquier ventana, menú o aviso.
- Repetidos agrupados, renglón que cambió marcado y lista que salta sola a ese renglón.
- La etiqueta «4×» del multiplicador.
- Tickets en espera: `F3`, `Q` + número, e intercambio sin preguntar.
- Ventana de cliente: lista, deuda, alta nueva y «Asignar a …» en un solo lugar.
- Ventana de descuento: muestra el nuevo total antes de aplicar; el PIN va adentro y no en otra ventana.
- Retiro e ingreso muestran cuánto hay y cuánto queda.
- La lectura dentro de una ventana se ignora con un cartel claro.
- Un solo aviso por vez con «Ver N avisos más».
- Banda del total: tamaño, color y cercanía a «Cobrar».
- Oferta aplicada, en verde debajo de su producto (`89-oferta-aplicada`), y la sugerencia «Agregar 1 más».
- La ayuda con buscador y las teclas con `Alt`.
- Alta rápida de la cajera.

## Lo que no pude recorrer

- Aviso de impresora, cobros recibidos, tope del Monotributo e indicador de facturas: con todo falso y sin CUIT preparado no aparecen; no los forcé.
- Sonidos: no los medí.
- Deuda vencida real: la simulé parchando la respuesta del cliente.
- Buscar por referencia (`B`) y stock (`Alt+S`).
- «Ver ventas», «Devolver una venta», «Cobrar una cuenta» y los cierres: son de otros evaluadores.
- El cobro: llegué solo hasta abrirlo (`84-cobro-abierto`).
- Tauri: lo probé en Chromium, no en la ventana de la PC del local.

## Para otros

- Clientes: la lista ordena los nombres con acento al final («Marta» antes que «María»).
- Cobro: la ventana abrió bien con `Espacio` y cerró con `Esc` sin dejar nada raro.
