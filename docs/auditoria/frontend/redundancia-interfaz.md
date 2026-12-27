# Redundancia en la interfaz — auditoría del frontend (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear que había en el árbol.
- Tema: lo que el Dueño y el cajero **ven repetido** en pantalla (no el código repetido).
- Método: lectura de `frontend/src/views/` y de los componentes que arman cada pantalla, comparada con las láminas del lienzo aprobado (`../pos-rediseno/desde-cero/preview/*.png`). **No se levantó la aplicación** (el encargo lo prohíbe): todo sale del código y de las láminas, no de capturas reales.
- Prefijo: `FUX-`.

## 1. Veredicto

La interfaz no tiene errores graves de redundancia, pero sí un patrón claro: **el mismo pendiente se anuncia en muchos lugares** (menú, pestaña, tarjeta, aviso, renglón) y **tres o cuatro temas viven repartidos en varias pantallas** (plata sin facturar, cómo está el sistema, pagos a proveedores, qué reponer). Casi todo eso **ya está así en el lienzo aprobado**: no es un error de programación, es una propuesta para el Dueño. Solo dos casos son del código y no del lienzo (FUX-01 y FUX-02).

Lo bueno: el código ya sacó casi todos los renglones de ayuda al pie que el lienzo traía, y los títulos de sección de Configuración no se repiten a la vista.

| Gravedad | Cantidad |
|---|---|
| Crítico | 0 |
| Alto | 0 |
| Medio | 1 (FUX-01) |
| Bajo | 2 (FUX-02, FUX-03) |
| Propuesta para el Dueño (el lienzo lo tiene igual) | 14 (FUX-04 a FUX-17) |

Qué conviene mirar primero, por lo que rinde: FUX-04 (el mismo número cinco veces en Cobros), FUX-05 (Hoy repite dos bloques), FUX-06 (tres pantallas para «plata sin facturar») y FUX-07 (tres pantallas para «cómo está todo»).

## 2. Hallazgos

### FUX-01 — «Corregir y reenviar» abre una ventana de PIN aparte, y al Cajero le pide el PIN dos veces seguidas
- Gravedad: Medio
- Pantalla y archivos: Facturas › Pendientes. `frontend/src/views/FacturacionPendiente.svelte:214-218` (arranca el paso `pin-leer`), `:502-516` (ventana de PIN «Para ver los datos del cliente»), `:517-533` (recién después abre la ventana de corrección); `frontend/src/components/pendientes/ModalReceptorReenvio.svelte:129` (PIN otra vez, dentro de la ventana); `frontend/src/components/pendientes/pinInline.svelte.ts:13` (el PIN de adentro solo se esconde si el operador es el Dueño verificado); `frontend/src/stores/operador.svelte.ts:122-124` (un PIN bueno solo deja verificado si quien opera es el Dueño).
- Regla que rompe: lámina `I-Corregir-y-reenviar` (una sola ventana, con el PIN adentro, una vez) y ADR 0133 (PIN una vez).
- Pasos (leídos en el código, no ejecutados): 1) Operando un Cajero, con una factura rechazada. 2) Tocar «Corregir y reenviar». 3) Sale una ventana que pide el PIN del Dueño para ver los datos del cliente. 4) Al ponerlo se abre «Corregir y reenviar», que abajo pide **otra vez** el PIN.
- Se esperaba: una ventana, un PIN. Pasó: dos ventanas y, con un Cajero operando, dos PIN. Con el Dueño operando sin verificar es una sola vez, pero en una ventana aparte que la lámina no tiene.
- Por qué podría ser falso: lo busqué. El backend deja estas dos rutas al Cajero (`backend/internal/shared/permisos/rutas.go:381-382`, lista «Permitidas»), así que el camino del Cajero existe. El primer PIN tiene un motivo real: el documento completo del cliente no se muestra sin PIN, y el PIN nunca se guarda entre pedidos. O sea: es una decisión de seguridad que choca con la lámina, no un descuido.
- Evidencia: cadena de llamadas de arriba. Sin captura (no se levantó la app).
- Arreglo sugerido: que el PIN puesto en el primer paso viaje en memoria hasta el envío de esa misma ventana (y se descarte al cerrarla), o que la ventana abra con el documento enmascarado y lo destape con el único PIN de adentro. Es decisión del Dueño cuál.
- Esfuerzo: M

### FUX-02 — En «Hoy», la tarjeta «Efectivo en el cajón» tiene dos botones «Ver»
- Gravedad: Bajo
- Pantalla y archivos: Hoy. `frontend/src/views/Hoy.svelte:473` (botón «Ver», que pide el importe y queda auditado) y `:485` (botón «Ver el turno», que lleva a la caja).
- Regla: lámina `I-Hoy` (un solo botón, «Ver el turno», con el importe ya a la vista).
- Qué se repite: dos botones que empiezan igual, pegados, en una tarjeta chica; no se entiende cuál muestra la plata.
- Por qué está: el importe no se pide solo porque cada consulta queda en la auditoría (comentario en `Hoy.svelte:87-88`). Es razonable.
- Arreglo sugerido: cambiar el texto del primero a «Mostrar» o «Ver cuánto hay», o dejar el importe tapado con un solo clic sobre la cifra. Cambio de una palabra.
- Esfuerzo: S

### FUX-03 — «Movimientos» quiere decir dos cosas distintas
- Gravedad: Bajo
- Pantalla y archivos: menú «Caja y turno», grupo «Movimientos» = retiro, ingreso, pago a proveedor y cajón (`frontend/src/views/CajaPC.svelte:1088`); Informes › «Movimientos de caja» = cajón sin venta, cancelaciones, descuentos y devoluciones (`frontend/src/components/gestion/InformesTabs.svelte:16`, `frontend/src/components/control/CuerpoControl.svelte:24-28`, panel «Qué pasó en la caja»).
- Qué se repite: la misma palabra para dos listas que no coinciden. Quien busca los retiros del día en «Movimientos de caja» no los encuentra.
- Lienzo: lo tiene igual (`C-Menus`, `I-Movimientos-de-caja`). Lo dejo como Bajo y no como propuesta porque confunde, no solo repite.
- Arreglo sugerido: renombrar la pestaña de Informes a «Control de caja» (que es lo que muestra) y dejar «Movimientos» para la plata que entra y sale.
- Esfuerzo: S

### Propuestas para el Dueño (el lienzo aprobado lo tiene igual)

Ninguna es un error de programación. Son cambios chicos, uno por vez.

#### FUX-04 — Cobros recibidos: «hay 2 para revisar» se dice cinco veces en la misma pantalla
- Dónde: menú lateral, número al lado de «Cobros» (`components/marco/MenuPrincipal.svelte:71`); pestaña «Cobros recibidos · 2» (`components/marco/PestanasCobros.svelte:19`); tarjeta «Para revisar 2» (`views/CobrosRecibidos.svelte:376-382`); aviso amarillo «2 cobros para revisar» (`:440-446`); filtro «Para revisar» (`:450-460`); y cada renglón dice «Para revisar: …».
- Lienzo: igual (`I-Cobros-recibidos`).
- Qué sacaría: el aviso amarillo. La tarjeta ya dice cuántos y cuánta plata, y el renglón dice por qué. Si se quiere un solo cambio, ese.

#### FUX-05 — Hoy: «para reponer» y «pagos» están dos veces en la misma pantalla
- Dónde: renglón «18 productos para reponer · Ir a Reposición» en «Para tener en cuenta» (`views/Hoy.svelte:180-188`) y panel «Para reponer» con su tabla y «Ver los 18 para reponer» (`:623-655`). Lo mismo con «1 pago vencido · Distribuidora Sur · $48.000» (`:155-162`) y el panel «Pagos de esta semana», que muestra ese mismo pago como «Vencido 15/12» (`:590-622`).
- Lienzo: igual (`I-Hoy`).
- Qué sacaría: los dos renglones de la columna izquierda. Los paneles de la derecha ya marcan en rojo lo vencido y lo que está bajo. La columna izquierda queda para lo que no tiene panel propio (facturas, cobros, tope, copia, deudores).

#### FUX-06 — «Plata cobrada sin facturar» está en tres pantallas
- Dónde: Cobros › Cobros recibidos, filtro «Para revisar» (se resuelve acá); Cobros › Conciliación del mes, pestaña «Para revisar · N» (`views/Conciliacion.svelte:154`, tabla en `:263`), que muestra los mismos cobros y cuyo único botón es «Ir a Cobros»; Facturas › «Ventas sin factura · N» (`views/FacturacionPendiente.svelte:126`). Además, en Conciliación «Sin facturar» aparece por CUIT (`components/conciliacion/PanelCuit.svelte:31-34`) y de nuevo por medio de pago en la tabla de abajo.
- Lienzo: igual (`I-Conciliacion`, `I-Facturas-todo-en-orden`).
- Qué juntaría: nada de fondo. En Conciliación, que la pestaña «Para revisar» sea un renglón con el total y un botón «Ver los N en Cobros», en vez de copiar la lista.

#### FUX-07 — «Cómo está todo» está en tres pantallas con tres nombres
- Dónde: Hoy, paneles «Hay que resolver» y «Para tener en cuenta» (`views/Hoy.svelte:534`, `:544`); en la caja, «Caja y turno › Cómo está el sistema», con esos mismos dos títulos y los mismos avisos (`lib/saludVista.ts:49-50`, `views/CajaPC.svelte:1115`); Configuración › Diagnóstico, panel «Cómo está todo» (`components/configuracion/Diagnostico.svelte:283`). Y el cierre Z los vuelve a listar en «Para revisar antes de cerrar».
- Lienzo: igual (`I-Hoy`, `Z-Salud`, `H-Diagnostico`, `Z-Cierre-Z`).
- Qué haría: no juntarlas (una es para el Dueño, otra para el cajero, otra para el técnico). Sí poner nombres que no se pisen: «Avisos» en la caja y «Revisión de la PC» en Diagnóstico.

#### FUX-08 — Pagos a proveedores y «qué reponer»: cuatro o cinco entradas cada uno
- Dónde, pagos: ícono en «Compras» del menú; Hoy (dos veces, FUX-05); Compras, tarjeta «Por pagar · 1 vencida · Ver pagos» (`components/compras/ListaCompras.svelte:127-130`) arriba de la pestaña «Pagos · 3» (`components/compras/ComprasTabs.svelte:36`); columna «Pago» de cada compra; caja sin turno, «Quedó pendiente».
- Dónde, reponer: Hoy (dos veces); Compras, tarjeta «Productos para reponer · Ver qué reponer» (`ListaCompras.svelte:131-133`) arriba de la pestaña «Reposición» (`ComprasTabs.svelte:34`).
- Lienzo: igual (`Q-Compras`).
- Qué sacaría: en Compras, los botones «Ver pagos» y «Ver qué reponer» de las tarjetas: hacen lo mismo que la pestaña que está a diez centímetros. La tarjeta puede quedar como número.

#### FUX-09 — Facturas: el mismo botón dos veces, y el mismo dato en la tabla y en el detalle
- Dónde: «Corregir y reenviar», «Reintentar ahora» y «Destrabar» están en el renglón (`views/FacturacionPendiente.svelte:413-419`) y otra vez en el detalle de abajo (`:467-485`). El detalle repite del renglón elegido el tipo de comprobante y la venta (`:434`, `:445`). La cantidad está en la pestaña «Pendientes · 4» (`:125`), en el aviso «Hay 4 comprobantes sin salir» (`:383`) y en el menú. «Ventas sin factura · N» es pestaña (`:126`) y también panel debajo de «Todas las facturas salieron» (`:378`).
- Lienzo: igual (`I-Facturas-pendientes`, `I-Facturas-todo-en-orden`).
- Qué sacaría: el botón del renglón (el renglón ya se elige con un clic y el detalle tiene todos los botones), o al revés. Del aviso amarillo dejaría solo «El más viejo es del 12/12», que es lo único nuevo que dice.
- Aparte, texto que no coincide: el pie dice «Corregir, descartar y destrabar piden un motivo» (`:487-491`); la lámina dice «piden el PIN del Dueño y un motivo».

#### FUX-10 — Caja cerrada: lo dice cuatro veces
- Dónde: etiqueta «Caja cerrada» en el encabezado (`components/caja/CajaCabecera.svelte:79`); «La caja está cerrada» en el centro (`components/caja/CajaSinTurno.svelte:60`); «Sin turno abierto» al pie del menú (`components/marco/MenuPrincipal.svelte:86`); y el campo de código apagado con «Abrí la caja para escanear».
- Lienzo: igual (`C-Sin-turno`).
- Qué sacaría: la etiqueta del encabezado. El centro de la pantalla ya lo dice en grande y con el botón.

#### FUX-11 — Cobros recibidos en la caja: tres indicadores a la vez
- Dónde: número en «Cobros» del menú; barra «Cobros recibidos · 2 nuevos» al pie de la columna de productos (`components/caja/BotonCobrosRecibidos.svelte`); y, sin turno, «2 cobros recibidos sin venta · Ir a Cobros» (`components/caja/CajaSinTurno.svelte:73-75`). Con una factura trabada pasa lo mismo: «N sin facturar» en el encabezado (`components/IndicadorFacturacion.svelte`), ícono en «Facturas» del menú y renglón en «Quedó pendiente».
- Lienzo: igual.
- Qué sacaría: nada en la caja abierta (el cajero mira la barra, el Dueño el menú). Sin turno, los renglones de «Quedó pendiente» que ya tienen su número en el menú.

#### FUX-12 — Pedir la factura de una venta en efectivo: dos controles para lo mismo
- Dónde: botón «Pedir factura / Con factura» sobre el total de la caja (`components/caja/CajaCobrar.svelte:47-61`) y casilla «Hacer factura por esta venta» dentro del cobro (`components/cobro/FacturaCobro.svelte:25`), las dos con la tecla `C`. No es «atajo + botón»: son dos botones, en dos momentos, con dos textos.
- Lienzo: igual (`C-Venta`, `K-Efectivo`).
- Qué haría: dejar los dos (uno antes y otro durante el cobro es cómodo), pero con el mismo texto en ambos.

#### FUX-13 — Productos: «Genéricos» es filtro y también pestaña; «precio viejo» es filtro y también informe
- Dónde: filtro «Genéricos» de la lista (`lib/productosVista.ts:43`) y pestaña «Genéricos» (`views/Productos.svelte:223`). Filtro «Precio viejo» en «Para revisar» (`components/productos/ListaProductos.svelte:118`) e Informes › «Precios sin cambiar» (`components/gestion/InformesTabs.svelte:18`), que muestra la misma lista y cuyo botón lleva a la ficha del producto.
- Lienzo: igual (`P-Productos`, `P-Genericos`, `I-Precios-sin-cambiar`).
- Qué sacaría: la pestaña «Precios sin cambiar» de Informes (queda el filtro, que está donde se cambia el precio). Para los genéricos, el filtro de la lista.
- En la ficha del producto el nombre se lee tres veces (renglón de la lista, título de la ficha y campo «Nombre») y «Cambió hace 7 días» dos (renglón y franja de precio). Es el costo normal de una lista con ficha al lado; no tocaría nada.

#### FUX-14 — La facturación automática de una cuenta se prende y apaga desde dos lugares con textos distintos
- Dónde: Cobros recibidos, tarjeta «Facturación automática · Activa · Pausar / Reanudar» (`views/CobrosRecibidos.svelte:383-397`, que llama a `configurarFacturacion` en `:281-294`) y Configuración › Cuentas de cobro, llave «Facturarlos solos» (`components/configuracion/CuentaFicha.svelte:503-508`). Es el mismo dato de la cuenta; en un lado se llama «pausar» y en el otro «facturarlos solos».
- Lienzo: igual (`I-Cobros-recibidos`, `H-Cuentas-de-cobro`).
- Qué haría: mismo nombre en los dos lados («Facturación automática: prendida / en pausa»).

#### FUX-15 — Tres entradas de menú para contar, mirar y cerrar el turno
- Dónde: «Contar la caja», «Cómo va el turno (Cierre X)» y «Cerrar el turno (Cierre Z)» (`views/CajaPC.svelte:1099-1108`). Cerrar ya incluye contar (paso 1 de 2) y tiene «Imprimir sin cerrar», que es el Cierre X (`components/ModalDeclaracion.svelte:9`).
- Lienzo: igual (`C-Menus`, `Z-Cierre-Z`).
- Qué haría: dejarlo. Son tres teclas que vienen de StarPOS y el cajero las conoce. Solo lo anoto porque es solapamiento real.

#### FUX-16 — Confirmaciones de cosas que se pueden deshacer
- Dónde: «No es una venta» en Cobros (`views/CobrosRecibidos.svelte:543-559`; la misma ventana dice «Se puede volver a revisar»); dar de baja un cliente (`components/clientes/CuentaClientePanel.svelte:454-463`, «Después lo podés reactivar»); dar de baja un proveedor (`components/compras/FichaProveedorPanel.svelte:365-373`); quitar un cartel de la cola (`components/etiquetas/PestanaCarteles.svelte:337-346`, «podés armar el cartel de nuevo cuando quieras»); sacar un modelo de fábrica (`components/etiquetas/ModelosEtiquetaGrupo.svelte:182-191`).
- Lienzo: «No es una venta» está dibujada (`I-Facturar-o-no-es-venta`); las otras no las comparé una por una.
- Qué haría: sacar la de «No es venta» (se usa seguido y tiene «Volver a revisar» en el mismo renglón) y la del cartel. Las bajas las dejaría.
- Bien como están: anular una compra, descartar una compra a medio cargar, vaciar la cola de etiquetas, eliminar un modelo subido: no se deshacen.

#### FUX-17 — «¿Facturar este cobro?»: el importe tres veces en una ventana chica
- Dónde: renglón «Importe», aviso «Sale una Factura C… por $12.500» y botón «Facturar $12.500» (`views/CobrosRecibidos.svelte:520-528`).
- Lienzo: igual.
- Qué haría: nada. En una acción que no se deshace, repetir el importe en el botón es una buena costumbre. Lo anoto para que no se «limpie» por error.

## 3. Tabla «pantalla · para qué sirve · con cuál se solapa»

| Pantalla | Para qué sirve | Con cuál se solapa |
|---|---|---|
| Caja | Vender y cobrar | Cobros (barra «Cobros recibidos»), Facturas («N sin facturar»), «Cómo está el sistema» (FUX-07) |
| Hoy | Lo primero que mira el Dueño: cuatro números del día y lo que hay que resolver | Es un resumen de casi todas: Informes › Ventas (vendido, más vendido), Informes › Ganancia, Compras (pagos, reposición), Cobros, Facturas, «Cómo está el sistema». Además se repite a sí misma (FUX-05) |
| Cobros › Cobros recibidos | Plata que entró a Mercado Pago sin venta: facturar o descartar | Conciliación (pestaña «Para revisar»), panel de cobros de la caja, Hoy |
| Cobros › Conciliación del mes | Ver por CUIT si lo cobrado y lo facturado dan igual; bajar la planilla para el contador | Cobros recibidos y Facturas (FUX-06); tope anual, que también está en Configuración › Facturación y tope, en Hoy, en el cobro y en el resumen del día |
| Cobros › Lotes de tarjeta | Controlar los lotes de terminales a mano contra la liquidación | Cierre Z (ahí se anota el lote). Solapamiento chico y deliberado (ADR 0130). El número sale en la pestaña y en «Por controlar · N» (`views/LotesTarjeta.svelte:125`) |
| Facturas | Comprobantes que no salieron en ARCA y ventas digitales sin factura | Cobros recibidos y Conciliación (FUX-06); «N sin facturar» de la caja; Hoy |
| Informes › Ventas | Ventas por día, medio, producto y rubro | Hoy; «Cómo va el turno»; la ventana «Informe de ventas» de la caja, que es la misma pantalla abierta como ventana (`views/Informes.svelte:68`, `views/CajaPC.svelte:1066`) |
| Informes › Ganancia y Mapa | Ganancia neta y qué productos rinden | Hoy («Ganancia de hoy»); Productos («Sin costo») |
| Informes › Mermas | Lo que se tiró o se rompió | Ajuste de stock en la ficha del producto |
| Informes › Movimientos de caja | Cajón sin venta, cancelaciones, descuentos y devoluciones, por usuario | Auditoría: es un recorte con totales (FUX-03) |
| Informes › Auditoría | Todo lo que se hizo, con filtros | Movimientos de caja |
| Informes › Precios sin cambiar | Productos con el precio viejo | Productos › «Precio viejo» (FUX-13) |
| Productos | Catálogo, grupos, aumentos, categorías, genéricos, sinónimos, balanza | Informes › Precios sin cambiar; Etiquetas (botón «Etiqueta» de la ficha); Configuración (redondeo, control de stock, búsqueda tolerante) |
| Ofertas | Ofertas e ideas de combos | Etiquetas › Carteles («Imprimir carteles de las vigentes»); Hoy (carteles por sacar, ofertas que terminan) |
| Etiquetas | Cola de etiquetas, carteles y modelos | Productos y Ofertas, que mandan a esta cola |
| Clientes | Fichas, cuenta corriente, deudores | Caja (`W` y `Alt+W` usan la misma ventana de cobro: bien) |
| Compras | Compras, boletas, reposición, pedidos, pagos, listas y proveedores | Hoy; «Pago a proveedor» de la caja; sus propias tarjetas contra sus pestañas (FUX-08) |
| Configuración | Datos del local, caja, cuentas, CUIT, usuarios, copias, IA, diagnóstico | Cobros recibidos (FUX-14); Diagnóstico contra «Cómo está el sistema» (FUX-07); «Abrir el cajón» también está en la caja |
| Asistente | Preguntas del Dueño a la IA | No lo revisé |

## 4. Revisado y bien

- **Títulos de sección en Configuración:** no se repiten a la vista; el título queda solo para lectores de pantalla (`components/configuracion/SeccionConfig.svelte:36`).
- **Renglones de ayuda al pie:** el lienzo traía varios («Cada billete suma a lo recibido…», «El número gris es el código…», «La clave de Mercado Pago se guarda cifrada…»). Los busqué en el código y no están. Quedan pocos y dicen algo que no se ve: `ModalDeclaracion.svelte:780`, `Hoy.svelte:568`, `LotesTarjeta.svelte:161`.
- **Cobro en la caja:** el total se ve una vez (franja amarilla) con la caja atenuada atrás; una frase sobre la factura; sin textos de relleno. El error de cupón repetido sale al lado del campo y en el pie («Corregí el cupón», `ModalCobro.svelte:1239`): es poco y ayuda.
- **Cobrar una deuda:** desde la caja y desde la ficha del cliente es la misma ventana (`components/clientes/ModalCobroCuenta.svelte:2-4`). No hay dos versiones.
- **Avisos de la caja:** tienen orden de prioridad y muestran de a uno con «Ver N avisos más» (`components/caja/CajaAvisos.svelte:323-362`). No encontré dos avisos con el mismo texto.
- **Quién opera:** en la caja se muestra una sola vez, al pie del menú; en el encabezado quedó solo para lectores de pantalla (`CajaCabecera.svelte:94-98`).
- **PIN:** las ventanas con PIN no se pintan con el Dueño verificado (`lib/ventanaPin.ts:46-48`). El único caso de dos PIN que encontré es FUX-01; no recorrí todos los flujos (ver «No revisado»).
- **Confirmaciones de lo que no se deshace:** están donde corresponde (FUX-16, último punto).

## 5. Sospechas sin comprobar

- El tope anual del monotributo aparece en muchos lugares (aviso en la caja, aviso en el cobro, Hoy, Conciliación, resumen del día, Configuración). Vi dónde está cada uno, pero no comparé los textos ni si dos salen a la vez en la misma pantalla.
- Con el Dueño sin verificar, en FUX-01 la franja del PIN de la segunda ventana podría verse un instante y desaparecer (el estado se refresca en segundo plano, `operador.svelte.ts:122-124`). No lo pude ver sin levantar la app.
- La nota del turno puede verse a la vez como banda de aviso y como «Notas · 1» en el encabezado. No comprobé si la banda se esconde al abrir la ventana de notas.

## 6. Para otros

- Fidelidad al lienzo: el pie de Facturas dice «piden un motivo» y la lámina «piden el PIN del Dueño y un motivo» (`FacturacionPendiente.svelte:487-491`).
- Fidelidad al lienzo: la tarjeta «Efectivo en el cajón» de Hoy tiene un botón «Ver» que la lámina no tiene (FUX-02).
- Seguridad / permisos: las rutas de leer el receptor y reenviar un comprobante están permitidas al Cajero con PIN del Dueño (`backend/internal/shared/permisos/rutas.go:381-382`). El prompt del frontend dice «un Cajero no puede»: que lo confirme quien audita permisos.

## 7. No revisado

- **No se levantó la aplicación**: no hay capturas reales ni medidas a 1366×768. Lo que «se ve» sale del código y de las láminas.
- **Skills `impeccable` y `web-design-guidelines`: no los leí.** El encargo los pedía; el criterio usado fue el del propio encargo y las reglas del Dueño.
- Las capturas de `../pos-rediseno/capturas/` no se usaron: son del estilo anterior al lienzo «POS desde cero».
- Pantallas no recorridas: Asistente, Emparejar, Visor del cliente, ficha de oferta y simulador, pestañas de Etiquetas por dentro, ficha del cliente, Consultar ventas (`Alt+T`), devoluciones, esperas de QR, Point y transferencia, alta de producto, importador, cada sección de Configuración por dentro (solo sus títulos y llaves).
- Columnas y campos que casi nunca aportan: no lo revisé a fondo. Candidatas para mirar con datos reales: «Operación» en Cobros recibidos y «Negocio · Punto de venta» en Facturas cuando hay un solo CUIT.
- Pasos de más en tareas frecuentes de caja: no conté teclas ni clics por flujo.
- PIN pedido dos veces: revisé Facturas, Cobros recibidos y Hoy. No revisé Configuración, Clientes, Compras ni Productos.

---

# Segunda pasada (2026-12-26)

Se hizo lo que faltaba: leer los skills y cubrir lo no revisado. Sigue sin levantarse la aplicación: todo sale del código y de las láminas. Las secciones 1 a 7 de arriba quedan como estaban; donde esta pasada las corrige, lo dice.

## 8. Con qué criterio se repasó (skills)

- **`impeccable`**: leí `SKILL.md` y las referencias `operate.md` (pantallas de trabajo), `distill.md` (sacar lo que sobra), `clarify.md` (textos) y el índice de `critique-rubric.md` (carga mental). No corrí su script de contexto ni saqué capturas (no se levanta la app y no se escribe en el repo).
- **`web-design-guidelines`**: leí `references/command.md` entero. Es sobre todo accesibilidad, formularios y rendimiento, que es tema de otro agente; de ahí usé solo lo que toca a textos y confirmaciones.

Reglas de esos skills que apliqué, en palabras simples:

| Regla | Qué cambia de lo ya escrito |
|---|---|
| «Decí cada idea una sola vez. Si el título ya lo explica, lo de abajo agrega algo nuevo o se va.» | Refuerza FUX-04, FUX-05, FUX-09 y FUX-10. Suma FUX-18, FUX-21 y FUX-22. |
| «Una sola acción principal por pantalla; pocas secundarias.» | Refuerza FUX-09 (el mismo botón en el renglón y en el detalle). Suma FUX-20. |
| «Mismo sustantivo y mismo verbo para el mismo concepto en todo el producto.» | Refuerza FUX-03, FUX-07, FUX-12 y FUX-14: son los cuatro casos de nombres distintos para lo mismo. |
| «Preferí deshacer antes que confirmar cuando recuperar es seguro.» | Refuerza FUX-16. La guía web dice además que lo destructivo sí necesita confirmación: por eso las bajas y anulaciones se dejan. |
| «El texto de ayuda contesta una pregunta, no repite el control.» | El código ya cumple casi siempre (sección 4). Quedan tres: FUX-18 y dos de la sección 12. |
| «Botones con nombre propio, no “Continuar”.» | `Hoy.svelte:473` y `:495` «Ver» (FUX-02); `consultar/VentanaDeshacer.svelte` «Seguir»; `ModalDeclaracion.svelte:771` «Listo». Menores. |
| «¿El flujo puede perder un paso?» | Sección 11. |
| «Que el usuario no tenga que acordarse de un dato entre una pantalla y otra.» | A favor de lo que hay: por eso el importe se repite en el botón de facturar o devolver (FUX-17, FUX-23). No tocar. |

**Donde el skill y el Dueño no coinciden:** `distill.md` recomienda esconder lo secundario en plegables y pasos. El Dueño lo prohibió (fichas con todo a la vista). No propongo ningún plegable: todo lo que sigue es sacar o renombrar, nunca esconder.

**Lectura de conjunto con este criterio:** la interfaz es densa pero ordenada. La carga para el que usa la caja apurado no viene de la venta (que está limpia: dos teclas para cobrar en efectivo), sino de los bordes: avisos que repiten un número que ya está en otro lado, y nombres distintos para la misma cosa. La jerarquía es buena: un solo botón fuerte por pantalla casi siempre.

## 9. Hallazgos nuevos

Todos son propuestas para el Dueño salvo que se diga otra cosa. Comprobación: código leído y lámina mirada.

### FUX-18 — Esperas de cobro (QR, Point, transferencia): el importe tres veces en la ventana
- Dónde: franja amarilla (`components/cobro/MarcoEspera.svelte:61`), frase «Le aparece $30.632,50 en el celular» (`lib/estadoVisualEspera.ts:77`) y pie «Esperando $30.632,50» (`MarcoEspera.svelte:93-95`). Atrás, el total de la caja, atenuado. «QR» también tres veces: «Cobrar el ticket · QR», «Esperando el pago con QR», «Que escanee el QR de la caja».
- Lienzo: igual (`K-Espera-QR`).
- Qué sacaría: el «Esperando $…» del pie. La franja ya lo dice en grande y el pie queda solo con «Cancelar el cobro». En la frase del medio el importe sirve (es lo que el cliente tiene que ver en su celular).

### FUX-19 — Menú «Más»: «Ver ventas» y «Devolver una venta» abren exactamente lo mismo
- Dónde: `components/caja/CajaAccionesTicket.svelte:97-98`: los dos llaman a `onVerVentas`. Después hay que elegir la venta, tocar «Deshacer esta venta…» y contestar «¿Qué pasó?» (`components/consultar/VentanaDeshacer.svelte`).
- Lienzo: los dos renglones están en `C-Menus`.
- Qué haría: una de dos. Sacar «Devolver una venta» del menú; o que ese renglón, al elegir la venta, abra directo la devolución y se saltee «¿Qué pasó?» (ya dijo que quiere devolver). La segunda ahorra un paso de verdad (sección 11, tarea 6).

### FUX-20 — Tickets en espera: «Retomar» y «Guardar la seña» están en el renglón y en el pie
- Dónde: `components/ModalEspera.svelte:70` y `:120` («Guardar la seña»); `:84-91` («Retomar») y `:124` («Retomar el de las HH:MM»).
- Lienzo: no comparé esta ventana contra `C-En-espera`.
- Qué haría: dejar el del pie (es el que confirma `Enter`) y sacar el del renglón, o al revés. Con cinco tickets en espera son cinco «Retomar» más uno.

### FUX-21 — El título de la pantalla y la primera pestaña dicen lo mismo
- Dónde: «Ofertas | Ofertas» (`views/Ofertas.svelte:70`, `:75`); «Productos | Productos · 1.248» (`views/Productos.svelte:327`, `:220`); «Compras | Compras» (`components/compras/ComprasTabs.svelte:33`); «Etiquetas | Etiquetas» (`lib/etiquetasPantalla.ts:9`). En Informes pasa al revés: el título es «Informes» y la pestaña es la que nombra.
- Lienzo: igual en todas.
- Qué haría: llamar a la primera pestaña por lo que es: «Lista», «Vigentes», «Cola». O no tocar: es ruido chico y constante, el ojo lo saltea. Lo anoto porque se ve en cuatro pantallas.

### FUX-22 — Ficha de oferta: el título dos veces seguidas y las ventas por día en los dos paneles
- Dónde: el nombre de la oferta como encabezado y, pegado abajo, en el campo «Título». «Venías vendiendo 4,7 u. por día» en «¿Conviene?» y «Antes de la oferta 4,7 por día» en «Cómo le fue» (`components/ofertas/PanelResultado.svelte:66`); lo mismo con «vendés 6,6 por día».
- Lienzo: igual (`P-Oferta`).
- Qué haría: en «Cómo le fue», sacar «Antes de la oferta». Es el mismo número que tiene diez centímetros arriba.

### FUX-23 — Devolución: el importe a devolver tres veces
- Dónde: «Se devuelve $6.900» (`components/ModalDevolucion.svelte:541`), «Devolvele en efectivo $6.900» (`:152`) y botón «Devolver $6.900» (`:591`).
- Lienzo: igual (`C-Devolucion`).
- Qué haría: nada. Con un solo medio las dos primeras coinciden, pero con pago mixto son distintas, y el botón con importe es correcto en algo que mueve plata. Igual que FUX-17.

### FUX-24 — Asistente: el cupo del día está en dos pantallas
- Dónde: Asistente, panel «Cupo · N de N consultas de hoy» (`views/Asistente.svelte:298-307`) y Configuración › Asistente e IA, «Uso de hoy» (`components/configuracion/AsistenteIA.svelte:124-126`). En Asistente, además, el panel «Conversación» va justo debajo del título «Asistente».
- Lienzo: igual (`H-Asistente`, `H-Asistente-e-IA`).
- Qué haría: dejar el cupo en Asistente (es donde se gasta) y en Configuración solo los topes.

### FUX-25 — Visor del cliente: «Reconectando…» y «Sin conexión» juntos
- Dónde: `views/VisorCliente.svelte:85-86`. Dos renglones, uno en grande y otro abajo, para lo mismo. El cliente no necesita ninguno de los dos.
- Lienzo: no lo comparé.
- Qué haría: dejar uno. Bajo.

### FUX-26 — Las teclas y el stock se configuran y se miran desde tres lugares
- Teclas: la ayuda `H` de la caja, Configuración › Caja y teclas (la misma lista, editable; `components/configuracion/Atajos.svelte:139-140`) y Configuración › Diagnóstico › «Prueba de teclas» (`components/configuracion/Diagnostico.svelte:235-254`), que vuelve a listar «Qué hace en la caja».
- Control de stock: llave general «Controlar el stock» (`components/configuracion/PreciosStock.svelte:221`), por categoría en Productos › Categorías y rubros, y «Se controla el stock · Cambiar» en la ficha de cada producto.
- Qué haría: nada de fondo; son tres niveles distintos. Sí un renglón en cada uno que diga dónde está el otro, que hoy no lo vi.

## 10. Pantallas que faltaban

| Pantalla | Qué encontré |
|---|---|
| Asistente | FUX-24. El resto está bien: un solo campo, ejemplos a la vista, historial al costado. |
| Emparejar y primer PIN | Bien. Una frase, un campo, un botón. Nada repetido. |
| Visor del cliente | FUX-25. El total y los renglones se ven una vez. |
| Ficha de oferta | FUX-22. |
| Consultar ventas | Lista con detalle al lado: el total sale en el renglón y en el detalle, que es lo normal. «Reimprimir el ticket» e «Imprimir» (de la factura) están en zonas distintas y hacen cosas distintas: bien. Hay tres formas de cerrar (la ✕, «Cerrar» y `Esc`), igual que en casi todas las ventanas: es parejo en todo el sistema, no lo tocaría. |
| Devoluciones | FUX-23 y FUX-19. El PIN va adentro de la misma ventana, una vez. Los medios con $0 no se listan (`lib/devolucionResumen.ts:50`). |
| Esperas de cobro | FUX-18. Los textos de cada estado dicen qué pasó y qué hacer, sin repetirse (`lib/estadoVisualEspera.ts:40-82`). |
| Configuración › Local y equipos | Bien. Guarda varias partes con un solo PIN (`views/Configuracion.svelte:280-282`). |
| Configuración › Caja y teclas | FUX-26. Ver la sospecha de la sección 13. |
| Configuración › Fiado, precios y stock | FUX-26. Ver la sospecha de la sección 13. |
| Configuración › Cuentas de cobro | FUX-14. Dentro de la ficha no vi datos repetidos. |
| Configuración › Facturación y tope | El tope está acá y en Conciliación (sección 3). «Facturado afuera» también se marca desde Hoy («No facturé nada afuera»): dos entradas, textos coherentes. |
| Configuración › Usuarios y PIN | «El PIN tiene de 4 a 8 números» se repite en Usuarios, PIN del Dueño y Emparejar, siempre al lado del campo: bien. |
| Configuración › Copias de seguridad | Bien. Cada aviso dice el estado y qué hacer. |
| Configuración › Asistente e IA | FUX-24. |
| Configuración › Diagnóstico | FUX-07 y FUX-26. |

## 11. Pasos de las 8 tareas más frecuentes de la caja

Contado en el código (teclas de `config/atajos.json`), no cronometrado. «Paso» = una tecla, un clic o un dato que hay que escribir.

| # | Tarea | Camino más corto | Pasos | ¿Sobra alguno? |
|---|---|---|---|---|
| 1 | Vender y cobrar en efectivo, justo | Escanear · `Espacio` · `Enter` (lo recibido vacío es «pagó justo», `components/ModalCobro.svelte:807-808`) | 2 después de escanear | No. Está al mínimo. |
| 1b | Efectivo con vuelto | Escanear · `Espacio` · importe o `F5`–`F8` · `Enter` | 3 | No. |
| 2 | Cobrar con QR | `Espacio` · `Alt+3` · `Enter` · esperar (se cierra sola) | 3 | No. Ver FUX-18 para el ruido de la espera. |
| 3 | Mixto (efectivo + otro) | `Espacio` · importe en efectivo · elegir el segundo medio · `Enter` | 4 o más | No conté tecla por tecla el agregado de la segunda parte. |
| 4 | Fiado | `W` · nombre · `Enter` · `Espacio` · `Alt+5` · `Enter` | 6 | No. Con el cliente ya puesto son 3. |
| 5 | Mandar a espera y retomar | `F3` manda. Para retomar: `Q` · elegir · `Enter` | 1 y 3 | No. Ver FUX-20 para los botones dobles. |
| 6 | Devolución | «Más» · «Devolver una venta» · elegir la venta · «Deshacer esta venta…» · «¿Qué pasó?» + «Seguir» · cantidades · motivo · PIN · «Devolver» | 9 o 10, en tres ventanas apiladas | **Sí: «¿Qué pasó?» + «Seguir»** cuando se entró por «Devolver una venta» (FUX-19). |
| 7 | Retiro | `R` · importe · `Enter` (el motivo es opcional) | 3 | No. El rótulo «Motivo (opcional: no viene ninguno marcado)» (`components/ModalMovimientoCaja.svelte:201`) es largo: alcanza con «Motivo (opcional)». |
| 8 | Cierre Z | `Z` · contar · `Enter` · leer el resumen · clic en «Cerrar el turno» · «Listo» | 4 confirmaciones | No. Que `Enter` no cierre es a propósito. La pantalla final muestra si se imprimió y si salió la copia. |

Conclusión: la caja no tiene pasos de más en lo que se hace cien veces por día. El único paso que sobra está en la devolución.

## 12. Columnas, campos y textos que casi nunca aportan

Candidatos para mirar con datos reales del local. Ninguno está comprobado con uso real.

| Dónde | Qué | Por qué | Qué haría |
|---|---|---|---|
| Cobro › Tarjeta a mano (`components/cobro/PanelTarjeta.svelte:91-112`) | «Marca» y «Últimos 4» | Son opcionales y se ven siempre, aun con «Controlar lotes» apagado. Dos campos más en el cobro más apurado. | Preguntarle al Dueño si los usa. Si no, mostrarlos solo con «Controlar lotes» prendido, como Lote y Cupón. |
| Cobros recibidos, columna «Operación» | El número de Mercado Pago | Sirve para un reclamo, no para decidir facturar o no. | Pasarlo al final del renglón, en gris, o dejarlo solo en la ventana de facturar. |
| Facturas, columna «Negocio · Punto de venta N» (`views/FacturacionPendiente.svelte:282`, `:404`) | Se repite igual en cada renglón | Con un solo CUIT es siempre el mismo texto. | Mostrarla solo si hay más de un CUIT. |
| Conciliación, pestaña «Última consulta a Mercado Pago» (`views/Conciliacion.svelte:161`) | Hora de la última consulta por cuenta | Es un dato técnico; no es «algo que no cierra». | Llevarla a Configuración › Diagnóstico. |
| Conciliación, columna «Negocio» | Igual que arriba | Con un CUIT elegido en el filtro, sobra. | Esconderla cuando el filtro ya es un CUIT. |
| Retiro, rótulo del motivo | «(opcional: no viene ninguno marcado)» | Explica lo que se ve. | «Motivo (opcional)». |
| Deshacer la venta (`components/consultar/VentanaDeshacer.svelte`) | «¿Qué pasó? Según lo que elijas, el sistema hace lo que corresponde.» | La segunda frase no dice nada. | Dejar «¿Qué pasó?». |
| Hoy, «Cobrado sin efectivo · 31 cobros · 53 %» | Dos números chicos al lado del grande | El porcentaje alcanza. | Sacar la cantidad de cobros. Muy menor. |

## 13. PIN pedido dos veces fuera de Facturas, Cobros y Hoy

Revisé Configuración, Clientes (cobro de cuenta), Devolución, Compras y Productos buscando dos pedidos de PIN encadenados.

- **Bien:** devolución, cobro de cuenta, nota de crédito, pausa, alta y baja de usuario, comisiones, conectar Mercado Pago, «Local y equipos»: un PIN por acción, y ninguno con el Dueño verificado.
- **Sospecha sin comprobar (fuerte) — una sección de Configuración con varios paneles puede pedir el PIN una vez por panel.** El «Guardar» único recorre los paneles y guarda de a uno (`components/configuracion/guardado.svelte.ts:43-58`); cada panel llama por su cuenta a `guardarSeccion`, que pide el PIN (`views/Configuracion.svelte:261-272`). Solo «Local y equipos» usa el camino de «varias partes con un solo PIN» (`:280-282`). Dónde puede pasar: «Caja y teclas» (teclas + opciones de la caja) y «Fiado, precios y stock». En esta última, el panel Fiado pide el PIN para el límite y enseguida otro para el plazo (`components/configuracion/Fiado.svelte:71-81`), sin esperar a que la pantalla sepa que el Dueño ya quedó verificado (`stores/operador.svelte.ts:122-124` lo refresca en segundo plano y `components/configuracion/ModalPIN.svelte:46` lo mira una sola vez, al abrir). Con el Dueño ya verificado no pasa. No lo ejecuté: hay que probarlo con el Dueño sin verificar cambiando el límite y el plazo del fiado a la vez.
- FUX-01 sigue siendo el único caso comprobado por lectura completa.

## 14. Las 10 cosas que más ruido sacan con menos riesgo

Ordenadas por cuánto se nota contra cuánto se toca. Todas son de sacar o renombrar; ninguna cambia un flujo ni esconde nada.

| # | Cambio | Hallazgo | Riesgo |
|---|---|---|---|
| 1 | Cobros recibidos: sacar el aviso amarillo «N cobros para revisar» | FUX-04 | Ninguno: la tarjeta de arriba dice lo mismo con el importe. |
| 2 | Hoy: sacar los renglones «para reponer» y «pago vencido» de la columna izquierda | FUX-05 | Ninguno: los paneles de la derecha lo muestran. |
| 3 | Espera de cobro: sacar «Esperando $…» del pie | FUX-18 | Ninguno. Hay pruebas que buscan ese texto (`espera-pie`). |
| 4 | Menú «Más»: un solo renglón para ventas y devoluciones | FUX-19 | Bajo: hay que avisarle al cajero. |
| 5 | Caja cerrada: sacar la etiqueta «Caja cerrada» del encabezado | FUX-10 | Ninguno. |
| 6 | Compras: sacar los botones «Ver pagos» y «Ver qué reponer» de las tarjetas | FUX-08 | Ninguno: las pestañas están al lado. |
| 7 | Facturas: un solo lugar para los botones (renglón o detalle) y aviso amarillo solo con la fecha del más viejo | FUX-09 | Bajo: revisar las pruebas de Facturas que tocan esos botones (no las conté). |
| 8 | Mismo nombre para lo mismo: «Facturación automática» (FUX-14), «Pedir factura» (FUX-12), «Control de caja» en Informes (FUX-03), «Avisos» en la caja (FUX-07) | varios | Bajo: son textos. Revisar la ayuda y las pruebas que los citan. |
| 9 | Hoy: el botón «Ver» del cajón pasa a «Ver cuánto hay» | FUX-02 | Ninguno. |
| 10 | Cobros: sacar la confirmación de «No es venta» | FUX-16 | Bajo: se deshace con «Volver a revisar» en el mismo renglón. |

Fuera de la lista porque toca un flujo y una decisión de seguridad: FUX-01 (PIN doble en «Corregir y reenviar») y la sospecha de la sección 13. Son los dos que conviene probar con la aplicación levantada antes de decidir.

## 15. No revisado en esta pasada

- Sigue sin levantarse la aplicación: nada de lo de arriba tiene captura real ni se midió a 1366×768.
- Las láminas `C-En-espera`, `C-Visor`, `H-Asistente` y las de cada sección de Configuración no se compararon una por una contra el código (solo `H-Cuentas-de-cobro`).
- El pago mixto no se contó tecla por tecla.
- Alta de producto, importador de StarPOS, boleta con IA, listas de corredores, pedidos y ficha del cliente: no se recorrieron.
- De `web-design-guidelines` no se aplicaron las reglas de accesibilidad, foco, formularios ni rendimiento: son de otro tema.
