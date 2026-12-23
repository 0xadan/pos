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
- **Artboard:** CajaConTicket / CajaOfertaAgregada (tarjeta de oferta sugerida dentro del ticket).
- **Qué hace:** debajo del título («Papas Lays 145 g con $500 menos») dice por qué sale la oferta: «Oferta porque lleva 2 Coca-Cola 2,25 L».
- **Hoy:** el backend manda una sola frase armada («Con 2 Coca-Cola 2,25 L, Papas Lays 145 g con $500 menos.») y la tarjeta la muestra entera.
- **Endpoint propuesto:** el aviso de venta cruzada (que ya trae `titulo` y `texto`) suma `motivo` («Oferta porque lleva 2 Coca-Cola 2,25 L»), opcional.
- **Frontend que la usa:** `frontend/src/components/caja/TarjetaCruzada.svelte` (muestra `motivo` como segundo renglón cuando llegue) y `frontend/src/lib/cruzadaCaja.ts` (`motivo`, marcado `PENDIENTE-BACKEND`).
- **Reglas del maestro:** RF-84 (venta cruzada); no cambia reglas.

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
- **Artboard:** ProdPublicar (pestaña «WhatsApp», con más de una oferta tildada en «Qué ofertas»).
- **Qué hace:** arma una sola imagen y un solo texto que reúnen varias ofertas a la vez, para mandarlos juntos por WhatsApp. Hoy cada pieza lleva una oferta.
- **Endpoint propuesto:** `POST /api/ofertas/publicacion` con `{ "oferta_ids": [12, 15, 19], "formato": "ESTADO" | "CUADRADO" }` → `{ "titulo": "…", "texto": "…", "ofertas": [ …como /api/ofertas/{id}/publicacion… ] }`.
- **Mientras tanto:** con varias tildadas se usa la primera y la pantalla avisa en ámbar «Todavía no está disponible.».
- **Frontend que la usa:** `frontend/src/lib/difundirApi.ts` (`piezaConVarias`), `frontend/src/components/ofertas/PanelWhatsApp.svelte`.
- **Reglas del maestro:** RF-57 y RF-73 (publicar una oferta); no cambia reglas, amplía de una a varias.

## Difundir ofertas › WhatsApp: «Proponer con IA»
- **Artboard:** ProdPublicar (botón «Proponer con IA» bajo el texto del mensaje).
- **Qué hace:** la IA sugiere el texto del mensaje de WhatsApp con las ofertas elegidas, en tono de almacén de barrio.
- **Endpoint propuesto:** `POST /api/ofertas/publicacion/texto-ia` con `{ "oferta_ids": [12, 15] }` → `{ "texto": "…" }`. Cuenta en el cupo diario del asistente.
- **Mientras tanto:** el botón avisa en ámbar «Todavía no está disponible.» y el texto sigue siendo el de siempre.
- **Frontend que la usa:** `frontend/src/lib/difundirApi.ts` (`proponerConIA`), `frontend/src/components/ofertas/PanelWhatsApp.svelte`.
- **Reglas del maestro:** RN-24 y ADR 0058/0059 (límite diario y lista de datos que salen a Gemini). Es un uso nuevo de la IA: hacer propuesta y esperar al Dueño antes de programarlo.

## Difundir ofertas › WhatsApp: «+ Otra foto del catálogo»
- **Artboard:** ProdPublicar («Fotos de tus productos»).
- **Qué hace:** suma a la pieza la foto de otro producto del catálogo, además de las de los productos de la oferta.
- **Endpoint propuesto:** no hace falta uno nuevo: se usa `GET /api/productos/{id}/foto`; falta decidir dónde se guarda la elección (con la pieza guardada, ver «Guardar este»).
- **Mientras tanto:** el botón avisa en ámbar «Todavía no está disponible.».
- **Frontend que la usa:** `frontend/src/lib/difundirApi.ts` (`sumarFotoDelCatalogo`), `frontend/src/components/ofertas/PanelWhatsApp.svelte`.
- **Reglas del maestro:** ninguna.

## Difundir ofertas › WhatsApp: «+ Guardar este» (diseño de la pieza)
- **Artboard:** ProdPublicar (junto a los diseños de la pieza).
- **Qué hace:** guarda el diseño armado (formato, fotos y texto) para volver a usarlo la próxima vez.
- **Endpoint propuesto:** `POST /api/ofertas/publicacion/disenos` con `{ "nombre": "…", "formato": "…", "texto": "…", "producto_ids": [1, 2] }` → `201` con el diseño; `GET /api/ofertas/publicacion/disenos` → lista.
- **Mientras tanto:** el botón avisa en ámbar «Todavía no está disponible.».
- **Frontend que la usa:** `frontend/src/lib/difundirApi.ts` (`guardarDiseno`), `frontend/src/components/ofertas/PanelWhatsApp.svelte`.
- **Reglas del maestro:** ninguna; es una tabla nueva de configuración (migración nueva).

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
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `POST /api/impresora/prueba` sin cuerpo → `202 {"enviado":true}`. Solo el Dueño (Cajero: 403 `sin_permiso`). Sin PIN, sin pulso de cajón. Errores: 503 `impresora_sin_respuesta` (no salió nada; no queda pendiente), 502 `impresora_incierto` (salió una parte).
- **Frontend:** `configuracionPanelesApi.ts` (`imprimirPrueba`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Abrir cajón»
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `POST /api/impresora/cajon` `{"pin":"…","cajon_pin":2|5}` (`cajon_pin` opcional, no se guarda) → `202 {"enviado":true}`. Solo el Dueño, con PIN siempre; audita `CAJON_ABIERTO`. Errores: 503 `impresora_sin_respuesta` (no salió nada; no queda pendiente), 502 `impresora_incierto` (salió una parte): en este caso no se sabe si abrió y queda auditado. Además 400 `datos_invalidos` (conexión), 400 `pin_formato`, 403 `pin_incorrecto`, 409 `falta_dueno`, 429 por bloqueo de PIN, 500 `sin_auditar`.
- **Frontend:** `configuracionPanelesApi.ts` (`abrirCajon`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Probar balanza» y tipo de balanza
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `GET /api/balanza/plu/estado` → `{"archivo":"plu.csv","actualizada":"2026-12-20T08:02:00-03:00"|null,"productos":48,"formato":"generico-1"}`. Solo el Dueño. `actualizada` es la última vez que cambió la lista; `null` si no hay archivo. 500 `exportacion_plu_fallida` si no se puede leer.
- «Probar balanza»: `POST /api/balanza/plu/exportar` (ya estaba; devuelve `archivo`, `cantidad`, `sin_precio`, `formato`, `cambiado`).
- Tipo: `PUT /api/configuracion/balanza` (`formato_plu`), ya validado; hoy solo existe `generico-1`.
- **Frontend:** `configuracionPanelesApi.ts` (`probarBalanza`, `cambiarTipoBalanza`), `LocalYEquipos.svelte`. «Elegir archivo» abre el campo de la ruta.

## Permisos del cajero a la vista (etiquetas ✓ / candado)
- **Artboard:** ConfUsuarios (una etiqueta por permiso bajo cada cajero).
- **Qué hace:** muestra, bajo cada cajero, qué puede hacer sin permiso (✓ Descuentos, ✓ Abrir el cajón) y qué pide el PIN del Dueño (candado, p. ej. Devoluciones).
- **Endpoint propuesto:** el mismo de «Usuarios: permisos del cajero» (`GET /api/usuarios/{id}/permisos`). Sin él, no se dibuja ninguna etiqueta.
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`permisosCajero`), `components/configuracion/Usuarios.svelte`.
- **Reglas del maestro:** RN-21; ver la sección «Usuarios: permisos del cajero».

## Asistente: «Armar oferta con estos»
- **Artboard:** ConfAsistRespuesta (botones bajo la respuesta, junto a «Ver en Informes» e «Imprimir sus etiquetas»).
- **Qué hace:** arma un borrador de oferta con los productos de los que habla la respuesta.
- **Endpoint propuesto:** `POST /api/asistente/borradores/oferta` con `{ "producto_ids": [12, 15] }` → el borrador de oferta de siempre (como el que arma el asistente al pedírselo). «Ver en Informes» e «Imprimir sus etiquetas» solo navegan (`#/informes/ventas`, `#/etiquetas`) y no necesitan backend; falta que la respuesta traiga los `producto_ids` para filtrar esas pantallas.
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`armarOfertaConEstos`), `components/asistente/Conversacion.svelte`.
- **Reglas del maestro:** RN-24 y ADR 0073 (borradores del asistente); no cambia reglas.

## Primer uso: saber que es la primera vez y guardar que se terminó
- **Artboard:** PrimerUso (5 pasos), PrimerUsoCobros, PrimerUsoProductos.
- **Qué hace:** la primera vez que se abre el sistema aparece la guía de 5 pasos; al terminar o saltarla no vuelve a aparecer.
- **Endpoint propuesto:** `GET /api/primer-uso` → `{ "terminado": false }` (verdadero si ya hay datos del local, una venta o se terminó la guía); `POST /api/primer-uso/terminado` con `{ "pin": "…" }` opcional → `204`. Debe quedar en la base (no en la PC) para que no vuelva al cambiar de pantalla emparejada.
- **Mientras tanto:** aparece sola solo si en esta PC no se terminó y el nombre del local está vacío; «terminado» se recuerda en `localStorage` (`pos.primerUso`). La ruta `#/primer-uso/<paso>` abre la guía a mano.
- **Frontend que la usa:** `frontend/src/lib/primerUso.ts` (`estado`, `terminar`, `debeMostrarsePrimerUso`), `App.svelte`, `components/primeruso/PrimerUso.svelte`.
- **Reglas del maestro:** ADR 0006 (primer arranque y PIN del Dueño); no cambia reglas.

## Primer uso: detectar la impresora, crear el PIN del Dueño y subir una lista
- **(a) Backend hecho; falta conectar la pantalla:** `GET /api/impresora/estado` → `{"encontrada":true}`. Solo el Dueño; no escribe en el dispositivo.
- **(b) Crear el PIN del Dueño:** lo lleva otra tanda (toca RN-21 y ADR 0006).
- **(c) Backend hecho; falta conectar la pantalla:** `POST /api/productos/importar` (multipart `archivo`, CSV hasta 10 MiB, columnas «nombre» y «precio») → `{"productos":24,"con_error":1,"sin_cambios":0,"duplicados":0,"descartados":0,"errores":[{"fila":4,"mensaje":"…"}]}` (hasta 50 errores). Solo el Dueño. Solo da de alta; repetir el archivo no duplica. Errores: 400 `datos_invalidos` (vacío, faltan columnas, Excel: «Guardalo como CSV»), 413 archivo muy grande.
- **Frontend:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `PrimerUso.svelte`.

## Informes › Ventas: hora pico
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `GET /api/informes/ventas/hora-pico?desde=&hasta=` → `{"hora_desde":18,"hora_hasta":20,"porcentaje_pb":3100}` o `null`. Mismos permisos, período y errores que `GET /api/informes/ventas`.
- **Frontend:** `lib/gestionPendienteApi.ts` (`horaPicoVentas`, pasa a `desdeHora`/`hastaHora`/`porcentajePb`), `ModalInformeVentas.svelte`.

## Hoy: cantidad de cobros digitales
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** cada renglón de `medios` en `GET /api/informes/ventas` suma `"cobros":31` (pagos de ventas; una devolución no cuenta). Un medio devuelto entero viene con `monto_centavos` 0.
- **Frontend:** `views/Hoy.svelte`: sumar `cobros` de TRANSFERENCIA, QR y TARJETA.

## Mapa de productos: margen sobre el costo
- **Artboard:** GestMapaProductos (nota `gestion-f7n`: «El margen del Mapa se calcula sobre el costo, igual que en la ficha del producto»).
- **Qué hace:** la columna «Margen» del Mapa muestra el margen sobre el costo, como la ficha del producto, en lugar del margen neto sobre la venta.
- **Endpoint propuesto:** sumar a cada producto de `GET /api/informes/mapa-productos` el campo `margen_sobre_costo_pb` (ganancia ÷ costo, en puntos básicos, calculado en el backend con `shared/dinero`; `null` sin costo). El frontend no lo puede derivar: `margenNetoPb` ya descuenta comisiones y el costo no viaja.
- **Frontend que la usa:** `frontend/src/lib/rentabilidad.ts` (`filaMapa`, hoy sigue mostrando `margenNetoPb`).
- **Reglas del maestro:** RF-22 y RN-26 definen las categorías del Mapa con umbrales sobre el margen (`config/rentabilidad.json`); cambiar la base del margen mostrado no debe cambiar la clasificación. Confirmar con el Dueño qué margen se muestra antes de programarlo.


# Pendientes de la auditoría (2026-12-23)

## Facturas pendientes: destrabar con el número de ARCA
- **Backend hecho; falta conectar la pantalla.** En una factura `DETENIDA`, «Destrabar» pregunta «¿Ya está en ARCA?» y, si está, pide el número.
- **Contrato (solo el Dueño, con PIN):** `POST /api/fiscal/comprobantes/{id}/destrabar` `{ "pin", "motivo", "numero_arca": 123 }` → 200 `{ "resultado": "FACTURADO", "comprobante": {…} }`. 409: `no_detenida`, `numero_usado`, `numero_no_esta`, `otra_factura`, `serie_ocupada`, `consulta_fallida`, `consulta_ambigua`, con su mensaje. Sin `numero_arca`, como hasta ahora.

## Aviso «Toca probar que el backup se puede restaurar»: botón «Ya lo probé»
- **Backend hecho; falta conectar la pantalla.**
- **Contrato (solo el Dueño, con PIN):** `POST /api/backups/prueba-restauracion` `{ "pin" }` → 204. El aviso `RESTAURACION_SIN_PROBAR` se apaga por 30 días.
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** cada producto de `GET /api/informes/mapa-productos` suma `"margen_sobre_costo_pb":5000|null` (bruto, sobre el costo, como la ficha; `null` sin ventas o sin costo). La categoría no cambia.
- **Frontend:** `lib/rentabilidad.ts` (`filaMapa`).

## Cobros recibidos: «Facturar» un cobro que puede ya estar anotado
- **Backend hecho; falta conectar la pantalla.** Hasta conectarla, ese cobro no se puede facturar desde la pantalla: solo muestra el mensaje.
- **Contrato:** `POST /api/cobros-recibidos/{id}/facturar` → 409 `pago_anotado` si hay un pago anotado a mano que puede ser ese cobro. La pantalla muestra el mensaje y, con «Facturar igual», repite con `{ "confirmar": true }`. En la lista, `motivo_a_revisar` suma `pago_anotado`: «Puede ser un pago que ya anotaste».

## Elegir transferencia: el texto
- **Solo pantalla.** `ElegirTransferencia.svelte` dice «Hay más de una de $X y no sabemos cuál es». Ahora puede ser una sola y de días antes: «Puede ser una transferencia anterior. Elegila solo si es la de este cobro», con la fecha bien visible.
