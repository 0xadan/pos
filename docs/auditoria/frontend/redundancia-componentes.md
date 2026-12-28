# Auditoría del frontend — redundancia y reutilización de componentes y de lógica

- Fecha: 2026-12-26. Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- Alcance: `frontend/src/` (`components`, `views`, `stores`, `lib`). Solo el **código repetido**; la consistencia visual y de textos la mira otro agente.
- Método: solo lectura. Inventario con `wc` y `grep`; búsqueda de nombres de función definidos en más de un archivo; comparación de archivos por líneas idénticas (≥ 30 caracteres, sin `import` ni comentarios); conteo de exportados sin uso por palabra entera en todo `src/`. No se levantó la aplicación ni se corrió ninguna suite. Skills leídos: `frontend-svelte`, `impeccable`.
- Todas las rutas son relativas a `frontend/src/`.

## 1. Veredicto

La base visual está bien adoptada: casi no hay botones, campos ni ventanas hechos a mano (779 `<Boton>` contra 72 `<button>`; 69 archivos usan `Ventana` y ninguno arma su propio velo). La redundancia no está en las piezas chicas sino **un escalón más arriba**: ayudantes de `lib/` copiados archivo por archivo, y lógica de ventana (PIN, importe, foco, lector, carga) repetida dentro de cada modal.

No encontré ningún error de caja causado por la duplicación. Sí encontré copias que **ya se separaron entre sí** (mismo nombre, resultado distinto), que es el riesgo real de dejarlo así.

| Gravedad | Cantidad |
|---|---|
| Crítico | 0 |
| Alto | 0 |
| Medio | 5 (FRED-01, 03, 05, 06, 12) |
| Bajo | 16 |

Ahorro estimado si se hace todo: entre 2.500 y 3.200 líneas sobre 60.386 de `.svelte` y 34.487 de `lib/`, y sobre todo un solo lugar para tocar en vez de 15 a 60.

## 2. Inventario medido

| Carpeta | Archivos (sin pruebas) | Líneas |
|---|---|---|
| `components/` (raíz) | 39 | 10.622 |
| `components/productos` (+ importador) | 46 | 8.120 |
| `components/compras` (+ agenda, reposición) | 50 | 7.889 |
| `components/configuracion` | 46 | 6.640 |
| `components/caja` | 23 | 2.420 |
| `components/base` | 37 | 2.120 |
| `components/etiquetas` | 11 | 1.904 |
| `components/clientes` | 10 | 1.843 |
| `components/ofertas` | 9 | 1.794 |
| `components/carteles` (+ moldes, sin letras) | 17 | 1.682 |
| `components/cobro` | 25 | 1.512 |
| resto de `components/` (21 carpetas) | 83 | 7.601 |
| `views/` | 20 | 7.300 |
| `stores/` | 50 | 7.289 |
| `lib/` | 241 (53 son `*Api.ts`) | 34.487 |

- Componentes `.svelte`: 392, 60.386 líneas. `Modal*.svelte`: **67** (no 40), 14.844 líneas.
- Archivos de más de 600 líneas: `views/CajaPC.svelte` 1.902, `components/ModalCobro.svelte` 1.667, `components/ModalCobroCC.svelte` 1.052, `components/compras/FormCompra.svelte` 905, `components/ofertas/FichaOferta.svelte` 839, `components/ModalDeclaracion.svelte` 790, `components/productos/FormProducto.svelte` 772, `components/ModalConsultarVentas.svelte` 717, `views/Hoy.svelte` 657, `views/CobrosRecibidos.svelte` 642, `components/etiquetas/PestanaEtiquetas.svelte` 630. En `lib/`: `clientesApi.ts` 937, `ticket.ts` 889, `cobro.ts` 652, `productosApi.ts` 607.
- Uso de la base (archivos que importan cada pieza): `Boton` 219, `Aviso` 159, `Icono` 118, `Ventana` 103, `Campo` 80, `Panel` 74, `ListaElegir` 50, `Estado` 41, `EstadoVacio` 39, `FilaBotones` 38, `Casilla` 30, `Buscador` 26, `Tabla` 24, `EncabezadoPantalla` 19, `Circulos` 17, `PinEnVentana` 14, `CampoPin` 14, `Pestanas` 9, `EtiquetaRubro` 7, `Llave` 4, `ItemLista` 4, `Tecla` 4, `Lista` 3, `BloqueFicha` 3, `TarjetaNumero` 3, `Menu` 3, `VentanaPin` 3, `EtiquetaModo` 1, `CampoCodigo` 0, `Contador` 0.

## 3. Hallazgos

Ordenados por lo que más código ahorra con menos riesgo. En todos, la «regla que rompe» es la misma: `CLAUDE.md` › Interfaz gráfica («mantener separada la capa visual de la lógica») y el skill `frontend-svelte` («lógica en TypeScript puro, fuera de los componentes»); no se repite en cada uno. «Comprobado» dice cómo se midió.

### FRED-01 — Los validadores de respuesta de la API están copiados en 31 archivos, con diferencias entre copias
- Gravedad: Medio (por las diferencias; el resto es prolijidad).
- Archivos: 156 definiciones privadas en `lib/`: `entero` ×28, `invalido` ×27 (+ `invalida` ×4), `texto` ×22, `lista` ×12, `enteroONulo` ×12, `textoONulo` ×10, `objeto` ×10 + `obj` ×9, `exigirId` ×10, `booleano` ×7 + `logico` ×4. Ejemplos: `lib/comprasApi.ts:121-147`, `lib/ofertasApi.ts:129-160`, `lib/cajaApi.ts:183-216`, `lib/productosApi.ts:230-270`, `lib/clientesApi.ts:427`, `lib/reposicionApi.ts:154-195`, `lib/listasApi.ts:152-200`, `lib/boletaApi.ts:98-135`, `lib/agendaApi.ts:126-160`, `lib/combosApi.ts:99-130`.
- Comprobado (grep de las definiciones y de sus cuerpos). Las copias no son iguales:
  - `invalido()` arma el error con estado **200** en 27 archivos y con **0** en 4 (`lib/cajaApi.ts:184`, entre otros). El estado 0 es el que el resto del código lee como «sin conexión».
  - `enteroONulo`: 7 copias aceptan `undefined` (`lib/ofertasApi.ts:143`) y 3 no (`lib/comprasApi.ts:145`): el mismo campo ausente pasa en un cliente y rompe en otro.
  - `texto`: 2 copias rechazan el vacío (`lib/cajaApi.ts:198`), 12 lo aceptan, y 2 devuelven `''` o `null` en vez de fallar.
  - `entero`: 3 copias llaman `invalido()` **sin `throw`** (depende de que la función tire sola), 1 devuelve 0 en silencio.
  - `exigirId`: 10 copias; 7 con el mismo texto, 3 con otro (`lib/pendientesApi.ts:239`, `lib/clientesApi.ts:583`, `lib/comprobantesApi.ts:109`).
- Pieza común: `lib/respuesta.ts` con `invalido()`, `objeto`, `lista`, `entero(v, minimo?)`, `texto(v, {vacio?})`, `booleano`, `opcional(fn)` (para los `…ONulo`), `exigirId(n, mensaje?)`. La usan los 31 `*Api.ts` y `lib/cobrosRecibidos.ts`, `cierreCobros.ts`, `cobrosFacturacion.ts`, `visor.ts`, `ean.ts`, `proveedores.ts`.
- Ahorro: unas 600 líneas. Esfuerzo: M (mecánico, archivo por archivo). Riesgo: bajo si cada archivo conserva su variante con el parámetro (`opcional` acepta o no `undefined`); cada `*Api.ts` ya tiene su prueba.

### FRED-02 — «Mensaje del error» escrito 34 veces y la comparación `sin_conexion` 86 veces
- Gravedad: Bajo.
- Archivos: `function mensajeError|mensajeDe|mensaje|textoError(e: unknown)` en 34 lugares; la línea `if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message` aparece idéntica en 28 archivos. Ejemplos: `components/ModalDevolucion.svelte:165`, `ModalSenaEnvase.svelte:105`, `ModalMovimientoCaja.svelte:72`, `ModalCierreX.svelte:35`, `ModalDeclaracion.svelte:160`, `ModalConsultarVentas.svelte:148`, `components/productos/ListaProductos.svelte:130`, `FormProducto.svelte:207`, `components/ofertas/FichaOferta.svelte:150`, `components/etiquetas/PestanaEtiquetas.svelte:137`, `components/base/VentanaPin.svelte:103`, `views/Productos.svelte:170`, `stores/busqueda.svelte.ts:44`, `stores/impresora.svelte.ts:33`, `stores/cobrosRecibidos.svelte.ts:76`, `stores/facturacionPendiente.svelte.ts:16`, `lib/cambiarCodigo.ts:15`, `lib/movimientosStock.svelte.ts:57`.
- Ya hay **tres** versiones compartidas que no se usan fuera de su carpeta: `components/compras/errores.ts:3`, `components/clientes/errores.ts:3` (idénticas entre sí) y `components/configuracion/comun.ts:36` (`mensajeDe`, sin el caso `sin_conexion`).
- Comprobado: `lib/api.ts:96` y `:151` ya ponen `MENSAJE_SIN_CONEXION` como mensaje del error, así que la comparación es redundante salvo en `lib/descarga.ts:24`, que tira `sin_conexion` con el texto genérico (ahí está la única diferencia real).
- Pieza común: `mensajeError(e, extra?)` exportada desde `lib/api.ts`; borrar las tres `errores.ts`/`comun.ts` y las 31 copias locales. Las dos que agregan `ErrorNoGuardado` (`ModalMovimientoCaja.svelte:74`, `ModalPagoProveedor.svelte:157`) pasan su caso por `extra`.
- Ahorro: unas 150 líneas en 67 archivos. Esfuerzo: S. Riesgo: bajo.

### FRED-03 — Fechas: 64 formateadores `Intl` en 50 archivos y `fechaCorta` con cuatro resultados distintos
- Gravedad: Medio (el mismo nombre da formatos distintos).
- Archivos: la zona `'America/Argentina/Buenos_Aires'` está escrita 67 veces en 52 archivos, y hay 12 constantes `ZONA` locales (`lib/ventasLista.ts:131`, `colaCarteles.ts:30`, `backupDrive.ts:45`, `productosVista.ts:6`, `cobrosRecibidosVista.ts:104`, `comisiones.ts:94`, `notasTurno.ts:8`, `cartelesTextos.ts:7`, `components/configuracion/CuitFicha.svelte:100`, `Usuarios.svelte:54`, `CuentaFicha.svelte:125`, `components/etiquetas/PestanaCarteles.svelte:85`). `lib/fecha.ts` existe y solo exporta 3 cosas.
- Comprobado (lectura de cada cuerpo):
  - `fechaCorta` ×6: `lib/proveedorFicha.ts:40` → «19/12/26»; `components/compras/fecha.ts:14` y `lib/comisiones.ts:106` → «19/12/2026»; `lib/cartelesTextos.ts:51` → «19/12/26»; `lib/auditoriaVista.ts:139` → «19/12 14:30»; `components/ModalInformeVentas.svelte:154` → «19/12».
  - `diaMes` ×5, cada una con otra técnica: `lib/fichaProductoVista.ts:121`, `lib/clientesVista.ts:397`, `lib/ofertasVista.ts:24`, `lib/reposicionVista.ts:135`, `components/compras/ListasCorredores.svelte:78`.
  - «hora en Buenos Aires» ×15 con el mismo `Intl` de hora y minuto: `lib/ventasLista.ts:132`, `operador.ts:16`, `asistente.ts:211`, `backupDrive.ts:46`, `pendientes.ts:170`, `ticketEsperando.ts:6`, `cobroQR.ts:332`, `components/ModalReimprimirCierre.svelte:35`, `ModalDeclaracion.svelte:67`, `components/salud/ModalResumen.svelte:74`, `components/caja/CajaTicket.svelte:72`, `CajaResumenTurno.svelte:9`, `components/cobrocc/EsperaTransferenciaCC.svelte:24`, `views/Hoy.svelte:352`, `components/compras/LeerBoleta.svelte:135`.
  - `formatoHoraBA` + `horaBA` copiado entero en tres: `views/CobrosRecibidos.svelte:76`, `components/PanelCobrosRecibidos.svelte:64`, `components/cobros/FilaCobroRecibido.svelte:36`.
  - «hoy la hora, otro día la fecha»: `components/configuracion/LocalYEquipos.svelte:104`, `Usuarios.svelte:59`, `lib/backupDrive.ts:46`.
  - «día de hoy en AR» ×9 con `en-CA`: `lib/periodo.ts:20`, `asistente.ts:212`, `productosVista.ts:83`, `ventasLista.ts:133`, `modalesDinero.ts:100`, `components/compras/fecha.ts:1`, `components/consultar/TablaVentas.svelte:26`, `components/ModalReimprimirCierre.svelte:36`, `lib/clientesVista.ts:325`.
- Pieza común: ampliar `lib/fecha.ts` con `ZONA_AR`, `hoyAR()`, `diaAR(iso)` (AAAA-MM-DD), `horaAR(iso)`, `diaMes(iso)`, `fechaCorta(iso, {anio: 2|4})`, `fechaHora(iso)`, `horaOFecha(iso, hoy)`, `nombreMes(mes)`. Los 50 archivos pasan a importar de ahí.
- Ahorro: unas 200 líneas. Esfuerzo: M. Riesgo: bajo-medio: hay que respetar el formato que hoy muestra cada pantalla (las pruebas de `*Vista.test.ts` lo fijan) y decidir con el Dueño si el año va con 2 o 4 cifras.

### FRED-04 — Números: el separador de miles a mano en 16 lugares y el porcentaje desde puntos básicos en 10
- Gravedad: Bajo.
- Archivos: la misma expresión regular de miles en `lib/dinero.ts:55`, `montoEntrada.ts:34`, `ventasLista.ts:123`, `combos.ts:17`, `stock.ts:27`, `productosVista.ts:9`, `formProducto.ts:153`, `cobrosRecibidosVista.ts:48`, `cobroQR.ts:559`, `atajosValores.ts:73`, `rentabilidad.ts:63`, `pendientes.ts:137`, `clientesVista.ts:411`, `components/clientes/ModalCliente.svelte:87`, `components/productos/ModalAjustarStock.svelte:46`; y `n.toLocaleString('es-AR')` como `num` local en `components/productos/ListaProductos.svelte:113`, `SugerenciasCategorias.svelte:29`, `FotosInternet.svelte:39`, `importador/Importador.svelte:47`.
- Porcentaje a texto: `lib/rentabilidad.ts:32` y `:102`, `recargosCuotas.ts:19`, `topeVista.ts:31`, `cartelesTextos.ts:77`, `ofertasVista.ts:80`, `comisiones.ts:33`, `listaVista.ts:120`, `components/compras/AlertasCosto.svelte:65`, `components/compras/FormCompra.svelte:578`. Texto a puntos básicos: `lib/dinero.ts:222` y `:231`, `aumento.ts:58`, `costoImpuestos.ts:66`, `impuestosCompra.ts:107`, `formProducto.ts:53`, `ofertasVista.ts:141`. `pbAEntrada` está dos veces (`lib/formProducto.ts:61`, `lib/ofertasVista.ts:151`).
- `textoCantidad` ×5 con resultados distintos para la misma cantidad (`lib/devolucionCantidades.ts:107`, `mermasVista.ts:39` «3,2 kg» / «2 u.», `rentabilidad.ts:58`, `reposicionVista.ts:16` «800 g», `grupoPrecio.ts:42` que es otra cosa).
- CUIT con guiones dos veces: `lib/clientesVista.ts:412`, `lib/conciliacionVista.ts:56`.
- Pieza común: en `lib/dinero.ts`, `miles(n)`, `textoPb(pb, {decimales, signo})`, `cantidadTexto(milesimas, {pesable, gramos?})`; `cuitConGuiones` queda solo en un archivo.
- Ahorro: unas 120 líneas. Esfuerzo: S-M. Riesgo: bajo (texto de pantalla; no decide importes).

### FRED-05 — Pedir el PIN del Dueño: cuatro caminos y diez ventanas que lo resuelven a mano
- Gravedad: Medio (es RN-21; cada copia es un lugar donde puede fallar distinto).
- Lo que existe: `components/base/VentanaPin.svelte` (218) con `stores/ventanaPin.svelte.ts` (117) y `lib/ventanaPin.ts` (125); `components/configuracion/ModalPIN.svelte` (152) con `lib/pinGestion.ts` (56); `components/cobros/VentanaConPin.svelte` (143); `components/base/PinEnVentana.svelte` (94) con `components/pendientes/pinInline.svelte.ts` (68, `crearPinInline`).
- `crearPinInline` es la pieza correcta (oculta el campo con el Dueño verificado, lo muestra si el backend contesta `pin_requerido`, limpia y bloquea) y la usan solo 5: `components/pendientes/ModalMotivoPendiente.svelte`, `ModalConflictoArca.svelte`, `ModalReceptorReenvio.svelte`, `components/clientes/ModalCorregirDeuda.svelte`, `ModalAnularCobro.svelte`.
- Comprobado: `const sinPin = $derived(pinDirecto(operador.operador))` más su propio manejo de `pin_requerido`/`pin_bloqueado` en `components/ModalDevolucion.svelte:96` y `:240`, `ModalAjuste.svelte:73` y `:236-237`, `components/configuracion/RecuperarCopia.svelte:34`, `FraseModal.svelte:36` y `:69`, `ConexionMP.svelte:91` y `:111`, `UsuarioCambioPin.svelte:38`, `UsuarioAlta.svelte:40`, `components/cobro/DevolucionesPartes.svelte:28`, `components/consultar/VentanaNotaCreditoVenta.svelte:63`, `VentanaFacturaDeNuevo.svelte:42`, `components/ofertas/FichaOferta.svelte:106`, `components/productos/FichaGenerico.svelte:52` y `:112`, `components/cobros/VentanaConPin.svelte:47`.
- Además `ModalCorregirDeuda.svelte:72-103` y `ModalAnularCobro.svelte:95-140` repiten el mismo final (clave de solicitud nueva, `incierto`, `CAMBIO_LA_CUENTA`, releer).
- Pieza común: mover `crearPinInline` a `lib/pinEnVentana.svelte.ts` y hacer que `PinEnVentana` lo reciba (`pin={crearPinInline()}`); `VentanaConPin` pasa a usarlo por dentro. Las 10 ventanas de arriba cambian su manejo a mano por `pin.enviar(accion)`.
- Ahorro: unas 250 líneas. Esfuerzo: M-L. Riesgo: **medio-alto** (PIN y auditoría): de a una ventana, cada una con su spec de e2e (`devoluciones`, `nota-credito`, `factura-de-nuevo-pago`, `cuentas-mp`, `backup-*`).

### FRED-06 — Campo de importe: tres maneras de hacerlo y el manejador copiado en 17 archivos
- Gravedad: Medio (es la entrada de plata).
- Maneras: (a) estilo caja, `entradaDesdeTexto` + `formatearEntrada(...).replace('$', '')` cableado a mano; (b) estilo ficha, `components/productos/CampoConUnidad.svelte:39-60` y `components/ofertas/CampoOferta.svelte:24-40`, que repiten `editando`/`visible`/`alEnfocar`/`puntero` (el segundo lo dice: «como `CampoConUnidad`»); (c) la propiedad `importe` de `components/base/Campo.svelte:27-31`, que solo usan 10.
- Comprobado: `entradaDesdeTexto(` en 17 componentes; `alEscribirMonto` idéntica en `components/ModalMovimientoCaja.svelte:91`, `ModalSenaEnvase.svelte:127`, `ModalPagoProveedor.svelte:243`, `components/compras/agenda/ModalPagoNuevo.svelte:55`; `const mostrar = (e) => formatearEntrada(e).replace('$','')` en `ModalGenericoImporte.svelte:90`, `ModalSenaEnvase.svelte:120`, `components/consultar/VentanaNotaCreditoVenta.svelte:100`, `components/clientes/ModalCorregirDeuda.svelte:64`, `components/cobros/FichaLote.svelte:54`; `parsearCentavos(` en 21 componentes.
- Pieza común: `base/CampoImporte.svelte` sobre `Campo` — `rotulo`, `bind:entrada` (texto canónico), `centavos` (solo lectura, ya parseado), `tamano`, `error`, `guarda?` (la de ráfaga del lector), `modo?: 'caja' | 'ficha'` (reescribe mientras se teclea, o muestra miles solo fuera del foco). La usan los 17 de (a) y reemplaza a `CampoOferta` y al modo importe de `CampoConUnidad`.
- Ahorro: unas 300 líneas. Esfuerzo: L. Riesgo: **alto**: cursor, coma del teclado numérico y ráfaga del lector. Primero los modales de movimientos (retiro, ingreso, seña, pago a proveedor), que son los más parecidos; `ModalCobro` y `ModalPesable`, al final o nunca.

### FRED-07 — El lector en Gestión: el mismo bloque de instalación en 13 vistas y una cadena de métodos de 4 niveles
- Gravedad: Bajo.
- Comprobado: `instalarLector({ umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS, … })` con `if (teclado.estado.config === null) void teclado.cargar()` y el aviso `avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }` en `views/Informes.svelte:42-58`, `LotesTarjeta.svelte:75-85`, `Compras.svelte:108-116`, `FacturacionPendiente`, `CobrosRecibidos`, `Ofertas`, `Clientes`, `Etiquetas`, `Conciliacion`, `Asistente`, `Configuracion`, `Productos` y `CajaPC`.
- Para llevar la lectura al campo correcto, cada nivel reexporta lo del hijo: `views/Compras.svelte:87-106` → `components/compras/reposicion/Reposicion.svelte:28-36` → `PedidosPantalla.svelte:47-55` → `PedidoPantalla.svelte:36-44` → `PedidoBorrador.svelte:197-204`. `recibirLectura` está definida en 16 componentes; `altaAbierta` y `recibirLecturaAlta` en 4; `modalAbierto` y `borradorAbierto` en 5.
- Pieza común: (1) `teclado/lectorGestion.svelte.ts` → `usarLectorGestion({ alLeer? })` que instala, carga la configuración y devuelve `aviso`; (2) un registro `destinoLector` (pila): el campo que acepta lecturas se anota al montarse (`registrarDestino(fn)`) y la vista le entrega la lectura al de arriba; sin destino, suena el error.
- Ahorro: unas 180 líneas y 12 métodos exportados solo para pasar el dato. Esfuerzo: (1) S, (2) M. Riesgo: (1) bajo; (2) medio (RN-15: qué modal recibe y cuál ignora): hace falta que `destinoLectura` (`lib/…`) siga decidiendo y que las specs de compras y reposición pasen.

### FRED-08 — «Cargar, cargando, error» y la guarda de respuesta vieja, escritas a mano en 20 componentes
- Gravedad: Bajo.
- Comprobado: 20 archivos tienen `let cargando = $state` + `let error = $state` + `async function cargar()`; `const mia = ++consulta` y `if (mia === consulta)` en 15 (`components/compras/Proveedores.svelte:48-56`, `ListasCorredores.svelte:127-141`, `FormCompra.svelte:301-319`, `ModalElegirProducto.svelte:50-63`, `DetalleCompra.svelte:141`, `reposicion/PedidosLista.svelte:36-47`, `ReposicionLista.svelte:109-126`, `PedidoEnviado.svelte:57`, `agenda/PagosCerrados.svelte:62-74`, `components/clientes/ClientesPantalla.svelte:80-93`, `components/ofertas/BuscarProductoOferta.svelte:31-50`, `components/productos/ElegirProductoModelo.svelte:24-38`…). `lib/vigencia.ts` (`crearVigencia`) existe y la usan solo 6.
- En `stores/`: cuatro stores iguales de «lista que se recarga sin avisar el error»: `stores/esperasCuenta.svelte.ts:11`, `cobrosCuenta.svelte.ts:15`, `ofertasAlertas.svelte.ts:11`, `pagosAvisos.svelte.ts:12`.
- La espera de escritura de un buscador, a mano en 7: `components/productos/ListaGruposPrecio.svelte:72` (200 ms), `ModalElegirGrupo.svelte:54` (200), `FichaGrupoPrecio.svelte:168` (250), `ModalGrupoNuevo.svelte:78` (250), `components/compras/ModalElegirProducto.svelte:73` (250), `ListasCorredores.svelte:148`, `components/ofertas/BuscarProductoOferta.svelte:71` (250).
- Pieza común: `lib/carga.svelte.ts` → `crearCarga(pedir, { alError? })` con `datos`, `cargando`, `error`, `recargar()` y la vigencia adentro; `conDemora(fn, ms)` en `lib/`. Los cuatro stores pasan a `crearCarga` sin `error`.
- Ahorro: unas 250 líneas. Esfuerzo: M. Riesgo: bajo-medio (cada pantalla decide qué muestra al fallar; no forzar los casos con dos pedidos encadenados como `Proveedores.svelte:48-63`).

### FRED-09 — Buscar y elegir un producto: siete buscadores distintos, con dos motores de búsqueda
- Gravedad: Bajo (la diferencia de motor va en «Para otros»).
- Archivos: `components/compras/ModalElegirProducto.svelte:50-73`, `components/compras/reposicion/BuscarProducto.svelte:32-58`, `components/ofertas/BuscarProductoOferta.svelte:31-95`, `components/productos/ElegirProductoModelo.svelte:24-38`, `components/productos/ModalGrupoNuevo.svelte:60-87`, `components/productos/FichaGrupoPrecio.svelte:150-180`, `components/compras/FormCompra.svelte:301-320`. Todos: texto, contador de vigencia, lista de resultados, «con uno solo, elegirlo», `recibirLectura`.
- Comprobado: cuatro piden `productosApi.listar({ texto })` (coincidencia literal) y dos `listar({ buscar, tipo: 'NORMAL' })` (la búsqueda tolerante de RF-87); los topes de resultados son 8, 8, 20 y sin tope.
- Pieza común: `components/productos/BuscarProducto.svelte` — `productosApi`, `onElegir(p)`, `filtro?(p)`, `tipo?`, `tope?`, `elegirUnico?`, `etiqueta`, `testid`, y `recibirLectura(codigo)`; adentro `Buscador` + `crearCarga` + `conDemora`. Los siete la usan.
- Ahorro: unas 300 líneas. Esfuerzo: M. Riesgo: medio (lector y foco en cada pantalla; specs de compras, ofertas, grupos y reposición).

### FRED-10 — Boleta y lista de corredor: dos familias paralelas
- Gravedad: Bajo.
- Comprobado por líneas idénticas: `components/compras/LeerBoleta.svelte` (600) y `SubirLista.svelte` (388) comparten 51 líneas y 11 funciones (`elegirArchivo`, `soltar`, `leer`, `tipoAviso`, `cargarUso`, `abrirEditar`, `listoEditar`, `altaAbierta`, `elegirProductoAbierto`, `recibirLectura`, `recibirLecturaAlta`); `ModalEditarLineaBoleta.svelte` (162) y `ModalEditarLineaLista.svelte` (103), 22 líneas (58 % de la menor); `RevisionBoleta.svelte` y `RevisionLista.svelte`, 19; `lib/boletaApi.ts` y `lib/listasApi.ts`, 26; `stores/boleta.svelte.ts` y `stores/lista.svelte.ts`, 12; `lib/boletaVista.ts` y `lib/listaVista.ts`, 11.
- Pieza común: `components/compras/ZonaLecturaIA.svelte` (recuadro punteado para soltar o elegir el archivo, proveedor, estado de la IA con `tipoAviso`, lista de lecturas) con `titulo`, `tipos`, `onArchivo`, `usoIA`, `error`; `ModalEditarLinea.svelte` con `conCantidad?` (la boleta la tiene, la lista no); `lib/lecturaIA.ts` con `tipoAviso(codigo)` y el mapeo común de línea leída.
- `elegirArchivo` además está en `components/productos/FotoProducto.svelte:158`, `SubirModeloEtiqueta.svelte:107`, `components/etiquetas/SubirModeloCartel.svelte:72`.
- Ahorro: unas 350 líneas. Esfuerzo: L. Riesgo: medio (dos flujos largos con e2e propia).

### FRED-11 — Modelos de etiqueta y de cartel: subir y listar hechos dos veces
- Gravedad: Bajo.
- Comprobado: `components/etiquetas/SubirModeloCartel.svelte` (177) y `components/productos/SubirModeloEtiqueta.svelte` (258) comparten 22 líneas: mismo estado (`archivo`, `svg`, `analisis`, `errorNombre`, `errorSvg`), mismas `elegirArchivo`, `validar`, `guardar`, `alTeclear`, mismos avisos. `ModelosCartelGrupo.svelte` y `ModelosEtiquetaGrupo.svelte`: mismas `cargar`, `recargar`, `restaurarTodos`, `avisar`, `usarSiempre`. `lib/modelosCartelApi.ts` y `lib/modelosEtiquetaApi.ts`: 9 líneas iguales.
- Pieza común: `SubirModelo.svelte` con `modelosApi` (interfaz común `validar`/`subir`), `tipo: 'etiqueta' | 'cartel'` y un snippet `probar` para la vista previa; `ModelosGrupo.svelte` con snippet de tarjeta.
- Ahorro: unas 200 líneas. Esfuerzo: M. Riesgo: bajo-medio (ADR 0077: la lista blanca del SVG no se toca, solo la ventana).

### FRED-12 — Tres sistemas de tabla y cinco encabezados distintos
- Gravedad: Medio (se ve: filas y encabezados con medidas distintas según quién la escribió; el detalle visual es del otro agente).
- Comprobado: `base/Tabla.svelte` la usan 16 archivos (17 usos); hay **38 `<table>` a mano en 27 archivos**; y `components/conciliacion/Rejilla.svelte` es una segunda tabla (grilla con `role="row"`) que usan 7, más 12 grillas `role="row" class="grid …"` sueltas en 9 archivos (`components/compras/ListasCorredores.svelte`, `RevisionLista.svelte`, `RevisionBoleta.svelte`, `components/cobros/TablaCobros.svelte`, `components/cobrocc/TablaQueSePaga.svelte`, `components/clientes/CuentaClientePanel.svelte`, `components/productos/HistorialPrecio.svelte`…).
- Encabezado a mano con cinco juegos de clases: `sobre-azul bg-azul text-minimo font-bold text-white` ×14 (`components/productos/AumentoMasivo.svelte:282`, `FichaGrupoPrecio.svelte:442`, `ModalGrupoNuevo.svelte:175`, `Genericos.svelte:58`, `RubrosCategorias.svelte:258` y `:337`, `importador/Importador.svelte:359`…`:507`, `components/sinonimos/Sinonimos.svelte:145`); `sobre-azul bg-azul text-minimo text-white` ×3 (`components/compras/agenda/Agenda.svelte:227`, `:251`, `reposicion/ReposicionLista.svelte:289`); `bg-azul text-left text-detalle text-white` ×4 (`components/configuracion/Usuarios.svelte:154` y `:232`, `Diagnostico.svelte:288`, `PreciosStock.svelte:250`); `sticky top-0 bg-azul text-white` (`Atajos.svelte:151`); y `sobre-azul` solo ×12. La envoltura `w-full table-fixed border-collapse text-control` está 17 veces.
- Pieza común: no hace falta una nueva. `base/Tabla` ya tiene columnas, snippet de celda, selección y vacío; le faltan `pie?` (snippet para la fila de totales), `grupo?` (fila de título de grupo) y `filaClase?`. Con eso entran las 27 y `Rejilla` se borra.
- Ahorro: unas 400 líneas. Esfuerzo: L (de a una carpeta: `productos` 12 tablas, `configuracion` 5, `conciliacion` 7, `compras` 6). Riesgo: medio (los `data-testid` de fila que usan las specs).

### FRED-13 — Ocho ventanitas de confirmación que son `ModalConfirmarSimple`
- Gravedad: Bajo.
- Comprobado (lectura completa): `components/ModalConfirmarSimple.svelte` (44; `titulo`, `texto`, `detalle`, `verbo`, `peligro`, `ocupado`) la usan 9. Hacen lo mismo con su propio archivo: `components/compras/reposicion/ModalDescartarPedido.svelte` (21), `ModalCerrarPedido.svelte` (33, dos modos), `components/compras/ModalBoletaRepetida.svelte` (22), `ModalListaRepetida.svelte` (23), `ModalNumeroRepetido.svelte` (26), `components/productos/ModalQuitarFoto.svelte` (20, con imagen). Y la confirmación propia de `components/configuracion/ModalPIN.svelte` (la propiedad `confirmar`).
- Pieza común: sumar a `ModalConfirmarSimple` un `children?` (para la foto o el renglón extra) y `testidVolver?`/`testidConfirmar?` (las specs usan `descartar-volver`, `boleta-repetida-guardar-igual`, etc.).
- Ahorro: unas 110 líneas y 6 archivos. Esfuerzo: S. Riesgo: bajo.

### FRED-14 — `EsperaQR` y `EsperaPoint` son el mismo componente
- Gravedad: Bajo.
- Comprobado: `components/EsperaQR.svelte` (103) y `components/EsperaPoint.svelte` (131) comparten el 79 % de las líneas: mismas propiedades, mismos 7 derivados (`botones`, `final`, `visual`, `reparto`, `pagado`, `comoBoton`, `mensaje`), mismo reloj, mismo `otroMedio`. Cambian: subtítulo, identificadores, `detalleBanda` (recargo), el recuadro de cuotas y `mensajeRedundante`. Ya comparten `cobro/MarcoEspera`, `EstadoEspera`, `MediosEspera` (eso está bien).
- En las dos, `totalCentavos` está declarada en el tipo y no se lee (`EsperaQR.svelte:30`, `EsperaPoint.svelte:36`): propiedad muerta.
- El reloj `setInterval(() => (ahora = Date.now()), 500)` está en 4 esperas (`EsperaQR.svelte:62`, `EsperaPoint.svelte:77`, `EsperaTransferencia.svelte:138`, `components/cobrocc/EsperaIntegradaCC.svelte:30`) y con 1 s en `components/compras/EsperaLectura.svelte:21` y `components/configuracion/BackupEsperando.svelte:77`.
- Pieza común: `components/cobro/EsperaCobro.svelte` con `medio: 'qr' | 'tarjeta'` y lo demás igual; `lib/reloj.svelte.ts` → `crearReloj(ms)`.
- Ahorro: unas 110 líneas. Esfuerzo: S. Riesgo: medio (es la pantalla de cobro: correr `cobro-qr`, `cobro-point`, `cobro-mixto-digital`).

### FRED-15 — Quince modales devuelven el foco a mano aunque `Ventana` ya lo hace
- Gravedad: Bajo.
- Comprobado: `const previo = document.activeElement instanceof HTMLElement ? … ` + `if (previo?.isConnected && document.activeElement === document.body) previo.focus()` en `components/ModalReimprimirCierre.svelte:89`, `ModalPagoProveedor.svelte:182`, `ModalAsignarCliente.svelte:119`, `ModalMovimientoCaja.svelte:78`, `ModalSenaEnvase.svelte:111`, `ModalCierreX.svelte:54`, `ModalConsultarVentas.svelte:501`, `ModalAjuste.svelte:138`, `ModalCobroCC.svelte:478`, `ModalDeclaracion.svelte:230`, `components/salud/ModalAvisos.svelte:117`, `ModalResumen.svelte:60`, `components/productos/ModalAjustarStock.svelte:71`, `components/caja/ModalOperador.svelte:79`, `components/base/VentanaPin.svelte:84`. `components/base/Ventana.svelte:93-110` hace lo mismo (guarda el anterior y lo restaura si el foco quedó en el aire).
- También `retenerFoco` ×6 (`components/ModalPesable.svelte:122`, `ModalConsultor.svelte:97`, `PanelBusqueda.svelte:104`, `ModalGenericoImporte.svelte:64`, `ModalEspera.svelte:119`, `ModalAsignarCliente.svelte:143`) y `onmousedown={(ev) => ev.preventDefault()}` en 15 archivos.
- Arreglo: sacar el bloque de los 14 modales que usan `Ventana` y dejar que lo haga ella; una acción `use:retenerFoco={campo}` en `lib/foco.ts`.
- Ahorro: unas 90 líneas. Esfuerzo: S. Riesgo: **medio**: la copia a mano restaura en el momento y `Ventana` espera un `tick`; en la caja el foco del campo de código es delicado. Probar con las specs de caja antes de sacar cada uno.

### FRED-16 — Renglón «rótulo — valor», caja de datos y línea de error: marcado copiado
- Gravedad: Bajo.
- Comprobado (atributo `class` idéntico): el renglón `flex h-7.5|min-h-7.5 items-center justify-between … border-b border-linea-renglon px-3|2.5` aparece 36 veces en 19 archivos (`components/productos/importador/Importador.svelte`, `components/configuracion/Diagnostico.svelte`, `components/compras/CompraDeBoleta.svelte`, `FormCompra.svelte`, `ExportarPLU.svelte`, `ModalFondoFijo.svelte`, `components/cierre/EfectivoCajon.svelte`…); la caja `rounded-control border border-linea text-control` (con o sin `m-0`, `shrink-0`, `overflow-hidden`) en 35 archivos; la línea de error `m-0 flex items-center gap-1 text-minimo|detalle font-semibold text-error` 24 veces en 21 archivos (`components/ModalAjuste.svelte`, `ModalEspera.svelte`, `ModalPesable.svelte`, `components/configuracion/UsuarioAlta.svelte`, `components/caja/ModalOperador.svelte`…).
- De 1.064 atributos `class` de 45 caracteres o más, 747 son distintos: la repetición literal es baja; estos tres grupos son los que valen la pena.
- Pieza común: `base/ListaDatos.svelte` + `base/Dato.svelte` (`rotulo`, `valor` o children, `fuerte?`) — `BloqueFicha` es el título del bloque, no el renglón—; `base/ErrorLinea.svelte` (`texto`, `id?`, `chico?`), o usar la propiedad `error` de `Campo` donde el error es de un campo.
- Ahorro: unas 150 líneas. Esfuerzo: M. Riesgo: bajo.

### FRED-17 — Tonos de estado: el mismo tipo definido cinco veces y traducido a mano
- Gravedad: Bajo.
- Comprobado: `'exito' | 'info' | 'aviso' | 'error' | 'neutra'` en `lib/backupDrive.ts:6` (`TonoBackup`), `lib/configuracionVista.ts:107`, `lib/conciliacionVista.ts:8`, `lib/agendaVista.ts:10` y, con `'gris'`, `lib/ventasLista.ts:63`; `NivelAviso` duplicado en `lib/saludApi.ts:6` y `lib/agendaApi.ts:10`. La base usa otras palabras (`listo`, `atencion`, `apagado`) y cada pantalla traduce: `components/conciliacion/TablaCuentas.svelte:12`, `TablaDevoluciones.svelte:13`, `components/compras/reposicion/ComparacionPedido.svelte:25`, `components/asistente/DatosUsados.svelte:22`, `components/compras/ListasCorredores.svelte:189`, `components/ofertas/CombosSugeridos.svelte:145`.
- Pieza común: que las `*Vista.ts` devuelvan directamente `TonoEstado` de `base/Estado.svelte` (moverlo a `components/base/tonos.ts`), y borrar los mapas.
- Ahorro: unas 40 líneas y cinco tipos. Esfuerzo: S. Riesgo: bajo (las pruebas de `*Vista.test.ts` comparan los nombres viejos: hay que actualizarlas).

### FRED-18 — Stores de espera de cobro de cuenta con el mismo esqueleto
- Gravedad: Bajo.
- Comprobado: `stores/esperaCC.svelte.ts` (136) y `stores/cobroIntegradoCC.svelte.ts` (154) comparten `detener`, `poner`, `consultar` cada 2 s, `con(accion)` (enviando, error, clave de solicitud que se conserva si quedó incierto) y `reanudar` (10 líneas idénticas, 24 % del menor). `stores/cobroQR.svelte.ts:23` tiene el mismo `poner`.
- Pieza común: `lib/sondeo.svelte.ts` → `crearSondeo({ ver, intervaloMs, sigue(e) })` y `crearEnvio({ alError })`.
- Ahorro: unas 80 líneas. Esfuerzo: M. Riesgo: **alto** (idempotencia de cobros, ADR 0102 y 0128). Solo si se toca ese código por otro motivo.

### FRED-19 — Código sin uso
- Gravedad: Bajo.
- Comprobado: para cada `export function|const|class` de `src/` (sin pruebas), conté la palabra entera en todo el código de producción, incluidos los `.svelte`. **164 exportados no los usa nadie** (ni su propio archivo); 117 siguen teniendo pruebas (son restos de pantallas rediseñadas) y 47 no tienen ni eso. Otros 246 están exportados y solo se usan dentro de su archivo. Verifiqué a mano 8 (`insigniaSaldo`, `tarjetasCuenta`, `textoComparacion`, `descargarPaquete`, `repartirCondiciones`, `gruposNavGestionPara`, `teclaModal`, y los 5 `CLASE_*`). Lista completa en el anexo.
- Los más claros: `components/configuracion/comun.ts:41-49` (`CLASE_SECCION`, `CLASE_TITULO`, `CLASE_CAMPO`, `CLASE_BOTON`, `CLASE_BOTON_SUAVE`: clases de botón y campo de antes de la base), `components/configuracion/flagsComun.ts:59` (`CASILLA`), `components/configuracion/foco.ts:6` y `:31`, `lib/informeVentasVista.ts:16-29` (tres funciones), `lib/cobro.ts:645` (`repartirCondiciones`), `lib/conciliacionApi.ts:276` (`descargarPaquete`), `lib/clientesVista.ts` (11 funciones de insignias y chips), `lib/configuracionVista.ts` (10), `lib/proveedoresVista.ts` (7), `lib/backupDrive.ts` (5).
- Componentes: ninguno sin importar. `base/CampoCodigo.svelte` (48) y `base/Contador.svelte` (16) solo los usa la muestra de desarrollo `views/MuestraBase.svelte`; la caja escribe su propio campo de código.
- Propiedades muertas: `totalCentavos` en `EsperaQR` y `EsperaPoint` (FRED-14).
- Arreglo: borrar los 47 sin pruebas; los 117 con pruebas, borrarlos junto con su prueba (bajan también el tiempo de Vitest). `CampoCodigo`: usarlo en la caja o sacarlo del `LEEME.md`.
- Ahorro: unas 900 líneas entre código y pruebas. Esfuerzo: S-M. Riesgo: bajo (`svelte-check` avisa si algo se usaba).

### FRED-20 — Archivos gigantes que mezclan varias cosas
- Gravedad: Bajo (mantenimiento; no es un error).
- Medido:
  - `views/CajaPC.svelte`: 1.902 líneas, 120 `import`, 35 `$state`, 33 `$derived`, **30 `$effect`**, 31 modales o ventanas en el marcado. Mezcla: ruteo de modales, lector (`:860`), venta cruzada (`:748-801`), pagos tardíos y cobros de cuenta (`:534-605`), notas, operador, y el mapa de teclas (`:1133-1185`).
  - `components/ModalCobro.svelte`: 1.667 líneas, 55 funciones, 72 `$derived`, 33 `$state`, 13 snippets. Mezcla: tramos y montos (`:494-552`, `:718-740`), devolución de partes de un mixto (`:340-467`), receptor fiscal y rubros (`:1098-1140`), elegir cuenta y negocio (`:1040-1190`), PIN (`:768`, `:1257`), envío (`:776-945`).
  - `components/ModalCobroCC.svelte`: 1.052 líneas, 43 `$state`.
  - `components/compras/FormCompra.svelte` 905 (buscador de producto propio, FRED-09), `components/ofertas/FichaOferta.svelte` 839, `components/ModalDeclaracion.svelte` 790, `components/productos/FormProducto.svelte` 772, `components/ModalConsultarVentas.svelte` 717.
- Propuesta (sin cambiar lo que se ve): de `ModalCobro`, sacar `cobro/DevolucionPartesMixto` (ya existe `cobro/DevolucionesPartes.svelte`: unificar), `cobro/ElegirCuenta` y `cobro/ReceptorYRubros` como componentes con su estado; de `CajaPC`, pasar los 30 `$effect` y el ruteo de modales a `stores/modalesCaja.svelte.ts` (que ya existe) y el bloque de venta cruzada a su store.
- Esfuerzo: L. Riesgo: **alto** (es la caja y el cobro). No lo haría antes de instalar; sí cuando haya que tocarlos por otra cosa, de a un bloque.

### FRED-21 — Detalles sueltos
- Gravedad: Bajo.
- `components/control/BotonesInforme.svelte:24-38` baja el CSV con `fetch` propio y arma el enlace a mano; `lib/descarga.ts` (`descargarArchivo`, `guardarArchivo`) y `components/descarga/BotonDescarga.svelte` ya lo hacen. Usar `BotonDescarga`. S, bajo.
- Copiar al portapapeles a mano en 5: `components/compras/reposicion/PedidoBorrador.svelte:212`, `PedidoEnviado.svelte:160`, `components/clientes/ModalEnviarSaldo.svelte:41`, `components/salud/ModalResumen.svelte:48`, `views/FacturacionPendiente.svelte:270`. Pieza: `lib/portapapeles.ts` → `copiar(texto): Promise<boolean>`. S, bajo.
- `crearAudioWeb()` se instancia en 51 archivos y `crearClienteProductos(api)` en 10 (`crearClienteCaja` 8, `crearClienteProveedores` 6…); además `productosApi` viaja como propiedad por 26 componentes. Pieza: `stores/clientes.ts` con una instancia por cliente (como ya hacen `stores/ofertasAlertas.svelte.ts:38` con `clienteOfertas` y `pagosAvisos.svelte.ts:41` con `clienteAgenda`) y un `audio` compartido. M, bajo; cuidar que las pruebas que inyectan un cliente falso sigan pudiendo.
- `crypto.randomUUID()` para la clave de solicitud en 12 archivos; ya existen `claveNueva()` en `lib/cobroCuentaPendiente.ts:56` y otra en `lib/stockApi.ts:69`. Una sola. S, bajo.

## 4. Orden sugerido

| Orden | Hallazgo | Ahorro (líneas) | Esfuerzo | Riesgo |
|---|---|---|---|---|
| 1 | FRED-02 mensaje de error | ~150 | S | bajo |
| 2 | FRED-01 validadores de la API | ~600 | M | bajo |
| 3 | FRED-19 código sin uso | ~900 | S-M | bajo |
| 4 | FRED-13 confirmaciones | ~110 | S | bajo |
| 5 | FRED-04 miles y porcentajes | ~120 | S-M | bajo |
| 6 | FRED-17 tonos | ~40 | S | bajo |
| 7 | FRED-21 sueltos | ~80 | S | bajo |
| 8 | FRED-03 fechas | ~200 | M | bajo-medio |
| 9 | FRED-08 carga y demora | ~250 | M | bajo-medio |
| 10 | FRED-16 renglones y error en línea | ~150 | M | bajo |
| 11 | FRED-07 lector en Gestión (parte 1) | ~80 | S | bajo |
| 12 | FRED-11 modelos | ~200 | M | bajo-medio |
| 13 | FRED-14 esperas QR y Point | ~110 | S | medio |
| 14 | FRED-12 tablas | ~400 | L | medio |
| 15 | FRED-09 buscador de producto | ~300 | M | medio |
| 16 | FRED-10 boleta y lista | ~350 | L | medio |
| 17 | FRED-15 foco de los modales | ~90 | S | medio |
| 18 | FRED-07 destino del lector (parte 2) | ~100 | M | medio |
| 19 | FRED-05 PIN | ~250 | M-L | medio-alto |
| 20 | FRED-06 campo de importe | ~300 | L | alto |
| 21 | FRED-18 stores de espera | ~80 | M | alto |
| 22 | FRED-20 gigantes | — | L | alto |

Del 1 al 12 se puede hacer sin tocar la caja ni el cobro.

## 5. Revisado y bien

- **`*Api.ts` contra `api.ts`:** los 53 clientes pasan por `Api.pedir` (`lib/api.ts:72`); hay una sola instancia (`stores/sesion.svelte.ts:48`). `fetch` directo solo en casos justificados: letras de carteles (`lib/cartelesLetras.ts:61`), descargas y cuerpo crudo (`lib/descarga.ts`, `pedirCrudo`), y `components/configuracion/RecuperarCopia.svelte:101`, que lo explica (la sesión ya no vale tras restaurar). La excepción sin motivo es `BotonesInforme` (FRED-21).
- **Botones, campos y ventanas:** 779 `<Boton>` contra 72 `<button>` (en 58 archivos, casi todos filas o celdas clicables); 269 `<Campo>` contra 58 `<input>`; 4 `<select>` a mano contra 50 archivos con `ListaElegir`; ningún velo `fixed inset-0` fuera de `base/Ventana.svelte:145`. Fuera de `Ventana` no hay ningún `role="dialog"` en el marcado: las otras apariciones son consultas (`document.querySelector('[role="dialog"]')`) para saber si hay una ventana abierta.
- **Avisos:** `base/Aviso` en 159 archivos. `AvisoImpresora`, `AvisoTope`, `AvisoLector`, `AvisoEnlace`, `AvisoPuntoDecimal`, `caja/AvisoNota`, `caja/AvisoTicketEnEspera` son envolturas de 14 a 53 líneas sobre `Aviso` con su propia lógica: no son duplicados.
- **Esperas de cobro:** `cobro/MarcoEspera`, `BandaEspera`, `EstadoEspera`, `MediosEspera` ya son la pieza común; solo falta juntar las dos cáscaras (FRED-14). `EsperaTransferencia` (267) tiene lógica propia (candidatas) y está bien aparte.
- **Tarjetas:** `asistente/Tarjeta*` (5), `control/Tarjeta`, `base/TarjetaNumero`, `pendientes/TarjetaPendiente`, `etiquetas/TarjetaModeloGrande`, `caja/TarjetaCruzada`: contenidos distintos, entre 22 y 52 líneas; no encontré dos iguales.
- **Dinero:** un solo `formatearPantalla` y un solo `parsearCentavos` (`lib/dinero.ts:62`, `:78`); nadie formatea pesos con `toLocaleString`. Lo repetido es el separador de miles para números que no son plata (FRED-04).
- **CUIT y DNI:** la validación está una sola vez (`lib/cobro.ts:542-553`); lo duplicado es solo el formato con guiones (FRED-04).
- **Stores con el mismo dato dos veces:** no encontré. `cuentasCobro` está en `stores/cobroCaja.svelte.ts:45` y en `views/CobrosRecibidos.svelte:254`, pero son pantallas distintas con filtros distintos. Operador, sesión y turno tienen un dueño cada uno.
- **Listas de catálogo (rubros, categorías, proveedores):** se cargan en la vista y bajan por propiedades; no hay cargas repetidas dentro de una misma pantalla.
- **`components/marco/`:** `MenuPrincipal` (2 usos) y `PestanasCobros` (3 usos, las tres vistas de Cobros): usados donde corresponde.
- **Componentes sin uso:** ninguno (salvo los dos de la muestra, FRED-19).

## 6. Sospechas sin comprobar

- `invalido()` con estado 0 en 4 clientes (FRED-01): si alguna pantalla distingue «sin conexión» por `estado === 0` en vez de por `codigo`, una respuesta mal formada de esos cuatro se mostraría como corte de red. No busqué quién lee `estado === 0`.
- `entero` sin `throw` en 3 copias (FRED-01): funciona si `invalido()` de ese archivo tira sola; no abrí los tres para confirmarlo.
- Los 246 exportados que solo se usan dentro de su archivo: no revisé cuáles son a propósito (para las pruebas) y cuáles sobran.
- `ModalCobro` y `ModalCobroCC` resuelven por separado elegir cuenta, receptor y PIN; por líneas idénticas casi no coinciden, así que no medí cuánta lógica es la misma escrita distinto.

## 7. Para otros

- **Consistencia visual y de textos:** la misma fecha sale «19/12», «19/12/26» o «19/12/2026» según la pantalla (FRED-03); la misma cantidad sale «3,2 kg», «3,200 kg», «800 g» o «2 u.» (FRED-04); los encabezados de tabla tienen cinco estilos y dos tamaños de letra (FRED-12).
- **Búsqueda (caja y rendimiento):** los buscadores de producto de compras, ofertas y reposición usan la coincidencia literal (`texto`) y los de grupos de precio la tolerante (`buscar`, RF-87): el mismo producto mal tipeado aparece en uno y no en otro (FRED-09).
- **Pruebas:** 117 funciones sin uso en producción siguen teniendo pruebas de Vitest que pasan: cobertura que no cubre nada (anexo).
- **Rendimiento:** `views/CajaPC.svelte` tiene 30 `$effect` y 120 `import`; 64 `Intl.DateTimeFormat`, varios creados dentro de funciones que corren por fila (`lib/clientesVista.ts:325` y `:390`, `components/configuracion/LocalYEquipos.svelte:104-105`, `Usuarios.svelte:59-60`, `components/etiquetas/PestanaCarteles.svelte:86`).
- **Seguridad:** el manejo de `pin_requerido` y `pin_bloqueado` a mano en 10 ventanas (FRED-05) conviene que lo mire quien audita RN-21.

## 8. No revisado

- `frontend/src/teclado/` (16 archivos), `frontend/e2e/` y `src-tauri/`: fuera del encargo.
- `components/carteles/moldes/` (11 moldes, 1.185 líneas): solo vi que `Molde80Horizontal` y `Molde80Vertical` comparten 11 líneas; no los comparé a fondo.
- `lib/fixtures/` y `lib/testdata/`.
- Duplicación entre archivos de prueba.
- No corrí Vitest, eslint ni `svelte-check`: los ahorros en líneas son estimaciones sobre lo contado, no medidas después de un cambio.

## Anexo — exportados sin ningún uso en producción (164)

Con `*`: tiene pruebas (borrar junto con la prueba). Sin `*`: no lo nombra nadie (47).

- `components/carteles/moldes/dibujo.ts`: TIENDA_VACIA, eanAncho
- `components/configuracion/comun.ts`: CLASE_SECCION, CLASE_TITULO, CLASE_CAMPO, CLASE_BOTON, CLASE_BOTON_SUAVE
- `components/configuracion/flagsComun.ts`: CASILLA
- `components/configuracion/foco.ts`: teclaModal, BOTON_PIE
- `lib/agendaVista.ts`: insigniaPago*
- `lib/atajosValores.ts`: aplicarTeclaGramos*
- `lib/auditoriaVista.ts`: tieneDetalle
- `lib/backupDrive.ts`: insigniaBackup*, segundaLinea*, venceTexto*, tarjetaDrive*, TEXTO_VENCIDO
- `lib/balanza.ts`: TEXTO_BOTON_EXPORTAR_PLU*
- `lib/boleta.ts`: estadoRevision*
- `lib/boletaVista.ts`: textoLeido*
- `lib/cancelarTicket.ts`: fraseCancelar*
- `lib/cartelesLetras.ts`: cssLetrasPagina
- `lib/cartelesModal.ts`: sumarCopia*, restarCopia*, seleccionInicial*, elegirPorHoja*, orientacionDe*, llevaCopias, textoTituloLote
- `lib/cierre.ts`: TXT_CERRAR_CAJA*, TXT_Z_CON_TICKET*
- `lib/clientesVista.ts`: insigniaSaldo*, tarjetasCuenta*, columnasMovimiento*, insigniaVencidoFila*, indicacionPlazo*, plazoGeneral*, fechaMovimiento, subCliente*, chipCliente*, paraHacerHoy*
- `lib/cobroCajaPuro.ts`: esCobroManualSinPin*
- `lib/cobroCuentaPendiente.ts`: puedeCerrar*
- `lib/cobroCuentaVista.ts`: lineaSaldoCC*, inicialesCC*
- `lib/cobroQR.ts`: mostrarConfirmarAMano*
- `lib/cobrosFacturacion.ts`: accionesCuenta*
- `lib/cobrosRecibidos.ts`: etiquetaTipoCobro*
- `lib/cobrosRecibidosVista.ts`: contarARevisar*
- `lib/cobro.ts`: cuentaPreseleccionada*, repartirCondiciones
- `lib/colaCarteles.ts`: MENSAJE_COLA_VACIA, etiquetaChip*, textoErrorFila*
- `lib/combos.ts`: MENSAJE_VACIO_COMBOS, textoFrecuenciaSugerencia*, encabezadoTickets*
- `lib/comprasVista.ts`: subtituloDetalle*
- `lib/conciliacionApi.ts`: descargarPaquete*
- `lib/configuracionVista.ts`: mismaCuenta*, mezclarFilas*, insigniaCuenta*, etiquetasCuenta, insigniaCertificado*, insigniaTope*, CHIPS_IMPRESION_MODO*, opcionesImpresionModo, CHIPS_COLUMNAS*, CHIPS_PIN_CAJON*
- `lib/costoImpuestos.ts`: cambiarModo*, lineaDesdeEstado*, puedeConfirmar*, textoDesglose*
- `lib/costoVista.ts`: textoCostoAlerta, detalleAlerta*
- `lib/cuentasMP.ts`: estadoMP*
- `lib/densidad.ts`: OPCIONES_DENSIDAD, topeBasePx*, guardarDensidad*
- `lib/devolucionCantidades.ts`: itemsPedido*
- `lib/devolucionForm.ts`: formularioInicial
- `lib/etiquetaModeloMuestra.ts`: traeModelo
- `lib/etiquetaModelo.ts`: escaparXml*, marcasEn*, barrasASvg*
- `lib/etiquetasApi.ts`: nombreEtiqueta
- `lib/etiquetasPantalla.ts`: textoElegidos*, textoElegidasOfertas, sumarIds*
- `lib/fiscalVista.ts`: etiquetaEntorno*
- `lib/fraseBackup.ts`: NOTA_ANOTALA, MOTIVO_PIN_CARGAR_FRASE, MOTIVO_PIN_CAMBIAR_FRASE, tarjetaFrase*
- `lib/gestion.ts`: textoContador*, gruposNavGestionPara*
- `lib/grupoPrecio.ts`: textoConfirmacion*, textoBotonCambiar*
- `lib/iaApi.ts`: tarjetaClaveIA*
- `lib/impuestosBoleta.ts`: textoFranja*
- `lib/impuestosCompra.ts`: alternarImpuesto, idsDePreferencia
- `lib/informeVentasVista.ts`: periodoSemanaAnterior, variacionPorcentual, textoComparacion
- `lib/iniciales.ts`: textoLimiteFiado*
- `lib/listaVista.ts`: textoDiferenciaCentavos*, textoCostoActual*, textoPresentacion*, textoOtroProveedor*
- `lib/mermasVista.ts`: VISTAS_MERMAS, filasPorProducto*
- `lib/modalesDinero.ts`: rotuloConImporte*, textoPreviaAjuste*
- `lib/notasTurno.ts`: pendientesMenu*
- `lib/ofertasSeleccion.ts`: textoElegidas*
- `lib/ofertasVista.ts`: textoHasta, textoAvisoPiso*, forzadoPedir*, ATAJOS_CUANDO, hastaDeAtajo*, resumenOfertas
- `lib/operador.ts`: textoSesion*
- `lib/panelControl.ts`: nombrePestana*
- `lib/pendientes.ts`: AVISO_PUNTO_VENTA*
- `lib/periodo.ts`: PERIODOS_CON_MES*, rotuloPeriodo*
- `lib/productosVista.ts`: subtituloProductos*, textoBotonEtiquetas*, codigoDeFila*, textoPrecioPack*, fechaCortaHistorial*
- `lib/proveedoresVista.ts`: CHIPS_PROVEEDORES, chipDeuda*, subProveedor*, subDeuda*, detalleProductoDeProveedor*, stockProductoDeProveedor*
- `lib/proveedorFicha.ts`: SEGMENTOS_IMPUESTOS
- `lib/rentabilidad.ts`: VISTAS_RENTABILIDAD, textoPorcentajePb*, hayEstimadas*, hayEstimadasMapa*
- `lib/reposicionVista.ts`: rangoTexto*, insigniasGrupo*
- `lib/resultadoOferta.ts`: MENSAJE_SIN_VENTAS, MENSAJE_BORRADOR_SIN_RESULTADO, pestanaInicial*
- `lib/salud.ts`: iconoNivel*
- `lib/sinonimosVista.ts`: mensajeDeCarga
- `lib/stock.ts`: textoAjustarA*, aplicarTeclaStock*
- `lib/tecladoNumerico.ts`: aplicarTeclaNumerica*
- `lib/ticketResumen.ts`: textoResumenArticulos*
- `lib/tramosCobro.ts`: etiquetaPrincipal*
- `lib/ultimaGestion.ts`: hashEntradaGestion
- `lib/ventanaPin.ts`: aplicarTeclaPin*, puntosPin*, lineaPinDevolucion*
- `lib/ventasLista.ts`: textoMedios*, insigniasFactura*, insigniaEstadoVenta*, CLASE_TONO
