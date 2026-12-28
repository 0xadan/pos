# Auditoría del frontend — consistencia de la interfaz entre pantallas (2026-12-26)

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- **Tema:** transversal. No se compara cada pantalla contra el lienzo (lo hace otro agente): se comparan las pantallas **entre sí** y contra las reglas escritas del sistema (`../pos-rediseno/desde-cero/SISTEMA.md`, `frontend/src/components/base/LEEME.md`, `CLAUDE.md`).
- **Alcance:** `frontend/src/views/` (20), `frontend/src/components/` (372 `.svelte`), `frontend/src/app.css`, y los formateadores de `frontend/src/lib/`.
- **Método:** lectura y conteos con `grep` y dos scripts propios (fuera del repo) sobre todo el árbol; lectura puntual de cada sitio citado. **No se levantó la aplicación ni se corrieron las suites** (lo prohíbe el encargo), así que no hay capturas: cada hallazgo se comprobó por lectura del código, con `archivo:línea`.
- **Skills leídos:** `frontend-svelte`, `impeccable` (modo «Operate»: manda la consistencia), `web-design-guidelines`.

## 1. Veredicto

El sistema «POS desde cero» está bien aplicado: los colores, las esquinas y la letra salen casi siempre de los tokens de `@theme`, la plata se formatea en un solo lugar y casi todos los botones, ventanas y avisos usan las piezas de `components/base/`. No quedan clases de «Mostrador» ni de «Almacén». Lo que falla es lo que **no tiene pieza**: «Cargando…», el error de carga con reintento, el error debajo de un campo, las tablas, las fechas y los importes negativos se resolvieron a mano en cada pantalla, y por eso se ven o se leen distinto. No hay nada crítico ni alto.

| Gravedad | Cantidad |
|---|---|
| Crítico | 0 |
| Alto | 0 |
| Medio | 3 |
| Bajo | 13 |

## 2. Tabla de patrones

| Patrón | Variantes encontradas | Dónde |
|---|---|---|
| Botón | `Boton` en 218 archivos. Quedan 63 `<button>` a mano en 50 archivos: enlaces con forma de texto subrayado, opciones de lista y tarjetas | `Hoy.svelte:395`, `PanelGenericos.svelte:71`, `compras/VenceDeCompra.svelte:58`, `productos/GrupoFichaProducto.svelte:110`, `configuracion/Usuarios.svelte:174`, `productos/ModalFotoProducto.svelte:108-119`, `rentabilidad/CuerpoRentabilidad.svelte:94` |
| Ventana modal | Siempre `base/Ventana` (103 archivos). Ningún `role="dialog"` a mano | — (bien) |
| Confirmación | (a) `ModalConfirmarSimple` (9 usos); (b) `Ventana` armada a mano (9). Título con pregunta («¿Dar de baja…?») o sin pregunta («Borrar grupo», «Borrar rubro») | (b) `productos/ModalQuitarFoto.svelte:14`, `ofertas/ConfirmarTerminar.svelte:16`, `configuracion/UsuarioBaja.svelte:49`, `productos/FichaGenerico.svelte:203`, `compras/LeerBoleta.svelte:593`; sin pregunta: `productos/FichaGrupoPrecio.svelte:500`, `productos/RubrosCategorias.svelte:396` |
| Botón que confirma algo peligroso | (a) rojo lleno (`peligro-lleno`); (b) rojo de borde (`peligro`) | «Dar de baja» lleno en `FichaGenerico.svelte:207` y `UsuarioBaja.svelte:57`; de borde en `productos/FormProducto.svelte:723`. De borde también `ModalDevolucion.svelte:583`, `pendientes/ModalMotivoPendiente.svelte:158`, `consultar/VentanaNotaCreditoVenta.svelte:261`, `configuracion/RecuperarCopia.svelte:166` |
| Orden del botón principal | Último a la derecha en 78 de 78 pies con un principal | — (bien) |
| Botón para salir de una ventana | «Volver» (58 pies), «Cancelar» (16), «Cerrar» (10) | «Cancelar»: `productos/RubrosCategorias.svelte:389`, `compras/ModalEditarLineaBoleta.svelte:158`, `clientes/ModalCorregirDeuda.svelte:176`, `configuracion/ClaveIA.svelte:135`, `caja/VentanaNotaTicket.svelte:53`… «Cerrar»: `ModalCierreX.svelte:108`, `ModalAyuda.svelte:103`, `ModalConsultor.svelte:224`… |
| Pedido de PIN del Dueño | (a) `VentanaPin` por el store (54 archivos); (b) `PinEnVentana` (14); (c) `CampoPin` suelto con candado y frase copiados a mano (7) | (c) `ModalAjuste.svelte:272`, `ModalDevolucion.svelte:331`, `consultar/VentanaNotaCreditoVenta.svelte:240`, `productos/FichaGenerico.svelte:186`, `ofertas/FichaOferta.svelte:799`, `clientes/ModalCliente.svelte:237`, `cobro/PanelFiado.svelte:97` |
| Frase que pide el PIN | «Ingresá el PIN del Dueño.» (14), «Escribí el PIN del Dueño.» (3), «Poné el PIN del Dueño…» (2) | `productos/FichaGenerico.svelte:103`, `pendientes/pinInline.svelte.ts:43`, `clientes/ModalCliente.svelte:73`; `productos/PinSugerencias.svelte:23`, `views/Emparejar.svelte:107` |
| Campo de importe | `Campo unidad="$"` (30) y `productos/CampoConUnidad` | — (bien) |
| Campo de fecha | (a) calendario nativo `type="date"` (16 sitios); (b) texto «dd/mm/aaaa» tipeado | (b) `configuracion/CuitFicha.svelte:365`, `configuracion/TopesCategoria.svelte:144` |
| Casilla, radio, select | `Casilla` (30), `Circulos` (18), `ListaElegir` (51). A mano: 2 casillas, 5 radios, 2 select | `compras/RevisionLista.svelte`, `ModalDeclaracion.svelte` (checkbox); `cobro/ElegirOpcion.svelte:32`, `consultar/VentanaDeshacer.svelte`, `ModalPagoProveedor.svelte:434`, `pendientes/ElegirTransferencia.svelte:77,85`, `productos/ModalGrupoNuevo.svelte:194` (radio); `productos/CamposPanelProducto.svelte:202`, `asistente/PiePregunta.svelte:55` (select) |
| Tabla | (a) `base/Tabla` (25 archivos); (b) `<table>` a mano (26 archivos, 37 tablas); (c) rejilla de `div role="table"` (19 archivos). Encabezado: `text-minimo font-bold` en (a) y casi toda (b); `text-detalle` sin negrita ni `sobre-azul` en Configuración | (b) `productos/Genericos.svelte`, `productos/AumentoMasivo.svelte`, `sinonimos/Sinonimos.svelte`, `Hoy.svelte`…; distinto: `configuracion/Usuarios.svelte`, `PreciosStock.svelte`, `Diagnostico.svelte`, `Atajos.svelte`; (c) `conciliacion/Tabla*.svelte`, `clientes/CuentaClientePanel.svelte`, `cobros/TablaCobros.svelte` |
| Cargando | No hay pieza. Unos 45 `<p>` a mano: letra `text-panel`, `text-control`, `text-texto` o ninguna; centrado o no; `role="status"` solo en 14. A veces va como título de `EstadoVacio` | `ModalCierreX.svelte:99` (panel, con rol), `caja/ModalOperador.svelte:169` (control, sin rol), `etiquetas/PestanaEtiquetas.svelte:569` (sin tamaño ni rol), `productos/ListaGruposPrecio.svelte:115` (EstadoVacio) |
| Error al cargar, con reintento | (a) `Aviso tipo="error"` con acción; (b) `caja/ErrorCarga` (estilo viejo); (c) recuadro propio; (d) enlace subrayado. Texto: «Reintentar» (15) o «Probar de nuevo» (6) | (b) `ModalEspera.svelte`, `ModalReimprimirCierre.svelte`, `PanelCobrosRecibidos.svelte`; (c) `PanelGenericos.svelte:68-71`; (d) `Hoy.svelte:395`; «Probar de nuevo»: `Hoy.svelte:388`, `Asistente.svelte:225`, `configuracion/Diagnostico.svelte:275`, `configuracion/CuitFicha.svelte:276` |
| Error debajo de un campo | (a) ícono de atención + frase (lo que hace `Campo`); (b) «✕ » + frase (23 sitios); (c) frase sola | (b) `productos/CodigosProducto.svelte:230`, `productos/HistorialPrecio.svelte:205`, `productos/BloquePrecioProducto.svelte:354`, `compras/FichaProveedorPanel.svelte:269`; (c) `ModalCobroCC.svelte:969`, `compras/ModalElegirProducto.svelte:168`, `ofertas/FichaOferta.svelte:802` |
| Estado vacío | `EstadoVacio` (40 archivos) y unos 35 `<p>` a mano. Con punto final (27) o sin punto (10) | A mano: `PanelBusqueda.svelte:158` («No hay resultados», sin punto), `configuracion/Usuarios.svelte:203`, `Hoy.svelte:575,594,627`, `caja/ModalNotas.svelte:110` |
| Plata | Un solo formateador (`lib/dinero.ts:62`, 182 archivos). Ningún `$` armado a mano | — (bien) |
| Plata negativa | «-$50» (guion, lo que da el formateador), «−$5.000» (signo menos pegado), «− $50» (menos y espacio), «+$50/−$50» | Ver FCON-02 |
| Diferencia de caja o de lote | «Faltan $300 / Sobran $100», «Faltante $200 / Sobrante $100», «-$200» con signo | `lib/cierre.ts:45`, `lib/cierre.ts:24` (usada en `cobros/FichaLote.svelte:153`), `views/LotesTarjeta.svelte:157` |
| Kilos | «1,500 kg» (tres decimales siempre) o «1,5 kg» (sin ceros) | Tres decimales: `lib/dinero.ts:109,193`, `lib/stock.ts:46` (caja, stock, ficha). Sin ceros: `lib/mermasVista.ts:39`, `lib/reposicionVista.ts:12`, `lib/boleta.ts:211`, `lib/proveedoresVista.ts:134`, `lib/rentabilidad.ts:62` |
| Unidades | «12 unidades», «12 u.», «12» | `lib/stock.ts:34`, `lib/mermasVista.ts:42` y `lib/fichaProductoVista.ts:111`, `lib/dinero.ts:109` |
| Fecha con hora | «26/12 14:30» (lo común), «26/12 · 14:30», «26/12/2026, 14:30» (con coma), «hoy 14:30», «Hoy 14:30», solo «14:30» si es de hoy | Ver FCON-05. Unos 90 formateadores `Intl.DateTimeFormat` repartidos; `lib/fecha.ts` lo importan 2 archivos |
| Fecha sola | «26/12», «26/12/26», «26/12/2026»; el año aparece según cada pantalla | `lib/reposicionVista.ts:137` (sin año), `lib/proveedorFicha.ts:42` y `lib/productosVista.ts:121` (dos cifras), `lib/vencimiento.ts:10`, `components/compras/fecha.ts:15`, `lib/whatsapp.ts:139` (cuatro) |
| Colores y medidas | Tokens en casi todo. Hex a mano en 3 archivos; colores de Tailwind solo en las dos pantallas de prueba | `Hoy.svelte`, `productos/HistorialPrecio.svelte`, `ModalInformeVentas.svelte` (uno cada uno); `views/PruebaTeclas.svelte`, `views/PruebaRam.svelte` |
| Letra base | `rem` sobre la raíz en todo, salvo el texto sin clase de tamaño dentro de Gestión, que hereda la escala vieja `.caja` | `app.css:163-185`, `gestion/MarcoGestion.svelte:43` (FCON-07) |
| «Nuevo X» / «X nuevo» | «Producto nuevo», «Cliente nuevo», «Proveedor nuevo»… (convención) y «Nuevo producto» | `productos/FormProducto.svelte:150` («Producto nuevo») contra `:759` («Nuevo producto») en el mismo archivo; `compras/ModalElegirProducto.svelte:187` contra `compras/FormCompra.svelte:687` |
| Verbo con o sin artículo | «Ver cuenta / Ver la cuenta», «Ver compra / Ver la compra», «Ver oferta / Ver la oferta», «Armar oferta / Armar la oferta», «Terminar oferta / Terminar la oferta», «Quitar foto / Quitar la foto» | `cobrocc/PiePanelCobroCC.svelte:43` / `conciliacion/TablaCobrosAnulados.svelte:31`; `compras/LeerBoleta.svelte:363` / `asistente/TarjetaCompra.svelte:47`; `ofertas/CombosSugeridos.svelte:149` / `productos/FichaVentas.svelte:59`; `Hoy.svelte:207` / `Asistente.svelte:355`; `ofertas/ConfirmarTerminar.svelte:21` / `:16`; `productos/ModalQuitarFoto.svelte:18` / `:14` |
| Sacar algo | «Quitar» (39), «Descartar» (24), «Dar de baja» (24), «Borrar» (18), «Anular» (18), «Sacar» (13), «Eliminar» (6) | «Eliminar» solo en modelos de etiquetas y carteles: `etiquetas/TarjetaModeloGrande.svelte:39`, `etiquetas/ModelosCartelGrupo.svelte:197`, `etiquetas/ModelosEtiquetaGrupo.svelte:183`; el resto borra con «Borrar» (`productos/RubrosCategorias.svelte:304`, `configuracion/ClaveIA.svelte:120`) |
| Mayúsculas | «Nota de Crédito» (10) / «Nota de crédito» (14) a mitad de frase; «Consumidor Final» (5) / «Consumidor final» (5) | `ModalCobro.svelte:1609`, `ModalCobroCC.svelte:527,959` contra `consultar/PanelVenta.svelte:47`, `consultar/VentanaFacturaDeNuevo.svelte:195`, `lib/pendientes.ts:115` |
| Nombre del cierre | «Cerrar el turno», «Cierre Z», «Cierre del turno», «cierre de caja» | `ModalDeclaracion.svelte:123,128`, `CajaPC.svelte:1103`, `configuracion/BackupDrive.svelte:242`, `configuracion/CuentaFicha.svelte:507`, `CobrosRecibidos.svelte:638`, `lib/cierreCobros.ts:155` |
| Sin conexión | «Sin conexión con el sistema.» (21, de `lib/api.ts:5`) y «No hay conexión con el sistema» (2); «Sin internet» / «No hay internet» para la red de afuera | — (casi parejo) |
| Voseo | Parejo en todo lo revisado. Sin «usted», sin tuteo, sin textos en inglés ni jerga técnica en mensajes | — (bien) |
| Cobro / pago | «Cobro» es lo que entra, «pago» lo que se le paga a un proveedor. Parejo | — (bien) |
| Esc en una ventana | En Gestión lo resuelve `Ventana` igual para todas; en la caja, `teclado/caja.ts` | `base/Ventana.svelte:114` (bien) |
| Enter en una ventana | No lo resuelve `Ventana`: cada ventana lo arma (form o `keydown`). Dos de Gestión con campos no lo arman | FCON-01 |
| Misma tecla, otra acción | En `config/atajos.json`: `F6` (reimprimir cierres / billete de 2000) y `Alt+1…5` (pestañas del panel / medios de cobro). Son contextos distintos (caja y ventana de cobro) | Por diseño; va en «Para otros» |
| Accesibilidad | Un `h1` por pantalla y `h2` por panel desde las piezas; `main` en Gestión y en la caja. `th` sin `scope` en 85 de 142 | `scope` falta en las tablas a mano de `productos/` y `configuracion/` |

## 3. Hallazgos

### FCON-01 — En dos ventanas de Gestión, Enter no confirma
- Gravedad: Medio
- Pantalla y archivos: Compras › Pagos, «Anotar un pago»: `frontend/src/components/compras/agenda/ModalPagoNuevo.svelte:120-149`. Productos › ficha, «Impuestos del costo»: `frontend/src/components/productos/ModalImpuestosCosto.svelte:65-98`.
- Regla que rompe: `SISTEMA.md:73` («En toda ventana el foco arranca en el primer campo; Enter confirma, Esc cierra»).
- Pasos para reproducir: 1) Compras › Pagos › «Anotar un pago». 2) Completar proveedor, monto y vencimiento. 3) Con el foco en un campo, apretar Enter.
- Se esperaba / Pasó: que se anote el pago, como en el resto de las ventanas (por ejemplo «Ajustar el stock», `productos/ModalAjustarStock.svelte:64`). No pasa nada: hay que ir con Tab o con el mouse al botón.
- Evidencia: lectura del código. Ninguno de los dos archivos tiene `<form>`, `onsubmit` ni `keydown`; los botones confirman solo con `onclick` (`ModalPagoNuevo.svelte:149`, `ModalImpuestosCosto.svelte:98`). `base/Ventana.svelte:112-118` solo atiende Esc y Tab. `gestion/MarcoGestion.svelte:22-37` solo atiende Esc. Los padres (`compras/agenda/Agenda.svelte:284`, `productos/BloquePrecioProducto.svelte:398`) no escuchan Enter para la ventana.
- Por qué podría ser falso: lo busqué en la ventana, en el marco y en el padre; no hay otro oyente. No se probó en el navegador.
- Arreglo sugerido: que `Ventana` acepte un `onConfirmar` y resuelva Enter en un solo lugar, o envolver el cuerpo en un `<form>` como las demás.
- Esfuerzo: S

### FCON-02 — La plata negativa se escribe de cuatro maneras, y en la cuenta del cliente de dos en el mismo renglón
- Gravedad: Medio
- Pantalla y archivos: `frontend/src/lib/dinero.ts:62-70` devuelve «-$30» con guion. Lo usan tal cual, con un valor que puede ser negativo: `components/clientes/CuentaClientePanel.svelte:352` y `lib/clientesVista.ts:224` (saldo después del movimiento, cuando el cliente queda a favor), `views/LotesTarjeta.svelte:157` (diferencia del lote), `views/Hoy.svelte:450` («Ganancia de hoy»), `components/productos/FichaGrupoPrecio.svelte:399`, `components/ModalProductoRapido.svelte:351` y `components/ofertas/Simulador.svelte:47` («Ganás -$50»). Otros lugares arman su propio signo: «−$5.000» en `lib/cierre.ts:53`, «− $50» en `lib/rentabilidad.ts:28` y `lib/comisiones.ts:9`, «−»/«+» pegados en `CuentaClientePanel.svelte:351`, y el visor cambia el guion a mano (`lib/visor.ts:183`).
- Regla que rompe: formato único de importes (`CLAUDE.md`, «Dinero en centavos»; `lib/stock.ts:19` dice «−, como en el diseño (no un guion)»).
- Pasos para reproducir: 1) Clientes › un cliente con saldo a favor. 2) Mirar la tabla de movimientos: la columna del monto dice «−$500» y la del saldo, al lado, «-$500».
- Se esperaba / Pasó: el mismo signo en toda la aplicación. Hay cuatro formas.
- Evidencia: lectura de los sitios citados. `CuentaClientePanel.svelte:351` escribe `{m.montoCentavos < 0 ? '−' : '+'}{formatearPantalla(Math.abs(…))}` y la línea 352 `formatearPantalla(m.saldoDespuesCentavos)` sin tocar el signo.
- Por qué podría ser falso: el saldo a favor existe (ADR 0097) y llega negativo (`lib/clientesVista.ts:52` lo trata con `-c.saldoCentavos`). «Ganás -$50» además lee mal: debería decir que se pierde.
- Arreglo sugerido: que `formatearPantalla` devuelva el signo menos tipográfico y borrar los signos armados a mano; para ganancia negativa, otra frase.
- Esfuerzo: S (hay que actualizar los vectores compartidos con Go en `testdata/dinero/formato.json` si el backend usa el mismo texto en tickets; revisar antes).

### FCON-03 — El aviso «no se pudo cargar» de tres ventanas de la caja quedó con el estilo viejo
- Gravedad: Medio
- Pantalla y archivos: `frontend/src/components/caja/ErrorCarga.svelte:11-27`, usado en `ModalEspera.svelte` (tickets en espera), `ModalReimprimirCierre.svelte` y `PanelCobrosRecibidos.svelte`.
- Regla que rompe: `base/LEEME.md` («Franja de color con texto → `Aviso`»; «No sumar estilos en `em`»; «no `px` sueltos»; esquinas de la escala). `SISTEMA.md` (Aviso: ícono, qué pasó y qué hacer).
- Pasos para reproducir: 1) Con el backend caído, abrir Tickets en espera. 2) Comparar el recuadro de error con el de cualquier pantalla de Gestión.
- Se esperaba / Pasó: la pieza `Aviso tipo="error"` con su botón. Sale un recuadro propio: medidas en `em`, esquinas de `0.75em` y `8px`, botón de `44px` de alto (medida táctil del estilo anterior), círculo rojo con «✕» y un `<button>` a mano con fondo `bg-white`.
- Evidencia: lectura del archivo (clases `min-h-[3.5em]`, `rounded-[0.75em]`, `min-h-[44px]`, `rounded-[8px]`, `text-[0.9375em]`).
- Por qué podría ser falso: no se comparó contra una lámina; puede que el lienzo no dibuje ese estado. Igual no usa la pieza ni los tokens.
- Arreglo sugerido: reemplazarlo por `Aviso tipo="error"` con `accion={{ texto: 'Reintentar' }}` y borrar el componente. De paso, igualar `PanelGenericos.svelte:68-71` y `Hoy.svelte:395`.
- Esfuerzo: S

### FCON-04 — «Cargando…» no tiene pieza: unos 45 párrafos a mano, distintos entre sí
- Gravedad: Bajo
- Archivos: ver la tabla. Ejemplos: `ModalCierreX.svelte:99`, `caja/ModalOperador.svelte:169`, `etiquetas/PestanaEtiquetas.svelte:569`, `consultar/TablaVentas.svelte:47`, `views/PanelControl.svelte:116`.
- Regla: consistencia de piezas (`base/LEEME.md`); accesibilidad (`role="status"` en 14 de unos 45).
- Arreglo sugerido: una pieza `Cargando` (texto, centrado, tamaño y `role="status"` fijos) o un `EstadoVacio` con variante de carga. Esfuerzo: M (muchos archivos, cambio mecánico).

### FCON-05 — Fechas y horas: unos 90 formateadores sueltos y seis formas de escribir lo mismo
- Gravedad: Bajo
- Archivos: «dd/mm hh:mm» repetido casi igual en `lib/clientesVista.ts:228`, `lib/reposicionVista.ts:159`, `lib/productosVista.ts:128`, `lib/conciliacionVista.ts:65`, `lib/auditoriaVista.ts:129`, `lib/backupDrive.ts:46`, `lib/pendientes.ts:169`. Distintos: «26/12 · 14:30» en `productos/ExportarPLU.svelte:38`; «26/12/2026, 14:30» con coma en `consultar/PanelVenta.svelte:78` y `lib/movimientoPendiente.ts:101` (usan `fechaHoraAR.format` directo; lo comprobé con Node 26: `Intl` en `es-AR` pone la coma); «hoy 14:30» en minúscula (`lib/notasTurno.ts:31`, `lib/colaCarteles.ts:42`, `lib/asistente.ts:222`, `configuracion/CuitFicha.svelte:102`, `configuracion/CuentaFicha.svelte:131`, `configuracion/LocalYEquipos.svelte:106`) y «Hoy 14:30» en mayúscula (`lib/cobrosRecibidosVista.ts:136`, `lib/ventasLista.ts:142`, `configuracion/BackupDrive.svelte:234`, `configuracion/Usuarios.svelte:61`). Formateadores dentro de componentes: `PanelCobrosRecibidos.svelte:64`, `views/CobrosRecibidos.svelte:76`, `cobros/FilaCobroRecibido.svelte:36` (el mismo, tres veces).
- Regla: `CLAUDE.md`, «Fechas: se muestran en America/Argentina/Buenos_Aires» (eso se cumple en todos); la lógica va en TypeScript puro fuera de los componentes (`frontend-svelte`).
- Arreglo sugerido: un solo módulo (`lib/fecha.ts`) con `hora`, `diaMes`, `diaMesHora`, `fechaLarga` y «hoy/ayer», y que todos lo usen. Esfuerzo: M.

### FCON-06 — El PIN dentro de una ventana se armó a mano en siete lugares
- Gravedad: Bajo
- Archivos: los siete de la tabla. Copian el candado, la frase y el campo que ya trae `base/PinEnVentana.svelte:56-84`, con tamaños de ícono distintos (15, 16, 17) y la frase a veces en `text-detalle` y a veces en `text-control`.
- Regla: `base/LEEME.md` («`PinEnVentana`: PIN del Dueño dentro de una ventana… Deshace la ráfaga del lector»).
- Arreglo sugerido: pasarlos a `PinEnVentana`. Esfuerzo: M. Ver también la sospecha S-1.

### FCON-07 — En Gestión, el texto sin clase de tamaño usa la escala vieja y no la del sistema
- Gravedad: Bajo
- Archivos: `frontend/src/app.css:163-185` (escala `.caja`, con `data-densidad` y `data-zona`), `components/gestion/MarcoGestion.svelte:43` (`class="caja gestion …"`), `lib/densidad.ts`.
- Qué pasa: dentro de Gestión la letra heredada vale `--caja-base` (16 px fijos entre 1366 y 1920; 15 con «compacto»; 20 con «grande»). El resto del sistema usa `rem` sobre la raíz (`app.css:32-34`): `text-texto` da 14 px a 1366 y 17,5 px a 1920. Entonces un párrafo sin clase de tamaño (por ejemplo `etiquetas/PestanaEtiquetas.svelte:569`, `productos/ProbarModeloEtiqueta.svelte:144`, `consultar/PanelVenta.svelte:40`) queda más grande que el texto normal a 1366 y más chico a 1920. Conté 35 elementos con texto y sin tamaño en las carpetas de Gestión. Además, ya no hay ningún control en pantalla que cambie la densidad (`guardarDensidad` no se llama desde ningún componente), pero un valor viejo en `localStorage` (`pos.densidad`) sigue cambiando esos textos.
- Regla: `base/LEEME.md` («No sumar estilos en `em` sobre la escala `.caja` (queda solo en `gestion/MarcoGestion`, que todavía le da la letra base a Gestión)»): es un resto reconocido del estilo anterior.
- Arreglo sugerido: sacar `.caja` de `MarcoGestion`, dejar que herede el `body` (0,875 rem) y borrar la densidad. Esfuerzo: S, con revisión visual.

### FCON-08 — Tres maneras de hacer una tabla y dos estilos de encabezado
- Gravedad: Bajo
- Archivos: ver la tabla. En Configuración (`Usuarios`, `PreciosStock`, `Diagnostico`, `Atajos`) el encabezado va en `text-detalle` sin negrita y sin la clase `sobre-azul`; en el resto, `text-minimo font-bold` con `sobre-azul`. Hoy no hay controles con foco dentro de esos cuatro encabezados (lo revisé), así que el anillo de foco no se pierde; si se les agrega orden, se va a ver azul sobre azul.
- Regla: `SISTEMA.md:46` (Tabla) y `:30` («encabezado de tabla 11,5/700»). `th` sin `scope` en 85 de 142.
- Arreglo sugerido: una clase o pieza de encabezado única para las tablas a mano. Esfuerzo: M.

### FCON-09 — El error debajo de un campo tiene tres formas
- Gravedad: Bajo
- Archivos: ver la tabla. La forma del sistema es la de `base/Campo.svelte:109` (ícono de atención + frase). En Productos y Compras se escribe «✕ » adelante (23 sitios); en otros va la frase sola.
- Regla: `SISTEMA.md:44` («error con borde rojo, ícono y una frase»).
- Arreglo sugerido: pasar el error por la prop `error` de `Campo`, o una pieza `ErrorCampo`. Esfuerzo: M.

### FCON-10 — «Volver», «Cancelar» y «Cerrar» para lo mismo
- Gravedad: Bajo
- Archivos: ver la tabla. No encontré un criterio: «Editar línea» (`compras/ModalEditarLineaBoleta.svelte:158`) dice «Cancelar» y «Anotar un pago» (`compras/agenda/ModalPagoNuevo.svelte:148`) dice «Volver», las dos son formularios. Además, la ✕ de la esquina se llama «Cerrar» por defecto (`base/Ventana.svelte:69`) aunque el botón de abajo diga «Volver».
- Arreglo sugerido: «Volver» para salir sin hacer nada y «Cerrar» solo en ventanas que nada más muestran; sacar «Cancelar» de los pies (queda para «Cancelar el cobro» y «Cancelar ticket», que sí cancelan algo). Esfuerzo: S.

### FCON-11 — Nombres de botones: «X nuevo» o «Nuevo X», con o sin artículo
- Gravedad: Bajo
- Archivos: ver la tabla. El caso más claro es `productos/FormProducto.svelte`, que titula «Producto nuevo» en la línea 150 y «Nuevo producto» en la 759.
- Regla: `SISTEMA.md:84` («Botones con verbo y objeto («Quitar la foto»…)») pide el artículo. `SISTEMA.md:79` («nunca «Ver» solo»): hay dos «Ver» a secas, `views/Hoy.svelte:495` y `views/CajaPC.svelte:1300`.
- Arreglo sugerido: «X nuevo» siempre, y verbo + artículo + objeto. Esfuerzo: S.

### FCON-12 — «Borrar», «Eliminar», «Quitar», «Sacar»: cuatro palabras para sacar algo de una lista
- Gravedad: Bajo
- Archivos: ver la tabla. «Eliminar» aparece solo en los modelos de etiquetas y carteles; todo lo demás dice «Borrar». «Quitar» y «Sacar» se alternan para sacar un producto de un grupo o de una oferta (`productos/FichaGrupoPrecio.svelte:456` «Sacar»; «Quitar» en 39 sitios). «Dar de baja», «Anular» y «Descartar» sí tienen un sentido propio y están bien usados.
- Arreglo sugerido: «Borrar» para lo que desaparece, «Quitar» para sacar de una lista sin borrar. Esfuerzo: S.

### FCON-13 — Mayúsculas y puntuación desparejas
- Gravedad: Bajo
- Archivos: «Nota de Crédito» / «Nota de crédito» y «Consumidor Final» / «Consumidor final» (tabla). Títulos de `Aviso`: 113 con punto final y 5 sin (`titulo="Impreso"`, `"En cola"`, `"Con todo apagado"`, `"Sale la Nota de Crédito C"`). Títulos de `EstadoVacio`: 27 con punto y 10 sin («No hay fotos para revisar», «No encontramos ese proveedor», «Elegí un cliente de la lista»). `PanelBusqueda.svelte:158`: «No hay resultados» sin punto.
- Arreglo sugerido: frases con punto; «Nota de Crédito» y «Consumidor Final» con mayúscula (así las llama ARCA y el documento maestro). Esfuerzo: S.

### FCON-14 — Kilos con tres decimales en unas pantallas y sin ceros en otras; unidades de tres formas
- Gravedad: Bajo
- Archivos: ver la tabla. En la caja y en el stock «1,500 kg»; en mermas, reposición, boletas, proveedores y rentabilidad «1,5 kg». `lib/mermasVista.ts:40` dice que lo hace «como en la lámina», así que la diferencia puede venir del lienzo.
- Arreglo sugerido: que el Dueño elija una y dejar un solo formateador de cantidad en `lib/dinero.ts`. Esfuerzo: S.

### FCON-15 — La diferencia de un lote se muestra con signo; la del cierre, con palabras
- Gravedad: Bajo
- Archivos: `views/LotesTarjeta.svelte:157` muestra «-$200»; la ficha del mismo lote, `cobros/FichaLote.svelte:153`, «Faltante $200»; el cierre del turno, «Faltan $200» (`lib/cierre.ts:45`). `lib/cierre.ts` tiene las dos funciones, una al lado de la otra.
- Arreglo sugerido: una sola función y la misma palabra en la tabla, la ficha y el cierre. Esfuerzo: S.

### FCON-16 — Dos botones «Dar de baja» de confirmación con distinto color
- Gravedad: Bajo
- Archivos: `productos/FormProducto.svelte:723` (rojo de borde) contra `productos/FichaGenerico.svelte:207` y `configuracion/UsuarioBaja.svelte:57` (rojo lleno).
- Regla: `SISTEMA.md:102` y `base/Boton.svelte:3` («lo irreversible confirma con `peligro-lleno`»). Dar de baja se puede deshacer («Reactivar»), así que cualquiera de los dos colores se puede defender, pero tiene que ser el mismo.
- Esfuerzo: S

## 4. Revisado y bien

- **Botones, ventanas, avisos, pestañas, paneles:** piezas de `components/base/` en casi todo (`Boton` 218 archivos, `Ventana` 103, `Aviso` 161, `Panel` 75). Ningún modal propio.
- **Piezas de `components/marco/`:** `MenuPrincipal` y `PestanasCobros` son las únicas; las tres pantallas de Cobros usan el mismo título «Cobros» y las mismas pestañas (`CobrosRecibidos.svelte:361`, `Conciliacion.svelte:196`, `LotesTarjeta.svelte:90`).
- **Tokens de `@theme`:** sin colores de Tailwind ni hex sueltos fuera de 3 casos aislados y de las vistas previas de etiquetas y carteles (que imitan papel: `border-black`, `text-black`, bien). Sin sombras ni desenfoques. Sin `text-sm`/`text-lg` fuera de las pantallas de prueba.
- **Restos de «Mostrador» y «Almacén»:** ninguna clase ni token con esos nombres. Quedan `caja/ErrorCarga` (FCON-03), la escala `.caja` (FCON-07) y `VistaDiferida.svelte` (dos medidas en `em`, se ve solo si falla la carga de una pantalla).
- **Formato de plata:** un solo formateador, `$1.250,50`, sin `,00`; ningún `toFixed` ni `toLocaleString` para importes; ninguna cuenta con decimales para mostrar plata. Salvo el signo (FCON-02).
- **Miles en cantidades:** `toLocaleString('es-AR')` o `conMiles`, las dos dan «1.234».
- **Zona horaria:** todos los formateadores fijan `America/Argentina/Buenos_Aires` y 24 horas (comprobado con Node: `hour12:false` y `hourCycle:'h23'` dan «00:05»).
- **Voseo:** sin tuteo ni «usted». Las coincidencias de «Usa», «Vuelve», «Prueba» son tercera persona o sustantivos.
- **Jerga e inglés:** no encontré «error 500», «timeout», «token», «servidor», «null» ni palabras en inglés en textos visibles. El error genérico es uno solo (`lib/api.ts:5`).
- **«Probá de nuevo.»:** 55 veces igual; «Reintentá.» solo en cobros, con «no se cobra dos veces».
- **Cobro / pago, ticket / venta:** usados con sentido fijo.
- **«del Dueño»:** siempre con mayúscula (82 de 82).
- **Orden y color del botón principal:** siempre último; un solo principal por pie salvo los pies que cambian según el paso (`ModalDeclaracion`, `ModalCobroCC`, `ModalEspera`), que muestran uno por vez.
- **Esc:** una sola regla en `base/Ventana.svelte:114` para Gestión; las que lo apagan (`ModalCobroCC`, `ModalCliente`, `RecuperarCopia`) lo hacen a propósito y lo atienden ellas.
- **Foco:** regla global única (`app.css:143-156`); `sin-aro` solo en campos con recuadro propio. Foco inicial en «Volver» en las confirmaciones peligrosas.
- **Íconos sin texto:** todos los `Boton soloIcono` llevan `nombre`.
- **Títulos y regiones:** `h1` desde `EncabezadoPantalla`, `h2` desde `Panel` y `Ventana`, `main` en Gestión y en la caja.
- **Sin plegables:** no encontré `<details>` ni «Más datos».

## 5. Sospechas sin comprobar

- **S-1.** Tres de los PIN armados a mano no deshacen la ráfaga del lector: `productos/FichaGenerico.svelte:188`, `ofertas/FichaOferta.svelte:801`, `clientes/ModalCliente.svelte:239` (no usan `crearGuardaRafaga`; `PinEnVentana` sí). Si con el foco en ese campo se escanea un producto, los números entrarían como PIN y el Enter final podría mandarlo, contando un intento fallido. No lo probé en el navegador ni revisé si el marco de Gestión corta la ráfaga antes.
- **S-2.** `views/Hoy.svelte:450`: si la ganancia del día es negativa, la tarjeta diría «-$1.200» sin palabra ni color. No comprobé si el backend puede mandar un negativo.
- **S-3.** Con un `pos.densidad = grande` guardado de antes en la PC del local, el texto sin tamaño de Gestión pasaría a 20 px (FCON-07). No sé si ese valor quedó guardado en alguna máquina.
- **S-4.** Los 63 `<button>` a mano no pasan por `Boton`, así que no muestran su tecla con Alt ni comparten el estado deshabilitado. No revisé uno por uno si alguno tiene atajo.

## 6. Para otros

- **Teclado:** `config/atajos.json` repite `F6` (`reimprimir_cierres` y `billete_2000`) y `Alt+1…5` (`panel_pestana_N` y `medio_*`). Parecen contextos distintos (caja y cobro); que lo confirme quien audita `frontend/src/teclado/`.
- **Código muerto:** `lib/cierre.ts:9` `TXT_CERRAR_CAJA` («¿Cerrar la caja? Después hay que abrirla con F.») no se usa en ningún lado. `lib/densidad.ts` `guardarDensidad` tampoco se llama desde la interfaz.
- **Fidelidad al lienzo:** revisar contra las láminas si «1,5 kg» (mermas) y «1,500 kg» (caja) están dibujados así, y si el error de carga de Tickets en espera tiene lámina.
- **Pruebas:** si se unifica el signo menos (FCON-02), hay vectores compartidos con Go en `testdata/dinero/formato.json`.
- **Pantallas de prueba:** `views/PruebaTeclas.svelte` y `views/PruebaRam.svelte` usan colores y tamaños de Tailwind por defecto y se abren también en producción (`App.svelte:140-153`, rutas `#/prueba-ram` y `#/prueba-teclas`). Son herramientas de medición, no pantallas del Dueño.

## 7. No revisado

- **Nada en pantalla:** no se levantó la aplicación; no hay capturas ni medidas reales a 1366×768 y 1920×1080 (textos que se cortan, alturas, alineación).
- **Contraste** de cada par de colores: no se midió (los tokens son los del lienzo, que dice tenerlo verificado).
- **Los textos que vienen del backend** (mensajes de error de la API): no son de este tema.
- **El contenido de cada ventana contra su lámina:** lo hace el agente de fidelidad.
- **`views/MuestraBase.svelte`:** es la muestra de las piezas, solo en desarrollo.
- **Uno por uno los 63 `<button>` y las 37 `<table>` a mano:** se contaron y se leyó una muestra, no todos.
- **Las reglas del skill `web-design-guidelines`** que piden mirar la página andando (animaciones, desplazamiento, tamaños táctiles): no aplican o no se podían comprobar sin levantarla.
