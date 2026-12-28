# Auditoría del frontend: seguridad, rendimiento, pruebas y mapa (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear.
- Método: lectura del código, `vitest` puntual y 6 mutaciones en una copia temporal. No se levantó la aplicación, no se corrió la e2e ni el build.

## Veredicto

No encontré secretos ni PIN guardados, ni `{@html}`, ni escritura en consola. Hay dos problemas medios que ve el usuario o el que integra: Vitest está en rojo (3 pruebas) y la ventana de la caja no abre el enlace de las fotos de Carrefour y Jumbo. Además, la forma en que viene el local (lote y cupón apagados) no la prueba nadie.

| Gravedad | Cantidad |
| :-- | :-- |
| Crítico | 0 |
| Alto | 0 |
| Medio | 3 |
| Bajo | 5 |

## Hallazgos

### FPRU-001 — Vitest está en rojo: 3 pruebas fallan
- Gravedad: Medio
- Archivos: `frontend/src/components/configuracion/FuentesCodigos.test.ts:40` y `:46`; `frontend/src/components/productos/FormProducto.test.ts:132` y `:136`
- Regla que rompe: CLAUDE.md, «`make test` ... tiene que pasar antes de cerrar una tarea».
- Pasos: `cd frontend && pnpm exec vitest run src/components/configuracion/FuentesCodigos.test.ts src/components/productos/FormProducto.test.ts`
- Se esperaba: verde. Pasó: `Tests 3 failed | 10 passed (13)`.
- Causa 1: `components/configuracion/flagsComun.ts:44,55` (cambio sin commitear) sumó la fuente `supermercados` y las dos pruebas siguen esperando dos fuentes y el texto viejo.
- Causa 2: ya commiteada. `3c271a92` (T-NUE-146) cambió el botón «Guardar la nota» por «Guardar la fecha» (`FormProducto.svelte`) sin tocar la prueba. La línea 136 (`not.toContain('Guardar la nota')`) hoy pasa siempre: ya no controla nada del Dueño.
- Arreglo sugerido: actualizar las expectativas y que las líneas 132 y 136 miren «Guardar la fecha».
- Esfuerzo: S

### FSEG-001 — La ventana de la caja no abre la ficha de las fotos de Carrefour y Jumbo
- Gravedad: Medio
- Archivos: `frontend/src-tauri/src/enlaces.rs:14-21,59-65`; `frontend/src/components/productos/FotoProducto.svelte:286`; `frontend/src/components/AvisoEnlace.svelte:19`
- Regla que rompe: ADR 0135 (fotos de Carrefour y Jumbo, con atribución); la lista cerrada de Tauri no se actualizó.
- Cadena: `backend/internal/catalogo/adaptadores/supermercados/cliente.go:42,44,137` arma `FichaURL` en `www.carrefour.com.ar` o `www.jumbo.com.ar` → `servicio/fotos_internet.go:113` y `dominio/ean.go:199` la guardan como `atribucion.enlace` → `FotoProducto.svelte:286` la muestra como enlace → `enlaces.rs` `permitido()` solo admite `wa.me`, `web.whatsapp.com` y las cuatro bases de Open Food Facts → responde `abierto: false`.
- Pasos (en la ventana Tauri): abrir un producto con foto aceptada de Carrefour o Jumbo y tocar el nombre de la fuente.
- Se esperaba: se abre la ficha en el navegador. Pasa: «No se pudo abrir el enlace. Fijate que la PC tenga un navegador.» El mensaje además culpa al navegador.
- Por qué podría ser falso: en un navegador común (plan B en kiosco, o `make dev`) el enlace abre. No se probó en la ventana real.
- Arreglo sugerido: sumar los dos hosts a `HOSTS` y a la prueba `solo_la_lista_cerrada`, o mostrar la fuente sin enlace.
- Esfuerzo: S

### FPRU-002 — El cobro con tarjeta a mano con «controlar lotes» apagado (como viene el local) no tiene ninguna prueba
- Gravedad: Medio
- Archivos: `frontend/src/lib/tramosCobro.ts:200`; `frontend/e2e/servidor.sh` (prende `controlar_lotes` para toda la e2e); `config/features.json:23` (apagado por defecto)
- Regla que rompe: ADR 0132, punto 1 (apagada por defecto).
- Comprobado: en la copia, reemplacé `...(controlarLotes ? { lote, cupon } : {})` por mandar siempre lote y cupón. La suite quedó igual que la base de la copia (4 fallos propios de la copia, ninguno nuevo): la mutación sobrevivió. Ningún `*.test.ts` usa `controlarLotes: false` y ninguna spec apaga la llave.
- Se esperaba: alguna prueba que falle. Pasó: nada.
- Riesgo: se puede romper el cobro con tarjeta de todos los días (campos pedidos de más, o datos de más en el pedido) sin que nadie se entere.
- Arreglo sugerido: una prueba de `armarTramo` con `false`, una de `PanelTarjeta`/`ModalCobroCC` sin lote ni cupón y un flujo e2e con la llave apagada.
- Esfuerzo: S/M

### FPRU-003 — Ninguna prueba cubre el «sigue incierto» de una validación local al reintentar un cobro de cuenta
- Gravedad: Bajo
- Archivo: `frontend/src/lib/cobroCuentaPendiente.ts` (`clasificarError`, rama `datos_invalidos` con estado 0)
- Comprobado: cambié `primerEnvio ? 'rechazo' : 'incierto'` por `'rechazo'` y no falló ninguna prueba nueva. En la práctica cuesta llegar (el pedido guardado ya pasó `validar`), pero es idempotencia.
- Arreglo sugerido: un caso de tabla con `primerEnvio = false`.
- Esfuerzo: S

### FPRU-004 — Botones de prueba de hardware y «Cómo está todo» sin spec
- Gravedad: Bajo
- Archivos: `components/configuracion/LocalYEquipos.svelte:230` (`imprimir-prueba`), `components/configuracion/Diagnostico.svelte:157` (`GET /api/diagnostico`)
- Comprobado: búsqueda en `frontend/e2e/` de `imprimir-prueba`, `/api/impresora/prueba`, `api/diagnostico` y `diagnostico-`: nada. `gestion-marco.spec.ts` solo entra a las secciones. `Diagnostico.svelte` tampoco tiene Vitest (`LocalYEquipos.test.ts` existe).
- Esfuerzo: S

### FPRU-005 — Detalles de las specs
- Gravedad: Bajo
- `e2e/cobros-caja-facturar.spec.ts:93` espera 65 s de reloj real para que los tickets queden «anteriores» al cobro falso.
- `e2e/caja-diseno-ticket.spec.ts:448` es una «prueba» de limpieza sin ningún `expect`; si las bajas fallan, nadie se entera.
- 220 `waitForTimeout` en `e2e/` (muchos son pausas humanas para no parecer el lector; otros son esperas fijas).
- El backend e2e es uno solo por parte y 91 archivos usan modo en serie: hay specs que dependen de lo que dejó la anterior (decidido en `playwright.config.ts`; se anota como riesgo).
- `cobros-recibidos`, `conciliacion*` y `factura-de-nuevo-pago` calculan el mes una vez al cargar: pueden fallar si la corrida cruza de mes (sin comprobar).
- Esfuerzo: M

### FREN-001 — La búsqueda de Productos y de Clientes pide todo en cada tecla
- Gravedad: Bajo
- Archivos: `components/productos/ListaProductos.svelte:201-215,337-340`; `components/clientes/ClientesPantalla.svelte:177-180`
- Cadena: `oninput` → `cambio()` → `recargar()` → sin espera: `paraRevisar` (cuenta 4 filtros en el backend, `catalogo/servicio/para_revisar.go:45`), `marcas`, `total` y la página de hasta 500 productos. Para el Dueño son 4 pedidos por letra. Las respuestas viejas se descartan bien (`pedido`), pero se hacen igual.
- El resto de los buscadores espera 250 ms (80 ms en la caja). No medí el tiempo con 4.000 productos.
- Arreglo sugerido: la misma espera de 250 ms, y releer `paraRevisar` y `marcas` solo al entrar o al guardar.
- Esfuerzo: S

### FREN-002 — La caja carga de entrada pantallas que no usa
- Gravedad: Bajo
- Archivo: `frontend/src/App.svelte:11-22` (import directo de `PrimerUso`, `PruebaRam`, `PruebaTeclas`)
- `PrimerUso` arrastra piezas de Configuración (`ConexionMP`, `CuentaEditar`, `UsuarioAlta`, importador). Las pantallas de Gestión sí se bajan aparte. En el `dist/` que había (del 2026-12-26 14:35, no lo generé yo) el archivo principal pesa 1,07 MB (326 KB comprimido). Servido desde la propia PC no es grave.
- Arreglo sugerido: cargarlas con `VistaDiferida`.
- Esfuerzo: S

## Mutaciones

6 probadas, 2 sobrevivieron: `lib/tramosCobro.ts:200` (FPRU-002) y `lib/cobroCuentaPendiente.ts` (FPRU-003). Detectadas: clave nueva en cada reintento de retiro, «Dueño verificado» al cortarse la conexión, `controlarLotes = false` por defecto y lectura vieja del ticket que pisa la nueva.

La copia quedó en `/tmp/mut-q2ON` (no la borré: el borrado recursivo forzado está bloqueado en la sesión). No es del repo y se puede borrar.

## Mapa (Fase 1)

Rutas por hash (`stores/ruta.svelte.ts`); Gestión se baja aparte (`App.svelte`). `#/control` redirige a `#/informes/control`. Al Cajero se le vedan `hoy`, `compras`, `ofertas`, `conciliacion`, `lotes-tarjeta`, `control` y `asistente` (`lib/gestion.ts:213`).

| Ruta | Pantalla | Stores principales | Clientes de API propios |
| :-- | :-- | :-- | :-- |
| `#/` | CajaPC | ticket, turno, panel, espera, cobroCaja, cobroQR, operador, teclado, conexion, cobrosRecibidos, impresora, ventanaPin y otros | clientes, devoluciones, ventaExtra, aptitud, tope |
| `#/hoy` | Hoy | ofertasAlertas, cobrosRecibidos, pagosAvisos, turno | agenda, caja, informes, rentabilidad, reposición, salud, productos, ofertas, carteles |
| `#/productos` | Productos | operador, teclado | productos, grupos de precio, sinónimos, configuración |
| `#/ofertas` | Ofertas | eleccionEtiquetas, operador | ofertas, combos |
| `#/clientes` | Clientes | teclado | clientes, configuración |
| `#/compras` | Compras | compra | compras, boleta, listas, agenda, reposición, productos |
| `#/cobros-recibidos` | CobrosRecibidos | cobrosRecibidos, facturacionPendiente, cobrosAlCierre | cuentas |
| `#/conciliacion` | Conciliacion | cobrosRecibidos, consultaPedida | conciliación |
| `#/lotes-tarjeta` | LotesTarjeta | lotesTarjeta | (en el store) |
| `#/facturacion-pendiente` | FacturacionPendiente | facturacionPendiente, consultaPedida | pendientes |
| `#/etiquetas` | Etiquetas | eleccionEtiquetas | etiquetas, carteles, modelos |
| `#/informes` | Informes + PanelControl | periodoInformes | informes |
| `#/configuracion` | Configuracion | operador | configuración, cuentas, MP, fiscal, backups, IA, comisiones, operador, salud |
| `#/asistente` | Asistente | sesion | asistente, boleta, productos |
| `#/visor-cliente` | VisorCliente | visor, conexion | configuración |
| `#/primer-uso` | PrimerUso | ruta | primer uso |
| (sin emparejar) | Emparejar | sesion | |

Prefijos de API más usados: `/api/caja`, `productos`, `clientes`, `ofertas`, `fiscal`, `etiquetas`, `compras`, `carteles`, `backups`, `ventas`.

Mensajes de `/ws` que escucha la pantalla (`stores/conexion.svelte.ts:49-57`): `configuracion_cambiada`, `cobro_qr`, `cobro_qr_pagado`, `cobro_qr_sin_venta`, `cobro_point_cuotas`, `cobros_recibidos_nuevos`, `cobros_recibidos_estado`, `cobro_cc_cambio`, `esperas_cuenta_cambio`, `cobro_visor`, `ticket_visor` y los de impresora.

### Atajos: `config/atajos.json` contra la ayuda H y el despacho

- Las teclas del archivo tienen todas su acción en `teclado/acciones.ts`, así que ninguna se ve apagada en H (salvo cliente y cobro de cuenta con el fiado apagado).
- `teclado/caja.ts` despacha todas: las de `ABRE_CON_TURNO`, las de sin turno, medios y billetes en el cobro, `Alt+S` solo en Búsqueda. Las repetidas (`Alt+1…5` panel y medios; `F6` reimprimir cierres y billete) van en modos distintos, como dice la sección 5.
- La ayuda H se arma del mapa que manda el backend (`filasAyuda`), más las fijas y las «sin uso», «bloqueadas» y «reservadas».
- No encontré diferencias. `ETAPA_ACTUAL = 'PC-1'` (`teclado/mapa.ts:10`) quedó viejo: hoy no se nota porque no hay acciones sin hacer.

## Flujos de la Fase 2 sin spec

Revisión por búsqueda de texto y testid, no spec por spec. No encontré ninguno de los 22 completamente sin cobertura. Parciales:

- 4: tarjeta a mano sin `controlar_lotes` (FPRU-002).
- 13: `offline.spec.ts` prueba que no haya pedidos afuera, el informe, Alt+T y el cartel; no cierra una venta en efectivo o fiado ni un Z bajo ese nombre (la e2e entera corre con falsos). El corte del backend se prueba con el WebSocket (`conexion.spec.ts`) y cortes puntuales.
- 21: prueba de impresora y diagnóstico (FPRU-004).
- La triple pasada (solo teclado, solo mouse, mezclado con lector) no está como tal en ninguna spec.

## Revisado y bien

**G. Seguridad**
- Sin `console.*`, `{@html}`, `innerHTML` ni `eval` en `frontend/src` (fuera de pruebas).
- `localStorage`/`sessionStorage`: densidad, última pantalla, ids de cobros vistos, avisos cerrados, categorías y los pendientes de cobro de cuenta y de movimiento de caja. Ninguno guarda PIN; `cobroCuentaPendiente.ts` rechaza un `pin` colado. El pendiente de cobro guarda nombre y documento del cliente (dato personal, no secreto).
- El PIN vive en estado del componente y se vacía al usarlo; `ventanaPin` no lo guarda. El token de Mercado Pago se lee del campo, no de un estado, y se borra al conectar o cerrar (`ConexionMP.svelte:74-99`).
- Al operador nuevo no le llegan avisos del Dueño: se filtran al pintar (`CajaPC.svelte:1363`); Gestión se desmonta al cambiar de ruta; el asistente está vedado al Cajero.
- SVG de modelos: se lee con `DOMParser` aparte y se dibuja como imagen (`data:`); nunca entra al DOM.
- Tauri: sin permisos de IPC, `withGlobalTauri: false`, sin ventanas nuevas, lista cerrada de enlaces y `xdg-open` sin shell. `csp: null` no importa: la página la sirve el backend con su CSP (`shared/web/web.go:43`).
- El navegador tiene bloqueados F1–F12, Alt y Ctrl peligrosos (`teclado/bloqueo.ts`).

**H. Rendimiento (leyendo)**
- Lista de productos paginada de a 500 con «Ver más»; etiquetas pagina por categoría.
- Las lecturas del lector van en cola, de a una (`CajaPC.svelte`, `colaLecturas`).
- Ticket y panel descartan respuestas viejas; el sondeo de facturación se corta al no haber quién mire; los relojes de las esperas se limpian.
- Letras de los carteles se cargan recién al usarlas.
- En el ticket de 50 ítems no vi trabajo de más evidente (no medido).

**I. Pruebas**
- Ningún `.only` ni `.skip` sin motivo (los 5 `test.skip` son capturas y medición manual, con texto).
- No encontré bloques `test`/`it` sin ninguna comprobación, salvo la limpieza de FPRU-005 (control automático por sintaxis, contando las ayudas del mismo archivo).

## Sospechas sin comprobar

- Con 4.000 productos, FREN-001 podría notarse en la PC de 4 GB. Falta medir.
- Pasar un código con el lector en el buscador de Productos podría disparar la tanda de pedidos por cada dígito.

## Para otros

- `ProbarModeloEtiqueta.svelte:64` y `SubirModeloEtiqueta.svelte:69` eligen el producto de muestra solo entre los primeros 500 (es vista previa).
- `FormProducto.svelte:643` cambió el texto de guardar: mirar contra el lienzo (fidelidad).

## No revisado

- e2e, build, lint y svelte-check (se corren al final).
- Tiempo de escaneo a ticket y uso de memoria: no se levantó la aplicación.
- La ventana Tauri real.
- Las 154 specs no se leyeron una por una; la cobertura de flujos salió de búsquedas.
