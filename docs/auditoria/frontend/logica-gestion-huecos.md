# Auditoría del frontend — lógica de gestión, lo que había quedado sin revisar (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889` más los cambios sin commitear del árbol.
- Alcance: lo que `docs/auditoria/frontend/logica-gestion.md` dejó en «No revisado» y sus cuatro sospechas: etiquetas y carteles, visor del cliente, Compras (boleta, lista de corredor, reposición, agenda, impuestos), Configuración (usuarios, copias, frase, Drive, diagnóstico, asistente e IA), las cifras de Hoy, Informes y rentabilidad, el asistente, rubros, sinónimos y genéricos. No repito los hallazgos FGES-01 a FGES-07.
- Método: solo lectura del código, siguiendo cada cadena hasta la API y, donde hacía falta ver la defensa, hasta el servicio de Go y las migraciones. No se levantó la aplicación, no se corrió ninguna suite ni ninguna prueba puntual. Skills leídos: `frontend-svelte`, `dinero-centavos`.
- Resultado en una línea: ningún error crítico, alto ni medio. Toda la plata de estas pantallas va en enteros y con el mismo redondeo que el backend, y las fechas se resuelven en Buenos Aires. Quedan seis hallazgos bajos, tres de ellos son las sospechas del informe anterior ya comprobadas.

| Gravedad | Cantidad |
| :--- | :--- |
| Crítico | 0 |
| Alto | 0 |
| Medio | 0 |
| Bajo | 6 |

## Hallazgos

### FGES2-01 — Alta de producto: si se pierde la respuesta, el segundo «Guardar» crea otro producto igual (sospecha 1, comprobada)
- Gravedad: Bajo (hace falta que la respuesta del alta no llegue; en la PC el backend está en la misma máquina, en la fase Android va a ser más fácil)
- Pantalla y archivos: Productos › Producto nuevo. `frontend/src/lib/altaProducto.ts:30-38`, `frontend/src/components/productos/FormProducto.svelte:257-261` y `:301-303`; `backend/internal/catalogo/servicio/productos.go:142-156` y `:171-235`; `backend/migrations/0002_catalogo.sql:132-136`.
- Regla que rompe: idempotencia («nunca reintentar a ciegas»); el alta no lleva clave de solicitud.
- Pasos: 1) Producto nuevo con nombre, precio y código de barras, sin referencia. 2) «Guardar»; el producto se crea pero la respuesta no llega («Sin conexión con el sistema.»). 3) «Guardar» otra vez.
- Se esperaba: un solo producto, o un aviso de que ya se había creado.
- Pasó (por lectura de la cadena completa): la ficha sigue con `id === null` porque `id = creado.id` recién se pone después de la respuesta (`FormProducto.svelte:303`), así que el segundo intento vuelve a llamar a `crearProductoCompleto`, que hace otro `POST` de producto (`altaProducto.ts:32`). El backend solo frena por referencia, código genérico y PLU repetidos (`sinRepetidos`, `productos.go:142-156`; índices únicos `producto_referencia_activo`, `producto_generico_activo` y `producto_plu_activo`): no hay control por nombre ni clave. El código de barras tampoco lo frena, porque va en un pedido aparte (`altaProducto.ts:36`): en el segundo intento ese pedido da 409 y la ficha dice «El producto se guardó, pero el código no: …». Quedan dos productos con el mismo nombre, uno con el código y otro sin código.
- Busqué por qué podría ser falso: no hay `nombre_repetido` para productos (ese error existe solo para rubros, categorías y proveedores), ni búsqueda previa por nombre en la ficha. El alta rápida de la caja (`CrearProductoConCodigo`) sí es atómica con su código y no tiene este problema.
- Arreglo sugerido: `clave_solicitud` en el alta de producto, o crear producto y código principal en un solo pedido (como hace la caja); mientras tanto, que tras «Sin conexión» la ficha busque por el código antes de volver a crear.
- Esfuerzo: M

### FGES2-02 — Aumento masivo: con la respuesta perdida no se aplica dos veces solo, pero el aviso lleva a aplicarlo de nuevo (sospecha 2, comprobada)
- Gravedad: Bajo
- Pantalla y archivos: Productos › Aumento masivo. `frontend/src/components/productos/AumentoMasivo.svelte:204-223`, `:127-139` y `:317-318`; `backend/internal/catalogo/servicio/aumento.go:63-92` y `:226-241`.
- Regla que rompe: idempotencia; mensajes claros.
- Pasos: 1) Vista previa de +10 % y «Aplicar». 2) El aumento se aplica y la respuesta no llega. 3) «Aplicar» de nuevo.
- Se esperaba: que la pantalla diga que el aumento pudo haber entrado y lo muestre.
- Pasó: la defensa existe y funciona. El backend recalcula la huella (pedido, múltiplo y cada producto con su precio) y, como los precios ya cambiaron, contesta 409 `vista_previa_vencida` (`aumento.go:73`): a ciegas no se aplica dos veces. El problema es el texto: «Algunos precios cambiaron mientras mirabas la lista. Revisá de nuevo antes de aplicar.» con el botón «Ver de nuevo». La vista previa nueva muestra otro +10 % sobre los precios ya aumentados y el botón vuelve a quedar prendido. Nada le dice al Dueño que el cambio que ve es el suyo.
- Arreglo sugerido: si antes del 409 hubo un intento sin respuesta, decirlo («Puede que el aumento ya se haya aplicado: mirá los precios de «antes»»). Con clave de solicitud en el backend el segundo pedido devolvería el resultado del primero.
- Esfuerzo: S (texto) / M (clave)

### FGES2-03 — Ficha de oferta: un guardado que contesta después de salir vuelve a la oferta o pisa la que se abrió (sospecha 3, comprobada)
- Gravedad: Bajo (hay que salir mientras el guardado está en vuelo; activar bajo el margen con PIN es el caso más lento)
- Pantalla y archivos: Ofertas › ficha. `frontend/src/components/ofertas/FichaOferta.svelte:470-494`, `:255-299` y `:572-602`; `frontend/src/views/Ofertas.svelte:94`.
- Pasos (a): 1) Oferta nueva, «Guardar». 2) Antes de que conteste, ir a otra pantalla y elegir «Salir sin guardar». 3) Llega la respuesta.
- Pasó (a): `aplicar` no mira ningún número de pedido ni si la ficha sigue viva; como `id` (la ruta) no es el de la oferta creada, hace `irA(hrefGestion('ofertas', o.id))` (`:492`) y la pantalla salta de vuelta a la oferta. Además la oferta quedó guardada aunque se eligió «Salir sin guardar».
- Pasos (b): con la oferta A guardándose, pasar a la oferta B por la dirección o el historial. La ficha es el mismo componente (`Ofertas.svelte:94`, sin `{#key}`): `abrir(B)` usa `cargaSeq`, pero `aplicar(A)` no lo consulta, pone el formulario de A y navega a A.
- Busqué por qué podría ser falso: `enVuelo` apaga los botones de la ficha, pero no el menú ni la ventana «Tenés cambios sin guardar», que sigue ofreciendo salir porque `conCambios()` da verdadero hasta que llega la respuesta.
- Arreglo sugerido: que `correr` guarde `cargaSeq` al empezar y `aplicar` no haga nada si cambió o si la ficha se desmontó.
- Esfuerzo: S

### FGES2-04 — Carteles: si un lote se corta por un error, volver a tocar «Imprimir» saca de nuevo los que ya habían salido
- Gravedad: Bajo (gasta papel; no toca plata)
- Pantalla y archivos: Etiquetas › Carteles de oferta. `frontend/src/components/carteles/PanelCartel.svelte:206-226` y `:241-254`; `frontend/src/components/etiquetas/PestanaCarteles.svelte:306`; `frontend/src/lib/cartelesApi.ts:165-172`.
- Pasos: 1) Tildar 5 ofertas e «Imprimir 5 carteles» en la impresora de tickets. 2) Los tres primeros salen; el cuarto pedido falla con un error (sin conexión, o 409 porque la oferta cambió). 3) Tocar «Imprimir» otra vez.
- Se esperaba: que salgan los dos que faltan.
- Pasó: el aviso dice «Salieron 3 de 5. …» y se recarga la cola, pero las cinco ofertas siguen tildadas (`alImprimir` solo llama a `cargarCola`) y el botón vuelve a mandar las cinco. Cada `POST /api/carteles/imprimir` es un pedido suelto, sin clave. Si lo que falla es la impresora no pasa: el cartel queda en la cola y se reintenta desde ahí.
- Arreglo sugerido: destildar las que ya salieron (o marcarlas «Ya impreso») cuando el lote se corta.
- Esfuerzo: S

### FGES2-05 — Más lugares de Configuración que pierden lo cargado sin avisar (complemento de FGES-01)
- Gravedad: Bajo
- Archivos: `frontend/src/components/configuracion/Usuarios.svelte:77-118` (permisos del cajero), `AsistenteIA.svelte:30-40`, `Diagnostico.svelte:53`.
- Pasó: en Usuarios, cambiar permisos del cajero A y hacer clic en el cajero B borra lo tildado sin preguntar: el `$effect` de `:85-100` vuelve a pedir los permisos apenas cambia `elegido` y pone `permisos = null`. Lo mismo al cambiar de sección. «Asistente e IA» y «Diagnóstico» también usan `GuardarPanel` sin anotarse en `anotarSinGuardar`, igual que las tres secciones de FGES-01.
- Arreglo sugerido: el mismo de FGES-01; en Usuarios, además, preguntar antes de cambiar de cajero con permisos sin guardar.
- Esfuerzo: S

### FGES2-06 — Copias de seguridad: el código de Google a medio autorizar se le muestra a quien entre, también a un Cajero
- Gravedad: Bajo
- Pantalla y archivos: Configuración › Copias de seguridad. `frontend/src/components/configuracion/BackupDrive.svelte:70-82` (línea 78) y `:197-209`; `BackupEsperando.svelte:59-69` y `:72-84`; `frontend/src/lib/gestion.ts:169-185`.
- Regla que rompe: RN-21 (conectar Drive pide el PIN del Dueño).
- Pasos: 1) El Dueño toca «Conectar con Google Drive», pone el PIN y, con el código en pantalla, cambia de pantalla o recarga (la ventana se desmonta sin cancelar; solo «Cancelar» y Esc cancelan). 2) Pasa a operar un Cajero y entra a `#/configuracion/backup` (la sección no está vedada: `VISIBLE_DE` solo saca Usuarios y Facturación).
- Pasó: `cargar()` corre con cualquier rol y, si el backend informa una conexión en curso, abre la ventana con el código (`if (d.conexion !== null && esperando === null) esperando = d.conexion`). Con ese código, quien lo vea puede autorizar su propia cuenta de Google y las copias irían a su Drive (van cifradas con la frase del Dueño). Desde esa misma ventana «Cancelar» corta la conexión del Dueño sin PIN, y «Reintentar» de una copia que no subió tampoco lo pide.
- Busqué por qué podría ser falso: el código vence solo (la ventana lo muestra vencido) y `GET /api/backups/drive` lo devuelve sin mirar el rol (`backend/internal/backups/adaptadores/http/rutas.go:72-90`).
- Arreglo sugerido: no reabrir la ventana del código salvo con el Dueño verificado, y cancelar la conexión al desmontarse la pantalla; del lado del backend, no devolver `conexion` a un Cajero.
- Esfuerzo: S

## Revisado y bien

1. **Etiquetas y carteles.**
   - El SVG de los modelos nunca entra al DOM: se lee con `DOMParser` en un documento aparte, se completa y se dibuja como imagen en un canvas (`lib/etiquetaModeloRaster.ts:119-171`); no hay `{@html}` en `components/etiquetas`, `components/carteles` ni `components/compras`.
   - La cola de etiquetas tiene un solo trabajo a la vez (`trabajando`), y las lecturas del lector que llegan en el medio se guardan y entran después (`PestanaEtiquetas.svelte:179-208`). La vista previa descarta respuestas viejas (`vuelta`, `:119-140`).
   - Imprimir con modelo: un error o un tiempo agotado del pedido no cae solo a la clásica; primero se relee la cola, así no sale dos veces (`:335-381`). Solo cae a la clásica cuando el servidor rechazó la imagen antes de mandar nada.
   - Las dos pestañas quedan montadas y ocultas (`views/Etiquetas.svelte:99-104`), así que lo pedido desde otra pantalla (`tomarProductosPedidos`) se aplica una sola vez.
   - Carteles: la cola se carga antes que las ofertas para decidir qué entra tildado (`PestanaCarteles.svelte:225-229`); el reintento de la cola corta si la impresora no responde y sigue si una oferta cambió (`:149-176`).
2. **Visor del cliente.** Solo lectura. La lectura inicial no pisa un mensaje en vivo posterior (`versionWS`), las respuestas viejas se descartan (`lectura`), «Sin conexión» aparece a los 5 s y al volver se pide el estado completo (`stores/visor.svelte.ts:36-110`). «¡Gracias!» solo sale si el QR pagó todo el ticket. No recibe nombre de cliente, saldo ni costos (`lib/visor.ts`). El QR de la factura llega por `BroadcastChannel` y la caja anota la entrega digital solo si el visor contestó.
3. **Compras.**
   - Leer boleta (`stores/boleta.svelte.ts`): un solo pedido de lectura en vuelo y nunca se repite solo; la clave de confirmar nace con la lectura y se reusa en todo reintento; la respuesta de una lectura cancelada se descarta; el cálculo de impuestos es del backend, con número de pedido, y mientras calcula o falla no se puede guardar; un 200 repetido con otros datos avisa «ya se cargó con otros datos».
   - Subir lista (`stores/lista.svelte.ts`): mismo esquema, con clave por lectura.
   - Reposición: el borrador se guarda solo con un único PUT en vuelo, gana lo último y se vacía al salir de la pantalla (`lib/guardadoBorrador.ts`, `PedidoBorrador.svelte:271-274`); enviar y descartar esperan lo pendiente. Los bultos se cuentan solo cuando todas las cantidades son múltiplos exactos; el total estimado es el del backend.
   - Agenda de pagos: «Anotar un pago» lleva clave de solicitud por ventana (`ModalPagoNuevo.svelte:29` y `:93`), bloquea el doble envío y parsea el importe a centavos enteros. Marcar pagado, anular y deshacer bloquean con `ocupado`.
   - Detalle de compra y ficha de proveedor: los importes por renglón son vista previa con `importeLinea` (enteros); el total es el del backend. «Comprado este mes» y «mes anterior» se suman en la pantalla, pero son sumas de centavos enteros sobre la lista completa del proveedor (la API no la recorta).
4. **Configuración.**
   - Usuarios: alta, cambio de PIN, baja, desbloqueo y permisos piden el PIN en el mismo pedido; los permisos descartan la respuesta de otro cajero (`Usuarios.svelte:85-100`).
   - PIN del Dueño, frase y clave de la IA: ningún PIN, frase ni clave queda en pantalla tras un error ni va a un store ni a `localStorage` (`PinDueno.svelte:50-58`, `FraseModal.svelte:42-70`, `ClaveIA.svelte:57-75`). El secreto de Google se lee del campo al enviar y se vacía siempre (`BackupDrive.svelte:163-166`).
   - Copias: la lista se sondea solo con filas por subir; recuperar una copia pide PIN y frase, muestra qué se pierde, exige escribir VOLVER y no toma como bueno un resultado viejo (`RecuperarCopia.svelte:97-120`).
   - Guardado de secciones: se manda la sección entera con su huella y el PIN en el mismo pedido (`Configuracion.svelte:259-273`).
5. **Cifras de Hoy, Informes y rentabilidad.**
   - Ningún `parseFloat` ni `toFixed` sobre importes. Lo que se calcula en la pantalla es solo para mostrar y con enteros: variación contra el período anterior (`lib/informeVentasVista.ts:21-26` y `:66-70`), parte de lo cobrado sin efectivo (`lib/hoyVista.ts:172-179`), promedio por día abierto (`ModalInformeVentas.svelte:98-100`), margen y parte de la comisión (`lib/rentabilidad.ts:95-105`).
   - El margen por producto de Rentabilidad se recalcula en la pantalla con la misma regla que el backend usa para el mapa (neta × 10000 / vendido, mitad lejos de cero; `rentabilidad.ts:157` contra `backend/internal/pos/dominio/mapa_productos.go:193-197`): las dos pestañas dan el mismo número. Ganancia, neta, comisión y ticket promedio vienen del backend.
   - Fechas: «hoy», semana y mes se arman con la fecha de Buenos Aires (`lib/periodo.ts:16-20`, `lib/fecha.ts`, `components/compras/fecha.ts`), los rangos viajan como `AAAA-MM-DD` y el backend los interpreta; todos los `Intl.DateTimeFormat` de estas pantallas llevan `timeZone` de Buenos Aires o trabajan sobre fechas sin hora en UTC. No encontré ningún `toISOString().slice(0, 10)` usado como «hoy».
   - Hoy: cada bloque lleva su número de tanda y descarta la respuesta vieja; al volver la conexión relee todo (`views/Hoy.svelte:220-240` y `:372-378`).
6. **Asistente.** Un solo envío en vuelo, respuestas de otro envío o de otra conversación descartadas (`seqEnvio`, `seqConversacion`), 409 de ocupado pasa a sondear, la respuesta del modelo se dibuja como texto (solo `**negritas**`, nunca HTML), los importes llegan formateados del backend y no se recalculan (`lib/asistente.ts`, `lib/asistenteVista.ts:321-396`). Sinónimos y rubros/categorías: un trabajo a la vez (`trabajando`) y recarga después de cada cambio.
7. **Qué ve y qué puede un Cajero en Configuración (sospecha 4).** Entra por la dirección a todas las secciones menos Usuarios y Facturación/Tope. No ve CUIT, certificados, comisiones, recargos por cuotas, frase, «Recuperar» ni la clave de la IA (`Configuracion.svelte:140-147`, `:446`, `:461`, `:465`; `BackupDrive.svelte:280` y `:340`). Ve los valores de las opciones, la lista de copias (fecha, tamaño, quién cerró), el estado de Drive y el uso de la IA del día. Guardar cualquier sección, hacer una copia, conectar y desconectar Drive piden el PIN del Dueño. Lo que queda abierto está en FGES2-06.

## Sospechas sin comprobar

- **Etiquetas con modelo, más de 20.** El aviso final («Se imprimieron N etiquetas») usa la cantidad pedida y no la que informó el servidor en cada tanda (`PestanaEtiquetas.svelte:411-422`); y una tanda cuyo `datos` vuelve vacío cuenta como hecha (`:339-342`). Solo importa si una etiqueta salió de la cola entre que se cargó y se imprimió. No miré qué contesta el servidor con ids que ya no están pendientes.
- **Lectura del asistente sobre una boleta en curso.** `abrirLectura` llama a `descartarBoleta()` sin preguntar (`stores/boleta.svelte.ts:182`): con una boleta leída y a medio revisar, tocar «Revisar» en un borrador del asistente la borra (la lectura ya contó para el tope del día). Además `abrirLectura` no usa `pedidoLectura`, así que una respuesta que llega después de «Cancelar» se aplica igual.
- **Asistente, «Probar de nuevo» y «Armar una oferta con estos».** Si la consulta terminó en el servidor y la respuesta se perdió, reenviar gasta otra consulta y puede repetir borradores; `armarOferta` no lleva clave (`views/Asistente.svelte:134-148`), así que una respuesta perdida y otro clic dejan dos borradores.
- **Recuperar una copia.** El PIN queda en una variable (`pinConfirmar`) entre el paso 1 y el 2 mientras la ventana esté abierta (`RecuperarCopia.svelte:44` y `:65`). Y con el Dueño verificado, si entre los dos pasos deja de estarlo, el paso 2 no tiene dónde escribir el PIN: hay que empezar de nuevo.
- **Corregir una compra.** Si se pierde la respuesta de «anular», el reintento da error y la compra nueva precargada no se arma (`DetalleCompra.svelte:214-232`); hay que cargarla a mano.

## Para otros

- **Backend / idempotencia:** `POST /api/productos` sin clave ni control por nombre (FGES2-01); `POST /api/catalogo/aumento` sin clave (la huella evita el doble, FGES2-02); `POST /api/asistente/borradores/oferta` y `POST /api/carteles/imprimir` sin clave.
- **Backend / seguridad:** `GET /api/backups/drive` devuelve el código de autorización en curso sin mirar el rol, y `POST /api/backups/drive/conectar/cancelar` y `POST /api/backups/{id}/reintentar` no reciben PIN (`backend/internal/backups/adaptadores/http/rutas.go:72-90`, `:113`, `:200`). Ver si el rol se controla en otra capa.
- **Rendimiento:** `GET /api/compras` no tiene tope ni paginado (`backend/internal/catalogo/adaptadores/sqlite/compras.go:134-149`); la ficha de proveedor y la lista de compras traen todas las compras con sus renglones.
- **Diseño / lógica:** al editar una categoría, el margen vacío se guarda como 30 % (`RubrosCategorias.svelte:192`).

## No revisado

- `FormCompra`, `RevisionBoleta`, `RevisionLista`, `CompraDeBoleta` y los modales de editar línea, renglón por renglón (el informe anterior ya cubrió `FormCompra` y la aritmética de compras; acá miré los stores y los envíos).
- `PestanaModelos`, `SubirModeloCartel`, `SubirModeloEtiqueta`, `ProbarModelo*`, `ModalWebcam` e importador (las subidas están en FGES-05).
- Moldes de cartel (`components/carteles/moldes/`) y `lib/cartelesRaster.ts` punto por punto: solo el camino de impresión.
- `Diagnostico.svelte` más allá de sus pedidos; `Genericos.svelte` y `FichaGenerico.svelte` solo por arriba; `Emparejar`.
- Nada se probó en el navegador ni se corrió ninguna prueba: todos los hallazgos están comprobados por la cadena de código citada, no por reproducción.
