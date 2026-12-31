# Para el Dueño — pendientes tuyos

Lo que solo vos podés hacer o decidir. Ninguno frena el trabajo de los agentes.

## Puesta en marcha: lo que falta probar de verdad
La única lista, en este orden. No pases al paso siguiente si el anterior no salió bien: anotá qué viste y avisá. Todavía no abras el local con el sistema: eso viene después del paso 4.

**Ya está, no lo repitas:** la corrida en homologación de ARCA salió OK el 2026-12-12: 110 comprobantes con CAE, sin duplicados, y ARCA aceptó la firma (`docs/tareas/T-PC3-10/persona.md`, «Resultado»).

- [ ] **1. La caja contra homologación.** Es lo único que quedó de esa prueba: paso 6 de `docs/tareas/T-PC3-10/persona.md`, con una base de prueba y nunca la del local. En cada factura mirá que lleve el documento y la condición del cliente: si salió a Consumidor Final, no vale como probada.
  - Vender con pago digital a un cliente identificado y devolver esa venta. La factura y la Nota de Crédito tienen que quedar con CAE.
  - Con pago digital, una venta a un cliente con cada condición IVA que pide CUIT (1 Responsable Inscripto, 4 Exento y 6 Monotributo) y una con CUIL. Anotá si ARCA la acepta o qué código da.
  - Destrabar un número con conflicto: si no se da solo, anotalo como «no probado». No lo fuerces.
  - El QR impreso se mira en el paso 3.
- [ ] **2. Base limpia y certificados de producción.** `docs/runbooks/produccion-arca.md`, desde «Antes de empezar» hasta el paso 4 inclusive.
  - Va con una instalación nueva en la PC del local: ni un comprobante de prueba en la base.
  - **¿Querés practicar antes?** Primero traé y acomodá los productos, cargá los clientes y hacé una copia; recién ahí practicá, mejor solo en efectivo. Para empezar en serio, recuperá esa copia. Una sola venta de práctica por transferencia ya no deja pasar esa base a producción. Son los pasos del punto 0 del runbook.
  - Por cada CUIT que cobra: certificado, punto de venta exclusivo del sistema y tope del Monotributo.
- [ ] **3. La PC del local: diagnóstico, ticket, cajón y factura con QR.**
  - `sudo -u pos /opt/pos/current/pos-server diagnostico`: ningún renglón con ❌. Los ⚠ se leen y se anotan.
  - Configuración › Local y equipos: «Imprimir una prueba» (que se lean los acentos y no se corte el ancho) y «Abrir el cajón».
  - Una venta chica en efectivo: sale el ticket y se abre el cajón.
  - Una venta chica por transferencia o QR, por cada CUIT (paso 5 del runbook). **Es una factura real.** Tiene que salir impresa y el QR, escaneado con el celular, llevar a la página de ARCA. Si el QR no sale en el papel, la impresora no avisa: miralo.
- [ ] **4. Copia en Google Drive y prueba de recuperarla.**
  - Pasos 1 a 7 de `docs/tareas/T-PC4-03/persona.md`. Los nombres de la consola de Google están escritos de memoria: pueden variar.
  - Bajá de Drive la última copia y abrila en una carpeta aparte (en lugar del paso 8 de esa guía). No toca los datos del local y se puede hacer con el sistema prendido:
    ```bash
    mkdir -m 700 ~/prueba-copia ~/prueba-copia/secretos
    POS_DIR_DATOS="$HOME/prueba-copia" POS_DIRECCION=127.0.0.1:7199 /opt/pos/current/pos-server restaurar-backup "$HOME/Descargas/<archivo>.posbkp"
    ```
    Pide la contraseña de las copias y tiene que decir «Backup restaurado». Lo de «Reiniciá el servidor» acá no hace falta. Después borrá la carpeta `prueba-copia`: tiene los datos y las claves del local.
  - Imprimí y completá `docs/runbooks/recuperar-en-otra-pc.md`, y guardala fuera del local.

Con los cuatro tildados se puede abrir. Empieza la semana de control del paso 6 del runbook.

**Puede esperar, no frena la instalación:** carteles y modelos de etiqueta en la impresora real, balanza y Gemini.

## T-NUE-131 Cuotas con el Point: antes de prenderlo
No frena la instalación: el Point viene apagado. **No lo prendas** hasta tener los cinco pasos.
- [ ] **1. Pedirle a Mercado Pago que habilite la preconfiguración de cuotas** en el Point, para la cuenta que cobra. Lo hace su equipo comercial. Si dicen que no, avisá: hay un plan de respaldo (opción C de la propuesta 0127).
- [ ] **2. Activar en esa cuenta el plan de cuotas a cargo del local** (sin interés para el cliente) y anotar qué cobra por cada cantidad y desde qué monto.
- [ ] **3. Cargar los recargos** en la tabla de cuotas de Configuración. El costo se descuenta de todo lo cobrado, recargo incluido: para recuperar un 12 % hace falta un recargo de 13,64 % (12 ÷ 88).
- [ ] **4. Cargar la comisión de Tarjeta por cantidad de cuotas**, con el costo de las cuotas sumado. Sin eso, la ganancia de esas ventas aparece más alta de lo que es.
- [ ] **5. Dos cobros reales y chicos** (el monto tiene que llegar al mínimo del plan). Cada uno hace una factura real.
  - En 3 cuotas con crédito: la terminal tiene que ir directo a 3 cuotas, sin interés para el cliente. En la caja no tiene que aparecer el aviso de cuotas distintas.
  - Con débito, eligiendo 1 cuota: la terminal tiene que aceptarlo, sin aviso.
  - Si algo sale distinto, apagá el Point, anotá qué dijo la terminal y avisá.

Consultá también con el contador si podés cobrar distinto con tarjeta que en efectivo.

**Para confirmar:** la propuesta 0127 dice que el aviso de cuotas distintas queda hasta que lo cerrás. Si devolvés ese pago, el aviso se cierra solo, porque el recargo ya no está cobrado (en la auditoría queda). Si lo querés siempre a mano, avisá.

## Hasta PC-3 (pasado desde `historial/AUTONOMO-2026-12.md`)
- **Cierre de PC-3 (delegado):** el Dueño delegado decidió corregir C1, C2, H3 y H2 antes del tag y diferir H1, H11 e I1 con condiciones (ver «Decisión del Dueño delegado» en `docs/tareas/AUDITORIA-PC-3.md`). Falta tu OK. También: sumar al plan una tarea «menores PC-3» (H1 y menores de la auditoría, ver `docs/ideas.md`) y revisar lo de H14 (solo queda el ADR 0041).
- **T-PC2-07 (opcional, cuando tengas credenciales reales a mano):** cobrar un mixto real (QR + efectivo) y confirmar una transferencia a mano para ver que después queda "A revisar · vinculado a la venta N". No bloquea nada: la tarea no tiene marca `[Persona]` y quedó cerrada. Pasos en `docs/tareas/T-PC2-07/06-cierre.md`.
- **T-PC2-08 (opcional):** corrida real de 50 cobros QR con tu token de Mercado Pago; guía y consulta SQL en `docs/tareas/T-PC2-08/persona.md`. PC-2 no se marca terminada sin tu OK.
- **Cierre de PC-2:** lo aprobó el Dueño delegado; falta tu OK. Pendiente tuyo para la validación final: ver `docs/tareas/CIERRE-PC-2.md`.

## T-PC4-03 Backup a Google Drive
- Revisar el ADR 0051 (decisión 13 y la del PIN de ~30 min).
- Hueco: un Cierre Z con Drive desconectada no se sube nunca desde la pantalla.

## PC-5 con pantallas (cierre 2026-12-18)
- **Decisión 9 no cumplida:** en la caja, la línea de una oferta de precio no dice «Precio de oferta» porque el ítem del ticket no trae el tipo de oferta. Corrección de backend sugerida: `oferta_tipo` en el ítem. ¿La sumamos?
- Activar un borrador forzado bajo el piso deja dos `OFERTA_BAJO_PISO` en la auditoría (O4). Sin consecuencia de dinero; ¿lo dejamos?
- «✓ Sin fondo» se pierde al salir de la ficha del producto (la API no lo informa; vuelve con el 409).
- [Persona] Probar en la PC del local (Tauri/WebKitGTK): el portapapeles y WhatsApp Web de «Publicar», y la webcam de la ficha.
- «Ir a Configuración» del asistente abre Opciones (no hay sección de la IA).
- El visor sigue usando la sesión de la caja, sin dispositivo VISOR propio (RNF-04) hasta la fase Android.
- Lista (b) de H13: AD-2 y AD-4 ya confirmadas; siguen sin decidir los costos a Gemini (ADR 0058 #5, decidido en `CLAUDE.md`) y confirmar los ADR 0058 y 0059 con la primera consulta real.
- Caja y cobro (los decidís vos): el PIN del fiado sobre el límite no tiene teclado numérico en pantalla (ADR 0028, viene de PC-4); la cabecera del ticket cuenta las líneas de oferta como artículos («6 artículos» con 4 productos y 2 ofertas; «1 artículos»); la tarjeta cruzada («Sumá Queso…») se pierde al recargar la página.
- Ofertas: se pueden activar sin aviso con un precio igual o mayor al normal (la caja cobra el normal, sin sobreprecio); los mensajes de validación (margen mínimo en pb en vez de %, precio 0) son poco claros.

## PC del local (2026-12-20)
- **Confirmado (propuesta 0064 aplicada en maestro v3.19):** **Elipos 4210** (táctil, Intel Core i5-4210U, **4 GB RAM**, **128 GB SSD**, **Linux Mint Xfce**).
- **Datos por confirmar del equipo:** resolución real de la pantalla (`1366×768` vs `1024×768`), si el táctil es capacitivo o resistivo, y la versión exacta de Linux Mint Xfce. Medir `RNF-02` al instalar.
- **Otros periféricos si querés registrarlos:** balanza etiquetadora, lector de códigos, cajón, UPS (T-PC6-17), segunda pantalla/webcam y terminal(es) MP Point.

## T-NUE-139 PIN olvidado (2026-12-25)
- **Para hacer vos:** anotá el PIN y la frase juntos, fuera de la PC. Si perdés los dos, no hay forma de poner un PIN nuevo.

## T-NUE-128 Tickets en espera con Q y Enter (2026-12-25)
- **Para hacer vos:** avisale a quien atiende la caja que cambió la costumbre. Con productos en el ticket, `Q` y `Enter` ahora lo guarda; para retomar otro va su número (`1` a `9`) o las flechas.
- **Para decidir, un texto del documento maestro:** CP-98 dice que `Enter` antes de que cargue la lista no hace nada. La caja lo cumple con el ticket vacío; si tiene productos, lo guarda en espera igual, porque para eso no hace falta la lista. ¿Aclaramos CP-98 con «con el ticket vacío»?

## T-NUE-136 «Se acabó» (2026-12-25)
- **Para hacer vos:** contale a quien atiende la caja que ahora puede anotar «Se acabó» en la búsqueda y en la consulta de precio, sin PIN, y que eso no cambia el stock ni impide vender.
- **Para mirar, un detalle que la lámina no dibuja:** en Reposición, cuando está el aviso de que al borrador le faltan anotados, «N marcados · $X estimado» baja debajo del título para que entre todo. Sin el aviso queda como en la lámina.

## T-NUE-127 Volver a facturar un pago anulado (2026-12-25)
- **Para mirar:** en Conciliación pueden aparecer facturas viejas como «Factura anulada y sin rehacer». Si alguna la anulaste a propósito, no hagas nada; si le faltaba la factura nueva, se hace desde la venta.
- **Para decidir, un caso raro:** si hay un cobro del mismo monto ya facturado, la ventana dice «Puede que esta plata ya esté facturada. Elegí primero a qué transferencia corresponde.», pero a veces ese pago no figura en Facturas pendientes y no hay dónde elegirlo. El sistema no factura, que es lo seguro. ¿Sumamos un lugar para elegirla o cambiamos el texto?

## T-NUE-123 Anular un cobro de cuenta (2026-12-25)
- **Para decidir, una regla que la propuesta no nombra:** si el cliente tiene plata a favor que ya salió en la factura de otro cobro, y al anular este esa plata pasaría a una compra que ya tiene su factura, el sistema no lo anula. Dice «Primero anulá ese otro cobro.». Sin esa regla, la misma plata quedaría facturada dos veces. El aviso aparece recién al confirmar con el PIN. ¿La confirmás? (ADR 0126, punto 4)
- **Para saber:** anular no devuelve plata por Mercado Pago ni por la terminal. Si la plata entró de verdad y hay que devolverla, se hace aparte.

## T-NUE-135 Ofertas por kilo (2026-12-25)
- **Para hacer vos:** si usás la balanza que imprime etiquetas con el importe, mandale los precios al empezar y al terminar cada oferta por kilo. La caja cobra siempre lo que dice la etiqueta.
- **Para saber:** en los modelos de cartel que subís vos, la marca `{precio}` es siempre el precio del kilo, también en fiambrería. Si querés los 100 g en grande, el modelo tiene que usar `{precio_100g}`.
- **Para decidir, un texto del documento maestro:** el modelo de datos (7.2) no nombra el dato nuevo de la línea del ticket, `por_importe` (si se cargó por importe o con una etiqueta que ya lo trae). ¿Lo agregamos?
- **Falta:** la lista de precios para la balanza y el resto de CP-89 esperan a que se compre la balanza (tarea 2).

## T-NUE-129 Atender a otro mientras llega la transferencia (2026-12-25)
- **Para hacer vos:** contale a quien atiende la caja que, mientras espera una transferencia, puede tocar «Atender a otro mientras llega» o `F3`. El aviso «Retomar y cobrar» sale solo en las cuentas con «Ver cobros» prendido; en las demás, el ticket se retoma con `Q` cuando el cliente muestra la transferencia.

## T-NUE-132 Comisiones de Mercado Pago (2026-12-25)
- **Para hacer vos:** con los primeros pagos reales, compará uno de cada medio (transferencia, QR y tarjeta) con su detalle en Mercado Pago. Lo descontado que muestra Comisiones tiene que ser todo lo que te sacaron, con el IVA.
- **Para hacer vos:** prendé «Ver los cobros» en las cuentas que cobran con QR o con el Point. Sin eso, el sistema no ve cuánto te descuentan en esos pagos y no puede avisarte.
- **Para decidir, un texto:** si no cargaste la comisión, la ficha de la cuenta dice «la que informa Mercado Pago», como en la lámina aprobada, pero el aviso nuevo dice que no la tenés cargada. ¿Ponemos «Sin cargar» en la ficha?

## T-NUE-130 Aviso de mucho efectivo (2026-12-25)
- **Para hacer vos:** viene apagado. Después de dos o tres semanas, mirá el efectivo de los Cierres Z y elegí el monto en Configuración › Caja y teclas, «Aviso de retiro».
- **Para hacer vos:** tocá «Salir» cuando dejás la caja. Mientras siga puesto tu nombre con el PIN, quien quede ahí ve el aviso.
- **Para saber:** sin tu PIN puesto, Auditoría muestra que se cambió el monto del aviso y cuándo, pero no el monto.

## T-NUE-124 Cobrar una deuda con el QR (2026-12-25)
- **Para hacer vos, antes de usarlo:** un cobro real chico de una deuda con el QR de la caja. Tiene que bajar la deuda, salir una sola factura y no aparecer en Cobros recibidos.
- **Para hacer vos:** contale a quien atiende la caja que, si queda el aviso «Entró un pago QR de… sin anotar», lo tenés que resolver con tu PIN. «Lo devolví en Mercado Pago» no devuelve la plata: primero devolvela desde Mercado Pago.
- **En pausa:** cobrar una deuda con el Point, hasta que tengas la terminal (lo decidiste el 2026-12-25). Avisá cuando la tengas. Mientras tanto se anota a mano, como siempre.

## T-NUE-133 Lotes de tarjeta (2026-12-25)
- **Para hacer vos:** si usás más de una terminal a mano, cargá cada una como una cuenta de cobro propia. En la misma cuenta, dos terminales pueden repetir el número de lote y se mezclan.
- **Para hacer vos:** al controlar un lote, anotá el total de ventas de la liquidación antes de los descuentos, no lo que te depositan.
- **Para mirar:** la primera vez pueden aparecer lotes viejos sin controlar. Si alguno ya no se puede comparar, cerralo con una nota.
- **Para saber:** en una pantalla de menos de 1366 de ancho, la lista no muestra la columna «Pagos»; esa cantidad se ve en la ficha del lote.

## T-NUE-140 Correcciones del control final (2026-12-25)
- **Para decidir, un rótulo:** en «Editar cliente» sigue «Ya debía (saldo inicial)»; en el resto ya dice «deuda inicial». ¿Lo cambiamos por «Ya debía (deuda inicial)»?
- **Para saber:** si anulás un cobro con tarjeta a mano de un turno ya cerrado, «Lotes de tarjeta» lo descuenta y, si el lote ya estaba controlado, vuelve a la lista. El Cierre Z no cambia.

## T-NUE-155 Una transferencia no paga una venta y una deuda (2026-12-30)
- **Para probar cuando tengas la caja con Mercado Pago real:** cobrá una venta con una transferencia chica cargada a mano y después cobrá una deuda del mismo importe en la misma cuenta. Tiene que preguntar «¿Es la misma transferencia?». Tocá «Es la misma: volver»: la deuda queda igual.

## T-AND1-04 Encargado y vista simple (2026-12-30)
- **[Persona] Probar la vista simple con quien la va a usar:** prendé la vista simple a esa persona en Configuración › Usuarios (con tu PIN), abrí la app del celular con su sesión y mirá si el inicio se entiende sin explicación. Hecho por delegación no reemplaza esta prueba.
- **[Persona] Mirar las láminas de ofertas (04f §6):** se aprobaron por delegación del Dueño (2026-12-30) y se implementaron según la lámina. Si algo no te cierra, decímelo y se cambia.

## T-AND2-01 Consultar sin conexión desde el celular (2026-12-30)
- **[Persona] Probar en un celular real:** entrá a la app, esperá que arriba diga «Al día», poné modo avión, cerrala y abrila. Tiene que abrir en Productos, encontrar un producto por nombre y con la cámara, y decir de cuándo son los datos. Repetilo con la PC apagada.
- **[Persona] Probar una baja de producto:** dá de baja un producto en la PC, volvé a la app con conexión, tocá la franja de arriba y «Actualizar ahora». Ese producto no tiene que aparecer más.
- **Para decidir:** si fuiste vos el último que entró con PIN, tu celular muestra los costos sin conexión y sin pedir el PIN, hasta que alguien elija otro nombre. Es lo que dice el documento (RF-95). Si preferís que a los 15 minutos dejen de verse, decímelo y se cambia.

## T-AND2-04 Vender sin sistema desde el celular (2026-12-30)
- **[Persona] QR suelto:** imprimí desde Mercado Pago un QR que no sea el de la caja y cobrate un pago chico con él, con la PC apagada. Después pasá la venta a la caja y fijate que quede unida a ese cobro.
- **[Persona] Point sin vincular:** seguí los pasos que muestra la app, cobrá un importe chico con el Point y volvé a vincularlo.
- **[Persona] Celular real:** poné modo avión, vendé en efectivo, por transferencia y fiado, cerrá la app y abrila. Con conexión, pasá las ventas a la caja y mirá el renglón «Ventas sin sistema» del Cierre.
- **Miralo vos primero:** las láminas de cobro y de Cierre (`docs/diseno/android/04h-pantallas.html`, `04i-pantallas.html` y `docs/diseno/desde-cero/propuestas-2026-12-30-sin-sistema/`). Las aprobé yo por delegación.
- **Miralo vos:** si las ventas se pasan después de un Cierre que ya contó ese efectivo, el turno nuevo va a marcar un faltante por ese importe. El renglón del Cierre dice cuánto es. RN-22 no se cambió.
- **Miralo vos:** si la conexión se corta justo al cobrar y no se sabe si esa venta quedó hecha, ese celular no vende sin sistema hasta que la caja conteste. Otro celular sí. Evita cobrar dos veces la misma venta.
- **Para decidir:** si anotaste una transferencia sin sistema y la plata nunca entró, la venta queda en Facturas esperando. Hoy solo se puede facturar o dejar ahí. ¿Querés poder darla por perdida o pasarla a fiado? Hay que sumarlo al documento.
- **Para decidir:** sin sistema la tarjeta va en 1 cuota y no se muestra el alias de la cuenta. Las dos cosas se pueden sumar si las necesitás.

## T-AND1-03 Asistente desde el celular (2026-12-30)
- **[Persona] Celular real:** entrá como Dueño, tocá «Preguntale al asistente» y después «Vendido hoy por medio de pago». Los importes tienen que ser los del informe de hoy en la PC (el fiado no figura).
- **[Persona] Foto de una boleta:** desde el asistente, sacale una foto a una boleta con los datos del teléfono, sin Wi-Fi, elegí el proveedor y mandá «Cargala». Tiene que aparecer en Compras de la PC para revisar.
- **Para decidir:** «Armar una oferta con estos» y revisar la compra desde el celular no están. ¿Los querés? Hay que dibujarlos y sumar una tarea.

## T-AND2-02 Calculadora de pack (2026-12-30)
- **[Persona] Celular real:** entrá como Dueño, abrí Escanear, elegí «Mayorista» y leé un producto con la cámara. Poné las unidades y el precio del pack: tiene que decir cuánto sale cada uno y la diferencia con tu costo. Fijate si con el teclado abierto se llega a ver el resultado.
- **[Persona] Modo avión:** repetí lo mismo sin conexión. Calcula igual; «Guardar este costo» lo deja anotado y sube cuando vuelve la conexión (T-AND2-05).
- **Para decidir:** hoy solo vos podés guardar un costo visto. ¿Querés que el Encargado también pueda?

## T-AND2-05 Anotar sin conexión (2026-12-30)
- **[Persona] Celular real:** con la app abierta, poné modo avión. En un producto tocá «Se acabó» y «Pedir etiqueta»: la franja tiene que decir «2 por subir». Cerrá la app del todo, abrila de nuevo y sacá el modo avión. En la PC tienen que aparecer el faltante y la etiqueta, una sola vez cada uno.
- **Para decidir:** RN-29 también nombra los vencimientos, pero en el celular no hay dónde cargarlos y ninguna tarea del plan lo pide. ¿Querés cargarlos desde el celular?

## T-AND2-03 Compra encargada (2026-12-30)
- **[Persona] Compra de prueba:** en Configuración › Usuarios dale «Hacer las compras» a un Cajero. Armá un pedido y mandáselo. En su celular, con la app abierta y con señal, tiene que aparecer en un minuto. Poné modo avión, contestá los productos, sacale una foto a una boleta y terminá. Al volver la conexión, en la PC tienen que verse las respuestas, el vuelto y la foto, una sola vez.
- **Miralo vos primero:** las láminas `docs/diseno/android/04m-pantallas.html`, `04n-pantallas.html` y `docs/diseno/desde-cero/propuestas-2026-12-30-compra-encargada/`. Las aprobé yo por delegación.
- **Miralo vos:** antes de salir hay que abrir la app con señal; el pedido baja en ese momento. Si sale sin haberla abierto, no lo tiene.

## T-AND3-01 Foto rápida (2026-12-30)
- **[Persona] Celular real:** entrá como Dueño, abrí Escanear, elegí «Foto», leé un producto y sacale una foto, también con la linterna prendida. Fijate que salga nítida y que se vea en Productos de la PC. Probá «Quitar fondo» y «Volver a la original».
- **[Persona] Modo avión:** sacá una foto sin conexión, cerrá la app, volvé a abrirla con conexión y poné tu PIN. Tiene que subir sola.
- **Para decidir:** ¿querés un filtro «Sin foto» en Productos del celular, para saber a cuáles les falta? Hoy está solo en la PC.

## T-AND3-02 Publicar con Compartir (2026-12-30)
- **[Persona] Celular real:** entrá como Dueño, abrí Imprimir › Carteles de oferta, tildá una oferta, tocá «Publicar» y «Compartir», y mandátela a vos mismo por WhatsApp. Tienen que llegar la imagen y el texto. Tomá el tiempo desde que abrís la app: la meta es menos de 2 minutos.
- **[Persona] Estado y canal:** probá el diseño «para Estados» en tu Estado y otro en el canal. Fijate si WhatsApp pone también el texto: en algunos lugares puede mandar solo la imagen.

## T-AND3-03 Tablero en el celular (2026-12-30)
- **[Persona] Celular real:** entrá como Dueño y mirá «Vendido hoy». En la PC pedí un Cierre X: el total y cada medio tienen que coincidir. Si el turno empezó ayer, o hoy hubo más de uno, compará con «Este turno».
- **[Persona] Con un Cajero:** en su Inicio tiene que aparecer lo que está por vencer, y nada de plata.
- **Para saber:** «Hoy» de la PC puede dar otro número, porque resta las devoluciones; el celular suma igual que el Cierre X.

## T-AND3-04 Control de góndola (2026-12-30)
- **[Persona] Celular e impresora reales:** en Imprimir › Control de góndola tocá «Escanear», leé un producto y contestá «No, imprimir»: la etiqueta tiene que salir en el momento. Al volver a la lista, ese producto ya no tiene que estar entre los primeros.
- **[Persona] Sin señal:** en el fondo del local, contestá dos o tres. Al volver la conexión tienen que subir solos, y las etiquetas pedidas aparecen en Imprimir.

## T-AND3-05 Conteo de stock (2026-12-31)
- **[Persona] Celular real:** con el control de stock prendido, en Más › Contar stock escaneá dos o tres productos, cerrá la app, volvé y aplicá con tu PIN. En la PC el stock tiene que quedar como lo contaste.
- **Para saber:** antes de contar, pasá a la caja las ventas hechas sin sistema y cargá la mercadería que llegó. Si no, el conteo toma esa diferencia como faltante o sobrante.
- **Para saber:** si dos personas cuentan el mismo producto a la vez en dos lugares, vale lo último. Para juntar góndola y depósito, el segundo tiene que tocar «Sumar».

## T-AND3-06 Recibir un pedido (2026-12-31)
- **[Persona] Celular real:** con un pedido enviado, en Compras › Pedidos › «Para recibir» tildá lo que llegó, poné uno de menos, sacale una foto al remito y terminá. En la PC, el pedido tiene que decir qué faltó, y «Llegó: cargar la compra» tiene que abrirla con lo que llegó.
- **Para saber:** lo que no tildás cuenta como que no llegó. Si te equivocaste, volvé a entrar y corregilo antes de cargar la compra.
- **Para saber:** la foto del remito queda en la PC, pero no va en la copia de seguridad, igual que las de las boletas.
