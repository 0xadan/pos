# Revisión visual completa del POS — 2026-12-28

Solo revisión: no se cambió código ni láminas. Encargo del Dueño: mirar todas las pantallas con capturas reales y decir qué sobra, qué está desparejo y qué se entiende mal. Complementa `2026-12-28-visual.md`.

- **Capturas marcadas:** `/home/arod/Projects/pos-rediseno/visual-completa-2026-12-28/index.html` (fuera del repo). Usa los mismos números que este informe.
- **Cómo se miró:** la aplicación real con adaptadores falsos y datos de prueba, a 1920×1080 y 1366×768. Cada hallazgo se comprobó en su captura.
- **Errores urgentes de cuentas, facturas o seguridad:** ninguno. El punto 1 junta dos pasos de plata que no piden confirmación.

## Qué se miró

| Grupo | Pantallas y estados | Hallazgos |
| :--- | :--- | ---: |
| Caja | Venta, búsqueda, consultar precio, menús, ayuda, espera, cliente, descuento, seña, alta rápida, cobros recibidos, ventas, devoluciones, informe, avisos, vista del Cajero | 39 |
| Cobro | Efectivo, transferencia, QR, Point, tarjeta, fiado, varios medios, deuda, esperas, vencidos, rechazados, Mercado Pago caído, sin internet, después de cobrar | 33 |
| Turnos | Abrir, retiro, ingreso, pago a proveedor, cierres X y Z, contar, cierres anteriores, notas, primer arranque, visor | 27 |
| Mercadería | Productos, ofertas, etiquetas, carteles, compras, pedidos, proveedores, listas, boletas, mermas, importador | 36 |
| Plata e informes | Clientes, Hoy, Informes, Cobros, Facturas, Conciliación, lotes de tarjeta | 35 |
| Configuración | Todas las secciones, copias, usuarios, Asistente, marco de Gestión | 35 |
| Precio de venta | Todas las partes donde se muestra o se carga (pedido agregado del Dueño) | 5 |

**No se miró:**

- **Cobro:** Point sin confirmar al vencer; devolver una parte cobrada con un Cajero o que la devolución falle; tocar «Cobrar con QR» sin internet.
- **Caja:** confirmar de verdad una anulación o una nota de crédito completa (sí la devolución de un producto).
- **Turnos:** el cierre con la impresora apagada (comprobado solo en el código); «Faltan» en el Cierre Z (visto en Contar el efectivo).
- **Mercadería:** fotos de internet con fotos para revisar; pagos cerrados con uno anulado.
- **Plata:** la ventana «Volver a revisar»; precios viejos en «Precios sin cambiar»; lotes ya controlados.
- **Configuración:** Mercado Pago con caja y terminal elegidas o con la clave rechazada; la espera y el resultado al recuperar una copia; pegar un certificado.

## Hallazgos

La columna «Prueba» lleva el identificador de cada hallazgo en la página de capturas, lo que ya venía de la revisión anterior (V- y N-) y un lugar del código para empezar (dentro de `frontend/src/components/` si no dice otra cosa).

### Los 10 más importantes

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 1 | **Dos pasos de plata del cobro no preguntan antes.** Con vos en la caja, un clic en «Devolver los $9.700 y salir» devuelve la plata sin preguntar ni avisar. Al cobrar una deuda por transferencia, un solo clic en «Cancelar el cobro» cancela la espera sin el aviso que sí da el ticket. (Corregido el 2026-12-28: el informe decía Esc; con Esc la búsqueda sigue, ADR 0102.) | Cambiar. Preguntar «¿Devolver $9.700?» y después decir que se devolvió. En la deuda, el mismo aviso en dos pasos del ticket. | g2-26 · g2-27 · `ModalCobro.svelte:385` |
| 2 | **WhatsApp publica un precio que nadie ofreció.** La oferta de venta cruzada sale «por $9.600», que es la suma de los tres productos. Y el combo dice «a $2.300 por $2.300». | Cambiar. En la cruzada, publicar el descuento y no un total. En el combo, el precio una sola vez. | g4-36 · g4-01 · `backend/internal/ofertas/servicio/publicacion.go:71` |
| 3 | **Si se corta la conexión al cobrar, el aviso queda tapado.** «Antes de cobrar de nuevo, fijate en Ventas» aparece detrás de la ventana de cobro. | Cambiar. Mostrar ese mismo aviso dentro de la ventana. | g2-02 · `cobro/vistaCobro.ts:128` |
| 4 | **Si se corta la conexión al cerrar el turno, no se sabe si cerró.** El turno puede quedar cerrado sin que la caja se entere. Al reintentar dice «Abrí la caja con F antes de vender.», y con la ventana bajada el error ni se ve. | Cambiar. Decir «No sabemos si el turno se cerró. Tocá Reintentar: no se cierra dos veces.», pegado al botón. | g3-26 · g3-27 · `ModalDeclaracion.svelte:405` |
| 5 | **Al recuperar una copia, «Volver» es el botón que pisa los datos.** En todo el sistema «Volver» es salir sin hacer nada. Ahí reemplaza lo de hoy por la copia. | Cambiar. Botón «Recuperar la copia del 26/12» y palabra RECUPERAR; «Volver» para salir. No se saca ningún aviso. **Decidido antes:** ADR 0087 (la palabra VOLVER). | g6-26 · `configuracion/RecuperarCopia.svelte:168` |
| 6 | **Cuando algo no carga, la pantalla dice que no hay nada.** Cobros muestra $0 y «Apagada»; Clientes, «Todavía no cargaste clientes.»; Productos y Ventas, que no hay. | Cambiar. Con error: «No se pudieron leer…» y «Reintentar», sin ceros ni texto de vacío. | g5-01 · g5-05 · g4-28 · g1-27 · `views/CobrosRecibidos.svelte:497` |
| 7 | **Cierre Z: las facturas que se van a pedir quedan escondidas abajo.** Hay que bajar para verlas, y la columna derecha está vacía. | Cambiar. Pasarlas a la columna derecha. No se saca ningún aviso. | g3-12 · `ModalDeclaracion.svelte:626` |
| 8 | **Un retiro mayor que lo que hay en el cajón se registra sin avisar.** «Queda después» da negativo en letra común. | Cambiar. Avisar «Es más de lo que hay en el cajón. Revisá el importe.», sin bloquear. | g3-01 · `cierre/EfectivoCajon.svelte:41` |
| 9 | **Teclas y explicaciones escritas de más en la caja.** «↑ ↓ elegir», «Esc volver», «Enter: pagó justo» están fijas en pantalla. Y al mantener Alt, la caja y el cobro se agrandan y todo salta. | Sacar. Sacarlas (siguen en la ayuda H), dejar el cartel de Alt en un renglón y que Alt no mueva nada. | g1-01 · g1-02 · g1-03 · g1-06 · g1-07 · g2-04 · g2-05 · `caja/PanelTeclas.svelte:12` |
| 10 | **El precio de venta: amarillo en unas partes y blanco en otras.** En Consultar precio, pesable y cobro es amarillo entero. En la ficha es amarillo con el campo blanco; en el alta rápida y en el grupo, blanco. | Cambiar. El mismo recuadro todo amarillo, con borde azul fino donde se escribe. En Ofertas dejarlo blanco. **Decidido antes:** 0159 p. 6; 0161 p. 20. | g7-01 · g7-02 · g7-03 · g7-04 · `productos/BloquePrecioProducto.svelte:416` |

### Las secciones iguales entre sí: una regla por tema

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 11 | **Regla: para salir sin hacer nada, siempre «Volver».** Unas ventanas dicen «Volver» y otras «Cancelar». «Cerrar» a veces es azul y a veces blanco. | Cambiar. «Volver» donde se carga algo y «Cerrar» donde solo se mira, siempre con la misma forma. | g4-25 · g5-19 · g6-04 · g3-21 · `productos/ModalGrupoNuevo.svelte:208` |
| 12 | **Regla: si algo no carga, el mismo cartel con «Reintentar».** Hay al menos cinco formas, y en varias no hay botón para probar de nuevo. | Cambiar. El cartel rojo de siempre con el botón adentro, y sin dibujar tablas vacías. | g5-06 · g5-07 · g5-30 · g4-05 · g1-28 · g3-10 · g3-16 · g6-25 · `views/Conciliacion.svelte:50` |
| 13 | **Regla: mientras carga o guarda, decirlo.** Ofertas, Compras y Configuración quedan en blanco. Al guardar, el botón solo se aclara. | Cambiar. «Cargando…» y «Guardando…» en todas. | g4-04 · g6-33 · g6-18 · `compras/ListaCompras.svelte:197` |
| 14 | **Regla: el error de un dato, debajo de su campo.** Sale abajo, arriba o lejos según la ventana. En «Cliente de la venta» además hay que escribir el nombre dos veces. | Cambiar. Campo en rojo y el texto debajo. Un error del sistema va en el cartel de arriba. | g5-20 · g6-06 · g6-30 · g3-13 · g1-36 · g2-09 · g2-33 · `clientes/ModalCliente.svelte:101` |
| 15 | **Regla: lo que no se puede deshacer, rojo lleno al confirmar.** «Cancelar el ticket» es rojo lleno; «Anular la venta» y «Devolver», solo borde. «Dar de baja» tiene tres formas. | Cambiar. Borde rojo para abrir, rojo lleno para confirmar. | g1-34 · g6-05 · `ModalDevolucion.svelte:618` |
| 16 | **Regla: todo botón se ve como botón, en todas las filas.** En Ofertas y Pagos aparecen solo en la fila elegida. En otras partes parecen texto o un campo. | Cambiar. Botón con borde y siempre a la vista. WhatsApp con dos nombres, no cuatro. | g4-20 · g4-21 · g2-16 · g3-17 · g6-08 · V-7, N-13 · `compras/agenda/Agenda.svelte:195` |
| 17 | **Regla: cobrar una deuda igual que cobrar un ticket.** Cambian los medios, el pedido de factura, el alto de los botones y hasta el nombre de la ventana. | Cambiar. Las mismas piezas del ticket y un solo nombre: «Cobrar una cuenta». | g2-06 · g2-07 · g2-19 · g2-20 · g2-21 · N-6 · `ModalCobroCC.svelte:893` |
| 18 | **Regla: cada cosa con un solo nombre.** «Contar la caja», «Contar el efectivo» y «Resultado del arqueo» son lo mismo. También el Cierre X, la deuda inicial y «Ventas»/«Tickets». | Cambiar. Un nombre por ventana, igual en el menú, en la ayuda y en el título. | g3-08 · g3-09 · g1-20 · g5-16 · g5-12 · `ModalDeclaracion.svelte:124` |
| 19 | **Regla: «Guardar» y el botón de crear, siempre en el mismo lugar.** Cambian de lugar, de nombre y de ícono según la sección. En Asistente e IA hay dos «Guardar» a la vez. | Cambiar. Crear arriba a la derecha; nombres parejos («Cuenta nueva», «CUIT nuevo»); tilde solo al confirmar. | g6-24 · g6-17 · g6-31 · g5-21 · N-3, N-12 · `configuracion/Cuits.svelte:178` |
| 20 | **Regla: las ventanas no saltan.** Las de la caja suben y bajan cuando cambia lo que tienen adentro. | Cambiar. Borde de arriba fijo, como ya elegiste para el cobro. | g1-11 · `base/Ventana.svelte:148` |
| 21 | **Regla: la plata y el precio por kilo, de una sola forma.** «$12.000/kg», «$12.000 el kilo» y «$1.200/100 g». El menos va con y sin espacio. Un precio sugerido sale sin «$». | Cambiar. «el kilo» en todos lados, «−$4.500» sin espacio y siempre con «$». | g1-22 · g5-34 · g4-32 · g3-11 · V-3 · `caja/BotonProducto.svelte:27` |
| 22 | **Regla: fecha y hora de una sola forma.** Hay seis formas de mostrarla y dos de cargarla, una con el calendario del navegador. | Cambiar. «Hoy 10:40», «28/12 10:40» y el año solo si no es este. Para cargar, «dd/mm/aaaa». | g6-29 · N-2, N-8 · `configuracion/ModalComisiones.svelte:295` |
| 23 | **Regla: no cortar textos si hay lugar.** Se cortan nombres de productos, negocios, medios y fechas con espacio libre al lado. | Cambiar. Dar el ancho libre a la columna de texto; si no entra, dos renglones. **Decidido antes:** 0161 p.33 (Sí): el renglón «Te deben» va en esa tarjeta. El corte a 1366 es nuevo.. | g5-31 · g1-33 · g1-37 · g5-11 · g5-24 · g5-29 · g6-32 · g4-34 · V-5 · `views/FacturacionPendiente.svelte:300` |
| 24 | **Regla: el encabezado en un solo renglón.** En la pantalla chica, Informes y Conciliación ocupan dos. Los filtros van en tres lugares distintos. | Cambiar. Acortar los nombres de las pestañas para que entren. | g6-35 · V-6 · `control/BotonesInforme.svelte:60` |
| 25 | **Regla: el título no repite la pestaña ni la tabla.** «Productos» y al lado «Productos · 18»; «Ventas sin factura» dos veces con el mismo número. | Cambiar. La pestaña dice lo que muestra («Lista · 18») y el panel no lo repite. | g6-23 · g5-22 · g6-20 · `base/EncabezadoPantalla.svelte:1` |
| 26 | **Regla: pantalla vacía, siempre con el mismo recuadro.** Con o sin recuadro, con o sin ícono, arriba o al centro. | Cambiar. La pieza de vacío que ya existe, en todos lados. | V-2, N-10 |
| 27 | **Regla: el botón apagado y el borde punteado.** El apagado sale punteado, azul lavado o desteñido. Y el punteado se usa también en botones que andan. | Cambiar. Un solo aspecto de apagado, y el punteado solo para eso. | g6-34 · V-1 · `configuracion/DatosFiscalesCuit.svelte:141` |
| 28 | **Regla: los filtros con una sola forma.** Píldoras, segmentos grandes, segmentos chicos y a lo ancho. | Cambiar. Píldoras para filtrar y segmentos para elegir una opción al cargar. | V-4 |
| 29 | **Regla: prender y apagar, siempre con llave.** En Cuentas de cobro hay casillas arriba y llaves abajo para lo mismo. | Cambiar. Llaves en los dos lados, con una línea que diga qué hace. | g6-09 · `configuracion/FlagsCobros.svelte:68` |
| 30 | **Regla: el motivo se pide igual.** En Retiro y en Ingreso los campos son distintos. En las devoluciones, la misma instrucción sale con dos frases. | Cambiar. Los mismos campos y la misma frase. «Motivo (opcional)» se queda: lo decidiste vos. **Decidido antes:** 0161 p.1 (solo el rótulo «Motivo (opcional)»). | g3-15 · g1-35 · `ModalMovimientoCaja.svelte:197` |
| 31 | **Regla: tablas, tarjetas y fichas con las mismas medidas.** Filas de 40 a 60 px, tarjetas de 82 y de 105, importes en negrita en unas tablas y en otras no, título de ficha grande o chico, IVA con botones o con lista. | Cambiar. Elegir una medida de cada cosa. Es prolijidad: no apura. | N-1, N-4, N-5, N-7, N-14 |
| 32 | **La marca de la tarjeta trae la flecha negra del navegador.** Es la única lista de la ventana de cobro que no parece del sistema. | Cambiar. Usar la lista del diseño. | g2-17 · N-9 · `cobro/PanelTarjeta.svelte:101` |
| 33 | **Informe de ventas abre con un recuadro oscuro en las pestañas.** Parece un error de dibujo. | Cambiar. Que quede marcada solo la pestaña elegida. | g1-21 · g5-27 · `ModalInformeVentas.svelte` |
| 34 | **El QR vencido cambia el ancho de los medios.** Los botones de medios se mueven al vencer. | Cambiar. La misma tira en los dos pasos. | g2-18 · `cobro/MediosEspera.svelte:36` |

### Lo que sobra: Caja y cobro

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 35 | **Caja sin turno: lo mismo cinco veces.** Título, bajada, campo, cartel y pie dicen que falta abrir el turno, con «caja» y con «turno». | Acortar. Título y botón «Abrir turno»; siempre la palabra «turno». **Decidido antes:** 0161 p.5 ya sacó «Caja cerrada» del encabezado. | g3-04 · g1-10 · `caja/CajaSinTurno.svelte:62` |
| 36 | **Las notas del turno anterior, tres veces y en plena venta.** Salen en la caja, arriba y dentro de «Abrir turno», y después otra vez mientras se vende. | Acortar. Dejar el recuadro de antes de abrir y el botón de arriba. Con un ticket cargado, no mostrarlas. | g3-05 · g1-09 · `ModalFondoFijo.svelte:164` |
| 37 | **Búsqueda: «El ticket sigue con sus 3 productos» y «Stock» vacío.** El total ya muestra que el ticket sigue, y la columna Stock no tiene nada. | Sacar. Sacar la frase; mostrar Stock solo si hay algún dato. | g1-04 · g1-05 · `PanelBusqueda.svelte:230` |
| 38 | **«25 renglones» y «24 artículos» en el mismo ticket.** Dos cuentas distintas que parecen un error. | Sacar. Dejar solo los artículos. | g1-08 · `caja/CajaTicket.svelte:171` |
| 39 | **La ventana del PIN dice tres veces que es el PIN del Dueño.** Título, texto y rótulo. | Acortar. Título con la acción y un renglón «PIN del Dueño · queda registrado». El PIN se pide igual. | g1-12 · `base/VentanaPin.svelte:54` |
| 40 | **Cancelar el ticket avisa de un pago que no existe.** La aclaración sale siempre, aunque no haya ningún pago. | Acortar. Mostrarla solo si hay un pago cargado. | g1-14 · `ModalCancelarTicket.svelte:153` |
| 41 | **Ventas avisa del tope de 200 con 7 ventas.** Y «Deshacer» explica de más la pregunta. | Sacar. Avisar solo al llegar a 200. Pregunta: «¿Qué pasó?». | g1-15 · g1-16 · N-11 · `consultar/TablaVentas.svelte:94` |
| 42 | **Seña o envase, y seña del ticket en espera.** Una frase repite el botón, y «Guardar la seña» está dos veces. | Acortar. Sacar la frase y dejar un solo botón. **Decidido antes:** 0138 (la seña del ticket en espera). | g1-17 · g1-19 · `ModalSenaEnvase.svelte:263` |
| 43 | **Alta rápida: tres aclaraciones que no ayudan.** La del pie, la del Dueño y el cartel largo del cajero. | Acortar. Dejar «El costo lo completa el Dueño.» | g1-18 · `ModalProductoRapido.svelte:347` |
| 44 | **Cobros recibidos repite la cuenta en cada renglón.** Con una sola cuenta, el nombre sale arriba y en cada cobro. | Acortar. Con una sola cuenta, no repetirla. | g1-31 · `PanelCobrosRecibidos.svelte:103` |
| 45 | **La oferta sugerida explica por qué aparece.** «Oferta porque lleva…» ocupa un segundo renglón con lo que ya está en el ticket. | Sacar. Dejar solo «Llevando… $500 menos» y «Agregar». | g1-39 · `caja/TarjetaCruzada.svelte:27` |
| 46 | **Varios medios: «Falta» tres veces y con dos números.** El recuadro, el botón y el pie no dicen lo mismo. | Acortar. Una sola vez, en el recuadro grande. | g2-03 · `cobro/vistaCobro.ts:114` |
| 47 | **Cobro sin internet: dicho cuatro veces, y no se ve «Recibió».** La tabla de medios ocupa el lugar donde se carga el efectivo. | Acortar. Dejar un aviso y mostrar «Recibió» y el vuelto desde el arranque. | g2-10 · `ModalCobro.svelte:1302` |
| 48 | **Esperas de QR, Point y transferencia.** El mismo estado en el título y en la franja, el alias dos veces, y «Mercado Pago no responde» en ámbar y en rojo. | Acortar. Una sola vez cada cosa. Quedan el importe, el reloj, «Revisar ahora» y el botón con F3. **Decidido antes:** 0128 (botón con F3 a la vista); 0160 p.7 (solo sacó «Esperando $…» del pie). | g2-11 · g2-12 · g2-13 · g2-28 · `lib/estadoVisualEspera.ts:76` |
| 49 | **Tarjeta: «Recargo $0» y cuotas dos veces.** Se lee un recargo que no hay. | Acortar. Mostrarlo solo si hay recargo; en cuotas, dejar los botones. | g2-14 · `cobro/PanelTarjeta.svelte:161` |
| 50 | **Después de cobrar: repeticiones y «Vuelto $0» gigante.** «Mercado Pago» y «Factura C» dos veces. Si pagó justo, lo más grande es un cero. | Acortar. Una vez cada dato. Sin vuelto, el total cobrado en grande. **Decidido antes:** 0160 p.9 (el renglón «Pago» queda). | g2-22 · g2-23 · `caja/DespuesDeCobrarDigital.svelte:73` |

### Lo que sobra: el resto

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 51 | **Retiro: recuadro «Efectivo en el cajón ahora —».** Para el cajero es una raya que no dice nada. | Sacar. No mostrar el recuadro cuando no hay dato. | g3-06 · `cierre/EfectivoCajon.svelte:39` |
| 52 | **Abrir, contar y cerrar el turno: preguntas y títulos largos.** Dos explicaciones seguidas al contar; el título del Cierre Z junta cuatro datos. | Acortar. Una frase al contar y «Cerrar el turno · paso 2 de 2». | g3-07 · g3-14 · g3-24 · `ModalDeclaracion.svelte:572` |
| 53 | **Primeros pasos: dos botones para terminar.** El número de paso sale dos veces y «Empezar así» hace lo mismo que «Terminar». | Acortar. Un número y un solo botón. | g3-18 · `primeruso/PrimerUso.svelte:273` |
| 54 | **Ficha de producto: costo y margen dos veces.** También «Sin foto · nombre del producto». | Acortar. Dejar «Ganás $400» y «Sin foto». | g4-06 · g4-08 · `productos/BloquePrecioProducto.svelte:472` |
| 55 | **Etiquetas: la cantidad está cuatro veces.** Pestaña, título, renglón y botón. | Sacar. Dejar pestaña y botón. | g4-09 · `etiquetas/PestanaEtiquetas.svelte:587` |
| 56 | **Ofertas: títulos, botones y avisos dobles.** El título uno arriba del otro, «Hacer el cartel» dos veces y el margen bajo con dos frases. | Acortar. Una vez cada cosa. El aviso de margen se queda, sin repetirse. | g4-10 · g4-11 · g4-12 · g4-13 · g4-29 · `ofertas/CombosSugeridos.svelte:142` |
| 57 | **Compras y mermas: rayas, columnas y vacíos de más.** Renglones con solo «—» y tres columnas para el mismo número. | Acortar. Mostrarlos solo cuando tienen un dato. | g4-14 · g4-15 · g4-16 · g4-23 · `compras/DetalleCompra.svelte:101` |
| 58 | **Listas de precios y boletas: la misma salida dos veces.** «Subir una lista» y «Cargar a mano» repetidos. | Acortar. Un botón de cada uno y otro que lleve a Configuración. | g4-17 · g4-18 · `compras/ListasCorredores.svelte:290` |
| 59 | **Facturas: notas al pie y listas repetidas.** La nota explica cada botón y la misma lista sale en dos pestañas. | Acortar. Dejar el plazo de 5 días en el aviso y un botón «Ver las 3». | g5-08 · g5-32 · g5-33 · `views/FacturacionPendiente.svelte:511` |
| 60 | **Ganancia avisa tres veces que es estimada.** Y el ícono ⓘ de las tarjetas no abre nada. | Acortar. Un solo aviso, con la causa y el botón. Sacar el ⓘ. | g5-09 · g5-10 · `rentabilidad/CuerpoRentabilidad.svelte:74` |
| 61 | **Clientes: «Dueño · Dueño» y datos repetidos en la ficha.** La deuda inicial, el plazo y la cantidad de deudores salen más de una vez. | Acortar. Una vez cada dato; en «Editar cliente», su nombre en el título. | g5-17 · g5-18 · g5-23 · `clientes/ModalCliente.svelte:161` |
| 62 | **Informes vacíos que se repiten o confunden.** Ventas ofrece «Ver este mes» cuando ya se está viendo este mes. | Acortar. Mostrar ese botón solo si sirve, y una frase por vacío. | g5-13 · g5-25 · `ModalInformeVentas.svelte:337` |
| 63 | **Configuración: «Apagado» dos veces y carteles adelantados.** Cada llave repite su estado, y el cartel de las teclas explica un error que no pasó. | Acortar. La línea dice solo la consecuencia. | g6-10 · g6-11 · `configuracion/Usuarios.svelte:241` |
| 64 | **Copias y Asistente: paneles sin nada para hacer.** «Recuperar una copia» sin acción, el motivo dos veces y rayas sueltas. | Acortar. Mostrar el panel solo cuando hay algo para hacer. | g6-13 · g6-15 · g6-21 · g6-22 · `asistente/PanelNoDisponible.svelte:38` |

### Lo que se entiende mal o hace perder tiempo

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 65 | **Después de cobrar, la factura no se ve o no se puede resolver.** Con varios medios no dice nada de las facturas (se hacen bien, lo comprobé). Si una sale rechazada, manda a Facturas pero no hay botón para ir. | Cambiar. Un renglón «Factura» por cada parte digital y un botón «Ir a Facturas». | g2-01 · g2-30 · `stores/cobroCaja.svelte.ts:206` |
| 66 | **Sin internet, «Cobrar con QR» queda prendido.** El mismo panel dice que el QR no anda. | Cambiar. Apagarlo y dejar como principal «Ya pagó: cargar a mano». | g2-29 · `cobro/MediosCobro.svelte:14` |
| 67 | **Avisos de factura del cobro que el cajero no puede resolver.** Habla de certificado y punto de venta de ARCA. Y el aviso de rubro ofrece una sola opción que el botón repite. | Cambiar. «Falta terminar la facturación de este negocio. Avisale al Dueño.» y solo el botón. Los avisos se quedan. | g2-31 · g2-32 · `ModalCobro.svelte:1169` |
| 68 | **El cierre dice «se imprimió» aunque la impresora esté apagada.** Es un texto fijo. | Cambiar. «Se mandó a imprimir» o, si falló, «No se pudo imprimir». | g3-03 · `ModalDeclaracion.svelte:609` |
| 69 | **Al cajero lo mandan a Configuración, que no tiene.** Pasa al cerrar el turno si falta la contraseña de las copias. | Cambiar. Al cajero: «No se hizo la copia de seguridad. Avisale al Dueño.» | g3-02 · `ModalDeclaracion.svelte:303` |
| 70 | **«Declarar $0» queda activo sin haber contado.** Un Enter de más declara cero. | Cambiar. Apagado hasta escribir algo; si hay $0, se escribe 0. | g3-25 · `ModalDeclaracion.svelte:114` |
| 71 | **El tope de facturación al 96 % no dice cuánta plata es.** Los montos salen solo dejando el mouse quieto. | Cambiar. Escribirlos al lado: «$9.600.000 de $10.000.000». | g5-04 · `conciliacion/PanelCuit.svelte:33` |
| 72 | **«Ventas» de Facturas no lleva a la nota de crédito.** Abre el informe de totales. | Cambiar. Que abra la ventana donde se busca la venta: «Buscar una venta». | g5-02 · U-086, que figuraba corregido · `views/FacturacionPendiente.svelte:323` |
| 73 | **Cobros sin ninguna cuenta conectada parece un día sin cobros.** No dice que falta conectar Mercado Pago. | Cambiar. Decirlo, con el botón «Ir a Configuración». | g5-26 · `views/CobrosRecibidos.svelte:497` |
| 74 | **Facturas sin internet no avisa.** Se ven pendientes sin explicación. | Cambiar. «Sin internet: las facturas salen solas cuando vuelva.» | g5-35 · `views/FacturacionPendiente.svelte:402` |
| 75 | **Una factura rechazada hoy parece atrasada.** Dice «Es del 28/12», «número reservado —» e «Intentos 0». | Cambiar. «Todavía sin número», y el aviso amarillo solo si no es de hoy. | g5-28 · `views/FacturacionPendiente.svelte:402` |
| 76 | **Informe de ventas: «Vendido $6.110» y abajo «$4.660».** La diferencia es una devolución que no se nombra. La cuenta está bien. | Cambiar. «Vendido $6.110 · devuelto $1.450». | g1-26 · `ModalInformeVentas.svelte:91` |
| 77 | **Cobros recibidos: «Facturar» apagado sin decir por qué.** Falta elegir el rubro de la cuenta. | Cambiar. Decirlo debajo del botón. | g1-29 · `lib/cobrosFacturacion.ts:252` |
| 78 | **«No es venta» se aplica con un clic y no se puede deshacer ahí.** Además queda en amarillo, como si faltara algo. | Cambiar. Botón «Deshacer» en la fila, y el texto en gris. | g1-30 · `cobros/FilaCobroRecibido.svelte:93` |
| 79 | **En Ventas, escribir en el buscador no busca.** Solo busca con Enter y no hay botón. | Cambiar. Que busque solo, como la búsqueda de productos. | g1-25 · `ModalConsultarVentas.svelte:627` |
| 80 | **Para ver los avisos hay que tocar dos «Ver».** «Ver 1 aviso más» lleva a «Ver los 2». | Cambiar. Un solo botón, con la cantidad verdadera. | g1-38 · `caja/CajaAvisos.svelte:369` |
| 81 | **Cobro: «Cliente» quiere decir dos cosas.** Es quien debe y también a nombre de quién va la factura. En tarjeta, «Se factura sola» no dice cuánto ni quién factura. | Cambiar. «Factura a: …» y el mismo texto en todos los medios. | g2-08 · g2-15 · `ModalCobro.svelte:1634` |
| 82 | **«Marcar varios»: tocar el renglón no marca.** Parece que no anda. | Cambiar. Que el clic en el renglón lo marque, como en Etiquetas. | g4-02 · `productos/ListaProductos.svelte:460` |
| 83 | **Compras: «Pagos · 1» cuenta otra cosa, y «Guardar igual» parece texto.** Las otras pestañas dicen el total; esta, solo lo vencido. | Cambiar. «Pagos · 1 vencido», y «Guardar igual» como botón dentro del aviso. | g4-03 · g4-31 · `compras/ComprasTabs.svelte:61` |
| 84 | **«Cambió hoy» en productos que nunca cambiaron de precio.** El historial dice «Sin cambios todavía». | Cambiar. No poner nada si nunca cambió. | g4-07 · `productos/ListaProductos.svelte:300` |
| 85 | **Aumentar precios deja apretar y después reta.** Sale un error rojo por algo que solo falta elegir. | Cambiar. Botón apagado y «Elegí al menos uno» en gris. | g4-19 · `lib/aumento.ts:51` |
| 86 | **Carteles y stock: avisos que no ayudan.** No dice cuál oferta queda afuera. Stock dice «apagado» aunque esté prendido. | Cambiar. Nombrar la oferta; la frase de stock, solo si está apagado. | g4-26 · g4-27 · `carteles/PanelCartel.svelte:348` |
| 87 | **Una tecla repetida se acepta sin avisar.** El choque aparece recién al guardar. | Cambiar. Avisar al apretarla. | g6-01 · `configuracion/Atajos.svelte:168` |
| 88 | **Sin tu PIN, «Usuarios y PIN» desaparece del menú.** Parece que la función no existe. | Cambiar. Dejarla y pedir el PIN al entrar. | g6-02 · `lib/gestion.ts:175` |
| 89 | **«Modo prueba» de ARCA casi no se nota.** Parece un rótulo, y esas facturas no valen. | Cambiar. Aviso con ícono: «Modo prueba: las facturas no valen ante ARCA.» | g6-03 · `configuracion/CuitFicha.svelte:269` |
| 90 | **Alias y CVU escondidos detrás de un enlace.** Va contra tu regla de fichas con todo a la vista. | Cambiar. Mostrarlos siempre. | g6-07 · `configuracion/CuentaFicha.svelte:402` |
| 91 | **«Nuevo CUIT»: después de un error, Esc no cierra.** Con el mouse sí cierra. | Cambiar. Dejar el cursor en el campo del CUIT. | g6-27 · `configuracion/CuitAlta.svelte:40` |
| 92 | **Una cuenta recién conectada dice «Revisar» en rojo.** Está bien conectada; falta elegir la caja del QR. | Cambiar. «Falta la caja del QR», en amarillo. | g6-28 · `configuracion/CuentasCobro.svelte:119` |

### Textos

| N.º | Qué pasa | Recomendación | Prueba |
| ---: | :--- | :--- | :--- |
| 93 | **La venta con nota de crédito habla en idioma de contador.** «Queda por devolver $4.660» parece una deuda con el cliente. También «NC con CAE · Saldo». | Cambiar. «Todavía se pueden devolver $4.660», «Nota de crédito por $1.450». No se saca nada. | g1-32 · `ComprobantesVenta.svelte` |
| 94 | **«¿Olvidaste el PIN?» habla de terminal, comando y sudo.** Nadie del local sabe qué hacer con eso. | Cambiar. Los mismos pasos, dichos en orden y con «Copiar». **Decidido antes:** ADR 0121 (el procedimiento). | g3-20 · g6-19 · `configuracion/PinOlvidado.svelte:31` |
| 95 | **Palabras del sistema a la vista.** «backup», fechas y nombres internos en Auditoría y en el Asistente. | Cambiar. Cambiarlas por el nombre que se usa en pantalla. | g4-22 · g5-03 · g6-12 · g6-14 · g6-16 · `publicar/ModalPublicar.svelte:358` |
| 96 | **El visor le habla al cliente con palabras del sistema.** Pasa cuando está apagado o sin conexión. | Cambiar. Mostrar solo el nombre del local y «¡Bienvenido!». | g3-22 · `views/VisorCliente.svelte:85` |
| 97 | **Frases sueltas de la caja y del cierre.** «Se calcula sobre lo cargado hasta ahora», «Lleva 1 segundos», y un importe suelto al final. | Cambiar. «No se aplica a lo que agregues después.», «1 segundo» y el importe dentro de la frase. | g1-13 · g2-24 · g3-28 · `ModalAjuste.svelte:282` |
| 98 | **Palabras distintas o raras en Mercadería.** «Unidad» y «Suelto», «Tocá un grupo», y una flecha en el título de la oferta. | Cambiar. Una palabra por cosa y «Elegí un grupo». | g4-30 · g4-33 · g4-35 · `backend/internal/ofertas/servicio/combos.go:296` |
| 99 | **Clientes y Auditoría: «Al día» en dos colores y un filtro «Todos».** El mismo cliente sale en gris y en verde. | Cambiar. Verde solo para quien no debe. Filtro: «Todas las autorizaciones». **Decidido antes:** 0161 p.27 (Sí): «al día» en gris en la lista. La columna de Deudores no entró en esa decisión.. | g5-14 · g5-15 · `auditoria/PanelAuditoria.svelte:87` |

### Para dejar como está

- El código de cada botón rápido: se usa para marcarlo con el teclado. (g1-23)
- «Sin internet: QR, tarjeta y facturas esperan» y «No hay un CUIT listo»: son avisos de plata. (g1-24)
- Los avisos de la espera que nombran Esc: evitan cortar un cobro. (g2-25)
- «Enter no cierra» en el Cierre Z: evita cerrar sin querer. (g3-23)
- «No mueve la caja» y «no manda nada solo»: aclaran qué pasa con la plata. (g4-24)
- Consultar precio, pesable, descuento, total, cobro y visor: son el modelo del precio amarillo. (g7-05)

## Lista anterior (V-, N- y R-)

- **Siguen:** V-1 a V-7 y N-1 a N-14. N-6 quedó solo en el cobro de deuda; N-13, solo en Configuración y Conciliación.
- **Corregidos:** R-1, R-2 y R-5. R-3 no volvió a aparecer. R-4 está bien a 1920, pero a 1366 «Buscar en internet» sigue cayendo a un segundo renglón.

## Dudas, para decidir o comprobar

- El Cajero ve en «Cierres anteriores» los cierres de todos, con lo vendido y la diferencia. No hay una regla que lo prohíba.
- El fiado dice «se factura cuando lo paga», pero al cobrarlo en efectivo dice «El efectivo no se factura.». Falta elegir la frase exacta.
- «Ver los datos» del Asistente es un plegable, y la regla del Dueño es no tener ninguno.
- El visor no muestra «Gracias» ni el vuelto cuando se cobra en efectivo.
- Dos ofertas iguales pueden quedar vigentes a la vez; el sistema avisa y aplica la que más le conviene al cliente.
- Si el Cajero escribe la dirección de Configuración, ve «Local y equipos» como si pudiera cambiarlo. El servidor no lo deja guardar.
- El conteo de efectivo queda cargado al cerrar la ventana con Esc y vuelve a aparecer.

## Descartado

- «Un paso salteado de Primeros pasos queda marcado como listo»: solo pasa al recargar la página.
- «Precios sugeridos sin redondear»: la base de prueba apaga el redondeo a propósito.

## Qué eligió el Dueño

Los 99 puntos, con la recomendación de cada uno (2026-12-28, «corregi todo»). Tarea FIX-20261228-visual-completa, ADR 0140. Las dudas se resolvieron el mismo día: cinco cambios y dos que quedan como están (ADR 0141).
