# T-DIS-06 — Implementación

## Tanda 0 (marco de gestión, navegación y PIN) — 2026-12-14, dev-frontend

Rojo → verde: `lib/gestion.test.ts` (barra, subrutas, Esc, 12 secciones), `lib/pinGestion.test.ts` (PIN en el mismo pedido; error de PIN deja abierta), `components/gestion/gestion.test.ts` (SSR de barra, cabecera, sub-navegación, tabla, insignia, resumen), `e2e/gestion-marco.spec.ts` (6). Vitest 3488, `make lint` y e2e de gestión afectadas (configuracion, fiscal-cuits, fiscal-tope, productos-balanza, productos-etiquetas, facturacion-pendiente, cuentas-mp, cobros-recibidos, cobros-recibidos-facturacion, validacion-cobro, compras, caja-clientes, cobro-qr, caja-diseno, caja-diseno-estados, marco-modal, nota-credito, modales-diseno-b): verde.

**Archivos compartidos que los carriles NO tocan** (si falta algo, se pide y se agrega en serie):
`frontend/src/app.css` · `frontend/src/App.svelte` · `frontend/src/stores/ruta.svelte.ts` · `frontend/src/lib/gestion.ts` · `frontend/src/lib/pinGestion.ts` · `frontend/src/components/gestion/*` · `frontend/src/components/marco/*` · `frontend/src/components/configuracion/ModalPIN.svelte` · `frontend/src/components/configuracion/comun.ts` · `frontend/src/views/CajaPC.svelte` · `frontend/e2e/ayudas.ts` · `frontend/e2e/gestion-marco.spec.ts`.
Cada carril escribe solo su `e2e/gestion-diseno-<a|b|c|d>.spec.ts` (hoy un `describe` vacío).

**Piezas que quedan** (`components/gestion/`, medidas en em dentro de `.caja`, ×1,25 desde 1600 px):
- `MarcoGestion` (lo pone App; las vistas NO lo montan): barra + `main` flex-col con gap 16 y relleno 20×24 que se desplaza si el contenido no entra; para «solo se desplaza la tabla», el contenido usa `flex min-h-0 flex-1`. Esc fuera de campo y sin `[role=dialog]`: subruta → lista → caja.
- `BarraGestion` `{activa, contadores, pie}`; testids `volver-a-la-caja`, `nav-gestion-<id>`, `contador-nav-<id>`.
- `CabeceraGestion` `{titulo, subtitulo?, miga?: {texto, href?}[], acciones?: Snippet, idTitulo?}`.
- `Buscador` `{valor (bind), indicacion='Nombre o código', etiqueta='Buscar', testid?, campo (bind), oninput?, onkeydown?}`.
- `Chips<T>` `{opciones: {id, texto}[], elegido, onElegir, etiqueta, testid?}` (con Tab, a diferencia de `marco/Pildoras`).
- `TablaGestion` `{columnas (clase literal grid-cols-[…em]), encabezados: {texto, alinear?}[], etiqueta, children, vacio?, vacia?, llenar=true, testid?}` + `FilaGestion` `{columnas, elegida?, resaltada?, onElegir?, testid?, etiqueta?}`; celdas `<span role="cell" class="celda-gestion">`.
- `TarjetaResumen` `{rotulo, cifra, tono: neutro|aviso|exito}` · `TarjetaLista` `{titulo, detalle?, extra?, estado?: exito|info|aviso|error, simbolo?, acciones?, enModal?}` · `Insignia` `{tono: exito|info|aviso|error|neutra|factura, texto}`.
- `SubNavegacion<T>` `{items: {id, texto, href}[], activa, etiqueta='Secciones', testid}` · `SeccionConfiguracion` `{titulo, descripcion?, accion?, children}` · `CampoGestion` `{etiqueta, para, children, error?, ayuda?}` · `Desplegable` `{valor (bind), id?, etiqueta?, children (<option>)}` · `AvisoGestion` `{tono, texto, titulo?, accion?, onCerrar?}` · `MenuMas` `{items: {id, texto, href?|onElegir?, peligro?}[], texto='Más'}` · `EstadoVacio` `{texto, ayuda?, icono: lista|check, children?}`.
- Clases de `app.css`: `boton-gestion` (48), `boton-gestion-primario`, `boton-gestion-cobrar`, `boton-fila` (44), `boton-fila-peligro`, `boton-agregar` (punteado), `campo-gestion` (52; `aria-invalid`), `insignia` + `insignia-<tono>`, `celda-gestion`, `nota-gestion` (15), `tarjeta-gestion`; foco de campo con borde + halo dentro de `.gestion`.
- Rutas (`lib/gestion.ts`, `ruta.partes`): `hrefGestion(pantalla, …partes)`, `pestanaDe`, `hashAlVolver`, `SECCIONES_CONFIGURACION`, `seccionConfiguracionDe`; `irA(hash)` en `stores/ruta`. Productos y Compras ya leen la pestaña de la subruta (`#/productos/aumento|categorias|etiquetas`, `#/compras/nueva|proveedores`); las fichas (`#/productos/<id>`, `#/clientes/<id>`, `#/compras/<id>`) y Clientes quedan para A y B.
- PIN: `ModalPIN {accion, alTerminar, aviso?, motivo?: {para, que}}` = `VentanaPin` (Enter acepta; Esc/Alt+V/✕ cancelan). `PedirPin(accion, motivo?)`. `VentanaPin` suma `aviso?`.
- e2e (`ayudas.ts`, sección T-DIS-06): `PANTALLAS_GESTION`, `RUTA_GESTION`, `SECCIONES_CONFIGURACION` (con la región de hoy), `barraGestion`, `irAPantallaGestion`, `volverALaCaja`, `irAConfiguracion(page, seccion?)`, `irASeccionConfiguracion`, `seccionDeRegion`, `confirmarPinGestion`, `cancelarPinGestion`, `NOMBRE_VOLVER_A_LA_CAJA`.

**Desvíos**
1. Las 6 vistas quedan con su contenido viejo dentro del marco (sin la cabecera vieja; el h1 viejo sigue). Configuración ya va por secciones con `SubNavegacion`; `TopeAnual` salió de `Cuits` a su sección.
2. Un error `pin_requerido`/`pin_bloqueado` ahora deja la ventanita abierta con el mensaje (como en la caja); antes cerraba y lo mostraba la sección. El PIN se valida 4–8 dígitos antes de enviar (igual que el backend).
3. Menú Gestión de la caja: Clientes, Productos, Compras, Cobros recibidos, Facturación pendiente, Configuración (decisión 4).
4. No se agregaron tokens de texto en px (`titulo-pantalla`, `cifra`, `nota`): todo va en em para escalar ×1,25; `text-etiqueta` no se tocó (lo usa la caja).
