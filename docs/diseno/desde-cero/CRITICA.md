# Crítica formal (impeccable) · 2026-12-22

Método: dos evaluaciones independientes sobre las 165 pantallas del lienzo «POS desde cero». Puntaje: 26/40 (Aceptable).

---

# Evaluación A: crítica de diseño sin ancla — POS «desde cero» (El Molino)

Revisión de solo lectura: 80 capturas `-1920.png` vistas (todas las C- y K-) y el HTML leído donde hacía falta texto o marcado exacto. No corrí ningún detector.

## 1. Veredicto de especificidad

**Autorado en el contenido, genérico en la forma.**

- **Forma:** menú azul marino, tarjetas blancas, fila de números grandes y tabla con encabezado azul son la plantilla de cualquier panel de gestión. Cambiando los textos, Compras, Clientes, Informes y Configuración sirven para una ferretería o una clínica.
- **Gesto visual propio:** hay uno solo, la banda amarilla del total con «Cobrar» encima. El resto del sistema lo diluye usando amarillo en ocho datos más.
- **Contenido:** acá sí es de este local. Ejemplos: «Que escanee el QR de la caja», el alias `elmolino.mp` en grande con el monto exacto, la tabla «Qué se paga, de lo más viejo a lo más nuevo», el panel «¿Conviene?» de la oferta, el mapa Estrella / Gancho / Inmovilizado / A revisar, «mandale esta pantalla a tu contador».
- **Riesgo principal:** unas 90 notas de diseñador están escritas dentro de las pantallas con el mismo estilo que la ayuda real. El material no distingue qué es producto y qué es comentario.

## 2. Heurísticas de Nielsen (0–4)

| # | Heurística | Nota | Problema clave | Hallazgos que dan el próximo punto |
|---|---|---|---|---|
| 1 | Visibilidad del estado | 3 | Falta el estado «pago digital aprobado»; el menú dice «Turno desde las 08:02» con la caja cerrada; fichas sin marca de cambios sin guardar | F2, F10, F30, F35, F58 |
| 2 | Lenguaje del usuario | 3 | Rioplatense muy bueno, con fugas: «A la vista», «serie», «PV 3», «(10015)», «ms» | F31, F43, F71, F72, F23 |
| 3 | Control y libertad | 3 | Salidas ambiguas con plata ya cobrada; X activa en «No cierres esta ventana» | F35, F36, F17, F73 |
| 4 | Consistencia | 2 | Peligro tratado de tres formas, cuatro textos para «a mano», regla del amarillo rota, varios botones principales, teclas distintas en dos pantallas | F8, F9, F25, F29, F33, F34, F54, F64 (3 puntos); F23, F66, F79, F80 (4 puntos) |
| 5 | Prevención de errores | 3 | Motivos preelegidos, «Dar de baja» pegado a «Guardar», conteo «a ciegas» que no lo es | F7, F46, F49, F55, F17 |
| 6 | Reconocer antes que recordar | 2 | La vista «Alt apretado» no está dibujada; devolución a tres niveles; controles escondidos en bandas | F3, F13, F6, F56, F12 |
| 7 | Flexibilidad y eficiencia | 3 | Teclas reasignables y montos rápidos; faltan teclas visibles para medios de pago y acciones por lote | F3, F24, F59, F75 |
| 8 | Estética y minimalismo | 2 | Importes repetidos tres veces en el cobro, bandas azules en tres niveles, notas de diseñador como texto real | F1, F28, F29, F51, F44, F15, F11 |
| 9 | Recuperación de errores | 3 | Mensajes excelentes; huecos: código crudo, avisos apilados, errores sin acción | F21, F72, F74, F73 |
| 10 | Ayuda | 2 | Hay «Teclas» pero sin buscador, incompleta y contradictoria con Configuración; ayuda contextual mezclada con notas | F1, F3, F23, F24 |

**Total: 26/40.** Sólido en estados y textos; flojo en consistencia, descubribilidad y ruido.

## 3. Carga cognitiva

Fallan 3 de 8 ítems: carga **moderada**.

- **Agrupar en bloques de hasta 4 (falla):** menús de 7 y 9 ítems, ventana de Ventas con 10 acciones, ficha de producto con 7 bandas.
- **Una cosa por vez (falla):** el cobro abre ventanas sobre la ventana (negocio, receptor, rubro).
- **Pocas opciones (falla):** ver la lista de abajo.
- **Pasan:** foco único en la caja, agrupación, jerarquía en la caja, revelado progresivo.
- **Memoria de trabajo (pasa con una excepción):** F30.

Puntos de decisión con más de cuatro opciones a la vista:

- Menú principal: 12 secciones, también para el cajero.
- «Caja y turno»: 9 ítems. «Más»: 7.
- Ventana Ventas: 10 acciones, con 3 formas de revertir.
- Pestañas: Productos 7, Informes 7, Compras 6. Configuración: 9 secciones.
- Medios de pago: 5, y en `K-Efectivo-falta` se suman 4 botones repetidos más 4 billetes.
- Encabezado de la ficha de cliente: 4 acciones más «Cliente nuevo».

## 4. Recorrido emocional

- **Pico en efectivo, logrado:** el vuelto en 52 px con «Venta 1.284 cobrada» (`C-Despues-de-cobrar`).
- **Pico en digital, ausente:** no hay ninguna pantalla que diga «entró la plata» para QR, Point o transferencia (F2). Es el momento de más ansiedad del cajero.
- **Esperas:** buenas en lo verbal («Vence en 1:42», «No sabemos si pagó. Miralo en el celular del cliente»). Flojas en lo visual: ícono quieto, panel medio vacío, botón gris enorme.
- **Anular y devolver:** la consecuencia está bien dicha («Efectivo · sale del cajón $3.000»). La elección entre nota de crédito, devolución y anulación queda librada al cajero (F15).
- **Cierre de turno:** el mejor tramo. «Se cierra solo con el botón: Enter no cierra», la diferencia en rojo con palabra, y un final sobrio con venta total, cierre impreso y copia guardada. Lo ensucia la contradicción del conteo (F49).
- **Momento injusto:** al cajero se le pregunta con qué CUIT facturar y se le muestra «va por el 92 % del tope anual» con el cliente enfrente (F42).

## 5. Fortalezas

1. **Textos.** Verbo y objeto en los botones («Anotar en su cuenta», «Esperar transferencia», «Declarar $265.500»). Errores que dicen qué pasó y qué hacer. Lo incierto dicho como incierto.
2. **Cobertura de estados del cobro.** QR vencido, rechazado, sin respuesta, espera pedida, cupón repetido, transferencia ya usada, sin internet medio por medio, ticket que cambió.
3. **Paneles que razonan en el idioma del dueño.** «¿Conviene?», «Cómo sale el precio» (costo, IVA, margen, redondeo), imputación de lo más viejo a lo más nuevo, comparación «En ARCA / En tu sistema», «Hace 34 días que no se prueba recuperar una copia».
4. **Esqueleto de la caja estable.** Código arriba, ticket, total y cobrar no se mueven en 24 pantallas; el modo del teclado siempre visible.

## 6. Hallazgos

### Transversales

- **F1 · P1 · H8/H10 · unas 90 pantallas.** Párrafos `<p style="font-size:12.5px;color:#4A5766">` con notas de diseñador: «Así se ve un error:» (`C-Importe-libre`), «Otros estados: …» (`C-Producto-nuevo`, `K-Espera-Point`), «Vacío: «…»» (`C-En-espera`, `C-Notas`, `P-Ofertas`), «Son dos casos distintos…» (`Z-Cierre-bloqueado`), «Otros momentos: …» en el visor del cliente (`C-Visor`). Tienen el mismo estilo que la ayuda real. Arreglo: sacarlas del artboard o darles un estilo de anotación inconfundible, y dibujar cada estado citado como pantalla propia.
- **F2 · P1 · H1.** No existe el estado «pago digital aprobado». `C-Despues-de-cobrar` solo cubre efectivo. Arreglo: dibujar «Cobrado con QR · $30.632,50 · MP Local · Factura C saliendo / lista / en trámite» en la caja y en el visor.
- **F3 · P1 · H6/H10.** La vista «manteniendo Alt» no está dibujada en ninguna pantalla, y es el único camino para descubrir teclas sin abrir la ayuda. Arreglo: dibujar `C-Venta` y `K-Efectivo` con Alt apretado, con posición, tamaño y contraste de las insignias.
- **F27 · P1 · principio 4.** «Ana · Cajero» ve las 12 secciones, incluidas Configuración e Informes. En `L-Cobrar-efectivo` ve «Te deben en total $141.550». La matriz de `H-Usuarios-y-PIN` dice «Configuración: No». Arreglo: dibujar el menú del cajero recortado.
- **F51 · P2 · H8.** La banda azul llena se usa en tres niveles con el mismo peso: título de ventana, título de bloque y encabezado de tabla. `P-Productos` tiene 7 bandas más encabezados; `Z-Cierre-Z` tiene 4. Arreglo: título de bloque como texto 12,5/700 sobre una línea; relleno azul solo para título de ventana y encabezado de tabla.
- **F54 · P2 · H4.** Hay varios botones principales por pantalla, contra la regla «uno». Casos: `P-Productos` («Producto nuevo» y «Guardar»), `P-Producto-nuevo` (suma «Usar esta foto»), `P-Aumento`, `L-Clientes`, `I-Facturas-pendientes` («Corregir y reenviar» dos veces), `I-Cobros-recibidos` («Facturar» dos veces), `H-Cuentas-de-cobro`, `K-Espera-transferencia` («Es esta» dos veces). Arreglo: «nuevo» pasa a secundario cuando hay una ficha en edición; las acciones de fila son secundarias.
- **F64 · P2 · color.** La regla del amarillo está rota y `SISTEMA.md` se contradice («solo el total, el precio y el menú» contra «el dato principal en amarillo»). Se usa en «Nuevo total», «Importe» del pesable, «Se devuelve», «Contaste», «Ganás con la oferta», «Debe», «Total con tarjeta» y «Vuelto». Arreglo: amarillo = el importe que se dice en voz alta ahora, uno por pantalla; el resto, tarjeta blanca con número grande.
- **F65 · P2 · color.** Los colores de rubro chocan con los de estado: Fiambrería `#A1283B` con Error `#B3261E`, Panadería `#9A5B00` con Atención `#8A4B00`, Verdulería verde con Listo. Arreglo: sacar los rubros de las familias rojo, ámbar y verde, o distinguirlos por forma.
- **F66 · P2 · íconos.** Tres íconos significan demasiado:
  - El reloj: Borrador, Terminada, Anulada, De baja, «No», «No se trae», Esperando, Más adelante.
  - El triángulo: esperas y una buena noticia («Ya lo pasás», `Q-Reposicion`).
  - El wifi: «El fiado está apagado» (`L-Vacio-y-fiado-apagado`).

  Arreglo: reloj solo para tiempo, un ícono «apagado» propio, tilde para lo cumplido.
- **F68 · P2 · tipografía.** Hay 22 tamaños distintos en tres archivos (9 a 52 px, con medios píxeles) contra 8 en la escala escrita. La letra de rubro va a 10 px y los códigos a 11 px, que en pantalla son 12,5 y 13,75 px. Arreglo: colapsar a 12 / 12,5 / 14 / 16 / 19 / 32 / 44, con piso de 12 lógicos.
- **F57 · P2.** Truncados en datos clave: «Gaseosas · Alma…», «+ IVA 21 …», «Sin prove…», «cambió …» en la lista de productos, «Efectivo + Tra…» (`C-Ventas`), «Frigorífico Pala…» y «Vencido 15/1» cortado (`I-Hoy`), «Agua Villavicenci…» (`Q-Cargar-compra`). Arreglo: anchos mínimos por columna, y en la lista de productos poner primero «cambió hace 7 días».
- **F69 · P2 · desborde.** En `H-Usuarios-y-PIN` los botones «Dar de baja» quedan cortados contra el borde de la tabla. En `I-Hoy`, «+6,8 % que el martes pasado» toca el borde de la tarjeta. Arreglo: columna de acciones con ancho propio; la comparación en segunda línea.
- **F79 · P2 · accesibilidad.** La fila elegida (borde azul de 2 px) y el foco de teclado (anillo azul de 2 px) son indistinguibles en ticket y listas. `SISTEMA.md` lo deja «pendiente de programación», pero es una decisión de dibujo. Arreglo: fila elegida con fondo y barra izquierda; anillo solo para foco.
- **F80 · P2.** «El PIN tiene de 4 a 8 números» (`H-Usuarios-y-PIN`), pero todos los pedidos de PIN dibujan exactamente 4 casilleros. Arreglo: un campo enmascarado único o casilleros que crecen.
- **F9 · P2 · H4.** «Ver» a secas contra la regla propia: `C-Sin-turno` (4 veces), `Z-Abrir-turno`, `Z-Cierre-Z` («Ver», «Ver todo»), `Z-Salud` (2 veces), `Q-Compras`. Arreglo: «Ir a Facturas», «Ver los 2 tickets».
- **F25 · P2 · H4.** Cuatro vocabularios para elegir vista: pestañas subrayadas, píldoras («Más usados»), segmentado cuadrado («Todas las cuentas / Local / Verdulería») y chips de filtro. Las píldoras y el segmentado conviven en el mismo panel de `C-Cobros-recibidos`. Arreglo: pestañas para vistas, chips para filtros, segmentado solo dentro de formularios.
- **F63 · P3.** Datos de ejemplo incoherentes: el Dueño es «Adán» en `C-Usuario` y «Carlos» en el resto; la etiqueta de `P-Producto-nuevo` lleva el código de la Coca; `L-Vacio-y-fiado-apagado` muestra «Clientes · 48»; Marta está «vencida» en rojo en `C-Cliente` y en ámbar sin vencido en `L-Clientes`; `P-Aumento` dice 23 productos y muestra 8 más 4.
- **F76 · P3.** Las maquetas cargan Inter desde Google Fonts. Dejar anotado que en el producto va embebida (ADR 0076).

### Caja (C-)

- **F4 · P2 · H4 · `C-Busqueda`.** El encabezado sigue diciendo «Cantidad / Producto / Precio / Importe» sobre resultados de búsqueda; «12 en stock» cae bajo «Precio». Arreglo: encabezado «Producto / Stock / Precio» mientras se busca.
- **F5 · P2 · H6 · `C-Busqueda`.** Los resultados pierden el cuadrado de rubro del ticket y de los rápidos. Arreglo: mantenerlo.
- **F6 · P2 · H2 · `C-Venta`, productos rápidos.** Número gris sin rótulo (201, 110, 03) a 11 px. Arreglo: «cód. 201», o mostrarlo solo con Alt.
- **F7 · P2 · H5.** Motivo preelegido en `C-Cancelar` («El cliente no lo lleva»), `C-Devolucion` («Vencido o en mal estado») y `Z-Retiro` («Pago de un servicio»). La auditoría va a registrar siempre el primero. Arreglo: sin opción por defecto, teclas 1–3, confirmar deshabilitado hasta elegir.
- **F8 · P2 · H4.** El botón que confirma una acción delicada tiene dos tratamientos. Azul lleno: «Cancelar el ticket» (`C-Cancelar`) y «Devolver $6.900» (`C-Devolucion`). Borde rojo: «Devolver $4.650», «Anular la venta», «Destrabar la serie» y «Hacer la nota de crédito». Arreglo: una regla sola, por ejemplo rojo lleno para lo irreversible.
- **F10 · P1 · H1.** En `C-Sin-turno`, `Z-Abrir-turno` y `Z-Turno-cerrado` el pie del menú dice «Turno desde las 08:02» con la caja cerrada. Arreglo: «Sin turno abierto».
- **F11 · P2 · H8.** En `C-Sin-turno` y `C-Despues-de-cobrar` la banda amarilla con «$0» y «Cobrar» deshabilitado (azul semitransparente sobre amarillo, que da un marrón oliva) es lo más fuerte de la pantalla cuando no hay nada que cobrar. Arreglo: banda neutra sin ticket; color de deshabilitado definido sobre amarillo.
- **F12 · P2 · H8 · `C-Menus`.** Íconos en algunos ítems y en otros no (Contar la caja, Cierre X, Cierre Z, Reimprimir cierres). «Abrir el cajón» usa el candado, el mismo de PIN, «Ventana abierta» y «Caja cerrada». Arreglo: todos con ícono o ninguno; ícono de cajón propio; subgrupos «Movimientos / Cierres».
- **F13 · P2 · H6.** «Devolver» no está en ningún menú: es Más › Ver ventas › elegir venta › Devolver productos. «Factura por el efectivo» es un interruptor escondido en «Más», y su estado «Con factura» aparece en la banda sin poder tocarse. Arreglo: «Devolver» en «Más»; «Con factura» como botón interruptor en la banda.
- **F14 · P3 · H2.** La insignia «Ventana abierta» con candado habla del sistema, no del cajero. Arreglo: «Lector en pausa».
- **F15 · P1 · H8/H5 · `C-Ventas`.** Diez acciones a la vez y tres formas de revertir («Nota de crédito», «Devolver productos», «Anular la venta») sin nada que las distinga. La explicación está en letra gris al pie de `F-Nota-de-credito-de-una-venta`: «No devuelve la plata: eso es la devolución». Arreglo: una entrada «Deshacer esta venta…» que pregunte qué pasó (devuelve productos / se anula todo / solo corregir la factura), o subtítulo bajo cada botón.
- **F16 · P2 · composición · `C-Ventas`.** El detalle ocupa unos 1.260 px con el nombre a la izquierda y el importe a más de 1.000 px. La lista, que es donde se busca, queda en 540 px con columnas cortadas. Arreglo: detalle con tope de unos 640 px.
- **F17 · P2 · H4/H5 · `C-En-espera`.** El botón principal está a la izquierda y «Cerrar» a la derecha, al revés que todas las demás ventanas. «Descartar» en rojo va pegado a «Retomar», sin confirmación ni deshacer dibujados. Arreglo: orden estándar; descartar con el mismo aviso «Deshacer» de `C-Quitar-renglon`.
- **F18 · P2 · estado faltante · `C-Producto-nuevo`.** Se dibuja la vista del Dueño (costo, impuestos, margen) con «Ana · Cajero» activa. La nota dice que el cajero carga el precio directo, y esa variante no existe. Arreglo: dibujarla.
- **F19 · P3 · H2.** El campo «Margen 35 %» convive con «Ganás … (36 %)» en `C-Producto-nuevo` y «36,9 %» en `P-Producto-nuevo`. Arreglo: «Pediste 35 %; con el redondeo queda 36,9 %».
- **F20 · P2 · H4 · `C-Sena-o-envase`.** El segmentado «Cobrar / Devolver» reutiliza el verbo «Cobrar», que en la caja significa cerrar la venta. Arreglo: «Recibe seña o envase / Devuelve».
- **F21 · P2 · H9 · `C-Errores`.** Tres avisos rojos apilados contra la regla «en la caja, de a uno». No hay regla de cola dibujada. Arreglo: un aviso y «2 más», con prioridad definida.
- **F22 · P3 · `C-Visor`.** Muestra 6 de 11 renglones sin indicar que hay más; la primera fila queda pegada al encabezado. Arreglo: «… y 5 más arriba».
- **F23 · P2 · H4/H10.** `C-Teclas` y `H-Caja-y-teclas` no coinciden: E es «Recargo» en una y «Ticket en espera» en la otra; B es «Buscar por referencia» en una y «Buscar un producto» en la otra. Además `C-Teclas` dice «artículo» y el resto «producto». Arreglo: una sola tabla generada desde `atajos.json`.
- **F24 · P3 · H10 · `C-Teclas`.** Sin buscador (Configuración sí lo tiene). Faltan devolución, seña, nota y las teclas de los medios de pago.
- **F26 · P2 · H4.** El panel de la caja dice «No mostramos quién pagó», pero `I-Cobros-recibidos`, con Ana activa, muestra «Transferencia de Juan P.» y busca por nombre. Arreglo: decidir la regla por rol y dibujarla igual.

### Cobro (K-)

- **F28 · P1 · H8 · `K-Efectivo`, `K-Efectivo-falta`.** El total aparece tres veces (tarjeta de la parte, banda amarilla, resumen), el vuelto dos, y «Falta $10.632,50» tres. Arreglo: la columna «Partes del pago» solo con dos o más partes; el resumen no repite lo de arriba.
- **F29 · P1 · color · `K-Tarjeta-Point`, `K-Efectivo`.** Dos bloques amarillos compiten. En tarjeta muestran importes distintos: «Total del ticket $30.632,50» y «Total con tarjeta $34.308,40». Arreglo: el amarillo pasa al importe a cobrar ahora; el total original queda en blanco.
- **F30 · P1 · H1 · `K-Espera-Point`.** «Total del ticket $30.632,50» junto a «Falta cobrar $34.308,40», sin el renglón «Recargo incluido $3.675,90» que sí está en `K-Tarjeta-Point`. Arreglo: mantener el renglón en todos los estados.
- **F31 · P2 · H2.** La etiqueta «A la vista» en la parte elegida es ambigua y redundante con el fondo azul. Arreglo: quitarla.
- **F32 · P2 · H4 · `K-Efectivo-falta`.** Transferencia, QR, Tarjeta y Fiado aparecen dos veces con efectos distintos: arriba cambian el medio de la parte 1, abajo crean la parte 2. Arreglo: un solo botón «Pagar el resto con…».
- **F33 · P2 · H4.** «Falta» va en ámbar con triángulo en la columna izquierda y en rojo sin ícono en el resumen; en `K-Espera-fallas` la izquierda es roja. «Esperando $X» lleva triángulo abajo y reloj en la tarjeta. Arreglo: una ficha de estado única.
- **F34 · P2 · H4.** La misma salida tiene cuatro textos y dos formas: «Ya pagó: confirmar a mano» (enlace, `K-QR`), «Ya pagó: cargar a mano» (botón con candado, `K-Espera-fallas`), «Confirmar a mano, sin buscar» (enlace, `K-Transferencia`), «No aparece: cargar a mano» (botón, `K-Espera-transferencia`). También «Cuenta que cobra» contra «Cuenta que recibe», y «Cancelar» contra «Cancelar el cobro». Arreglo: un rótulo y un componente.
- **F35 · P1 · H3 · `K-Registrando`.** Dice «No cierres esta ventana» con la X activa en el encabezado. El reloj es estático. El texto se pisa con la tarjeta atenuada «verdu.molino». Arreglo: quitar la X, tapar bien el fondo, indicador con movimiento mínimo y texto de tiempo.
- **F36 · P1 · H3 · `K-Mixto-falta`.** Con partes 1 y 2 «Cobrada» y faltando $5.632,50, «Volver al ticket» y la X siguen disponibles sin decir qué pasa con los $20.000 ya cobrados. Arreglo: «Ya cobraste $20.000. Para salir hay que devolverlos» más un camino explícito.
- **F37 · P2.** El efectivo figura como «Cargada» en `K-Mixto` y como «Cobrada» en `K-Mixto-falta`, sin definir cuándo pasa de uno a otro. Arreglo: definir y dibujar la transición.
- **F38 · P2 · H8.** El renglón «Vuelto en efectivo $0» aparece en QR, transferencia y tarjeta. Arreglo: solo con efectivo.
- **F39 · P2 · H4 · `K-Espera-transferencia`.** Un botón enorme deshabilitado («Elegí una transferencia») hace de instrucción, y hay dos «Es esta» principales idénticos. Arreglo: filas elegibles con círculo y «Confirmar esta transferencia» abajo.
- **F40 · P2 · `K-Espera-fallas`.** En cada falla conviven «Cobrar de nuevo con QR» en el panel y «Cobrar con QR» a la derecha, las dos como principal. Arreglo: uno solo.
- **F41 · P2 · `K-Negocio`, `K-Receptor`, `K-Rubro`.** Son ventanas sobre la ventana del cobro, sin X, a diferencia de todas las demás. `K-Negocio` dice «Pidió factura por el efectivo» sobre una parte de Transferencia. Arreglo: pasos dentro del panel central.
- **F42 · P1 · persona · `K-Negocio`, `K-Registrando`.** Al cajero se le pide elegir con qué CUIT facturar y se le muestra «va por el 62 %/92 % del tope anual». Arreglo: regla fijada por el Dueño en Configuración; el cajero solo ve la pregunta si el Dueño lo habilitó.
- **F43 · P3 · H2 · `K-Registrando`.** «El ticket cambió mientras autorizabas» es jerga. Arreglo: «mientras se cobraba».
- **F44 · P2 · composición.** En casi todos los estados el panel central queda más de la mitad vacío y el botón principal está a unos 500 px del campo donde se escribe. Arreglo: ventana más angosta con una sola parte, o el principal al pie del formulario.
- **F45 · P3.** La tarjeta de parte corta en dos líneas («Parte 1 · / Transferencia») y cambia de alto según el medio.
- **F46 · P2 · H5 · `K-Tarjeta-Point`, `K-Tarjeta-a-mano`.** El cajero escribe «Recargo %» libremente; el descuento pide PIN y el recargo no. Arreglo: recargo fijado por cuota en Configuración y de solo lectura en la caja.
- **F47 · P2 · `K-Fiado`.** «Anotar en su cuenta» se ve habilitado con el PIN vacío. «Falta cobrar $0» convive con «Va a deber $49.032,50» en rojo. Arreglo: deshabilitar hasta el PIN; renombrar a «Queda en la cuenta».
- **F48 · P3 · `K-Sin-internet`.** El segmento «QR» deshabilitado casi no se distingue de los activos. Arreglo: ícono de sin conexión dentro del segmento.

### Cierre (Z-)

- **F49 · P1 · H4/H5 · `Z-Contar`.** El texto dice que el sistema no revela cuánto debería haber hasta declarar, pero la pantalla ya muestra «Faltan $2.000. Contá de nuevo antes de declarar». Arreglo: decidir si el conteo es a ciegas y dibujar los dos momentos por separado.
- **F50 · P2 · `Z-Cierre-Z`.** Está dibujado sobre un ticket abierto de 11 artículos, justo lo que `Z-Cierre-bloqueado` impide.
- **F52 · P3 · `Z-Turno-cerrado`.** «Enviar el resumen» no dice a quién ni por dónde.
- **F53 · P3.** «Contaste» va en amarillo en `Z-Contar` y en tarjeta blanca en `Z-Cierre-Z`.

### Productos, ofertas y etiquetas (P-)

- **F55 · P2 · H5.** «Dar de baja» en rojo va pegado a «Guardar» en `P-Productos` y `L-Clientes`; «Terminar» pegado a «Guardar» en `P-Oferta`. Arreglo: lo destructivo al pie de la ficha, como en `H-Cuentas-de-cobro`.
- **F56 · P2 · H6 · `P-Productos`.** Hay controles escondidos dentro de las bandas: «Ver: Precio · Costo» y «Se controla: Sí · Cambiar». Arreglo: sacarlos al cuerpo del bloque.
- **F58 · P1 · H1.** Las fichas de producto, cliente, oferta y cuenta no tienen estado «cambios sin guardar» ni aviso al salir. Arreglo: «Guardar» apagado sin cambios, marca «Sin guardar» y diálogo al cambiar de renglón.
- **F59 · P2 · `P-Ofertas`.** «Cartel» y «WhatsApp» se repiten en las 6 filas, incluidas «Terminada» y «Borrador». Arreglo: acciones solo en la fila elegida y solo para vigentes.
- **F60 · P2 · `P-Oferta`.** El aviso verde «Conviene si vendés 9 o más por día» aparece cuando al lado dice 6,6 por día y «Habrías ganado sin ella $31.229». El veredicto real hay que deducirlo. Arreglo: «Hoy no conviene: vendés 6,6 por día y necesitás 9», con color acorde.
- **F61 · P3 · `P-Oferta`.** El símbolo «⇌» entre «Precio en oferta» y «Margen que queda» no tiene explicación. Arreglo: «se calculan entre sí».
- **F62 · P3 · `P-Aumento`.** «pack ×6 con precio propio: no cambia» en una fila que sí cambia de $2.200 a $2.350. Arreglo: «el pack ×6 mantiene su precio».

### Compras, clientes, informes y configuración

- **F67 · P3 · accesibilidad · `Q-Boleta-revisar`.** «Suma de los renglones $227.857,20» va en ámbar sin ícono ni palabra. Arreglo: «⚠ no coincide: faltan $9.240».
- **F70 · P2.** En `H-Cuentas-de-cobro`, `H-Caja-y-teclas` y `F-Importar-columnas` los interruptores dicen «Sí»; el sistema pide «prendido / apagado».
- **F71 · P3 · H2 · `H-Caja-y-teclas`.** «Lector: tiempo entre teclas 50 ms» es jerga. Arreglo: moverlo a Diagnóstico.
- **F72 · P2 · H2/H9 · `I-Facturas-pendientes`.** «PV 3», «serie», «número reservado» y el código «(10015)» van a la vista. Arreglo: «Punto de venta 3»; el código, dentro de «Copiar los datos».
- **F73 · P1 · H3/H5 · `I-Conflicto-de-numero`.** «Destrabar la serie» pide PIN y motivo pero no dice qué va a pasar: qué dato queda, si la factura se reenvía o se descarta. Arreglo: una frase de consecuencia sobre el botón.
- **F74 · P3 · H9.** Hay errores sin acción: «El disco está casi lleno» (`Z-Salud`) y «No se guardó: disco lleno» (`H-Copias-de-seguridad`).
- **F75 · P3 · `Q-Pagos`.** «Marcar pagado» siete veces, sin deshacer visible.
- **F77 · P3 · `H-Cuentas-de-cobro`.** Cuatro niveles de columnas; el subtítulo «Cuentas de cobro» repite el ítem elegido; «Cuentas · 5» cuenta Efectivo y Fiado.
- **F78 · P3 · `F-Importar-columnas`.** El aviso «Faltan dos datos obligatorios…» aparece con las dos columnas ya reconocidas.

## 7. Banderas rojas por persona

**Ana, cajera apurada (PRODUCT.md) — cobrar un ticket:**
- No tiene confirmación para QR, Point ni transferencia (F2).
- Ve tres veces el mismo importe y dos amarillos distintos con tarjeta (F28, F29).
- En pago mixto puede salir con plata ya cobrada sin saber qué pasa (F36).
- Le preguntan el CUIT y el tope anual (F42).
- Para devolver tiene que saber que está dentro de «Ver ventas» y elegir entre tres botones parecidos (F13, F15).

**Carlos, Dueño (PRODUCT.md) — cambiar un precio y cerrar el turno:**
- La ficha no avisa si hay cambios sin guardar, y «Dar de baja» está pegado a «Guardar» (F58, F55).
- La oferta le da un mensaje verde cuando pierde plata (F60).
- El conteo le dice la diferencia antes de declarar (F49).
- «Destrabar la serie» no dice qué hace (F73).

**Alex, usuario experto (el cajero que viene de StarPOS):**
- Las teclas no se ven salvo con Alt, y ese estado no está dibujado (F3).
- La ayuda contradice a Configuración (F23).
- Los medios de pago no figuran en «Teclas» (F24).
- Hay tres ventanas encima del cobro para una venta con factura (F41).

**Jordan, cajero en su primer día:**
- «A la vista», «Cierre X / Cierre Z», los números sin rótulo de los rápidos y «Ventana abierta» (F31, F6, F14).
- No puede saber cuáles párrafos grises son ayuda real (F1).
- El menú le ofrece Configuración (F27).

**Sam, solo teclado y baja visión:**
- El foco no se distingue de la fila elegida (F79).
- Texto de 10–11 px lógicos (F68).
- «Suma de los renglones» por color solo (F67).
- Espera sin ningún cambio perceptible (F35).
- A favor: estados con ícono y palabra casi siempre, y el foco declarado en CSS.

**Riley, la que busca bordes:**
- Avisos apilados sin regla (F21).
- PIN de 4 a 8 dígitos con 4 casilleros (F80).
- Recargo libre (F46).
- Estado vacío con «48 clientes» (F63).
- Botones cortados (F69).

## 8. Preguntas incómodas

1. Si la ventana de cobro siempre tiene una sola parte en el 90 % de las ventas, ¿por qué las tres columnas y «Parte 1» son el estado por defecto y no la excepción?
2. ¿El amarillo es «el total» o «el número importante»? Hoy es las dos cosas, y en tarjeta muestra dos importes distintos a la vez.
3. ¿Quién decide con qué CUIT se factura: el Dueño una vez en Configuración, o la cajera cuarenta veces por día con el cliente mirando?
4. Sin los textos, ¿alguien distinguiría este sistema de cualquier panel azul con tarjetas blancas? ¿Qué gesto visual, además de la banda del total, es de El Molino?

## 9. Pantallas vistas (80)

- **C- (24, todas):** Venta, Busqueda, Cancelar, Cliente, Cobros-recibidos, Consultor, Descuento, Despues-de-cobrar, Devolucion, En-espera, Errores, Importe-libre, Menus, Notas, Pesable, Producto-nuevo, Quitar-renglon, Sena-o-envase, Sin-turno, Teclas, Usuario, Ventas, Visor, Visor-factura.
- **K- (18, todas):** Efectivo, Efectivo-falta, Espera-fallas, Espera-Point, Espera-QR, Espera-transferencia, Fiado, Mixto, Mixto-falta, Negocio, QR, Receptor, Registrando, Rubro, Sin-internet, Tarjeta-a-mano, Tarjeta-Point, Transferencia.
- **Z- (7):** Abrir-turno, Contar, Cierre-Z, Cierre-bloqueado, Turno-cerrado, Retiro, Salud.
- **P- (7):** Productos, Producto-nuevo, Aumento, Ofertas, Oferta, Etiquetas, Carteles.
- **Q- (5):** Compras, Cargar-compra, Boleta-revisar, Reposicion, Pagos.
- **L- (3):** Clientes, Cobrar-efectivo, Vacio-y-fiado-apagado.
- **I- (7):** Hoy, Facturas-pendientes, Conflicto-de-numero, Ganancia, Mapa-de-productos, Cobros-recibidos, Corregir-y-reenviar.
- **H- (6):** Asistente, Primeros-pasos, Cuentas-de-cobro, Caja-y-teclas, Copias-de-seguridad, Usuarios-y-PIN.
- **F- (3):** Devolver-fiado-y-anular, Importar-columnas, Nota-de-credito-de-una-venta.

HTML leído en `/home/arod/Projects/pos-rediseno/desde-cero/project/`: `C-Venta`, `K-Efectivo`, `P-Productos`, `C-Importe-libre`, `C-Producto-nuevo`, `C-Despues-de-cobrar`, `K-Efectivo-falta`, `K-Espera-QR`, más una búsqueda en todos los `*-1920.dc.html` para contar las notas y los colores.

---

# Evaluación B: detector automático

El detector corrió bien en los dos modos: 417 hallazgos en el escaneo de archivos (161 pantallas) y 53 en el escaneo por URL de 5 páginas a 1920×1080. No edité nada fuera de `/home/arod/.claude/jobs/7dc0f175/tmp`.

## Qué se escaneó

- **Detector:** `impeccable` 0.1.51, desde `/home/arod/Projects/pos`. No hay `DESIGN.md`, y `.impeccable/` del repo solo tiene `audit/` y `questions/`.
- **Archivos:** 161 HTML vigentes copiados a `/home/arod/.claude/jobs/7dc0f175/tmp/critica/`. De los 190 de `preview/` descarté 29 sin `.dc.html`. Hay 165 `.dc.html` en `project/`, así que 4 no tienen HTML en `preview/` y no se escanearon.
- **Tamaños incluidos:** entre los 161 hay 10 que no son 1920 pero tienen `.dc.html`: `A-Caja`, `A-Cobro` y `A-Ficha` en 1024 y 1366, `C-Venta-1024`, `C-Venta-1366`, `K-Efectivo-1024` y `K-Mixto-1024`.
- **Escaneo de archivos:** `impeccable detect --json <critica>` salió con código 2 (hay hallazgos) y stderr vacío. Las 161 pantallas tienen al menos un hallazgo.
- **Escaneo por URL:** `--viewport 1920x1080` sobre `http://127.0.0.1:57071/<página>.html`, las cinco con HTTP 200 y código 2:
  - `C-Venta-1920.html`
  - `K-Mixto-1920.html`
  - `P-Productos-1920.html`
  - `I-Hoy-1920.html`
  - `H-Facturacion-y-tope-1920.html`
- **Servidor:** `python3 -m http.server` en `127.0.0.1:57071`, detenido con `kill 201186`; confirmé que el proceso ya no existe y que el puerto no responde.

## Escaneo de archivos: conteo por regla

| Regla | Severidad | Hallazgos | Archivos |
|---|---|---|---|
| `cramped-padding` | warning | 182 | 97 |
| `overused-font` | warning | 161 | 161 |
| `undersized-ui-text` | warning | 35 | 21 |
| `tiny-text` | warning | 13 | 11 |
| `skipped-heading` | warning | 9 | 9 |
| `low-contrast` | warning | 7 | 6 |
| `border-accent-on-rounded` | warning | 4 | 1 |
| `em-dash-overuse` | advisory (no cuenta como falla) | 4 | 4 |
| `monotonous-spacing` | warning | 1 | 1 |
| `aphoristic-cadence` | warning | 1 | 1 |

En este modo el detector no da selector, solo un número de línea, y los HTML están minificados (casi todo cae en la línea 23 o 48). La ubicación exacta del elemento no se puede sacar de acá.

## Hallazgos por regla (escaneo de archivos)

**`cramped-padding` (182).** Todos son `<div>` con hijos pegados a un borde o fondo, en 8 variantes:
- 68 × «children flush against border-bottom on bottom»: `C-Consultor-1920:48`, `C-Visor-1920:23`, `I-Hoy-1920`.
- 54 × «flush against bg on all sides»: `A-Cobro-1024:22-23`, `A-Cobro-1366:22`, `K-Mixto-1920`.
- 23 × «border+bg on all sides»: `P-Cambiar-precio-del-grupo-1920`, `P-Carteles-1920`, `P-Foto-1920`, `P-Productos-1920`.
- 14 × «bg on top/bottom»: `I-Conflicto-de-numero-1920`, `I-Corregir-y-reenviar-1920`, `I-Facturas-pendientes-1920`.
- 14 × «border-bottom+bg on right/left»: `P-Modelo-subir-1920`, varias veces.
- 4 × «border-bottom+outline+bg on top/bottom»: `I-Cobros-recibidos-1920`, `I-Facturar-o-no-es-venta-1920`, `I-Nota-de-credito-y-pausa-1920`.
- 4 × «border on top/bottom»: `I-Conflicto-de-numero-1920`, `I-Corregir-y-reenviar-1920`, `I-Facturas-pendientes-1920`.
- 1 × «border on all sides»: `Q-Boleta-subir-1920`.

**`overused-font` (161).** «Primary font: inter», una vez por archivo.

**`undersized-ui-text` (35).**
- 21 × «10.5px functional text "NUEVO"»: `C-Consultor-1920:48`, `C-En-espera-1920:48`, `P-Productos-1920`. En el escaneo por URL el selector es `h3:nth-of-type(2) > span:nth-of-type(2)`.
- 8 × «8px "Producto"» y 6 × «8px "OFERTA"»: todos en `P-Modelo-subir-1920`.

**`tiny-text` (13).**
- 8 × «11.5px body text»: `H-Asistente-1920`, `H-Boleta-y-respondiendo-1920`.
- 4 × «10px body text»: `P-Etiquetas-1920`, `P-Etiquetas-falla-1920`, `P-Modelo-subir-1920`.
- 1 × «11px body text»: `Q-Lista-revisar-1920`.

**`skipped-heading` (9).**
- 7 × `<h1>` «Productos» seguido de `<h3>` «Datos», sin `h2`: `P-Cambiar-precio-del-grupo-1920`, `P-Foto-1920`, `P-Guardado-parcial-1920`, `P-Productos-1920`.
- 2 × `<h1>` «Cobrar a Marta Giménez» seguido de `<h3>` «Qué se paga, de lo más viejo a lo más nuevo»: `L-Cobrar-efectivo-1920`, `L-Cobrar-transferencia-1920`.

**`low-contrast` (7), WCAG AA 4.5:1.**
- 3 × 4.1:1, texto `#6b7684` sobre `#eef1f5`: `K-Sin-internet-1920:60`, `L-Cobrar-efectivo-1920`, `L-Cobrar-transferencia-1920`.
- 1 × 2.8:1, `#959ba1` sobre `#ffffff`: `C-Teclas-1920:48`.
- 1 × 3.8:1, `#7e848c` sobre `#ffffff` (y 1 más): `H-Boleta-y-respondiendo-1920`.
- 1 × 2.6:1, `#9ba3ab` sobre `#ffffff` (y 5 más): `P-Oferta-con-ventas-1920`.
- 1 × 3.8:1, `#7e848c` sobre `#ffffff` (y 2 más): `P-Oferta-con-ventas-1920`.

**`border-accent-on-rounded` (4).** «border-bottom: 2px + border-radius: 4px», los cuatro en `H-Diagnostico-1920`.

**`em-dash-overuse` (4, advisory).** `L-Deudores-1920` (16), `L-Enviar-saldo-1920` (16), `I-Movimientos-de-caja-1920` (13), `I-Auditoria-1920` (11).

**`monotonous-spacing` (1).** `C-Visor-1920`: «~16px used 8/10 times (80%)».

**`aphoristic-cadence` (1).** `K-Espera-fallas-1920`: 3 construcciones, por ejemplo «El QR venció sin pago. No se cobró nada.».

## Escaneo por URL (1920×1080)

Este modo sí da selector y activa reglas que el escaneo de archivos no reportó (`nested-cards`, `text-occlusion`, `text-overflow`). En cambio no reportó ningún `cramped-padding` en estas cinco páginas.

| Página | Total | Hallazgos |
|---|---|---|
| `C-Venta-1920` | 2 | `overused-font` 1, `nested-cards` 1 |
| `K-Mixto-1920` | 38 | `text-occlusion` 36, `text-overflow` 1, `overused-font` 1 |
| `P-Productos-1920` | 4 | `undersized-ui-text` 1, `skipped-heading` 1, `nested-cards` 1, `overused-font` 1 |
| `I-Hoy-1920` | 5 | `nested-cards` 4, `overused-font` 1 |
| `H-Facturacion-y-tope-1920` | 4 | `nested-cards` 2, `text-overflow` 1, `overused-font` 1 |

- **`nested-cards` (8 en 4 páginas).**
  - `C-Venta`: `div:nth-of-type(4) > div`.
  - `P-Productos`: `div:nth-of-type(2) > div:nth-of-type(2) > div:nth-of-type(2)` (y 3 más).
  - `I-Hoy`: cuatro, todos con forma `section > div:nth-of-type(2) > div:nth-of-type(1)`.
  - `H-Facturacion-y-tope`: dos, con la misma forma.
- **`text-overflow` (2).**
  - `K-Mixto`: un `b` desborda su contenedor por 66 px (`div:nth-of-type(5) > span:nth-of-type(2) > b`).
  - `H-Facturacion-y-tope`: un `span` desborda por 46 px (`section:nth-of-type(2) > div:nth-of-type(2) > div:nth-of-type(3) > span:nth-of-type(2) > span`).
- **`text-occlusion` (36, solo `K-Mixto`).** Botones y celdas de la caja de fondo tapados por una capa opaca. Ejemplos:
  - `button` «Buscar» y «Consultar precio», 100 % tapados por un `div`.
  - `span` «Cantidad» y «Producto», tapados por un `h2` sobre capa opaca.
  - `span` «Precio», «Importe», «Coca-Cola 2,25 L», «$7.900», «Yerba Playadito 1 kg», «$4.650».
  - `span` «$3.950 c/u», 86 % tapado.

## Probables falsos positivos en maquetas estáticas

- **`text-occlusion` (36 en `K-Mixto`):** todo el texto tapado es de la pantalla de caja que queda debajo del cobro. El detector lo lee como contenido oculto, pero es un modal sobre la pantalla de fondo, que es lo que la maqueta quiere mostrar.
- **`undersized-ui-text` y `tiny-text` (48):** las páginas usan `zoom: 1.25`, y el detector informa el tamaño declarado en CSS, también en el navegador («10.5px» en `P-Productos`). En pantalla serían 10,5 → 13,1 px, 11,5 → 14,4 px, 11 → 13,75 px y 10 → 12,5 px. Los 14 de 8 px en `P-Modelo-subir` darían 10 px, que sigue bajo el piso de 11; el texto («Producto», «OFERTA») sugiere que son miniaturas de etiquetas y no texto de interfaz, pero no lo verifiqué.
- **`overused-font` (161):** es una sola decisión contada una vez por archivo, y está fijada en el proyecto (Inter, ADR 0076).
- **`cramped-padding` (182):** al menos en parte parece depender del modo: las cuatro de las cinco páginas de muestra que lo tenían en el escaneo de archivos (`K-Mixto`, `P-Productos`, `I-Hoy`) no lo tienen en el navegador. No lo comprobé en las otras 93 pantallas afectadas.
- **`em-dash-overuse` (4):** son pantallas de tablas (deudores, auditoría, movimientos); la raya puede ser el marcador de celda vacía y no prosa. No abrí el HTML para confirmarlo.
- **`aphoristic-cadence` (1):** las frases son mensajes de estado cortos de la caja («El QR venció sin pago. No se cobró nada.»), no texto de marketing.
- **`monotonous-spacing` (1):** una sola pantalla (`C-Visor`) con muestra de 10 valores.
- **`skipped-heading` (9):** el salto h1 → h3 existe en el marcado; solo importa si se traslada tal cual a los componentes Svelte.

No encontré motivo para descartar `low-contrast` (7), `text-overflow` (2), `nested-cards` (8) ni `border-accent-on-rounded` (4). El contraste no depende del zoom.

## Pasos salteados o fallidos

- **Servidor en vivo e inyección de overlay:** salteados, como se pidió.
- **Primer intento del escaneo por URL:** el hook `proteger_bash.py` del kit del POS bloqueó el comando entero porque usaba `pkill -f`. No se ejecutó nada; lo repetí con `kill <pid>` y funcionó.
- **Código de salida 7 del segundo comando:** viene del `curl` final que comprueba que el puerto ya no responde. Es el resultado esperado, no una falla del detector.
- **Escaneo por URL del resto:** solo las 5 páginas pedidas; las otras 156 quedaron con el escaneo de archivos únicamente.

Los JSON crudos están en `/home/arod/.claude/jobs/7dc0f175/tmp/`: `detect-files.json` y `url-<página>.json` (uno por cada página escaneada).
