# Backend pendiente del rediseño (lienzo 00f4)

Funciones que el lienzo «POS — Todas las pantallas y flujos» (versión 00f4, 2026-12-19) muestra y que la app todavía no tiene. Por decisión del Dueño (2026-12-20), el frontend ya está hecho y el backend queda para después. Hasta que exista, la llamada del frontend avisa «Todavía no está disponible.».

Antes de programar una, revisá si toca el documento maestro. Si lo toca, primero va la propuesta (`/pos:proponer-cambio`) con la aprobación del Dueño.

Cada sección: artboard · qué hace · endpoint propuesto (método, cuerpo, respuesta) · frontend que la usa · reglas del maestro que toca.


## Consultor de precios: stock, grupo de precio y oferta vigente

**Conectado (T-CERO-02)** (ADR 0086).

- `GET /api/caja/consultor/{codigo}/extra?origen=teclado|lector` (mismo `origen` que el consultor). Dueño y Cajero; sin turno.
- 200: `{"stock": "18" | "3,400 kg" | null, "stock_milesimas": 18000 | null, "grupo": "Coca-Cola 2,25 L" | null, "oferta": "2 × $5.800 hasta el 31/12" | null}`.
- Errores: los de `GET /api/caja/consultor/{codigo}` (404 `codigo_inexistente`, `generico_no_cargado`, `plu_no_cargado`; 400).
- Frontend: `consultorFichaApi.ts` (`consultarFichaExtra`) tiene que mandar `origen`.

## Juntar productos en un grupo de precio («Elegir varios»)

**Conectado (T-CERO-05)** (ADR 0086): ventana «Grupo nuevo», con aviso si el precio queda bajo el costo más alto.

- `POST /api/grupos-precio/juntar` con `{"nombre": "Galletitas Oreo", "producto_ids": [12, 40], "precio_centavos": 125000}` → 201 `{"id": 7}`. Solo el Dueño.
- El precio tiene que ser el de alguno de los elegidos; el costo del grupo es el más alto. De 2 a 200, sin repetir.
- Frontend: avisar antes de juntar si el precio elegido queda por debajo del costo más alto de los elegidos (el backend no lo frena).
- Errores: 400 `datos_invalidos`; 404 `no_existe`; 409 `ya_en_grupo`, `solo_normales`, `grupo_repetido` (nombre), producto dado de baja.

## Grupos sugeridos

**Conectado (T-CERO-05)** (ADR 0086): al pie de la lista de grupos.

- `GET /api/grupos-precio/sugeridos` → `[{"nombre": "Yogur Ser 190 g", "detalle": "Frutilla y Vainilla · de $1.200 a $1.250", "producto_ids": [1, 2]}]` (hasta 20). Solo el Dueño. «Crear grupo» llama a `juntar`.

## «Para revisar» en el panel vacío de Productos

**Conectado (T-CERO-05)** (ADR 0086): botones «Para revisar» arriba de la lista de Productos.

- `GET /api/productos/para-revisar` → `[{"filtro": "por_vencer"|"sin_costo"|"precio_viejo"|"sin_foto", "cantidad": 85, "texto": "productos sin costo cargado"}]` (los que dan 0 no salen). Solo el Dueño.
- Para abrir la lista: `GET /api/productos?revisar=<filtro>` y `GET /api/productos/total?revisar=<filtro>` (con los demás filtros; solo el Dueño, 403 `sin_permiso`).
- `por_vencer` son los que tienen nota de vencimiento (la nota no tiene fecha).

## Grupos con costo nuevo

**Conectado (T-CERO-05)** (ADR 0086): «Costo nuevo» en la lista y aviso en la ficha del grupo.

- `GET /api/grupos-precio/costo-nuevo` → `{"7": {"costo_anterior_centavos": 100000, "costo_nuevo_centavos": 105000, "fecha_compra": "2026-12-18", "precio_sugerido_centavos": 142000}}` (`{}` si no hay). Solo el Dueño. No escribe nada.
- Solo avisa si el costo actual del grupo es el que dejó una compra o boleta posterior al último cambio de precio.

## Rubros: resumen, color, botón en la caja y borrar

**Conectado (T-CERO-05)** (ADR 0086), salvo el color del rubro, que queda afuera a propósito (se manda el que ya tiene).

- `GET /api/rubros/resumen` → `[{"id": 1, "color": "#4A6FA5" | null, "boton_en_caja": true, "productos": 120}]` (rubros activos). Dueño y Cajero.
- `PUT /api/rubros/{id}/ajustes` con `{"color": "#4A6FA5" | null, "boton_en_caja": true}` (los dos obligatorios) → 204. Solo el Dueño. 400 si el color no es uno de los 7 de la guía; 404.
- `DELETE /api/rubros/{id}` → 204 (repetirlo, también). Solo el Dueño. 409 `tiene_activos`, `rubro_en_cuit` o `rubro_en_cuenta` (una cuenta de cobro activa lo usa); 404.
- Con el botón apagado, `GET /api/caja/panel` no trae las categorías de ese rubro (siguen en «Más usados»).

## Stock inicial en el alta de un producto

**Conectado (T-CERO-05)** (ADR 0086): campo «Stock inicial» del alta.

- `POST /api/productos/{id}/stock/inicial` con `{"cantidad_milesimas": 12000}` → 204. Solo el Dueño verificado con PIN. Repetir la misma cantidad da 204 sin sumar.
- Errores: 400 `datos_invalidos`; 403 `sin_permiso` o `dueno_sin_verificar`; 404; 409 `stock_no_controlado`, `stock_con_movimientos`.

## Alta rápida de producto: IVA del costo y grupo de precio

**Conectado (T-CERO-02)** (ADR 0086).

- `POST /api/caja/ticket/producto-rapido` acepta además `iva_pb` (0, 2100 o 1050), `grupo_precio_id` y `confirmar_diferencia`. Respuesta: la de siempre. Solo el Dueño puede mandarlos (403 `sin_permiso`).
- Con `iva_pb` > 0, `costo_centavos` es el precio sin IVA y se guarda el final (RF-92). Sin costo: 400.
- Con grupo: si el precio (o el costo escrito) difiere, 409 `precio_distinto` y no se crea nada; con `confirmar_diferencia: true` toma precio y costo del grupo. 404 si el grupo no existe.
- Frontend: `productoRapidoExtrasApi.ts` tiene que mandar los tres campos en el mismo pedido.

## Oferta sugerida: subtítulo «Oferta porque lleva…»
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `GET /api/caja/ofertas/aviso` (Dueño y Cajero): `aviso` suma `motivo` (opcional), p. ej. «Oferta porque lleva 2 Coca-Cola 2,25 L y 200 g de Queso».
- **Frontend:** Conectado (T-CERO-02): la tarjeta muestra `motivo` (a menos de 1280 px pasa abajo).

## Fiado: «Límite de deuda por cliente»
- **Artboard:** ConfFiado (Configuración › Fiado, tanda 00f4).
- **Estado:** Backend hecho; alta de cliente **Conectado (T-CERO-07)**; falta Configuración › Fiado (ADR 0087).
- `GET /api/configuracion/fiado/limite` → `200 {"limite_centavos": n|null}` (también el Cajero).
- `PUT /api/configuracion/fiado/limite` `{"limite_centavos": n|null, "pin"?}` → `204`; `null` lo quita. Errores: `409 pin_requerido`, `403 pin_incorrecto`, `429 pin_bloqueado`, `400 datos_invalidos` (0, negativo, decimales, más de 10000000000 o campo ausente). Solo con el PIN del Dueño.
- `POST /api/clientes` sin `limite_centavos` (o `null`) toma el valor por defecto; si se manda (incluido 0), se respeta, y a un Cajero le pide PIN si difiere del por defecto.
- **Conectado (T-CERO-07):** `ModalCliente` propone el valor por defecto y, si no se toca, no lo manda.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`limiteFiado`, `fijarLimiteFiado`), `frontend/src/components/configuracion/Fiado.svelte`.

## Usuarios: permisos del cajero
- **Artboard:** ConfUsuarios (botón «Permisos» de cada cajero y renglón «Puede: descuentos y abrir el cajón · Devoluciones con PIN del Dueño»).
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0087, propuesta 0074).
- `GET /api/usuarios/{id}/permisos` → `200 {"descuentos": bool, "abrir_cajon": bool, "devoluciones": bool}`. Errores: `404 no_existe`, `409 es_dueno`.
- `PUT /api/usuarios/{id}/permisos` con los tres campos (obligatorios) y `"pin"?` → `204`; PIN del Dueño, auditado. Errores: `400`, `403 pin_incorrecto`, `404`, `409 pin_requerido` / `es_dueno`, `429`.
- Con el permiso, `POST /api/caja/ticket/ajustes` (DESCUENTO), `POST /api/caja/cajon/abrir`, y `POST /api/ventas/{id}/devoluciones` funcionan sin `pin`. La devolución responde `409 pin_requerido` igual si deja la venta anulada o si lo devuelto, sumando lo anterior, pasa la mitad del total; `POST /api/caja/senas-envases/devolucion` pide PIN siempre: la pantalla tiene que pedir el PIN cuando reciba ese código, tenga o no el permiso.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`permisosCajero`, `fijarPermisosCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.

## Usuarios: desbloquear a un cajero
- **Artboard:** ConfUsuarios (cajero con «! Bloqueado hasta 18:42» y botón «Desbloquear»).
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0087).
- `POST /api/usuarios/{id}/desbloquear` `{"pin"?}` → `204`; PIN del Dueño, auditado. Errores: `403 pin_incorrecto`, `404 no_existe`, `409 pin_requerido` / `es_dueno`, `429 pin_bloqueado` (con un cajero operando, los PIN malos cuentan contra él; si el bloqueado es quien opera, primero entra el Dueño).
- El bloqueo ya viene en `GET /api/usuarios` (`bloqueado_hasta`). No se informa la cantidad de intentos: bloqueado son siempre 5.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`desbloquearCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.

## Copias de seguridad: «Hacer copia ahora» y «Recuperar una copia»
- **Artboard:** ConfBackupConectada / ConfBackupDesconectada (botones de la cabecera).
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0087, propuesta 0074).
- `POST /api/backups` `{"pin"?}` → `202 {"id", "sube_a_drive"}`. Errores: `403`, `409 pin_requerido` / `falta_frase` / `copia_en_curso`, `429`, `500 copia_fallida`.
- `GET /api/backups`: cada copia trae `origen` (`CIERRE_Z` | `MANUAL`) y `turno_id` es `null` en las hechas a mano; `backupDrive.ts` hoy muestra «Turno N» y tiene que contemplarlo.
- `POST /api/backups/{id}/restaurar/preparar` `{"pin", "frase"}` → `200 {"restauracion_id", "copia_de", "perdidas": {"ventas", "facturas", "movimientos_cuenta"}, "avisos": [..], "vence_en"}`. Solo el Dueño, con PIN siempre. Errores: `400`, `403 pin_incorrecto` / `frase_incorrecta`, `404 no_existe`, `409 pin_requerido` / `no_ahora` / `copia_danada` / `copia_incompatible` / `restauracion_en_curso`, `429`.
- `POST /api/backups/restaurar/confirmar` `{"pin", "restauracion_id", "confirmacion": "VOLVER"}` → `202 {"estado": "reiniciando"}`; el servidor se reinicia. Errores: `400 falta_confirmar`, `403`, `409 no_ahora` / `preparacion_vencida`, `429`.
- `GET /api/backups/restauracion` → `200 {"resultado": null | {"estado": "restaurada"|"fallida", "motivo"?, "en", "avisos": [..]}}`. La pantalla espera a que el servidor vuelva, muestra esto y, si hace falta, se empareja de nuevo.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`hacerCopiaAhora`, `recuperarCopia`), `frontend/src/components/configuracion/BackupDrive.svelte`.

## Difundir ofertas › WhatsApp: una pieza con varias ofertas
**Conectado (T-CERO-05)** (ADR 0089). «Publicar en WhatsApp»: hasta 6 vigentes tildadas; `difundirApi.piezaConVarias` devuelve la respuesta real.
- `POST /api/ofertas/publicacion` (solo Dueño): `{ "oferta_ids": [12, 15], "producto_ids": [3] }` (`producto_ids` opcional). No recibe `formato`: lo dibuja la pantalla.
- `200`: `{ "titulo": "2 ofertas", "texto": "…", "ofertas": [ …cada una como GET /api/ofertas/{id}/publicacion… ], "fotos": [{ "producto_id": 3, "nombre": "…", "foto_url": "…" | null }] }`. Con una sola oferta, `titulo` es el suyo. No guarda nada; para marcarlas publicadas, `POST /api/ofertas/{id}/publicada` por cada una.
- Errores: 400 `datos_invalidos` (0 o más de 6 ofertas, repetidas, más de 6 fotos, producto de baja); 404 `no_existe`; 409 `oferta_no_publicable` (no vigente o con un producto de baja).
- **Frontend:** `difundirApi.ts` `piezaConVarias` devuelve hoy `{ publicacionId }`: cambiarlo por esta respuesta.

## Difundir ofertas › WhatsApp: «Proponer con IA»
**Conectado (T-CERO-05)** (ADR 0089, propuesta 0076). Botón «Proponer el texto con IA» (pide el PIN del Dueño si hace falta; reemplaza solo el texto).
- `POST /api/ofertas/publicacion/texto-ia` (solo Dueño con su PIN): `{ "oferta_ids": [12, 15] }` → `200 { "texto": "…", "cupo": { "usados": 3, "total": 30 } }`. No guarda ni publica nada.
- Errores: 400 `datos_invalidos`; 403 `dueno_sin_verificar`; 404 `no_existe`; 409 `asistente_desactivado`, `ia_desactivada`, `ia_sin_clave`, `ia_clave_rechazada`, `asistente_ocupado`, `ia_cancelada`, `oferta_no_publicable`; 429 `cupo_agotado`; 502 `ia_numero_inventado`, `ia_sin_conexion`, `ia_respuesta_invalida`; 504 `ia_tardo`. Todo pedido que llega a la IA cuenta en el cupo, salga como salga.
- **Frontend:** `PropuestaIA` trae hoy `plantilla` y `fotosProductoIds`: el backend solo propone `texto`.

## Difundir ofertas › WhatsApp: «+ Otra foto del catálogo»
**Conectado (T-CERO-05)** (ADR 0089). En «Publicar en WhatsApp», con una oferta (plantillas de un producto) o con varias.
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

**Conectado (T-CERO-05)** (ADR 0086): «Avisar cuando queden» en la ficha y el alta.

- `PUT /api/productos/{id}/stock-minimo` con `{"unidades": 6}` o `{"unidades": null}` → 204. Solo el Dueño. De 0 a 1.000.000.
- Errores: 400; 404; 409 `stock_no_controlado` (solo al poner un número).
- `GET /api/productos/{id}` (y la lista) suman `stock_minimo` (entero o `null`).
- `GET /api/reposicion` suma a cada ítem `stock_minimo_milesimas`; con mínimo, `stock_aviso_milesimas` es ese número, y entran además los que están en el mínimo o abajo sin ventas (`vendido_milesimas` 0). En el mínimo o abajo, la cantidad sugerida es la mayor entre lo vendido y lo que falta (al menos 1).

## Productos: «Vendiste 42 este mes · última compra 12/12»

**Conectado (T-CERO-05)** (ADR 0086): bloque «Ventas y compras» de la ficha.

- `GET /api/productos/{id}/resumen-ventas` → `{"vendido_mes_milesimas": 42000, "ultima_compra": "2026-12-12" | null}`. Solo el Dueño. 404.
- Mes calendario de Argentina, neto de devoluciones, en unidades (con packs); las compras anuladas no cuentan.

## Local y equipos: «Imprimir prueba»
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `POST /api/impresora/prueba` sin cuerpo → `202 {"enviado":true}`. Solo el Dueño (Cajero: 403 `sin_permiso`). Sin PIN, sin pulso de cajón. Errores: 409 `impresora_ocupada` (ya hay otra prueba), 503 `impresora_sin_respuesta` (no salió nada; el sistema no reintenta), 502 `impresora_incierto` (salió una parte).
- **[Persona]:** probar en la TM-T20II real, sin papel o con la tapa abierta, si acepta los bytes y los saca después.
- **Frontend:** `configuracionPanelesApi.ts` (`imprimirPrueba`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Abrir cajón»
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** `POST /api/impresora/cajon` `{"pin":"…","cajon_pin":2|5}` (`cajon_pin` opcional, no se guarda) → `202 {"enviado":true}`. Solo el Dueño, con PIN siempre; audita `CAJON_ABIERTO`. Errores: 503 `impresora_sin_respuesta` (no salió nada; no queda pendiente), 502 `impresora_incierto` (salió una parte): en este caso no se sabe si abrió y queda auditado. También 409 `impresora_ocupada`. Además 400 `datos_invalidos` (conexión), 400 `pin_formato`, 403 `pin_incorrecto`, 409 `falta_dueno`, 429 por bloqueo de PIN, 500 `sin_auditar` (el mensaje dice si se abrió o no se sabe).
- **Frontend:** `configuracionPanelesApi.ts` (`abrirCajon`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Probar balanza» y tipo de balanza
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088). Productos › Balanza e importar ya usa `plu/estado` y `plu/exportar` (T-CERO-05).
- **Contrato:** `GET /api/balanza/plu/estado` → `{"archivo":"plu.csv","actualizada":"2026-12-20T08:02:00-03:00"|null,"productos":48,"formato":"generico-1"}`. Solo el Dueño. `actualizada` es la última vez que cambió la lista; `null` si no hay archivo. 500 `exportacion_plu_fallida` si no se puede leer.
- «Probar balanza»: `POST /api/balanza/plu/exportar` (ya estaba; devuelve `archivo`, `cantidad`, `sin_precio`, `formato`, `cambiado`).
- Tipo: `PUT /api/configuracion/balanza` (`formato_plu`), ya validado; hoy solo existe `generico-1`.
- **Frontend:** `configuracionPanelesApi.ts` (`probarBalanza`, `cambiarTipoBalanza`), `LocalYEquipos.svelte`. «Elegir archivo» abre el campo de la ruta.

## Permisos del cajero a la vista (etiquetas ✓ / candado)
- **Artboard:** ConfUsuarios (una etiqueta por permiso bajo cada cajero).
- **Estado:** Backend hecho; falta conectar la pantalla: `GET /api/usuarios/{id}/permisos` (ver «Usuarios: permisos del cajero»).
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`permisosCajero`), `components/configuracion/Usuarios.svelte`.

## Asistente: «Armar oferta con estos»
**Backend hecho; falta conectar la pantalla** (ADR 0089).
- `POST /api/asistente/borradores/oferta` (solo Dueño): `{ "producto_ids": [12, 15] }` → `201 { "oferta": {…como POST /api/ofertas…} }`, en `BORRADOR`, origen `ASISTENTE`. Nunca se activa sola.
- Errores: 400 `datos_invalidos` (0 o más de 5, repetidos, de baja, pesable); 409 `sin_margen` (falta costo o margen, o no queda descuento), `oferta_solapada`.
- `producto_ids` para filtrar pantallas: `POST /api/asistente/mensajes` trae `"producto_ids": [..]` en la raíz, y `GET /api/asistente/conversaciones/{id}` en cada mensaje (vacío en los del Dueño). Pueden venir más de 5: la pantalla tiene que dejar elegir antes de armar la oferta.
- **Frontend:** `armarOfertaConEstos()` tiene que recibir los ids. «Ver en Informes» e «Imprimir sus etiquetas» solo navegan.

## Primer uso: saber que es la primera vez y guardar que se terminó
- **Artboard:** PrimerUso (5 pasos), PrimerUsoCobros, PrimerUsoProductos.
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0087).
- `GET /api/primer-uso` → `200 {"terminado": bool}` (verdadero si se terminó la guía, hay una venta o hay datos del local).
- `POST /api/primer-uso/terminado` sin cuerpo y sin PIN → `204`; repetirlo no cambia nada.
- **Frontend que la usa:** `frontend/src/lib/primerUso.ts` (`estado`, `terminar`, `debeMostrarsePrimerUso`), `App.svelte`, `components/primeruso/PrimerUso.svelte`.

## Primer uso: detectar la impresora, crear el PIN del Dueño y subir una lista
- **(a) Backend hecho; falta conectar la pantalla:** `GET /api/impresora/estado` → `{"encontrada":true}`. Solo el Dueño; no escribe en el dispositivo.
- **(b) Crear el PIN del Dueño:** lo lleva otra tanda (toca RN-21 y ADR 0006).
- **(c) Backend hecho; falta conectar la pantalla:** `POST /api/productos/importar` (multipart `archivo`, CSV hasta 10 MiB y 20.000 filas, importes a la argentina («1.200» son mil doscientos), columnas «nombre» y «precio») → `{"productos":24,"con_error":1,"sin_cambios":0,"duplicados":0,"descartados":0,"errores":[{"fila":4,"mensaje":"…"}]}` (hasta 50 errores). Solo el Dueño. Solo da de alta; repetir el archivo no duplica. Dos filas sin código con el mismo nombre y distinto precio van a `errores`. Errores: 400 `datos_invalidos` (vacío, faltan columnas, Excel: «Guardalo como CSV»), 413 archivo muy grande o más de 20.000 filas.
- **Frontend:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `PrimerUso.svelte`.
- **Artboard:** PrimerUso pasos 2, 4 y 5.
- **Qué hace:** (a) «Encontramos una impresora de tickets conectada.» necesita saber si hay impresora; (b) «Crear PIN» del Dueño desde la pantalla (hoy se crea por terminal con `pos-server dueno-pin`; la pantalla manda a «Cambiar PIN»); (c) «Subir una lista o planilla» da de alta productos desde un archivo (CSV/Excel).
- **Endpoint propuesto:** (a) `GET /api/impresora/estado` → `{ "encontrada": true }`; (b) **Backend hecho; falta conectar la pantalla** (ADR 0087): `POST /api/dueno/pin` `{"pin"}` → `204`, sin sesión, solo mientras el Dueño no tenga PIN (después `409 pin_ya_configurado` siempre; `400 pin_formato`); la pantalla sin emparejar sabe que falta porque `POST /api/sesion/emparejar` responde `409 falta_dueno`, y después de crearlo empareja con ese PIN; (c) `POST /api/productos/importar` (multipart `archivo`) → `{ "productos": 24, "con_error": 1 }`.
- **Frontend que la usa:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `components/primeruso/PrimerUso.svelte`.
- **Reglas del maestro:** (b) propuesta 0074; (c) es importación nueva (RF-12/RF-40 no la describen): propuesta antes de programarla.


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
- **Conectado (T-CERO-04).**
- **Contrato (solo el Dueño, con PIN):** `POST /api/backups/prueba-restauracion` `{ "pin" }` → 204. El aviso `RESTAURACION_SIN_PROBAR` se apaga por 30 días.
- **Estado:** Backend hecho; falta conectar la pantalla (ADR 0088).
- **Contrato:** cada producto de `GET /api/informes/mapa-productos` suma `"margen_sobre_costo_pb":5000|null` (bruto, sobre el costo, como la ficha; `null` sin ventas, sin costo o si alguna línea no tenía el costo cargado). La categoría no cambia.
- **Frontend:** `lib/rentabilidad.ts` (`filaMapa`).

## Cobros recibidos: «Facturar» un cobro que puede ya estar anotado
- **Backend hecho; falta conectar la pantalla.** Hasta conectarla, ese cobro no se puede facturar desde la pantalla: solo muestra el mensaje.
- **Contrato:** `POST /api/cobros-recibidos/{id}/facturar` → 409 `pago_anotado` si hay un pago anotado a mano que puede ser ese cobro. La pantalla muestra el mensaje y, con «Facturar igual», repite con `{ "confirmar": true }`. En la lista, `motivo_a_revisar` suma `pago_anotado`: «Puede ser un pago que ya anotaste».

## Elegir transferencia: el texto
- **Hecho en T-CERO-03** (texto cambiado, con la fecha de cada transferencia en negrita). Antes: `ElegirTransferencia.svelte` dice «Hay más de una de $X y no sabemos cuál es». Ahora puede ser una sola y de días antes: «Puede ser una transferencia anterior. Elegila solo si es la de este cobro», con la fecha bien visible.

# Funciones nuevas del lienzo «desde cero» (2026-12-23)

## N1 · Descartar un ticket en espera (T-NUE-01)
- **Conectado (T-CERO-02)** (propuesta 0079).
- **Contrato:** `POST /api/ventas/{id}/descartar` `{ "motivo": "no_lo_lleva" | "error_carga" | "otro" }` → 204.
- **Errores:** 400 `datos_invalidos` (motivo); 404 `no_existe` (incluye el ticket de otro dispositivo); 409 `sin_turno`, `transicion_invalida` (no está en espera), `cobro_en_curso`, `cobro_parcial` o `pago_sin_cerrar`.
- **Permisos:** Cajero y Dueño, sin PIN. Audita `TICKET_CANCELADO` con `motivo` (el texto) y `en_espera: true`.

## N3 · Nota en el ticket (T-NUE-02)
- **Conectado (T-CERO-02)** (propuesta 0080, migración 0075).
- **Contrato:** `PUT /api/ventas/{id}/nota` `{ "nota": "retira a las 18" }` → 200 `{ "venta": {…} }`. Vacía (`""`) la borra. Se juntan espacios y saltos de línea; máximo 120 letras.
- Toda venta que devuelve la API (ticket, espera, detalle) suma `"nota": "…" | null`.
- **Errores:** 400 `datos_invalidos`; 404 `no_existe`; 409 `sin_turno`, `transicion_invalida` (no es el ticket abierto), `cobro_en_curso`, `cobro_parcial` o `pago_sin_cerrar`.
- **Permisos:** Cajero y Dueño.

## N5 · Deshacer el último renglón quitado (T-NUE-03)
- **Conectado (T-CERO-02)** (propuesta 0081).
- **Contrato:** `POST /api/ventas/{id}/items/{item_id}/restaurar`, sin cuerpo → 200 `{ "venta": {…} }`. `item_id` es el renglón sobre el que se hizo Supr; deshace ese solo Supr (una unidad o la línea entera, con sus descuentos).
- **Errores:** 400 `datos_invalidos`; 409 `sin_deshacer` («Ya no se puede deshacer. Cargalo de nuevo.»: se cargó otra cosa, ya se deshizo, el renglón no es el último quitado, el ticket ya no es el abierto o el servidor se reinició), `sin_turno`, `cobro_en_curso`, `cobro_parcial` o `pago_sin_cerrar`.
- **Permisos:** Cajero y Dueño, sin PIN. Audita `ITEM_RESTAURADO` (falta su nombre legible en Informes › Auditoría).

## N2 · Buscar ventas por medio de pago y por cliente (T-NUE-04)
- **Backend hecho; falta conectar la pantalla.**
- **Contrato:** `GET /api/ventas` suma `medio=efectivo|transferencia|qr|tarjeta|fiado` (también en mayúsculas) y `cliente_id=N`, que se combinan con `desde`, `hasta`, `numero_ticket`, `total_centavos` y `limite`. Misma respuesta. Se filtra en la base, antes del límite (50 por defecto, máximo 200).
- **Qué cuenta:** `medio` trae las ventas con al menos un pago aprobado por ese medio (una mixta aparece en cada uno); `cliente_id`, las ventas con ese cliente asignado, hayan sido fiadas o no.
- **Errores:** 400 `datos_invalidos`. **Permisos:** los del listado (Cajero y Dueño).

## N6 · Conteo billete por billete (T-NUE-05)
- **Conectado (T-CERO-04)** (migración 0076, tabla `arqueo_detalle` de solo agregado). La pantalla manda el detalle; «Cierres anteriores» no lo muestra (la lámina no lo dibuja).
- **Contrato:** `POST /api/caja/turno/cierre-z` y `POST /api/caja/turno/cierre-z/previa` suman el campo opcional `"detalle": [{ "valor_centavos": 2000000, "cantidad": 6 }, { "monedas_centavos": 30000 }]`. La previa solo lo valida; el Z lo guarda.
- **Respuestas:** el Z y cada elemento de `GET /api/caja/cierres` suman `"detalle": [...] | null` (la previa no cambia). El cierre impreso no cambia.
- **Reglas:** la suma tiene que ser exactamente `contado_efectivo_centavos`; cada valor una sola vez; como mucho un renglón de monedas; hasta 30 renglones.
- **Errores:** 400 `datos_invalidos` («El conteo de billetes no suma lo que declaraste.» o «El conteo de billetes no es válido.»), además de los del cierre. Con error no se cierra.
- **Permisos:** los del cierre.

## N12 · Mensaje al pie del ticket (T-NUE-11)
- **Backend hecho; falta conectar la pantalla** (propuesta 0082).
- **Contrato:** la sección `comercio` de configuración (`GET` y `PUT /api/configuracion/comercio`) suma `"mensaje_pie": "¡Gracias por su compra!"`, hasta 42 letras. `""` lo borra; si el `PUT` no trae el campo, se conserva el vigente. Se aplica en el acto, desde el ticket siguiente.
- **Errores:** los de la sección (datos inválidos) con más de 42 letras o caracteres de control. **Permisos:** los de Configuración (Dueño).
- **Pantalla:** mandar el campo junto con nombre, dirección y teléfono, con tope de 42 letras en el cuadro.

## Importar desde StarPOS por pantalla (T-NUE-06, N8)
- **Conectado (T-CERO-05).** Todo es solo Dueño (sin PIN) y sin estado: el archivo se vuelve a subir en cada paso.
- **Entrada común:** `multipart/form-data` con `archivo` y, opcional, `opciones` (JSON): `{"separador": ","|";", "codificacion": "UTF-8"|"Windows-1252", "mapeo": {"barra": "codigo", "nombre": "descripcion", "precio": "precio"}, "actualizar_existentes": false, "sumar_iva_al_costo": true, "incluir_inactivos": false}`. Campos del mapeo: `referencia`, `barra`, `nombre`, `precio`, `costo`, `iva`, `categoria_nombre`, `marca_nombre`, `tipo`, `activo` (no hay Stock ni Proveedor: se dibujan como «No se trae»). Errores: 400 `datos_invalidos` con su mensaje, 413 archivo muy grande.
- **Pasos 1 y 2:** `POST /api/catalogo/importar/starpos/analizar` → 200 `{"codificacion", "separador", "columnas": [..], "mapeo_sugerido": {campo: columna}, "filas_total", "primeras_filas": [[..]] (hasta 10)}`. Si al sugerido le falta `nombre` o `precio`, la pantalla deja «Seguir» apagado.
- **Paso 3:** `POST /api/catalogo/importar/starpos/previsualizar` (ya existía) → suma `totales.nuevos`, `totales.existentes`, `totales.con_error`, `totales.descartados` y `detalle[].estado` = `nuevo` | `existe` | `descartado` (lo cubre un genérico, o inactivo) | `error`, con el motivo en `mensaje`. Un código con letras no es error: entra con código nuevo (RF-49), con `renumerado: true` y el aviso en `mensaje`.
- **Categoría sugerida (paso 3, con la IA prendida):** `POST /api/ia/categorizacion/sugerir-filas` `{"filas": [{"fila": 2, "nombre": "..", "marca": ""}]}` (1 a 100 filas; pedir por tandas, las visibles) → 200 `{"sugerencias": [{"fila","rubro_id","rubro","categoria_id"|null,"categoria","marca","confianza_pb"}], "sin_sugerencia": [{"fila","motivo"}]}`. No guarda nada. Errores: los de `.../categorizacion/sugerir` (409 IA apagada o sin clave, 409 `sugiriendo_categorias`, 400).
- **Paso 4:** `POST /api/catalogo/importar/starpos` (ya existía) y `.../exportar` para «Descargar el resumen» (se le manda el JSON recibido). «Códigos que cambiaron» = filas con `renumerado: true` o `estado: "descartado"`. La tabla de rubro, categoría y marca para aceptar usa lo que ya existe: `POST /api/ia/categorizacion/sugerir` y `POST /api/catalogo/categorizacion/aplicar` (RF-62: nada se guarda sin confirmar).
- **Diferencias con lo propuesto:** se usan las rutas que ya existían (no `/api/importador/...`); las categorías del archivo se siguen creando en Almacén; los prefijos que van a un genérico son los de `config/importador_starpos.json` (`Ver`, `HU`), no `Fia` ni `Pan`.

## Diagnóstico en pantalla (T-NUE-12, N13, ADR 0092)
- **Backend hecho; falta conectar la pantalla.** Solo Dueño, sin PIN.
- `GET /api/diagnostico` → 200 `{"renglones": [{"que", "estado": "OK"|"FALLA"|"AVISO", "detalle"}]}`. `que`, en este orden: `impresora`, `cajon`, `internet`, `mercado_pago`, `arca`, `drive`, `reloj`, `ultima_copia`, `disco`, `ups`, `version`. Solo si algo está mal se suman al final `udev`, `grupos`, `cups` y `carpetas` (la pantalla tiene que mostrar renglones que no conoce con su `detalle`). Los rótulos los pone la pantalla. «Revisar todo de nuevo» es volver a pedirlo.
- `POST /api/diagnostico/imprimir` → 202 `{"enviado": true}`; 502 `impresora_incierto`; 503 `impresora_sin_respuesta`.
- **Diferencias con la lámina:** ARCA no dice «conectado» (no se consulta a ARCA para esto: informa certificado y facturas trabadas); el cajón se deduce de la impresora; «Internet» es si la PC tiene red.

## N9 · Pagos que se repiten (T-NUE-07)
**Conectado (T-CERO-06)** (Compras › Pagos): «Se repite» al anotar y aviso «Se anotó el de …» al marcar pagado.
- **Ruta:** la agenda ya vive en `/api/pagos-pendientes` (el lienzo la llamaba de otra forma). Solo el Dueño, sin PIN.
- **Alta:** `POST /api/pagos-pendientes` suma `"repite": "mensual" | null` (o sin el campo). Otro valor: 400 `datos_invalidos`. Repetir la clave cambiando `repite`: 409 `solicitud_repetida`. Las claves que empiezan con `repite:` están reservadas (400).
- **Respuestas:** todo pago suma `"repite": "mensual" | null`.
- **Marcar pagado:** `POST /api/pagos-pendientes/{id}/pagado` suma `"siguiente": {"id": 12, "vence": "2027-01-31"}` cuando anota el del mes siguiente; si no, el campo no viene. No se anota si el pago no se repite o el proveedor está dado de baja. El vencimiento sale del vencimiento anterior (no de hoy) y respeta el día elegido al anotarlo (31 → 28/02 → 31/03).
- **Cortar la repetición:** anular el pendiente (`…/anular`).

## N17 · Deshacer un pago marcado pagado (T-NUE-08)
**Conectado (T-CERO-06)** (Compras › Pagos): «Deshacer» en «Últimos pagados» y en «Pagos cerrados»; la confirmación aclara que la caja no se revierte.
- **Ruta:** `POST /api/pagos-pendientes/{id}/reabrir` · cuerpo vacío o `{}`. Solo el Dueño, sin PIN, queda auditado.
- **Respuesta:** 200 con el pago `PENDIENTE` que reemplaza al reabierto. **Tiene otro `id`**: `reabre_pago_id` es el anterior.
- **Errores:** 400 `datos_invalidos`; 404 `no_existe`; 409 `pago_no_pagado` («Ese pago no está marcado como pagado.»), `pago_ya_reabierto` («Ese pago ya se volvió a pendiente.»), `compra_anulada` («Esa compra ya está anulada.»).
- **Todo pago suma** `"compra_id"`, `"reabre_pago_id"` y `"reabierto_como_id"` (número o `null`). El reemplazado no sale en ninguna lista; por id sigue `PAGADO` con `reabierto_como_id`.
- **Mensuales:** el del mes siguiente queda como está; al volver a marcar pagado no viene `siguiente`.
- **Caja:** si el pago se hizo con `Y`, ese movimiento no se revierte. La pantalla conviene que lo aclare al confirmar.

## N10 · Conciliación por medio de pago (T-NUE-09)
- **Backend hecho; falta conectar la pantalla** (Informes › Conciliación, RF-89). Solo lectura, solo el Dueño.
- **Contrato:** `GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=…]` suma `"medios":[{"medio":"TRANSFERENCIA","cobros":412,"cobrado_centavos":289015000,"facturado_centavos":287765000}]`, con el filtro de CUIT aplicado (sin él, todos sumados). Mismos errores que hoy.
- **Filas, en orden:** `TRANSFERENCIA`, `QR`, `TARJETA_POINT` («Tarjeta con Point»), `TARJETA_MANUAL` («Tarjeta a mano»), siempre las cuatro aunque estén en cero; `OTRO` («Otros ingresos») solo si hubo ingresos de Mercado Pago sin venta que no son transferencias.
- **Qué cuenta:** `cobrado` suma lo mismo que `cobrado_digital_centavos` de los CUIT (pagos menos devoluciones, más cobros sin venta que no sean «No es venta»). `cobros` es la cantidad de cobros (una devolución no cuenta). `facturado` es la parte de `facturado_centavos` de los CUIT de ese medio: comprobantes con CAE y fecha del mes, menos las Notas de Crédito; no incluye las «C» de efectivo o fiado.
- **Sin facturar:** la pantalla lo calcula (`cobrado − facturado`). Puede dar negativo: una factura con fecha de este mes de un cobro del mes anterior, o una devolución sin Nota de Crédito todavía.

## N11 · Cuánto subió el costo en «Precios sin cambiar» (T-NUE-10)
- **Backend hecho; falta conectar la pantalla** (RF-45). Solo lectura, solo el Dueño (RN-24; al Cajero, 403 como hoy).
- **Contrato:** cada producto de `GET /api/productos/desactualizados` suma `"costo_variacion_pb": 1200 | 0 | -500 | null`. Sin cambios de ruta, parámetros ni errores.
- **Cálculo:** costo de hoy contra el que tenía cuando se cambió el precio por última vez, en puntos básicos sobre ese costo, truncado hacia cero.
- **`null` («Sin compras»):** el producto (o su grupo de precio) no tiene ninguna compra sin anular, o falta alguno de los dos costos. `0` es «Igual»; negativo, bajó.

## N14 · Uso del día de las funciones con IA (T-NUE-13)
- **Backend hecho; conectado en «Leer boleta» y «Subir lista» (T-CERO-06); falta la pantalla de Configuración › Asistente e IA** (RF-41, RF-17, RF-56, RF-82). Solo lectura; mismos permisos que hoy (no está vedada al Cajero).
- **Contrato:** `GET /api/ia/estado` suma `"uso": {"boletas": {"usadas": 1, "tope": 30}, "listas": {"usadas": 0, "tope": 30}, "fondos": {"usadas": 0, "tope": 30}}`. Sin errores nuevos.
- **Cuenta:** por día de Argentina, con las mismas tablas que aplican el tope (un pedido que falló en la IA cuenta; las boletas que lee el asistente también). Los topes salen de `config/ia.json`. `usadas` puede superar `tope` si se bajó el tope durante el día.
- **Asistente:** su cupo no se repite acá; sigue en `GET /api/asistente/estado`.

## Rubro del renglón del ticket (C-Venta, cierre de la caja)
- **Conectado.** Cada ítem de la venta que devuelve la API (ticket, espera, detalle) suma `"rubro_nombre"` (se omite si el renglón no tiene rubro); el ticket lo usa para el cuadrado con la letra.

## Clientes y cobro de cuenta: lo dibujado que no existe (T-CERO-07)
- **«Qué se paga» (L-Cobrar):** falta un endpoint que adelante la imputación FIFO de un monto (compra, debía, se paga, queda). Se muestra solo Debe / Paga / Va a deber.
- **Transferencia o QR automáticos en el cobro de cuenta:** hoy se anota a mano; no hay espera ni candidatas.
- **Comprobante del cobro de cuenta:** no se imprime ni se reimprime; no hay «Hacer factura por este pago» en efectivo; la respuesta del cobro no trae el número ni el CAE de la factura.
- **Pagar de más (saldo a favor):** el backend rechaza un monto mayor que la deuda.
- **«Imprimir la lista» de deudores (L-Deudores):** no hay endpoint.
- **Medio en los movimientos:** `GET /api/clientes/{id}/movimientos` no dice con qué pagó («Pagó · efectivo»).

# Fidelidad al lienzo: backend hecho

## «Cómo sale el precio» (T-NUE-25, RF-40)

**Backend hecho; falta conectar la pantalla.**

- `POST /api/catalogo/precio-sugerido` (mismo cuerpo y permisos que hasta ahora) suma a la respuesta `margen_centavos` («Margen 35 % + $677,60»), `sin_redondear_centavos` («daba $2.613,60») y `redondeo_centavos` («+ $36,40»). `multiplo_centavos` es el «a $50». Siempre: costo + margen = sin redondear; sin redondear + redondeo = `precio_centavos`.
- Las filas «Costo / IVA / Costo final» salen de `POST /api/catalogo/costo-con-impuestos` (la ruta que ya usa la ficha).

## «Impuestos del costo»: otros impuestos como porcentaje libre (T-NUE-26, RF-92)

**Backend hecho; falta conectar la pantalla.** Migración `0079_costo_porcentajes`.

- `POST /api/productos` y `PUT /api/productos/{id}`: campos opcionales `costo_iva_pb` (0, 1050 o 2100) y `costo_otros_impuestos_pb` (0 a 10000), junto con `costo_neto_centavos` y **sin** `costo_impuestos_ids`. `costo_centavos` tiene que ser el final que da `POST /api/catalogo/costo-con-impuestos` con los mismos datos.
- La ficha devuelve los tres (`costo_neto_centavos`, `costo_iva_pb`, `costo_otros_impuestos_pb`); null si el costo es el final. El Cajero no los recibe.
- Errores: 400 `datos_invalidos` (final que no coincide, porcentajes con ids, sin neto, fuera de rango).
- Como el resto del `PUT`, si no se mandan se limpian. Si el costo cambia por otro camino (compra, grupo, aumento), se limpian solos.
- La forma vieja con `costo_impuestos_ids` (impuestos con nombre) sigue andando.

## «Stock de …»: como diga su categoría, siempre o no controlar (T-NUE-27, RF-19)

**Backend hecho; falta conectar la pantalla.** Migración `0080_stock_excluido`; propuesta 0090.

- `POST /api/productos` y `PUT /api/productos/{id}`: campo opcional `control_stock`: `categoria`, `siempre` o `no_controlar`. Si viene, gana sobre `controla_stock`. Cambiarlo es solo del Dueño verificado (igual que `controla_stock`).
- La ficha suma `control_stock` y `categoria_controla_stock` («Gaseosas y aguas: se controla»). `controla_stock_efectivo` ya respeta «No controlar».
- Errores: 400 `datos_invalidos` «Elegí cómo se controla el stock.»; los de permisos de `controla_stock`.
- «Con el control de stock apagado en Configuración» sale del interruptor `stock_control_global`, que la pantalla ya lee.

## «Usar la foto sugerida» en un producto guardado (T-NUE-28, RF-12, ADR 0095)

**Backend hecho; falta conectar la pantalla.**

- `POST /api/productos/{id}/foto/sugerida/buscar` (sin cuerpo). Solo el Dueño.
- 200: `{"codigo": "779…", "url": "/api/catalogo/ean/779…/foto-sugerida", "fuente": "openfoodfacts", "licencia": "…", "enlace": "…"}`.
- Errores: 404 `sin_foto_sugerida` (sin código consultable o ninguna fuente trae foto); 502 `foto_sugerida_no_disponible` (sin conexión); 404 `no_existe`.
- «Usar esta foto»: `POST /api/productos/{id}/foto/sugerida` con `{"codigo"}`, como hasta ahora.
- La pantalla llama a buscar solo cuando el Dueño toca el botón (sale a internet).

## «Aumentar precios»: redondeo, costo y bajas (T-NUE-29, RF-13, RF-40)

**Backend hecho; falta conectar la pantalla.** Propuesta 0091.

- `POST /api/catalogo/aumento/previsualizar` y `POST /api/catalogo/aumento`: suman `multiplo_centavos` (opcional; ausente = el configurado; 0 = sin redondear) y `aumentar_costo` (bool). `valor_pb` y `valor_centavos` admiten negativos (bajar). El mismo cuerpo va en los dos pasos (la huella los incluye).
- Cada fila suma `costo_antes_centavos`, `costo_despues_centavos` y `pack_unidades` («el pack ×6 mantiene su precio»; null sin pack con precio). `multiplo_centavos` de la respuesta es el usado.
- «Etiquetas que van a la cola» = productos de `filas` cuyo precio cambia; una fila puede cambiar solo el costo. «Un grupo cuenta como una fila»: agrupar por `grupo_precio_nombre`.
- Errores: 400 `datos_invalidos` («Con esa baja … quedaría sin precio.», porcentaje fuera de -99,99 %…10.000 % o 0, importe 0); 409 `vista_previa_vencida` («2 precios cambiaron mientras mirabas»: la respuesta no dice cuántos).
- Solo el Dueño.

## Balanza, sinónimos y categorías (T-NUE-30, RF-03, RF-87, RF-63)

**Backend hecho; falta conectar la pantalla.** Migración `0081_sinonimo_quitado`.

- «Exportar a la balanza»: `GET /api/balanza/plu/estado` suma `pesables`, `con_plu`, `sin_precio` y `productos_sin_precio: [{"id", "nombre", "plu"}]` («Ver los 3 sin precio»). Salen del catálogo de hoy. Solo el Dueño (el Cajero sigue pudiendo exportar; «ya estaba al día» = `cambiado: false`).
- Sinónimos «Quitar»: `DELETE /api/sinonimos/{id}` → 204 (baja lógica; se puede volver a cargar). 404 `no_existe` si ya estaba quitado. Solo el Dueño. La columna «Vale» es `ambos_sentidos` y «Prendido» es `activo`, que ya estaban.
- Categorías: `GET /api/categorias` suma `productos` (activos) en cada fila.
- Rubros: `GET /api/rubros/resumen` suma `categorias` y `no_borrable` (`con_productos`, `cuit`, `cuenta` o null = «Se puede borrar»).
- Genéricos: la lámina no pide datos nuevos.

## Grupos: «Mandar las etiquetas a la cola» (T-NUE-31, RF-13, RF-93)

**Backend hecho; falta conectar la pantalla.**

- Campo opcional `mandar_etiquetas` (ausente = `true`, como hasta ahora) en `POST /api/grupos-precio/juntar`, `POST /api/grupos-precio/{id}/productos`, `PUT /api/grupos-precio/{id}` y `PUT /api/productos/{id}`.
- Con `false`, ese cambio de precio no encola etiquetas; el historial y la auditoría quedan igual. Sin errores nuevos.

## Ofertas: días, ritmo y lo ganado (T-NUE-32, RF-14, RF-85). Backend hecho; falta conectar la pantalla

Todas las rutas son solo del Dueño (403 al cajero), como el resto de `/api/ofertas`.

- `POST /api/ofertas`, `PUT /api/ofertas/{id}` y `POST /api/ofertas/simular`: campo opcional `dias_semana` (`[1..7]`, 1 = lunes; vacío o ausente = todos los días). Otro valor: 400 `datos_invalidos` «Los días van del 1 (lunes) al 7 (domingo).». En `PUT` hay que mandarlo siempre (ausente = todos). Con ventas, cambiarlo se rechaza como cualquier otro campo (solo título y fin).
- Toda oferta devuelta trae `dias_semana`; `vigente` es `false` los días que no rige y la caja no la aplica ni la avisa. El cartel agrega «, lunes y sábados» a la vigencia.
- `GET /api/ofertas`: cada oferta suma `vendido_milesimas` (unidades en milésimas o gramos en pesables, sin devoluciones) y el cuerpo `ganancia_mes_centavos` y `ganancia_mes_tipo` (`real`|`estimada`), del mes en curso en hora de Argentina, neta de costo y comisiones.
- `GET /api/ofertas/{id}`: suma `ritmo: {vendia_por_dia_milesimas, necesita_por_dia_milesimas|null}`. `POST /api/ofertas/simular` devuelve `{evaluacion, ritmo}`. Ritmo = producto principal (el complemento en venta cruzada) en los 30 días antes del inicio (o antes de hoy si no empezó). `necesita` es `null` si no venía vendiendo o la oferta no deja margen.
- `GET /api/ofertas/{id}/resultado`: suma `vendidas_milesimas`, `dias` (corridos desde el inicio), `vendidas_por_dia_milesimas` y `antes_por_dia_milesimas`. La ganancia con y sin oferta ya venía.

## Ofertas que se pisan (T-NUE-33, RF-14, RN-18, ADR 0098). Backend hecho; falta conectar la pantalla

- `POST /api/ofertas`, `PUT /api/ofertas/{id}` y `/activar` ya no responden 409 `oferta_solapada`: guardan igual.
- Toda oferta devuelta (lista, detalle, alta, edición, activar, finalizar) puede traer `se_pisa_con: [{oferta_id, titulo, vigencia_desde, vigencia_hasta}]` (ofertas ACTIVA con algún producto en común en esas fechas; ausente si no hay o la oferta está terminada). Fechas en UTC.
- `POST /api/ofertas/simular` devuelve además `se_pisa_con` (arreglo, puede ser vacío) y acepta `oferta_id` opcional para no contarse a sí misma al editar.
- Caja: sin cambios de contrato. Un producto con dos ofertas entra a precio normal, sin `oferta_id` en la línea, y el descuento llega como ítems `AJUSTE` («Oferta: …»).
- `POST /api/ofertas/sugerencias/aceptar` y los borradores del asistente siguen dando `oferta_solapada`.

## Ideas de combos (T-NUE-34, RF-85). Backend hecho; falta conectar la pantalla

- `GET /api/ofertas/sugerencias?dias=N` (Dueño): `N` de 7 a 365; sin él, `dias_analisis` de `config/combos.json` (30). Otro valor: 400 «El período va de 7 a 365 días.». La respuesta ya traía `dias`, `desde` y `hasta`; cada sugerencia suma `frase` («A + B: llevá los dos y ahorrá»; «tres» en ternas), solo para mostrar.
- `POST /api/ofertas/sugerencias/aceptar`: cuerpo suma `tipo` (`COMBO` | `CRUZADA`, por defecto `CRUZADA`) y `dias` (el período con que se vio la lista). `COMBO` = precio del conjunto menos `descuento_propuesto_centavos`. Otro tipo: 400.
- El título del borrador lo escribe la IA si el asistente y la IA están prendidos, hay clave y queda cupo (puede tardar unos segundos); si no, o si falla, «A → B». No hay que hacer nada en la pantalla: viene en `oferta.titulo`.
- Una idea ya armada como combo o cruzada da `oferta_existente_id` / 409 como antes.

## Compra: impuestos, autor y origen del historial (T-NUE-35, RF-65, RF-92, RF-37). Backend hecho; falta conectar la pantalla

- `POST /api/compras` (Dueño): campos opcionales `iva_centavos` y `percepciones_centavos`, los dos ya incluidos en el total (que sigue saliendo de las líneas). Negativos o que juntos pasen el total: 400 `datos_invalidos` «El IVA y las percepciones no pueden superar el total.». «Otros impuestos» de la boleta va en `percepciones_centavos`.
- `GET /api/compras`, `GET /api/compras/{id}` y el alta suman `subtotal_centavos`, `iva_centavos`, `percepciones_centavos` (los tres `null` si la compra se cargó sin desglose), `usuario_nombre`, y en las anuladas `anulada_por` y `anulada_en` (UTC).
- `GET /api/productos/{id}/historial` suma `usuario` (nombre), `compra_id`, `compra_numero` y `proveedor` (`null`/ausente si el cambio no salió de una compra; los cambios anteriores a esta versión tampoco los tienen). `origen` sigue igual (`MANUAL`, `COMPRA`, `BOLETA_IA`, …).

## Boletas: total, bonificación y lectura previa (T-NUE-36, RF-41). Backend hecho; falta conectar la pantalla

- `GET /api/compras/boleta/estado?sha256=<hex de la foto, opcional>` (Dueño): `{lecturas_hoy, tope, ultima, lectura_previa}`. `ultima` y `lectura_previa` son `null` o `{lectura_id, proveedor_id, leida_en}` (el nombre del proveedor lo pone la pantalla). `lectura_previa` = la misma foto, leída hace menos de 24 h y sin compra: «Abrir esa lectura» = `GET /api/compras/boleta/lecturas/{lectura_id}`, que ahora también abre las lecturas manuales. SHA-256 mal formado: 400. `POST /leer` no cambia: si la pantalla no pregunta, vuelve a leer como antes.
- `POST /api/compras/boleta/leer` y `GET .../lecturas/{id}`: suman `total_leido_centavos` (`null` si no se ve). Una línea de bonificación trae `descuento_centavos` (positivo), `motivos: ["no_es_producto"]`, `tildable: false`, sin producto ni propuesta.
- `POST /api/compras` y `POST /api/compras/boleta/confirmar`: campos opcionales `descuento_centavos` (menor que la suma de las líneas; si no, 400), `iva_centavos` y `percepciones_centavos`. El total guardado (y la deuda) es líneas menos descuento; los costos no cambian. La compra devuelta suma `descuento_centavos`.
- «Pasar a la compra» no necesita ruta: la pantalla lleva la revisión al formulario y guarda con `/confirmar`.

## Listas de precios: IVA y listas cargadas (T-NUE-37, RF-17). Backend hecho; falta conectar la pantalla

- `POST /api/compras/listas/confirmar`: campo opcional `precios_con_iva` (`true`, `false` o ausente/`null` = la lista no lo aclara). La pantalla puede proponerlo desde `costo_sin_impuestos` del proveedor.
- `GET /api/compras/listas/comparar`: cada cotización suma `precios_con_iva` y `estimado` (mostrar «≈»). `costo_unitario_centavos` pasa a ser el precio final (con IVA y otros si correspondía sumarlos); `precio_costo_centavos` sigue siendo lo que dice la lista. «Mejor» y la diferencia usan el final. «Lista vieja» (más de 30 días) la calcula la pantalla con `vigencia_desde`.
- `GET /api/compras/listas` (Dueño): `{listas: [{proveedor_id, proveedor_nombre, vigencia_desde, productos, precios_con_iva}]}`, la última de cada proveedor activo, la más nueva primero.
- «Lecturas de hoy»: ya la daba la ruta de usos de IA.

## Pedidos y pagos (T-NUE-38, RF-90, RF-43). Backend hecho; falta conectar la pantalla

- Pedido (`GET/POST/PUT /api/pedidos...`): el renglón suma `piezas` (opcional, 1 a 9999, solo pesables). El pedido suma `proveedor_contacto`, `contacto_envio`, `medio_envio` (`WHATSAPP`/`COPIADO`) y `llega` (AAAA-MM-DD). `total_costo_estimado_centavos` viene siempre que haya costos, se incluyan o no en el texto; en un enviado, el total y `ultimo_costo_centavos` son los guardados al enviar (`null` en los enviados antes).
- `POST /api/pedidos/{id}/enviar`: cuerpo opcional `{incluye_costos, medio, llega}`. Sin `medio`: WhatsApp si hay teléfono válido. Sin `llega`: próximo día de visita. 400 si la fecha es anterior a hoy o el medio no existe.
- `GET /api/pedidos`: cada fila suma `total_costo_estimado_centavos` y `llega` («Pedidos por llegar» = `?estado=ENVIADO`).
- Texto de WhatsApp: nuevo formato (ADR 0101), «1 pack» en singular.
- Pagos: suman `cerrado_por_nombre`; marcar pagado uno ya pagado da 409 `pago_cerrado` con «Este pago ya lo marcó Carlos hoy a las 16:02.». «Deshacer» ya existe (`/reabrir`) y «Ver todos» es `?estado=PAGADO`.
- Pruebas e2e a ajustar al conectar: `compras-reposicion.spec.ts` (texto `{producto} x 36` pasa a `• 36 u. {producto}`; el enviado ahora trae el costo) y `compras-agenda.spec.ts` (mensaje del pago ya pagado).

## Proveedores y reposición (T-NUE-39, RF-66, RF-18). Backend hecho; falta conectar la pantalla

- `GET/POST/PUT /api/proveedores...`: suma `rubro` (texto libre, hasta 100). En `PUT`, ausente lo conserva; `null` o `""` lo borra.
- `GET /api/reposicion`: en productos por unidad con `unidades_por_pack` > 1, `cantidad_sugerida_milesimas` viene redondeada hacia arriba a packs enteros (la pantalla muestra `cantidad / (pack × 1000)` + «pack»/«packs»). `stock_aviso_milesimas` es `null` sin «Avisar con»: esos productos no se marcan en rojo.
- «Vencida hace 2 días» (Q-Compras) no necesita backend: `pago.vence` ya viene en cada compra.
