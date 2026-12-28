# Informe de uso (UX): ¿la aplicación es tosca, redundante o estorba a la vista?

Fecha: 2026-12-26. Rama `frontend/desde-cero`, con los cambios sin commitear.

**Qué es esto.** Junta en un solo informe lo que encontraron los cuatro evaluadores que **usaron la aplicación** (caja, cobro y cierre, mercadería, plata y sistema), más lo que es de uso en las auditorías hechas leyendo código. No se compara contra el lienzo: se juzga lo que hay en pantalla con los criterios de `CRITERIOS_UX.md` (usabilidad, 10 heurísticas de Nielsen, principios visuales, la caja como tablero, flujo).

**Cómo leerlo.**
- **Gravedad (Nielsen):** 0 no es problema · 1 cosmético · 2 menor · 3 mayor, conviene arreglarlo · 4 grave, arreglar antes de usar. Un «≈» adelante quiere decir que el hallazgo viene de una auditoría que usaba otra escala y lo pasé así: Bajo ≈1, Medio ≈2, Alto ≈3. «s/g» = el evaluador no le puso gravedad.
- **Cómo se comprobó:** **P** = reproducido usando la aplicación · **V** = confirmado por la verificación en la aplicación · **R** = visto en el recorrido de flujos · **L** = solo lectura de código.
- **Capturas:** las que tienen enlace las abrí y muestran lo que digo. Las que van con el nombre suelto, sin enlace, son las que citó el evaluador y no abrí.
- **Esfuerzo:** S (una tarde o menos), M (uno o dos días), L (más).
- **◆** = cambia algo que está en el diseño aprobado: va como propuesta, no como arreglo. **$** = toca precios o plata: va con prueba.
- Todo se probó con adaptadores falsos. Nada contra ARCA, Mercado Pago, Drive, Gemini ni la impresora reales.

Conteo: 153 hallazgos. Gravedad 4: 2 · gravedad 3: 25 · gravedad 2: 73 · gravedad 1: 42 · sin gravedad del evaluador: 11. (Incluye los 12 pasados de la otra escala, marcados «≈»; el de «2–3» se cuenta como 2.)

---

## 1. Veredicto en una página

| Área | ¿Es tosca? | ¿Es redundante? | ¿Estorba a la vista? |
|---|---|---|---|
| **Venta en caja** | **No.** Vender, buscar, pesar, mandar a espera, poner cliente y consultar precio están al mínimo de pasos y el foco vuelve siempre al código. Tosco en los bordes: el alta rápida como Dueño, sumar uno o borrar un renglón sin mouse, el descuento que no dice de qué producto es. | **Poco.** «Caja cerrada» cuatro veces, «sin conexión» dos, tres teclas para un mismo buscador. | **Sí, en un punto: los avisos.** Tres zonas distintas de carteles arriba de los botones; cada una le saca un renglón al ticket. El del certificado de ARCA lo ve también la cajera, en plena venta. «Cajón abierto.» sale en amarillo de advertencia y no se va solo. |
| **Cobro, factura y cierre** | **No en lo que se hace cien veces por día** (efectivo justo: 2 teclas). Tosco en el cobro mixto con `Enter`, en la devolución de una parte (solo mouse) y en el `Esc` que cancela sin preguntar. | **Sí, con los importes.** El mismo monto 3 veces en las esperas, 7 en el cobro de una deuda, y dos «Falta» distintos a la vez en el mixto. No sobran pasos: sobran números. | **En tres lugares:** la ventana de cobro cambia de alto y de lugar según el medio; los avisos amarillos salen arriba, lejos del campo que falla; y después de cobrar, el resumen no dice lo que hace falta (mixto, fiado, factura). |
| **Mercadería** | **En general no.** Hay tres lugares toscos de verdad: cargar el costo en la ficha (**rompe el margen y traba el guardado, o cambia el precio solo**), la boleta leída con IA (hay que volver a tipear cantidad y costo) y el stock (tres niveles en tres pantallas). | **Poco.** «Vigentes» dos veces, la IA preguntada dos veces al importar, dos botones de cartel con distinto nombre. | **Dos cosas:** el cartel verde «guardado» que empuja toda la ficha y no se va, y los errores que salen arriba, de a uno, lejos del campo. Además, naranja y rojo para cosas que no son problema. |
| **Plata, facturas y sistema** | **Poco.** Lo de todos los días sale en 3 a 5 clics. Tosco en la puesta en marcha (rubro de una cuenta, tope del Monotributo, primera copia) y en **tres callejones**. | **Sí, en los avisos.** Lo mismo se dice en Hoy, en el menú, en la pestaña, en una tarjeta, en un cartel y en cada renglón. | **En Hoy, sí.** Diez renglones con triángulo para un solo problema urgente. |

**En una frase:** los flujos no son toscos; lo que estorba son los **avisos** (muchos, repetidos, amarillos para lo que salió bien, y que empujan la pantalla), los **importes repetidos** en el cobro, y un puñado de **bordes** donde el teclado no llega o la pantalla dice algo que no es.

### Los 10 cambios que más alivian con menos trabajo

| # | Antes → después | Dónde | Esf. | Captura |
|---|---|---|---|---|
| 1 | Tipear el costo en la ficha deja el margen en un número absurdo y **no deja guardar** → el margen se calcula con el costo entero (U-124) **$** | `frontend/src/components/productos/BloquePrecioProducto.svelte:88-100` | S | [m02k], [m02h] |
| 2 | Cargar el costo en un producto ya guardado **cambia el precio de venta solo** → lo propone («Sugerido $150 · Usar») y el Dueño lo acepta (U-125, U-126) **$** | `frontend/src/components/productos/BloquePrecioProducto.svelte:129-137` | M | [m02m] |
| 3 | En la caja, el certificado de ARCA y «Conviene hacer un retiro» salen en plena venta, y ARCA también a la cajera; «Cajón abierto.» y «Ticket cancelado.» salen en amarillo y quedan; el retiro no confirma nada → ARCA y retiro solo con el ticket vacío y solo al Dueño; lo que salió bien, en verde y se va con la próxima lectura; «Retiro de $5.000 anotado.» (U-001, U-003, U-053) | `frontend/src/components/caja/CajaAvisos.svelte:184`, `views/CajaPC.svelte:1279-1282` y `:1780,1787`, `stores/modalesCaja.svelte.ts:154`, `stores/operacionesCaja.svelte.ts:375,406` | S | [c71], [c68], [c65] |
| 4 | Después de un cobro mixto dice «Vuelto $0 · pagó $2.000 en efectivo»; después de un fiado, «Venta cobrada» → un renglón por medio cobrado; «Anotado en la cuenta de María Gómez» (U-050, U-051) | `frontend/src/lib/ultimaVenta.ts:33-49` | S | [k26], [v09] |
| 5 | `Esc` cancela un cobro que está esperando el pago, y descarta una parte ya anotada, sin preguntar → el primer `Esc` avisa, el segundo cancela; pregunta solo si hay partes anotadas (U-063, U-064) **$** | `frontend/src/components/EsperaQR.svelte:73` (y las otras dos esperas), `components/ModalCobro.svelte` | S | — |
| 6 | Tres callejones: «Ver el turno» lleva a una caja vacía; «Falta elegir el rubro» lleva a otra cuenta donde el rubro no está; «Hacer una copia ahora» contesta «andá a Copias de seguridad» estando ahí → cada botón abre lo que dice (U-080, U-081, U-082) | `frontend/src/views/Hoy.svelte:485`; `components/configuracion/CuentaFicha.svelte:514-517` y `views/CobrosRecibidos.svelte:427`; `backend/internal/backups/adaptadores/http/rutas.go:275` | S | [p10], [p20], [p30], [p33] |
| 7 | El cartel verde «Cambios guardados.» empuja la ficha 72 px y no se va → «✓ Guardado» al lado del botón Guardar, que se va solo (U-007) | `frontend/src/components/productos/FormProducto.svelte:308` (y `ofertas/FichaOferta.svelte:770`, ficha de grupo) | S | [m06f] |
| 8 | En el cobro mixto se ven dos «Falta» con importes distintos, y `Enter` con efectivo parcial no anota nada → queda un solo «Falta cobrar»; `Enter` anota la parte (U-020, U-065) **$** | `frontend/src/components/ModalCobro.svelte:1218-1219` y `:988-992` | S | [k23], [k22] |
| 9 | En los buscadores de Productos, Ofertas y Compras, con más de un resultado solo anda el mouse → flecha abajo recorre y `Enter` elige el primero (U-066) | `frontend/src/components/ofertas/BuscarProductoOferta.svelte:83`, `components/productos/ListaProductos.svelte:403`, `components/compras/ModalElegirProducto.svelte` | M | [m02c], [m08j] |
| 10 | Hoy muestra 10 renglones con el mismo triángulo; uno solo era urgente → la puesta en marcha en un renglón sin triángulo, y un solo aviso por la misma factura (U-009, U-010) **◆** | `frontend/src/views/Hoy.svelte:534-544`, `backend/internal/contabilidad/dominio/salud.go:232-241` | M | [p01], [p50] |

**Los cinco que siguen:** la boleta con IA trae cargado lo que leyó (U-137, S) · en el alta rápida el Dueño pone nombre y precio, y recién después costo y margen (U-073, S) · obligatorios marcados y error al lado del campo en producto y oferta (U-094, U-095, S) · «Descuento en Leche…» en vez de «1 Descuento AJUSTE» (U-041, S) · una palabra para cada «sin factura» (U-037, S).

---

## 2. Lo que está bien y no hay que tocar

Para que nadie lo rompa al arreglar lo otro.

**Caja**
- El foco vuelve siempre al campo de código después de cualquier ventana, menú o aviso.
- Repetidos agrupados, renglón que cambió marcado, y la lista que salta sola a ese renglón.
- La etiqueta «4×» del multiplicador.
- Tickets en espera: `F3`, `Q` + número, e intercambio sin preguntar. Es lo mejor resuelto de la caja.
- Ventana de cliente: lista, deuda, alta nueva y «Asignar a …» en un solo lugar.
- Ventana de descuento: muestra el nuevo total antes de aplicar; el PIN va adentro.
- Retiro e ingreso muestran cuánto hay y cuánto queda.
- La lectura dentro de una ventana se ignora con un cartel claro.
- Un solo aviso por vez con «Ver N avisos más» (la idea está bien; lo que falla son las otras dos zonas).
- La banda del total: tamaño, color y cercanía a «Cobrar».
- La oferta aplicada, en verde debajo de su producto, y «Agregar 1 más».
- La ayuda con buscador y las teclas a la vista con `Alt`.
- El alta rápida de la cajera (código, categoría, nombre, precio).

**Cobro, factura y cierre**
- Efectivo: `Espacio` + `Enter`, billetes con un clic, vuelto en grande.
- **Los textos de falla de las esperas** («El QR venció sin pago. No se cobró nada…», «El Point rechazó la tarjeta…», «Mercado Pago no responde. No sabemos si pagó. Miralo en el celular del cliente antes de seguir.»). Son lo mejor del área.
- Transferencia: «Buscamos hasta las HH:MM», «Atender a otro mientras llega (F3)», y que confirmar la encontrada sea un paso aparte.
- `W` dentro del cobro cambia el contenido y vuelve, sin apilar ventanas.
- Fiado con cliente: «Debe hoy / Esta compra / Queda en la cuenta» y el límite.
- Los pagos anotados como fichas con ✕ en el mixto.
- Cierre Z: arqueo ciego, diferencia con palabra y color, «Enter no cierra», pantalla final.
- PIN: una vez por sesión del Dueño; al Cajero se le avisa antes; «PIN incorrecto» no pierde nada.
- Ventas (`Alt+T`): lista y detalle juntos.
- El importe repetido en el botón de las acciones que mueven plata («Facturar $12.500», «Devolver $2.500»): es a propósito, no «limpiarlo».

**Mercadería**
- Alta con código: foco en el código, la fuente completa nombre y marca, el foco salta al precio, la etiqueta se ve armarse.
- Compra a mano: buscar, `Enter`, cantidad, `Tab`, costo, `Enter`, y de vuelta al buscador. Borrador guardado solo.
- Etiquetas: la cola se arma sola, dice por qué entró cada una y se imprime con un botón. Es la mejor pantalla del área.
- Aumento masivo: vista previa y confirmación con cuántos cambian.
- Grupos de precio: los sugeridos y la confirmación con antes y después.
- Reposición y pedidos: de lo que falta al mensaje listo en 3 clics; «Así le llega».
- Lista de ofertas: columnas justas, estado con palabra además del color.
- Ficha del producto a 1920: tres columnas, todo a la vista, sin plegables.
- Avisos al irse sin guardar, y confirmaciones solo donde no se puede deshacer.
- «Guardar» siempre arriba a la derecha en las fichas, y `Enter` guarda desde cualquier campo.

**Plata, facturas y sistema**
- Cobrar a un cliente: qué se paga, qué queda y el importe en el botón. Es el mejor flujo del área.
- Lotes de tarjeta: una lista, una ficha, un campo, una frase.
- El armado general: título y pestañas arriba, tarjetas de números, lista a la izquierda y ficha a la derecha, botón principal siempre en el mismo lugar.
- Las ventanas de confirmación dicen qué va a pasar y si se puede deshacer.
- Informes: el período se mantiene entre pestañas.
- Usuarios: la tabla «Igual para todos los cajeros» y las llaves con su consecuencia escrita.
- Los nombres del menú y de las secciones de Configuración.

**En toda la aplicación** (auditoría de consistencia, por lectura): la plata sale de un solo formateador (`$1.250,50`); voseo parejo; el botón principal siempre es el último a la derecha; `Esc` cierra todas las ventanas con una sola regla; no hay plegables.

---

## 3. Problemas que cruzan toda la aplicación

### 3.1 Avisos y carteles

Es el tema del informe. Cuatro cosas se repiten en las cuatro áreas: **hay muchos, se repiten, lo que salió bien se pinta como problema, y varios empujan la pantalla.**

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-001 | 3 | **Avisos que pueden esperar salen en plena venta, y a quien no puede hacer nada.** El certificado de ARCA queda entre el último renglón y el total: es lo segundo que más contrasta. Lo ve la cajera. «Conviene hacer un retiro» apareció con 30 renglones cargados. | `components/caja/CajaAvisos.svelte:184`, `views/CajaPC.svelte:1279-1282` | P · [c71], [c79] | Solo con el ticket vacío; ARCA solo con el Dueño operando. Siguen en Hoy y en «Cómo está el sistema». | S |
| U-002 | 2 | **Tres zonas de avisos se apilan arriba de los botones** (banda de a uno, banda roja suelta, banda de oferta). Cada una que aparece o se va mueve la lista un renglón. La oferta queda debajo de ARCA. A 1366 las dos juntas ocupan 118 px con un solo producto. | `views/CajaPC.svelte:1245-1300` | P · [c82], [c88] | Una sola zona; la oferta gana sobre ARCA. | M |
| U-003 | 2 | **Lo que salió bien se pinta como problema y no se va.** «Cajón abierto.», «Ticket cancelado.» y «Envase devuelto: $500.» salen en amarillo con triángulo y un botón «Cerrar» (que al lado de «Cajón abierto» se lee como cerrar el cajón). A los 6 segundos y después de escanear, sigue. | `stores/modalesCaja.svelte.ts:154`, `stores/operacionesCaja.svelte.ts:375,406` | P · [c68], [k39] | Verde (ya existe el aviso bueno) y que se vaya con la próxima lectura. | S |
| U-004 | 1 | Tres formas de cerrar un aviso en el mismo lugar: ✕, «Cerrar» y «Entendido». | `components/caja/CajaAvisos.svelte` | P | Una sola: la ✕. | S |
| U-005 | 2 | **«Sin conexión con el sistema.» se dice dos veces** (etiqueta del encabezado y banda), no dice qué hacer, y **queda en pantalla cuando la conexión ya volvió**, en la caja y dentro del cobro. | `views/CajaPC.svelte:755`, `components/ModalCobro.svelte:1552`, `lib/api.ts:5` | P, R (FLU-04) · `93-sin-conexion-escaneo-1366`, `58-sin-conexion-aviso-viejo` | Una sola vez, y que se borre cuando el indicador pasa a conectado. | S |
| U-006 | 1 | Impresora caída: dos franjas («No se pudo imprimir…» y «No se pudo abrir el cajón…») por una sola causa, que quedan durante la venta siguiente. El texto está bien. | avisos de la caja | P · `56-impresora-caida` | Una sola franja. | S |
| U-007 | 3 | **El cartel verde «Cambios guardados.» entra arriba, corre toda la ficha 72 px y no se va** (a los 10 s seguía). Con el stock prendido, los botones de stock quedan cortados abajo. Pasa en producto, oferta y grupo. | `components/productos/FormProducto.svelte:308`, `components/ofertas/FichaOferta.svelte:770` | P · [m06f], [m02h] | «✓ Guardado» al lado de Guardar, sin ocupar lugar. | S |
| U-008 | 2 | Devolución con factura: al terminar se apilan dos franjas verdes que empujan la lista de ventas. | `components/ModalDevolucion.svelte` | P · `37-anulada-con-nota-credito` | Una sola franja. | S |
| U-009 | 3 | **Hoy: 10 renglones con el mismo triángulo; uno solo era urgente.** El rojo y el ámbar usan el mismo ícono y casi el mismo peso. Contando menú, caja y Configuración son 17 marcas a la vez. Cinco de los seis ámbar son de puesta en marcha (en un local ya configurado no estarían). | `views/Hoy.svelte:534-544` | P · [p01], [p50] | La puesta en marcha aparte, en un renglón, sin triángulo. Un renglón por tema. ◆ | M |
| U-010 | 2 | **La misma factura sale en dos avisos**, y el segundo dice «trabada hace más de 24 h» cuando tenía minutos. | `backend/internal/contabilidad/dominio/salud.go:232-241`, `backend/internal/fiscal/servicio/salud.go:16-25` | P, R (FLU-02; Medio en la verificación) · [p01] | Contar para ese aviso solo lo que de verdad lleva 24 h. | S |
| U-011 | 2 | **Cobros: «3 para revisar» se lee cinco veces** (menú, pestaña, tarjeta, cartel ámbar y en rojo en cada renglón). El cartel no agrega nada a la tarjeta. | `views/CobrosRecibidos.svelte:440-446` | P, L (FUX-04) · [p01c] | Sacar el cartel ámbar. ◆ | S |
| U-012 | 2 | **Copias: seis carteles a la vez por una sola falta** (la contraseña): el rojo de arriba, tres renglones rojos iguales en la tabla, el rojo del panel y uno ámbar, más el de Drive. Lo que lo arregla, «Cargar contraseña», es un botón blanco; el azul es «Conectar con Google Drive». | `components/configuracion/FraseBackup.svelte`, `BackupDrive.svelte` | P · [p33] | Un cartel con el botón adentro, y ese botón en azul. | S |
| U-013 | 2 | Ganancia y Mapa: un cartel ámbar de cuatro renglones (uno por cuenta sin comisión). En Ganancia va debajo de otro. Empujan la tabla 170 px. | `backend/internal/pos/dominio/rentabilidad.go:244` | P · `11-informes-otro-rango`, `02-informes-mapa` | Un renglón: «4 comisiones sin cargar · Cargar comisiones». | S |
| U-014 | 2 | «Cambió hoy» en los 1.899 productos recién importados: no dice nada y tapa el dato cuando sí importa. | `components/productos/ListaProductos.svelte:478` | P · [m02c] | No contar la importación como cambio. | S |
| U-015 | 2 | Carteles: «⚠ Pendiente: oferta nueva» en naranja con triángulo en cada renglón. Es una tarea, no un problema. | `components/etiquetas/PestanaCarteles.svelte:91` | P · `10a-carteles` | «Sin imprimir», sin triángulo. | S |
| U-016 | 1 | Color de alarma para ceros: «Con problemas: no entraron · 0 ⚠»; Mapa con rótulos rojo y ámbar y «Ver la tabla» en grupos vacíos; el triángulo de «Ofertas» fijo en el menú en todas las pantallas (también en la caja); ícono azul de información en cada cliente «al día». | `lib/rentabilidad.ts:221`, `components/productos/importador/Importador.svelte`, menú | P · [m11q] (triángulo del menú) | Gris y sin botón cuando es cero. | S |
| U-017 | 2 | Cierre Z: la franja roja de avisos del sistema ocupa tres renglones y termina en «Y 1 aviso más.» (Parte de lo raro del texto es el nombre del negocio de prueba, «Almacén con certificado por vencer».) | `components/ModalDeclaracion.svelte` | P · [k49] | «3 avisos del sistema · Ver». | S |
| U-018 | 1 | Carteles que repiten lo que ya dice la pestaña o la tarjeta: «Hay 1 comprobante sin salir» en Facturas; «Tope anual · Falta cargar el tope» en cada tarjeta de Conciliación (además de Hoy y Configuración). | `views/FacturacionPendiente.svelte:383`, `components/conciliacion/PanelCuit.svelte` | P, L (FUX-09) | Del cartel de Facturas dejar solo «El más viejo es del …». ◆ | S |
| U-019 | 1 | Compra: el aviso de que subió el costo sale en el renglón («Subió 18 %») y otra vez en una franja abajo. | `components/compras/FormCompra.svelte` | P · `11g-compra-dos-lineas` | Dejar el del renglón. | S |

### 3.2 Importes y datos repetidos

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-020 | 3 | **Cobro mixto: dos «Falta» con importes distintos a la vez.** Franja «Falta cobrar $4.700», recuadro grande «Falta $2.700» y botón apagado «Falta $2.700». El segundo es «lo que faltaría si anoto este». Es el peor estado de la ventana. | `components/ModalCobro.svelte:1218-1219` | P · [k23] | Queda la franja; el botón dice «Agregar $2.000 con QR». **$** | S |
| U-021 | 2 | Esperas (QR, Point, transferencia): el importe 3 veces, «QR» 4, el alias 3. | `components/cobro/MarcoEspera.svelte:93-95` | P, L (FUX-18) · [k06] | Sacar «Esperando $…» del pie. ◆ | S |
| U-022 | 2 | Cobrar una deuda: cobrando todo, el importe aparece 7 veces. Con un solo cargo, la tabla y el resumen dicen lo mismo. | `components/cobrocc/TablaQueSePaga.svelte:62` | P · [k41] | Con un solo cargo, solo la tabla con «Queda». | S |
| U-023 | 2 | Tarjeta: las cuotas tienen un campo y además los botones 1/3/6; con recargo, tres números para una cuenta. | `components/cobro/PanelTarjeta.svelte:134` | P · [k14] | Con tabla de recargos, solo los botones. **$** | S |
| U-024 | 2 | Después de cobrar con un medio digital: «anotado a mano» dos veces; «Ticket: No se imprime» junto al botón «Reimprimir el ticket». El número grande es el total acá y el vuelto en efectivo. Pagando justo, un «Vuelto $0» enorme es lo que más se ve. | `components/caja/DespuesDeCobrarDigital.svelte:93-106` | P · [k15], [k31] | Sacar los renglones Pago y Ticket; queda «Factura C». | S |
| U-025 | 2 | Fiado sin cliente, dicho tres veces: «¿A la cuenta de quién va?», el botón «Falta el cliente» y la franja «Elegí un cliente para fiar (W).» | `lib/cobro.ts:634`, `components/ModalCobro.svelte:1220` | P · [k21] | Queda la pregunta con su botón; `Enter` abre el buscador. | S |
| U-026 | 1 | Factura pedida: «Con factura: Factura C por $6.700», la casilla tildada y atrás «Con factura». El botón de la caja y la casilla del cobro dicen distinto para lo mismo. | `components/caja/CajaCobrar.svelte:47-61`, `components/cobro/FacturaCobro.svelte:25` | P, L (FUX-12) · `27-factura-pedida` | Dejar la casilla; mismo texto en los dos. ◆ | S |
| U-027 | 2 | Devolución: «Se devuelve $2.500», «Devolvele en efectivo $2.500» y «Devolver $2.500». (Con pago mixto los dos primeros son distintos: ahí sirven.) | `components/ModalDevolucion.svelte:541` | P, L (FUX-23) · [k36] | Sacar «Se devuelve» solo cuando coincide con el de abajo. El del botón queda. **$** | S |
| U-028 | 2 | Hoy: «8 productos para reponer» tres veces (aviso, panel y botón). Con el stock apagado, la columna «Quedan» es toda rayas. | `views/Hoy.svelte:180-188` y `:623-655` | P, L (FUX-05) · [p01] | Con stock apagado no mostrarlo; si no, sacar el renglón de la izquierda. ◆ | S |
| U-029 | 1 | «Caja cerrada» cuatro veces: etiqueta del encabezado, centro, pie del menú y campo de código. Se ve una vez por día. | `components/caja/CajaCabecera.svelte:79` | P, L (FUX-10) · [c01] | Sacar la etiqueta del encabezado. ◆ | S |
| U-030 | 1 | Ofertas: «Vigentes» en la tarjeta y en un botón; el título de la oferta dos veces seguidas en la ficha; «Imprimir cartel» y «Hacer el cartel» hacen lo mismo. | `components/ofertas/ListaOfertas.svelte:191`, `FichaOferta.svelte:733,770` | P, L (FUX-22) · `08l-ofertas-lista` | Queda la tarjeta; un solo nombre para el cartel. | S |
| U-031 | 1 | Clientes: a «Deudores» se llega por la pestaña, por el filtro «Con deuda» y por el botón «Ver deudores», los tres a la vista. | `components/clientes/ResumenClientesPanel.svelte:31` | P · `01-clientes-1920` | Sacar «Ver deudores». | S |
| U-032 | 1 | Facturas: «Corregir y reenviar» está en el renglón y en el detalle del mismo comprobante. Molesta poco. | `views/FacturacionPendiente.svelte:413-419` y `:467-485` | P, L (FUX-09) | Dejar el del detalle. ◆ | S |
| U-033 | 2 | Importar: la IA se pregunta dos veces y se contradice (paso 2 «Prendido», paso 3 casilla sin tildar, y en el resumen «Pedir sugerencias», que además está prendido con la clave sin cargar). | `components/productos/importador/Importador.svelte:330,406` | P · [m14d] | Una sola pregunta. | S |
| U-034 | 1 | Consultar precio: tres renglones que casi siempre dicen nada («Stock: No se controla», «Oferta vigente: No tiene», «Grupo de precio: No tiene»). | `components/ModalConsultor.svelte:176` | P · `27-consultor-resultado` | Mostrarlos solo cuando hay algo. | S |
| U-035 | 1 | Columnas y renglones vacíos: en grupos de precio, Código «—» (los productos sí tienen código) y Stock «—»; «Costo $0 · Ganás —»; en la compra, «Subtotal —, IVA —, Percepciones —»; en rubros, «· con productos» al lado de la columna Productos. | `components/productos/RubrosCategorias.svelte:240`, ficha de grupo, `FormCompra.svelte` | P · [m05a] | Mostrar el código; sacar lo que no tiene dato. | S |
| U-036 | 1 | Renglón del ticket: la insignia de rubro (un cuadradito con una letra, casi siempre «A») no tiene título; el «1» en Cantidad de los descuentos no significa nada. | `components/caja/CajaTicket.svelte` | P · [c43] | Sacar el «1» (va con U-041). | S |

### 3.3 Palabras que significan dos cosas

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-037 | 3 | **«Sin factura / sin facturar» quiere decir cuatro cosas.** En la caja, «1 sin facturar» es la factura rechazada. En Facturas, «Ventas sin factura» estaba vacía. En Ventas, «Sin factura» son las ventas en efectivo y fiado. En Conciliación, «Sin facturar $27.500» es plata digital. Son cinco lugares con cuatro textos. | `components/IndicadorFacturacion.svelte:20`, `views/FacturacionPendiente.svelte:126` | P, L (FUX-06) · [p10], [k41] | Una palabra para cada cosa: «1 factura trabada» en la caja; decir cuáles en «Ventas sin factura». | S |
| U-038 | 2 | **«Seña»**: en tickets en espera es una marca para reconocer al cliente («campera roja»); en «Más › Seña o envase» es plata que deja el cliente. | `components/ModalEspera.svelte:107,126,193` | P · [k50] | En espera, «Nota». Es costumbre del Dueño: ver sección 7. ◆ | S |
| U-039 | 3 | **«Dar de baja»**: en Informes › Mermas es tirar mercadería; el botón rojo de la ficha es dejar de vender el producto. Además la merma no está donde uno la busca (la ficha). | `components/productos/CamposPanelProducto.svelte:347`, `components/mermas/ModalMermaBaja.svelte:274` | P, L (FCON-16) · [m02k] | El rojo pasa a «Dejar de vender»; al lado de «Ajustar stock», «Anotar una merma». **Nota (2026-12-28):** el Dueño deshizo el cambio de nombre en Mermas; sigue «Dar de baja mercadería» y el botón «Dar de baja». | S |
| U-040 | 1 | «Quitar» resta uno (`Supr`) y también borra el renglón entero (la ✕). En Gestión: Borrar, Quitar, Sacar y Eliminar para sacar algo de una lista. Molesta poco. | `components/caja/CajaTicket.svelte`, varios | P, L (FCON-12) | «Borrar» para lo que desaparece, «Quitar» para sacar de una lista. | S |
| U-041 | 3 | **El descuento a un producto queda como «1 Descuento AJUSTE −$500»**, igual al del ticket entero y sin decir de qué producto es. «AJUSTE» es palabra del sistema. | `components/caja/CajaTicket.svelte:117-121,249` | P · [c43] | «Descuento en Leche La Serenísima» o «Descuento al ticket», sin «1» ni «AJUSTE». | S |
| U-042 | 2 | Hoy le habla al Dueño en tercera persona («Lo arregla el Dueño en Configuración», «Las destraba el Dueño en Facturas pendientes») y nombra una pantalla que en el menú se llama «Facturas». | `lib/saludVista.ts:17-22` | P · [p01] | «Cargala en Copias de seguridad»; usar el nombre del menú. | S |
| U-043 | 2 | Jerga en Auditoría, columna Detalle: «dispositivo_emparejado · reemparejado», «Accion: no_es_venta · … Hacia: NoEsVenta». En Configuración: «/var/lib/pos/balanza» y «plu.csv». En el cobro: «Se factura sola, a nombre del negocio dueño de esa terminal». | `lib/auditoriaVista.ts`, `components/configuracion/LocalYEquipos.svelte`, `components/cobro/PanelTarjeta.svelte` | P · [p42], [k14] | Traducir las claves que faltan; «Carpeta de la balanza». | S |
| U-044 | 1 | «Ventana abierta» y «Lector en pausa» nombran la misma situación (la primera sale solo en el alta rápida y el consultor). | `components/base/EtiquetaModo.svelte:18-19` | P · [c12b], [k23] | Una sola etiqueta. | S |
| U-045 | 1 | Lo mismo escrito de varias maneras: «6 productos» y «10 artículos» en la misma pantalla; «$1.200/100 g» en el botón rápido y «$12.000 el kilo» en el ticket; «$1230» en la franja y «$1.230» en la etiqueta; «1902» y «1.901»; «-$500» en la tabla de lotes y «Faltan $500» en la ficha; el signo menos de cuatro formas (dos en el mismo renglón de la cuenta del cliente); «1,500 kg» y «1,5 kg»; fechas de seis formas; «Almacén · Almacén»; «Dueño · Dueño». | `lib/dinero.ts:62-70`, `lib/cierre.ts:24,45`, `views/LotesTarjeta.svelte:157`, `components/clientes/CuentaClientePanel.svelte:351-352` | P, V (FCON-02 y FCON-15, Bajo), L (FCON-05, FCON-14) · [m01e] | Un formateador para el signo, uno para cantidades, uno para fechas. **$** (hay vectores compartidos con Go) | M |
| U-046 | ≈1 | «Cómo está todo» tiene tres nombres en tres pantallas (Hoy, «Cómo está el sistema» en la caja, Diagnóstico). | `lib/saludVista.ts:49-50`, `components/configuracion/Diagnostico.svelte:283` | L (FUX-07) | «Avisos» en la caja y «Revisión de la PC» en Diagnóstico. ◆ | S |
| U-047 | 2 | Importar: **«Códigos que cambiaron · 327»** muestra el código de barras y dice «Código nuevo: 50001». Lo que cambió es el código interno; leído así parece que se cambiaron 327 códigos de barras. | `components/productos/importador/Importador.svelte:496-506` | P · `14f-importar-resumen` | Columna «Código interno: antes → ahora». | S |
| U-048 | 2 | Categorías: «Cambiar nombre» está arriba de las categorías y cambia el nombre **del rubro**. Los cuatro «Borrar» punteados no borran (el rubro tiene productos). | `components/productos/RubrosCategorias.svelte:240,245` | P · [m05a] | «Cambiar nombre del rubro»; mostrar Borrar solo si se puede. | S |
| U-049 | 2 | Textos que dicen algo que no es: «Los demás se leyeron bien» cuando son 3 en total; «2,350 kg u.»; «Suma de los renglones $0» con costos a la vista; «Última exportación 26/12» sin haber exportado; «Historial: Sin cambios todavía» al lado de «Cambió hoy»; «Los últimos días abiertos» con días que no llegaron; «El domingo no abrís» con un día de datos; «Intentos: 0» en una factura ya rechazada; «Para hacer hoy · 0 · nada vencido». | `components/compras/RevisionBoleta.svelte:132,229`, `components/productos/ExportarPLU.svelte:82`, `lib/hoyVista.ts:157` | P · [m14d], [p01] | Texto según el caso. | S |

### 3.4 Qué queda en pantalla después de una acción

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-050 | 3 | **Después de un cobro mixto solo se nombra el efectivo.** Efectivo + QR + Tarjeta por $6.700 queda como «Vuelto $0 · Total $6.700 · pagó $2.000 en efectivo». Parece que faltara plata. | `lib/ultimaVenta.ts:43-47` | P, R (FLU-03) · [k26] | Un renglón por medio cobrado. | S |
| U-051 | 3 | **Una venta fiada se anuncia «Venta N cobrada · $5.000».** No se cobró: se anotó. No dice a quién. | `lib/ultimaVenta.ts:35-36`, `lib/cobroQR.ts:557-559` | P, R, V (FLU-01; Medio en la verificación) · [v09] | «Anotado en la cuenta de María Gómez». | S |
| U-052 | 2 | Efectivo con factura pedida: el resumen muestra solo «Vuelto $0». Ni una palabra de la factura (el renglón «Factura C · Saliendo…» existe solo en el resumen digital). | `components/caja/CajaTicket.svelte:168-178` | P · [k31] | El mismo renglón «Factura C» en los dos resúmenes. | M |
| U-053 | 3 | **Retiro, ingreso y pago a proveedor cierran la ventana y no dejan nada en pantalla.** Si el cajón no se abre, el cajero no sabe si quedó anotado y puede cargarlo dos veces. | `views/CajaPC.svelte:1780,1787` | P · [c65] | Aviso verde «Retiro de $5.000 anotado.» que se va solo. | S |
| U-054 | 2 | «Salir del modo Dueño» no cambia nada a la vista: abajo sigue diciendo «Dueño». El texto «Dueño · sin verificar» existe pero está oculto. | `components/caja/CajaCabecera.svelte:97`, `components/marco/MenuPrincipal.svelte:86` | P · `91-salir-modo-dueno` | Mostrarlo. | S |
| U-055 | 2 | Alta de producto guardada: la lista de la izquierda no marca ni muestra el producto nuevo; no dice si la etiqueta se imprimió. | `components/productos/FormProducto.svelte` | P · `01g-alta-guardada` | Marcar el nuevo en la lista; decir «Etiqueta en la cola». | S |
| U-056 | 2 | Aumento aplicado: la vista previa se borra y no hay botón para ir a imprimir las etiquetas. | `components/productos/AumentoMasivo.svelte:275` | P | Botón «Imprimir las etiquetas» en el aviso de listo. | S |
| U-057 | 2 | Compra guardada: «Precios para revisar» propone $150 para un producto que ya vale $150 y dice «Margen 15 % → 30 %». No hay nada para revisar y el 30 % no es cierto. | `components/compras/DetalleCompra.svelte` | P · `11h-compra-guardada` | No listar si el sugerido es igual al precio de hoy. **$** | S |
| U-058 | 2 | Cobrar una deuda termina en una ventana «Cobro registrado» que hay que cerrar. La venta común no la tiene. | `components/ModalCobroCC.svelte` | P · `42-deuda-cobro-registrado` | Aviso que se va solo, como en la venta. | S |
| U-059 | ≈2 | **Configuración pierde lo cargado sin avisar** al cambiar de sección o de pantalla (Local y equipos, Caja y teclas, Fiado; también los permisos tildados de un cajero). En producto, oferta y grupo sí avisa. | `views/Configuracion.svelte`, `components/configuracion/Usuarios.svelte` | V (FGES-01 Medio, FGES2-05 Bajo) | El mismo aviso «Tenés cambios sin guardar». | M |
| U-060 | ≈2 | Si la respuesta de un cobro no llega, la caja queda en «Registrando el cobro…» sin salida (`Esc` no cierra, la ✕ está apagada). No cobra dos veces. Tras recargar, el resumen de la última venta no aparece: el cajero no sabe si cobró hasta abrir `Alt+T`. | `lib/api.ts:148` | V (Medio) | Plazo al pedido y una salida que lleve a ver la venta. **$** | M |
| U-061 | 1 | La oferta terminada sigue mostrando «No conviene. Queda menos que tu margen mínimo.» y los botones «Sacar». | `components/ofertas/FichaOferta.svelte` | P · `08p-terminada` | Solo lectura al terminar. | S |
| U-062 | 1 | Configuración › «Controlar el stock · Prendido» sigue mostrando abajo «Apagado, no se descuenta ni se avisa de faltantes.» | `components/configuracion/PreciosStock.svelte:221` | P | Texto según la llave. | S |

### 3.5 Teclado: dónde Enter, Esc y las flechas no hacen lo esperable

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-063 | 3 | **`Esc` en la espera de QR, Point o transferencia cancela el cobro con una sola tecla, sin preguntar.** Si el cliente ya estaba pagando, el pago entra sin venta. | `components/EsperaQR.svelte:73` (y las otras dos esperas) | P, R · `09-qr-tras-esc` | El primer `Esc` muestra «¿Cancelar el cobro? Esc otra vez»; el botón rojo sigue cancelando directo. **$** | S |
| U-064 | 3 | **`Esc` en el cobro con una parte ya anotada («Efectivo $2.000») la descarta sin avisar.** | `components/ModalCobro.svelte` | P, R (sin captura) | Preguntar solo si hay partes anotadas. **$** | S |
| U-065 | 2 | Cobro mixto: `Enter` con efectivo parcial no anota la parte; muestra un aviso con cara de error («Faltan $4.700: tocá otro medio para el resto.»). | `components/ModalCobro.svelte:988-992` | P · [k22] | Que `Enter` anote la parte (lo que hoy hace «Agregar»). **$** | S |
| U-066 | 3 | **En los buscadores, `Enter` y la flecha no eligen.** Lista de productos (hay que dar 10 `Tab`), buscar producto en una oferta y en la boleta, lista de deudores de `Alt+W`. Es lo que más se nota usando Gestión. | `components/productos/ListaProductos.svelte:403`, `components/ofertas/BuscarProductoOferta.svelte:83`, `components/compras/ModalElegirProducto.svelte` | P, R · [m02c], [m08j] | Flecha abajo pasa a la lista; `Enter` abre el primero. | M |
| U-067 | 2 | Sumar uno o borrar un renglón del ticket: solo con mouse (`+` y `−` no hacen nada; 3 `Supr` para un renglón de 3). En la devolución de una parte, los − y + también son solo mouse. | `teclado/caja.ts:237`, `config/atajos.json`, `components/ModalDevolucion.svelte:394-396` | P · [c79], [k36] | `+` suma al renglón marcado; `Mayús+Supr` lo borra. Tecla nueva: pasa por el Dueño. | M |
| U-068 | 2 | «Crear producto», en el aviso de código inexistente, no tiene tecla: hay que agarrar el mouse con el cliente esperando. | `components/caja/CajaAvisos.svelte:257`, `views/CajaPC.svelte:1125` | P · [c79] | `Enter` con el aviso a la vista y el campo vacío abre el alta. | S |
| U-069 | 1 | Cancelar ticket: `Enter` sin motivo da error; elegir el motivo por teclado pide `Tab` y `Espacio`. | ventana de cancelar | P · `86-cancelar-tras-enter` | `1`, `2`, `3` eligen el motivo. | S |
| U-070 | ≈2 | `Enter` no confirma en «Anotar un pago» (Compras › Pagos) ni en «Impuestos del costo» (ficha de producto). En el resto de las ventanas sí. | `components/compras/agenda/ModalPagoNuevo.svelte:120-149`, `components/productos/ModalImpuestosCosto.svelte:65-98` | V (FCON-01, Medio) | Que la ventana resuelva `Enter` como las demás. | S |
| U-071 | ≈2 | Dentro del cobro, la tecla `C` («Hacer factura por esta venta») se muestra con `Alt` pero no hace nada. Con el mouse sí. | `components/cobro/FacturaCobro.svelte:25` | V (FCAJA-01, Medio) | Que ande, o no mostrarla. | S |
| U-072 | 1 | El foco no arranca donde hace falta: «Oferta nueva» sin foco en ningún campo; «Proveedor nuevo» fuera de Nombre; alta sin código (hay que hacer clic en Nombre); en el Cierre Z, contar billete por billete pide 5 `Enter` de más. | `components/ofertas/FichaOferta.svelte`, ventana de proveedor | P · `08a-oferta-nueva`, `11b-proveedor-nuevo` | Foco en el primer campo que se llena. | S |
| U-073 | 3 | **Alta rápida como Dueño: después del nombre, `Tab` cae en Costo, no en el precio.** Si escribe el precio ahí y da `Enter`: «Ingresá un precio mayor a $0», margen «−100», precio «$0». El precio es un campo pero está dibujado como cartel amarillo. Es lo peor de la caja. | `components/ModalProductoRapido.svelte:295-345` | P · [c12b] | Nombre → **precio** (campo común) → costo y margen. **$** ◆ (el archivo cita la lámina del alta del Dueño) | S |
| U-074 | 2 | La ayuda no dice que **manteniendo `Alt` se ven las teclas sobre cada botón**, que es la mejor ayuda de la caja. «N*» no se entiende sin probar. `F6` figura para dos cosas. | `components/ModalAyuda.svelte:87` | P · `28-ayuda-H-1366`, `90-alt-teclas-visibles-1366` | Una línea arriba; «3* y el código». | S |
| U-075 | 1 | `A`, `M` y `B` abren el mismo campo con el mismo texto; no se nota en qué se diferencian. La ayuda y Configuración las nombran distinto. | búsqueda de la caja | P · `18-tecla-A` | Mostrar en el campo qué busca. | S |
| U-076 | ≈2 | En Hoy › «Efectivo en el cajón» › «Ver», una lectura del lector con el foco en el PIN se manda como PIN (cuenta como intento malo; a los 5 se bloquea 5 minutos). En las demás ventanas de PIN probadas se ignora con sonido. | `components/base/PinEnVentana.svelte:66-72`, `views/Hoy.svelte:492` | V (Medio). El mismo camino lo usa `components/cobros/VentanaConPin.svelte:130` (15 usos): **no reproducido ahí** | Que el `Enter` de la ráfaga no confirme. | S |
| U-077 | s/g | La lista de clientes ordena los nombres con acento al final («Marta» antes que «María»). Escribir «mar» + `Enter` asignó a Marta. Propongo 2: es fácil fiarle al cliente equivocado. | ventana de cliente | P | Orden que no dependa del acento. | S |
| U-078 | 1 | Asistente: tocar un ejemplo llena el campo pero no pregunta. | `views/Asistente.svelte:317` | P · `41-asistente-pregunta` | Que pregunte al tocarlo. | S |
| U-079 | 2 | Cuenta de cobro nueva: «Después de agregarla, elegila en la lista para conectarla». Podría quedar elegida. | `components/configuracion/CuentasCobro.svelte` | P · `30-cuenta-nueva` | Dejarla elegida. | S |

### 3.6 Callejones sin salida

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-080 | 3 | **Hoy › «Ver el turno» no muestra el turno**: lleva a la caja y no abre nada. Al lado hay otro botón «Ver» (muestra la plata y queda auditado): dos «Ver» pegados. | `views/Hoy.svelte:485` (enlace a `#/`) y `:473` | P, L (FUX-02) · [p10] | Abrir «Cómo va el turno», o llamarlo «Ir a la caja»; el otro, «Ver cuánto hay». | S |
| U-081 | 3 | **«Falta elegir el rubro de Mercado Pago José» → «Ir a Cuentas de cobro» abre otra cuenta** (Banco Nación). En la cuenta correcta el rubro tampoco está: solo aparece al prender «Facturarlos solos». Para facturar a mano hay que prender la facturación automática. Es lo más grave del área de plata. | `components/configuracion/CuentaFicha.svelte:514-517`, `views/CobrosRecibidos.svelte:427` | P (dos veces) · [p01c], [p20], [p30] | Mostrar siempre el rubro en la ficha y abrir la cuenta que nombra el cartel. **$** (el guardado valida el rubro con la llave, `:266`) | S |
| U-082 | 3 | **«Hacer una copia ahora» sin contraseña contesta «Primero cargá la contraseña de las copias en Configuración, Copias de seguridad»**, y el Dueño está en esa pantalla. | `backend/internal/backups/adaptadores/http/rutas.go:275` | P · [p33] | Que el botón abra «Cargar contraseña». | S |
| U-083 | 3 | **Cierre Z: «Ver los tickets» cierra el Z.** Al salir de los tickets se vuelve a la caja y hay que contar de nuevo. | `components/ModalDeclaracion.svelte:633` | P · [k49], [k50] | Al cerrar los tickets, volver al paso 2 con lo contado. | M |
| U-084 | 2 | Búsqueda de la caja: «No hay resultados» no ofrece crear el producto. | `components/PanelBusqueda.svelte:158` | P · `17-busqueda-sin-resultados` | «Crear producto» ahí mismo. | S |
| U-085 | 2 | Conciliación: desde acá no se resuelve nada. Cada renglón manda a otra pantalla, que abre la lista entera y no ese cobro, y no hay vuelta salvo por el menú. | `views/Conciliacion.svelte:263` | P · `01-conciliacion-1920` | Abrir ese cobro o esa factura. | M |
| U-086 | 2 | La nota de crédito no se alcanza desde la pantalla «Facturas» (sale de Ventas, de un cobro facturado o de la cuenta del cliente). | `views/FacturacionPendiente.svelte` | P | Un botón «Ventas» en Facturas. | S |
| U-087 | 1 | Pedidos: «Este proveedor no tiene WhatsApp… cargale el número» no lleva a la ficha del proveedor. | pantalla de pedidos | P · `13d-pedido-armado` | Enlace a la ficha. | S |
| U-088 | 3 | **Stock: tres niveles (general, categoría, producto) en tres pantallas, y ninguno dice dónde está el otro.** Empezar a contar un producto son 9 pasos, 2 ventanas y 2 pantallas. Con el general prendido, igual no se cuenta nada. Usándolo, no se sabe por qué la ficha no muestra el stock. | `components/configuracion/PreciosStock.svelte:221`, `components/productos/ModalControlStock.svelte`, `RubrosCategorias.svelte` | P, L (FUX-26) · `06c-controlar-stock-modal` | En cada uno, un renglón con enlace al otro. | S |
| U-089 | 2 | El menú: Ventas (la lista de ventas) no está en el menú ni en «Caja y turno», solo con `Alt+T`. Lotes, Conciliación y Auditoría son pestañas que nadie busca ahí la primera vez. «Abrir turno» no está en «Caja y turno», donde sí está «Cerrar el turno». | `components/marco/MenuPrincipal.svelte`, `views/CajaPC.svelte:1088-1108` | P · `02-menu-caja-turno-sin-turno` | Sumar «Ventas» y «Abrir turno» al menú «Caja y turno». | S |
| U-090 | s/g | «Pedir factura» está siempre a la vista; sin un CUIT preparado, tocarlo da el error rojo «No hay un CUIT listo para facturar.» | `components/caja/CajaCobrar.svelte:47-61` | P · [c82] | Apagado cuando no hay CUIT listo. | S |
| U-091 | ≈2 | Cobro con rubro no habilitado: después de «Cobrar igual», si el QR vence, «Cobrar de nuevo con QR» falla con «Esa cuenta no puede facturar algún rubro del ticket». Un segundo clic da lo mismo. | `stores/cobroCaja.svelte.ts:352-376` | V (FCOB-01, Medio). No probado en Point ni transferencia. | Que el reintento lleve la confirmación ya dada. **$** | S |
| U-092 | 2 | **Botones apagados que no dicen por qué:** en la boleta, «+» de cada renglón, «Leer la boleta» (falta el proveedor) y «Guardar la compra»; en carteles, «Guardar como PDF» (solo anda en A4); en listas, «Guardar 0 cotizaciones». | `components/compras/CompraDeBoleta.svelte:259`, `LeerBoleta.svelte:493` | P · [m11q], [m12d] | Una línea al lado: «Elegí el proveedor», «Falta la cantidad y el costo». | S |
| U-093 | s/g | «Cobrar una cuenta» (cobrar un fiado) está dentro de «Más», entre cosas que se usan mucho menos. | `components/caja/CajaAccionesTicket.svelte` | P · `30-menu-mas` | Subirlo en el menú. | S |

### 3.7 Errores lejos del campo y obligatorios sin marcar

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-094 | 3 | **Alta de producto: dice «Completá el nombre y el precio para guardarlo» y al guardar sale «Falta la categoría.»** Arriba, sin marcar el campo, con el foco en Precio. El cartel corre el formulario 70 px. Ningún obligatorio está marcado. | `components/productos/FormProducto.svelte:536`, `lib/formProducto.ts:190` | P · [m01e] | «nombre, precio y categoría»; error bajo el campo y foco ahí. | S |
| U-095 | 3 | **Oferta nueva: los errores salen de a uno y arriba** (primero la vigencia; al corregir, «Poné un título.»). Título y «Hasta» son obligatorios y no están marcados. Ya dice «● Sin guardar» con todo vacío. | `components/ofertas/FichaOferta.svelte:747` | P · [m08d] | Todos juntos y al lado del campo; título propuesto con el producto; «Hasta» con una fecha. | S |
| U-096 | 3 | **«¿Conviene?» dice «Poné el precio para ver cuánto ganás» con el precio ya puesto.** Lo que falta es la fecha «Hasta» o el costo del producto. | `components/ofertas/Simulador.svelte:43` | P · [m08d] | Decir lo que falta de verdad. | S |
| U-097 | 2 | Cobro: los avisos amarillos salen en una franja arriba de todo, lejos del campo, y la ventana se corre («Ingresá la marca de la tarjeta.», «Elegí un cliente…»). En la venta grande se suman dos franjas que dicen lo mismo. | `lib/cobro.ts:366`, `components/cobro/CobroReceptor.svelte:32`, `lib/fiscalCobro.ts:146` | P · [k14], [k21] | Error debajo del campo, con el foco ahí; uno solo. | S |
| U-098 | s/g | Descuento con una cajera: el error rojo «Ingresá el PIN del Dueño.» sale antes de que pueda escribirlo. | `components/ModalAjuste.svelte:225` | P · `73-descuento-pin-cajera` | Mostrarlo recién al confirmar. | S |
| U-099 | 1 | El error debajo de un campo tiene tres formas (ícono + frase; «✕ » + frase; frase sola), y además el cartel arriba. | `components/base/Campo.svelte:109`, 23 sitios con «✕ » | P, L (FCON-09) · [m02k] | Una sola forma. | M |
| U-100 | 1 | Error del servidor en el cobro: «Algo salió mal. Probá de nuevo.» No dice si se cobró o no. | `components/ModalCobro.svelte` | P · `53-error-servidor` | Agregar «No se cobró nada» cuando es cierto. | S |

### 3.8 A 1366×768

**Lo bueno primero:** no hay barra horizontal en ninguna pantalla repasada, y todas las ventanas de cobro entran sin cortar botones. La ayuda de teclas entra entera.

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-101 | 2 | Caja con un cliente con deuda vencida: la fila de botones pasa a dos renglones, el ticket pierde uno y el nombre se corta a «Marta …» mientras la deuda sale entera. | `components/caja/CajaAccionesTicket.svelte:116-125` | P · [c61] | Cortar primero «debe $…»; dejar nombre y triángulo; una sola fila. ◆ (el archivo cita una lámina para el nombre corto) | S |
| U-102 | 2 | Caja con ticket largo: el aviso tapa medio renglón y se ven 11 de 37. Con un aviso y un cliente con deuda entran 9 renglones. | `views/CajaPC.svelte:1245-1300` | P · [c76] | Sale solo al arreglar U-001 y U-002. | — |
| U-103 | 2 | Ficha del producto: queda la mitad abajo (stock, vencimiento, historial y ventas no se ven sin bajar); «Dar de baja el producto» queda flotando arriba de «Ventas y compras»; los botones del encabezado pasan a un segundo renglón. | `views/Productos.svelte:343`, `components/productos/CamposPanelProducto.svelte:347` | P · [m90] | Subir stock y vencimiento; el botón rojo al final del contenido; «Buscar fotos» solo con ícono. | M |
| U-104 | 2 | Hoy: «Para tener en cuenta» muestra dos avisos y medio de seis en un recuadro con barra propia. | `views/Hoy.svelte:544` | P · [p50] | Sale solo al arreglar U-009. | — |
| U-105 | 1 | Recuadros chicos con barra propia: Ventas › «Por medio de pago» (126 px para cuatro renglones); la ficha del CUIT mide 1.451 px en un recuadro de 692; en la cuenta del cliente la fecha se corta («26/12 16…»). | Informes, `components/configuracion/CuitFicha.svelte`, `components/clientes/CuentaClientePanel.svelte` | P, V | Darles el alto que sobra; una columna más angosta. | S |
| U-106 | 2 | (En cualquier tamaño.) **La ventana de cobro cambia de alto, de ancho y de lugar según el medio**: el título y la ✕ saltan, y el foco cae en un lugar distinto cada vez. | `components/ModalCobro.svelte` (contenedor) | P · [k22], [k14], [k06] | Alto mínimo fijo y borde de arriba fijo. Ojo: a 1366×768 hay poco alto. | M |

---

## 4. Por área

### 4.1 Venta en caja

**Pasos por tarea** (desde el foco en el código):

| Tarea | Pasos | Ventanas | Juicio |
|---|---|---|---|
| Abrir la caja | `F`, importe, `Enter` | 1 | Bien |
| Cambiar de operador | `U`, PIN, `Enter` | 1 | Bien |
| Vender 8 productos | 8 lecturas | 0 | Al mínimo |
| Varios iguales | `4*` y la lectura | 0 | Muy claro |
| Buscar por nombre | `M`, letras, `Enter` | 0 | Bien |
| Pesable a mano | PLU, `Enter`, gramos, `Enter` | 1 | Bien |
| Producto que no existe (cajera) | clic, nombre, `Tab`, precio, `Enter` | 1 | Bien; falta la tecla (U-068) |
| Producto que no existe (Dueño) | clic, nombre, `Tab`, costo, `Tab`, margen, `Enter` | 1 | **Tosco** (U-073) |
| Descuento | `D`, valor, `Enter` | 1 | Bien |
| Mandar a espera / retomar | `F3` / `Q` y el número | 0 / 1 | Lo mejor del área |
| Cliente en el ticket | `W`, letras, `Enter` | 1 | Bien |
| Consultar precio | `V`, lectura, `Esc` | 1 | Bien |
| Retiro / ingreso / pago a proveedor | 3 / 4 / 5 | 1 | Bien; no confirma (U-053) |

```mermaid
flowchart LR
  A[Lectura desconocida] --> B[Aviso rojo + «Crear producto»]
  B -->|solo con mouse| C[Ventana Producto nuevo]
  C -->|Cajero: nombre, Tab, precio, Enter| D[Creado y en el ticket]
  C -->|Dueño: nombre, Tab, costo, Tab, margen, Enter| D
```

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

```mermaid
flowchart LR
  A[Ticket A] -->|F3| B[Vacío · «En espera · 1»]
  B -->|escanear| C[Ticket B]
  C -->|Q| D[Ventana Tickets en espera]
  D -->|1…9| E[Vuelve A; B queda guardado solo]
```

**La pantalla, mirada** (1920×1080): menú 185 px, ticket 1.090 px, columna de productos rápidos 598 px (31 % de la pantalla). El total en la banda amarilla es lo que más se ve y está pegado a «Cobrar»: la jerarquía está bien.

Problemas de esta área que no entraron en la sección 3:

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-107 | 2–3 | **El descuento en % a «Todo el ticket» queda fijo en pesos.** 10 % sobre $26.800; se siguió escaneando hasta $138.320 y el descuento siguió en −$2.680, perdido en el medio de la lista. El renglón no dice el %. | `components/ModalAjuste.svelte:84-101` | P, R · [c76] | Decisión del Dueño (sección 7). Como mínimo, que la ventana diga «Se calcula sobre lo cargado hasta ahora». **$** | S el texto / L el cálculo |
| U-108 | s/g | Con un renglón de descuento marcado, la ventana de descuento ya no muestra «Se aplica a» y no explica por qué. | `components/ModalAjuste.svelte` | P · `44-descuento-reabierto` | Una línea que lo diga. | S |
| U-109 | s/g | La columna de productos rápidos ocupa el 31 % de la pantalla y con 6 botones queda casi toda en blanco; el ticket de 30 ítems muestra 13 renglones. | `views/CajaPC.svelte:1313` | P · [c68] | Más angosta cuando tiene pocos botones. ◆ (es disposición general) | M |
| U-110 | 1 | Ticket largo: no hay señal de que hay renglones ocultos arriba. | `components/caja/CajaTicket.svelte` | P · [c76] | «37 renglones» en el encabezado de la tabla. | S |
| U-111 | 1 | Tickets en espera: el botón del pie dice «Retomar el de las 16:16»; con dos del mismo minuto no dice cuál. «En espera · 1» es chico y gris para un cliente esperando. | `components/ModalEspera.svelte:124` | P · [k50] | Nombrar el ticket por su número. | S |
| U-112 | 1 | Retiro: el rótulo «Motivo (opcional: no viene ninguno marcado)» explica el sistema. | `components/ModalMovimientoCaja.svelte:201` | P, L | «Motivo (opcional)». | S |

### 4.2 Cobro, factura y cierre

**Pasos por tarea** (desde el ticket ya cargado):

| Tarea | Pasos | Ventanas | Juicio |
|---|---|---|---|
| Efectivo justo | `Espacio`, `Enter` | 1 | Al mínimo |
| Efectivo con vuelto | `Espacio`, importe o billetes, `Enter` | 1 | Bien |
| QR | `Espacio`, `Alt+3`, `Enter` y esperar | 1 | Bien; ruido en la espera (U-021) |
| Tarjeta con Point | 3 teclas + cuotas | 1 | Bien |
| Tarjeta a mano | 2 teclas + marca | 1 | Viene la cuenta equivocada (U-113) |
| Transferencia | 4 teclas (la última confirma que es de ese cliente) | 1 | Bien |
| Fiado con cliente | `Espacio`, `Alt+5`, `Enter` | 1 | Bien |
| Mixto de dos / tres medios | unas 6 / unas 10 acciones | 1 | **Tosco** (U-020, U-065) |
| Anular una venta | 6 acciones | 3 | Aceptable |
| Devolver una parte | 8 o más | 3 | Solo mouse (U-067); un paso de más (U-117) |
| Cobrar una deuda | `Alt+W`, nombre, `Enter`, importe, `Enter`, `Enter` | 2 | Una ventana de más (U-058) |
| Cierre Z con «solo el total» | `Z`, importe, `Enter`, clic, `Enter` | 1 | Bien |

```mermaid
flowchart LR
  A[Cobro] -- Alt+3 --> B[QR elegido]
  B -- Enter --> C[Esperando el pago]
  C -- paga --> D[Caja: venta cobrada]
  C -- vence --> E[Venció sin pago · Cobrar de nuevo / otro medio]
  C -- no responde --> F[No sabemos si pagó · Ya pagó: cargar a mano]
  C -- Esc o Cancelar --> G[Ticket, sin cobro ⚠ sin preguntar]
```

```mermaid
flowchart LR
  A[Efectivo: escribe 2.000] -- Enter --> B[Aviso amarillo: Faltan $4.700, tocá otro medio ⚠]
  A -- Agregar o tocar otro medio --> C[Falta cobrar $4.700 · Efectivo $2.000 anotado]
  C -- medio 2, monto, Agregar --> D[Falta cobrar $2.700]
  D -- medio 3, Enter --> E[Espera o caja]
```

```mermaid
flowchart LR
  A[Alt+T Ventas] -- elegir venta --> B[Deshacer esta venta…]
  B --> C{¿Qué pasó?}
  C -- devuelve productos --> D[Cantidades + motivo] --> F[Ventas: Devolución registrada]
  C -- anular toda --> E[Motivo] --> F
  C -- corregir factura --> G[Nota de crédito: todo o una parte] --> F
```

```mermaid
flowchart LR
  A[Z] --> B[Paso 1: contar billetes o solo el total]
  B -- Enter --> C[Paso 2: ventas, efectivo, Faltan/Sobran, para revisar, nota]
  C -- clic Cerrar el turno --> D[Turno cerrado · Listo]
  C -- Ver los tickets --> E[Tickets en espera] -- Esc --> F[Caja: el cierre se perdió ⚠]
```

**Carga mental** (lista de 8 puntos): el cobro simple falla 0–1 (baja); el mixto falla 3 (moderada); el cobro de deuda falla 2.

Problemas de esta área que no entraron en la sección 3:

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-113 | 2 | Tarjeta «A mano»: la cuenta que viene elegida es «Point Mercado Pago», no el posnet a mano. Y la lista de terminales de «Con el Point» ofrece también «Posnet Payway (a mano)». | `components/cobro/PanelTarjeta.svelte` | P · [k14] | Proponer la última terminal a mano usada. **$** | S |
| U-114 | 2 | Mixto de tres medios: mirando el panel de Tarjeta, el botón principal dice «Cobrar $2.000 con QR». | `components/ModalCobro.svelte:1223-1226` | P · [k24] | Rótulo del medio que se pide ahora, o «Cobrar» a secas. | S |
| U-115 | 1 | Con el DNI cargado dice «Cliente: DNI 28…» pero el botón sigue diciendo «Identificar cliente», y avisa que «una vez cargado no se cambia». El mismo control es botón en unos estados y enlace en otros. | `components/ModalCobro.svelte:1529` | P · [k24] | Solo «Cliente: DNI 28…», sin botón. | S |
| U-116 | 2 | Cobrar una deuda no se parece al cobro del ticket: medios sin ícono, cuenta en un desplegable, «Imprimir el comprobante» tildado (en el ticket viene sin tildar), «Vuelto $0» antes de escribir nada. | `components/ModalCobroCC.svelte:115` | P · [k41] | Igualar el valor de «Imprimir» (decidir cuál). | S |
| U-117 | 2 | Devoluciones: «Ver ventas» y «Devolver una venta» del menú «Más» abren exactamente lo mismo; entrando por «Devolver», el paso «¿Qué pasó?» sobra. El motivo es texto libre al anular y tres opciones al devolver una parte. | `components/caja/CajaAccionesTicket.svelte:97-98`, `components/consultar/VentanaDeshacer.svelte` | P, L (FUX-19) · [k36] | Una sola entrada «Ventas y devoluciones». ◆ | S |
| U-118 | 2 | Cierre X: no muestra cuánto efectivo debería haber. En el X y en el Z los nombres de cuenta se cortan con «…» («Transferencia · Banco Nación (a …»). | `components/ModalDeclaracion.svelte`, `ModalCierreX.svelte` | P · [k49] | Columna «N ventas» más angosta; el nombre entero. | S |
| U-119 | 1 | Efectivo de un solo medio: al lado de «Recibió» hay un «Agregar» y un «Borrar» que no se usan. | `components/ModalCobro.svelte` | P · [k22] | Mostrarlos al empezar un mixto. | S |
| U-120 | ≈2 | «Corregir y reenviar» una factura le pide el PIN dos veces seguidas a un **Cajero** (una ventana aparte y otra vez adentro). Con el Dueño operando no lo pidió. | `views/FacturacionPendiente.svelte:214-218,502-533`, `components/pendientes/ModalReceptorReenvio.svelte:129` | V (FUX-01, Medio) | Un solo PIN. Fuera del alcance «solo el Dueño» de esta etapa. | M |
| U-121 | 1 | Detalle de una devolución: «Remanente $0» y «Entregada: —». | `components/consultar/PanelVenta.svelte` | P · `37-anulada-con-nota-credito` | «Queda por devolver». | S |
| U-122 | 1 | Tarjeta a mano: «Marca» y «Últimos 4» se ven siempre, aun con «Controlar lotes» apagado. Dos campos más en el cobro más apurado. | `components/cobro/PanelTarjeta.svelte:91-112` | P, L | Preguntarle al Dueño si los usa (sección 7). | S |
| U-123 | ≈3 | **El cobro muestra «Cliente: CUIT 20…» y la factura sale a Consumidor Final**, sin ninguna señal de que el dato se descartó. Es una decisión de regla (ADR 0041, punto 14), no un error de programación: el sistema hace lo que dice la regla, pero la pantalla dice lo contrario. | ventana de cobro, `components/cobro/CobroReceptor.svelte` | V (ARCA-01, Alto) | Decisión del Dueño (sección 7). | — |

### 4.3 Mercadería

**Pasos por tarea:**

| Tarea | Pasos | Ventanas | Juicio |
|---|---|---|---|
| Alta con código | 5 | 0 | Muy bien |
| Cambiar un precio | buscar, clic, tipear, `Enter` | 0 | Bien; sin teclado no se llega al renglón (U-066) |
| Cargar un costo | — | 0 | **Grave** (U-124, U-125) |
| Aumento a una categoría | 5 | 1 | De lo mejor |
| Crear un grupo / cambiarle el precio | 3 clics / 3 pasos | 1 | Limpio |
| Empezar a contar el stock de un producto | 9 | 2 (y 2 pantallas) | **Tosco** (U-088) |
| Anotar una merma | 5 | 1 | Simple, pero escondida (U-039) |
| Oferta de precio | 7 | 0 | Bien; errores de a uno (U-095) |
| Imprimir las etiquetas que cambiaron | 2 clics | 0 | La mejor |
| Compra a mano, por renglón | 4, todo con teclado | 0 | Muy bien |
| Boleta con IA, por renglón | 2 ventanas + cantidad y costo a mano | 2 | **Tosco** (U-137) |
| De «qué falta» al pedido listo | 3 clics | 0 | Muy bien |
| Importar 1.899 productos | 5 clics, 7 segundos | 0 | Muy bien |

#### Los dos de gravedad 4: son errores, además de problemas de uso

Los dos están en `frontend/src/components/productos/BloquePrecioProducto.svelte` y los dos tocan precios: se arreglan con prueba.

**U-124 (gravedad 4) — Tipear el costo rompe el margen y no deja guardar.**
- **Qué pasa.** Ficha con precio $110. Al tipear «70» en Costo, el Margen queda en «1471,4», sale en rojo «El margen va de 0 a 1000 %.» y Guardar no guarda. Para salir hay que borrar el margen a mano.
- **Por qué.** El margen se calcula con el **primer dígito** que se tipea (el 7: de $7 a $110 hay 1.471,4 %) y no se vuelve a calcular con el costo entero. En la segunda captura pasa lo mismo: costo 120, precio $180, margen «17900» (calculado con el 1).
- **Dónde.** `BloquePrecioProducto.svelte:88-100`: el margen de un producto ya guardado se lee una sola vez del costo y el precio del momento (`untrack`). Y `:137`.
- **Cómo se comprobó.** Reproducido 3 veces usando la aplicación, en fichas recién abiertas y con el precio recién cambiado. [m02k], [m02h] (y `02l-precio-a-mano-y-costo`).
- **Arreglo.** Recalcular el margen con el costo completo, no con el primer dígito. Esfuerzo S. Riesgo medio: con prueba.

**U-125 (gravedad 4) — Cargar el costo cambia el precio de venta solo.**
- **Qué pasa.** Si el costo entra de una vez (pegado), el precio cambia sin preguntar. Producto a $70, costo 100: el precio pasó a $150, con la leyenda «Calculado: costo + margen». Chocolinas bajó sola de $180 a $150 **y así quedó guardada** (se ve después en la cola de etiquetas). El Dueño quería anotar un costo, no cambiar el precio.
- **Dónde.** `BloquePrecioProducto.svelte:129-137`: cuando el cálculo devuelve un precio, se escribe directo en el campo.
- **Cómo se comprobó.** Reproducido usando la aplicación. [m02m] (y `09a-etiquetas-cola`).
- **Arreglo.** En un producto ya guardado, **proponer** el precio («Sugerido $150 · Usar») y que el Dueño lo acepte. En el alta sí puede calcularse solo. Esfuerzo M. Riesgo medio: con prueba.

**U-126 (gravedad 3) — El campo Margen no coincide con «Ganás … %».** En la misma captura el campo dice «−30» y el renglón de abajo «Ganás $50 (50 %)». En otra: costo $130, precio $150, Margen «30» y abajo «Ganás $20 (15,4 %)»: el campo muestra el margen de la categoría, no el real. Dónde: el mismo archivo. Comprobado usando la aplicación: [m02m], [m90]. Arreglo: un solo margen, el real. Sale junto con U-125.

```mermaid
flowchart TD
  A[Productos] -->|tipea en el buscador| B[Lista filtrada]
  B -->|Enter o flecha: no pasa nada ⚠| B
  B -->|clic en el renglón, o 10 Tab| C[Ficha]
  C -->|clic en la franja amarilla, tipea, Enter| D[Precio guardado, historial al día]
  C -->|tipea el costo| E{¿Qué pasa?}
  E -->|tipeando| F[Margen absurdo, error rojo, no deja guardar ⚠]
  E -->|pegado de una| G[El precio de venta cambia solo ⚠]
```

```mermaid
flowchart TD
  A[Productos] -->|clic Producto nuevo| B[Ficha vacía, foco en Código]
  B -->|escanea| D[Completa nombre y marca, foco en Precio]
  D --> F[Tipea precio]
  F -->|Enter| G{¿Eligió categoría?}
  G -->|no| H[Cartel rojo arriba: Falta la categoría. Foco sigue en Precio ⚠]
  H -->|mouse a Categoría| J[Guardar]
  G -->|sí| J
  J --> K[Ficha guardada + cartel verde arriba que empuja ⚠]
```

```mermaid
flowchart TD
  A[Configuración › Fiado, precios y stock] -->|prende Controlar el stock, Guardar| B[Productos › ficha]
  B -->|Controlar el stock| C[Ventana: como la categoría / siempre / no]
  C -->|Controlar siempre, Guardar| D[Ficha con Stock, Avisar en]
  D -->|Ajustar stock| E[Ventana: Hay ahora, Contaste]
  E -->|número, Enter| F[Stock al día]
  F -.->|otra pantalla| G[Compras › Reposición: qué falta]
  F -.->|otra pantalla| H[Informes › Mermas: Dar de baja mercadería]
```

```mermaid
flowchart TD
  A[Compras] -->|Leer una boleta| B[Elige el archivo]
  B --> C[Elige proveedor · Leer la boleta apagado hasta elegirlo]
  C -->|Leer la boleta| D[Revisá lo que se leyó: foto al lado, renglones]
  D -->|Elegir el producto| E[Ventana: parecidos, buscar]
  E -->|clic| D
  D -->|Pasar a la compra| F[Renglones «Sin cargar», sin cantidad ni costo ⚠]
  F -->|clic en el nombre| G[Ventana Editar línea: Cantidad y Costo vacíos ⚠]
  G -->|tipea los dos, Listo| F
  F --> H[Guardar la compra]
```

```mermaid
flowchart TD
  A[Productos › Balanza e importar] -->|Elegir el archivo| B[1 Archivo: pantalla entera]
  B -->|Seguir| C[2 Columnas: todas reconocidas + Opciones]
  C -->|Seguir| D[3 Revisar: vuelve a la pestaña, al lado de Exportar a la balanza ⚠]
  D -->|Importar 1.899 productos| E[4 Resumen: pantalla entera]
  E -->|Terminar| F[Productos]
```

Problemas de esta área que no entraron en la sección 3:

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-124 | 4 | Tipear el costo deja el margen absurdo y traba el guardado (detalle arriba). | `components/productos/BloquePrecioProducto.svelte:88-100,137` | P (3 veces) · [m02k], [m02h] | Recalcular con el costo entero. **$** | S |
| U-125 | 4 | Cargar el costo cambia el precio de venta sin preguntar (detalle arriba). | `components/productos/BloquePrecioProducto.svelte:129-137` | P · [m02m] | Proponerlo, no escribirlo. **$** | M |
| U-126 | 3 | El campo Margen no coincide con «Ganás … %» (detalle arriba). | `components/productos/BloquePrecioProducto.svelte` | P · [m02m], [m90] | Un solo margen, el real. **$** | con U-125 |
| U-127 | s/g | La franja amarilla del precio no parece un campo editable hasta que se le hace clic (en la ficha y en el alta rápida). | `components/productos/BloquePrecioProducto.svelte`, `components/ModalProductoRapido.svelte` | P · [m02k], [c12b] | Forma de campo. ◆ | S |
| U-128 | s/g | La fuente de códigos trae «300 g» pero lo pega en el nombre y deja «Contenido neto» vacío. | alta de producto | P · [m01e] | Pasarlo a Contenido neto. | S |
| U-129 | 2 | La lista de productos viene en el orden en que se cargó, no se puede ordenar y no muestra el stock; no hay «Stock bajo» en «Para revisar». El pie usa dos renglones. | `components/productos/ListaProductos.svelte:478` | P · [m02c] | Orden alfabético; pie en un renglón. | S |
| U-130 | s/g | El orden cambia entre alta y ficha (Costo y después Grupo de precio; en la ficha guardada, al revés). Con stock prendido, el botón «Control» solo no dice qué controla. | `components/productos/FormProducto.svelte` | P · [m01e], [m02k], [m06f] | Mismo orden; «Control de stock». | S |
| U-131 | 2 | Aumentar precios: el rótulo «Redondear al más cerca…» sale cortado también a 1920; «Ver cómo quedan» es el paso principal y está dibujado como secundario; con precios bajos manda el redondeo (se pidió 12 % y salieron +5,3 %, +42,9 % y +50 %) y nada lo resume. | `components/productos/AumentoMasivo.svelte:257` | P · `03a-aumento` | «Redondear de a»; botón principal; una línea «queda entre 5 % y 50 %». | S |
| U-132 | 2 | Un combo que **pierde plata** (−$44,62 por combo) se activó sin ninguna parada: solo el texto «No conviene». | `components/ofertas/FichaOferta.svelte` | P · `08l-ofertas-lista` | Una pregunta cuando la ganancia es negativa. | S |
| U-133 | 1 | Ofertas: por cantidad, el 3×2 hay que calcularlo a mano (no hay «3×2», «2×1» ni «2.ª al 50 %»); en la lista, Estado muestra una sola cosa («Bajo tu margen» tapa «vence»); «Cartel» y «WhatsApp» se ven solo en el renglón elegido. | `components/ofertas/` | P · `08m-ofertas-vencen-pronto` | Atajos para las promos comunes (idea: va a `docs/ideas.md`). | M |
| U-134 | 1 | Etiquetas: no hay casilla para marcar o desmarcar todas. | `components/etiquetas/PestanaEtiquetas.svelte` | P · `09a-etiquetas-cola` | Casilla en el encabezado. | S |
| U-135 | 2 | Carteles: la vista del cartel es chica (unos 215 px) dentro de un panel con medio alto vacío, y es lo que el Dueño quiere mirar. | `components/etiquetas/PestanaCarteles.svelte` | P · `10a-carteles` | Vista más grande. | S |
| U-136 | 2 | Compra a mano: el pago viene en «Ya la pagué» sin que nadie lo elija. Si era a pagar, queda como pagada y no entra en Pagos. | `components/compras/FormCompra.svelte` | P · [m11q] | Sin elegir, o recordar lo último de ese proveedor. **$** | S |
| U-137 | 3 | **Boleta con IA: lo que se leyó se pierde al pasar a la compra.** En la revisión se ve «24 u. · $266,67»; en la compra el renglón dice «Sin cargar — — —» y al abrirlo Cantidad y Costo están vacíos (la lectura queda como texto chico arriba). Son dos ventanas y dos datos a mano por renglón; en ese paso ya no se ve la foto. Con 20 renglones es más trabajo que cargarla a mano. | `components/compras/ModalEditarLineaBoleta.svelte:124` | P · [m11q] (la IA falsa devolvió los tres «para revisar»; no se vio un renglón «seguro») | Que vengan cargados con lo leído, para confirmar con `Enter`. **$** | S |
| U-138 | 2 | Lista de un corredor: después de elegir el producto hay que tildar además la casilla del renglón. Sin tildar, «Guardar 0 cotizaciones» apagado, con un renglón ya «Seguro». | `components/compras/SubirLista.svelte:219`, `RevisionLista.svelte` | P · [m12d] | Al elegir, queda tildado. | S |
| U-139 | 2 | Importar: la pantalla cambia de forma entre pasos (1, 2 y 4 ocupan todo; el 3 vuelve a la pestaña, al lado de «Exportar a la balanza»); «Importar 1.899 productos» es el botón principal y está dibujado como secundario; «Así se lee» arranca con la columna `id`. | `components/productos/importador/Importador.svelte` | P · [m14d] | Los cuatro pasos con la misma forma; botón principal. | M |
| U-140 | s/g | La pestaña «Balanza e importar» junta dos cosas que no tienen que ver. | `views/Productos.svelte` | P · [m14d] | Dos pestañas. ◆ | S |

### 4.4 Plata, facturas y sistema

**¿Son muchas pantallas para lo mismo?** No. Hoy, Cobros (3 pestañas), Facturas (2) e Informes (7) hacen falta y cada una tiene su trabajo. **Lo que sobra no son pantallas sino copias del mismo aviso.** No hay que juntar pantallas: hay que sacar repeticiones.

**Las tres preguntas de todos los días:**

| Pregunta | Cómo se contesta hoy | Clics | Qué falta |
|---|---|---|---|
| ¿Cuánto vendí y gané? | Hoy: las dos primeras tarjetas. Semana o mes: Informes › Ganancia | 1 (hoy) · 4 (mes) | Las tarjetas de Hoy no llevan a Informes |
| ¿Me falta facturar o revisar algo? | Hoy › «Hay que resolver» › «Ir a…» | 2 | Se pierde entre los avisos de puesta en marcha (U-009) |
| ¿Me deben o debo plata? | «Debo»: Hoy. «Me deben»: Clientes | 1 y 1 | «Te deben» no está en Hoy (U-146) |

**Pasos por tarea:**

| Tarea | Pasos | Juicio |
|---|---|---|
| Enterarse a la mañana | 1 clic | Estorban los avisos (U-009) |
| Facturar un cobro de Mercado Pago | 3 clics (4 con la segunda ventana) | Callejón si falta el rubro (U-081) |
| Marcar «No es venta» | 3 | Bien; se puede deshacer |
| Conciliar | 2 clics | No se resuelve nada desde ahí (U-085) |
| Controlar un lote | 2 clics, clic al campo, importe, `Enter` | La pantalla más limpia |
| Corregir una factura rechazada | 3 clics más los datos | Bien |
| Cobrarle a un cliente | 3 clics, importe, `Enter`, `Enter` | El mejor flujo |
| Alta de un cajero | 3 clics más los datos | Bien |
| Conectar Mercado Pago | unos 9 clics en 2 ventanas | Un paso de más (U-079) |
| Cargar el tope del Monotributo | escribir categoría, tope y fecha, y elegir la categoría del CUIT | Tosco (U-142) |
| Buscar quién hizo qué | 2 clics y un filtro | Bien; jerga en el detalle (U-043) |

```mermaid
flowchart LR
  A[Caja] -->|clic Hoy| B[Hoy]
  B --> C{¿Hay que resolver?}
  C -->|Ir a Facturas| D[Facturas]
  C -->|Ir a Cobros| E[Cobros]
  C -->|Ir a Copias| F[Config · Copias]
  B -->|Ver el turno| G[Caja vacía ⚠ callejón]
```

```mermaid
flowchart TD
  A[Cobros] --> B{¿La cuenta tiene rubro?}
  B -->|no| C[Cartel: Falta elegir el rubro]
  C -->|Ir a Cuentas de cobro| D[Abre otra cuenta ⚠]
  D -->|clic en la cuenta| E[El rubro no se ve ⚠]
  E -->|prender Facturarlos solos| F[Aparece el rubro] --> G[Guardar] --> A
  B -->|sí| H[Facturar]
  H --> I[¿Facturar este cobro?]
  I --> J{¿Se parece a un pago anotado?}
  J -->|sí| K[Segunda ventana: Facturar igual]
```

```mermaid
flowchart TD
  A[Config · Copias de seguridad] -->|Hacer una copia ahora| B{¿Hay contraseña?}
  B -->|no| C[Cartel rojo: cargala en Config, Copias ⚠ ya está ahí]
  B -->|sí| D[Copia hecha]
  A -->|Cargar contraseña| E[Ventana]
```

Problemas de esta área que no entraron en la sección 3:

| ID | G | Qué pasa y qué ve la persona | Dónde | Comprobado | Arreglo | Esf. |
|---|---|---|---|---|---|---|
| U-141 | 2 | Facturar un cobro: la advertencia «Puede ser un pago que ya anotaste» llega **después** de haber confirmado «Facturar $3.500». Dos ventanas seguidas para una decisión. Además comparó $3.500 con un pago de $3.050. | `components/cobros/FacturarCobro.svelte:103`, `views/CobrosRecibidos.svelte:522` | P · `35-cobros-facturado` | La duda en la primera ventana. **$** ◆ (la duda la contesta el backend con un 409) | M |
| U-142 | 2 | Tope del Monotributo: para ver cuánto falta hay que escribir a mano la categoría, el tope y la fecha, y después elegir la categoría del CUIT. La ventana abre con una raya suelta arriba y un campo «Categoría» de texto libre con una «E» de ejemplo. Mientras tanto, Hoy lo pide con cuatro avisos. | `components/configuracion/TopesCategoria.svelte:142` | P · [p52] | Categoría como lista A–K; sacar la raya; el tope junto a la categoría del CUIT. **$** | S |
| U-143 | 2 | Configuración, donde se nota el sistema: «Punto de venta» está en «Conexión con ARCA» y otra vez, editable, en «Tope y proyección»; «Opciones y cuotas» (duración del QR, «Controlar lotes», recargo por cuotas) es un enlace de texto al pie de la lista; «La caja todavía cobra a mano · Prender» es una llave de todo el sistema metida en la ficha de una cuenta, y no se ve dónde se apaga; «Fiado, precios y stock» también tiene códigos e impuestos. | `components/configuracion/CuitFicha.svelte:302`, `CuentaFicha.svelte`, `CuentasCobro.svelte` | P · [p30] | Punto de venta en un solo lugar; «Opciones y cuotas» como botón o sección. | S |
| U-144 | 2 | Configuración: «Guardar» está arriba a la derecha, lejos de lo que se cambia; apagado y con borde punteado parece otra cosa; en Copias, Usuarios y Diagnóstico desaparece. | `views/Configuracion.svelte` | P · [p20] | Guardar al pie del panel que cambió. ◆ | M |
| U-145 | 1 | Usuarios: «Cambiar el PIN» del cajero abre una ventana; el del Dueño lleva a una pantalla aparte. Acá el guardar está en el panel; en el resto, arriba. | `components/configuracion/Usuarios.svelte` | P · `50-1366-configuracion-usuarios` | Los dos en ventana. | S |
| U-146 | 2 | Hoy: «Te deben $…» no está (hay que ir a Clientes); las tarjetas no llevan a Informes; la fila de tarjetas cambia de alto al tocar «Ver». | `views/Hoy.svelte` | P · [p01] | Sumar «Te deben» a una tarjeta existente. ◆ | M |
| U-147 | 1 | Informes: cada pestaña elige el período a su manera (lista de períodos; «30 días / 60 días»; «Más de N días»). | `components/gestion/InformesTabs.svelte` | P | La misma lista donde tenga sentido. | S |
| U-148 | s/g | Diagnóstico: «Cómo está todo», que es lo que el Dueño le lee al técnico, queda cuarto, debajo de tres pruebas. | `components/configuracion/Diagnostico.svelte:283` | P · `03-config-diagnostico` | Subirlo primero. | S |
| U-149 | 1 | Lotes de tarjeta: el foco no cae en el campo del total al entrar ni al cambiar de lote. | `views/LotesTarjeta.svelte` | P · `01-lotes-tarjeta-1920` | Foco en el total. | S |
| U-150 | ≈2 | Facturas dice cosas que no son: «Todas las facturas salieron.» con «Ventas sin factura · 1» debajo; «Conectado con ARCA en Modo prueba» sin haber probado nunca la conexión; «DNI 0 · Consumidor final» en una factura a consumidor final (y «Copiar los datos» arma ese mismo texto para el contador). | `views/FacturacionPendiente.svelte:378,447`, `components/configuracion/CuitFicha.svelte:308-310`, `lib/pendientes.ts:256-257` | V (FARCA-01 y FARCA-02, Medio), R (FLU-05, Bajo) | Texto según el estado real. | S |
| U-151 | 1 | Auditoría: la lista de acciones para filtrar tiene más de 60 opciones. | `lib/auditoriaVista.ts` | P · [p42] | Agruparlas, o un buscador en la lista. | S |
| U-152 | ≈1 | Una ganancia negativa se lee «Ganás -$50» (ficha de grupo, alta rápida, simulador de oferta). En Hoy saldría «-$1.200» sin palabra ni color (no se comprobó que pueda pasar). | `components/ofertas/Simulador.svelte:47`, `components/productos/FichaGrupoPrecio.svelte:399`, `views/Hoy.svelte:450` | L (FCON-02) | «Perdés $50». | S |
| U-153 | ≈1 | Piezas que cada pantalla resolvió a mano y por eso se ven distinto: «Cargando…» (unos 45 párrafos distintos), el error de carga con reintento (cuatro formas; tres ventanas de la caja con el estilo viejo), tres maneras de hacer una tabla, y el texto sin tamaño de Gestión, que hereda una escala vieja. | `components/caja/ErrorCarga.svelte:11-27`, `app.css:163-185`, `components/gestion/MarcoGestion.svelte:43` | L (FCON-03, FCON-04, FCON-07, FCON-08) | Una pieza para cada una. | M |

---

## 5. Tabla heurística consolidada

| # | Heurística | Problemas principales | G | Dónde |
|---|---|---|---|---|
| 1 | Estado del sistema visible | Después de cobrar no se ve qué se registró: mixto (U-050), fiado (U-051), factura (U-052) · retiro sin respuesta (U-053) · el margen de la ficha no es el real (U-126) · «¿Conviene?» pide lo que no falta (U-096) · «Salir del modo Dueño» no se nota (U-054) · «sin conexión» que queda (U-005) · «Todas las facturas salieron» con una sin salir (U-150) | 3 | `lib/ultimaVenta.ts`, `BloquePrecioProducto.svelte`, `Simulador.svelte` |
| 2 | Lenguaje del usuario | «Sin factura» con cuatro sentidos (U-037) · «Dar de baja» (U-039) · «Seña» (U-038) · «Descuento AJUSTE» (U-041) · Hoy en tercera persona (U-042) · jerga en Auditoría (U-043) · «Códigos que cambiaron» (U-047) | 3 | `IndicadorFacturacion.svelte`, `CajaTicket.svelte`, `saludVista.ts` |
| 3 | Control y libertad | `Esc` cancela un cobro en espera y descarta partes anotadas (U-063, U-064) · el costo cambia el precio solo (U-125) · «Ver los tickets» pierde el conteo del Z (U-083) · tres callejones (U-080, U-081, U-082) · Configuración pierde lo cargado (U-059) | 4 | `BloquePrecioProducto.svelte`, `EsperaQR.svelte`, `ModalDeclaracion.svelte` |
| 4 | Consistencia y estándares | La ventana de cobro salta (U-106) · éxito en amarillo de advertencia (U-003) · el botón dice otro medio (U-114) · cobrar una deuda distinto de cobrar un ticket (U-116) · el importador cambia de forma (U-139) · lo mismo escrito de varias maneras (U-045) · «Guardar» que cambia de lugar (U-144) | 2 | `ModalCobro.svelte`, `ModalCobroCC.svelte`, `Importador.svelte` |
| 5 | Prevención de errores | Tipear el costo traba el guardado (U-124) · alta rápida del Dueño (U-073) · descuento % fijo en pesos (U-107) · tarjeta a mano con la cuenta del Point (U-113) · «Ya la pagué» elegido (U-136) · combo que pierde plata (U-132) · la duda de duplicado después de confirmar (U-141) · nombres con acento al final (U-077) | 4 | `BloquePrecioProducto.svelte`, `ModalProductoRapido.svelte`, `ModalAjuste.svelte` |
| 6 | Reconocer antes que recordar | Stock en tres pantallas sin pista (U-088) · la merma escondida (U-039) · nota de crédito y Ventas fuera del menú (U-086, U-089) · sin camino a las etiquetas tras un aumento (U-056) · botones apagados sin motivo (U-092) · obligatorios sin marcar (U-094, U-095) | 3 | `PreciosStock.svelte`, `FormProducto.svelte`, `FichaOferta.svelte` |
| 7 | Flexibilidad y eficiencia | Buscadores sin `Enter` ni flecha (U-066) · boleta con IA: retipear todo (U-137) · sumar y borrar renglón solo con mouse (U-067) · «Crear producto» sin tecla (U-068) · `Enter` no anota la parte (U-065) · `Enter` no confirma en dos ventanas (U-070) · tildar además de elegir (U-138) · el tope a mano (U-142) | 3 | `ListaProductos.svelte`, `ModalEditarLineaBoleta.svelte`, `teclado/caja.ts` |
| 8 | Estética y diseño minimalista | Avisos en plena venta (U-001) y en tres zonas (U-002) · Hoy con 10 triángulos (U-009) · cartel «guardado» que empuja (U-007) · dos «Falta» (U-020) · importes 3 y 7 veces (U-021, U-022) · «para revisar» cinco veces (U-011) · seis carteles en Copias (U-012) | 3 | `CajaAvisos.svelte`, `Hoy.svelte`, `ModalCobro.svelte` |
| 9 | Ayudar con los errores | Error arriba, de a uno y con el foco en otro campo (U-094, U-095, U-097) · «andá a Copias» estando en Copias (U-082) · «sin conexión» sin decir qué hacer (U-005) · «Algo salió mal» sin decir si se cobró (U-100). **Lo bueno:** los textos de falla de QR, Point y Mercado Pago. | 3 | `FormProducto.svelte`, `FichaOferta.svelte`, `rutas.go` |
| 10 | Ayuda | La ayuda no nombra `Alt`, «N*» no se entiende, `F6` dos veces (U-074) · tres teclas para un buscador (U-075). En Gestión no hay ayuda propia y los textos cortos al pie alcanzan. | 2 | `ModalAyuda.svelte` |

---

## 6. Lista completa: qué sacaría, qué juntaría, qué movería

Todos los cambios chicos de los cuatro evaluadores, sin repetidos, más los de uso de las auditorías de código. Ordenada por lo que más alivia con el cambio más chico. Ninguno es un rediseño.

**Tanda A — mucho alivio, esfuerzo S**

| # | Área | Antes → después | Dónde | Esf. | Riesgo | Marca | Hallazgo |
|---|---|---|---|---|---|---|---|
| 1 | Mercadería | El margen se calcula con el primer dígito del costo y traba el guardado → con el costo completo | `components/productos/BloquePrecioProducto.svelte:88-100,137` | S | Medio | **$** | U-124 |
| 2 | Caja | ARCA y «Conviene un retiro» en plena venta y a cualquiera → solo con el ticket vacío; ARCA solo con el Dueño | `components/caja/CajaAvisos.svelte:184`, `views/CajaPC.svelte:1279-1282` | S | Bajo | | U-001 |
| 3 | Caja | «Cajón abierto.», «Ticket cancelado.», «Envase devuelto» amarillos y fijos → verdes y se van con la próxima lectura | `stores/modalesCaja.svelte.ts:154`, `stores/operacionesCaja.svelte.ts:375,406` | S | Bajo | | U-003 |
| 4 | Caja | Retiro, ingreso y pago cierran sin decir nada → «Retiro de $5.000 anotado.» | `views/CajaPC.svelte:1780,1787` | S | Bajo | | U-053 |
| 5 | Cobro | Mixto «pagó $2.000 en efectivo» → suma «+ QR $2.000 + Tarjeta $2.700»; fiado «cobrada» → «Anotado en la cuenta de …» | `lib/ultimaVenta.ts:33-49`, `components/caja/CajaTicket.svelte:168-178` | S | Bajo (hay pruebas del texto) | | U-050, U-051 |
| 6 | Cobro | `Esc` cancela la espera → el primer `Esc` avisa, el segundo cancela | `components/EsperaQR.svelte:73` y las otras dos | S | Medio (teclado, e2e) | **$** | U-063 |
| 7 | Cobro | `Esc` descarta una parte anotada → pregunta solo si hay partes | `components/ModalCobro.svelte` | S | Medio | **$** | U-064 |
| 8 | Plata | «Ver el turno» lleva a la caja vacía → abre «Cómo va el turno»; el otro «Ver» pasa a «Ver cuánto hay» | `views/Hoy.svelte:485,473` | S | Bajo | | U-080 |
| 9 | Plata | El rubro aparece solo con «Facturarlos solos» → se ve siempre; el cartel abre la cuenta que nombra | `components/configuracion/CuentaFicha.svelte:514-517`, `views/CobrosRecibidos.svelte:427` | S | Medio (hay specs) | **$** | U-081 |
| 10 | Plata | «Hacer una copia ahora» manda a la misma pantalla → abre «Cargar contraseña» | `backend/internal/backups/adaptadores/http/rutas.go:275` y pantalla de Copias | S | Bajo | | U-082 |
| 11 | Mercadería | Cartel verde que empuja la ficha → «✓ Guardado» al lado de Guardar | `components/productos/FormProducto.svelte:308`, `ofertas/FichaOferta.svelte:770` | S | Bajo | | U-007 |
| 12 | Cobro | Dos «Falta» + botón → queda la franja; el botón dice «Agregar $2.000 con QR» | `components/ModalCobro.svelte:1218-1219` | S | Bajo | **$** | U-020 |
| 13 | Cobro | `Enter` con efectivo parcial avisa → anota la parte | `components/ModalCobro.svelte:988-992` | S | Medio | **$** | U-065 |
| 14 | Caja | Dueño: nombre → costo → margen → precio (cartel) → nombre → **precio** (campo) → costo y margen | `components/ModalProductoRapido.svelte:295-345` | S | Medio | **$** ◆ | U-073 |
| 15 | Caja | «1 Descuento AJUSTE» → «Descuento en Leche…» o «Descuento al ticket» | `components/caja/CajaTicket.svelte:117-121,249` | S | Bajo | | U-041, U-036 |
| 16 | Mercadería | Cantidad y Costo vacíos en la boleta → vienen con lo leído | `components/compras/ModalEditarLineaBoleta.svelte:124` | S | Medio | **$** | U-137 |
| 17 | Mercadería | «Completá el nombre y el precio» y después «Falta la categoría.» → los tres, error bajo el campo y foco ahí | `components/productos/FormProducto.svelte:536`, `lib/formProducto.ts:190` | S | Bajo | | U-094 |
| 18 | Mercadería | Errores de la oferta de a uno; obligatorios sin marcar → todos juntos; título propuesto; «Hasta» con fecha; foco en Título | `components/ofertas/FichaOferta.svelte:747` | S | Bajo | | U-095, U-072 |
| 19 | Mercadería | «Poné el precio…» con el precio puesto → decir lo que falta | `components/ofertas/Simulador.svelte:43` | S | Bajo | | U-096 |
| 20 | Plata | «1 sin facturar» en la caja → «1 factura trabada»; «Ventas sin factura» → decir cuáles | `components/IndicadorFacturacion.svelte:20`, `views/FacturacionPendiente.svelte:126` | S | Bajo (specs) | | U-037 |
| 21 | Plata | Dos avisos por la misma factura; «más de 24 h» con minutos → uno | `backend/internal/contabilidad/dominio/salud.go:232-241`, `fiscal/servicio/salud.go:16-25` | S | Bajo | | U-010 |
| 22 | Mercadería | «Dar de baja» dos sentidos → el rojo, «Dejar de vender»; «Anotar una merma» al lado de «Ajustar stock» | `components/productos/CamposPanelProducto.svelte:347`, `components/mermas/ModalMermaBaja.svelte:274` | S | Bajo (cambia una palabra: preguntar) | | U-039 |
| 23 | Mercadería | Stock en tres niveles sin pista → un renglón con enlace en cada uno | `components/configuracion/PreciosStock.svelte:221`, `ModalControlStock.svelte`, `RubrosCategorias.svelte` | S | Bajo | | U-088 |

**Tanda B — mucho alivio, esfuerzo M**

| # | Área | Antes → después | Dónde | Esf. | Riesgo | Marca | Hallazgo |
|---|---|---|---|---|---|---|---|
| 24 | Mercadería | El costo cambia el precio solo → lo propone y el Margen muestra el real | `components/productos/BloquePrecioProducto.svelte:129-137` | M | Medio | **$** | U-125, U-126 |
| 25 | Mercadería | Con varios resultados solo anda el mouse → flecha recorre, `Enter` elige | `components/ofertas/BuscarProductoOferta.svelte:83`, `productos/ListaProductos.svelte:403`, `compras/ModalElegirProducto.svelte`, lista de deudores | M | Bajo | | U-066 |
| 26 | Plata | Avisos de puesta en marcha con triángulo → un renglón «Faltan 5 cosas de la puesta en marcha», sin triángulo | `views/Hoy.svelte:534-544` | M | Medio (specs cuentan avisos) | ◆ | U-009, U-104 |
| 27 | Caja | Tres zonas de avisos → una, con la oferta por encima de ARCA | `views/CajaPC.svelte:1245-1300` | M | Medio | | U-002, U-102 |
| 28 | Cobro | «Ver los tickets» cierra el Z → vuelve al paso 2 con lo contado | `components/ModalDeclaracion.svelte:633` | M | Medio | | U-083 |
| 29 | Cobro | Efectivo con factura no la muestra → mismo renglón «Factura C» | `components/caja/CajaTicket.svelte:168-178` | M | Bajo | | U-052 |
| 30 | Plata | Configuración pierde lo cargado al salir → aviso «Tenés cambios sin guardar» | `views/Configuracion.svelte` | M | Medio | | U-059 |
| 31 | Cobro | La ventana de cobro salta → alto mínimo y borde de arriba fijos | `components/ModalCobro.svelte` (contenedor) | M | Medio (1366×768) | | U-106 |

**Tanda C — alivio medio, esfuerzo S**

| # | Área | Antes → después | Dónde | Esf. | Riesgo | Marca | Hallazgo |
|---|---|---|---|---|---|---|---|
| 32 | Cobro | Pie «Cancelar el cobro · Esperando $6.700» → solo «Cancelar el cobro» | `components/cobro/MarcoEspera.svelte:93-95` | S | Bajo (pruebas buscan `espera-pie`) | ◆ | U-021 |
| 33 | Cobro | Botón «Cobrar $2.000 con QR» mirando Tarjeta → el medio que se pide ahora | `components/ModalCobro.svelte:1223-1226` | S | Bajo | | U-114 |
| 34 | Cobro | Renglones «Pago: Anotado a mano» y «Ticket: No se imprime» → queda «Factura C» | `components/caja/DespuesDeCobrarDigital.svelte:95-96,103-105` | S | Bajo | | U-024 |
| 35 | Cobro | «Ingresá la marca» en franja arriba → debajo del campo, con el foco ahí | `lib/cobro.ts:366`, `components/cobro/PanelTarjeta.svelte` | S | Bajo | | U-097 |
| 36 | Cobro | Fiado sin cliente dicho 3 veces → la pregunta con su botón; `Enter` abre el buscador | `lib/cobro.ts:634`, `components/ModalCobro.svelte:1220` | S | Bajo | | U-025 |
| 37 | Cobro | Dos franjas en la venta grande → la segunda va debajo del campo Número | `components/cobro/CobroReceptor.svelte:32`, `lib/fiscalCobro.ts:146` | S | Bajo | | U-097 |
| 38 | Cobro | Tarjeta a mano con la cuenta del Point → la última terminal a mano usada | `components/cobro/PanelTarjeta.svelte` | S | Medio | **$** | U-113 |
| 39 | Cobro | Con un solo cargo, tabla + «Debe ahora / Paga / Va a deber» → solo la tabla | `components/cobrocc/TablaQueSePaga.svelte:62` | S | Bajo | | U-022 |
| 40 | Cobro | «Sin conexión con el sistema.» queda al volver → se borra al reconectar | `views/CajaPC.svelte:755`, `components/ModalCobro.svelte:1552` | S | Bajo | | U-005 |
| 41 | Caja | «Crear producto» solo con mouse → `Enter` con el aviso a la vista abre el alta | `components/caja/CajaAvisos.svelte:257`, `views/CajaPC.svelte:1125` | S | Medio (no chocar con `Q`+`Enter` ni con el lector) | | U-068 |
| 42 | Caja | La ayuda no nombra `Alt` → «Mantené Alt y las teclas se ven sobre cada botón.»; «3* y el código» | `components/ModalAyuda.svelte:87` | S | Ninguno | | U-074 |
| 43 | Caja | «Dueño» siempre → «Dueño · sin verificar» visible | `components/caja/CajaCabecera.svelte:97`, `components/marco/MenuPrincipal.svelte:86` | S | Bajo | | U-054 |
| 44 | Caja | A 1366 el nombre se corta y la fila pasa a dos renglones → cortar primero «debe $…» | `components/caja/CajaAccionesTicket.svelte:116-125` | S | Bajo | ◆ | U-101 |
| 45 | Caja | El % al ticket queda fijo → la ventana dice «Se calcula sobre lo cargado hasta ahora» (el cálculo: decisión, L) | `components/ModalAjuste.svelte:84-101` | S | Alto si se cambia el cálculo | **$** | U-107 |
| 46 | Caja | «Pedir factura» da error sin CUIT → apagado | `components/caja/CajaCobrar.svelte:47-61` | S | Bajo | | U-090 |
| 47 | Mercadería | Botones apagados sin motivo → una línea al lado | `components/compras/CompraDeBoleta.svelte:259`, `LeerBoleta.svelte:493` | S | Bajo | | U-092 |
| 48 | Mercadería | Elegir el producto y además tildar → al elegir queda tildado | `components/compras/SubirLista.svelte:219`, `RevisionLista.svelte` | S | Bajo | | U-138 |
| 49 | Mercadería | «Ya la pagué» elegido de entrada → recordar lo último de ese proveedor | `components/compras/FormCompra.svelte` | S | Medio | **$** | U-136 |
| 50 | Mercadería | Sugiere el mismo precio con un margen que no es → no listar si es igual | `components/compras/DetalleCompra.svelte` | S | Bajo | **$** | U-057 |
| 51 | Mercadería | La IA preguntada en el paso 2 y en el 3 → una sola vez | `components/productos/importador/Importador.svelte:330,406` | S | Bajo | | U-033 |
| 52 | Mercadería | «En el archivo» muestra el código de barras → «Código interno: antes → ahora» | `components/productos/importador/Importador.svelte:496-506` | S | Bajo | | U-047 |
| 53 | Mercadería | Rótulo cortado; sin salida a etiquetas → «Redondear de a»; botón «Imprimir las etiquetas» | `components/productos/AumentoMasivo.svelte:257,275` | S | Bajo | | U-131, U-056 |
| 54 | Mercadería | «Cambió hoy» en todo tras importar; pie de dos renglones → no marcar la importación; un renglón | `components/productos/ListaProductos.svelte:478` | S | Bajo | | U-014, U-129 |
| 55 | Mercadería | «⚠ Pendiente: oferta nueva» → «Sin imprimir», sin triángulo | `components/etiquetas/PestanaCarteles.svelte:91` | S | Bajo | | U-015 |
| 56 | Mercadería | Combo que pierde plata se activa sin parada → una pregunta | `components/ofertas/FichaOferta.svelte` | S | Bajo | | U-132 |
| 57 | Plata | Cartel «N cobros para revisar» → se saca; queda la tarjeta | `views/CobrosRecibidos.svelte:443` | S | Bajo | ◆ | U-011 |
| 58 | Plata | «Lo arregla el Dueño…» → «Cargala en Copias de seguridad»; «Facturas pendientes» → «Facturas» | `lib/saludVista.ts:17-22` | S | Bajo | | U-042 |
| 59 | Plata | Seis carteles en Copias → uno, con «Cargar contraseña» en azul | `components/configuracion/FraseBackup.svelte`, `BackupDrive.svelte` | S | Bajo | | U-012 |
| 60 | Plata | «Para reponer» con rayas → no se muestra con el stock apagado | `views/Hoy.svelte:623` | S | Bajo | ◆ | U-028 |
| 61 | Plata | Cuatro renglones de comisiones → «4 comisiones sin cargar · Cargar comisiones» | `backend/internal/pos/dominio/rentabilidad.go:244` y carteles | S | Bajo | | U-013 |
| 62 | Plata | Sin camino a la nota de crédito → botón «Ventas» en Facturas | `views/FacturacionPendiente.svelte` | S | Bajo | | U-086 |
| 63 | Plata | «Categoría» de texto con una «E» → lista A–K; sacar la raya | `components/configuracion/TopesCategoria.svelte:142` | S | Bajo | **$** | U-142 |
| 64 | Plata | Claves internas en «Detalle» → traducir emparejado, clave de IA y cobros recibidos | `lib/auditoriaVista.ts` | S | Bajo | | U-043 |
| 65 | Plata | Cuenta nueva: «elegila en la lista» → queda elegida | `components/configuracion/CuentasCobro.svelte` | S | Bajo | | U-079 |
| 66 | Plata | «Todas las facturas salieron» con una sin salir; «Conectado» sin probar; «DNI 0» → texto según el estado | `views/FacturacionPendiente.svelte:378,447`, `components/configuracion/CuitFicha.svelte:308-310`, `lib/pendientes.ts:256-257` | S | Bajo | | U-150 |
| 67 | Gestión | `Enter` no confirma en «Anotar un pago» ni en «Impuestos del costo» → confirma | `components/compras/agenda/ModalPagoNuevo.svelte:120-149`, `productos/ModalImpuestosCosto.svelte:65-98` | S | Bajo | | U-070 |
| 68 | Cobro | La tecla `C` del cobro se muestra y no anda → que ande | `components/cobro/FacturaCobro.svelte:25` | S | Bajo | | U-071 |
| 69 | Plata | Una lectura del lector se manda como PIN en «Efectivo en el cajón» → se ignora | `components/base/PinEnVentana.svelte:66-72` | S | Medio (lo usan 15 ventanas más) | | U-076 |
| 70 | Cobro | «Cobrar de nuevo» falla después de «Cobrar igual» → el reintento lleva la confirmación | `stores/cobroCaja.svelte.ts:352-376` | S | Medio | **$** | U-091 |

**Tanda D — alivio chico, esfuerzo S**

| # | Área | Antes → después | Dónde | Esf. | Riesgo | Marca | Hallazgo |
|---|---|---|---|---|---|---|---|
| 71 | Caja | «Seña» / «Poner una seña» en espera → «Nota» / «Poner una nota» | `components/ModalEspera.svelte:107,126,193` | S | Medio: es costumbre del Dueño | ◆ | U-038 |
| 72 | Caja | «Ventana abierta» y «Lector en pausa» → una sola | `components/base/EtiquetaModo.svelte:18-19` | S | Bajo (toca pruebas) | | U-044 |
| 73 | Caja | «Motivo (opcional: no viene ninguno marcado)» → «Motivo (opcional)» | `components/ModalMovimientoCaja.svelte:201` | S | Ninguno | | U-112 |
| 74 | Caja | Tres renglones fijos en el consultor → cada uno solo si tiene algo | `components/ModalConsultor.svelte:176` | S | Bajo | | U-034 |
| 75 | Caja | Sacar la etiqueta «Caja cerrada» del encabezado | `components/caja/CajaCabecera.svelte:79` | S | Toca pruebas | ◆ | U-029 |
| 76 | Caja | «No hay resultados» → ofrece «Crear producto»; el campo dice qué busca | `components/PanelBusqueda.svelte:158` | S | Bajo | | U-084, U-075 |
| 77 | Caja | Tres formas de cerrar un aviso → la ✕ | `components/caja/CajaAvisos.svelte` | S | Bajo | | U-004 |
| 78 | Caja | «Abrir turno» y «Ventas» fuera del menú → en «Caja y turno»; «Cobrar una cuenta» más arriba | `views/CajaPC.svelte:1088-1108`, `components/caja/CajaAccionesTicket.svelte` | S | Bajo | | U-089, U-093 |
| 79 | Caja | Cancelar ticket: motivo con `Tab` y `Espacio` → `1`, `2`, `3` | ventana de cancelar | S | Bajo | | U-069 |
| 80 | Caja | Ticket largo sin señal → «37 renglones» en el encabezado; el pie de espera nombra el ticket | `components/caja/CajaTicket.svelte`, `components/ModalEspera.svelte:124` | S | Bajo | | U-110, U-111 |
| 81 | Caja | Orden de clientes con acentos al final → orden que no dependa del acento | ventana de cliente | S | Bajo | | U-077 |
| 82 | Cobro | Cuotas: campo + botones → con tabla de recargos, solo los botones | `components/cobro/PanelTarjeta.svelte:134` | S | Bajo | **$** | U-023 |
| 83 | Cobro | «Imprimir el comprobante» tildado → igual que el cobro del ticket | `components/ModalCobroCC.svelte:115` | S | Bajo: decidir cuál | | U-116 |
| 84 | Cobro | «Se devuelve» + «Devolvele en efectivo» + botón → sacar el primero cuando coinciden | `components/ModalDevolucion.svelte:541` | S | Bajo | **$** | U-027 |
| 85 | Cobro | Con cliente cargado, botón «Identificar cliente» → solo «Cliente: DNI 28…» | `components/ModalCobro.svelte:1529` | S | Bajo | | U-115 |
| 86 | Cobro | «Ver ventas» y «Devolver una venta» → «Ventas y devoluciones» | `components/caja/CajaAccionesTicket.svelte:97-98` | S | Bajo (avisarle al cajero) | ◆ | U-117 |
| 87 | Cobro | Nombres de cuenta cortados en el cierre → columna «N ventas» más angosta | `components/ModalDeclaracion.svelte` (tabla de medios) | S | Bajo | | U-118 |
| 88 | Cobro | «Con factura» + casilla; dos textos para pedir factura → la casilla; el mismo texto | `components/cobro/FacturaCobro.svelte:25`, `components/caja/CajaCobrar.svelte:47-61` | S | Bajo | ◆ | U-026 |
| 89 | Cobro | Impresora: dos franjas; devolución: dos franjas; Z: franja de tres renglones → una cada una | avisos de la caja, `ModalDevolucion.svelte`, `ModalDeclaracion.svelte` | S | Bajo | | U-006, U-008, U-017 |
| 90 | Cobro | «Cobro registrado» que hay que cerrar; «Remanente»; «Agregar» y «Borrar» sin uso; «Algo salió mal» → aviso que se va; «Queda por devolver»; mostrarlos en el mixto; «No se cobró nada» | `components/ModalCobroCC.svelte`, `consultar/PanelVenta.svelte`, `ModalCobro.svelte` | S | Bajo | | U-058, U-121, U-119, U-100 |
| 91 | Mercadería | Textos de la boleta («Los demás…», «kg u.», «Suma $0») → según el caso | `components/compras/RevisionBoleta.svelte:132,229` | S | Bajo | | U-049 |
| 92 | Mercadería | «Vigentes» en tarjeta y botón; «Imprimir cartel» / «Hacer el cartel» → la tarjeta; un nombre | `components/ofertas/ListaOfertas.svelte:191`, `FichaOferta.svelte:733,770` | S | Bajo | | U-030 |
| 93 | Mercadería | «· con productos» y «Borrar» punteado; «Cambiar nombre» → sacar; Borrar solo si se puede; «Cambiar nombre del rubro» | `components/productos/RubrosCategorias.svelte:240,245` | S | Bajo | | U-048, U-035 |
| 94 | Mercadería | A 1366 los botones del encabezado bajan → «Buscar fotos» solo con ícono | `views/Productos.svelte:343` | S | Bajo | | U-103 |
| 95 | Mercadería | «Última exportación» sin exportar → «Todavía no se exportó» | `components/productos/ExportarPLU.svelte:82` | S | Bajo | | U-049 |
| 96 | Mercadería | Alta guardada sin marcar en la lista; «300 g» en el nombre; orden distinto entre alta y ficha; «Control»; precio sin forma de campo | `components/productos/FormProducto.svelte`, `BloquePrecioProducto.svelte` | S | Bajo | ◆ (la forma del precio) | U-055, U-128, U-130, U-127 |
| 97 | Mercadería | Sin marcar todas en etiquetas; vista del cartel chica; «PDF» apagado sin motivo; pedido sin enlace al proveedor; oferta terminada con botones; foco en Nombre del proveedor | `components/etiquetas/`, pedidos, `FichaOferta.svelte` | S | Bajo | | U-134, U-135, U-092, U-087, U-061, U-072 |
| 98 | Plata | «Punto de venta» en dos lugares; «Opciones y cuotas» como enlace → uno; botón | `components/configuracion/CuitFicha.svelte:302`, `CuentasCobro.svelte` | S | Bajo | | U-143 |
| 99 | Plata | Color y «Ver la tabla» en grupos vacíos; «0 ⚠»; triángulo fijo del menú → gris y sin botón | `lib/rentabilidad.ts:221` y Mapa | S | Bajo | | U-016 |
| 100 | Plata | Días futuros en la semana; «Para hacer hoy» → solo los que pasaron; «Vencidos hoy» | `lib/hoyVista.ts:157`, `components/clientes/ResumenClientesPanel.svelte:31` | S | Bajo (hay test del armado) | | U-049, U-031 |
| 101 | Plata | «-$500» en la tabla de lotes; foco fuera del total → «Faltan $500»; foco en el total | `views/LotesTarjeta.svelte:157` | S | Bajo | | U-045, U-149 |
| 102 | Plata | Botón repetido en Facturas; cartel que repite la pestaña → el del detalle; solo la fecha del más viejo | `views/FacturacionPendiente.svelte:383,413-419` | S | Bajo (pruebas de Facturas) | ◆ | U-032, U-018 |
| 103 | Plata | El ejemplo del asistente no pregunta; PIN del Dueño en pantalla aparte; «Cómo está todo» cuarto; ruta de carpeta; lista de 60 acciones | `views/Asistente.svelte:317`, `components/configuracion/` | S | Bajo | | U-078, U-145, U-148, U-043, U-151 |
| 104 | Plata | Recuadros chicos con barra propia; fecha cortada a 1366 | Informes, `CuitFicha.svelte`, `CuentaClientePanel.svelte` | S | Bajo | | U-105 |
| 105 | Todas | «Cómo está todo» con tres nombres; «Ganás -$50»; «Controlar el stock · Prendido» con texto de apagado; aviso de costo dos veces; descuento reabierto sin «Se aplica a»; error del PIN antes de escribir; períodos distintos en Informes | varios | S | Bajo | ◆ (los nombres) | U-046, U-152, U-062, U-019, U-108, U-098, U-147 |

**Tanda E — el resto, esfuerzo M o L**

| # | Área | Antes → después | Dónde | Esf. | Riesgo | Marca | Hallazgo |
|---|---|---|---|---|---|---|---|
| 106 | Caja | Sumar y borrar renglón solo con mouse → `+` suma, `Mayús+Supr` borra; lo mismo en la devolución | `teclado/caja.ts:237`, `config/atajos.json`, `components/ModalDevolucion.svelte:394-396` | M | Medio: tecla nueva, pasa por el Dueño | | U-067 |
| 107 | Plata | Dos ventanas seguidas al facturar → la duda va en la primera | `components/cobros/FacturarCobro.svelte:103`, `views/CobrosRecibidos.svelte:522` | M | Medio | **$** ◆ | U-141 |
| 108 | Plata | «Ir a Cobros» abre la lista → abre ese cobro; «Negocio» sin cortar | `views/Conciliacion.svelte:263` | M | Bajo | Nota (2026-12-28): R-2 volvió a cortar «Negocio» con «…» y el nombre entero en el `title`. | U-085 |
| 109 | Plata | «Te deben» no está en Hoy → en una tarjeta existente | `views/Hoy.svelte` | M | Medio | ◆ | U-146 |
| 110 | Plata | «Guardar» de Configuración arriba y lejos → al pie del panel que cambió | `views/Configuracion.svelte` | M | Medio | ◆ | U-144 |
| 111 | Mercadería | Media ficha abajo a 1366 → subir stock y vencimiento; el rojo al final | `components/productos/CamposPanelProducto.svelte` | M | Medio | | U-103 |
| 112 | Mercadería | El importador cambia de forma; botón principal secundario; «Balanza e importar» junta dos cosas → misma forma en los cuatro pasos | `components/productos/importador/Importador.svelte` | M | Medio | ◆ (las pestañas) | U-139, U-140 |
| 113 | Caja | Columna de rápidos fija de 598 px → más angosta con pocos botones | `views/CajaPC.svelte:1313` | M | Medio | ◆ | U-109 |
| 114 | Cobro | La caja queda trabada si la respuesta no llega → plazo y salida | `lib/api.ts:148` | M | Medio | **$** | U-060 |
| 115 | Facturas | PIN dos veces al Cajero en «Corregir y reenviar» → uno | `views/FacturacionPendiente.svelte:214-218,502-533` | M | Medio (seguridad) | | U-120 |
| 116 | Todas | Signo menos, kilos y fechas de varias formas → un formateador para cada uno | `lib/dinero.ts:62-70`, `lib/fecha.ts` | M | Medio (vectores compartidos con Go) | **$** | U-045 |
| 117 | Todas | Error bajo el campo en tres formas; «Cargando…», error de carga y tablas a mano → una pieza para cada una | `components/base/Campo.svelte:109`, `components/caja/ErrorCarga.svelte` | M | Bajo | | U-099, U-153 |
| 118 | Mercadería | Promos por cantidad a mano → «3×2», «2×1», «2.ª al 50 %» | `components/ofertas/` | M | — | idea (`docs/ideas.md`) | U-133 |

**Sobre las marcas.** ◆ va donde la auditoría de código dijo «el lienzo lo tiene igual», donde el evaluador avisó que cambia lo aprobado, o donde el archivo cita una lámina. El resto **no se comparó contra el lienzo** (lo pidió el Dueño): quien programe cada cambio mira antes si toca una lámina.

### Descartados: se ven, pero en la práctica no molestan

Los evaluadores que usaron la aplicación los miraron y dijeron que no hay que tocarlos.

| Hallazgo de la auditoría de código | Por qué se descarta |
|---|---|
| FUX-15: tres entradas para contar, mirar y cerrar el turno | Son tres momentos distintos, están juntas y con nombre claro. |
| FUX-03: «Movimientos» quiere decir dos cosas | En la caja el grupo se entiende solo. |
| FCON-10: «Volver», «Cancelar» y «Cerrar» para salir | Mientras `Esc` cierre todas, no confunde. |
| FUX-08: pagos y reposición con varias entradas en Compras | El número sirve y el botón es chico. |
| FUX-13: «Genéricos» filtro y pestaña; el nombre tres veces en la ficha | Son dos cosas distintas (ver cuáles hay / configurarlos). |
| FUX-21: el título y la primera pestaña dicen lo mismo | Se ve en cuatro pantallas y el ojo lo saltea. |
| FUX-14: la facturación automática se prende desde dos lugares | Son momentos distintos. |
| FUX-17: el importe tres veces en «¿Facturar este cobro?» | Es una ventana de plata: está bien. |
| FUX-20: «Retomar» en cada renglón y en el pie | No molesta (queda solo U-111: el del pie no dice cuál). |
| FUX-24: el cupo del asistente en dos pantallas | No molesta. |
| FUX-01 con el Dueño operando | No le pidió el PIN aparte (con un Cajero sí: U-120). |
| PIN armado a mano en siete ventanas (FCON-06) | Se ve igual que los demás, y la verificación comprobó que frena al lector. |
| PIN dos veces al guardar una sección de Configuración | La verificación lo descartó en uso normal (pasa solo con el sistema lento). |
| Dos `Esc` seguidos sacan de la pantalla y llevan a la caja | Es coherente: dejarlo. |

### Contradicciones entre las fuentes

- **Resueltas a favor de quien usó la aplicación:** la auditoría de código dice que los avisos de la caja «muestran de a uno» (hay tres zonas: U-002); que en el cobro «el total se ve una vez» (en el mixto, con recargo y en la deuda, no: U-020, U-022, U-023); y que en Copias «cada aviso dice el estado y qué hacer» (son seis carteles: U-012).
- **Devolución, importe tres veces (U-027):** un evaluador propone sacar «Se devuelve»; la auditoría de código dice no tocar porque con pago mixto los dos primeros son distintos. Queda: sacarlo solo cuando coinciden.
- **Captura con el nombre cambiado:** `21-despues-de-fiar.png` no muestra el resumen de la venta fiada sino el cobro con «Elegí un cliente para fiar» ([k21]). El resumen «Venta 8 cobrada» de un fiado está en la captura de la verificación ([v09]).
- **Sin resolver — ¿se ve el modo de ARCA con el certificado por vencer?** El recorrido de flujos dice que no (FLU-06, `components/configuracion/CuitFicha.svelte:267`); el evaluador de plata dice que «Modo prueba» le salió en el texto, pero no lo comprobó en la captura. En la captura que abrí con el certificado por vencer ([p52]) no se lee el modo. Hay que mirarlo de nuevo.
- **«Caja cerrada»:** un evaluador contó tres veces y la auditoría de código cuatro. Son cuatro ([c01]).

---

## 7. Decisiones que son del Dueño

| # | Qué hay que decidir | Qué pasa hoy | Opciones |
|---|---|---|---|
| 1 | **El descuento en % al ticket (U-107).** | 10 % sobre $26.800 queda en −$2.680 aunque el ticket llegue a $138.320, y el renglón no dice el %. | (a) Que siga al total. (b) Dejarlo fijo y que la ventana lo diga. La (a) toca el cálculo: va con prueba. |
| 2 | **Avisos de ARCA y del sistema a la cajera (U-001).** | El certificado por vencer lo ve la cajera en plena venta. | Propuesta: solo al Dueño y con el ticket vacío. ¿Hay algún aviso que la cajera sí tenga que ver siempre? |
| 3 | **«Cliente: CUIT…» y la factura sale a Consumidor Final (U-123).** | Bajo el tope, el receptor cargado no se usa (ADR 0041, punto 14); la pantalla lo muestra igual. | (a) Que la factura salga a ese CUIT. (b) Que la ventana no ofrezca cargarlo bajo el tope, o avise que no se usa. Es una decisión de regla. |
| 4 | **«Seña» en los tickets en espera (U-038).** | Significa «marca para reconocer al cliente»; en otro menú, «plata que deja». | Es tu costumbre y está aprobada así. ¿La dejamos, o pasa a «Nota» y «seña» queda para la plata? |
| 5 | **«Dar de baja» (U-039).** | Es tirar mercadería y también dejar de vender. | Propuesta: «Dejar de vender» para el producto y «Anotar una merma» para la mercadería. **Nota (2026-12-28):** el Dueño deshizo el cambio de nombre en Mermas; sigue «Dar de baja mercadería» y el botón «Dar de baja». |
| 6 | **Hoy: la puesta en marcha (U-009) y «Te deben» (U-146).** | 10 avisos con triángulo; lo que te deben no está. | Las dos cambian el diseño aprobado. |
| 7 | **Teclas nuevas para el ticket (U-067).** | Sumar uno y borrar un renglón son solo con mouse. | `+` para sumar y `Mayús+Supr` para borrar el renglón, u otras. |
| 8 | **Alta rápida como Dueño (U-073).** | Nombre → costo → margen → precio. | Nombre → precio → costo y margen. Cambia la lámina del alta del Dueño. |
| 9 | **«Marca» y «Últimos 4» en tarjeta a mano (U-122).** | Se ven siempre. | Si no los usás, mostrarlos solo con «Controlar lotes» prendido. |
| 10 | **«Imprimir el comprobante» al cobrar una deuda (U-116).** | Viene tildado; al cobrar un ticket, sin tildar. | Los dos iguales: ¿tildados o sin tildar? |
| 11 | **«Ya la pagué» en una compra (U-136).** | Viene elegido. | Sin elegir, o recordar lo último usado con ese proveedor. |
| 12 | **Combo que pierde plata (U-132).** | Se activa sin ninguna parada. | Una pregunta cuando la ganancia es negativa. |
| 13 | **Kilos: «1,500 kg» o «1,5 kg» (U-045).** | Las dos, según la pantalla. | Elegir una. |

**Ya decidido, no se pregunta (2026-12-26):** elegir a qué cobro corresponde una transferencia pasa a ser **solo del Dueño** (hoy lo puede un Cajero sin PIN). Va como cambio a hacer.

---

## 8. Lo que no se pudo recorrer

**En las cuatro áreas**
- Impresión real, cajón real, ARCA real, Mercado Pago real, Drive, Gemini, cámara y WhatsApp: todo fue con adaptadores falsos.
- La ventana Tauri de la PC del local: se probó en Chromium.
- Los sonidos y los tiempos de espera reales.
- El rol Cajero: solo lo mínimo (el encargo era el Dueño).
- Las suites no se corrieron.

**Caja**
- Aviso de impresora, cobros recibidos, tope del Monotributo e indicador de facturas en la caja: con todo falso y sin CUIT preparado no aparecen; no se forzaron.
- Deuda vencida real: se simuló parchando la respuesta.
- Buscar por referencia (`B`) y stock (`Alt+S`).

**Cobro, factura y cierre**
- QR «rechazado»: el falso solo aprueba, vence o no responde.
- Cobros recibidos dentro del Cierre Z y lotes de tarjeta a mano: no había ninguno cargado.
- Cobrar una deuda con saldo a favor ya existente y con tarjeta.
- Si pagar de más una deuda pide un segundo `Enter` (sospecha sin comprobar, `components/ModalCobroCC.svelte:976`).
- Si `Enter` reintenta en «El QR venció».
- Que «sin conexión» queda después de volver se leyó en el texto de la pantalla; la captura es del instante anterior.

**Mercadería**
- Pesables, balanza y PLU; packs y «Agregar código o pack»; «Precio libre».
- «Buscar fotos», quitar fondo, «Mis modelos» de etiquetas y carteles.
- Venta cruzada e «Ideas: se llevan juntos» (no había ventas en los datos).
- Sugerir categorías con IA y «Marcar varios».
- Agenda de pagos con datos; pedido recibido contra una compra; corregir y anular una compra.
- **Un renglón de boleta leído «seguro»:** la IA falsa devuelve todos «para revisar». No se sabe si los seguros entran solos (afecta a U-137).
- Comparación de listas con dos proveedores.

**Plata, facturas y sistema**
- Días anteriores: ayer, semana y mes pasado con datos; comparaciones; clientes vencidos.
- La nota de crédito de punta a punta.
- Cargar un certificado de ARCA y «Probar la conexión».
- Conectar Google Drive, cargar la contraseña y hacer una copia real.
- Cargar el tope hasta ver la proyección.
- Guardar en Local, Caja y teclas y Fiado; cambiar el PIN; crear el usuario hasta el final.
- Corregir la deuda inicial y anular un cobro de cuenta.
- Factura trabada (sin respuesta de ARCA) y destrabar: solo se vio la rechazada. El motivo del rechazo no vino en la corrida.
- Teclado solo: no se recorrió cada pantalla con `Tab`.
- Mermas, Movimientos de caja y Precios sin cambiar: solo se miraron.

**Datos a tener en cuenta al leer:** la instalación era recién hecha (varios avisos de Hoy son de puesta en marcha); había un solo día de ventas; el tope de Consumidor Final se bajó a $20.000 en la copia de prueba para generar una factura rechazada; el negocio de prueba se llama «Almacén con certificado por vencer», y eso hace que algunos avisos se lean raros.

---

## Anexos

### A. Para cuando llegue Android

Sin gravedad ni prioridad. Los casos de «respuesta perdida» (un pedido que el sistema procesa pero cuya respuesta no llega) en la PC son raros, porque el backend está en la misma máquina; con un celular en la red van a ser más fáciles de provocar. Tocan a U-060 (la caja trabada) y a los duplicados que la verificación anotó en el informe de frontend.

### B. Diferencias con el lienzo que aparecieron de paso

No se buscaron. Dos quedaron anotadas por la auditoría de código: el pie de Facturas dice «Corregir, descartar y destrabar piden un motivo» y la lámina dice «piden el PIN del Dueño y un motivo» (`frontend/src/views/FacturacionPendiente.svelte:487-491`); y la tarjeta «Efectivo en el cajón» de Hoy tiene un botón «Ver» que la lámina no tiene (U-080).

### C. Errores que se ven en pantalla y van en el informe de frontend

No son de uso, pero aparecieron en las mismas pruebas: la Nota de Crédito parcial repetida si se pierde la respuesta y se reabre la ventana (dos NC con CAE); el alta de producto y la baja de merma duplicadas con la respuesta perdida; y la ventana Tauri que no abre las fichas de Carrefour y Jumbo con un mensaje que culpa al navegador.

### D. Suites

**Corrida final del 2026-12-26**, con la máquina libre, sobre la rama `frontend/desde-cero` con sus 146 archivos sin commitear. Todo con adaptadores falsos.

| Suite | Resultado | Detalle |
| :-- | :-- | :-- |
| `make lint` | **Pasa** | `go vet`, `staticcheck`, `eslint` y `svelte-check` sin observaciones |
| `make test` (Go) | **Falla** | 82 paquetes pasan, 10 fallan; 28 pruebas en rojo |
| Vitest (`make test-frontend`) | **Falla** | 3 pruebas en rojo de 6.833 (2 archivos de 362) |
| `make test-race` | **No concluyó** | 17 paquetes pasan; 4 paquetes grandes (`fiscal/servicio`, `pagos/servicio`, `pos/servicio`, `pos/adaptadores/http`) llegaron al tope de 45 min corriendo a la vez. En lo que corrió no apareció ninguna carrera de datos |
| `make test-e2e` | **Falla** | 783 pasan, 66 fallan en 51 specs, 185 no corrieron (quedan salteadas al fallar una anterior del mismo archivo), 3 salteadas |

**Las 28 pruebas de Go en rojo, por causa** (leído el mensaje de cada una):

| Causa | Pruebas | Paquetes |
| :-- | :-- | :-- |
| PIN del Dueño una sola vez (ADR 0133): la prueba pone el PIN bueno al prepararse y después espera que lo pidan de nuevo | 10 | `cmd/server` (asistente ×3, copia, frase, restaurar, tabla RN-21), `shared/usuarios` ×2, `ofertas/servicio` |
| Tarjeta a mano sin lote y llave `controlar_lotes` (ADR 0132) | 9 | `cmd/server` ×6, `shared/flags` ×2, `contabilidad/dominio` |
| Fotos de internet (ADR 0135): Carrefour y Jumbo prendidos por defecto y como salidas nuevas | 3 | `cmd/server`, `shared/flags`, `catalogo/adaptadores/http` |
| Texto nuevo de la tecla `J` del cobro | 3 | `shared/atajos` |
| Columna `vence_el` en `producto` (33 en vez de 32) | 1 | `migrations` |
| Formato del renglón de oferta en el ticket | 1 | `hardware/dominio` |
| **Sin atribuir: a revisar** | 1 | `shared/configuracion` (`aviso_retiro_test.go:150`: la huella que devuelve el guardado de un Cajero o un Dueño sin verificar no coincide con la de su lectura siguiente; puede ser un error real chico o la prueba) |

Las 27 primeras son pruebas sin actualizar tras cambios ya decididos, no errores del código. Ojo con una: `TestServidor_FuentesCodigos_SoloLoopback` es la guarda que avisa de salidas a internet nuevas; hay que sumarle Carrefour y Jumbo a conciencia, no solo ponerla en verde.

**Vitest:** `FuentesCodigos.test.ts` (2, por ADR 0135) y `FormProducto.test.ts:132` (1, cabecera del Cajero).

**e2e:** de las 66 fallas, unas 47 esperan una ventana o un campo de «PIN del Dueño» que ya no aparece porque el Dueño quedó verificado (ADR 0133). El resto son textos, botones o pantallas que cambiaron (cobro en una pantalla, Configuración, tarjeta sin lote). No se investigó cada una; ninguna de las revisadas mostró un error de la aplicación, pero con 185 pruebas sin correr la e2e hoy **no protege** esos flujos.

**Qué significa:** no hay una suite en verde contra la cual medir un cambio. Antes de arreglar los hallazgos conviene una tarea aparte para poner al día las pruebas (ADR 0132, 0133 y 0135 primero), commitear lo pendiente y volver a correr `make test-race` de a un paquete.




[c01]: ux/capturas/caja-venta/01-sin-turno-1920.png
[c12b]: ux/capturas/caja-venta/12b-alta-rapida-tras-enter.png
[c43]: ux/capturas/caja-venta/43-ticket-dos-descuentos.png
[c61]: ux/capturas/caja-venta/61-cliente-vencido-1366.png
[c65]: ux/capturas/caja-venta/65-retiro-150ms.png
[c68]: ux/capturas/caja-venta/68-abrir-cajon.png
[c71]: ux/capturas/caja-venta/71-caja-como-cajera-1366.png
[c76]: ux/capturas/caja-venta/76-treinta-repetido-arriba-1366.png
[c79]: ux/capturas/caja-venta/79-avisos-todos-1366.png
[c82]: ux/capturas/caja-venta/82-pedir-factura-C.png
[c88]: ux/capturas/caja-venta/88-oferta-falta-una-1366.png
[k06]: ux/capturas/cobro-cierre/06-qr-esperando.png
[k14]: ux/capturas/cobro-cierre/14-tarjeta-a-mano-falta-marca.png
[k15]: ux/capturas/cobro-cierre/15-despues-de-cobrar-digital.png
[k21]: ux/capturas/cobro-cierre/21-despues-de-fiar.png
[k22]: ux/capturas/cobro-cierre/22-mixto-enter-efectivo-parcial.png
[k23]: ux/capturas/cobro-cierre/23-mixto-dos-falta.png
[k24]: ux/capturas/cobro-cierre/24-mixto-tres-medios-boton.png
[k26]: ux/capturas/cobro-cierre/26-despues-de-cobrar-mixto.png
[k31]: ux/capturas/cobro-cierre/31-despues-efectivo-con-factura.png
[k36]: ux/capturas/cobro-cierre/36-devolucion-parcial.png
[k39]: ux/capturas/cobro-cierre/39-envase-devuelto-aviso.png
[k41]: ux/capturas/cobro-cierre/41-deuda-cobrar.png
[k49]: ux/capturas/cobro-cierre/49-cierre-z-resumen.png
[k50]: ux/capturas/cobro-cierre/50-cierre-z-ver-tickets.png
[m01e]: ux/capturas/gestion-mercaderia/01e-alta-enter-en-precio.png
[m02c]: ux/capturas/gestion-mercaderia/02c-tras-enter.png
[m02h]: ux/capturas/gestion-mercaderia/02h-costo-cargado.png
[m02k]: ux/capturas/gestion-mercaderia/02k-costo-en-ficha-fresca.png
[m02m]: ux/capturas/gestion-mercaderia/02m-costo-pegado-cambia-precio.png
[m05a]: ux/capturas/gestion-mercaderia/05a-categorias.png
[m06f]: ux/capturas/gestion-mercaderia/06f-ficha-stock-bajo.png
[m08d]: ux/capturas/gestion-mercaderia/08d-oferta-activar-sin-titulo.png
[m08j]: ux/capturas/gestion-mercaderia/08j-oferta-buscar-varios.png
[m11q]: ux/capturas/gestion-mercaderia/11q-compra-boleta-mas.png
[m12d]: ux/capturas/gestion-mercaderia/12d-lista-un-resuelto.png
[m14d]: ux/capturas/gestion-mercaderia/14d-importar-revisar.png
[m90]: ux/capturas/gestion-mercaderia/90-1366-ficha.png
[p01]: ux/capturas/gestion-plata/01-hoy-1920.png
[p01c]: ux/capturas/gestion-plata/01-cobros-recibidos-1920.png
[p10]: ux/capturas/gestion-plata/10-hoy-ver-turno.png
[p20]: ux/capturas/gestion-plata/20-cuentas-desde-cobros.png
[p30]: ux/capturas/gestion-plata/30-cuenta-mp.png
[p33]: ux/capturas/gestion-plata/33-backup-copia-ahora.png
[p42]: ux/capturas/gestion-plata/42-auditoria.png
[p50]: ux/capturas/gestion-plata/50-1366-hoy.png
[p52]: ux/capturas/gestion-plata/52-topes-ventana.png
[v09]: frontend/capturas/verificacion/p09-flu01-2-aviso.png

---

## Seguimiento de la corrección (auditoría del 2026-12-26)

El registro completo está en `AVANCE.md`. «Sin commit» quiere decir que el cambio está en el árbol y espera que el Dueño pida el commit.

| ID | Estado | Fecha | Commit | Qué se hizo |
| :-- | :-- | :-- | :-- | :-- |
| U-124 | Corregido | 2026-12-26 | sin commit | El margen «al abrir la ficha» ya no se recalcula con el costo a medio tipear. Prueba: `frontend/e2e/productos-precio-propuesto.spec.ts` (fallaba con «1471,4»). |
| U-125 | Corregido | 2026-12-26 | sin commit | Propuesta 0150, opción A (maestro v3.38): en un producto guardado el costo propone el precio («Usar $…») y no lo cambia. Pruebas: la misma spec, `frontend/e2e/costo-impuestos.spec.ts` y `frontend/src/lib/precioProducto.test.ts`. Revisores de dinero y de caja. |
| U-126 | Corregido | 2026-12-26 | sin commit | El recuadro «Margen» muestra lo que se gana con el precio de arriba, también después de «Usar» y al cambiar de categoría con una propuesta a la vista. |
| U-123 | Corregido | 2026-12-27 | sin commit | Igual que B-001: el cliente identificado en una venta chica va en la factura (ADR 0137). Sin cambios de pantalla ni de lámina. |
| U-060 | Corregido | 2026-12-27 | sin commit | Igual que F-006: a los 20 s de «Registrando el cobro…» se puede salir a revisar en Ventas. El estado de los 20 s no está en la lámina K-Registrando: va en la lista para mostrarle al Dueño. |
| U-076 | Corregido | 2026-12-27 | sin commit | Igual que F-011: una lectura del lector no se manda como PIN en Hoy, Emparejar ni Primer uso. |
| U-005 | Corregido en parte | 2026-12-27 | sin commit | El aviso «Sin conexión con el sistema.» ya no queda pegado (F-021). Que se diga dos veces y no diga qué hacer queda para la tanda de textos (8). |
| U-053 | Corregido | 2026-12-27 | sin commit | Retiro, ingreso y pago a proveedor confirman lo anotado con un aviso verde («Retiro de $5.000 anotado.»). Pruebas: `lib/movimientoPendiente.test.ts`, `e2e/caja-cierre.spec.ts`. |
| U-063 | Corregido | 2026-12-27 | sin commit | Decisión D10 (a): en la espera de una transferencia el primer `Esc` avisa y el segundo, dentro de 5 s, cancela; dejar `Esc` apretado no cuenta como dos. QR y Point siguen cancelando con un `Esc` (ADR 0030 y 0034). Pruebas: `stores/cobroCaja.test.ts`, `stores/operacionesCajaTransferencia.test.ts`, `teclado/caja.test.ts`, `e2e/transferencia-automatica.spec.ts`. |
| U-020, U-065 | Descartado | 2026-12-26 | — | Decisión D11 (a): es lo aprobado en las propuestas 0141 y 0142. |
| U-064 | Descartado | 2026-12-26 | — | A propósito (ver `AVANCE.md`, sección 5). |
| U-050, U-051 | Corregido | 2026-12-27 | sin commit | Igual que F-020 y F-004: después de cobrar se ve con qué se pagó cada parte, y un fiado dice «fiada» y a quién. La lista de medios no está en la lámina de la caja vacía: va en la lista para mostrarle al Dueño. |
| U-003 | Corregido | 2026-12-27 | sin commit | «Cajón abierto.», «Ticket cancelado.» y «Envase devuelto» salen en verde, con ✕ en vez de «Cerrar», y se van solos con lo próximo que entra al ticket. Pruebas: `lib/avisoHecho.test.ts`, `stores/operacionesCajaAvisos.test.ts`, `e2e/ajustes-devoluciones.spec.ts`. |
| U-041, U-036 | Corregido | 2026-12-27 | sin commit | El descuento o recargo del cajero dice a qué se le hizo («Descuento en Leche…», «Descuento al ticket»), sin el «1» ni «AJUSTE». Solo en pantalla. Prueba: `lib/lineaTicket.test.ts`. La insignia de rubro sin título (la otra mitad de U-036) queda para la tanda D. |
| U-001, U-039, U-073 | Frenado | 2026-12-27 | — | Tocan láminas aprobadas: propuesta 0159 (puntos 1, 3 y 6), espera al Dueño. |
| U-052 | Corregido | 2026-12-27 | sin commit | El resumen de un cobro en efectivo o fiado con la factura pedida muestra el renglón «Factura C» con cómo va. Pruebas: `lib/seguirFactura.test.ts`, `components/caja/FacturaDespues.test.ts`. |
| U-081 | Corregido | 2026-12-27 | sin commit | Con N-14. El rubro de la factura está siempre a la vista en la cuenta de cobro y el cartel de Cobros recibidos abre esa cuenta. Pruebas: `lib/cobrosFacturacion.test.ts`, `components/configuracion/CuentaFicha.test.ts`. |
| U-082 | Corregido | 2026-12-27 | sin commit | «Hacer una copia ahora» sin contraseña abre la ventana para cargarla. Prueba: `lib/backupDrive.test.ts` y `e2e/configuracion-frase-backup.spec.ts`. |
| U-037 | Corregido en parte | 2026-12-27 | sin commit | Facturas dice cuáles son las «Ventas sin factura». El chip «1 sin facturar» de la caja toca la lámina: propuesta 0159, punto 2. |
| U-080 | Corregido | 2026-12-27 | sin commit | «Ver el turno» abre «Cómo va el turno» y el botón del efectivo dice «Ver cuánto hay» (la lámina no lo dibuja). Pruebas: `views/Hoy.test.ts`, `e2e/hoy-turno.spec.ts`. |
| U-010 | Corregido | 2026-12-26 | sin commit | Era B-004: un solo aviso, «Hay N facturas trabadas.». En pantalla no quedaba nada más. |
| U-007 | Corregido | 2026-12-27 | sin commit | «✓ Guardado» chico al lado de Guardar en producto, oferta y grupo; la ficha no se corre. Prueba: `components/productos/Guardado.test.ts`. |
| U-095, U-072 | Corregido en parte | 2026-12-27 | sin commit | Oferta: todos los errores juntos bajo cada campo, obligatorios marcados y foco en Título. Sin «título propuesto» ni «Hasta con fecha» (comportamiento nuevo). El foco del proveedor (U-072) queda para la tanda D. |
| U-096 | Corregido | 2026-12-27 | sin commit | «¿Conviene?» dice lo que falta para calcular. Prueba: `components/ofertas/Simulador.test.ts`. |
| U-088 | Corregido | 2026-12-27 | sin commit | Cada nivel del control de stock dice dónde están los otros dos. Prueba: `components/productos/PistasStock.test.ts`. |
| U-094 | Frenado en parte | 2026-12-27 | — | El texto es de la lámina: propuesta 0159, punto 5. El error bajo el campo y el foco se programan en la tanda siguiente. |
| U-137 | Pasa a la tanda E | 2026-12-27 | — | Queda solo «al elegirle producto a una línea no reconocida no se arma con lo leído», que no es chico. |
| U-059 | Corregido | 2026-12-27 | sin commit | Con F-009. Configuración pregunta antes de perder lo cargado, con la ventana «Hay cambios sin guardar». Pruebas: `components/configuracion/guardado.test.ts`, `e2e/configuracion.spec.ts`. |
| U-042 | Corregido | 2026-12-27 | sin commit | Los avisos dicen qué hacer y usan el nombre del menú. Prueba: `lib/saludVista.test.ts`. |
| U-013 | Corregido | 2026-12-27 | sin commit | Un solo renglón para varias comisiones sin cargar. Prueba: `components/rentabilidad/CuerpoRentabilidad.test.ts`. |
| U-086 | Corregido | 2026-12-27 | sin commit | Botón «Ventas» en Facturas. Prueba: `views/FacturacionPendiente.test.ts`. |
| U-142 | Corregido | 2026-12-27 | sin commit | Categoría como lista A a K, sin la raya. Prueba: `components/configuracion/TopesCategoria.test.ts`. |
| U-043 | Corregido | 2026-12-27 | sin commit | Detalle de Auditoría en castellano para emparejado, clave de la IA y cobros recibidos. Prueba: `lib/auditoriaVista.claves.test.ts`. |
| U-079 | Corregido | 2026-12-27 | sin commit | Se fue «elegila en la lista». Prueba: `components/configuracion/CuentaEditar.test.ts`. |
| U-150 | Corregido en parte | 2026-12-27 | sin commit | «DNI 0» → «Consumidor final, sin documento». «Conectado» ya estaba (F-008). «Todas las facturas salieron.» espera la propuesta 0151. |
| U-002, U-102 | Corregido | 2026-12-27 | sin commit | Una sola zona de avisos en la caja, de a uno; la oferta gana sobre los avisos del sistema. Pruebas: `lib/avisosCaja.test.ts`, `components/caja/CajaAvisos.test.ts`. |
| U-068 | Corregido | 2026-12-27 | sin commit | `Enter` con el aviso de código inexistente abre el alta. Prueba: `teclado/caja.test.ts`. |
| U-074 | Corregido en parte | 2026-12-27 | sin commit | Línea nueva en el pie de la ayuda. La fila «N *» es de la lámina: propuesta 0160, punto 12. |
| U-054 | Corregido | 2026-12-27 | sin commit | El menú dice «Dueño · sin verificar». Prueba: `components/marco/MenuPrincipal.test.ts`. |
| U-107 | Corregido (solo el texto) | 2026-12-27 | sin commit | «Se calcula sobre lo cargado hasta ahora.» Sin tocar el cálculo. Prueba: `components/ModalAjuste.test.ts`. |
| U-090 | Corregido | 2026-12-27 | sin commit | «Pedir factura» apagado con su motivo cuando no hay un CUIT listo. Pruebas: `lib/cuitListo.test.ts`, `components/caja/CajaCobrar.test.ts`. |
| U-005 | Corregido | 2026-12-27 | sin commit | El aviso sin conexión no se repite y dice qué hacer, en la caja y en el cobro. Pruebas: `lib/avisosCaja.test.ts`, `components/cobro/vistaCobro.test.ts`. |
| U-113 | Corregido | 2026-12-27 | sin commit | Tarjeta a mano propone la última terminal a mano usada. Prueba: `lib/terminalTarjeta.test.ts`, `e2e/cobro-point.spec.ts`. |
| U-114 | Corregido | 2026-12-27 | sin commit | El botón principal no nombra un medio distinto del que se carga. Prueba: `components/cobro/vistaCobro.test.ts`. |
| U-097 | Corregido | 2026-12-27 | sin commit | Errores de la marca y del DNI debajo de su campo. Prueba: `components/cobro/erroresCampo.test.ts`. |
| U-025 | Corregido | 2026-12-27 | sin commit | Fiado sin cliente: una sola pregunta y `Enter` abre el buscador. Prueba: `e2e/caja-cobro.spec.ts`. |
| U-091, U-071 | Ya corregidos | 2026-12-27 | sin commit | Los arreglaron F-005 y F-003 (Tanda 4). |
| U-066 | Corregido | 2026-12-27 | sin commit | Flechas y `Enter` eligen en los buscadores de productos, oferta y boleta. Pruebas: `lib/listaTeclas.test.ts`, `e2e/mercaderia-teclado.spec.ts`. |
| U-094 | Corregido en parte | 2026-12-27 | sin commit | El error va debajo del campo, con el foco ahí. El texto es de la lámina: propuesta 0159, punto 5. |
| U-070 | Corregido | 2026-12-27 | sin commit | `Enter` confirma en «Anotar un pago» y en «Impuestos del costo». Prueba: `e2e/mercaderia-teclado.spec.ts`. |
| U-092 | Corregido en parte | 2026-12-27 | sin commit | Los botones apagados de la boleta dicen por qué. Faltan «Guardar 0 cotizaciones» y «Guardar como PDF» (tanda D). |
| U-138 | Corregido | 2026-12-27 | sin commit | Al elegir el producto en la lista de corredor queda tildado. Prueba: `lib/lista.test.ts`. |
| U-057 | Corregido | 2026-12-27 | sin commit | No se lista un sugerido igual al precio actual, salvo con «Margen bajo». Prueba: `lib/costoVista.test.ts`. |
| U-047 | Corregido | 2026-12-27 | sin commit | El importador muestra el código interno. Prueba: `components/productos/importador/Importador.test.ts`. |
| U-131, U-056 | Corregido | 2026-12-27 | sin commit | «Redondear de a» y botón «Imprimir las etiquetas» al terminar el aumento. Prueba: `components/productos/AumentoMasivo.test.ts`. |
| U-129 | Corregido | 2026-12-27 | sin commit | El pie de la lista de productos va en un renglón. |
| U-014 | Frenado | 2026-12-27 | — | El backend no dice si un precio vino de la importación. Anotado en BACKEND-PENDIENTE. |
| U-132 | Corregido | 2026-12-27 | sin commit | Pregunta antes de activar una oferta que pierde plata. Prueba: `lib/ofertasVista.test.ts`. |
| U-009, U-104, U-011, U-012, U-015, U-021, U-022, U-024, U-028, U-033, U-106 | Frenado | 2026-12-27 | — | Tocan láminas: propuesta 0160. |
| U-083 | Pasa a la tanda D | 2026-12-27 | — | Bajó de gravedad; hay un arreglo de unas 10 líneas. |
| U-129 | Corregido | 2026-12-27 | sin commit | El pie de la lista de productos va en un renglón. Prueba: `e2e/mercaderia-teclado.spec.ts`. |
| U-133 | Anotado como idea | 2026-12-27 | sin commit | En `docs/ideas.md`, sección «Auditoría de uso del 2026-12-26». No se programa: el alcance está congelado. |
| U-034 | Corregido en parte | 2026-12-27 | sin commit | «Stock» y «Oferta vigente» solo si hay algo. «Grupo de precio · No tiene» está dibujado: propuesta 0161. Prueba: `lib/consultorFichaApi.test.ts`. |
| U-075 | Corregido | 2026-12-27 | sin commit | El campo de `M` dice «Buscá por nombre». Prueba: `PanelBusqueda.test.ts`. |
| U-084 | Frenado | 2026-12-27 | — | Una e2e de RF-01 y RF-31 pide a propósito que sin resultados no se ofrezca el alta. Pregunta al Dueño. |
| U-004, U-006 | Corregido | 2026-12-27 | sin commit | La ✕ cierra los avisos (los que registran algo siguen con «Entendido»); una sola franja de impresora. Pruebas: `CajaAvisos.test.ts`, `AvisoImpresora.test.ts`. |
| U-089 | Corregido en parte | 2026-12-27 | sin commit | «Abrir turno» en «Caja y turno». «Ventas» ya está en «Más». Prueba: `lib/menuTurno.test.ts`. |
| U-110, U-111 | Corregido | 2026-12-27 | sin commit | «· N renglones» y «Retomar el 2, de las…». Pruebas: `lib/textoRenglones.test.ts`, `ModalEspera.test.ts`. |
| U-077 | Corregido en parte | 2026-12-27 | sin commit | Orden sin acentos en «Cliente de la venta» (`ordenarPorNombre`). Falta la pantalla Clientes. |
| U-083 | Corregido | 2026-12-27 | sin commit | El Cierre Z vuelve solo al cerrar la lista de espera. Prueba: `lib/volverAlCierre.test.ts` y e2e `caja-cierre.spec.ts`. |
| U-108 | Corregido | 2026-12-27 | sin commit | «Se aplica a todo el ticket.» Prueba: `ModalAjuste.test.ts`. |
| U-069, U-023 | No era cierto | 2026-12-27 | — | Ya estaban así en el código. |
| U-112, U-044, U-093, U-029, U-117, U-109, U-027, U-017, U-058, U-026, U-141 | Propuesta 0161 | 2026-12-27 | — | Están dibujados en una lámina. |
| U-115 | Corregido | 2026-12-27 | sin commit | Con el documento cargado, solo «Cliente: DNI …». Prueba: `cobro/identificar.test.ts`. |
| U-118 | Corregido | 2026-12-27 | sin commit | Columna de cantidad angosta en el cierre. Prueba: `cierre/ResumenCierre.test.ts` (no se vio fallar por separado). |
| U-008 | Corregido | 2026-12-27 | sin commit | Una franja al devolver. Prueba: `consultar/HechoDevolucion.test.ts`. |
| U-121, U-119 | Corregido (U-119 en parte) | 2026-12-27 | sin commit | «Queda por devolver»; «Agregar» solo al recibir de menos. Pruebas: `PanelVenta.test.ts`, `PanelEfectivo.test.ts`. |
| U-100 | Corregido | 2026-12-27 | sin commit | «No se cobró nada» solo si el ticket releído lo confirma. Prueba: `stores/cobroFallo.test.ts`. |
| U-116, U-067 | Pregunta al Dueño | 2026-12-27 | — | Decisión (cuál vale por defecto; teclas nuevas). |
| U-049 | Corregido en parte | 2026-12-27 | sin commit | Boleta, balanza y «El domingo no abrís». La semana de Hoy y «Para hacer hoy» están dibujados: propuesta 0161. |
| U-030, U-130, U-103, U-143 | Corregido en parte | 2026-12-27 | sin commit | Lo que no tocaba láminas («Hacer el cartel», «Control de stock», «Buscar fotos» con ícono, «Opciones y cuotas» como botón). El resto, propuesta 0161. |
| U-048, U-055, U-134, U-087, U-061, U-152 | Corregido | 2026-12-27 | sin commit | Zona Mercadería; cada uno con su prueba (ver Bitácora). |
| U-128 | Corregido | 2026-12-27 | sin commit | «300 g» llena «Contenido neto» si está vacío. Prueba: `lib/consultaEAN.test.ts`. |
| U-092, U-072 | Corregido | 2026-12-27 | sin commit | Lo que quedaba de la tanda anterior. |
| U-016 | Corregido en parte | 2026-12-27 | sin commit | Mapa e importador. «al día» en azul en Clientes está dibujado: propuesta 0161. |
| U-045, U-149, U-151, U-105, U-085 | Corregido | 2026-12-27 | sin commit | Zona Plata; U-105 de Informes sin comprobar en el navegador. Nota 2026-12-28: R-2 volvió a cortar «Negocio» con el nombre entero en el `title` (U-085). |
| U-098 | Corregido | 2026-12-27 | sin commit | `Enter` en «Cuánto» pasa al PIN sin error. Prueba: `lib/ventanaPin.paso.test.ts` y e2e `modales-diseno-b`. |
| U-120 | No era cierto | 2026-12-27 | — | Ya no se pide dos veces (F-010). |
| U-078, U-145 | Frenado | 2026-12-27 | — | U-078: una prueba pide a propósito que el ejemplo no se envíe (gastaría cupo). U-145: no es chico. Preguntas al Dueño. |
| U-035, U-019, U-135, U-127, U-139, U-140, U-062, U-031, U-032, U-018, U-046, U-148, U-147, U-146, U-144 | Propuesta 0161 | 2026-12-27 | — | Están dibujados en una lámina. |
| U-105 | Corregido en parte | 2026-12-27 | sin commit | La fecha del movimiento del cliente entra entera a 1366 (e2e `clientes-anular-cobro`). El cambio de Informes no se pudo comprobar y se deshizo. |
