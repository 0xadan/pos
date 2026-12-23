# Backend pendiente del rediseño (lienzo 00f4)

Funciones que el lienzo «POS — Todas las pantallas y flujos» (versión 00f4, 2026-12-19) muestra y que la app todavía no tiene. Por decisión del Dueño (2026-12-20), el frontend ya está hecho y el backend queda para después. Hasta que exista, la llamada del frontend avisa «Todavía no está disponible.».

Antes de programar una, revisá si toca el documento maestro. Si lo toca, primero va la propuesta (`/pos:proponer-cambio`) con la aprobación del Dueño.

Cada sección: artboard · qué hace · endpoint propuesto (método, cuerpo, respuesta) · frontend que la usa · reglas del maestro que toca.


## Consultor de precios: stock, grupo de precio y oferta vigente
- **Artboard:** CajaConsultor (Caja principal, tanda 00f4).
- **Qué hace:** al consultar un producto, además del precio muestra «Stock 18 · Grupo Coca-Cola 2,25 L» y, si hay, la insignia «Oferta: 2 × $5.800 hasta el 31/12».
- **Endpoint propuesto:** `GET /api/caja/consultor/{codigo}/extra` → `{ "stock": "18" | null, "grupo": "Coca-Cola 2,25 L" | null, "oferta": "2 × $5.800 hasta el 31/12" | null }`. Sin turno también responde. El stock en milésimas lo formatea el cliente si el backend manda el número (`stock_milesimas`); hoy el texto va armado.
- **Frontend que la usa:** `frontend/src/lib/consultorFichaApi.ts` (`consultarFichaExtra`, marcada `PENDIENTE-BACKEND`, no sale a la red) y `frontend/src/components/ModalConsultor.svelte` (hoy muestra «Stock, grupo y oferta: Todavía no está disponible.» en ámbar).
- **Reglas del maestro:** RF-19 (stock) y RF-93 (grupos) ya existen; la oferta vigente toca RF-84 (ofertas). No cambia reglas, pero conviene confirmar que el stock lo ve también el cajero (hoy «Stock» en la búsqueda es un botón aparte).


## Juntar productos en un grupo de precio («Elegir varios»)
- **Artboard:** ProdListaJuntar y ProdGrupoPanel «juntar» (Productos, tanda 00f4).
- **Qué hace:** el Dueño tilda varios productos de la lista, elige a qué precio quedan (entre los que ya tienen) y el nombre del grupo. El grupo toma el costo más alto y las etiquetas de los que cambian de precio van solas a imprimir.
- **Endpoint propuesto:** `POST /api/grupos-precio/juntar` con `{ "nombre": "Galletitas Oreo", "producto_ids": [12, 40, 41], "precio_centavos": 125000 }` → `201 { "id": 7 }`. Una sola transacción, por `cambiarPreciosTx` (RF-93, ADR 0081), con PIN no hace falta (Dueño verificado); 409 si algún producto ya está en otro grupo.
- **Frontend que la usa:** `frontend/src/lib/gestionPanelesApi.ts` (`juntarEnGrupo`), `components/productos/JuntarGrupoPanel.svelte`, `ListaProductos.svelte` (modo «Elegir varios»).
- **Reglas del maestro:** RF-93 y RN-21 (cambio de precio). No cambia reglas; reutiliza las de grupos.

## Grupos sugeridos
- **Artboard:** ProdGrupoPanel «sugeridos» (panel vacío de Grupos de precio).
- **Qué hace:** avisa qué productos parecen del mismo grupo (mismo nombre y tamaño, distinto sabor) para juntarlos con «Crear grupo».
- **Endpoint propuesto:** `GET /api/grupos-precio/sugeridos` → `[{ "nombre": "Galletitas Oreo", "detalle": "Original, Golden y Chocolate · de $1.200 a $1.250", "producto_ids": [12, 40, 41] }]`.
- **Frontend que la usa:** `gestionPanelesApi.ts` (`gruposSugeridos`), `GruposSugeridos.svelte`.
- **Reglas del maestro:** RF-93. No cambia reglas.

## «Para revisar» en el panel vacío de Productos
- **Artboard:** ProdFichaPanel «vacio».
- **Qué hace:** cuenta los productos por vencer esta semana, sin costo, con el precio sin cambiar hace más de 2 meses y sin foto.
- **Endpoint propuesto:** `GET /api/productos/para-revisar` → `[{ "filtro": "por_vencer" | "sin_costo" | "precio_viejo" | "sin_foto", "cantidad": 85, "texto": "productos sin costo cargado" }]`.
- **Frontend que la usa:** `gestionPanelesApi.ts` (`paraRevisar`), `ParaRevisar.svelte`.
- **Reglas del maestro:** RF-36 (nota de vencimiento) y RF-40. No cambia reglas.

## Grupos con costo nuevo
- **Artboard:** ProdGruposPanel (chip «Con costo nuevo») y ProdGrupoPanel (aviso «El costo subió de $1.000 a $1.050 con la compra del 18/12… Usar $1.420»).
- **Qué hace:** marca los grupos cuyo costo subió con una compra y propone el precio que da el margen de siempre. «Usar $X» lo carga en el campo precio (sin guardar).
- **Endpoint propuesto:** `GET /api/grupos-precio/costo-nuevo` → `{ "<grupo_id>": { "costo_anterior_centavos": 100000, "costo_nuevo_centavos": 105000, "fecha_compra": "2026-12-18", "precio_sugerido_centavos": 142000 } }`.
- **Frontend que la usa:** `gestionPanelesApi.ts` (`gruposConCostoNuevo`), `ListaGruposPrecio.svelte`, `FichaGrupoPrecio.svelte`.
- **Reglas del maestro:** RF-93, RF-40 (precio redondeado hacia arriba). No cambia reglas.

## Rubros: resumen, color, botón en la caja y borrar
- **Artboard:** ProdRubrosPanel y ProdRubroPanel.
- **Qué hace:** cada rubro muestra cuántos productos tiene y si tiene botón en la caja; el Dueño le elige un color (6 de la guía), prende o apaga «Botón en la caja» y puede borrar un rubro sin productos.
- **Endpoints propuestos:** `GET /api/rubros/resumen` → `[{ "id": 1, "color": "#4A6FA5" | null, "boton_en_caja": true, "productos": 120 }]`; `PUT /api/rubros/{id}/ajustes` con `{ "color": "#4A6FA5" | null, "boton_en_caja": true }` → 204; `DELETE /api/rubros/{id}` → 204 (409 si tiene productos o categorías con productos; las tablas de registro no se borran, el rubro se da de baja).
- **Frontend que la usa:** `gestionPanelesApi.ts` (`resumenRubros`, `modificarRubroAjustes`, `borrarRubro`), `RubrosCategorias.svelte`.
- **Reglas del maestro:** el «botón de rubro en la caja» y el color tocan la pantalla de caja (sección 11); hace falta una propuesta antes. El borrado se audita (RN-21).

## Stock inicial en el alta de un producto
- **Artboard:** ProdAltaVacia / ProdAltaConDatos (campo «Stock inicial»).
- **Qué hace:** al crear un producto, el Dueño puede cargar con cuánto stock arranca.
- **Endpoint propuesto:** `POST /api/productos/{id}/stock/inicial` con `{ "cantidad_milesimas": 12000 }` → 204; o el mismo campo opcional `stock_inicial_milesimas` en `POST /api/productos`. Queda como movimiento de stock «Inicial» (RF-19, RN-05).
- **Frontend que la usa:** `gestionPanelesApi.ts` (`fijarStockInicial`), `FormProducto.svelte`, `CamposPanelProducto.svelte`. El producto se crea igual; si el stock falla, avisa en ámbar «Stock inicial: Todavía no está disponible.».
- **Reglas del maestro:** RF-19 y RN-05 ya existen. No cambia reglas.

## Alta rápida de producto: IVA del costo y grupo de precio
- **Artboard:** CajaProductoNuevo (Caja principal, tanda 00f4).
- **Qué hace:** al crear un producto desde la caja con un código que no existe, el Dueño puede elegir «+ 21 %» o «+ 10,5 %» de IVA sobre el costo («Incluido» por defecto) y «Sumar a un grupo» de precio. La pantalla calcula «Costo final · Ganás · margen» y, si se escribe un margen, el precio de venta (sube al peso).
- **Lo que el backend ya recibe y el frontend manda:** `codigo`, `nombre`, `precio_venta_centavos`, `categoria_id`, `marca`, `costo_centavos`, `multiplicador`. El margen no viaja: es solo una cuenta en pantalla.
- **Falta en la API:** `POST /api/caja/ticket/producto-rapido` tiene que aceptar `iva_pb` (0, 2100 o 1050; el costo guardado sería el que se escribió y el IVA queda aparte) y `grupo_precio_id` (opcional, solo Dueño; el producto se suma al grupo en la misma transacción, con las reglas de RF-93, incluida la confirmación de «precio distinto»). Respuesta: la misma de hoy.
- **Mientras tanto:** crear con IVA distinto de «Incluido» o con grupo no manda nada y avisa en ámbar «Todavía no está disponible.» (`enviarExtrasProductoRapido`). Alternativa sin tocar el endpoint: crear y después llamar a `POST /api/grupos-precio/{id}/productos` que ya existe.
- **Frontend que la usa:** `frontend/src/lib/productoRapidoExtrasApi.ts` (`PENDIENTE-BACKEND`), `frontend/src/lib/productoRapidoCuenta.ts` (cuentas), `frontend/src/components/ModalProductoRapido.svelte`.
- **Reglas del maestro:** RF-93 (grupos de precio). El IVA del costo toca el modelo de costos de la ficha (T-DIS-23): confirmar con el Dueño dónde se guarda antes de programarlo.

## Oferta sugerida: subtítulo «Oferta porque lleva…»
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `GET /api/caja/ofertas/aviso` (Dueño y Cajero): `aviso` suma `motivo` (opcional), p. ej. «Oferta porque lleva 2 Coca-Cola 2,25 L y 200 g de Queso».
- **Frontend:** `TarjetaCruzada.svelte` y `cruzadaCaja.ts` ya lo leen; sacar la marca `PENDIENTE-BACKEND`.

## Fiado: «Límite de deuda por cliente»
- **Artboard:** ConfFiado (Configuración › Fiado, tanda 00f4).
- **Qué hace:** el Dueño fija cuánta deuda puede juntar un cliente, y ese tope se propone a cada cliente nuevo (cada ficha lo puede cambiar). Vacío = sin límite.
- **Endpoint propuesto:** `GET /api/configuracion/fiado/limite` → `{ "limite_centavos": 15000000 }` (o `null`); `PUT /api/configuracion/fiado/limite` con `{ "limite_centavos": 15000000, "pin": "…" }` (o `null` para quitarlo) → `204`. Pide el PIN del Dueño y se audita (RN-21).
- **Mientras tanto:** la fila se ve; al guardar, el límite avisa en ámbar «Todavía no está disponible.» (el resto de «Fiado» se guarda como siempre).
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`limiteFiado`, `fijarLimiteFiado`), `frontend/src/components/configuracion/Fiado.svelte`.
- **Reglas del maestro:** RF-86 y el límite de fiado por cliente ya existen; este es el valor por defecto. Confirmar con el Dueño si reemplaza o se suma a lo que hay.

## Usuarios: permisos del cajero
- **Artboard:** ConfUsuarios (botón «Permisos» de cada cajero y renglón «Puede: descuentos y abrir el cajón · Devoluciones con PIN del Dueño»).
- **Qué hace:** el Dueño elige qué puede hacer cada cajero sin pedir su PIN: descuentos, abrir el cajón y devoluciones.
- **Endpoint propuesto:** `GET /api/usuarios/{id}/permisos` → `{ "descuentos": true, "abrir_cajon": true, "devoluciones": false }`; `PUT /api/usuarios/{id}/permisos` con ese cuerpo más `{ "pin": "…" }` → `204` (PIN del Dueño, auditado).
- **Mientras tanto:** «Permisos» avisa en ámbar «Todavía no está disponible.» y el renglón de permisos no se dibuja.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`permisosCajero`, `fijarPermisosCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.
- **Reglas del maestro:** toca RN-21 (qué acciones piden el PIN del Dueño): es una regla nueva, necesita aprobación del Dueño antes de programarse.

## Usuarios: desbloquear a un cajero
- **Artboard:** ConfUsuarios (cajero con «! Bloqueado hasta 18:42», «Se equivocó 3 veces de PIN» y botón «Desbloquear»).
- **Qué hace:** levanta el bloqueo de un cajero que se equivocó de PIN, sin esperar a que termine el tiempo.
- **Endpoint propuesto:** `POST /api/usuarios/{id}/desbloquear` con `{ "pin": "…" }` (PIN del Dueño) → `204`; queda en la auditoría.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`desbloquearCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.
- **Reglas del maestro:** RN-21 (el bloqueo por PIN ya existe); solo agrega la acción manual.

## Copias de seguridad: «Hacer copia ahora» y «Recuperar una copia»
- **Artboard:** ConfBackupConectada / ConfBackupDesconectada (botones de la cabecera).
- **Qué hace:** «Hacer copia ahora» arma y sube una copia en el momento (hoy solo se hace al cerrar el turno). «Recuperar una copia» deja elegir una de la lista, pide la contraseña de las copias y restaura.
- **Endpoint propuesto:** `POST /api/backups` con `{ "pin": "…" }` → `202` con el id de la copia (entra en la misma cola que las del cierre); `POST /api/backups/{id}/restaurar` con `{ "pin": "…" }` → `202` (hoy se restaura por terminal, RF-74).
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`hacerCopiaAhora`, `recuperarCopia`), `frontend/src/components/configuracion/BackupDrive.svelte`.
- **Reglas del maestro:** RN-07 y RF-74 (restaurar); restaurar desde la pantalla es una decisión del Dueño (reemplaza los datos vigentes).

## Difundir ofertas › WhatsApp: una pieza con varias ofertas
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `POST /api/ofertas/publicacion` (solo Dueño): `{ "oferta_ids": [12, 15], "producto_ids": [3] }` (`producto_ids` opcional). No recibe `formato`: lo dibuja la pantalla.
- `200`: `{ "titulo": "2 ofertas", "texto": "…", "ofertas": [ …cada una como GET /api/ofertas/{id}/publicacion… ], "fotos": [{ "producto_id": 3, "nombre": "…", "foto_url": "…" | null }] }`. Con una sola oferta, `titulo` es el suyo. No guarda nada; para marcarlas publicadas, `POST /api/ofertas/{id}/publicada` por cada una.
- Errores: 400 `datos_invalidos` (0 o más de 6 ofertas, repetidas, más de 6 fotos, producto de baja); 404 `no_existe`; 409 `oferta_no_publicable` (no vigente o con un producto de baja).
- **Frontend:** `difundirApi.ts` `piezaConVarias` devuelve hoy `{ publicacionId }`: cambiarlo por esta respuesta.

## Difundir ofertas › WhatsApp: «Proponer con IA»
**Backend hecho; falta conectar la pantalla** (ADR 0089, propuesta 0076).
- `POST /api/ofertas/publicacion/texto-ia` (solo Dueño con su PIN): `{ "oferta_ids": [12, 15] }` → `200 { "texto": "…", "cupo": { "usados": 3, "total": 30 } }`. No guarda ni publica nada.
- Errores: 400 `datos_invalidos`; 403 `dueno_sin_verificar`; 404 `no_existe`; 409 `asistente_desactivado`, `ia_desactivada`, `ia_sin_clave`, `ia_clave_rechazada`, `asistente_ocupado`, `ia_cancelada`, `oferta_no_publicable`; 429 `cupo_agotado`; 502 `ia_numero_inventado`, `ia_sin_conexion`, `ia_respuesta_invalida`; 504 `ia_tardo`. Todo pedido que llega a la IA cuenta en el cupo, salga como salga.
- **Frontend:** `PropuestaIA` trae hoy `plantilla` y `fotosProductoIds`: el backend solo propone `texto`.

## Difundir ofertas › WhatsApp: «+ Otra foto del catálogo»
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `GET /api/ofertas/{id}/publicacion?producto_ids=3,8` (solo Dueño): la respuesta de siempre más `"fotos": [{ "producto_id", "nombre", "foto_url" | null }]`. Con varias ofertas, `producto_ids` va en el cuerpo de `POST /api/ofertas/publicacion`.
- Errores: 400 `datos_invalidos` (más de 6, repetidos, inexistente o de baja).
- La elección se guarda solo dentro de un diseño («+ Guardar este»).

## Difundir ofertas › WhatsApp: «+ Guardar este» (diseño de la pieza)
**Backend hecho; falta conectar la pantalla** (ADR 0089). Todas solo del Dueño, sin PIN.
- `GET /api/ofertas/publicacion/disenos` → `{ "disenos": [D] }`, por nombre. `D` = `{ "id", "nombre", "plantilla", "colores", "formato", "texto", "producto_ids": [], "created_at" }`.
- `POST /api/ofertas/publicacion/disenos` `{ "nombre", "plantilla", "colores"?, "formato"?, "texto"?, "producto_ids"? }` → `201 D`. Topes: nombre y plantilla 40 letras, colores 60, formato 20, texto 1000, 6 productos activos, 30 diseños. Errores: 400 `datos_invalidos`; 409 `nombre_repetido`, `disenos_llenos`.
- `POST /api/ofertas/publicacion/disenos/{id}/baja` → `204` (repetible); 404 `no_existe`.
- **Frontend:** `guardarDiseno` hoy manda `{ nombre, plantilla, colores }`, que alcanza; `nombre` y `plantilla` no pueden ir vacíos.

## Etiquetas: cartel de fábrica «Fiestas»
- **Artboard:** ProdModelos (grupo «De cartel»).
- **Estado:** los cuatro modelos de etiqueta de fábrica ya existen (migración 0064). Falta el cartel «Fiestas» (A4), que ya no se muestra hasta que exista. La etiqueta «Oferta» no lleva vigencia y «Precio grande» no lleva precio por kilo: esos datos no existen en las etiquetas.

## Teclas − y + del renglón (necesita propuesta al maestro)
- **Artboard:** CajaConTicket (renglón elegido con «− cantidad +»).
- **Qué hace:** el lienzo dibuja las teclas «−» y «+» sobre los botones de cantidad del renglón elegido.
- **Estado:** no existen en `config/atajos.json` ni en la sección 5 del maestro (solo `Supr` resta una unidad). Crearlas cambia el mapa de atajos y necesita una propuesta aprobada por el Dueño.
- **Mientras tanto:** los botones − y + se operan con mouse y táctil, y la caja muestra solo la tecla real (`Supr`, en el tacho).
- **Frontend que la usa:** `frontend/src/components/caja/CajaTicket.svelte`.
- **Reglas del maestro:** RN-15 y sección 5 (mapa de teclas).


# Lienzo 64be (2026-12-20)

Funciones nuevas que pide la versión `1797783542-64be` del lienzo. Mismo formato que arriba.

## Productos: «Avisar con» (stock mínimo por producto)
- **Artboard:** ProdFichaPanel (campo «Avisar con», junto al stock; solo el Dueño, en un producto que controla stock).
- **Qué hace:** el Dueño pone con cuántas unidades quiere que el sistema avise; el producto aparece en Reposición y en Hoy cuando quedan esas unidades o menos.
- **Endpoint propuesto:** `PUT /api/productos/{id}/stock-minimo` con `{ "unidades": 6 }` (o `null` para borrar) → 204. Que `GET /api/productos/{id}` devuelva `stock_minimo` y que Reposición y Hoy lo usen (hoy no existe ningún campo de stock mínimo en la API de productos ni en la de reposición).
- **Frontend que la usa:** `gestionPanelesApi.ts` (`fijarStockMinimo`), `FormProducto.svelte`, `CamposPanelProducto.svelte`. Al guardar con un valor escrito, el producto se guarda igual y avisa en ámbar «Avisar con: Todavía no está disponible.».
- **Reglas del maestro:** RF-19 y RN-05 (stock). Toca Reposición y Hoy: conviene una propuesta al maestro antes de programarla.

## Productos: «Vendiste 42 este mes · última compra 12/12»
- **Artboard:** ProdFichaPanel (renglón a la derecha de «Datos del producto»).
- **Qué hace:** en la ficha, el Dueño ve cuánto se vendió del producto en el mes y cuándo fue la última compra al proveedor.
- **Endpoint propuesto:** `GET /api/productos/{id}/resumen-ventas` → `{ "vendido_mes_milesimas": 42000, "ultima_compra": "2026-12-12" | null }`; el frontend arma el texto («Vendiste 42 este mes · última compra 12/12»; sin compra, solo la primera parte).
- **Frontend que la usa:** `gestionPanelesApi.ts` (`ventasYUltimaCompra`), `FormProducto.svelte`, `CamposPanelProducto.svelte`. Sin backend el renglón no se muestra (no hay datos).
- **Reglas del maestro:** solo lectura de ventas y compras (RF-19, RF-41). No cambia reglas.

## Local y equipos: «Imprimir prueba»
- **Artboard:** ConfComercio (tarjeta «Impresora de tickets») y PrimerUso paso 2.
- **Qué hace:** saca un ticket de prueba por la impresora (encabezado, acentos y corte), sin abrir el cajón.
- **Endpoint propuesto:** `POST /api/impresora/prueba` sin cuerpo → `202`. Hoy es `pos-server prueba-impresora` por terminal (no pide PIN).
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`imprimirPrueba`), `components/configuracion/LocalYEquipos.svelte`, `components/primeruso/PrimerUso.svelte`. Avisa en ámbar «Todavía no está disponible.».
- **Reglas del maestro:** RF-39 (impresora); no cambia reglas.

## Local y equipos: «Abrir cajón»
- **Artboard:** ConfComercio («Cajón de la plata») y PrimerUso paso 2.
- **Qué hace:** abre el cajón de la plata para probar la «Conexión 1 / 2». Pide el PIN del Dueño (el botón lleva candado) y queda auditado `CAJON_ABIERTO` (RN-21).
- **Endpoint propuesto:** `POST /api/impresora/cajon` con `{ "pin": "…" }` → `202`. Hoy es `pos-server prueba-impresora cajon`.
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`abrirCajon`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.
- **Reglas del maestro:** RN-21 y ADR 0018; no cambia reglas. Ojo: probar la conexión 2 sin guardar exige que el endpoint acepte `cajon_pin` opcional (`{ "pin": "…", "cajon_pin": 5 }`).

## Local y equipos: «Probar balanza» y tipo de balanza
- **Artboard:** ConfComercio (tarjeta «Balanza»).
- **Qué hace:** «Probar balanza» escribe la lista de productos y avisa cuántos salieron y dónde quedó; la línea «plu.csv · actualizada hoy 08:02 · 48 productos» sale de ese dato. «Cambiar» (tipo de balanza) elige el formato de la lista.
- **Endpoint propuesto:** `GET /api/balanza/plu/estado` → `{ "archivo": "plu.csv", "actualizada": "2026-12-20T08:02:00-03:00", "productos": 48 }`; `POST /api/balanza/plu/exportar` ya existe y puede servir de prueba; el tipo se cambia con `PUT /api/configuracion/balanza` (`formato_plu`) cuando haya más de un formato.
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`probarBalanza`, `cambiarTipoBalanza`), `LocalYEquipos.svelte`. «Elegir archivo» abre el campo de la ruta (el navegador no da rutas de disco); un selector de archivos del lado del servidor queda para después.
- **Reglas del maestro:** ADR 0050; no cambia reglas.

## Permisos del cajero a la vista (etiquetas ✓ / candado)
- **Artboard:** ConfUsuarios (una etiqueta por permiso bajo cada cajero).
- **Qué hace:** muestra, bajo cada cajero, qué puede hacer sin permiso (✓ Descuentos, ✓ Abrir el cajón) y qué pide el PIN del Dueño (candado, p. ej. Devoluciones).
- **Endpoint propuesto:** el mismo de «Usuarios: permisos del cajero» (`GET /api/usuarios/{id}/permisos`). Sin él, no se dibuja ninguna etiqueta.
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`permisosCajero`), `components/configuracion/Usuarios.svelte`.
- **Reglas del maestro:** RN-21; ver la sección «Usuarios: permisos del cajero».

## Asistente: «Armar oferta con estos»
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `POST /api/asistente/borradores/oferta` (solo Dueño): `{ "producto_ids": [12, 15] }` → `201 { "oferta": {…como POST /api/ofertas…} }`, en `BORRADOR`, origen `ASISTENTE`. Nunca se activa sola.
- Errores: 400 `datos_invalidos` (0 o más de 5, repetidos, de baja, pesable); 409 `sin_margen` (falta costo o margen, o no queda descuento), `oferta_solapada`.
- `producto_ids` para filtrar pantallas: `POST /api/asistente/mensajes` trae `"producto_ids": [..]` en la raíz, y `GET /api/asistente/conversaciones/{id}` en cada mensaje (vacío en los del Dueño). Pueden venir más de 5: la pantalla tiene que dejar elegir antes de armar la oferta.
- **Frontend:** `armarOfertaConEstos()` tiene que recibir los ids. «Ver en Informes» e «Imprimir sus etiquetas» solo navegan.

## Primer uso: saber que es la primera vez y guardar que se terminó
- **Artboard:** PrimerUso (5 pasos), PrimerUsoCobros, PrimerUsoProductos.
- **Qué hace:** la primera vez que se abre el sistema aparece la guía de 5 pasos; al terminar o saltarla no vuelve a aparecer.
- **Endpoint propuesto:** `GET /api/primer-uso` → `{ "terminado": false }` (verdadero si ya hay datos del local, una venta o se terminó la guía); `POST /api/primer-uso/terminado` con `{ "pin": "…" }` opcional → `204`. Debe quedar en la base (no en la PC) para que no vuelva al cambiar de pantalla emparejada.
- **Mientras tanto:** aparece sola solo si en esta PC no se terminó y el nombre del local está vacío; «terminado» se recuerda en `localStorage` (`pos.primerUso`). La ruta `#/primer-uso/<paso>` abre la guía a mano.
- **Frontend que la usa:** `frontend/src/lib/primerUso.ts` (`estado`, `terminar`, `debeMostrarsePrimerUso`), `App.svelte`, `components/primeruso/PrimerUso.svelte`.
- **Reglas del maestro:** ADR 0006 (primer arranque y PIN del Dueño); no cambia reglas.

## Primer uso: detectar la impresora, crear el PIN del Dueño y subir una lista
- **Artboard:** PrimerUso pasos 2, 4 y 5.
- **Qué hace:** (a) «Encontramos una impresora de tickets conectada.» necesita saber si hay impresora; (b) «Crear PIN» del Dueño desde la pantalla (hoy se crea por terminal con `pos-server dueno-pin`; la pantalla manda a «Cambiar PIN»); (c) «Subir una lista o planilla» da de alta productos desde un archivo (CSV/Excel).
- **Endpoint propuesto:** (a) `GET /api/impresora/estado` → `{ "encontrada": true }`; (b) `POST /api/dueno/pin` con `{ "pin": "…" }` solo mientras no haya Dueño con PIN; (c) `POST /api/productos/importar` (multipart `archivo`) → `{ "productos": 24, "con_error": 1 }`.
- **Frontend que la usa:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `components/primeruso/PrimerUso.svelte`.
- **Reglas del maestro:** (b) toca RN-21 y ADR 0006 (el PIN del Dueño se crea por terminal por diseño): hacer la propuesta antes de programarlo; (c) es importación nueva (RF-12/RF-40 no la describen): propuesta antes de programarla.


## Informes › Ventas: hora pico
- **Artboard:** GestInformesVentas (Gestión, lienzo 64be).
- **Qué hace:** sobre el gráfico de ventas por día dice «Hora pico: de 18 a 20 h · 31 % de las ventas» (la franja de dos horas con más ventas del período).
- **Endpoint propuesto:** `GET /api/informes/ventas/hora-pico?desde=&hasta=` → `{ "hora_desde": 18, "hora_hasta": 20, "porcentaje_pb": 3100 }` (hora argentina; `null` si no hubo ventas).
- **Frontend que la usa:** `lib/gestionPendienteApi.ts` (`horaPicoVentas`, marcada `PENDIENTE-BACKEND`) y `components/ModalInformeVentas.svelte` (hoy muestra «Hora pico: Todavía no está disponible.» en ámbar).
- **Reglas del maestro:** RF-64 (informe de ventas). No cambia reglas.

## Hoy: cantidad de cobros digitales
- **Artboard:** GestInicio («Cobrado digital · Transferencia, QR y tarjeta · 31 cobros»), Gestión, lienzo 64be.
- **Qué hace:** la tarjeta del día suma cuántos cobros digitales hubo. El monto sale de `GET /api/informes/ventas` (suma de los medios digitales); la cantidad no está en ese informe.
- **Endpoint propuesto:** `GET /api/informes/ventas` suma a cada medio `"cobros": 31`.
- **Frontend que la usa:** `views/Hoy.svelte` (hoy no dibuja la cantidad; el renglón dice solo «Transferencia, QR y tarjeta»).
- **Reglas del maestro:** RF-64. No cambia reglas.

## Mapa de productos: margen sobre el costo
- **Artboard:** GestMapaProductos (nota `gestion-f7n`: «El margen del Mapa se calcula sobre el costo, igual que en la ficha del producto»).
- **Qué hace:** la columna «Margen» del Mapa muestra el margen sobre el costo, como la ficha del producto, en lugar del margen neto sobre la venta.
- **Endpoint propuesto:** sumar a cada producto de `GET /api/informes/mapa-productos` el campo `margen_sobre_costo_pb` (ganancia ÷ costo, en puntos básicos, calculado en el backend con `shared/dinero`; `null` sin costo). El frontend no lo puede derivar: `margenNetoPb` ya descuenta comisiones y el costo no viaja.
- **Frontend que la usa:** `frontend/src/lib/rentabilidad.ts` (`filaMapa`, hoy sigue mostrando `margenNetoPb`).
- **Reglas del maestro:** RF-22 y RN-26 definen las categorías del Mapa con umbrales sobre el margen (`config/rentabilidad.json`); cambiar la base del margen mostrado no debe cambiar la clasificación. Confirmar con el Dueño qué margen se muestra antes de programarlo.
