# Auditoría del frontend — arquitectura, modularidad y buenas prácticas (2026-12-26)

- **Base:** rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- **Alcance:** `frontend/src/` (App, `views/`, `components/`, `stores/`, `lib/`, `teclado/`). 733 archivos de código sin contar pruebas; 105.871 líneas.
- **Método:** solo lectura. Grafo de imports armado con un script propio (fuera del repo) sobre los 733 archivos, más lectura de `App.svelte`, `stores/ruta.svelte.ts`, `lib/gestion.ts`, `stores/conexion.svelte.ts`, `lib/modalesCaja.ts`, `teclado/*` y 720 líneas de `CajaPC.svelte`; el resto, por búsqueda de patrones. No se corrió ninguna suite ni se levantó la aplicación.
- **Sobre la gravedad:** la escala del prompt mide errores que ve el cajero. Acá no hay ninguno de esos: todo lo que sigue es **costo de cambio** (qué tan fácil es romper algo al tocar otra cosa). «Medio» = hoy ya obliga a tocar varios archivos o tiene una trampa silenciosa comprobada; «Bajo» = prolijidad.

## 1. Veredicto

Pregunta del Dueño: **¿se puede agregar, cambiar o quitar una pantalla o una función sin romper otra?**

- **Pantallas de Gestión: sí, bastante bien.** Cada una se baja aparte, ninguna importa a otra (una sola excepción inocua), y la lógica está en `lib/` con pruebas. El costo es que una pantalla nueva se anota a mano en 5 o 6 listas, y si te olvidás de una el sistema no avisa: muestra «Facturas» (FARQ-02).
- **La caja: no tanto.** `CajaPC.svelte` es el nudo: 1.902 líneas, 117 imports, 27 efectos y 14 referencias a modales. Sumar una ventana o una tecla a la caja toca entre 6 y 8 archivos (FARQ-01). Está bien defendida por pruebas y por una tabla que falla al arrancar si falta un manejador, pero es donde más cuesta y más riesgo tiene cambiar.
- **La base es sana:** cero `any`, cero `{@html}`, ningún timer ni oyente sin limpiar, ningún `fetch` a servicios externos, 1.242 `$derived` contra 206 `$effect`, y solo dos ciclos de imports, los dos de tipos.

| Gravedad | Cantidad |
|---|---|
| Crítico | 0 |
| Alto | 0 |
| Medio | 6 |
| Bajo | 9 |

## 2. Mapa de capas actual

Números = cantidad de imports entre capas (sin pruebas). `✗` = dirección que no debería existir.

```
main.ts ──► App.svelte  (raíz: sesión, conexión, ruta, y la recarga al reconectar)
              │ 19
              ▼
        views/ (20)  ──────────────────────────────┐
          │ 261            │ 99        │ 163  │ 37 │
          ▼                ▼           │      │    │
   components/ (395) ──232─► stores/ (50)     │    │
     │  ▲    │ 33             │ 146  │ 5      │    │
     │  │✗6  │                ▼      ▼        ▼    ▼
     │  └────┼───────────── lib/ (251) ◄─3─ teclado/ (16)
     │ 1267  │                │  ▲ ✗8 ─────────►│
     └───────┴───────────────►┘  └── ✗1 stores, ✗2 components
                                      teclado ─✗1─► stores (tipo)
```

Capa por capa:

- **`lib/`** (251 archivos, plano): clientes de la API (`*Api.ts`), lógica de pantalla pura (`*Vista.ts`), dinero, fechas. Es la capa más importada: `lib/api.ts` (214), `lib/dinero.ts` (209).
- **`teclado/`**: modos, lector, mapa de atajos, despacho. Puro salvo `*Dom.ts`.
- **`stores/`**: estado con runas. `stores/sesion.svelte.ts` exporta el `api` único y lo importan 117 archivos.
- **`components/base/`**: las piezas (Boton 221 usos, Aviso 162, Ventana 104). Bien aislada: solo una fuga (FARQ-11).
- **`components/<pantalla>/`** y **`components/` raíz** (unos 45 archivos sueltos, casi todos modales de la caja).
- **`views/`**: una por pantalla. Solo `App.svelte` las importa.

Violaciones de dirección (todas comprobadas en el grafo):

| Archivo:línea | Importa | Qué es |
|---|---|---|
| `stores/cobroCaja.svelte.ts:15` | `components/ModalCobro.svelte` | tipo `PasoCobro` |
| `stores/modalesCaja.svelte.ts:5` | `components/ModalSenaEnvase.svelte` | tipo `ModoModalSenaEnvase` |
| `stores/operacionesCaja.svelte.ts:6` | `components/ModalSenaEnvase.svelte` | tipo |
| `stores/boleta.svelte.ts:35`, `stores/compra.svelte.ts:3`, `stores/lista.svelte.ts:18` | `components/compras/fecha.ts` | código (`hoyAR`, `fechaCorta`) |
| `lib/listaVista.ts:4` | `components/compras/fecha.ts` | código |
| `lib/listaMedios.ts:4` | `components/cobro/propsCobro.ts` | tipo |
| `lib/volver.ts:2-4` | `stores/teclado.svelte.ts`, `teclado/instalar.ts`, `teclado/mapa.ts` | código |
| `lib/comaNumerica.ts:4` | `teclado/lectorDom.ts` | código |
| `lib/lecturaCaja.ts:6`, `lib/modalesCaja.ts:10` | `teclado/modos.ts` | código |
| `lib/ayudaColumnas.ts:5` | `teclado/mapa.ts` | tipo |
| `teclado/modos.ts:4` | `stores/turno.svelte.ts` | tipo `CargaTurno` |

Ciclos: `lib/cobro.ts:5` ↔ `lib/clientesApi.ts:5` y `lib/precioOferta.ts:4` ↔ `lib/panel.ts:5`. En los dos, una de las dos direcciones es `import type`: no rompen nada en ejecución.

## 3. Hallazgos

### FARQ-01 — `CajaPC.svelte` es el nudo: sumar una ventana o una tecla a la caja toca 6 a 8 archivos
- **Gravedad:** Medio
- **Archivos:** `views/CajaPC.svelte` (1.902 líneas; script hasta la :1207; 117 imports en :10-140; 27 `$effect`; refs imperativas a modales en :147, :182-183, :198-215, :241-258, :275), `lib/modalesCaja.ts:12-39` (lista de banderas), `:43` (tipo con cinco banderas opcionales «porque las pruebas de referencia arman el estado con las 21 históricas») y `:60-89` (tabla), `stores/modalesCaja.svelte.ts:40-60, :78-97, :256-289` (una variable, una entrada y un getter por modal), `teclado/caja.ts` (unión `AccionCaja` y `ContextoCaja`, :95), `teclado/despachoCaja.ts:9-22`, `teclado/acciones.ts:5-55`, `config/atajos.json`.
- **Regla:** ADR 0028 (capa visual separada de la lógica) y la pregunta guía.
- **Comprobación:** cadena leída entera. Para una ventana nueva con su tecla hay que tocar: `atajos.json`, `acciones.ts`, `caja.ts` (acción y contexto), `despachoCaja.ts` (lista), `lib/modalesCaja.ts` (bandera, fila y tipo), `stores/modalesCaja.svelte.ts` (estado, entrada del objeto, abrir, cerrar, getter) y `CajaPC.svelte` (import, ref, manejador y marcado).
- **Por qué podría no ser grave:** `crearDespachoCaja` falla al crearse si falta un manejador (`teclado/despachoCaja.ts:28-30`) y el orden de Esc/Enter es una tabla con pruebas. O sea: olvidarse de un paso se nota enseguida. El problema es el costo y que la vista conoce los métodos internos de cada modal (`modalCobroRef` tiene 14 métodos, `CajaPC.svelte:198-215`): rediseñar el modal de cobro obliga a tocar la caja.
- **Qué cambiar:** (1) que cada modal de la caja se registre con un solo objeto (bandera, fila de la tabla, componente, `confirmar`/`volver`) y que `CajaPC` recorra ese registro en vez de tener un `{#if}` y una ref por modal; (2) pasar los medios de cobro por teclado a un store del cobro en vez de llamar métodos del componente por `bind:this`; (3) sacar de `CajaPC` los bloques que ya son independientes: venta cruzada (:713 en adelante), cobros de cuenta con QR (:517-578), devoluciones sin resolver (:264-274).
- **Esfuerzo:** L. **Riesgo:** alto (es la caja); hacerlo de a un bloque, con la e2e de caja entre cada uno.

### FARQ-02 — Una pantalla nueva se anota en 5 o 6 listas, y si falta una el sistema muestra «Facturas» sin avisar
- **Gravedad:** Medio
- **Archivos:** `stores/ruta.svelte.ts:8` (tipo `Ruta`) y `:10` (conjunto `RUTAS`, la misma lista escrita otra vez); `lib/gestion.ts:7` (`PantallaGestion`), `:34-47` (`NAV_GESTION`), `:50` (`PANTALLAS`), `:58` y `:86` (casos especiales por nombre), `:213` (`VEDADAS_AL_CAJERO`); `App.svelte:31-44` (`VISTAS_GESTION`) y `:136`.
- **Comprobación:** `App.svelte:31` declara el mapa como `Record<string, Vista>` y `:136` hace `VISTAS_GESTION[ruta.actual] ?? vistaFacturacion`. Una pantalla que esté en `gestion.ts` y no en ese mapa no da error de tipos ni de ejecución: abre Facturación pendiente. `facturacion-pendiente` misma no está en el mapa y vive de ese «si no está». Además `VEDADAS_AL_CAJERO` (`lib/gestion.ts:213`) es `string[]` y todavía lista `'control'`, que dejó de ser pantalla (`lib/gestion.ts:73`): una pantalla nueva solo del Dueño que no se agregue ahí queda abierta al Cajero en el frontend (el backend igual responde 403).
- **Qué cambiar:** una sola tabla de pantallas (id, texto, grupo, cargador de la vista, si la ve el Cajero, sección del menú) de la que salgan el tipo, el menú, el mapa de vistas y los permisos. Tipar el mapa con `Record<PantallaGestion, Vista>` para que el compilador avise, y sacar el `??`.
- **Esfuerzo:** S (tipar y sacar el fallback) / M (tabla única). **Riesgo:** bajo.

### FARQ-03 — «¿Hay una ventana abierta?» se averigua preguntándole al DOM en 9 lugares
- **Gravedad:** Medio
- **Archivos:** `components/gestion/MarcoGestion.svelte:23, :34`; `teclado/focoCajaDom.ts:21`; `views/Productos.svelte:300`; `views/Etiquetas.svelte:64`; `views/Configuracion.svelte:369`; `components/configuracion/Diagnostico.svelte:84`; `components/base/Ventana.svelte:82`; `components/compras/SelectorPedido.svelte:74`.
- **Comprobación:** todas hacen `document.querySelector('[role="dialog"], [aria-modal="true"]')` (o una variante) para decidir si Esc navega, si el lector actúa o adónde va el foco. La caja tiene su tabla de modales (`lib/modalesCaja.ts`); Gestión no tiene nada equivalente y cada pantalla lo resuelve leyendo el marcado.
- **Por qué importa:** la regla RN-15 (qué hace una lectura con un modal abierto) queda atada a un atributo de accesibilidad. Una ventana nueva que no use `Ventana.svelte`, o un rediseño que cambie el rol, cambia el comportamiento del teclado sin que falle ninguna prueba de lógica. Y son nueve copias con el selector apenas distinto (`Configuracion` y `Diagnostico` no miran `aria-modal`).
- **Qué cambiar:** un contador de ventanas abiertas en un store chico, que `Ventana.svelte` suba al montarse y baje al desmontarse (`lib/menusCaja.svelte.ts` ya hace eso para los menús), y que los nueve lugares lean ese store.
- **Esfuerzo:** M. **Riesgo:** medio (toca Esc y lector en todas las pantallas de Gestión).

### FARQ-04 — Lógica de pantalla que depende de `data-testid`
- **Gravedad:** Medio
- **Archivos:** `components/ModalAsignarCliente.svelte:139`; `components/ModalDevolucion.svelte:203`; `views/Configuracion.svelte:193, :244`; `views/Hoy.svelte:288, :295`; `views/FacturacionPendiente.svelte:186`.
- **Comprobación:** los siete buscan un elemento por su `data-testid` para darle foco o llevarlo a la vista (por ejemplo `document.querySelector('[data-testid="usuario-nuevo"]')?.focus()`). El `data-testid` es un contrato con las pruebas; acá además es parte del funcionamiento. Renombrarlo al rediseñar deja el foco perdido sin error (el `?.` lo calla).
- **Qué cambiar:** `bind:this` o una acción de foco; si hace falta un selector, un atributo propio (`data-foco`, `data-item-id` ya existe en `ModalDevolucion`).
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-05 — Los stores y `lib/` importan desde `components/`
- **Gravedad:** Medio
- **Archivos:** la tabla de la sección 2 (`stores/cobroCaja.svelte.ts:15`, `stores/modalesCaja.svelte.ts:5`, `stores/operacionesCaja.svelte.ts:6`, `stores/boleta.svelte.ts:35`, `stores/compra.svelte.ts:3`, `stores/lista.svelte.ts:18`, `lib/listaVista.ts:4`, `lib/listaMedios.ts:4`).
- **Comprobación:** grafo de imports. Tres son tipos que viven en el `<script module>` de un `.svelte`; cinco son código real: `components/compras/fecha.ts` es una utilidad de fechas usada por tres stores y un `lib`.
- **Por qué importa:** es justo lo que ADR 0028 quiere evitar. Reemplazar `ModalCobro.svelte` o `ModalSenaEnvase.svelte` por la versión rediseñada rompe la compilación de los stores de la caja; para la fase Android, que va a tener otros componentes, los stores no se pueden reusar sin arrastrar los de la PC.
- **Qué cambiar:** mover `PasoCobro`, `ModoModalSenaEnvase` y el tipo de `propsCobro.ts` a `lib/` (`lib/cobro.ts`, `lib/modalesDinero.ts`); mover `components/compras/fecha.ts` a `lib/fecha.ts` (ver FARQ-14). Sumar una regla de eslint (`no-restricted-imports`) que prohíba `components/` y `views/` desde `stores/`, `lib/` y `teclado/`.
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-06 — Los estados de las máquinas van como texto suelto y hay tipos de la API definidos dos y tres veces
- **Gravedad:** Medio
- **Archivos y comprobación:**
  - Estado de la **venta** (una de las cuatro máquinas del documento maestro): `lib/ticket.ts:51` lo declara `estado: string` (también `:164`, `:301`, `:354`). Se compara con literales en `lib/ticket.ts:76-77`, `lib/ticketEsperando.ts:18-21, :32`, `views/CajaPC.svelte:610` y `:729`, `components/consultar/TablaVentas.svelte` (4 veces), `components/ModalConsultarVentas.svelte`, `components/consultar/PanelVenta.svelte`. Un error de tipeo (`'Confirmado'`) compila.
  - `lib/devolucionesApi.ts:9`: `EstadoVentaListado = 'Confirmada' | 'DevueltaParcial' | 'Anulada' | string`: el `| string` anula la unión.
  - «Intento todavía pendiente» (`Creado`, `EsperandoPago`, `Timeout`) está escrito tres veces: `lib/cobroQR.ts:415`, `lib/visor.ts:47`, `lib/cobroIntegradoCC.ts:162`. Si el backend suma un estado al intento hay que acordarse de las tres.
  - Mismo tipo, dos nombres: `EstadoCobroRecibido` (`lib/cobrosRecibidos.ts:7`) y `EstadoCobro` (`lib/cobrosFacturacion.ts:8`); `MedioCuenta` (`lib/cuentasApi.ts:5`) y `MedioComision` (`lib/comisionesApi.ts:6`); `TipoProducto` (`lib/productosApi.ts:13`), `TipoProductoPanel` (`lib/panel.ts:7`) y `TipoFila` (`lib/preciosDesactualizadosApi.ts:5`); `TipoOferta` y `EstadoOferta` en `lib/ofertasApi.ts:6-7` y `lib/publicacionApi.ts:5-6`; `TipoMovimiento` (`lib/modalesDinero.ts:51`) y `TipoMovimientoCaja` (`lib/cajaApi.ts:9`).
  - Mismo nombre, cosas distintas: `EstadoFila` (`lib/lista.ts:12`, `lib/boleta.ts:16`, `lib/importadorApi.ts:26`, `lib/clientesVista.ts:423`), `TonoInsignia` (3), `Periodo` (2), `Aviso` (2), `Borrador` (2), `ResultadoDevolucion` (2).
- **Qué cambiar:** un `lib/estados.ts` con las uniones de las cuatro máquinas (venta, intento, comprobante, cobro recibido) y sus conjuntos (`INTENTO_PENDIENTE`), usado por los `*Api.ts`; tipar `VentaTicket.estado`; unificar los duplicados exactos; renombrar los homónimos.
- **Esfuerzo:** M. **Riesgo:** bajo (el compilador guía; puede destapar comparaciones mal escritas, que es lo que se busca).

### FARQ-07 — La recarga al reconectar y el reparto de mensajes del WebSocket están armados a mano en tres archivos
- **Gravedad:** Bajo
- **Archivos:** `stores/conexion.svelte.ts:46-54` (llama uno por uno a 6 stores); `App.svelte:69-113` (operador, turno, ticket, panel); `views/CajaPC.svelte:646-661` y `:678-684` (features, teclado, cuentas, cobros recibidos, esperas, cobros de cuenta, QR, notas, tickets en espera).
- **Comprobación:** lectura. Un store nuevo que necesite eventos en vivo se agrega en `conexion.svelte.ts` y, para cumplir «al reconectar pedir el estado completo» (skill frontend-svelte), también en `App.svelte` o en `CajaPC.svelte` según dónde viva. No hay nada que avise si se olvida la segunda parte.
- **Qué cambiar:** que `conexion` ofrezca `suscribir(alMensaje, alReconectar)` y cada store se anote solo. De paso `conexion.svelte.ts` deja de importar a todos.
- **Esfuerzo:** M. **Riesgo:** medio (toca la reconexión de la caja).

### FARQ-08 — El mensaje de error está copiado en 6 funciones iguales y 26 veces en línea
- **Gravedad:** Bajo
- **Archivos:** idénticas letra por letra: `components/compras/errores.ts:3`, `components/clientes/errores.ts:3`, `lib/entradaCajaPuro.ts:11`, `lib/sinonimosVista.ts:83`, `stores/flujoCobroCC.svelte.ts:51`; casi igual: `components/configuracion/comun.ts:36`. La expresión `e instanceof ErrorApi ? e.message : MENSAJE_GENERICO` aparece además 26 veces en 18 archivos (por ejemplo `views/CajaPC.svelte:550, :574, :618`). `components/ofertas/BuscarProductoOferta.svelte:6` usa la de Compras.
- **Además:** 45 `catch` vacíos (`.catch(() => {})` o `, () => {}`). Los que leí en `CajaPC` (:194, :273, :464) son a propósito y están comentados; no revisé los 45.
- **Qué cambiar:** una sola `mensajeDe(e)` en `lib/api.ts`. Carga y error: hay 95 `let cargando/enviando/guardando = $state(...)` contra 9 estados con unión (`'cargando' | 'listo' | 'error'`); conviene un ayudante único de «pedido en curso» para las pantallas nuevas, sin reescribir las viejas.
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-09 — Cálculos y formato de porcentajes dentro de los `.svelte`
- **Gravedad:** Bajo
- **Archivos:** `components/productos/AumentoMasivo.svelte:71-77` (cambio en %); `components/compras/ListasCorredores.svelte:83-87` (diferencia en puntos básicos «como el backend»); `components/ModalInformeVentas.svelte:98-100` (promedio por día redondeado a pesos) y `:108, :124`; `components/productos/ModalGrupoNuevo.svelte:56` y `components/productos/FichaGrupoPrecio.svelte:103` (la misma línea copiada: `Math.round(margen / 10) / 10`); `components/productos/BloquePrecioProducto.svelte:271`; `components/compras/AlertasCosto.svelte:66`; `components/compras/FormCompra.svelte:579`; `components/productos/HistorialPrecio.svelte:80`.
- **Comprobación:** lectura. Ninguno decide un importe que se cobra (eso lo hace el backend); son textos. Pero hay por lo menos cinco maneras de pasar puntos básicos a «31,6 %» (más `lib/grupoPrecio.ts:90` y `lib/ofertasVista.ts:80`), con redondeos distintos (mitad arriba, truncado, `Math.round` sobre decimales). El mismo margen puede verse con un décimo de diferencia en dos pantallas.
- **Qué cambiar:** `formatearPorcentajePb(pb, decimales)` y `variacionPb(antes, despues)` en `lib/dinero.ts` con vectores de prueba, y usarlas en todos.
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-10 — 124 clientes de la API creados dentro de componentes y el `api` global importado desde 117 archivos
- **Gravedad:** Bajo
- **Archivos:** `stores/sesion.svelte.ts` (exporta `api`); ejemplo `views/CajaPC.svelte:160, :186, :264, :266, :530, :714`. `crearClienteClientesApi(api)`, `crearClienteProductos(api)` y `crearClienteDevoluciones(api)` se instancian 17 veces entre los tres.
- **Comprobación:** búsqueda de `= crear…(api)` en `.svelte`: 124.
- **Por qué importa poco:** los clientes no guardan estado, así que no hay error. Pero un componente no se puede probar ni reusar sin el `api` global, y el patrón «prop opcional con el global por defecto» ya existe en algunos (`components/etiquetas/PestanaCarteles.svelte:42`) y no en la mayoría.
- **Qué cambiar:** exportar los clientes ya armados desde un módulo (`lib/clientes.ts` o junto al `api`) y decidir una sola forma de inyectarlos en pruebas.
- **Esfuerzo:** M (mecánico). **Riesgo:** bajo.

### FARQ-11 — Carpetas y nombres: la convención existe pero no se cumple pareja
- **Gravedad:** Bajo
- **Comprobación (búsqueda de archivos y grafo):**
  - `components/` raíz tiene unos 45 archivos sueltos (casi todos modales de la caja: `ModalCobro`, `ModalCobroCC`, `ModalDeclaracion`…), mientras existen `components/caja/`, `cobro/`, `cobrocc/`, `cierre/`.
  - Estado con runas fuera de `stores/`: `lib/menusCaja.svelte.ts`, `lib/auditoriaCarga.svelte.ts`, `lib/fotoAlta.svelte.ts`, `lib/consultaEAN.svelte.ts`, `lib/fichaGrupo.svelte.ts`, `lib/enLinea.svelte.ts`, `lib/cartelesLista.svelte.ts`, `lib/movimientosStock.svelte.ts`, `components/configuracion/guardado.svelte.ts`, `components/pendientes/pinInline.svelte.ts`.
  - En `stores/` sin runas: `busquedaCaja.ts`, `cobrosAlCierre.ts`, `conteoCierre.ts`, `ofertaPrecargada.ts`, `consultaPedida.svelte.ts`, `faltantes.svelte.ts`.
  - 24 `.ts` de lógica dentro de `components/` (`compras/armarPedido.ts`, `compras/llegoPedido.ts`, `cobro/vistaCobro.ts`, `compras/reposicion/packs.ts`…), contra la regla «lógica en `lib/`».
  - `lib/` plano con 251 archivos.
  - Componentes de una pantalla usados por otra: `productos/SubirModeloEtiqueta.svelte:22-23` → `etiquetas/` y `etiquetas/ModelosEtiquetaGrupo.svelte:15-16`, `PestanaEtiquetas.svelte:29`, `PestanaModelos.svelte:14` → `productos/` (ida y vuelta); `primeruso/PrimerUso.svelte:20-25` → `configuracion/` (5) y `productos/importador/memoria.ts`; `compras/FormCompra.svelte:74` y `compras/ModalElegirProducto.svelte:15` → `productos/FormProducto.svelte`; `compras/LeerBoleta.svelte:50` → `productos/ModalWebcam.svelte`; `publicar/ModalPublicar.svelte:30-31` → `configuracion/ModalPIN.svelte` y `ofertas/`; `clientes/CuentaClientePanel.svelte:24` → `consultar/`; `configuracion/FacturadoAfuera.svelte:16` → `cobros/VentanaConPin.svelte`.
  - `components/base/Campo.svelte:10` importa `components/AvisoPuntoDecimal.svelte`: la única pieza de base que depende de algo de afuera.
  - Cinco formas de pedir el PIN: `base/VentanaPin.svelte` + `stores/ventanaPin.svelte.ts` (11 usos), `base/PinEnVentana.svelte` (14), `configuracion/ModalPIN.svelte` (6), `cobros/VentanaConPin.svelte` (4), `pendientes/pinInline.svelte.ts` (5).
- **Qué cambiar:** mover lo que se comparte entre pantallas a una carpeta neutral (`components/comun/` o `base/`): `ModalConfirmarSimple`, `AvisoPuntoDecimal`, `ModalWebcam`, las vistas de modelo de etiqueta, y **una** forma de pedir PIN. Escribir la convención en el skill (`*.svelte.ts` solo en `stores/`; `.ts` de lógica solo en `lib/`). No hace falta mover todo: alcanza con lo compartido y con no sumar más.
- **Esfuerzo:** M. **Riesgo:** bajo (son movimientos de archivo), salvo unificar el PIN, que es M con riesgo medio.

### FARQ-12 — `$effect` usados para derivar o para empujar un valor al padre
- **Gravedad:** Bajo
- **Archivos:** reinicios que podrían hacerse donde cambia el dato: `views/CajaPC.svelte:153-155` (`verStock`), `:600-602` (`ventaPedida`), `views/Productos.svelte:91`, `components/caja/CajaAvisos.svelte:202`. Derivar y subir por `$bindable`: `components/configuracion/CuentaFicha.svelte:152`, `components/configuracion/CuitFicha.svelte:93`, `components/etiquetas/PestanaCarteles.svelte:98`, `components/costo/FranjaImpuestos.svelte:42`. Regla de negocio de formulario en un efecto, copiada: `components/compras/ModalEditarLineaBoleta.svelte:90` y `components/compras/ModalEditarLineaLista.svelte:52`.
- **Además:** 25 `svelte-ignore state_referenced_locally` (prop copiada a estado al montar; por ejemplo `components/productos/FormProducto.svelte:99, :103, :138`, `components/ModalConsultarVentas.svelte:75-80`). Es deliberado, pero si el padre cambia la prop sin desmontar, el componente no se entera. `App.svelte:135` lo cubre con `{#key}` para las pantallas; no revisé cada uno de los 25.
- **Qué cambiar:** en los `$bindable`, avisar con un callback (`alCambiar`) o que el padre calcule; en los reinicios, hacerlo en la función que cierra. Sin apuro.
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-13 — `lib/` depende de `teclado/` y de un store
- **Gravedad:** Bajo
- **Archivos:** `lib/volver.ts:2-4`, `lib/comaNumerica.ts:4`, `lib/lecturaCaja.ts:6`, `lib/modalesCaja.ts:10`, `teclado/modos.ts:4` (tabla de la sección 2).
- **Qué cambiar:** `lib/volver.ts`, `lib/lecturaCaja.ts` y `lib/modalesCaja.ts` son en realidad de teclado: moverlos a `teclado/`. `CargaTurno` a `lib/`. Así queda `teclado → lib` en una sola dirección.
- **Esfuerzo:** S. **Riesgo:** bajo.

### FARQ-14 — Fechas: la zona horaria está escrita en unos 20 archivos
- **Gravedad:** Bajo
- **Archivos:** `Intl.DateTimeFormat` con `America/Argentina/Buenos_Aires` en `lib/periodo.ts:20`, `lib/fecha.ts:15`, `lib/ventasLista.ts:131`, `lib/colaCarteles.ts:30`, `lib/operador.ts:17`, `lib/notasTurno.ts:8`, `lib/asistente.ts:211-212`, `lib/backupDrive.ts:45`, `lib/productosVista.ts:6`, `lib/pendientes.ts:169-170`, `lib/modalesDinero.ts:101`, `lib/cobrosRecibidosVista.ts:104`, `lib/conciliacionVista.ts:66`, `lib/cartelesTextos.ts:7`, `lib/cobroQR.ts:333, :345`, `lib/publicar/textos.ts:5`, `lib/agendaVista.ts:108`, `lib/clientesVista.ts:229, :325, :390`, y dentro de componentes: `components/PanelCobrosRecibidos.svelte:65`, `components/ModalReimprimirCierre.svelte:35-36`, `components/compras/fecha.ts:1`. «Hoy en Argentina» existe dos veces: `hoyLocal` (`lib/fecha.ts:4`) y `hoyAR` (`components/compras/fecha.ts:10`).
- **Comprobación:** todas usan la zona correcta; no encontré ninguna que use el día de la máquina. Es duplicación, no error.
- **Qué cambiar:** juntar en `lib/fecha.ts` (hoy, día corto, hora, día y hora) y usar eso.
- **Esfuerzo:** S/M. **Riesgo:** bajo.

### FARQ-15 — Cuatro `fetch` directos que no pasan por `lib/api.ts`
- **Gravedad:** Bajo
- **Archivos:** `components/configuracion/RecuperarCopia.svelte:101`, `components/control/BotonesInforme.svelte:28`, `views/Conciliacion.svelte:136`, `components/descarga/BotonDescarga.svelte:64` (los dos últimos, vía `descargarArchivo`).
- **Comprobación:** lectura. Todos van al backend propio con `credentials: 'same-origin'` (ninguno sale a internet). Al no pasar por `crearApi` (`lib/api.ts:72`) no disparan `alSinSesion` ni `alSinPermiso`: con la sesión vencida el aviso es el propio de cada uno.
- **Qué cambiar:** un `api.descargar(ruta)` que devuelva el blob con el mismo manejo de 401/403, y usarlo en los cuatro.
- **Esfuerzo:** S. **Riesgo:** bajo.

## 4. Qué sirve para Android (PWA) y qué está atado a la PC

**Sirve tal cual:**
- Todo `lib/*Api.ts` y `lib/api.ts`: rutas relativas, mismo origen, sin nada de la PC.
- `lib/dinero.ts`, `lib/*Vista.ts`, `lib/fecha.ts`, `lib/periodo.ts`: puro.
- `lib/ws.ts` y `lib/reconexion.ts`; `stores/conexion.svelte.ts:20-23` arma la URL con `location.host` y ya contempla `wss`.
- Stores de datos: `sesion`, `operador`, `turno`, `ticket`, `panel`, `espera`, `cobrosRecibidos`, `facturacionPendiente`, `cobroQR`, `lotesTarjeta`.
- `components/base/`: no depende de teclado ni de la caja (salvo FARQ-11).
- La única mención a Tauri es `lib/enlaceExterno.ts`, y ya se comporta como navegador si no está la ventana de la caja (`:25`).

**Atado a la PC (habría que rehacer o envolver):**
- `views/CajaPC.svelte` entera: está pensada alrededor del campo Código, el lector y los modos de teclado.
- `teclado/` (lector por velocidad, bloqueo de atajos, foco de la caja) y `main.ts:9` (`instalarBloqueo()` se instala siempre, también en un teléfono).
- `stores/modalesCaja`, `entradaCaja`, `operacionesCaja`, `cobroCaja`: son fábricas que se instancian una sola vez **dentro** de `CajaPC` y reciben callbacks de foco y refs (`CajaPC.svelte:280-300`); además importan tipos de componentes de la PC (FARQ-05). Una caja para el teléfono no los puede usar sin cargar con eso.
- `lib/densidad.ts` y `aplicarZona` (`App.svelte:57-59`): tamaños pensados para 1366 a 1920.
- `components/gestion/MarcoGestion.svelte` y `components/marco/MenuPrincipal.svelte`: menú lateral fijo.
- `views/VisorCliente.svelte`, `PruebaRam`, `PruebaTeclas`, la impresión de carteles por raster (`lib/etiquetaModeloRaster.ts`).
- Preferencias en `localStorage` por equipo (cobros vistos, descartes de avisos): en un segundo dispositivo empiezan de cero. No es error, hay que saberlo.

**Orden sugerido si se quiere preparar el terreno antes de AND-1:** FARQ-05 y FARQ-13 (S, sacan las dependencias al revés), FARQ-02 (S), FARQ-06 (M) y recién después FARQ-01 por bloques.

## 5. Revisado y bien

- **`any`:** ninguno en código de producción. `as unknown as`: 5, todos en bordes justificados (`stores/conexion.svelte.ts:32`, `lib/enlaceExterno.ts`, `lib/etiquetaModeloRaster.ts`, `lib/publicar/portapapeles.ts`, `components/cobro/PanelTarjeta.svelte`). Ningún `@ts-ignore` ni `@ts-expect-error`. Ningún `eslint-disable` salvo dos de espacios en `EsperaTransferencia.svelte`.
- **`{@html}`:** ninguno. El SVG de los modelos se dibuja en un canvas.
- **Timers:** 20 `setInterval`, todos con su `clearInterval` en el mismo archivo. Los `setTimeout` dentro de efectos que leí (`CajaPC.svelte:414-418, :446-453`) devuelven la limpieza.
- **Oyentes:** ningún archivo tiene más `addEventListener` que limpiezas (`removeEventListener`, `signal` u `once`). `stores/ruta.svelte.ts:47-48` y `CajaPC.svelte:484-501` devuelven la desinstalación.
- **Grafo:** ningún componente importa una vista; ninguna vista importa otra salvo `views/Informes.svelte:16` → `views/PanelControl.svelte` (una pestaña; inocuo). Solo `App.svelte` conoce las vistas. Sin ciclos de ejecución.
- **Carga diferida:** cada pantalla de Gestión es un `import()` aparte (`App.svelte:31-45`) y la muestra de piezas no entra al build (`:48`).
- **Runas:** 1.242 `$derived` contra 206 `$effect`. El estado compartido está en módulos `.svelte.ts`. No encontré efectos en bucle en lo leído; los de `CajaPC` usan `untrack` donde hace falta (`:507, :514, :524, :642`).
- **Teclado de la caja:** el mapa sale de `config/atajos.json`; `teclado/caja.ts`, `modos.ts`, `lector.ts`, `mapa.ts` son puros y con pruebas; el despacho es una tabla que falla al crearse si falta un manejador.
- **Dinero:** un solo `lib/dinero.ts` (209 importadores) para el formato; ningún cálculo de importe a cobrar en un `.svelte` (lo de FARQ-09 es texto).
- **Sin consola:** ningún `console.log/warn/error` en producción.
- **Secretos en almacenamiento:** los usos de `localStorage` y `sessionStorage` que aparecen son preferencias, descartes de avisos y pendientes de cobro; no vi PIN ni tokens (no es mi tema: queda para quien audita seguridad).

## 6. Sospechas sin comprobar

- **Props copiadas al montar** (25 `state_referenced_locally`, FARQ-12): si alguno de esos componentes se reusa sin `{#key}` y el padre cambia la prop, mostraría el dato anterior. No armé un caso.
- **Stores de la caja al cambiar de operador:** `modalesCaja`, `cobroCaja` y demás viven mientras `CajaPC` está montada; no comprobé qué se limpia al pasar de Dueño a Cajero.
- **`VEDADAS_AL_CAJERO` como `string[]`** (`lib/gestion.ts:213`): no comprobé si alguna pantalla actual solo del Dueño falta en la lista.
- **`main.ts:9`:** `instalarBloqueo()` en un teléfono podría bloquear gestos del navegador; no se probó.

## 7. Para otros

- **Redundancia de interfaz:** cinco formas de pedir el PIN (FARQ-11) y `ModalConfirmarSimple` usado desde 10 lugares en la raíz de `components/`.
- **Dinero:** los porcentajes de FARQ-09 redondean distinto según la pantalla; `ModalGrupoNuevo.svelte:56` y `FichaGrupoPrecio.svelte:103` usan `Math.round` sobre decimales.
- **Estado y carreras:** `CajaPC.svelte:426` espera con un bucle de `setTimeout(10)` mientras `ticket.estado.enviando`; `:688-694` cierra el cobro si el ticket desaparece.
- **Errores:** 45 `catch` vacíos sin revisar uno por uno (FARQ-08).
- **Rendimiento:** `CajaPC` importa 117 módulos de entrada, incluidos todos los modales de la caja, que no se cargan diferidos.
- **Pruebas:** `lib/modalesCaja.ts:42-43` deja cinco banderas opcionales solo para no tocar las pruebas de referencia.
- **Código sin uso aparente:** `lib/proxyOrigen.ts` no lo importa nadie dentro de `src/` (puede usarlo `vite.config`; no lo miré).

## 8. No revisado

- `frontend/e2e/`, `frontend/src-tauri/`, `app.css` y los tokens de Tailwind.
- El marcado (plantillas) de la mayoría de los componentes: revisé scripts e imports.
- `ModalCobro.svelte` (1.667 líneas, 12 efectos) y `ModalCobroCC.svelte` (1.052) por dentro: solo tamaño, imports y efectos.
- Los archivos de prueba.
- No se corrió `svelte-check`, `eslint` ni Vitest: las cifras salen de búsquedas de texto y de un grafo de imports propio, que no sigue re-exportaciones ni imports sin ruta relativa.
