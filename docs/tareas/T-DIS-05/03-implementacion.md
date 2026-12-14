# T-DIS-05 — Implementación

## Tanda 0 — `POST /api/caja/ticket/items/{id}/sumar` (1.2)

Hecho según la decisión 10 del Dueño (cambia el plan): el «+» es igual que escanear de nuevo.

- `dominio/ticket.go`: `Venta.ItemSumable(itemID)` valida (venta EnCurso, línea existente y > 0, solo `PRODUCTO`; pesable, genérico, ajuste, seña y envase se rechazan con `DatosInvalidos` rioplatense). No suma: la suma la hace `AgregarProducto` con multiplicador 1, así que el agrupado no se duplica.
- `servicio/ticket.go`: `SumarItem` (mismas guardas que `SuprimirItem`: turno, `ticketEditable` → `cobro_en_curso`, dispositivo), vuelve a leer el producto del catálogo y llama a `AgregarProducto(prod, 1, agruparEscaneos)`. Sin auditoría.
- HTTP: `sumarItem` + ruta `POST /api/caja/ticket/items/{id}/sumar` (respuesta `respuestaVenta`).
- Frontend: `sumarItem(itemId)` en `lib/ticket.ts` + test Vitest.

Desvíos del plan:
- Ya no hay `SumarUnidad` ni suma «al precio de la línea»: se suma al precio de hoy; si cambió o hay oferta/ajuste, nace una línea nueva (como un re-escaneo). Una línea con oferta o ajuste ya no se rechaza.
- Nuevo método de puerto `BuscarActivoPackPorID(id, unidadesPorPack)` (pos `Catalogo`, catálogo `servicio`/repo sqlite, falso): para re-escanear un pack hace falta su precio de pack, y `BuscarActivoPorID` solo da la forma suelta. Sin tablas ni migraciones: toma el primer código de pack del producto con esas unidades y precio de pack. Un «pack sin precio» se guarda como unidades sueltas, así que su «+» suma 1 unidad.
- Producto dado de baja o ya no NORMAL: «Ese producto ya no se puede sumar: escanealo de nuevo.»
- Las pruebas se escribieron junto con el código (no antes).

Pruebas: `dominio/sumar_item_test.go`, `servicio/sumar_item_test.go` (común, pack, precio cambiado, pesable, sin turno, inexistente, cobro abierto, sin auditoría), `adaptadores/http/ticket_test.go` (contrato, códigos, método, sesión), `frontend/src/lib/ticket.test.ts`.

## Tanda 1 — ayudas de specs (sin cambio visible)
- `frontend/e2e/ayudas.ts`: `TITULO_COBRO` («Cobrar venta»), `elegirMedio(page, medio)` (tecla 1–5 de hoy), `elegirCuenta(panel, id)` (`selectOption` de «Cuenta de cobro») y `elegirClienteCC(modal, id)` (`selectOption` de «Cliente»).
- 31 specs pasan a usarlas, sin cambiar lo que verifican (reemplazo mecánico; `Alt+1` de `caja-diseno` no se toca porque no elige medio).
- No se hicieron (quedan para la tanda que cambie el texto, con cambio puntual): `TXT_CODIGO_INEXISTENTE`, `BOTON_CREAR_PRODUCTO`, `BOTON_BUSCAR`, `cantidadLinea`, botones de espera. Hoy se repiten poco o con textos distintos por spec; en la tanda 3 y 5 se centralizan junto con el cambio.
- `selectOption` de `cc-medio`/`cc-cuenta`, `caracterizacion-cobro-errores` (campos por tramo) y el selector de terminal quedan como están (la tanda 5/6 los toca con su propio cambio).
- Verificación: `make lint` verde; `make test-e2e` con las 31 specs: 262 pruebas en verde (15,7 min).

## Tanda 2 — caja: ticket (2026-12-13)

Archivos: `components/caja/CajaTicket.svelte`, `lib/lineaTicket.ts` (+ Vitest), `stores/ticket.svelte.ts` (`seleccionManual`, `sumarItem`), `views/CajaPC.svelte`, `components/PanelGenericos.svelte`. `config/atajos.json` y backend sin cambios. Capturas lado a lado en `pos-rediseno/t-dis-05/t2/` (`lado-Main.png`, `lado-Caja1920.png`).

Resueltas: 1.1 (✕ solo en la seleccionada, con `Supr` visible con Alt), 1.2 (botón `+`, `item-sumar`, ≥ 44 px, `tabindex=-1` y sin robar foco; solo en productos y packs), 1.3 (arriba→abajo, scroll al último), 1.4 («3×» solo si > 1), 1.5 (columna de 2,25 em), 1.6 y 1.7 («$1.100 c/u», «0,250 kg × $12.000/kg», «Importe libre», «Pack de 6»), 1.8 (sin «Último»; amarillo #FFF1C2 y negrita), 1.9 (sin selección a la vista hasta tocar o ↑/↓; Supr sin selección actúa sobre el último, como antes), 1.10 (una sola fila de encabezado), 1.13 (ya sin doble borde en el ticket), 1.19 (código «101» y una línea «$12.000/kg · $1.200/100 g»), 2.2/2.3 (panel de 24,5 em / 30 em: sin superposición a 1366; a 1920 «Fiambres»… ya no pisa el código).

Quedan:
- La columna de la ✕ es de 6 em (no 2,75 em) para que quepan `+` y ✕: el importe queda ~3 em más a la izquierda que en el lienzo.
- 1.12 (placeholder), 1.11 («Total»), 1.14–1.17, 1.13 del campo Código, avisos, menús, «Cobrar»: tandas 3+. En la captura se ven distintos por eso.
- 2.1 (escala): ya era 16/20 px; sin cambios.
- Pesables: se deja sin efecto la decisión 2 de T-DIS-02 (nombre y kg a 30 px) porque el lienzo los dibuja como filas normales con el detalle «0,250 kg × $/kg» (relevamiento 1.5). **El Dueño debería confirmarlo.**
- «Pack de 6» no se vio en la captura (el escaneo del EAN de pack no entró en el ejemplo); está cubierto por Vitest.

Specs ajustadas por el cambio de texto/estructura: `caja-diseno-ticket` (nuevos casos y reemplazo del de 30 px), `caja-ticket` («4×», sin «x1», último no seleccionado), `caja-pesables` («2×», «101» sin «PLU», «$/100 g» sin espacios, Supr sobre el último), `caja-busqueda` y `caja-modos` («3×»/«4×»; en `caja-modos` el toque en la fila se despacha con `dispatchEvent` porque la primera fila queda bajo el desplegable de búsqueda hasta la tanda 3).

### Tanda 2, segunda pasada (pedido del coordinador)
- Barra verde con «Total» visible; el nombre accesible sigue siendo «Cobrar $X» (`aria-label`).
- Columna de acciones de 2,75 em: en las filas no seleccionadas el importe queda donde lo pone el lienzo; solo en la fila seleccionada con `+` la última columna pasa a `auto` y el importe se corre.
- Encabezado como el lienzo (misma grilla de columnas; «CANT.» y «N ARTÍCULOS · kg» seguidos). El lienzo los pisa («CANT9»); acá quedan juntos sin pisarse.
- Panel: tarjeta del pesable con código «101» a la derecha y una línea «$12.000/kg · $1.200/100 g». Capturas nuevas en `pos-rediseno/t-dis-05/t2/`.
- Quedan: a 1920 el nombre «Verdulería» queda justo contra su código «04» (el panel de la app es un poco más angosto por el padding); y el nombre de pesables en dos renglones a 1920 («Jamón cocido»). Pesables a 30 px: se dejan como están a pedido del coordinador, pendiente de consulta al Dueño (el kg se ve en el detalle y el nombre sigue normal; ver arriba).

## Tanda 3 — caja: estados, barra y menús (2026-12-13)

Archivos: `views/CajaPC.svelte`, `components/caja/{CajaCabecera,CajaResumenTurno,CajaAvisos,CajaTicket,CajaAccionesTicket,MenuCaja,PanelTeclas}.svelte`, `components/PanelBusqueda.svelte`, `stores/busquedaCaja.ts`, `stores/cobroCaja.svelte.ts` (`soloEfectivo`). `config/atajos.json`, `teclado/` y backend sin cambios. Capturas lado a lado (lienzo | app) en `pos-rediseno/t-dis-05/t3/lado-<Pantalla>.png` (Main, Caja1920, CajaVacia, CajaBusqueda, CajaError, CajaMas, CajaTeclas, CajaCierres); spec temporal borrado.

Resueltas: 1.11 («Total» ya estaba), 1.12 y 1.13 (placeholder «Escaneá o escribí un código», peso normal, sin doble borde: `sin-aro`), 1.14 y 8.5 (botón «Buscar» con `A`; abre la búsqueda de artículo, que busca por nombre, marca, referencia o código), 1.15 (barra sin íconos), 1.17 (sin la fila bajo la barra: «Prueba de memoria» y «Prueba de teclas» pasan al menú Gestión, grupo Ayuda; «H Ayuda» queda `sr-only` con `pie-caja`), 1.18 (nombre de la pantalla y «Abrió … · hh:mm» solo `sr-only`; `resumen-turno` sigue como señal de las specs), 2.2 a 1920 (el `md:` ganaba a `min-[1600px]:`: panel de 30 em), 3.1 a 3.5 (tarjeta verde con «Vuelto» a 4 em, «Cobrado $X en efectivo · hh:mm», «Reimprimir» `P` en lugar de «Cerrar»; ícono y «Escaneá un producto para empezar otra venta»; «Ticket nuevo»; en ventas sin efectivo la tarjeta muestra «Venta #N cobrada» y el total), 4.1 a 4.5 (el campo principal pasa a «Nombre» —o «Referencia» con `B`— con fondo crema y borde ámbar; `PanelBusqueda` se superpone a la celda del campo y deja un desplegable flotante con nombre, marca en gris y precio, y el pie del lienzo; modo, foco y lector sin cambios: el input sigue siendo `#campo-busqueda` y el panel `panel-busqueda`), 5.1 a 5.4 (aviso rojo bajo el campo dentro de la columna, texto del lienzo, «Crear producto» y ✕ «Cerrar aviso»; el campo muestra el código en el placeholder y borde rojo hasta la próxima lectura; el valor del input sigue vacío para no romper RN-15), 6.2 y 6.3 («pide PIN» en Descuento, Cancelar ticket en rojo), 8.1 a 8.4 (panel de teclas centrado, 15 acciones del lienzo más «Elegir línea», «Multiplicar» y «Buscar por referencia»; «Teclas» amarillo también con Alt), 9.1 a 9.5 (grupos, orden y textos cortos del lienzo, «Fondo fijo» con `F`, «pide PIN» en Abrir cajón).

Cambios de specs (centralizados en `e2e/ayudas.ts`: `TXT_CODIGO_INEXISTENTE`, `RE_CODIGO_INEXISTENTE`, `TXT_NADA_AGREGADO`, `BOTON_CREAR_PRODUCTO`, `BOTON_CERRAR_AVISO`, `BOTON_BUSCAR`, `BOTON_REIMPRIMIR`, `TXT_ESCANEA_EMPEZAR`, `TXT_PLACEHOLDER_CODIGO`): `caja-diseno-estados` (nuevos casos de campo, búsqueda, menús, teclas y barra), `caja-diseno` (resumen del turno `sr-only`; el panel de teclas ya no «no tapa Cobrar»: como el lienzo cubre parte del Total pero no atrapa toques, se prueba `pointer-events: none`), `caja-diseno-ticket` (la lista flotante es `lista-busqueda`), `caja-busqueda` (las filas ya no muestran referencia ni código), `caja-modos`, `caja-ticket`, `caracterizacion-modales`, `productos-etiquetas`, `caja-balanza` (botón «Crear producto» y texto «No existe el código N.»). Los títulos de diálogo «Crear producto ahora» no se tocan (T-DIS-04).

Pendientes y por qué:
- «Sin internet» (7.1): decisión 4, otra tarea.
- 1.21 a 1.23 (aviso azul de transferencia sin venta, «2 sin facturar», «Cobros recibidos sin venta · 2 nuevos»): dependen de datos; el estilo del aviso azul no se verificó con datos reales.
- «Fondo fijo» con el turno ya abierto avisa «Ya hay un turno abierto.» (mismo texto que responde el backend); con el turno cerrado abre el modal de apertura. El lienzo no define este caso.
- El lienzo pisa «CANT9» en el encabezado; acá quedan separados (ya anotado en la tanda 2).
- Los otros avisos de la banda (impresora, QR, tope, reimpresión) conservan su estilo; solo cambiaron de lugar (dentro de la columna del ticket, bajo el campo, con turno abierto).
- «Total» con `Espacio` bajo el panel de teclas: se ve con Alt, como el lienzo.

## Tanda 4 — cobro: base y efectivo (2026-12-13)

Archivos: `lib/montoEntrada.ts` y `lib/tecladoNumerico.ts` (nuevos, con Vitest), `components/ModalCobro.svelte`, `cobro/{MarcoCobro,CobroPie,PanelEfectivo}.svelte`, `teclado/caja.ts` + `despachoCaja.ts` (acciones `medio_anterior`/`medio_siguiente`, contexto `cobroMedioCambiable`/`cobroDigitosEligen`, con tests), `views/CajaPC.svelte`. `config/atajos.json` y backend sin cambios. Captura lado a lado en `pos-rediseno/t-dis-05/t4/lado-Cobro.png` (coincide salvo datos de ejemplo y las notas «Sin cuenta»/«(Sin cliente asignado)», que se mantienen por ADR 0028); spec temporal borrado.

Resueltas: 10.1 (abre con Efectivo elegido y foco en «Recibido»; desde otro medio, `elegir*` vuelve y cambia sin paso selector), 10.2 («Cobrar»), 10.3 (✕ gris 48 px), 10.4, 10.5 (monto «$25.000» mientras se escribe; se guarda como entrada canónica «25000» y viaja en los mismos centavos), 10.6 y 10.7 (teclado numérico de 12 teclas, ≥ 44 px, `tabindex=-1` y sin robar foco; billetes 2 columnas), 10.8 («Justo» verde, «Borrar» gris), 10.9 (vuelto que llena el alto), 10.10 (sin «Cambiar medio» ni «Enter cobra sin imprimir»/«Se imprimirá…»), 10.11 («Cobrar e imprimir» + verde «$X ✓», nombre accesible «Cobrar $X»; los medios integrados conservan «Cobrar con QR…», tanda 5). Pie y encabezado del marco (título 22 px, pie `bg-suave`) valen también para los demás cobros.

Teclado (decisión 7): ↑/↓ cambian de medio con un solo medio (saltea los deshabilitados; no da la vuelta); 1–5 eligen medio solo con «Recibido» vacío (otros medios: con el foco fuera de un campo). Desvío: con el foco en un `<select>` las flechas siguen siendo del select. La tecla «.» escribe la coma decimal; los puntos pegados o escritos en el campo son miles («13.000» = 13000).

Único toque fuera del alcance: `lib/tramosCobro.recibidoDe` ignora la coma final («1250,» mientras se escribe). Es necesario para el vuelto en vivo.

Cambios de specs: `TITULO_COBRO` pasa a `/^Cobrar$/` (exacto); nuevo `LABEL_RECIBIDO` («Recibido en efectivo», en 7 specs; el cobro de cuenta sigue con «Efectivo recibido», tanda 6); `cobro-diseno` (apertura con Efectivo elegido, valor «$5.000», 5 casos nuevos); `caja-cobro` (el error de importe ahora se prueba con «999999999», porque «13.000» se formatea); `configuracion` (usa `NOMBRE_CONFIRMAR_IMPRIMIR`).

Pendiente / riesgo para el Dueño: con la decisión 7, al escribir a mano un recibido que empieza con 1–5 (por ejemplo 5000) el primer dígito elige medio (el 5 intenta Fiado). Se evita con el teclado en pantalla, los billetes o «Justo»; si molesta, la alternativa es dejar 1–5 solo con Alt. En mixto el panel de efectivo no muestra teclado numérico hasta la tanda 6. `ayuda H`/`teclasVerificar` y `CHANGELOG` quedan para el cierre.

## Pasada 4b — decisión 13, diferencias del comparador y cobro de cuenta (2026-12-14)

**Decisión 13 (reemplaza la 7).** `teclado/caja.ts`: los dígitos sin Alt nunca eligen medio (ni en el selector); `Alt+1…Alt+5` eligen Efectivo/Transferencia/QR/Tarjeta/Fiado (`medioPorAlt`, con `no_disponible` si el medio no tiene cuenta o el fiado está apagado) con un solo medio y sin cobrar, también con el foco en un campo; ↑/↓ siguen igual. Con el cobro abierto la rama del modal resuelve antes, así que `Alt+N` nunca cambia la pestaña del panel (Vitest y e2e). Se borra `cobroDigitosEligen`/`digitosEligenMedio`. `<kbd>` de cada medio: «Alt+1»…«Alt+5» (`lib/listaMedios`). Ayuda H: tres filas fijas nuevas (`FILAS_MEDIO_COBRO` en `teclado/mapa.ts`: «Alt+1…Alt+5», «↑ ↓», «0…9 escribir el monto»); `teclasVerificar` describe 1–5 como monto y Alt+N como medio en el cobro.
- Desvío: `config/atajos.json` **no cambia**: los medios no figuran ahí y el catálogo de acciones vive en el backend (`shared/atajos`), fuera del alcance. Si el Dueño quiere que `Alt+1…5` del cobro se puedan reasignar, hace falta una acción nueva en el catálogo (backend).
- Pruebas primero: `caja.test.ts`, `cobroQR.test.ts`, `listaMedios.test.ts`, `mapa.test.ts` fallaron antes del cambio. e2e: `elegirMedio` usa `Alt+N`; `cobro-diseno` (dígitos con «Recibido» vacío escriben «$52», Alt+2/Alt+1/↑/↓, Alt+5 sin cliente, pestaña del panel intacta, kbd «Alt+1»); `caja-modos` (8 filas fijas).

**Comparador (efectivo, 11 diferencias).** Aplicadas con los valores pedidos: botones de medio (alto `3.2942em` = 56 px, padding 14, gap 12, radio 12), `--color-velo: rgb(27 29 31 / 0.48)`, `text-tinta` en el diálogo, Recibido `h-[calc(4.5em+5px)]` (77 px), `leading-[normal]` en «Medio de pago», «Recibido en efectivo» y «Vuelto», cabecera/pie `calc(4.5em+1px)`/`calc(5.5em+1px)`, «Cobrar e imprimir»/«Confirmar a mano» (`3.5295em` = 60 px, padding 22, radio 12), «+ Pagar una parte…» (48 px, 15 px, `#3A3D40`, sin partir), input `px-[2px] py-[1px]`, nota `0.706em`. Desvío mínimo: `3.2942em`/`3.5295em` en lugar de `3.294`/`3.529` para que el alto no quede en 55,99/59,99 px (las specs piden ≥ 56/60). El velo y el marco valen también para el cobro de cuenta y las esperas (mismo `MarcoCobro`, sin cambiar sus props).

**Cobro de cuenta.** «Paga ahora» (4.75em) coincide con el marco nuevo (lado a lado: misma altura y posición). `e2e/ayudas-cc.ts` pasa a `e2e/ayudas.ts` (se borra el `elegirClienteCC` viejo del `<select>`) y las 5 specs importan de ahí. `lib/cobroCuentaVista.ts` usa `entradaDesdeTexto`/`sinComaFinal` de `lib/montoEntrada.ts`; `ModalCobroCC` y `TecladoCC` usan `formatearEntrada`, `aplicarTeclaNumerica` y `TECLAS_NUMERICAS` (se borran `entradaCC`, `formatearEntradaCC`, `TECLAS_CC`, `aplicarTeclaCC`; sus vectores siguen en `cobroCuentaVista.test.ts` contra las funciones comunes).

**Verificación.** Lado a lado en `pos-rediseno/t-dis-05/t4b/lado-{Cobro,CobroCuenta}.png`: coinciden salvo datos (notas «Sin cuenta»/«(Sin cliente asignado)» por ADR 0028; en el CC solo el chip Efectivo porque el backend de capturas no tiene cuentas, más las filas conservadas de `03-cc.md`). Spec temporal borrado. Vitest 3222 y `make lint` en verde. e2e con las 31 specs que abren el cobro o el cobro de cuenta, en 3 corridas: 1.ª 265 verdes y 3 rojas (`caracterizacion-atajos` y `cuentas-mp` elegían el medio con `1`/`2`/`3` sin Alt: pasan a `Alt+1`/`elegirMedio`, igual que `consultar-ventas` e `informe-ventas`; `caja-balanza` falló una vez por orden y pasó sola); 2.ª esas specs: verdes salvo `cuentas-mp` (corregida); 3.ª las 31 specs: 288 verdes.

## Mixto — tanda 6 (2026-12-14)

Archivos: `lib/resumenMixto.ts` (nuevo, con Vitest: `resumenMixto`, `tramoAlTocarMedio`, `tramoVecino`, `tramoDeSelector`, `etiquetaMedio`), `lib/listaMedios.ts` (`visible`, `conTramo`), `components/ModalCobro.svelte`, `cobro/{CobroSelector,CobroSumar,PanelEfectivo}.svelte`. `tramosCobro`, backend y los paneles digitales sin cambios. Lado a lado en `pos-rediseno/t-dis-05/t6m/lado-CobroMixto*.png` (1: QR cobrado + efectivo, como el lienzo; 2: menú abierto; 3–4: tramos a la vez; 5: parcial con menú). Spec y config temporales borrados.

Resueltas: 16.1 (columna izquierda con «Ya pagado» —una fila «✓ QR $15.000» por pago aprobado— y «Falta»; en mixto sin cobrar, «Otros medios» con los otros tramos y «Falta» = lo que cubre el medio que se ve; un tramo por vez en el panel, los demás quedan ocultos con `hidden`), 16.2 (el verde muestra lo que falta cobrar: `aCobrarCentavos`), 16.3 (un solo medio marcado: el del tramo visible; los medios sin tramo, punteados y deshabilitados; los que tienen tramo se tocan para verlo, y tocar otra vez el mismo medio pasa al siguiente tramo de ese medio), 16.4 (menú flotante hacia arriba que no mueve ni achica la lista; tocar fuera lo cierra), 16.5 (efectivo de mixto con el mismo teclado numérico; «Monto efectivo» y «Quitar» en una fila de 48 px), 16.6 (los tramos ya no se achican por debajo de su contenido: si aparece «Identificar cliente», la columna hace scroll en lugar de pisarse).

Teclado: con ≥ 2 tramos `medioCambiable()` sigue en true; ↑/↓ recorren los tramos (sin dar la vuelta) y Alt+N muestra el tramo de ese medio (medio sin tramo: sonido de error). Un error que apunta a un tramo oculto (selector `[data-tramo]` o error de `armarTramo`) lo trae al panel antes de avisar.

Desvíos:
- Con «Ya pagado / Falta» a la vista, «+ Pagar una parte con otro medio» pasa al pie (a la izquierda, en dos líneas): en la columna no entra junto con la lista de 56 px (508 > 488 px). El lienzo no lo dibuja en ese estado; sin él no se podría partir el resto.
- «Otros medios» (no está en el lienzo): el lienzo solo dibuja el mixto secuencial; para los tramos todavía sin cobrar no se usa «Ya pagado» (sería falso, decisión 1).
- La nota «(Sin cliente asignado)» en Fiado se mantiene (ADR 0028).

Cambios de specs: `cobro-diseno` (el caso de tanda 5 pasa a tanda 6: menú flotante sin mover la lista, un medio por vez, «Otros medios/Falta», teclado en efectivo de mixto, ↑/↓ entre tramos); `cobro-mixto-digital` (`cobro-total` = restante, «Ya pagado ✓ QR», se carga el monto del tramo visible y el otro se completa solo); `caja-cobro` y `caracterizacion-cobro-errores` (ídem: se carga el tramo que se ve o se cambia tocando el medio).

## Correcciones F4 (2026-12-14)

- Esc / Alt+V con el buscador de clientes abierto en el cobro de cuenta cierra solo el buscador (`ModalCobroCC.volverDelBuscador()`, llamado desde `cancelarModalActivo` en `CajaPC.svelte`); el segundo Esc cierra el cobro. Spec nueva en `e2e/cobro-cc-diseno.spec.ts` (falló antes del arreglo).
- Vitest en `teclado/caja.test.ts`: Alt+1…5 con el cobro enviando o con `cobroMedioCambiable: false` da `ninguna` en los cinco pasos de medio (ya andaba; queda cubierto).
- Ayuda H: «0…9 escribir el monto» sale una sola vez (solo `FILAS_MEDIO_COBRO`; `filasFijas` no la emite). Sin cambios.
- `config/atajos.json` no admite notas: el backend (`shared/atajos/atajos.go`, `decodificar`) rechaza claves fuera de `version`/`teclas` y `teclas` debe ser exactamente el catálogo. No se tocó; Alt+1…5 en el cobro quedan documentados en la ayuda H.
- Verificado: elegir medio es solo estado local (`ModalCobro.elegirDigital`); la orden QR/Point y la espera de transferencia nacen al confirmar. Lo prueban `cobro-qr.spec.ts` 216–229 (elegir QR + cuenta y confirmar a mano: 0 POST `/cobro-qr`) y 108–111, `cobro-point.spec.ts` 153–154 y `transferencia-automatica.spec.ts` 101–102 (la espera aparece recién tras `boton-confirmar-cobro`).

### Correcciones F4 (backend)
- `servicio/sumar_item_test.go`: `TestSumarItem_ProductoYaNoSumable` (producto desactivado; producto con tipo PESABLE) exige `datos_invalidos` con el mensaje «Ese producto ya no se puede sumar…» y ticket sin cambios. `TestSumarItem_CobroAbierto_SinTurno_Inexistente` partida en subtests.
- `dominio/sumar_item_test.go`: caso «producto sin ProductoID» en `TestItemSumable_Tabla`.
- Mutaciones a mano en worktree: `!ok || Tipo != NORMAL` -> `!ok` falla (caso tipo); `ProductoID == nil` -> `false` falla. La reducción a solo `Tipo != NORMAL` es equivalente (con `!ok` el producto es cero y su Tipo es «»), no se puede matar.

## Correcciones del comparador (2026-12-14)

Antes: `cobro-cc-diseno`, `cobro-diseno` y `caracterizacion-atajos` en verde (70) con las correcciones F4.

- D1 caja: `py-[0.75em]` en la sección y `mt-[0.75em]` entre campo, avisos, ticket y barra (12 px como el lienzo). D2 barra 60 px (`min-h-[4em]`). D3 chip de modo 28×105 px. D4 encabezado del ticket y D5 detalle de línea con `leading-[normal]`/`leading-[1.25]` (30 y 17 px). D9 tarjeta del vuelto `leading-[normal]` (148 px; el lienzo 146 por métrica de fuente).
- D7 `.con-teclas kbd` en monoespaciada, 600 y 0.8em (igual que el `kbd` global del lienzo). D8 panel de teclas 46.5em (744 px), 15 acciones en 5 filas (paso 25,7 px); «Elegir línea», «Multiplicar» y «Buscar por referencia» quedan solo en la ayuda H.
- D12 tarjeta Manual: recuadro con `py-[1.25em]`, título `leading-[1.2]`, resumen `py-[0.5em]` y `CobroReceptor` sin `mt` (ya lo separa el `gap`): «Identificar cliente» entra entero (48 px, termina en 619).
- D13 paneles previos al envío: el verde mide 60 px (`h-[3em]`); el texto sigue siendo «Cobrar con QR $X» / «Esperar transferencia $X» / «Cobrar con Point $X» porque el lienzo no dibuja este paso; el recuadro gris (`ResumenMedio llenar`) llena la columna.
- D14 rótulos «Medio de pago» (espera) y de cuenta con `leading-[normal]`, igual que en efectivo.
- D15 «Cuotas» sin flechitas (`.sin-flechas`) y «Marca» sin el indicador nativo del datalist (`.sin-indicador`) con flecha propia.
- D16 el menú «+ Pagar una parte…» sale a la derecha del botón, sobre la columna del detalle: no tapa ningún medio.
- Sin cambios: ✕ y «Crear producto» en 44 px; aviso ámbar de `CajaSinRed`.

Lado a lado en `pos-rediseno/t-dis-05/final2/lado-<Nombre>.png` (22: caja, cobro, paneles previos, mixto con menú, esperas de QR, transferencia y Point, y rechazo). No se regeneraron `CajaSinRed`, `CobroSinRed*`, `CobroQRVencido`, `CobroFiado`, `CobroCuenta` ni `CobroMixto` (tocan solo márgenes o rótulos ya medidos en los demás). Spec y config temporales borrados.
