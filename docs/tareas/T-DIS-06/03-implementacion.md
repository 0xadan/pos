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

## Integración (2026-12-14, dev-frontend)

Compartidos (rojo → verde en `components/gestion/gestion.test.ts`, +9 casos):
- `CabeceraGestion`: miga «Productos › Ficha» (`&nbsp;›&nbsp;`). `FilaGestion`: 57. `Buscador`: 54 y `invalido` (borde 2,5 rojo + halo `--color-error-halo` #F2C9C5, `aria-invalid`); `FormCompra` deja su `<style>` local.
- `app.css`: `::placeholder` #757575 en `.gestion` y `.marco-modal`; el foco de campo (borde 2,5 + halo #C9D8F2) sale de la capa y le gana a `.aro-foco :focus-visible` (los botones siguen con el aro). `.boton-secundario.boton-60` (60, 17 px, relleno 24) para «Número repetido»; la caja sigue con el de 56.
- `AvisoGestion` de un renglón: relleno 0 8 0 12, texto 15 en negrita, ✕ 18. `BarraGestion`: el ítem no se corta (dos renglones) y `leading-normal` en «Sesión: Dueño». `EstadoVacio`: ícono a la izquierda del título, `tarjeta` (PendienteVacia, tilde en círculo) e ícono `tarjeta` (CobrosRecibidosVacia).
- `Chips anchoMinimo` (72) en Impresora e Impresión, con rótulo a 8 px. `CampoGestion`: ayuda a 14 px (lienzo ProductoFicha; el boceto ConfigBalanza dice 6). `Desplegable alto={44|48}` reemplaza las clases locales de ConexionMP y CuentaEditar.

Specs: `caja-clientes` «Acepta 2» reescrita con el contrato nuevo (mismas verificaciones: alta, baja rechazada con saldo, deudores, 7 días, wa.me, movimientos BA, cobro y baja con $0); `gestion-marco` (subpantallas con miga en vez de pestañas); `compras` («Precio de venta»); `cobros-recibidos` y `cobros-recibidos-facturacion` (todo dentro de «Editar» → «Cuenta: <nombre>»); `diseno/capturas` 36–38 (fila → ficha y cuenta; `#/compras/nueva`).

Pruebas: Vitest 3595 (120 archivos) y Go en verde; `make lint` limpio. `make test-e2e` completa: parte 1 178, parte 2 125, parte 3 143 + 2 fallas por tiempo con carga (`modales-diseno-a` Pesable, `productos-etiquetas` CP-13) y 6 sin correr detrás; esas dos specs solas: 15 en verde. Lado a lado de control en `../pos-rediseno/t-dis-06/integracion/lado-*.png`.

## Correcciones de la revisión F4 (2026-12-14, dev-frontend)
Detalle en `04-revision.md`. Desvíos: (1) `teclaUsada`/`usarTecla` (`lib/volver.ts`) y `bloqueadaPorNavegador` (`teclado/instalar.ts`): el bloqueo RNF-16 cancela Alt+V siempre, y `defaultPrevented` solo dejaba a Alt+V muerto en ModalPIN y MarcoGestion; ahora Alt+V también vuelve un paso en gestión. (2) `ResultadoPin` suma `bloqueado?` (caja y gestión). (3) Backend: `EventoEmisionAbierto` devuelve `servicio.EventoEmision` (intentos, próximo, con error) para la regla de 30 s, sin migración. (4) Balanza sin cambio (solo texto).
