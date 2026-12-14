# T-DIS-05 — Relevamiento lado a lado: caja y cobro (lienzo vs app)

Fecha: 2026-12-13. Base: commit `709935c` (T-DIS-03 cerrada).

## Cómo se hizo

- **Lienzo**: los `.dc.html` de `pos-rediseno/lienzo/project/` son plantillas (`{{}}`, `sc-for`, `sc-if` y un `renderVals()` por pantalla). Se renderizaron con un mini intérprete propio (Playwright + Chromium) usando los valores por defecto de cada pantalla (`data-props`): Main, Caja1920, CajaVacia, CajaBusqueda, CajaError, CajaMas, CajaSinRed, CajaTeclas, CajaCierres, Cobro, CobroTransferencia, CobroQR, CobroQRVencido, CobroTarjeta, CobroFiado, CobroMixto, CobroRechazado, CobroSinRed y CobroCuenta (19 pantallas).
- **App**: capturas de `make capturas-diseno` (`pos-rediseno/t-dis-03/final/`) más 23 capturas nuevas de estados que faltaban (menú Más, Caja y cierres, teclas con Alt y con el botón, línea del medio seleccionada, caja vacía después de cobrar, fiado con cliente, mixto, cobro de cuenta con cliente, esperas de transferencia, QR, QR vencido, QR sin Mercado Pago, Point caído y Point rechazado), en `pos-rediseno/t-dis-05/app/`. Backend e2e con adaptadores falsos. El spec temporal se borró.
- **Lado a lado**: `pos-rediseno/t-dis-05/lado-a-lado/<pantalla>.png` (lienzo a la izquierda, franja magenta, app a la derecha; misma escala). Hay 29 imágenes: una por pantalla y algunas `-2`/`-3` con otro estado de la app.
- Los datos de ejemplo no son iguales (el lienzo tiene 9 ítems y $23.200; la app, 4 ítems y $15.700). Las diferencias que dependen solo de los datos (por ejemplo «2 sin facturar» o el aviso de transferencia sin venta) se anotan una sola vez como «datos» y no cuentan como desvío.

Columna «¿Fue decisión?»: **D2-n** = decisión n del Dueño en `docs/tareas/T-DIS-02/ESTADO.md`; **D3-n** = ídem en `T-DIS-03/ESTADO.md`; **Regla** = ADR 0028 (≥ 44 px), RN-15 (teclado y lector), RF; **Desvío** = no viene de ninguna decisión ni regla: es la implementación que no siguió el lienzo; **Pedido** = pedido nuevo del Dueño (2026-12-13).

---

## 1. Caja con ticket (Main, 1366×768) — `Main.png`, `Main-2-seleccion.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1.1 | La ✕ de quitar aparece **solo en la línea seleccionada** (con `Supr` arriba al mantener Alt) | Hay una ✕ roja en **todas** las líneas | control que sobra | Desvío | Mostrar los controles de línea solo en la seleccionada |
| 1.2 | (El lienzo no tiene «+»; el Dueño lo pide) | No hay forma gráfica de sumar uno a una línea | control que falta | Pedido | En la línea seleccionada: «−/✕» y «+ 1». Ver «Backend» al final |
| 1.3 | Ticket con `column-reverse`: se llena de abajo hacia arriba, pegado al Total | Igual (`flex-col-reverse`): con pocos ítems queda un hueco grande arriba | disposición | **Pedido** del Dueño: llenar de arriba hacia abajo (se aparta del lienzo a propósito) | Lista de arriba hacia abajo con scroll al último agregado |
| 1.4 | Cantidad solo si es > 1 («3×», sufijo ×); con 1 la columna queda vacía | Siempre «x1», «x2» (prefijo x, también con 1) | texto | Desvío | «3×» solo cuando la cantidad es > 1 |
| 1.5 | Columna de cantidad angosta (2.25em): el nombre queda pegado al número | Columna de 9.5em: ~120 px de hueco entre la cantidad y el nombre | disposición | Desvío | Columna de cantidad de ~2.25em (los pesables muestran kg en el detalle) |
| 1.6 | Segunda línea solo cuando aporta: «$1.100 c/u» (cantidad > 1), «0,250 kg × $12.000/kg», «Importe libre», «Pack de 6» | Siempre el precio unitario debajo («$1.500»), también con cantidad 1 | texto | Desvío | Detalle solo cuando aporta, con los textos del lienzo |
| 1.7 | Pack: segunda línea «Pack de 6» | «(pack ×6)» chico y gris al lado del nombre | texto | Desvío | «Pack de N» como detalle |
| 1.8 | Último agregado: fila amarilla en negrita, sin etiqueta | Fila amarilla + etiqueta negra «Último» | control que sobra | Desvío | Sacar la etiqueta «Último» (el amarillo ya lo dice) |
| 1.9 | La selección y el último son cosas distintas: el último sigue amarillo y la seleccionada es azul con borde izquierdo | Al cargar, el último queda **seleccionado** (azul) y pierde el amarillo | comportamiento | Desvío | Sin selección hasta que se toque una fila o se use ↑/↓ |
| 1.10 | Una sola fila de encabezado: «Cant. · 9 artículos · 0,250 kg · Importe» | Dos filas: «4 ARTÍCULOS» y debajo «CANT. · ARTÍCULO · IMPORTE» | disposición | Desvío | Una fila, con el contador en lugar de «Artículo» (y los kg de pesables) |
| 1.11 | Botón grande: «Total» + monto + flecha (+ `Espacio` con Alt) | «Cobrar» + monto + flecha | texto | D3-3 «textos de hoy» (dudoso: la decisión era del cobro) | Confirmar con el Dueño; el lienzo dice «Total» |
| 1.12 | Campo: placeholder «Escaneá o escribí un código», normal, 1.5em | «Escaneá o ingresá un código (ej: 3*779..., 02 o 101)», en negrita gris | texto, tipografía | D3-3 «textos de hoy» (parcial) | Placeholder del lienzo y peso normal |
| 1.13 | Un solo borde azul con halo en el campo | Doble borde: el `<input>` tiene su propio rectángulo de foco dentro del recuadro | color | Desvío (bug visual) | Quitar el contorno de foco del input interno |
| 1.14 | Botón «Buscar» (`A`) | «Buscar por nombre» (`M`) | texto | D3-3 «textos de hoy» | Dejar «Buscar» (el lienzo) o confirmar |
| 1.15 | Barra de abajo: botones solo con texto | Con íconos (persona, factura, reloj, «⋯») | ícono | Desvío | Sacar los íconos |
| 1.16 | «En espera» con globo negro del contador | Igual cuando hay espera (en 04 no había) | — | datos | — |
| 1.17 | No hay nada debajo de la barra | Fila de enlaces «H Ayuda · Prueba de memoria · Prueba de teclas» | control que sobra | Desvío | Llevarlos a Gestión / Ayuda |
| 1.18 | Cabecera: «Caja», modo, avisos, Teclas, Caja y cierres, Gestión | Además «Caja PC» y «Abrió Dueño · 20:32» | texto | D2-1 (resumen del turno en la cabecera) | — (decisión) |
| 1.19 | Tarjeta de genérico pesable: código «101» y una línea «$12.000/kg · $1.200/100 g» | «PLU 101», dos líneas («$12.000/kg» en negrita, «$1.200 / 100 g») y el nombre en dos renglones | texto, tipografía | Desvío | Formato del lienzo |
| 1.20 | Panel muestra 3 pesables (101, 102, 103) | Solo Jamón (datos) | — | datos | — |
| 1.21 | «Cobros recibidos sin venta · 2 nuevos» abajo del panel | No aparece (solo con cuentas que monitorean) | — | datos / D2-5 | — |
| 1.22 | «2 sin facturar» en ámbar en la cabecera | No aparece (sin pendientes) | — | datos | — |
| 1.23 | Aviso azul «Llegó una transferencia de $8.300 sin venta asociada · Ver · ✕» bajo el campo | No aparece (sin cobros) | — | datos | Verificar con datos que el aviso tenga este formato |
| 1.24 | Filas de 3.5em, nombre en 1.0625em | Igual de alto; ok | — | — | — |

## 2. Caja 1920×1080 (Caja1920) — `Caja1920.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 2.1 | Todo escala ×1.25 (base 20 px) | El tamaño base apenas cambia: letra chica para la pantalla | tamaño | Desvío | Escalar la base de fuente por ancho como el lienzo |
| 2.2 | Panel de rápidos ancho (~30em), 3 columnas con aire | Panel angosto: 3 columnas apretadas; «Fiambres» pisa «01», «Jamón cocido» pisa «PLU 101», «Huevos» pisa «05» | disposición | Desvío (bug) | Ancho de panel del lienzo; sin superposiciones |
| 2.3 | Pestañas del panel en 1–2 filas | 3 filas | disposición | Desvío | Consecuencia de 2.2 |
| 2.4 | Todas las diferencias de la sección 1 | Se repiten | — | — | — |

## 3. Caja vacía entre ventas (CajaVacia) — `CajaVacia.png`, `CajaVacia-2-sin-venta.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 3.1 | Tarjeta verde grande: «Vuelto» + **$4.300 en 4em** + «Cobrado $15.700 en efectivo · 14:02» | Tarjeta chica: «Venta #1 cobrada: $15.700 · Vuelto: $4.300 · Sin impresión» en una línea, vuelto en 1.25em | tamaño, texto | Desvío | Vuelto protagonista como en el lienzo |
| 3.2 | Botón «Reimprimir» (`P`) en la tarjeta | Botón «Cerrar» | control que falta / sobra | Desvío | «Reimprimir» (la tarjeta se va sola al escanear) |
| 3.3 | Debajo: ícono de código de barras + «Escaneá un producto para empezar otra venta» | Arriba: «Todavía no hay ítems en este ticket. / Escaneá o escribí un código para empezar.» | texto, ícono | Desvío | Texto e ícono del lienzo, debajo de la tarjeta |
| 3.4 | Encabezado «Cant. · Ticket nuevo · Importe» | «0 ARTÍCULOS» + fila de columnas | texto | Desvío | «Ticket nuevo» |
| 3.5 | «Total $0» gris | «Cobrar $0» gris | texto | igual que 1.11 | — |
| 3.6 | «Factura» habilitado (aspecto normal) | «Factura» deshabilitado (gris) con el ticket vacío | comportamiento | Desvío / regla de negocio a confirmar | Confirmar si C se puede marcar antes del primer ítem |

## 4. Búsqueda (CajaBusqueda) — `CajaBusqueda.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 4.1 | El **mismo campo** pasa a «NOMBRE» con fondo crema y borde ámbar, y escribe «yerba» ahí | El campo «Código» queda igual (ámbar, con el placeholder) y abre un **panel aparte** con su propio campo «BUSCAR» | disposición | Desvío | Usar el campo principal en modo Nombre (RN-15 se respeta: se entra con A) |
| 4.2 | Lista desplegable flotante sobre el ticket (el ticket se ve detrás) | El panel reemplaza al ticket y muestra «Todavía no hay ítems…» debajo | disposición | Desvío | Desplegable flotante |
| 4.3 | Filas: nombre + precio, la primera resaltada | Filas de dos renglones: nombre, «· marca», «Ref. 9103», EAN en monoespaciada | texto, tipografía | Desvío | Solo nombre y precio (marca opcional en gris) |
| 4.4 | Pie: «Tocá uno para agregarlo · Esc vuelve a escanear» | Arriba a la derecha: «↑ ↓ elegir · Enter agregar · Esc para volver» y título «BUSCAR ARTÍCULO» | texto, disposición | Desvío | Texto y lugar del lienzo |
| 4.5 | «Buscar» sigue normal | «Buscar por nombre» se ve deshabilitado | color | Desvío | — |

## 5. Código que no existe (CajaError) — `CajaError.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 5.1 | Aviso **rojo** (✕ en círculo) bajo el campo, dentro de la columna del ticket | Banda **ámbar** arriba de todo, a lo ancho de toda la pantalla (empuja campo y panel) | color, disposición | Desvío | Aviso rojo bajo el campo |
| 5.2 | «**No existe el código 7790000000001.** No se agregó nada al ticket.» | «Ese código no existe. (7799999000071)» con el código en monoespaciada | texto | D3-3 «textos de hoy» (dudoso: es caja, T-DIS-02) | Texto del lienzo |
| 5.3 | Botón contorno «Crear producto» + ✕ de cerrar | Botón negro lleno «Crear producto ahora» + enlace «Descartar (Esc)» | control, color | Desvío | Botones del lienzo |
| 5.4 | El campo queda con el código y borde **rojo** | El campo se vacía y queda azul normal | color, comportamiento | Desvío | Borde rojo con el código hasta la próxima lectura |

## 6. Menú Más (CajaMas) — `CajaMas.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 6.1 | Recargo, Descuento, Cancelar ticket | Además Seña, Envase, Devolver seña/envase | control que sobra | D2-3 | — (decisión) |
| 6.2 | «Descuento» con nota «pide PIN» | Sin la nota | texto | Desvío | Agregar «pide PIN» |
| 6.3 | «Cancelar ticket» con texto rojo sobre rosa, separado | Texto negro sobre rosa | color | Desvío | Texto rojo |
| 6.4 | Menú de 21em pegado al botón Más | Similar; algo más ancho | tamaño | — | — |

## 7. Sin internet (CajaSinRed) — `CajaSinRed.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 7.1 | Chip rojo «Sin internet» + aviso ámbar «Se puede seguir vendiendo. Efectivo, fiado y carga a mano…» | No existe el estado «sin internet»; solo «Sin conexión con el sistema» (caída del backend) | control que falta | D2-4 («Sin internet» queda para otra tarea) | Tarea aparte (necesita backend: detectar internet) |
| 7.2 | — | El chip «Sin conexión con el sistema» usa el mismo estilo rojo del lienzo | — | — | ok |

## 8. Teclas (CajaTeclas) — `CajaTeclas.png`, `CajaTeclas-2-boton.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 8.1 | Panel oscuro **centrado** abajo (sobre ticket y panel) | Panel a la derecha, tapa el panel de rápidos | disposición | Desvío | Centrado |
| 8.2 | Lista las 15 acciones **sin botón visible**: Retiro, Ingreso, Pago a proveedor, Cierre X/Z, Declaración, Abrir cajón, Reimprimir último, Consultar precio, Cobro de cuenta, Consultar ventas, Cancelar ticket, Recargo, Descuento, Ver en espera | 11 otras: Buscar artículo A, Buscar por nombre M, Buscar por referencia B, Elegir línea ↑↓, Borrar una unidad Supr, Multiplicar N*, Recargo, Descuento, Cancelar ticket, Pestañas Alt+1…5, Limpiar Esc | texto | Desvío | Contenido del lienzo (más las de la app que no tengan otro lugar) |
| 8.3 | Con Alt, el botón «Teclas» de la cabecera se pinta amarillo | Con Alt no cambia (solo con el clic) | color | Desvío | Amarillo también con Alt |
| 8.4 | `Supr` sobre la ✕ de la línea seleccionada; `Espacio` junto al monto | `Espacio` junto a «Cobrar» (texto); ✕ sin `Supr` | texto | Desvío | Como el lienzo |
| 8.5 | Buscar = `A` | Buscar por nombre = `M` | texto | config/atajos.json (A abre búsqueda de artículo) | Confirmar cuál tecla va en el botón |

## 9. Caja y cierres (CajaCierres) — `CajaCierres.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 9.1 | Ventas: Consultar ventas, Reimprimir último, Cobro de cuenta, **Consultar precio** | Consultar ventas, Cobro de cuenta, Reimprimir último ticket, **Informe de ventas** | disposición | Desvío | Orden y grupos del lienzo |
| 9.2 | Turno: **Fondo fijo**, Declaración, Cierre X, Cierre Z | Declaración de caja, Cierre X, Cierre Z, **Reimprimir cierres** (falta Fondo fijo) | control que falta | Desvío | Agregar Fondo fijo |
| 9.3 | Otros: Reimprimir cierre, Informe de ventas, Etiquetas, Ayuda (4) | Etiquetas, Consultor de precios, Ayuda de teclas (3) | disposición | Desvío | Como el lienzo |
| 9.4 | Textos cortos: «Ingreso», «Declaración», «Reimprimir último», «Ayuda» | «Ingreso de valores», «Declaración de caja», «Reimprimir último ticket», «Ayuda de teclas», «Consultor de precios» (algunos en 2 renglones) | texto | D3-3 «textos de hoy» (dudoso) | Textos del lienzo |
| 9.5 | «Abrir cajón» con nota «pide PIN» en ámbar | Sin la nota | texto | Desvío | Agregar la nota |

## 10. Cobro en efectivo (Cobro) — `Cobro.png`, `Cobro-2-al-abrir.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 10.1 | Al abrir ya está **Efectivo** elegido | Ninguno elegido, «Elegí el medio de pago:» y Confirmar deshabilitado | comportamiento | D3-1 | — (decisión) |
| 10.2 | Título «Cobrar» | «Cobrar venta» | texto | D3-3 «textos de hoy» | — |
| 10.3 | ✕ en cuadrado gris de 48 px | ✕ sin fondo | color | Desvío | Botón gris del lienzo |
| 10.4 | «RECIBIDO EN EFECTIVO» | «EFECTIVO RECIBIDO» | texto | D3-3 | — |
| 10.5 | El monto se ve con formato: «$25.000» | Número crudo «20000» (sin $ ni punto de miles) | texto | Desvío | Mostrar con formato (el valor sigue en centavos) |
| 10.6 | Teclado numérico de 12 teclas a la derecha | No hay | control que falta | D3-4 | — (decisión, va a ideas) |
| 10.7 | Billetes en 2 columnas a la izquierda del teclado | Billetes a todo el ancho (2 columnas anchas) | disposición | consecuencia de D3-4 | — |
| 10.8 | «Justo» verde claro; «Borrar» gris claro | Ambos blancos, «Borrar» en negro | color | Desvío | Colores del lienzo |
| 10.9 | Vuelto en caja alta que llena el espacio | Caja más baja | tamaño | consecuencia de D3-4 | — |
| 10.10 | Sin texto bajo el vuelto | «Cambiar medio» (enlace) y «Enter cobra sin imprimir» | control que sobra | Desvío (la lista de medios ya permite cambiar) | Sacar «Cambiar medio»; la ayuda de Enter, con Alt |
| 10.11 | Pie: «Cobrar e imprimir» + verde «$23.200 ✓» | «Confirmar e imprimir» + verde «Confirmar $15.700» sin tilde | texto, ícono | D3-3 «textos de hoy» (el ✓ no es texto) | Agregar el ✓; textos a confirmar |
| 10.12 | Notas de medio vacías | «Sin cuenta» (Transferencia, deshabilitado) y «(Sin cliente asignado)» en Fiado | texto | Regla ADR 0028 (no solo color) | — |

## 11. Transferencia (CobroTransferencia) — `CobroTransferencia.png`, `CobroTransferencia-2-panel.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 11.1 | La espera va **dentro del marco del cobro**: lista de medios a la vista, pie con «Esperando $23.200…» gris | Ventana aparte «Cobro por transferencia», más chica, sin lista ni pie | disposición | D3-2 | — (decisión) |
| 11.2 | Sin paso previo: al tocar Transferencia ya espera | Paso previo «Transferencia (Manual)» con select de cuenta, «Alias», «Identificar cliente» y botón Confirmar | comportamiento | Regla (RF-08/RF-77: elegir cuenta, modo Manual) | Ok funcional; visualmente acercar al lienzo |
| 11.3 | Monto no se repite (está en el pie) | Monto grande «$15.700» en la espera | texto | D3-2 (ventana aparte necesita el monto) | — |
| 11.4 | «Por el monto exacto, al alias local.adan.mp» | «Que transfiera a **local.adan.mp**» + «Buscamos hasta 21:12» + «Buscando la transferencia…» | texto | D3-3 «textos de hoy» | — |
| 11.5 | «La factura se hace sola.» | No | texto | D3-3 | — |
| 11.6 | Botones «Cancelar», «Ya llegó: cargar a mano» | «Cancelar cobro (Esc)», «Revisar ahora», «Pasar a Manual» | texto, control que sobra | D3-3 + funciones de hoy (D3-2 «todas sus funciones») | — |
| 11.7 | Ícono «…» en círculo de 64 px | Círculo de ~104 px | tamaño | Desvío | 64 px |

## 12. QR (CobroQR) — `CobroQR.png`, `CobroQR-2-panel.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 12.1 | Cuenta elegida con **chips** («✓ Mercado Pago Adán», «Mercado Pago Local») | `<select>` «Cuenta de cobro» + «Alias:» | control | Desvío (D3 no decidió select) | Chips cuando hay ≤ 4 cuentas |
| 12.2 | Espera dentro del marco | Ventana aparte «Cobro con QR» | disposición | D3-2 | — |
| 12.3 | «Que escanee el QR de la caja» + «La factura se hace sola.» | «Que el cliente escanee el QR de la caja.» + cuenta regresiva «0:30» | texto | D3-3; la cuenta regresiva es RF-08 | — |
| 12.4 | Botones «Cancelar el QR», «Ya pagó: cargar a mano» | «Cancelar cobro (Esc)», «Verificar ahora» (Manual solo después) | texto, control | D3-3 / D3-2 | — |
| 12.5 | Pie del paso previo: «Cobrar e imprimir» + verde | Tres botones: «Confirmar a mano», «Cobrar con QR e imprimir», «Cobrar con QR $15.700» | control que sobra | Regla RF-77 (Confirmar a mano) + textos de hoy | Agrupar «Confirmar a mano» como enlace o en el panel |
| 12.6 | Ícono de 64 px | ~104 px | tamaño | Desvío | 64 px |

## 13. QR vencido (CobroQRVencido) — `CobroQRVencido.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 13.1 | «El QR venció sin pago» + «No se cobró nada. Podés generar otro o elegir otro medio.» | «El QR venció» + monto + «El cobro venció.» | texto | D3-3 | — |
| 13.2 | «Elegir otro medio» + «Generar otro QR»; pie «No cobrado» gris | «Generar otro QR» + «Volver (Esc)» | texto | D3-3 / D3-2 | — |
| 13.3 | Ícono «!» ámbar 64 px | «!» ámbar ~104 px | tamaño | Desvío | 64 px |

## 14. Tarjeta (CobroTarjeta) — `CobroTarjeta.png`, `CobroTarjeta-2-panel.png`, `CobroTarjeta-3-manual.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 14.1 | «TERMINAL»: chips «✓ Point de la caja» / «Otro posnet» | Select «Cuenta de cobro» + «Terminal Point: TERM-1» + cuotas y recargo | control | Desvío (chips) / Regla RF-53 (cuotas) | Chips; cuotas/recargo debajo |
| 14.2 | «Pasá la tarjeta por el Point» + «El Point ya muestra el monto» | «Esperando la terminal Point» + monto + «Que el cliente apoye o inserte la tarjeta…» + «Terminal TERM-1 · 1 cuota» + «9:58» | texto | D3-3 | — |
| 14.3 | «Cancelar en el Point», «Cargar a mano» | «Cancelar cobro (Esc)», «Verificar ahora», «Pasar a Manual» (en 2 filas) | texto, disposición | D3-3 / D3-2 | Botones en una fila |
| 14.4 | Tarjeta Manual (sin Point) no está dibujada | Formulario marca, cuotas, recargo, lote, cupón, últimos 4, resumen | — | Regla RF-77 | Diseñar con el estilo del lienzo |
| 14.5 | — | En Manual, «Identificar cliente» queda **cortado** al pie del panel (desborda) | disposición | Desvío (bug) | Que el panel entre o tenga scroll visible |
| 14.6 | Pie «Cobrar e imprimir» + «Esperando…» | Paso previo: «Confirmar a mano», «Cobrar con Point e imprimir», «Cobrar con Point $15.700» | texto | D3-3 / RF-77 | igual que 12.5 |

## 15. Fiado (CobroFiado) — `CobroFiado.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 15.1 | Rótulo «CLIENTE» | Título «Fiado» | texto | Desvío | Rótulo del lienzo |
| 15.2 | Botón «Cambiar» en la tarjeta del cliente | No hay | control que falta | D3-5 | — (decisión) |
| 15.3 | «Límite $50.000» | «Límite de fiado: $50.000» | texto | D3-3 | — |
| 15.4 | Tres cifras y banda verde | Iguales | — | — | ok |
| 15.5 | Lista de medios sin notas | «Fiado · María Gómez» | texto | Regla ADR 0028 | — |
| 15.6 | «Cambiar medio» / «Enter cobra sin imprimir»: no | Sí | control que sobra | Desvío | igual que 10.10 |
| 15.7 | Pie «$23.200 ✓» | «Confirmar $15.700» | texto, ícono | igual que 10.11 | — |

## 16. Mixto (CobroMixto) — `CobroMixto.png`, `CobroMixto-2-abierto.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 16.1 | Mixto **secuencial**: un medio digital ya cobrado y el resto en efectivo; abajo a la izquierda caja «YA PAGADO ✓ QR $15.000 / Falta $8.200» | Mixto por **tramos** a la vez: el panel derecho es una lista con scroll (Efectivo arriba, «QR (Manual) · Quitar · Monto QR · Cuenta…»); «Ya pagado / Falta» solo cuando un tramo digital ya se cobró | disposición, comportamiento | Desvío parcial (T-DIS-03 tanda 5 armó «Ya pagado / Falta») | Mostrar siempre el resumen «Ya pagado / Falta» y un medio por vez en el panel |
| 16.2 | El botón verde muestra lo que falta («$8.200») | Sigue mostrando el total «$15.700» | texto | Desvío | Monto que falta |
| 16.3 | Un solo medio marcado en la lista | Efectivo y QR marcados a la vez, los demás deshabilitados con borde punteado | color | Desvío | — |
| 16.4 | «+ Pagar una parte con otro medio» es un solo botón | Al tocarlo despliega «+ Transferencia», «+ QR», «+ Tarjeta», «Combinar con Fiado» **y aplasta la lista de medios a ~26 px de alto** | tamaño, comportamiento | Desvío (bug; incumple ADR 0028 ≥ 44 px) | No achicar la lista; desplegar en un menú flotante |
| 16.5 | Campo efectivo con «$10.000» | Placeholder «0» y vuelto «—» | texto | — | — |
| 16.6 | — | «Identificar cliente» cortado al pie | disposición | Desvío (bug) | igual que 14.5 |

## 17. Rechazado (CobroRechazado) — `CobroRechazado.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 17.1 | «El Point rechazó la tarjeta» + «No se cobró nada. Probá con otra tarjeta u otro medio.» | «Cobro rechazado en terminal» + monto + «Terminal TERM-1 · 1 cuota» + «La terminal rechazó el cobro.» | texto | D3-3 | — |
| 17.2 | «Elegir otro medio» + «Probar otra tarjeta» | «Reintentar en terminal» + «Volver (Esc)» | texto | D3-3 | — |
| 17.3 | Ícono ✕ rojo 64 px; pie «No cobrado» | ✕ rojo ~104 px; ventana aparte | tamaño, disposición | Desvío / D3-2 | 64 px |
| 17.4 | Mensaje en gris | Mensaje en ámbar oscuro aunque sea error | color | Desvío | Color de error o neutro |

## 18. Sin red en una espera (CobroSinRed) — `CobroSinRed.png`, `CobroSinRed-2-point.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 18.1 | Título cambia a «Sin internet» con «!» ámbar | El «!» cambia pero el título sigue «Esperando el pago» (QR) o «Esperando la terminal Point»; la causa va en una línea ámbar «Mercado Pago no responde.» | texto | D3-3 («no se agrega Sin internet») | Al menos que el título diga el problema («Mercado Pago no responde») |
| 18.2 | «Reintentar», «Ya llegó: cargar a mano» | «Cancelar cobro (Esc)», «Verificar ahora», «Pasar a Manual» (2 filas) | texto, disposición | D3-3 | Una fila |
| 18.3 | (Lienzo dibuja transferencia; la app no tiene un falso de transferencia caída, se comparó con QR y Point) | — | — | — | — |

## 19. Cobro de cuenta (CobroCuenta) — `CobroCuenta.png`

| # | Lienzo | App hoy | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 19.1 | Tarjeta del cliente con «Cambiar» | Tarjeta con un `<select>` «Cliente» adentro | control | D3-6 («solo marco… con todos sus campos») | Botón «Cambiar» que abre el buscador |
| 19.2 | «PAGA AHORA» con «$12.500» formateado | «MONTO A COBRAR» con «12500» crudo + fila «Saldo pendiente: $12.500» | texto | D3-3 / Desvío (formato) | Formatear el monto; sacar la fila repetida |
| 19.3 | «CON»: chips Efectivo / Transferencia / QR / Tarjeta | `<select>` «Medio» | control | D3-6 | Chips |
| 19.4 | — | «Efectivo recibido» (Exacto) + «Vuelto $0» | control que sobra | D3-6 (campos de hoy) | — |
| 19.5 | «✓ Queda al día.» | No hay | texto | Desvío | Agregar |
| 19.6 | Teclado numérico | No | control que falta | D3-4 | — |
| 19.7 | — | «Nota (opcional)» cortada al pie: hay que hacer scroll | disposición | Desvío (bug) | Que entre sin scroll |
| 19.8 | Botón «$12.500 ✓» | «Cobrar deuda $12.500» | texto, ícono | D3-3 | Agregar ✓ |

## 20. Fuera del lienzo pero visible en las capturas

| # | Qué | Tipo | ¿Fue decisión? | Propuesta |
| :--- | :--- | :--- | :--- | :--- |
| 20.1 | Con cliente asignado, la caja muestra «Cliente: María Gómez» y una banda ámbar «Deuda en cuenta corriente…» arriba del ticket; el lienzo no dibuja el cliente en la caja | disposición | — | Pedir a Claude Design el estado «caja con cliente» |
| 20.2 | En Escaneo, escribir letras en «Código» dispara atajos (ej. «y» abre Pago a proveedor) | comportamiento | Regla RN-15 (es lo correcto) | — |

---

## Resumen

Pantallas comparadas: **19** del lienzo (con 29 imágenes lado a lado). Diferencias reales (sin contar las de datos ni las que están «ok»): **112**.

Por tipo (una diferencia puede tener dos tipos; se cuenta el primero):

| Tipo | Cantidad |
| :--- | ---: |
| Texto | 49 |
| Disposición | 18 |
| Control que falta o sobra | 15 |
| Color | 10 |
| Tamaño | 9 |
| Comportamiento | 5 |
| Control distinto (select en vez de chips, etc.) | 5 |
| Ícono | 1 |

Por origen: 41 vienen de una decisión del Dueño (sobre todo D3-3 «textos de hoy», D3-2 espera en ventana aparte, D3-4 sin teclado numérico, D3-1 ningún medio al abrir, D3-5, D3-6, D2-1, D2-3, D2-4), 7 de una regla (RF-77 modo Manual, RF-08 cuenta regresiva, RF-53, ADR 0028, RN-15), 2 son pedidos nuevos del Dueño (+ y orden del ticket) y **62 son desvíos de la implementación**, 6 de ellos bugs visuales (1.13, 2.2, 14.5, 16.4, 16.6, 19.7). Varias marcadas D3-3 son dudosas: «textos de hoy» se decidió para el cobro, no para la caja (1.11, 1.12, 5.2, 9.4).

### Las 10 más visibles

1. **✕ en todas las líneas** del ticket en vez de solo en la seleccionada, y sin «+» (1.1, 1.2).
2. **Ticket abajo con hueco arriba** (`column-reverse`): el Dueño lo quiere de arriba hacia abajo (1.3, pedido).
3. **Columna de cantidad de 9.5em** + «x1» siempre: el nombre queda lejos y la fila parece una tabla vieja (1.4, 1.5).
4. **Precio unitario debajo de cada línea** y etiqueta «Último» (1.6, 1.8), y el último queda seleccionado en azul en vez de amarillo (1.9).
5. **Caja vacía tras cobrar**: el vuelto chico en una línea en vez de la tarjeta grande con «Reimprimir» (3.1–3.3).
6. **Código inexistente**: banda ámbar a lo ancho arriba de todo, en vez del aviso rojo bajo el campo con el campo en rojo (5.1–5.4).
7. **Búsqueda en panel aparte** con su propio campo, en vez del desplegable sobre el campo principal en modo Nombre (4.1–4.4).
8. **Panel de rápidos en 1920**: angosto, con nombres y códigos superpuestos; la base no escala (2.1, 2.2).
9. **Montos sin formato** al escribir («20000», «12500») en el cobro y el cobro de cuenta (10.5, 19.2), y botón verde sin ✓ (10.11).
10. **Mixto**: la lista de medios se aplasta a ~26 px al desplegar «+ Pagar una parte…» (incumple ADR 0028), y no hay «Ya pagado / Falta» ni el monto que falta en el botón (16.1–16.4).

Otros fáciles: doble borde de foco en «Código» (1.13), íconos que sobran en la barra (1.15), enlaces «H Ayuda · Prueba de memoria…» bajo la barra (1.17), panel de Teclas a la derecha y con otro contenido (8.1, 8.2), menú Caja y cierres sin «Fondo fijo» y en otro orden (9.1–9.3), «pide PIN» en Descuento y Abrir cajón (6.2, 9.5), íconos de espera de ~104 px en vez de 64 (11.7…), «Identificar cliente» y «Nota» cortados al pie (14.5, 16.6, 19.7).

### Qué haría falta del backend

- **«+ 1» en la línea seleccionada**: no hace falta endpoint nuevo para productos normales. `Supr` ya resta **una unidad** (`POST /api/caja/ticket/items/{id}/supr` → `SuprimirItem` decrementa y audita `ITEM_BORRADO`; en Teclas la app lo llama «Borrar una unidad»), y sumar se puede hacer con `POST /api/caja/ticket/productos {producto_id, multiplicador: 1}`, que agrupa en la misma línea cuando `agrupar_escaneos` es `true` (así está en `config/features.json`) y coinciden producto, precio unitario y unidades por pack (`dominio/ticket.go`, `Venta.AgregarProducto`). Límites: (a) una línea de **pack** (precio de pack) no agrupa con un agregado por ID si este entra como unidad; (b) con `agrupar_escaneos=false` crearía otra línea; (c) **pesables, genéricos de importe libre, ajustes, señas y envases** no se pueden sumar así. Si se quiere un «+» que valga para cualquier línea agrupable sin esos casos raros, convendría un endpoint chico `POST /api/caja/ticket/items/{id}/sumar` (mismo contrato que `supr`). Para pesables y genéricos el «+» no se muestra. No hay tecla para «+1» en `config/atajos.json` (hoy se re-escanea o se usa el multiplicador `N*`).
- **«Sin internet»** (7.1, 18.1): necesita un estado de conectividad a internet que hoy el backend no expone (D2-4 lo dejó para otra tarea).
- Lo demás es solo frontend.
