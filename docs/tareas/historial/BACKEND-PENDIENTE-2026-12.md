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
- **Hecho y conectado (decisión del Dueño, 2026-12-24, C-Consultor):** en una venta cruzada `oferta` dice con qué se lleva, sin fecha: «Con 100 g de queso cremoso: $300 menos» (desde el complemento, los disparadores).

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

**Conectado (T-CERO-05)** (ADR 0086), salvo el color del rubro, que queda afuera a propósito (se manda el que ya tiene). En «Borrar», la lista no dice todavía el motivo (`no_borrable`, T-NUE-30): solo apaga el botón si tiene productos.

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
**Backend hecho. Conectado.** (ADR 0089).
- `GET /api/caja/ofertas/aviso` (Dueño y Cajero): `aviso` suma `motivo` (opcional), p. ej. «Oferta porque lleva 2 Coca-Cola 2,25 L y 200 g de Queso».
- **Frontend:** Conectado (T-CERO-02): la tarjeta muestra `motivo` (a menos de 1280 px pasa abajo).

## Fiado: «Límite de deuda por cliente»
**Conectado (T-CERO-09).**
- **Artboard:** ConfFiado (Configuración › Fiado, tanda 00f4).
- **Estado:** Backend hecho; alta de cliente **Conectado (T-CERO-07)** y Configuración › Fiado (ADR 0087).
- `GET /api/configuracion/fiado/limite` → `200 {"limite_centavos": n|null}` (también el Cajero).
- `PUT /api/configuracion/fiado/limite` `{"limite_centavos": n|null, "pin"?}` → `204`; `null` lo quita. Errores: `409 pin_requerido`, `403 pin_incorrecto`, `429 pin_bloqueado`, `400 datos_invalidos` (0, negativo, decimales, más de 10000000000 o campo ausente). Solo con el PIN del Dueño.
- `POST /api/clientes` sin `limite_centavos` (o `null`) toma el valor por defecto; si se manda (incluido 0), se respeta, y a un Cajero le pide PIN si difiere del por defecto.
- **Conectado (T-CERO-07):** `ModalCliente` propone el valor por defecto y, si no se toca, no lo manda.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`limiteFiado`, `fijarLimiteFiado`), `frontend/src/components/configuracion/Fiado.svelte`.

## Usuarios: permisos del cajero
- **Artboard:** ConfUsuarios (botón «Permisos» de cada cajero y renglón «Puede: descuentos y abrir el cajón · Devoluciones con PIN del Dueño»).
- **Estado:** **Conectado (T-CERO-09).** Backend hecho (ADR 0087, propuesta 0074).
- `GET /api/usuarios/{id}/permisos` → `200 {"descuentos": bool, "abrir_cajon": bool, "devoluciones": bool}`. Errores: `404 no_existe`, `409 es_dueno`.
- `PUT /api/usuarios/{id}/permisos` con los tres campos (obligatorios) y `"pin"?` → `204`; PIN del Dueño, auditado. Errores: `400`, `403 pin_incorrecto`, `404`, `409 pin_requerido` / `es_dueno`, `429`.
- Con el permiso, `POST /api/caja/ticket/ajustes` (DESCUENTO), `POST /api/caja/cajon/abrir`, y `POST /api/ventas/{id}/devoluciones` funcionan sin `pin`. La devolución responde `409 pin_requerido` igual si deja la venta anulada o si lo devuelto, sumando lo anterior, pasa la mitad del total; `POST /api/caja/senas-envases/devolucion` pide PIN siempre: la pantalla tiene que pedir el PIN cuando reciba ese código, tenga o no el permiso.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`permisosCajero`, `fijarPermisosCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.

## Usuarios: desbloquear a un cajero
- **Artboard:** ConfUsuarios (cajero con «! Bloqueado hasta 18:42» y botón «Desbloquear»).
- **Estado:** **Conectado (T-CERO-09).** Backend hecho (ADR 0087).
- `POST /api/usuarios/{id}/desbloquear` `{"pin"?}` → `204`; PIN del Dueño, auditado. Errores: `403 pin_incorrecto`, `404 no_existe`, `409 pin_requerido` / `es_dueno`, `429 pin_bloqueado` (con un cajero operando, los PIN malos cuentan contra él; si el bloqueado es quien opera, primero entra el Dueño).
- El bloqueo ya viene en `GET /api/usuarios` (`bloqueado_hasta`). No se informa la cantidad de intentos: bloqueado son siempre 5.
- **Frontend que la usa:** `frontend/src/lib/configuracionPanelesApi.ts` (`desbloquearCajero`), `frontend/src/components/configuracion/Usuarios.svelte`.

## Copias de seguridad: «Hacer copia ahora» y «Recuperar una copia»
- **Artboard:** ConfBackupConectada / ConfBackupDesconectada (botones de la cabecera).
- **Conectado (T-CERO-09).** (ADR 0087, propuesta 0074).
- `POST /api/backups` `{"pin"?}` → `202 {"id", "sube_a_drive"}`. Errores: `403`, `409 pin_requerido` / `falta_frase` / `copia_en_curso`, `429`, `500 copia_fallida`.
- `GET /api/backups`: cada copia trae `origen` (`CIERRE_Z` | `MANUAL`) y `turno_id` es `null` en las hechas a mano; `backupDrive.ts` hoy muestra «Turno N» y tiene que contemplarlo.
- `POST /api/backups/{id}/restaurar/preparar` `{"pin", "frase"}` → `200 {"restauracion_id", "copia_de", "perdidas": {"ventas", "facturas", "movimientos_cuenta"}, "avisos": [..], "vence_en"}`. Solo el Dueño, con PIN siempre. Errores: `400`, `403 pin_incorrecto` / `frase_incorrecta`, `404 no_existe`, `409 pin_requerido` / `no_ahora` / `copia_danada` / `copia_incompatible` / `restauracion_en_curso`, `429`.
- `POST /api/backups/restaurar/confirmar` `{"pin", "restauracion_id", "confirmacion": "VOLVER"}` → `202 {"estado": "reiniciando"}`; el servidor se reinicia. Errores: `400 falta_confirmar`, `403`, `409 no_ahora` / `preparacion_vencida`, `429`.
- `GET /api/backups/restauracion` → `200 {"resultado": null | {"estado": "restaurada"|"fallida", "motivo"?, "en", "avisos": [..]}}`. La pantalla espera a que el servidor vuelva, muestra esto y, si hace falta, se empareja de nuevo.
- **Frontend que la usa:** `frontend/src/lib/backupsApi.ts`, `components/configuracion/BackupDrive.svelte` y `RecuperarCopia.svelte`.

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
**Backend hecho. La pantalla no lo usa** (los diseños guardados quedaron afuera a propósito) (ADR 0089). Todas solo del Dueño, sin PIN.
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
- **Estado:** **Conectado (T-CERO-09).** Backend hecho (ADR 0088).
- **Contrato:** `POST /api/impresora/prueba` sin cuerpo → `202 {"enviado":true}`. Solo el Dueño (Cajero: 403 `sin_permiso`). Sin PIN, sin pulso de cajón. Errores: 409 `impresora_ocupada` (ya hay otra prueba), 503 `impresora_sin_respuesta` (no salió nada; el sistema no reintenta), 502 `impresora_incierto` (salió una parte).
- **[Persona]:** probar en la TM-T20II real, sin papel o con la tapa abierta, si acepta los bytes y los saca después.
- **Frontend:** `configuracionPanelesApi.ts` (`imprimirPrueba`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Abrir cajón»
- **Estado:** **Conectado (T-CERO-09).** Backend hecho (ADR 0088).
- **Contrato:** `POST /api/impresora/cajon` `{"pin":"…","cajon_pin":2|5}` (`cajon_pin` opcional, no se guarda) → `202 {"enviado":true}`. Solo el Dueño, con PIN siempre; audita `CAJON_ABIERTO`. Errores: 503 `impresora_sin_respuesta` (no salió nada; no queda pendiente), 502 `impresora_incierto` (salió una parte): en este caso no se sabe si abrió y queda auditado. También 409 `impresora_ocupada`. Además 400 `datos_invalidos` (conexión), 400 `pin_formato`, 403 `pin_incorrecto`, 409 `falta_dueno`, 429 por bloqueo de PIN, 500 `sin_auditar` (el mensaje dice si se abrió o no se sabe).
- **Frontend:** `configuracionPanelesApi.ts` (`abrirCajon`), `LocalYEquipos.svelte`, `PrimerUso.svelte`.

## Local y equipos: «Probar balanza» y tipo de balanza
- **Estado:** **Conectado (T-CERO-09).** Backend hecho (ADR 0088). Productos › Balanza e importar ya usa `plu/estado` y `plu/exportar` (T-CERO-05).
- **Contrato:** `GET /api/balanza/plu/estado` → `{"archivo":"plu.csv","actualizada":"2026-12-20T08:02:00-03:00"|null,"productos":48,"formato":"generico-1"}`. Solo el Dueño. `actualizada` es la última vez que cambió la lista; `null` si no hay archivo. 500 `exportacion_plu_fallida` si no se puede leer.
- «Probar balanza»: `POST /api/balanza/plu/exportar` (ya estaba; devuelve `archivo`, `cantidad`, `sin_precio`, `formato`, `cambiado`).
- Tipo: `PUT /api/configuracion/balanza` (`formato_plu`), ya validado; hoy solo existe `generico-1`.
- **Frontend:** `configuracionPanelesApi.ts` (`probarBalanza`, `cambiarTipoBalanza`), `LocalYEquipos.svelte`. «Elegir archivo» abre el campo de la ruta.

## Permisos del cajero a la vista (etiquetas ✓ / candado)
- **Artboard:** ConfUsuarios (una etiqueta por permiso bajo cada cajero).
- **Estado:** **Conectado (T-CERO-09).** Backend hecho: `GET /api/usuarios/{id}/permisos` (ver «Usuarios: permisos del cajero»).
- **Frontend que la usa:** `configuracionPanelesApi.ts` (`permisosCajero`), `components/configuracion/Usuarios.svelte`.

## Asistente: «Armar oferta con estos»
**Conectado (T-CERO-09).** La pantalla manda los `producto_ids`; con más de 5 deja elegir.
**Backend hecho. Conectado.** (ADR 0089).
- `POST /api/asistente/borradores/oferta` (solo Dueño): `{ "producto_ids": [12, 15] }` → `201 { "oferta": {…como POST /api/ofertas…} }`, en `BORRADOR`, origen `ASISTENTE`. Nunca se activa sola.
- Errores: 400 `datos_invalidos` (0 o más de 5, repetidos, de baja, pesable); 409 `sin_margen` (falta costo o margen, o no queda descuento), `oferta_solapada`.
- `producto_ids` para filtrar pantallas: `POST /api/asistente/mensajes` trae `"producto_ids": [..]` en la raíz, y `GET /api/asistente/conversaciones/{id}` en cada mensaje (vacío en los del Dueño). Pueden venir más de 5: la pantalla tiene que dejar elegir antes de armar la oferta.
- **Frontend:** `armarOfertaConEstos()` tiene que recibir los ids. «Ver en Informes» e «Imprimir sus etiquetas» solo navegan.

## Primer uso: saber que es la primera vez y guardar que se terminó
**Conectado (T-CERO-09).** `GET /api/primer-uso` al entrar a la caja y `POST /api/primer-uso/terminado` al terminar.
- **Artboard:** PrimerUso (5 pasos), PrimerUsoCobros, PrimerUsoProductos.
- **Estado:** Backend hecho. Conectado (ADR 0087).
- `GET /api/primer-uso` → `200 {"terminado": bool}` (verdadero si se terminó la guía, hay una venta o hay datos del local).
- `POST /api/primer-uso/terminado` sin cuerpo y sin PIN → `204`; repetirlo no cambia nada.
- **Frontend que la usa:** `frontend/src/lib/primerUso.ts` (`estado`, `terminar`, `debeMostrarsePrimerUso`), `App.svelte`, `components/primeruso/PrimerUso.svelte`.

## Primer uso: detectar la impresora, crear el PIN del Dueño y subir una lista
**Conectado (T-CERO-09).** Primer PIN en «Emparejar», impresora y prueba en el paso «Cobros», planilla en el paso «Productos».
- **(a) Backend hecho. Conectado:** `GET /api/impresora/estado` → `{"encontrada":true}`. Solo el Dueño; no escribe en el dispositivo.
- **(b) Crear el PIN del Dueño:** lo lleva otra tanda (toca RN-21 y ADR 0006).
- **(c) Backend hecho. Conectado:** `POST /api/productos/importar` (multipart `archivo`, CSV hasta 10 MiB y 20.000 filas, importes a la argentina («1.200» son mil doscientos), columnas «nombre» y «precio») → `{"productos":24,"con_error":1,"sin_cambios":0,"duplicados":0,"descartados":0,"errores":[{"fila":4,"mensaje":"…"}]}` (hasta 50 errores). Solo el Dueño. Solo da de alta; repetir el archivo no duplica. Dos filas sin código con el mismo nombre y distinto precio van a `errores`. Errores: 400 `datos_invalidos` (vacío, faltan columnas, Excel: «Guardalo como CSV»), 413 archivo muy grande o más de 20.000 filas.
- **Frontend:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `PrimerUso.svelte`.
- **Artboard:** PrimerUso pasos 2, 4 y 5.
- **Qué hace:** (a) «Encontramos una impresora de tickets conectada.» necesita saber si hay impresora; (b) «Crear PIN» del Dueño desde la pantalla (hoy se crea por terminal con `pos-server dueno-pin`; la pantalla manda a «Cambiar PIN»); (c) «Subir una lista o planilla» da de alta productos desde un archivo (CSV/Excel).
- **Endpoint propuesto:** (a) `GET /api/impresora/estado` → `{ "encontrada": true }`; (b) **Backend hecho. Conectado.** (ADR 0087): `POST /api/dueno/pin` `{"pin"}` → `204`, sin sesión, solo mientras el Dueño no tenga PIN (después `409 pin_ya_configurado` siempre; `400 pin_formato`); la pantalla sin emparejar sabe que falta porque `POST /api/sesion/emparejar` responde `409 falta_dueno`, y después de crearlo empareja con ese PIN; (c) `POST /api/productos/importar` (multipart `archivo`) → `{ "productos": 24, "con_error": 1 }`.
- **Frontend que la usa:** `lib/primerUso.ts` (`buscarImpresora`, `subirLista`), `components/primeruso/PrimerUso.svelte`.
- **Reglas del maestro:** (b) propuesta 0074; (c) es importación nueva (RF-12/RF-40 no la describen): propuesta antes de programarla.


## Informes › Ventas: hora pico
- **Conectado (T-CERO-08).** (ADR 0088)
- **Contrato:** `GET /api/informes/ventas/hora-pico?desde=&hasta=` → `{"hora_desde":18,"hora_hasta":20,"porcentaje_pb":3100}` o `null`. Mismos permisos, período y errores que `GET /api/informes/ventas`.
- **Frontend:** `lib/gestionPendienteApi.ts` (`horaPicoVentas`, pasa a `desdeHora`/`hastaHora`/`porcentajePb`), `ModalInformeVentas.svelte`.

## Hoy: cantidad de cobros digitales
- **Conectado (T-CERO-08).** (ADR 0088)
- **Contrato:** cada renglón de `medios` en `GET /api/informes/ventas` suma `"cobros":31` (pagos de ventas; una devolución no cuenta). Un medio devuelto entero viene con `monto_centavos` 0.
- **Frontend:** `views/Hoy.svelte`: sumar `cobros` de TRANSFERENCIA, QR y TARJETA.

## Mapa de productos: margen sobre el costo
- **Conectado (T-CERO-08):** `margen_sobre_costo_pb`.
- **Artboard:** GestMapaProductos (nota `gestion-f7n`: «El margen del Mapa se calcula sobre el costo, igual que en la ficha del producto»).
- **Qué hace:** la columna «Margen» del Mapa muestra el margen sobre el costo, como la ficha del producto, en lugar del margen neto sobre la venta.
- **Endpoint propuesto:** sumar a cada producto de `GET /api/informes/mapa-productos` el campo `margen_sobre_costo_pb` (ganancia ÷ costo, en puntos básicos, calculado en el backend con `shared/dinero`; `null` sin costo). El frontend no lo puede derivar: `margenNetoPb` ya descuenta comisiones y el costo no viaja.
- **Frontend que la usa:** `frontend/src/lib/rentabilidad.ts` (`filaMapa`, hoy sigue mostrando `margenNetoPb`).
- **Reglas del maestro:** RF-22 y RN-26 definen las categorías del Mapa con umbrales sobre el margen (`config/rentabilidad.json`); cambiar la base del margen mostrado no debe cambiar la clasificación. Confirmar con el Dueño qué margen se muestra antes de programarlo.


# Pendientes de la auditoría (2026-12-23)

## Facturas pendientes: destrabar con el número de ARCA
- **Conectado (T-CERO-08).** En una factura `DETENIDA`, «Destrabar» pregunta «¿Ya está en ARCA?» y, si está, pide el número.
- **Contrato (solo el Dueño, con PIN):** `POST /api/fiscal/comprobantes/{id}/destrabar` `{ "pin", "motivo", "numero_arca": 123 }` → 200 `{ "resultado": "FACTURADO", "comprobante": {…} }`. 409: `no_detenida`, `numero_usado`, `numero_no_esta`, `otra_factura`, `serie_ocupada`, `consulta_fallida`, `consulta_ambigua`, con su mensaje. Sin `numero_arca`, como hasta ahora.

## Aviso «Toca probar que el backup se puede restaurar»: botón «Ya lo probé»
- **Conectado (T-CERO-04).**
- **Contrato (solo el Dueño, con PIN):** `POST /api/backups/prueba-restauracion` `{ "pin" }` → 204. El aviso `RESTAURACION_SIN_PROBAR` se apaga por 30 días.
- **Estado:** Backend hecho. Conectado (ADR 0088).
- **Contrato:** cada producto de `GET /api/informes/mapa-productos` suma `"margen_sobre_costo_pb":5000|null` (bruto, sobre el costo, como la ficha; `null` sin ventas, sin costo o si alguna línea no tenía el costo cargado). La categoría no cambia.
- **Frontend:** `lib/rentabilidad.ts` (`filaMapa`).

## Cobros recibidos: «Facturar» un cobro que puede ya estar anotado
- **Conectado (T-CERO-08).** En la ventana de la caja sigue solo el mensaje; «Facturar igual» está en Cobros recibidos.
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
- **Renglón entero (la X):** `POST /api/caja/ticket/items/{id}/quitar`, sin cuerpo → 200 `{ "venta": {…} }`. Saca todas las unidades en un solo paso, con una sola auditoría `ITEM_BORRADO`; `restaurar` las devuelve todas. Mismos errores que `…/supr`.
- **Errores:** 400 `datos_invalidos`; 409 `sin_deshacer` («Ya no se puede deshacer. Cargalo de nuevo.»: se cargó otra cosa, ya se deshizo, el renglón no es el último quitado, el ticket ya no es el abierto o el servidor se reinició), `sin_turno`, `cobro_en_curso`, `cobro_parcial` o `pago_sin_cerrar`.
- **Permisos:** Cajero y Dueño, sin PIN. Audita `ITEM_RESTAURADO` (falta su nombre legible en Informes › Auditoría).

## N2 · Buscar ventas por medio de pago y por cliente (T-NUE-04)
- **Backend hecho. Conectado.**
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
- **Conectado (T-CERO-09).** Backend hecho (propuesta 0082).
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
- **Conectado (T-CERO-09).** Solo Dueño, sin PIN.
- `GET /api/diagnostico` → 200 `{"renglones": [{"que", "estado": "OK"|"FALLA"|"AVISO", "detalle"}]}`. `que`, en este orden: `impresora`, `cajon`, `internet`, `mercado_pago`, `arca`, `drive`, `reloj`, `ultima_copia`, `disco`, `ups`, `version`. Solo si algo está mal se suman al final `udev`, `grupos`, `cups` y `carpetas` (la pantalla tiene que mostrar renglones que no conoce con su `detalle`). Los rótulos los pone la pantalla. «Revisar todo de nuevo» es volver a pedirlo.
- `POST /api/diagnostico/imprimir` → 202 `{"enviado": true}`; 502 `impresora_incierto`; 503 `impresora_sin_respuesta`.
- **Diferencias con la lámina:** ARCA no dice «conectado» (no se consulta a ARCA para esto: informa certificado y facturas trabadas); el cajón se deduce de la impresora; «Internet» es si la PC tiene red.

## N9 · Pagos que se repiten (T-NUE-07)
**Conectado (T-CERO-06)** (Compras › Pagos): «Se repite» al anotar y aviso «Se anotó el de …» al marcar pagado.
- **Ruta:** la agenda ya vive en `/api/pagos-pendientes` (el lienzo la llamaba de otra forma). Solo el Dueño, sin PIN.
- **Alta:** `POST /api/pagos-pendientes` suma `"repite": "mensual" | null` (o sin el campo). Otro valor: 400 `datos_invalidos`. Repetir la clave cambiando `repite`: 409 `clave_repetida`. Las claves que empiezan con `repite:` están reservadas (400).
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
- **Conectado (T-CERO-08)** (Cobros › Conciliación del mes, RF-89). Solo lectura, solo el Dueño.
- **Contrato:** `GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=…]` suma `"medios":[{"medio":"TRANSFERENCIA","cobros":412,"cobrado_centavos":289015000,"facturado_centavos":287765000}]`, con el filtro de CUIT aplicado (sin él, todos sumados). Mismos errores que hoy.
- **Filas, en orden:** `TRANSFERENCIA`, `QR`, `TARJETA_POINT` («Tarjeta con Point»), `TARJETA_MANUAL` («Tarjeta a mano»), siempre las cuatro aunque estén en cero; `OTRO` («Otros ingresos») solo si hubo ingresos de Mercado Pago sin venta que no son transferencias.
- **Qué cuenta:** `cobrado` suma lo mismo que `cobrado_digital_centavos` de los CUIT (pagos menos devoluciones, más cobros sin venta que no sean «No es venta»). `cobros` es la cantidad de cobros (una devolución no cuenta). `facturado` es la parte de `facturado_centavos` de los CUIT de ese medio: comprobantes con CAE y fecha del mes, menos las Notas de Crédito; no incluye las «C» de efectivo o fiado.
- **Sin facturar:** la pantalla lo calcula (`cobrado − facturado`). Puede dar negativo: una factura con fecha de este mes de un cobro del mes anterior, o una devolución sin Nota de Crédito todavía.

## N11 · Cuánto subió el costo en «Precios sin cambiar» (T-NUE-10)
- **Conectado (T-CERO-08).** (RF-45). Solo lectura, solo el Dueño (RN-24; al Cajero, 403 como hoy).
- **Contrato:** cada producto de `GET /api/productos/desactualizados` suma `"costo_variacion_pb": 1200 | 0 | -500 | null`. Sin cambios de ruta, parámetros ni errores.
- **Cálculo:** costo de hoy contra el que tenía cuando se cambió el precio por última vez, en puntos básicos sobre ese costo, truncado hacia cero.
- **`null` («Sin compras»):** el producto (o su grupo de precio) no tiene ninguna compra sin anular, o falta alguno de los dos costos. `0` es «Igual»; negativo, bajó.

## N14 · Uso del día de las funciones con IA (T-NUE-13)
**Conectado (T-CERO-09).** Panel «Uso y topes» de Configuración › Asistente e IA.
- **Backend hecho; conectado en «Leer boleta» y «Subir lista» (T-CERO-06); y en Configuración › Asistente e IA** (RF-41, RF-17, RF-56, RF-82). Solo lectura; mismos permisos que hoy (no está vedada al Cajero).
- **Contrato:** `GET /api/ia/estado` suma `"uso": {"boletas": {"usadas": 1, "tope": 30}, "listas": {"usadas": 0, "tope": 30}, "fondos": {"usadas": 0, "tope": 30}}`. Sin errores nuevos.
- **Cuenta:** por día de Argentina, con las mismas tablas que aplican el tope (un pedido que falló en la IA cuenta; las boletas que lee el asistente también). Los topes salen de `config/ia.json`. `usadas` puede superar `tope` si se bajó el tope durante el día.
- **Asistente:** su cupo no se repite acá; sigue en `GET /api/asistente/estado`.

## Rubro del renglón del ticket (C-Venta, cierre de la caja)
- **Conectado.** Cada ítem de la venta que devuelve la API (ticket, espera, detalle) suma `"rubro_nombre"` (se omite si el renglón no tiene rubro); el ticket lo usa para el cuadrado con la letra.

## Clientes y cobro de cuenta: lo dibujado que no existe (T-CERO-07)
- **Resuelto (fidelidad):** todo lo de esta sección está hecho (T-NUE-41 a 48) y conectado, salvo el QR automático en el cobro de cuenta, que ninguna lámina dibuja y se sigue anotando a mano.
- **«Qué se paga» (L-Cobrar):** falta un endpoint que adelante la imputación FIFO de un monto (compra, debía, se paga, queda). Se muestra solo Debe / Paga / Va a deber.
- **Transferencia o QR automáticos en el cobro de cuenta:** hoy se anota a mano; no hay espera ni candidatas.
- **Comprobante del cobro de cuenta:** no se imprime ni se reimprime; no hay «Hacer factura por este pago» en efectivo; la respuesta del cobro no trae el número ni el CAE de la factura.
- **Pagar de más (saldo a favor):** el backend rechaza un monto mayor que la deuda.
- **«Imprimir la lista» de deudores (L-Deudores):** no hay endpoint.
- **Medio en los movimientos:** `GET /api/clientes/{id}/movimientos` no dice con qué pagó («Pagó · efectivo»).

### Nota de crédito de un cobro de cuenta: saldo de la factura (RF-38, ADR 0109)
- **Backend hecho (B-060). Pantalla conectada (F-041, 2026-12-27).** En `GET /api/clientes/{id}/movimientos`, `movimientos[].factura`
  suma `saldo_centavos` (monto menos notas con CAE; una nota pendiente no resta; 0 = anulada entera). No viaja en la
  respuesta del cobro.

### Ventas: cuándo ofrecer «Facturar de nuevo» (RF-38, ADR 0109)
- **Backend hecho (B-060). Pantalla conectada (F-041, 2026-12-27).** `GET /api/ventas/{id}` suma `refacturable_centavos` en la raíz
  (la «C» y los pagos digitales que hoy se pueden rehacer; 0 = nada). Con la nota de un pago en trámite o rechazada vale 0,
  aunque la ventana «Facturar de nuevo» sigue diciendo qué falta.

### Comprobantes: `pago_id` en la factura de un cobro recibido unido a la venta (F-041, revisor de caja)
- **Falta el backend.** `GET /api/fiscal/comprobantes` no manda `pago_id` en la factura de un cobro recibido que quedó unido a la venta. Sin ese dato, «Facturar de nuevo» no puede saber si ese pago ya se rehízo, y la pantalla no lo cubre todavía.
- Lo que haría falta: `pago_id` en cada comprobante de la respuesta, también en el de un cobro recibido unido a una venta, para que `refacturable_centavos` lo descuente.

# Fidelidad al lienzo: backend hecho

### Revisado sin cambios de backend (K-Espera-fallas, Q-Listas-de-precios, I-Mapa-de-productos)
- **Cobrar de nuevo con el Point:** ya se puede. Tras vencer un intento, `IniciarCobroPoint` abre enseguida uno nuevo, con otra clave y referencia (CP-36, probado); solo espera si Mercado Pago pidió esperar (429). Un intento sin saber si pagó sigue bloqueando hasta resolverlo.
- **Listas de precios:** `GET /api/compras/listas/comparar` manda `unidades_por_pack` (la pantalla escribe «Caja de N», «Pack de N» o «Unidad») y ordena por costo por unidad; `estimado` marca «≈».
- **Mapa de productos:** `GET /api/informes/mapa-productos` ya manda los dos números: `margen_neto_pb` y `margen_sobre_costo_pb`. La pantalla elige cuál mostrar.

### PIN único entre usuarios (H-Usuario-nuevo-y-PIN, fidelidad)
- **Backend hecho (T-NUE-95). Conectado (fidelidad).** `POST /api/usuarios`, `POST` de cambio de PIN de un cajero y el cambio de PIN del Dueño (mismas rutas y permisos) suman 409 `pin_repetido` «Ese PIN ya lo usa otra persona.» y 429 `pin_bloqueado` con `Retry-After` desde la quinta coincidencia en una hora. ADR 0107.

### Cobro de cuenta sin nada para facturar (L-Cobrar, fidelidad)
- **Backend hecho (T-NUE-94). Conectado (fidelidad).** Con «Hacer factura» sobre algo sin nada facturable (saldo inicial, ya facturado), `POST /api/clientes/{id}/pagos` sigue dando 409 `nada_para_facturar` sin cobrar nada.
- La respuesta del cobro (201, también el digital) suma `"sin_factura_motivo": "nada_para_facturar"` cuando no lleva factura porque no había qué facturar (se omite en los demás casos y al releer un cobro). Con ese campo la pantalla no debe decir «El efectivo no se factura.» ni «ya estaba facturado», sino «Ese pago no tiene nada para facturar.».

### Buscar sin turno abierto (C-Sin-turno, fidelidad)
- **Backend hecho (T-NUE-93). Conectado (fidelidad).** `GET /api/caja/busqueda` (misma ruta y respuesta) ya no da 409 `sin_turno`: sin turno también busca, solo lectura. Agregar al ticket sigue exigiendo turno (RF-20).

### Auditoría: acciones nuevas (I-Auditoria, fidelidad)
- **Backend hecho (T-NUE-91). Conectado (fidelidad).** RN-21, propuesta 0111.
- `GET /api/auditoria`, `.csv` y `/filtros` suman los códigos `COMPRA_CARGADA` (resumen «Distribuidora Sur · $237.097,20»), `PRODUCTO_DADO_DE_BAJA` (el nombre), `CUENTA_COBRO_CONECTADA` («Mercado Pago · Verdulería»; antes era `CONFIGURACION_CAMBIADA`, que sigue para reemplazar la clave) y `BACKUP_SUBIDO` («Subida a Google Drive», con `usuario.nombre` = «Sistema»; el filtro por usuario del Dueño también la trae). Lo anterior no se completa hacia atrás.

## «Cómo sale el precio» (T-NUE-25, RF-40)

**Backend hecho. Conectado (fidelidad).**

- `POST /api/catalogo/precio-sugerido` (mismo cuerpo y permisos que hasta ahora) suma a la respuesta `margen_centavos` («Margen 35 % + $677,60»), `sin_redondear_centavos` («daba $2.613,60») y `redondeo_centavos` («+ $36,40»). `multiplo_centavos` es el «a $50». Siempre: costo + margen = sin redondear; sin redondear + redondeo = `precio_centavos`. Desde T-NUE-100 (ADR 0110) se redondea al más cercano y `redondeo_centavos` puede ser negativo.
- Las filas «Costo / IVA / Costo final» salen de `POST /api/catalogo/costo-con-impuestos` (la ruta que ya usa la ficha).

## «Impuestos del costo»: otros impuestos como porcentaje libre (T-NUE-26, RF-92)

**Backend hecho. Conectado (fidelidad).** Migración `0086_costo_porcentajes`.

- `POST /api/productos` y `PUT /api/productos/{id}`: campos opcionales `costo_iva_pb` (0, 1050 o 2100) y `costo_otros_impuestos_pb` (0 a 10000), junto con `costo_neto_centavos` y **sin** `costo_impuestos_ids`. `costo_centavos` tiene que ser el final que da `POST /api/catalogo/costo-con-impuestos` con los mismos datos.
- La ficha devuelve los tres (`costo_neto_centavos`, `costo_iva_pb`, `costo_otros_impuestos_pb`); null si el costo es el final. El Cajero no los recibe.
- Errores: 400 `datos_invalidos` (final que no coincide, porcentajes con ids, sin neto, fuera de rango).
- Como el resto del `PUT`, si no se mandan se limpian. Si el costo cambia por otro camino (compra, grupo, aumento), se limpian solos.
- La forma vieja con `costo_impuestos_ids` (impuestos con nombre) sigue andando.

## «Stock de …»: como diga su categoría, siempre o no controlar (T-NUE-27, RF-19)

**Backend hecho. Conectado (fidelidad).** Migración `0087_stock_excluido`; propuesta 0090.

- `POST /api/productos` y `PUT /api/productos/{id}`: campo opcional `control_stock`: `categoria`, `siempre` o `no_controlar`. Si viene, gana sobre `controla_stock`. Cambiarlo es solo del Dueño verificado (igual que `controla_stock`).
- La ficha suma `control_stock` y `categoria_controla_stock` («Gaseosas y aguas: se controla»). `controla_stock_efectivo` ya respeta «No controlar».
- Errores: 400 `datos_invalidos` «Elegí cómo se controla el stock.»; los de permisos de `controla_stock`.
- «Con el control de stock apagado en Configuración» sale del interruptor `stock_control_global`, que la pantalla ya lee.

## «Usar la foto sugerida» en un producto guardado (T-NUE-28, RF-12, ADR 0095)

**Backend hecho. Conectado (fidelidad).**

- `POST /api/productos/{id}/foto/sugerida/buscar` (sin cuerpo). Solo el Dueño.
- 200: `{"codigo": "779…", "url": "/api/catalogo/ean/779…/foto-sugerida", "fuente": "openfoodfacts", "licencia": "…", "enlace": "…"}`.
- Errores: 404 `sin_foto_sugerida` (sin código consultable o ninguna fuente trae foto); 502 `foto_sugerida_no_disponible` (sin conexión); 404 `no_existe`.
- «Usar esta foto»: `POST /api/productos/{id}/foto/sugerida` con `{"codigo"}`, como hasta ahora.
- La pantalla llama a buscar solo cuando el Dueño toca el botón (sale a internet).

## «Aumentar precios»: redondeo, costo y bajas (T-NUE-29, RF-13, RF-40)

**Backend hecho. Conectado (fidelidad).** Propuesta 0091.

- `POST /api/catalogo/aumento/previsualizar` y `POST /api/catalogo/aumento`: suman `multiplo_centavos` (opcional; ausente = el configurado; 0 = sin redondear) y `aumentar_costo` (bool). `valor_pb` y `valor_centavos` admiten negativos (bajar). El mismo cuerpo va en los dos pasos (la huella los incluye).
- Cada fila suma `costo_antes_centavos`, `costo_despues_centavos` y `pack_unidades` («el pack ×6 mantiene su precio»; null sin pack con precio). `multiplo_centavos` de la respuesta es el usado.
- «Etiquetas que van a la cola» = productos de `filas` cuyo precio cambia; una fila puede cambiar solo el costo. «Un grupo cuenta como una fila»: agrupar por `grupo_precio_nombre`.
- Errores: 400 `datos_invalidos` («Con esa baja … quedaría sin precio.», porcentaje fuera de -99,99 %…10.000 % o 0, importe 0); 409 `vista_previa_vencida` («2 precios cambiaron mientras mirabas»: la respuesta no dice cuántos).
- Solo el Dueño.

## Balanza, sinónimos y categorías (T-NUE-30, RF-03, RF-87, RF-63)

**Backend hecho. Conectado (fidelidad).** Migración `0088_sinonimo_quitado`.

- «Exportar a la balanza»: `GET /api/balanza/plu/estado` suma `pesables`, `con_plu`, `sin_precio` y `productos_sin_precio: [{"id", "nombre", "plu"}]` («Ver los 3 sin precio»). Salen del catálogo de hoy. Solo el Dueño (el Cajero sigue pudiendo exportar; «ya estaba al día» = `cambiado: false`).
- Sinónimos «Quitar»: `DELETE /api/sinonimos/{id}` → 204 (baja lógica; se puede volver a cargar). 404 `no_existe` si ya estaba quitado. Solo el Dueño. La columna «Vale» es `ambos_sentidos` y «Prendido» es `activo`, que ya estaban.
- Categorías: `GET /api/categorias` suma `productos` (activos) en cada fila.
- Rubros: `GET /api/rubros/resumen` suma `categorias` y `no_borrable` (`con_productos`, `cuit`, `cuenta` o null = «Se puede borrar»).
- Genéricos: la lámina no pide datos nuevos.

## Grupos: «Mandar las etiquetas a la cola» (T-NUE-31, RF-13, RF-93)

**Backend hecho. Conectado (fidelidad).**

- Campo opcional `mandar_etiquetas` (ausente = `true`, como hasta ahora) en `POST /api/grupos-precio/juntar`, `POST /api/grupos-precio/{id}/productos`, `PUT /api/grupos-precio/{id}` y `PUT /api/productos/{id}`.
- Con `false`, ese cambio de precio no encola etiquetas; el historial y la auditoría quedan igual. Sin errores nuevos.

## Ofertas: días, ritmo y lo ganado (T-NUE-32, RF-14, RF-85). Backend hecho. Conectado (fidelidad)

Todas las rutas son solo del Dueño (403 al cajero), como el resto de `/api/ofertas`.

- `POST /api/ofertas`, `PUT /api/ofertas/{id}` y `POST /api/ofertas/simular`: campo opcional `dias_semana` (`[1..7]`, 1 = lunes; vacío o ausente = todos los días). Otro valor: 400 `datos_invalidos` «Los días van del 1 (lunes) al 7 (domingo).». En `PUT` hay que mandarlo siempre (ausente = todos). Con ventas, cambiarlo se rechaza como cualquier otro campo (solo título y fin).
- Toda oferta devuelta trae `dias_semana`; `vigente` es `false` los días que no rige y la caja no la aplica ni la avisa. El cartel agrega «, lunes y sábados» a la vigencia.
- `GET /api/ofertas`: cada oferta suma `vendido_milesimas` (unidades en milésimas o gramos en pesables, sin devoluciones) y el cuerpo `ganancia_mes_centavos` y `ganancia_mes_tipo` (`real`|`estimada`), del mes en curso en hora de Argentina, neta de costo y comisiones.
- `GET /api/ofertas/{id}`: suma `ritmo: {vendia_por_dia_milesimas, necesita_por_dia_milesimas|null}`. `POST /api/ofertas/simular` devuelve `{evaluacion, ritmo}`. Ritmo = producto principal (el complemento en venta cruzada) en los 30 días antes del inicio (o antes de hoy si no empezó). `necesita` es `null` si no venía vendiendo o la oferta no deja margen.
- `GET /api/ofertas/{id}/resultado`: suma `vendidas_milesimas`, `dias` (días en que rigió, en hora de Argentina: desde el inicio hasta hoy, el fin de la vigencia o el día en que se terminó, lo que pase antes; si vale solo algunos días de la semana, cuenta solo esos), `vendidas_por_dia_milesimas` y `antes_por_dia_milesimas`. La ganancia con y sin oferta ya venía.

## Ofertas que se pisan (T-NUE-33, RF-14, RN-18, ADR 0098). Backend hecho. Conectado (fidelidad)

- `POST /api/ofertas`, `PUT /api/ofertas/{id}` y `/activar` ya no responden 409 `oferta_solapada`: guardan igual.
- Toda oferta devuelta (lista, detalle, alta, edición, activar, finalizar) puede traer `se_pisa_con: [{oferta_id, titulo, vigencia_desde, vigencia_hasta}]` (ofertas ACTIVA con algún producto en común en esas fechas; ausente si no hay o la oferta está terminada). Fechas en UTC.
- `POST /api/ofertas/simular` devuelve además `se_pisa_con` (arreglo, puede ser vacío) y acepta `oferta_id` opcional para no contarse a sí misma al editar.
- Caja: sin cambios de contrato. Un producto con dos ofertas entra a precio normal, sin `oferta_id` en la línea, y el descuento llega como ítems `AJUSTE` («Oferta: …»).
- `POST /api/ofertas/sugerencias/aceptar` y los borradores del asistente siguen dando `oferta_solapada`.

## Ideas de combos (T-NUE-34, RF-85). Backend hecho. Conectado (fidelidad)

- `GET /api/ofertas/sugerencias?dias=N` (Dueño): `N` de 7 a 365; sin él, `dias_analisis` de `config/combos.json` (90). Otro valor: 400 «El período va de 7 a 365 días.». La respuesta ya traía `dias`, `desde` y `hasta`; cada sugerencia suma `frase` («A + B: llevá los dos y ahorrá»; «tres» en ternas), solo para mostrar.
- `POST /api/ofertas/sugerencias/aceptar`: cuerpo suma `tipo` (`COMBO` | `CRUZADA`, por defecto `CRUZADA`) y `dias` (el período con que se vio la lista). `COMBO` = precio del conjunto menos `descuento_propuesto_centavos`. Otro tipo: 400.
- El título del borrador lo escribe la IA si el asistente y la IA están prendidos, hay clave y queda cupo (puede tardar unos segundos); si no, o si falla, «A → B». No hay que hacer nada en la pantalla: viene en `oferta.titulo`.
- Una idea ya armada como combo o cruzada da `oferta_existente_id` / 409 como antes.

## Compra: impuestos, autor y origen del historial (T-NUE-35, RF-65, RF-92, RF-37). Backend hecho. Conectado

- **Conectado (fidelidad)** la compra (formulario, boleta y detalle). El historial de precios del producto no es de Compras.
- `POST /api/compras` (Dueño): campos opcionales `iva_centavos` y `percepciones_centavos`, los dos ya incluidos en el total (que sigue saliendo de las líneas). Negativos o que juntos pasen el total: 400 `datos_invalidos` «El IVA y las percepciones no pueden superar el total.». «Otros impuestos» de la boleta va en `percepciones_centavos`.
- `GET /api/compras`, `GET /api/compras/{id}` y el alta suman `subtotal_centavos`, `iva_centavos`, `percepciones_centavos` (los tres `null` si la compra se cargó sin desglose), `usuario_nombre`, y en las anuladas `anulada_por` y `anulada_en` (UTC).
- `GET /api/productos/{id}/historial` suma `usuario` (nombre), `compra_id`, `compra_numero` y `proveedor` (`null`/ausente si el cambio no salió de una compra; los cambios anteriores a esta versión tampoco los tienen). `origen` sigue igual (`MANUAL`, `COMPRA`, `BOLETA_IA`, …).

## Boletas: total, bonificación y lectura previa (T-NUE-36, RF-41). Backend hecho. Conectado

- **Conectado (fidelidad)** (Q-Boleta-subir, Q-Boleta-revisar, Q-Cargar-compra).
- `GET /api/compras/boleta/estado?sha256=<hex de la foto, opcional>` (Dueño): `{lecturas_hoy, tope, ultima, lectura_previa}`. `ultima` y `lectura_previa` son `null` o `{lectura_id, proveedor_id, leida_en}` (el nombre del proveedor lo pone la pantalla). `lectura_previa` = la misma foto, leída hace menos de 24 h y sin compra: «Abrir esa lectura» = `GET /api/compras/boleta/lecturas/{lectura_id}`, que ahora también abre las lecturas manuales. SHA-256 mal formado: 400. `POST /leer` no cambia: si la pantalla no pregunta, vuelve a leer como antes.
- `POST /api/compras/boleta/leer` y `GET .../lecturas/{id}`: suman `total_leido_centavos` (`null` si no se ve). Una línea de bonificación trae `descuento_centavos` (positivo), `motivos: ["no_es_producto"]`, `tildable: false`, sin producto ni propuesta.
- `POST /api/compras` y `POST /api/compras/boleta/confirmar`: campos opcionales `descuento_centavos` (menor que la suma de las líneas; si no, 400), `iva_centavos` y `percepciones_centavos`. El total guardado (y la deuda) es líneas menos descuento; los costos no cambian. La compra devuelta suma `descuento_centavos`.
- «Pasar a la compra» no necesita ruta: la pantalla lleva la revisión al formulario y guarda con `/confirmar`.

## Listas de precios: IVA y listas cargadas (T-NUE-37, RF-17). Backend hecho. Conectado

- **Conectado (fidelidad)** (Q-Lista-revisar, Q-Listas-de-precios).
- `POST /api/compras/listas/confirmar`: campo opcional `precios_con_iva` (`true`, `false` o ausente/`null` = la lista no lo aclara). La pantalla puede proponerlo desde `costo_sin_impuestos` del proveedor.
- `GET /api/compras/listas/comparar`: cada cotización suma `precios_con_iva` y `estimado` (mostrar «≈»). `costo_unitario_centavos` pasa a ser el precio final (con IVA y otros si correspondía sumarlos); `precio_costo_centavos` sigue siendo lo que dice la lista. «Mejor» y la diferencia usan el final. «Lista vieja» (más de 30 días) la calcula la pantalla con `vigencia_desde`.
- `GET /api/compras/listas` (Dueño): `{listas: [{proveedor_id, proveedor_nombre, vigencia_desde, productos, precios_con_iva}]}`, la última de cada proveedor activo, la más nueva primero.
- «Lecturas de hoy»: ya la daba la ruta de usos de IA.

## Pedidos y pagos (T-NUE-38, RF-90, RF-43). Backend hecho. Conectado

- **Conectado (fidelidad)** (Q-Pedido-*, Q-Pagos). `piezas` se muestra; ninguna lámina dibuja dónde cargarlo.
- Pedido (`GET/POST/PUT /api/pedidos...`): el renglón suma `piezas` (opcional, 1 a 9999, solo pesables). El pedido suma `proveedor_contacto`, `contacto_envio`, `medio_envio` (`WHATSAPP`/`COPIADO`) y `llega` (AAAA-MM-DD). `total_costo_estimado_centavos` viene siempre que haya costos, se incluyan o no en el texto; en un enviado, el total y `ultimo_costo_centavos` son los guardados al enviar (`null` en los enviados antes).
- `POST /api/pedidos/{id}/enviar`: cuerpo opcional `{incluye_costos, medio, llega}`. Sin `medio`: WhatsApp si hay teléfono válido. Sin `llega`: próximo día de visita. 400 si la fecha es anterior a hoy o el medio no existe.
- `GET /api/pedidos`: cada fila suma `total_costo_estimado_centavos` y `llega` («Pedidos por llegar» = `?estado=ENVIADO`).
- Texto de WhatsApp: nuevo formato (ADR 0101), «1 pack» en singular.
- Pagos: suman `cerrado_por_nombre`; marcar pagado uno ya pagado da 409 `pago_cerrado` con «Este pago ya lo marcó Carlos hoy a las 16:02.». «Deshacer» ya existe (`/reabrir`) y «Ver todos» es `?estado=PAGADO`.
- Pruebas e2e a ajustar al conectar: `compras-reposicion.spec.ts` (texto `{producto} x 36` pasa a `• 36 u. {producto}`; el enviado ahora trae el costo) y `compras-agenda.spec.ts` (mensaje del pago ya pagado).

## Proveedores y reposición (T-NUE-39, RF-66, RF-18). Backend hecho. Conectado

- **Conectado (fidelidad)** (Q-Proveedores, Q-Reposicion).
- `GET/POST/PUT /api/proveedores...`: suma `rubro` (texto libre, hasta 100). En `PUT`, ausente lo conserva; `null` o `""` lo borra.
- `GET /api/reposicion`: en productos por unidad con `unidades_por_pack` > 1, `cantidad_sugerida_milesimas` viene redondeada hacia arriba a packs enteros (la pantalla muestra `cantidad / (pack × 1000)` + «pack»/«packs»). `stock_aviso_milesimas` es `null` sin «Avisar con»: esos productos no se marcan en rojo.
- «Vencida hace 2 días» (Q-Compras) no necesita backend: `pago.vence` ya viene en cada compra.

## Fidelidad al lienzo: backend que falta

### Productos: marcas para el filtro y el aumento (P-Productos, P-Aumento, fidelidad)
**Backend hecho (T-NUE-79). Conectado (fidelidad).** `GET /api/productos/marcas` → `{"marcas":["Arcor","Coca-Cola"]}`: marcas de los productos activos, una por marca sin mirar mayúsculas, en orden alfabético (vacío: `[]`). Cajero y Dueño. Sin errores propios.

### Ficha del Cajero: historial de precio, ventas y oferta (P-Vista-del-cajero, fidelidad)
**Backend hecho (T-NUE-80). Conectado (fidelidad).** Cajero y Dueño, sin PIN; no llevan costos ni márgenes (RN-24). Errores: `404 no_existe`.
- `GET /api/productos/{id}/historial-precios` → `[{"fecha","precio_centavos","precio_anterior_centavos"|null,"usuario"}]`, del más nuevo al más viejo. Precio de venta (por kilo en un pesable).
- `GET /api/productos/{id}/ventas-resumen` → `{"vendido_mes_milesimas","ultima_compra":fecha|null,"oferta_vigente":{"id","titulo","tipo","precio_centavos"|null,"cantidad_minima","hasta"}|null}`. `precio_centavos` es el de la oferta (por `cantidad_minima` unidades en `CANTIDAD`, el total en `COMBO`; `null` en `CRUZADA`); con varias, gana la de `PRECIO` más barata. `hasta` en UTC. La ruta vieja `.../resumen-ventas` (solo Dueño) no cambia.

### Grupo de precio: costo sin impuestos (P-Grupos, fidelidad)
**Backend hecho (T-NUE-81). Conectado (fidelidad).** Solo Dueño, como el resto de grupos. No se guarda en el grupo: es el desglose que comparten sus productos.
- `GET /api/grupos-precio/{id}` suma `costo_neto_centavos` (null sin desglose o si los productos no coinciden), `costo_impuestos_ids` (`[]`), `costo_iva_pb`, `costo_otros_impuestos_pb` (mismos nombres que en el producto; no `costo_otros_pb`).
- `PUT /api/grupos-precio/{id}` acepta esas claves. Con `costo_neto_centavos` presente cambia el desglose (con `costo_impuestos_ids` **o** `costo_iva_pb`+`costo_otros_impuestos_pb`): el `costo_centavos` se calcula y, si viene, tiene que coincidir; `null` borra el desglose; ausente no lo toca. Cambiar el costo final pide `confirmar_grupo` como antes y copia costo y desglose a todos los productos. La respuesta suma las cuatro claves. Errores: `400 datos_invalidos`, `409 confirmar_grupo`, `409 grupo_vacio`.

### Oferta: cuánto se habría ganado sin ella (P-Oferta, fidelidad)
**Backend hecho (T-NUE-82). Conectado (fidelidad).** `GET /api/ofertas/{id}/resultado` suma `sin_oferta_centavos`: ganancia (margen con el costo de hoy, sin comisiones) de las unidades que se vendían en `dias` al ritmo anterior (`antes_por_dia_milesimas`), a precio normal; `null` si no venía vendiendo.

### Oferta: de qué compra sale el costo (P-Oferta, fidelidad)
**Backend hecho (T-NUE-83). Conectado (fidelidad).** La `evaluacion` de `POST /api/ofertas/simular`, `GET /api/ofertas/{id}` y las respuestas de crear/modificar/activar no cambian de ruta; `simular` y `GET /{id}` suman `costo_compra_fecha` (`AAAA-MM-DD`, no UTC: la compra guarda solo el día; `null` con costo estimado o sin compras). Es la última compra no anulada del producto principal de la oferta. En el resto de las respuestas la clave viene `null`.

### Listas y compras: «Caja de N» o «Pack de N» (Q-Listas, fidelidad)
- **Falta el backend.** La pantalla dice siempre «Pack de N»: solo se guarda `unidades_por_pack`, no cómo viene, y las láminas usan «Pack de 6» y «Caja de 12» según el producto.
- `GET /api/compras/listas/comparar` (y las líneas de lista) suman `"presentacion": "PACK"|"CAJA"|null` (`null` = «Pack»), leída de la lista del corredor y corregible en la revisión. Cajero no accede, como hoy. Errores: `400 datos_invalidos` con otro valor.

### Cobro de cuenta: factura digital a nombre del cliente (L-Cobrar-transferencia)
**Backend hecho (T-NUE-84). Conectado (fidelidad).** ADR 0104, propuesta 0109. Sin rutas nuevas.
- `POST /api/clientes/{id}/pagos` y `.../transferencia`: sin `receptor` y bajo el tope (o sin tope), se guarda el documento de la ficha (DNI 96 o CUIT 80, condición 5) y la factura sale a ese nombre; vale para transferencia, QR, tarjeta y efectivo con factura. Documento ausente o que no sirve: Consumidor Final, sin error. Un `receptor` mandado se valida y se guarda aunque no se exija (`400 datos_invalidos`). Desde el tope sigue igual (`400 falta_receptor`).
- `GET /api/clientes/{id}/cobro-previa?monto=&medio=[&facturar=true]` suma `receptor: {"nombre","doc_tipo","doc_nro","condicion_iva"}|null`: a nombre de quién saldría. La pantalla arma «Factura C por $… a nombre de … (DNI …)» con eso; `null` = Consumidor Final.

### Facturas: motivo al corregir y reenviar (I-Corregir-y-reenviar)
- **Backend hecho (T-NUE-50).** **Conectado (fidelidad).** `POST /api/fiscal/comprobantes/{id}/reenviar` `{ "pin", "receptor": {…}|null, "motivo"?: "DNI mal cargado" }` → 200 el comprobante, como antes. El motivo es opcional, hasta 200 letras, se enmascaran los documentos y queda en la auditoría `COMPROBANTE_REENVIADO`. Errores: los de antes y 400 `datos_invalidos` si es largo. Solo el Dueño, con PIN.

### Facturas: conflicto de número, «Sí, con otro número» (I-Conflicto-de-numero)
- **Backend hecho (T-NUE-51)** (ADR 0099). **Conectado (fidelidad).** `POST /api/fiscal/comprobantes/{id}/destrabar` `{ "pin", "motivo", "numero_arca": 123 }` → 200 `{ "resultado": "FACTURADO", "comprobante": {…} }`, ahora también sobre una factura en conflicto. 409: `no_detenida` (no está detenida ni en conflicto), `no_trabado`, `numero_usado`, `numero_no_esta`, `otra_factura`, `serie_ocupada`, `consulta_fallida`, `consulta_ambigua`. Solo el Dueño, con PIN. «No» sigue siendo `confirmar_conflicto: true`.

### Facturas: «Trabada: espera a la anterior» (I-Facturas-pendientes)
- **Backend hecho (T-NUE-52).** **Conectado (fidelidad).** `GET /api/fiscal/pendientes`: un comprobante sin número cuya serie (CUIT + punto de venta + tipo) está trabada o vencida viene con `motivo: "ESPERA_ANTERIOR"`, `espera_a_id` (el comprobante que la traba, para «Ver por qué»), `acciones: []` y `reintentable: false`. Es derivado: el estado sigue `PendienteCAE`. Una rechazada no traba: ya soltó su número (no es como dice el renglón de la lámina «las facturas siguientes esperan»).

### Facturas: columnas y filas de «Ventas sin factura» (I-Facturas-todo-en-orden)
- **Backend hecho (T-NUE-53).** **Conectado (fidelidad).** `GET /api/fiscal/pendientes`:
  - cada `eventos[]` y `omitidos[]` suma `"medio"`, `"cuenta_nombre"` (o `null`), `"monto_centavos"` (lo cobrado sin factura) y `"numero_ticket"` (o `null`).
  - `descartados: [{"comprobante_id", "venta_id"|null, "numero_ticket"|null, "creado", "descartado", "motivo", "medio", "cuenta_nombre"|null, "monto_centavos"}]`, los de los últimos 30 días, del más nuevo al más viejo. No suman en `alertas`.
  - `medio`: `Efectivo`, `Transferencia`, `QR`, `Tarjeta con Point`, `Tarjeta a mano`, `Tarjeta`, `Fiado`, `Varios`, `Mercado Pago` (cobro sin venta que no es transferencia) o `""`.
- **«Ver la venta»**: **Conectado (fidelidad).** Abre el detalle de la venta en la caja (el mismo de `Alt+T`), sin cambios de backend.

### Cobros recibidos: nombre, medio y venta (I-Cobros-recibidos, T-CERO-08)
- **Backend hecho (T-NUE-54). Conectado (fidelidad)** (propuesta 0100, ADR 0100, migración `cobro_recibido_pagador`).
- **Contrato:** `GET /api/cobros-recibidos` suma por cobro, todos opcionales (no vienen si no hay dato): `nombre_pagador` (nombre e inicial), `medio` (`"qr"` | `"point"`), `venta_facturada` (bool, solo con `venta_numero_ticket`), `marcado_por` (solo en `NoEsVenta`), `venta_sugerida` (número de ticket, con `motivo_a_revisar: "monto_distinto_venta"`), `pago_anotado` `{fecha_hora, cliente, monto_centavos}` (con `motivo_a_revisar: "pago_anotado"`; `cliente` puede ser `""`) y `comprobante.punto_venta`. Mismos errores que antes.
- **Límites:** en las transferencias al CVU Mercado Pago no informa quién envió. El aviso en vivo (WebSocket) no lleva el nombre: la pantalla lo toma al recargar la lista.

### Nota de crédito de un cobro: motivo (I-Nota-de-credito-y-pausa, T-CERO-08)
- **Backend hecho (T-NUE-55).** **Conectado (fidelidad).** `POST /api/fiscal/cobros-recibidos/{id}/nota-credito` `{ "pin", "monto_centavos"?, "motivo"?: "Se devolvió la plata" }` → 200 como antes. Motivo opcional, hasta 200 letras, con los documentos enmascarados, en la auditoría `NOTA_CREDITO_COBRO`. 400 `datos_invalidos` si es largo; el resto igual. Solo el Dueño, con PIN.

### Conciliación: datos del cobro en «Lo que no cierra» (I-Conciliacion, T-CERO-08)
- **Backend hecho (T-NUE-49; `nombre_pagador` en T-NUE-92).** **Conectado (fidelidad).**
- **Contrato:** `GET /api/fiscal/conciliacion` suma por inconsistencia `fecha_hora` (RFC 3339) y, en `cobro_sin_factura`, `cuenta_nombre`, `medio` y `nombre_pagador`.

### Informes › Ganancia, Mermas, Movimientos y Auditoría: planillas e impresión (T-CERO-08)
- **Backend hecho (T-NUE-56). Conectado (fidelidad).**
- Planillas: `GET /api/informes/rentabilidad.csv?desde&hasta` (un renglón por producto), `GET /api/mermas.csv?desde&hasta`, `GET /api/auditoria.csv?desde&hasta[&accion&usuario_id]` (todas las entradas, sin paginar) → 200 `text/csv` con `Content-Disposition`, como `ventas.csv` (`;`, BOM, CRLF).
- Impresión: `POST /api/informes/rentabilidad/imprimir?desde&hasta`, `POST /api/mermas/imprimir?desde&hasta`, `POST /api/informes/control/imprimir?desde&hasta`, sin cuerpo → 204. Sin pulso de cajón.
- Errores: 400 `datos_invalidos` (fechas), 409 `no_disponible` (sin impresora o falló), 403 `sin_permiso`. Solo el Dueño. La planilla de Movimientos sigue siendo `GET /api/informes/control.csv`.

### Mapa de productos: cantidad y stock (T-CERO-08)
- **Backend hecho (T-NUE-57).** **Conectado (fidelidad).** `GET /api/informes/mapa-productos`: cada producto suma `cantidad_milesimas` (vendido en el período, 0 sin ventas), `unidad` (`"u"` | `"kg"`) y `stock_milesimas` (`null` sin control de stock).

### Movimientos de caja: cancelaciones, renglones quitados, retiros e ingresos (T-CERO-08)
- **Backend hecho (T-NUE-58).** **Conectado (fidelidad).** `GET /api/informes/control` (y CSV): `eventos[].tipo` suma `TICKET_CANCELADO`, `RENGLON_QUITADO`, `RETIRO`, `INGRESO` (mismos campos; `ANULACION` sigue siendo la devolución). El resumen y cada usuario suman `cancelados` y `cancelado_centavos`. Renglones, retiros e ingresos no suman en el resumen ni crean fila en `usuarios`.
- Diferencia: la frase va en **`motivo`**, para todos los tipos (es lo que la pantalla muestra): «8 productos · «…»», «Con la tecla del cajón», «Venta 1.170 · «…»», «10 % a la venta 1.266», «Jamón cocido 0,300 kg», el concepto del retiro o ingreso. `detalle` es la descripción (descuento, renglón) o el concepto; vacío en los demás.
- El pago a proveedor no está en este informe.

### Auditoría: total y frase del detalle (T-CERO-08)
- **Backend hecho (T-NUE-59). Conectado (fidelidad).** `GET /api/auditoria` suma `total` (entradas del período con `accion` y `usuario_id`, sin paginar) y cada entrada `resumen` (se omite si el detalle no alcanza para una frase). La planilla suma la columna `Resumen`.
- «Solo con PIN» lo filtra la pantalla sobre lo cargado: el backend no tiene ese parámetro.

### Precios sin cambiar: elegir el plazo (T-CERO-08)
- **Backend hecho (T-NUE-60). Conectado (fidelidad).** `GET /api/productos/desactualizados?dias&desde&limite`: `dias` opcional (1..3650; sin él, el configurado), la respuesta trae el `dias` usado. Solo Dueño; 400 `datos_invalidos` fuera de rango. No cambia la configuración.

### Mermas: qué pasa con el stock antes de dar de baja (T-CERO-08)
- **Backend hecho (T-NUE-61). Conectado (fidelidad).** `GET /api/mermas/vista-previa?producto_id&cantidad_milesimas` (cantidad opcional): 200 `{stock_milesimas|null, queda_milesimas|null, perdida_centavos|null}`; 404 `no_existe`, 400 `datos_invalidos`, 409 `producto_no_aplica` (precio libre). `stock` y `queda` son `null` sin control de stock.
- **Permisos (cambia):** `GET` y `POST /api/mermas` y la vista previa también para el Cajero. Para él las respuestas **omiten** `costo_unitario_centavos`, `costo_centavos`, `costo_real`, `costo_merma_centavos`, `costo_consumo_centavos`, `costo_total_centavos` y `costo_estimado`; `perdida_centavos` va `null`; `por_producto` sale ordenado por producto. La planilla y la impresión siguen siendo del Dueño.
- **Conectado (fidelidad).** La pestaña se muestra al cajero sin las columnas de costo.

### Hoy: tope anual y deuda vencida (T-CERO-08)
- `DEUDA_VENCIDA`: **Backend hecho (T-NUE-62). Conectado (fidelidad).** `GET /api/salud/avisos` suma `{"codigo":"DEUDA_VENCIDA","nivel":"advertencia","texto":"3 clientes con la deuda vencida.","datos":{"cantidad":3}}` cuando hay clientes activos con saldo vencido (RF-86). No sale en la previa ni en el Cierre Z.
- `TOPE_ANUAL` (grupo «tener en cuenta»: «El Molino va por el 92 % del tope anual.»): lo programa otro carril. En Hoy, la pantalla ya lo dibuja con su botón.

### Asistente: paso en curso de la consulta (H-Asistente-estados, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-63).** `GET /api/asistente/estado` (Dueño verificado, como antes) suma `"paso_actual": 2|null` y `"buscando": "ventas"|null`: van siempre, en `null` si no hay consulta o todavía no corrió ninguna función. Entre un paso y otro queda el último. Palabras: `ventas`, `productos`, `precios`, `etiquetas`, `ofertas`, `cobros`, `turnos`, `números`, `compras`, `costos` o `datos`.

### Asistente: nombre del archivo de la boleta adjunta (H-Boleta-y-respondiendo, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-63, migración 0095).** El `adjunto` de `POST /api/asistente/mensajes` y de `GET /api/asistente/conversaciones/{id}` suma `"nombre": "boleta.jpg"|null` (`null` en los adjuntos de antes o sin nombre; sin carpetas, hasta 200 letras). Sale del `filename` de la parte `foto` del multipart; no va al modelo.

### Asistente: total de la compra a revisar (H-Boleta-y-respondiendo, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-63).** Cada borrador `COMPRA_A_REVISAR` (respuesta del mensaje y conversación guardada) suma `"total_centavos": 4850000|null`: la suma de las líneas leídas (la propuesta de compra; en las que no cruzaron con un producto, precio por cantidad de la boleta). Es `null` si ninguna línea trae los dos datos. No va al modelo.

### Asistente e IA: fecha de la clave y clave rechazada (H-Asistente-e-IA, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-64, migración 0096).** `GET /api/ia/estado` suma `"clave_cargada_en": "2026-12-23T11:02:00.000Z"|null` (UTC; `null` sin clave o dañada) y `clave` puede ser `"rechazada"`: está guardada pero Google la rechazó en la última llamada (asistente, boletas, listas, fotos o categorías). Vuelve a `"configurada"` cuando Google contesta o se carga otra clave; una caída de internet no la cambia. «Termina en …x7Qk» no se hace: la clave no sale de la PC, ni en parte (RNF-04).

### Emparejar: nombre del local e intentos que quedan (H-Emparejar, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-65).** Sin emparejar, `GET /api/sesion` responde `{"emparejado":false,"nombre_local":"Almacén Don José"}` (el nombre de fantasía del local; sin ese dato, el campo no va; emparejada, tampoco). `POST /api/sesion/emparejar` con PIN errado sigue siendo 403 `pin_incorrecto` y suma dentro del error `"intentos_restantes": 3` (con 0, el que sigue es 429 `pin_bloqueado`).

### Primer PIN: nombre del Dueño (H-Primer-PIN, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-66).** `POST /api/dueno/pin` acepta `{"pin":"…","nombre":"José"}`; `nombre` es opcional (vacío = queda «Dueño»), hasta 60 letras; si no, 400 `nombre_invalido`. Para saber si falta el primer PIN ya no hace falta sondear: sin emparejar, `GET /api/sesion` suma `"falta_pin_dueno": true` (con PIN creado el campo no va). Sin sesión, como antes; no dice nada más.

### Primeros pasos: resultado de StarPOS y pasos saltados (H-Primeros-pasos, T-CERO-09)
**Conectado (fidelidad).** **Backend hecho (T-NUE-67, migración 0097).** `GET /api/primer-uso` devuelve `{"terminado":bool, "starpos":{"importados":3812,"para_revisar":41}|null, "saltados":["cobros"]}`. `starpos` es la última importación de StarPOS que trajo productos (`para_revisar` = duplicados más filas con error); la planilla suelta no lo cambia. `POST /api/primer-uso/terminado` acepta sin cuerpo (no toca lo saltado) o `{"saltados":[…]}` con `local`, `cobros`, `usuarios`, `productos` (otro valor, 400 `datos_invalidos`); 204. «Hoy» los avisa por `GET /api/salud/avisos`: un aviso `PRIMER_USO_PENDIENTE` (nivel `advertencia`, `datos.paso`) por cada paso saltado que siga sin hacer; no van en la previa ni en el Cierre Z.

### Configuración: marca «Cuentas de cobro» con algo para resolver (H-Local-y-equipos, T-CERO-09)
**Backend hecho (T-NUE-68). Conectado (fidelidad).** `GET /api/salud/avisos` suma `CUENTA_MP_REVISAR` (nivel `grave`, `datos: {"cuenta_id", "cuenta"}`), uno por cuenta activa de Mercado Pago cuyo token fue rechazado la última vez o no se puede descifrar. No consulta a Mercado Pago. No va en la previa ni en el Cierre Z.

### Caja y teclas: prender y apagar «Más usados» (H-Caja-y-teclas, T-CERO-09)
**Backend hecho (T-NUE-69). Conectado (fidelidad).** Flag nuevo `mas_usados_activo` (bool, prendido por defecto, aplica al instante) en la sección `flags`: `PUT /api/configuracion/flags {"huella","pin","valores"}` como los demás (PIN del Dueño y auditoría). Apagado, `GET /api/caja/turno/mas-usados` devuelve `productos: []` y el panel de la caja no trae «Más usados»; la lista se sigue fijando al abrir el turno y vuelve al prenderlo. La cantidad y los días (`mas_usados`) no cambian.

### Precios y stock: «Impuestos de las compras» (H-Fiado-precios-y-stock, T-CERO-09)
**Backend hecho (T-NUE-70, propuesta 0107). Conectado (fidelidad).** `GET` y `PUT /api/catalogo/impuestos-compra` devuelven `{"impuestos":[{id,nombre,pb,es_iva}], "iva_quitados":[…]}`; `pb` es `null` en un impuesto «a mano». `PUT {"pin", "impuestos":[{id?,nombre,pb|null}], "quitar_iva":[id], "reponer_iva":[2100|1050]}`. Distinto de lo propuesto: el campo es `pb` (no `alicuota_pb`) y el IVA **no** se saca por omitirlo de la lista, sino con `quitar_iva` (la pantalla actual no manda los renglones de IVA y los habría borrado al guardar). Un impuesto «a mano» no suma nada al costo: su importe no se pide en la compra. `pb: 0` explícito es 400.

### Local y equipos: «Etiquetas de la balanza» (H-Local-y-equipos, T-CERO-09)
**Backend hecho (T-NUE-71, ADR 0103). Conectado (fidelidad).** Distinto de lo propuesto: no va en `/api/configuracion/balanza`. `balanza_ean` es un flag editable (al instante, PIN y auditoría): `PUT /api/configuracion/flags` con `balanza_ean: {prefijos, plu_digitos, valor: "importe"|"peso", valor_digitos, decimales}`; un formato que no suma 13 cifras es 400 `datos_invalidos`. `GET /api/configuracion` suma en `flags` `formatos_balanza_ean: [{clave: "importe"|"peso", nombre, valor}]`: el elegido es el que tiene el mismo `valor` (si ninguno, es uno escrito a mano).

### Usuarios: de baja, último ingreso y reactivar (H-Usuarios-y-PIN, T-CERO-09)
**Backend hecho (T-NUE-72, migración 0099). Conectado (fidelidad).** `GET /api/usuarios` suma `activo` y `ultimo_ingreso` (UTC o `null`). Distinto de lo propuesto: los de baja vienen solo con `GET /api/usuarios?incluir_bajas=1` (la caja elige operador de la lista sin parámetro). `POST /api/usuarios/{id}/reactivar` `{"pin"?}` → 204: auditado `USUARIO_REACTIVADO`; vuelve con su PIN, sin bloqueo y **sin permisos**; ya activo, 204 sin cambios. Errores: `403 pin_incorrecto`, `404 no_existe`, `409 pin_requerido`, `409 es_dueno`, `409 nombre_repetido` (hay otro activo con ese nombre), `429`. `ultimo_ingreso` se anota al emparejar, al cambiar de operador y al crear el primer PIN.

### Cuentas de cobro: estado de la conexión con Mercado Pago (H-Cuentas-de-cobro, H-Cuenta-para-revisar, T-CERO-09)
**Backend hecho (T-NUE-68, migración 0098). Conectado (fidelidad).** `GET /api/cuentas-cobro` (y las respuestas que traen una cuenta) suma `"mp_estado": "ok"|"rechazada"|null`, `"probada_en"`, `"ultima_ok_en"` (UTC o `null`) y `"mp_cuit"` (el CUIT de la cuenta de Mercado Pago, de la última vez que se conectó o probó; `null` si no vino). Se anotan con las consultas que ya se hacían (probar, conectar, cajas, terminales, órdenes, transferencias y cobros recibidos), como mucho una vez por minuto si no cambian; sin internet o con 429 no cambian. Quitar Mercado Pago los borra.

### Cuentas de cobro: tarjeta a mano y Point en la misma cuenta (H-Cuentas-de-cobro, T-CERO-09)
**Backend hecho (T-NUE-73, migración 0100). Conectado (fidelidad)** en Configuración y en la caja (venta y cobro de cuenta filtran con los campos nuevos). `POST`/`PUT /api/cuentas-cobro` aceptan `admite_tarjeta_manual` y `admite_point` (bool, opcionales; con uno solo, el otro toma `admite_tarjeta`) y las cuentas los devuelven siempre. `admite_tarjeta` queda como «alguna de las dos» (y se calcula si mandás las nuevas). Sin ellas, se comporta como antes y un `PUT` con el mismo `admite_tarjeta` no pisa lo separado. El cobro lo hace cumplir: cuenta sin tarjeta a mano → 400 `datos_invalidos` «Esa cuenta no cobra tarjeta a mano.» (venta y cobro de cuenta); sin Point → «Esa cuenta no cobra con Point.». `?medio=TARJETA` devuelve las que admiten cualquiera: la caja tiene que filtrar con los campos nuevos. «Sonar cuando entra un cobro» ya existía (`sonido_cobros`, `PUT /api/cuentas-cobro/{id}/cobros`).

### Facturación: fechas del certificado y de la última prueba (H-Certificado-estados, T-CERO-09)
**Backend hecho (T-NUE-74, migración 0101). Conectado (fidelidad).** Las respuestas de CUIT (`GET /api/fiscal/cuits` y las que devuelven un CUIT) suman `certificado.cargado_en` y `probado_en` (UTC o `null`). `probado_en` es la última vez que ARCA entregó un ticket de acceso con ese certificado: se anota al probar la conexión o al facturar cuando se pide un TA nuevo; con un TA vigente guardado no se habla con ARCA y la fecha no cambia. Cargar otro certificado la borra. `cargado_en` de los ya cargados sale de la auditoría.

### Copias: quién hizo el turno, espacio en Drive, avance y días sin probar (H-Copias-de-seguridad, T-CERO-09)
**Backend hecho (T-NUE-75, sin migración ni llamadas nuevas a Drive). Conectado (fidelidad).**
- `GET /api/backups`: `cajero_nombre` (usuario del turno cerrado o quien pidió la copia a mano; `null` si no se sabe) y `subida.progreso_pb` (0 a 9999 mientras esa copia sube en este momento; si no, `null`).
- `GET /api/backups/drive`: `espacio_usado_bytes` = suma de las copias que **este POS subió** según su base (`null` con Drive desconectada). No se consulta Drive: si borrás archivos a mano o cambiás de cuenta de Google, el número no lo refleja.
- `GET /api/salud/avisos`: `RESTAURACION_SIN_PROBAR` con `datos.dias` desde la última prueba; si nunca se probó, `datos` viene vacío.
### Mercado Pago: clave de otro CUIT (H-Conectar-Mercado-Pago, fidelidad)
**Backend hecho (T-NUE-85). Conectado (fidelidad).** ADR 0105. `POST /api/cuentas-cobro/{id}/mp` `{"token","pin"}` → `409 {"error":{"codigo":"cuit_distinto","mensaje":"Esa clave es de otro CUIT (20-30000001-1)."}}` sin guardar nada (antes de pedir el PIN). Sin CUIT informado por Mercado Pago, conecta como antes. `/mp/verificar` sigue devolviendo el aviso `cuit_distinto`.

### Copias: «Antes de actualizar el sistema» (H-Copias-de-seguridad, fidelidad)
**Backend hecho (T-NUE-86). Conectado (fidelidad).** Migración 0102. Sin cambios de ruta ni errores: `GET /api/backups` devuelve `origen: "ACTUALIZACION"` (con `turno_id: null`, `cajero_nombre` = el Dueño) en la copia que hace la actualización; con Drive conectado queda en la cola y sube cuando el sistema vuelve a arrancar. Solo desde la segunda actualización: la primera la hace el programa viejo, que no la anota.

### Deshacer un ticket en espera descartado (C-En-espera, fidelidad)
**Backend hecho (T-NUE-87). Conectado (fidelidad).** - `POST /api/ventas/{id}/recuperar` (sin cuerpo; `{id}` es el ticket descartado) → 200 `{venta, en_espera}`, con `venta` = el ticket NUEVO en espera (otro `id` y número). Repetirlo devuelve el mismo mientras siga en espera.
- 404 `no_existe` (no es de esta caja); 409 `sin_turno`; 409 `transicion_invalida` «Ese ticket ya no se puede recuperar.» (no se descartó desde la espera, otro turno, más de 10 minutos o el nuevo ya salió de la espera). Cajero permitido, sin PIN.
- ADR 0106, propuesta 0110. La lámina no dibuja la pregunta del motivo; la pantalla la conserva porque RF-02 la exige.

### Cliente: desde cuándo está vencido (C-Cliente, fidelidad)
**Backend hecho (T-NUE-88). Conectado (fidelidad).** - `antiguedad.vencido_desde` (`AAAA-MM-DD`, Buenos Aires: primer día en que lo más viejo sin pagar pasó el plazo; ausente sin vencido) en todas las respuestas de clientes que ya traen `antiguedad` (`GET /api/clientes` y la ficha). RF-86.

### Texto de la venta cruzada (C-Venta, fidelidad)
**Backend hecho (T-NUE-89). Conectado (fidelidad).** - `aviso.texto` de `GET /api/caja/ofertas/aviso` (misma ruta y forma) ahora dice «Llevando 100 g de Queso cremoso: $300 menos.». El nombre va como está cargado el producto (no se pasa a minúsculas: rompería las marcas). RF-84.

# Fidelidad al lienzo: backend hecho

### Resumen del día: mensaje corto (Z-Resumen-del-dia, fidelidad)
**Backend hecho (T-NUE-90). Conectado (fidelidad).** - `GET /api/caja/cierres/{id}/resumen-diario` (misma ruta, campos y errores): solo cambian `texto` (y `url_whatsapp`) al formato de la lámina. La pantalla lo muestra y lo manda tal cual.
- El encabezado usa el nombre de fantasía del local (sin él, «Resumen del día»); «Tope anual» usa la razón social de cada CUIT (ya no muestra el CUIT); los medios sin ventas no se listan. Copia: «hecha», «hecha, falta subirla a Drive», «hecha, no se subió a Drive», «no se pudo hacer», «no se hizo, falta la frase del Dueño» o «sin datos». `backup.texto` no cambia. RF-58.

## Panel sin turno y «Más usados» que se pueden ocultar (T-NUE-14)
- **Conectado (fidelidad)** en la caja (C-Sin-turno) y en la llave de Configuración (H-Caja-y-teclas). RF-63, propuesta 0084. Solo lectura; lo ve el Cajero.
- **`GET /api/caja/panel` sin turno abierto** ahora responde 200 (antes 409 `sin_turno`), con `"turno_id": null`. `mas_usados` es la lista que tendría la apertura en ese momento y `categorias` las de siempre. La pantalla los muestra apagados: las rutas de venta siguen respondiendo 409 `sin_turno`.
- **Ocultar:** la llave es `mas_usados_activo` (bool, prendida por defecto; T-NUE-69) en `PUT /api/configuracion/flags`, con PIN del Dueño; se aplica al instante. Apagada, `mas_usados` llega vacío en el panel (con y sin turno) y en `GET /api/caja/turno/mas-usados`. Es la llave de la pantalla «Mostrar los más usados en la caja». No existe `mas_usados.ocultar`.
- La lámina de Configuración muestra 16 productos y 7 días: son los valores de fábrica actuales, no cambian.

## Tarjeta: cupón repetido y recargo por cuotas (T-NUE-15)

**Conectado (fidelidad)** en el cobro: cupón con número de venta y cuotas de la tabla, y la tabla se edita en Configuración › Cuentas de cobro › «Opciones y cuotas» (sin lámina).
- **Backend hecho. Conectado (fidelidad)** (K-Tarjeta-a-mano, K-Tarjeta-Point y Configuración; RF-53, propuesta 0085).
- **Cupón repetido** (`POST /api/caja/ticket/cobrar`): 409 `{"error":{"codigo":"cupon_repetido","mensaje":"Ese cupón ya se usó en la venta 1.271.","venta_numero_ticket":1271}}`. Si el cupón se usó en un cobro de cuenta (sin venta), sigue el mensaje anterior sin `venta_numero_ticket`.
- **Leer la tabla:** `GET /api/caja/recargos-cuotas` (Cajero) → `{"configurado":true,"cuotas":[{"cuotas":1,"recargo_pb":0},{"cuotas":3,"recargo_pb":1200}]}`, ordenada por cuotas. Sin cargar: `{"configurado":false,"cuotas":[]}`.
- **Guardar (Dueño):** `PUT /api/configuracion/recargos_cuotas` con `{"huella":…,"pin":…,"valores":{"cuotas":[…]}}`, como las otras secciones (la huella sale de `GET /api/configuracion`). Cuotas de 1 a 24 sin repetir, recargo de 0 a 30000 pb; una tabla con renglones exige el de 1 cuota; `{"cuotas":[]}` la borra. Rige al instante y queda auditada. Errores: 400 `pin_formato`/`datos_invalidos`, 403 `pin_incorrecto`, 409 huella vieja.
- **Al cobrar con la tabla cargada** (`cobrar`, medio `TARJETA`, y `cobro-point`): `recargo_pb` se omite (lo pone el servidor) o tiene que ser el de la tabla. 409 `recargo_distinto` («El recargo por cuotas cambió. Volvé a abrir el cobro.»); 400 «Esa cantidad de cuotas no está disponible.». Sin tabla, `recargo_pb` vale como hasta ahora.
- **Total con recargo** («Ticket $30.632,50 + recargo $3.675,90»): la pantalla lo calcula con el mismo redondeo que ya usa.

## Transferencias ya usadas en la espera (T-NUE-16)

**Conectado (fidelidad).** Espera de la transferencia.
- **Backend hecho. Conectado.** (K-Espera-transferencia; RF-08, CP-06, CP-21). Mismos permisos.
- El cobro (`GET /api/caja/ticket/cobro-qr` y lo que devuelven iniciar, verificar y confirmar) suma, solo en `TRANSFERENCIA` y con la espera abierta, `"usadas": [{"id": 98230011342, "monto_centavos": 3063250, "creado": "…Z", "e2e_fin": "…", "venta_numero_ticket": 1279}]` (se omite si no hay). `venta_numero_ticket` es `null` si la usó un cobro de cuenta.
- `candidatas` sigue trayendo solo las elegibles (con ellas se cuenta «Encontramos N»). La pantalla dibuja las dos listas juntas, por hora, y las de `usadas` sin botón. Confirmar una usada sigue dando el error de hoy.
- «Operación» de la lámina es el `id` de la transferencia (número de operación de Mercado Pago).
- Solo aparecen las de la ventana de búsqueda del cobro (`transferencia_ventana`, 3 minutos antes): una de una hora atrás, como la del dibujo, no se busca.

## Salir de un cobro mixto devolviendo lo cobrado (T-NUE-17)

**Conectado (fidelidad)** en la ventana de cobro, con lo que queda sin devolver a la vista. Fuera del cobro, la caja lo avisa arriba con «Falta devolver $X de un cobro.».
- **Backend hecho. Conectado.** (K-Mixto-falta; RF-06, RF-33, RN-21, ADR 0094, propuesta 0086).
- **`POST /api/caja/ticket/cobro-partes/devolver`** cuerpo `{"venta_id": 41, "pin": "1234"}` (PIN del Dueño; vacío solo con el Dueño verificado). Sirve para «Devolver los $10.000 y salir».
- **Respuesta 200:** `{"devoluciones":[{"id":1,"venta_id":41,"venta_numero_ticket":1284,"medio":"QR","cuenta_cobro_id":2,"cuenta_nombre":"MP Local","monto_centavos":1000000,"modo":"API","estado":"DEVUELTA","creada":"…Z"}]}`. `estado`: `DEVUELTA`, `PENDIENTE` (Mercado Pago no contestó: «No pudimos confirmar la devolución. Reintentá.»), `A_MANO` («Devolvele $X en mano o por transferencia.»). `modo`: `API` o `MANUAL`.
- Después del 200 el ticket vuelve a `EnCurso` (`GET /api/caja/ticket`), sin pagos parciales y sin el recargo por cuotas de lo devuelto. Repetir el pedido no devuelve dos veces: reintenta solo las `PENDIENTE`.
- **Errores:** 409 `sin_partes` («No hay nada cobrado para devolver.»), `cobro_en_curso` (hay una espera abierta: cancelarla antes), `sin_turno`, `pin_requerido`; 403 `pin_incorrecto`; 400 `datos_invalidos`.
- **`GET /api/caja/devoluciones-tramo`** (aviso de la caja): las `PENDIENTE` y `A_MANO`, misma forma.
- **`POST /api/caja/devoluciones-tramo/{id}/reintentar`** y **`…/{id}/hecha`** (sin cuerpo; devuelven la devolución). `hecha` pasa `A_MANO` a `HECHA_A_MANO`; sobre una `PENDIENTE` da 409 `devolucion_en_curso`, sobre una `DEVUELTA` 409 `devolucion_resuelta`; 404 `no_existe`.
- Efectivo, fiado y medios a mano no hay que devolverlos: hasta «Cobrar» no se registraron. Las partes «Cargadas» las descarta la pantalla.

## Cierres anteriores y «Último cierre» al abrir turno (T-NUE-18)
- **Conectado (fidelidad)** (Z-Cierres-anteriores, Z-Abrir-turno; RF-20).
- `GET /api/caja/cierres?limite=N` (misma ruta y permisos) suma en cada cierre `"abierto_por":"Ana"`, `"cerrado_por":"Ana"`, `"contado_efectivo_centavos":26550000`, `"vendido_centavos":73505000`, `"cantidad_ventas":75`.
- «Quién» = `cerrado_por`. «Vendido» = `vendido_centavos`. Columna «Efectivo» = `diferencia_centavos`.
- «Último cierre» al abrir turno: `?limite=1`; «Quedó en el cajón» = `contado_efectivo_centavos` (lo contado al cerrar; si se sacó plata después sin registrarla, el sistema no lo sabe).

## Cierre X y Z: ventas por medio y cuenta (T-NUE-19)
- **Conectado (fidelidad)** (Z-Cierre-X, Z-Cierre-Z; RF-20).
- El objeto `resumen` de `POST /api/caja/turno/cierre-x`, `…/cierre-z/previa` y `…/cierre-z` suma `"ventas_detalle":[{"medio":"TARJETA","cuenta_cobro_id":3,"cuenta_nombre":"Point del mostrador","cantidad_ventas":6,"monto_centavos":11875000,"lotes":["042"]}]`.
- Solo ventas (sin cobros de cuenta ni devoluciones), ordenado efectivo, transferencia, QR, tarjeta y fiado. `cuenta_cobro_id` y `cuenta_nombre` null sin cuenta; `lotes` solo con tarjeta a mano (si no, `[]`).
- «Total vendido · 75 ventas» = suma de `monto_centavos` y `cantidad_ventas` del resumen (una venta mixta cuenta en cada renglón, así que los renglones pueden sumar más ventas).

## Cierre Z: tickets en espera y nota del cierre (T-NUE-20)
- **Conectado (fidelidad)**: aviso, cancelación, nota y e2e adaptadas. (Z-Cierre-Z; RF-02, RF-20, propuesta 0087, migración 0080). El cambio de comportamiento ya rige: el Cierre Z cancela los tickets en espera.
- `POST /api/caja/turno/cierre-z/previa` suma `"tickets_en_espera": 2` (los que se van a cancelar): «Hay 2 tickets en espera. Al cerrar se cancelan.»
- `POST /api/caja/turno/cierre-z` admite `"nota":"…"` (opcional, hasta 200 caracteres; 400 `datos_invalidos` «La nota del cierre es muy larga.»). La respuesta suma `"tickets_cancelados"` y `"nota"`; `tickets_en_espera` pasa a ser los que quedaron (0, salvo uno con plata cobrada sin cerrar).
- `GET /api/caja/cierres` suma `"nota"` (`""` sin nota). El impreso del Z lleva la nota y «Se cancelaron N tickets en espera.».

## Retiro, ingreso y pago a proveedor: efectivo en el cajón (T-NUE-21)
- **Conectado (fidelidad)**. Solo con el Dueño verificado; si no, «—». (Z-Retiro, Z-Ingreso, Z-Pago-a-proveedor; RF-20, propuesta 0088).
- `POST /api/caja/turno/efectivo-en-cajon` cuerpo `{"pin":""}` (vacío solo con el Dueño verificado) → `{"turno_id":8,"esperado_efectivo_centavos":8425000}`. «Queda después» lo calcula la pantalla (resta o suma el importe escrito).
- Errores: 409 `pin_requerido`/`sin_turno`, 403 `pin_incorrecto`. Sin PIN la pantalla muestra «—» en los dos renglones. Cada consulta con éxito se audita (`EFECTIVO_ESPERADO_VISTO`): pedirla una vez al tocar «ver», no en cada tecla.
- `GET /api/caja/turno/efectivo-esperado` (ya existía) pasó a estar vedada al Cajero (403 `sin_permiso`). Ninguna pantalla la usaba.

## Avisos de salud: impresora, tope anual y facturas rechazadas (T-NUE-22)
- **Conectado (fidelidad)**. (Z-Salud; RF-75, RN-02). `GET /api/salud/avisos` (misma forma y permisos) suma tres códigos; también salen en la vista previa y el resultado del Z.
- `RELOJ_SIN_CONFIRMAR` (auditoría M122; `datos.hora` en UTC): la PC no confirmó la hora por red (`advertencia`) o dice una anterior a la última venta, turno o auditoría (`grave`). Con la hora confirmada no sale. No va en el Cierre Z ni con `POS_IMPRESORA=falso`.
- `IMPRESORA_SIN_RESPUESTA` (`grave`, `datos:{}`): la PC no puede usar el dispositivo (mismo chequeo que el diagnóstico; no manda nada). No detecta la falta de papel. Con `POS_IMPRESORA=falso` no sale.
- `TOPE_ANUAL_ALTO` (`advertencia` en semáforo amarillo o rojo, `grave` superado): `datos:{"cuit","porcentaje_pb","nivel"}`. «Conviene cobrar con otra cuenta.» lo agrega la pantalla.
- `FACTURA_RECHAZADA` (`grave`): `datos:{"cantidad":1,"facturas":[{"venta_id":41,"numero_ticket":1281,"monto_centavos":1530000}]}` (`venta_id` y `numero_ticket` 0 si no es de una venta).
- «Probar» de la impresora ya existe (`/api/diagnostico/imprimir`, solo Dueño). «Hace 3 días que no se sube la copia»: el aviso `BACKUP_NO_SUBIDO` no trae la antigüedad; sale de `GET /api/backups`.

## Resumen del día: solo el Dueño (T-NUE-23)
- **Conectado (fidelidad)**. (Z-Resumen-del-dia; RF-58, propuesta 0089). `GET /api/caja/cierres/{id}/resumen-diario` pasó a estar vedada al Cajero: 403 `sin_permiso`.
- La pantalla tiene que ocultar al Cajero «Mandar resumen» (Z-Cierres-anteriores) y «Mandar el resumen al Dueño por WhatsApp» (Z-Turno-cerrado, que lo dibuja en la pantalla de Ana: las dos láminas se contradicen y ganó «Solo el Dueño»).

## Contar el efectivo y cierre trabado (T-NUE-24)
- **Conectado (fidelidad)**. (Z-Contar, Z-Cierre-bloqueado; RF-20).
- «Declarar»: `POST /api/caja/turno/cierre-z/previa` admite `"anotar": true`: misma respuesta, el turno sigue abierto y queda auditado lo contado (con el `detalle` de billetes). El paso 1 del Z sigue sin mandarlo.
- `409 ticket_en_curso` del Z suma `error.tickets: [{"numero_ticket":1284,"productos":8}]`. «Hay un ticket abierto con 8 productos.»
- `409 esperado_cambio` suma `error.cambio_centavos` (con signo): positivo, entró plata («Entró $4.650»); negativo, salió.

## Nota de crédito de una venta sin devolución (T-NUE-40, F-Nota-de-credito y C-Deshacer)
- **Conectado (fidelidad)** en la caja (RF-38, ADR 0093). Dueño o Cajero, **siempre con el PIN del Dueño**. No devuelve plata y no necesita turno.
- **Contrato:** `POST /api/ventas/{id}/comprobantes/{cid}/nota-credito` `{"monto_centavos": 100000, "motivo": "…", "pin": "…", "clave_solicitud": "uuid"}`. `monto_centavos` ausente o 0 = todo lo que queda; `motivo` de 1 a 500; la clave es una por envío y se repite al reintentar. 200 `{"id","comprobante_id","monto_centavos","estado","repetida"}`.
- **Errores:** 400 `datos_invalidos` (motivo, monto negativo, «Falta la clave de la solicitud.»), 403 `pin_incorrecto`, 404 `no_existe` (la venta no tiene esa factura), 409 `nc_supera_saldo` («No puede superar lo que queda de la factura: $X.» / «Esa factura ya está anulada entera.»), `clave_repetida` y los mismos bloqueos de la NC por devolución (`comprobante_pendiente`, `nc_pendiente`, rechazadas).
- **Datos de la pantalla:** `GET /api/fiscal/comprobantes?venta_id=` ya trae `medio`, `monto_centavos`, `saldo_centavos` y `nc_con_cae_centavos` («ya devuelto con nota de crédito»).
- **Auditoría nueva:** `NOTA_CREDITO_VENTA` (falta el rótulo en `auditoriaVista.ts`).


## Cobro de cuenta: «Qué se paga» (T-NUE-41, L-Cobrar)
- **Backend hecho. Conectado (fidelidad)** (RF-21, RN-01). Solo lectura, Dueño o Cajero.
- **Contrato:** `GET /api/clientes/{id}/cobro-previa?monto=<centavos>&medio=<vacío|EFECTIVO|TRANSFERENCIA|QR|TARJETA>` 200 `{"debe_centavos","paga_centavos","va_a_deber_centavos","a_favor_centavos","filas":[{"movimiento_id","fecha_hora","tipo":"CARGO|SALDO_INICIAL|AJUSTE","venta_numero_ticket":1031|null,"debia_centavos","paga_centavos","queda_centavos"}],"facturable_centavos","exige_receptor","tope_centavos"}`.
- `filas` son las deudas abiertas, de la más vieja a la más nueva, incluidas las que este cobro no toca (`paga_centavos` 0). Errores: 400 `datos_invalidos`, 404 `no_existe`.

## Factura de un cobro de cuenta en efectivo (T-NUE-42, L-Cobrar-efectivo)
- **Backend hecho. Conectado (fidelidad)** (RF-21, ADR 0096). Dueño o Cajero, sin PIN.
- **Contrato:** `POST /api/clientes/{id}/pagos` suma `"facturar": true` y `"cuit_factura": "…"` (solo en efectivo; en otro medio se ignoran porque ya se factura solo). El `receptor` sigue las reglas del cobro digital. Para saber si pide datos: `aptitud-cobro-cc` y `cobro-previa` aceptan `facturar=true`.
- **Errores nuevos (409, no se cobra nada):** `sin_cuit_facturable`, `cuit_factura_requerido` (hay varios: mandar `cuit_factura`), `cuit_factura_invalido`, `nada_para_facturar`. 400 `falta_receptor` como hoy.
- Repetir la clave cambiando `facturar` o el CUIT da 409 `clave_repetida`.

## Comprobante del cobro de cuenta y su factura (T-NUE-43, L-Cobrar-efectivo y L-Cobro-registrado)
- **Backend hecho. Conectado (fidelidad)** (RF-21, RF-47). Dueño o Cajero, sin PIN.
- **Cobrar:** `POST /api/clientes/{id}/pagos` suma `"imprimir": true` (comprobante interno por la impresora, con la factura detrás si el CAE llega en 10 s; si no, dice «Comprobante en trámite»). Repetir la clave no vuelve a imprimir.
- **Respuesta (201 y 200):** suma `"factura": null | {"estado": "en_tramite"|"emitida"|"rechazada", "comprobante_id": int|null, "punto_venta": int|null, "numero": int|null, "cae": "…"|null, "monto_centavos": int}`.
- **Seguir la factura:** `GET /api/clientes/{id}/pagos/{pago_id}` devuelve lo mismo que el cobro (404 `no_existe` si el pago no es de ese cliente). Los saldos son los del momento del cobro.
- **Reimprimir:** `POST /api/clientes/{id}/pagos/{pago_id}/imprimir` (cuerpo `{}`) 202 `{"enviado": true}`. Si la impresora falla llega el aviso `impresora` por WebSocket, como los demás impresos de caja.

## Pagar de más: saldo a favor (T-NUE-44, L-Cobrar-efectivo y L-Clientes)
- **Backend hecho. Conectado (fidelidad)** (RF-21, ADR 0097).
- **Contrato:** `POST /api/clientes/{id}/pagos` suma `"a_favor": true`, que la pantalla manda cuando el importe supera la deuda y el cajero vio «lo que sobra queda a favor». Sin él, 409 `abono_supera_deuda` como hoy. Sin deuda, 409 `sin_deuda`.
- Después, `saldo_centavos` del cliente es **negativo** («A favor $2.000»). El próximo fiado lo usa solo.
- `cobro-previa` ya devuelve `a_favor_centavos`; si el cobro se factura, `facturable_centavos` incluye el sobrante.

## Fiado apagado (T-NUE-46, L-Vacio-y-fiado-apagado)
- **Backend hecho. Conectado (fidelidad)** (RF-21). Sin rutas nuevas.
- Con `fiado_enabled: false` ya responden bien `POST /api/clientes`, `PUT /api/clientes/{id}`, baja, reactivar, `POST /api/clientes/{id}/pagos` (deudas que ya existen) y `POST /api/caja/ticket/cliente`. Siguen dando 409 `no_disponible`: el tramo Fiado del cobro y `saldo_inicial_centavos` mayor que 0. La pantalla tiene que dejar de esconder esas acciones.

## «Imprimir la lista» de deudores (T-NUE-47, L-Deudores)
- **Backend hecho. Conectado (fidelidad)** (RF-71, RF-86). Dueño o Cajero.
- **Contrato:** `POST /api/clientes/deudores/imprimir` `{"filtro": "todos"|"vencidos"|"limite"}` (vacío = todos) 200 `{"impreso": true}`. Sale por la impresora de tickets en el momento, de la deuda más vieja a la más nueva, con lo de cada tramo, lo vencido, «Pasó su límite» y los totales.
- **Errores:** 400 `datos_invalidos` (filtro), 409 `no_disponible` («No se pudo imprimir la lista. Revisá la impresora y probá de nuevo.»).

## Medio en los movimientos de la cuenta (T-NUE-48, L-Clientes)
- **Backend hecho. Conectado (fidelidad)** (RF-21).
- **Contrato:** `GET /api/clientes/{id}/movimientos` suma en cada movimiento `"pago_id"` y `"medio"` (`EFECTIVO`, `TRANSFERENCIA`, `QR`, `TARJETA`; `null` si no es un cobro) y `"factura"` (igual que en el cobro, o `null`; «facturado» = `estado: "emitida"`). La respuesta suma `"ultimo_pago": {"monto_centavos","fecha_hora"} | null`. Con `pago_id` se reimprime el comprobante.

## Conciliación: «Qué es» y la hora (T-NUE-49, I-Conciliacion)
- **Backend hecho. Conectado.** (RF-89).
- **Contrato:** cada inconsistencia de `GET /api/fiscal/conciliacion` suma `"fecha_hora"` (RFC 3339 UTC del pago, cobro, devolución o Nota de Crédito) y, cuando hay pago o cobro, `"cuenta_nombre"` y `"medio"` (se omiten si no aplican; en una devolución, solo `medio`).
- **`nombre_pagador` (T-NUE-92):** en `cobro_sin_factura`, el nombre corto («Juan P.», ADR 0100) cuando el cobro lo tiene guardado; si no, se omite. Solo el Dueño.
- **«Monto distinto»** ya estaba (`tipo: "monto_distinto"` con `monto_comprobante_centavos`) y la **«Última consulta a Mercado Pago»** ya sale en `ultima_consulta_cuentas`.

## Esperar transferencia en el cobro de cuenta (T-NUE-45, L-Cobrar-transferencia)
- **Backend hecho. Conectado (fidelidad)** (RF-08, RF-21, ADR 0102). Cualquier usuario con sesión; sin PIN.
- `POST /api/clientes/{id}/transferencia` `{monto_centavos, cuenta_cobro_id, clave_solicitud, nota?, receptor?, a_favor?, imprimir?}` → 201 `{espera}` (200 si se repite la clave). Errores: 400 `datos_invalidos`; 409 `no_disponible` (integración apagada), `espera_abierta`, `clave_repetida`, `sin_turno`, `sin_deuda`, `abono_supera_deuda`, los de receptor y los de la cuenta de Mercado Pago (como en la caja).
- `GET /api/clientes/{id}/transferencia` → `{espera|null}` (la última del cliente). Consultarla cada 2 s mientras `buscando`.
- `espera`: `{id, estado: "EsperandoPago"|"Aprobado"|"Cancelado", cuenta_cobro_id, monto_centavos, desde, vence_en, buscando, aviso?: "sin_conexion"|"limite", pago_id?, candidatas: [{id, monto_centavos, creado, e2e_fin}]}`. Más de una candidata = «elegir cuál».
- `POST .../transferencia/{eid}/confirmar` `{pago_mp_id}` → 201 con la misma respuesta que `POST .../pagos` (200 si se repite). Errores: 404 `no_existe`; 409 `transferencia_no_ofrecida`, `transferencia_usada`, `espera_cerrada`, `sin_turno`.
- `POST .../transferencia/{eid}/cancelar` → `{espera}`. `POST .../{eid}/revisar` («Buscar de nuevo», aunque haya vencido) → `{espera}`; 409 `espera_cerrada`.
- Anotar el cobro a mano (`POST .../pagos`) cancela la espera abierta.
- «Se factura sola a nombre de…»: usar `GET /api/clientes/{id}/cobro-previa?medio=TRANSFERENCIA&monto=…`.
- Auditoría: la acción `COBRO_CC_TRANSFERENCIA` necesita su etiqueta en la pantalla.

## Devoluciones de partes y cobros abiertos (T-NUE-96, RF-38, RF-80)
- **Backend hecho. Conectado.**
- `POST /api/caja/devoluciones-tramo/{id}/no-salio` `{pin}` (Dueño, con PIN): para una devolución `PENDIENTE` que no salió por Mercado Pago. Consulta primero; si ya está devuelta queda `DEVUELTA`, si no `A_MANO` y auditada (`PARTE_COBRO_DEVOLUCION_NO_SALIO`, necesita etiqueta).
- Devolver una parte que ya tiene factura: 409 `parte_facturada` «Esa transferencia ya tiene factura. Hacé la nota de crédito antes de devolverla.».
- Cobros recibidos: motivo nuevo `cobro_abierto` en «A revisar» (hay un cobro de la caja o de la cuenta corriente esperando ese monto). Necesita su texto en la pantalla.

## Notas de crédito de cobros de cuenta y «factura de nuevo» (T-NUE-97, RF-38, ADR 0109)
- **Backend hecho. Conectado.** Las dos piden el PIN del Dueño.
- `POST /api/fiscal/comprobantes/{id}/nota-credito` `{monto_centavos?, motivo, pin, clave_solicitud}` → `{id, comprobante_id, monto_centavos, estado, repetida}`. Solo facturas de un cobro de cuenta. Sin monto = todo lo que queda. Errores: 404 `no_existe`; 400 `datos_invalidos`; 409 `clave_repetida`, `falta_punto_venta`.
- `POST /api/ventas/{id}/factura-de-nuevo` `{pin, receptor?: {doc_tipo, doc_nro, condicion_iva}, cuit?, rubro_confirmado?}` → `{comprobante_id, monto_centavos, repetida}`. Después de anular la factura de un fiado. Errores: 409 `nada_para_facturar`, `venta_con_devolucion`, `falta_punto_venta`, `cuit_factura_invalido`, `rubro_no_habilitado_c`, `receptor_requerido`; 400 `datos_invalidos`. `GET` en la misma ruta → `{monto_centavos, cuit, receptor: {doc_tipo, doc_nro_enmascarado, condicion_iva}, cuits: [{cuit, razon_social, rubros_faltan}]}` (I31).
- `GET /api/fiscal/comprobantes?venta_id=N` incluye los comprobantes de los cobros recibidos unidos a los pagos de la venta (I30); sus facturas llevan `"del_cobro_recibido": true` (I28). La marca la usa «Después de cobrar».
- `GET /api/fiscal/pendientes`: `omitidos` incluye cobros de cuenta y suma `pago_id` (`venta_id` es `null` en esos).
- El cobro de cuenta devuelve `factura: null` (no «en trámite») si falta el receptor obligatorio.
- Acciones de auditoría nuevas con etiqueta pendiente: `NOTA_CREDITO_COBRO_CUENTA`, `FACTURA_C_DE_NUEVO`.

## Permisos (T-NUE-98, RF-20, RF-32, RF-62)
- **Conectado.** «Hoy» pide el efectivo en el cajón recién al tocar «Ver».
- `POST /api/ia/categorizacion/sugerir` y `/sugerir-filas`: solo el Dueño verificado (403 `dueno_sin_verificar`; al Cajero, 403 `sin_permiso`).
- `GET /api/caja/turno/efectivo-esperado` no existe más: borrar la declaración en `frontend/src/lib/clientesApi.ts` (línea 555). El esperado se ve con la vista previa del cierre.
- `POST /api/caja/turno/cierre-z/previa` queda auditada siempre (`EFECTIVO_ESPERADO_VISTO`, o `ARQUEO_DECLARADO` con `anotar`).
- `GET /api/usuarios`: al Cajero se le ignora `incluir_bajas` y `ultimo_ingreso` va `null`.

## Compra con bonificación (T-NUE-99, RF-41)
- **Conectado.** Antes de guardar, el IVA se rotula «antes del descuento»; la compra guardada muestra lo que devuelve el backend.
- `POST /api/compras` y `POST /api/compras/boleta/confirmar`: `iva_centavos` y `percepciones_centavos` se mandan **sobre la suma de las líneas** (como hoy); con `descuento_centavos`, el backend los guarda en proporción a lo que se paga. La pantalla que muestre el desglose antes de guardar tiene que aplicar la misma proporción (o mostrar el de la respuesta).

## Facturar un cobro recibido: PIN y aviso con candidatos (T-NUE-101, RF-81, RN-21, RN-23)
- **Conectado.** (propuesta 0116, ADR 0111). Solo el Dueño: el Cajero recibe 403 `sin_permiso` (la pantalla no le muestra «Facturar»).
- `POST /api/cobros-recibidos/{id}/facturar` `{pin?, confirmar?}` → 200 `{ok:true}`. Sin `pin` vale solo con el Dueño verificado.
- Errores: 409 `pin_requerido`; 403 `pin_incorrecto`; 400 `pin_formato`; 429/bloqueo como en el resto de las acciones con PIN; 404 `no_existe`; 400 `datos_invalidos`; 409 `pago_anotado` y los de antes (rubro, tope).
- 409 `pago_anotado`: `{error: {codigo, mensaje, candidatos: [{pago_id, fecha_hora (RFC 3339 UTC), medio: "TRANSFERENCIA"|"QR"|"TARJETA", monto_centavos, cuenta_cobro_id|null, cuenta, venta_numero_ticket|null, cobro_de_cuenta, cliente, factura: {estado, numero|null, punto_venta}|null}]}}`. Mostrar la lista y repetir con `confirmar: true` y el PIN.
- La pantalla manda `{pin}` (`""` con el Dueño verificado) y, tras los candidatos, `{pin, confirmar: true}`; el PIN no se guarda entre las dos ventanas.

## Facturado fuera del sistema para el tope (T-NUE-102, RF-11, RN-02, RN-21)
- **Conectado** (Configuración › Facturación y tope; propuesta 0117, ADR 0112, migración `facturado_externo`).
- `GET /api/fiscal/cuits/{cuit}/facturado-externo` → `{cuit, ventana: {desde_mes, hasta_mes}, meses: [{mes: "AAAA-MM", monto_centavos, cuenta}], total_en_ventana_centavos}` (del mes más nuevo al más viejo; `cuenta: false` = ya salió de los 12 meses). Solo el Dueño.
- `PUT /api/fiscal/cuits/{cuit}/facturado-externo/{mes}` `{monto_centavos, pin?}` → 200 `{mes, monto_centavos, cuenta}`. Alta o cambio (el total del mes, no se suma al anterior); repetirlo no hace nada. Solo el Dueño.
- `POST /api/fiscal/cuits/{cuit}/facturado-externo/{mes}/borrar` `{pin?}` → 200 `{ok: true}`. Solo el Dueño.
- Errores: 400 `datos_invalidos` (mes mal escrito o futuro, monto <= 0 o mayor a 100000000000); 404 `no_existe` (CUIT, o mes sin carga al borrar); 409 `pin_requerido`; 403 `pin_incorrecto` o `sin_permiso` (Cajero); bloqueo como en el resto.
- `GET /api/fiscal/tope`: cada CUIT suma `facturado_sistema_centavos` y `facturado_afuera_centavos`; `facturado_centavos` es ahora el total. Cambió el texto de `aclaracion`.

## Transferencia con el ticket en espera (T-NUE-103, RF-08, RF-80, RN-23, ADR 0113)
**Conectado.** Sin rutas nuevas, sin PIN, permisos y errores como estaban.

1. **Aviso en la caja.** En `/ws` `cobros_recibidos_nuevos`, el cobro que coincide con un ticket sin cobrar trae `estado: "ARevisar"`, `motivo_a_revisar: "ticket_en_espera"` y `tickets: [{venta_id, numero_ticket, hora, total_centavos, en_espera}]` (hora = creación del ticket, UTC; `en_espera: false` = es el abierto en la caja). Sin nombre. Texto: «Llegaron $ 8.500: coincide con el ticket en espera de las 11:20» (con dos tickets, los dos); retomar con el `venta_id`.
2. **Cobros recibidos.** `GET /api/cobros-recibidos`: motivo nuevo `ticket_en_espera` (necesita su texto) y `tickets` como arriba más `estado` de la venta hoy (`Pausada`, `EnCurso`, `EsperandoPago`, `Cancelada`, `Confirmada`…). «Facturar» y «No es venta» funcionan como siempre.
3. **Cobro por transferencia.** Cada elemento de `candidatas` (respuestas de `.../cobro-transferencia`, `GET .../cobro-qr`, `.../verificar`) suma `nombre_pagador` (puede faltar) y `facturada` (bool: ese cobro ya tiene factura; al confirmarlo no sale otra). Pueden venir desde que se creó el ticket: mostrar día/hora. **El aviso `cobro_qr` de `/ws` no trae `nombre_pagador`:** pedir `GET /api/caja/ticket/cobro-qr` al recibirlo para mostrar los nombres.
4. **«Elegí cuál es»** (`/api/transferencias-a-elegir`) ahora aparece también en ventas cuyo ticket estuvo en espera.
5. **Contador «A revisar».** Un cobro unido a una venta sigue en `ARevisar` con `pago_id` y `venta_numero_ticket` (no hay estado nuevo): `contarARevisar` no tiene que contar los que traen `pago_id`.
## Baja de cliente solo del Dueño (decisión del Dueño, 2026-12-24, L-Sin-turno)
- **Hecho y conectado.** `POST /api/clientes/{id}/baja` pasó a las rutas vedadas al Cajero: 403 `sin_permiso`. La pantalla no le muestra el botón.

## Productos, importador, ofertas, etiquetas y WhatsApp (T-CERO-10, grupo B)
- **Hecho y conectado.**
- `POST /api/ia/categorizacion/sugerir`: cada `sin_sugerencia` suma `nombre`.
- `GET /api/ofertas/{id}/publicacion` (`texto_propuesto`) y la pieza de varias ofertas (`texto`): mensaje nuevo, un renglón por oferta, «Hasta el dd/mm o hasta agotar stock.» y la dirección de `comercio.json`.
- Importador de StarPOS: mensajes cortos («Código nuevo: …», «No se trae: lo cubre el genérico Verdulería (04)»).
- Etiquetas: `textos.por_medida` («$1.755,56 por litro») en los datos de la etiqueta de un producto con contenido neto; también sale impreso en la clásica.

## Compras, configuración y asistente (T-CERO-10, grupo C). Backend hecho y conectado

- `POST /api/compras` y `POST /api/compras/boleta/confirmar`: cada línea admite `neto_centavos` opcional (precio sin impuestos, por unidad o del pack; de 0 al costo final, si no 400 `datos_invalidos`). Solo para mostrar: el costo del producto sigue siendo el final (RN-17). Migración 0105 (`compra_item.costo_neto_unitario_centavos`).
- `GET /api/compras/{id}`: cada ítem suma `costo_neto_unitario_centavos` e `importe_neto_centavos` (`null` si la compra no sumó impuestos aparte o es anterior).
- 409 `pago_repetido`: «Ya hay un pago igual anotado para el dd/mm. ¿Anotarlo de nuevo?».
- `POST …/restaurar/preparar`: `avisos` ya no repite lo que dice la pantalla; solo trae el de las facturas de ARCA.
- `GET /api/diagnostico` y el diagnóstico impreso: `detalle` es una respuesta corta; el detalle técnico queda en `pos-server diagnostico`.
- Asistente: la instrucción pide negritas (`**…**`) para números y productos, y nada más de Markdown.


## Facturas de cobros recibidos al Cierre Z (T-NUE-104, RF-81, RF-20, RN-23, ADR 0114)

**Conectado (2026-12-24).** Pantalla del Cierre Z (con `cobros_vistos`), «Cobros recibidos», columna de cobros de la caja, ficha de la cuenta, «Facturar» (motivos, `cobro_devuelto`) y «Elegí cuál es» en Facturas. `ya_pedidas` no se muestra.

### `GET /api/cobros-recibidos/cierre-z`
Qué pasaría si se cerrara ahora. Solo lee. Permisos: los del Cierre Z (Dueño y Cajero). Sin cuerpo ni parámetros. No pide turno abierto ni internet.

Respuesta 200:
```json
{
  "se_facturan":  {"cantidad": 2, "monto_centavos": 470000, "cuentas": [ {"cuenta_cobro_id": 1, "cuenta_nombre": "MP",
                   "cantidad": 2, "monto_centavos": 470000, "cobros": [ {"...": "mismos campos que GET /api/cobros-recibidos"} ]} ]},
  "a_revisar":    {"cantidad": 1, "monto_centavos": 80000, "cuentas": [ {"...": "", "cobros": [ {"motivo_a_revisar": "pago_anotado",
                   "pago_anotado": {}, "venta_sugerida": null, "tickets": [], "candidatos": [ {"...": "igual que el 409 pago_anotado"} ]} ]} ]},
  "sin_facturar": {"cantidad": 0, "monto_centavos": 0, "cuentas": [ {"motivo": "cuenta_apagada | antes_de_activar"} ]},
  "ya_pedidas":   {"cantidad": 0, "monto_centavos": 0, "cuentas": []},
  "tope": [ {"cuit": "20123456786", "razon_social": "Almacén", "nivel_ahora": "amarilla", "nivel_despues": "superado"} ]
}
```
- `cantidad`, `monto_centavos` e `ids` cuentan todo; `cobros` lista como mucho 200 por grupo.
- Cada grupo trae `ids`: la pantalla guarda `se_facturan.ids` y los manda al cerrar en `cobros_vistos`.
- `a_revisar`: los que el cierre va a apartar y los que ya estaban, de cualquier día.
- `candidatos` solo con `pago_anotado`. `nombre_pagador` es el corto (ADR 0100).
- `tope`: un renglón por CUIT con algo en `se_facturan` o `ya_pedidas`. Niveles: `sin_tope`, `normal`, `amarilla`, `roja`, `superado`. No frena nada.
- Errores: solo los generales (401, 403, 500).

### `POST /api/caja/turno/cierre-z`
Campo nuevo opcional `cobros_vistos: [ids]`: con él se piden solo las facturas de esos cobros (si siguen limpios); `[]` no pide ninguna; sin el campo, todos los limpios. Errores de antes. La respuesta suma `"facturas_de_cobros": {"pedidas": 2, "monto_centavos": 470000, "a_revisar": 1}` (`a_revisar`: los que apartó este cierre). Las facturas salen después, por su cola.

### `GET /api/cobros-recibidos`
- Motivos nuevos en `motivo_a_revisar` (hoy la pantalla los ignora; agregar texto): `devuelto` («Mercado Pago devolvió plata de este cobro»), `no_figura` («Mercado Pago no muestra este cobro») y `restaurado` («Puede haberse facturado antes de recuperar la copia»).
- Campo nuevo `monto_devuelto_centavos` (se omite en 0).
- `pago_anotado` ahora usa el mismo criterio que «Facturar» (cualquier cuenta y medio digital).
- Con la llave prendida un cobro `Recibido` ya no está «por facturarse»: se factura al cerrar la caja. Cambiar los textos que digan «se factura solo».

Sin avisos nuevos por `/ws`: la pantalla vuelve a pedir la lista después del cierre.

### `POST /api/cobros-recibidos/{id}/facturar`
Cuerpo igual: `{"pin": "...", "confirmar": false}`.
- 409 `pago_anotado` (mismo código y `candidatos` de antes) ahora también por otras dudas, y con `candidatos: []` si no hay pagos anotados:
```json
{"error": {"codigo": "pago_anotado", "mensaje": "<el del primer motivo>", "candidatos": [],
  "motivos": [ {"motivo": "devuelto | no_figura | pago_anotado | ticket_en_espera | cobro_abierto | monto_distinto_venta | restaurado",
                "mensaje": "...", "monto_devuelto_centavos": 100, "venta_numero_ticket": 12,
                "tickets": [ {"venta_id": 1, "numero_ticket": 12, "hora": "...", "total_centavos": 850000, "en_espera": true, "estado": "Pausada"} ]} ]}}
```
  Los tres campos de datos van solo en su motivo. La pantalla tiene que mostrar `motivos` (hoy su ventana dice «plata anotada a mano» aunque el motivo sea otro) y repetir con `confirmar: true` y el PIN.
- 409 `cobro_devuelto`: toda la plata devuelta; no se confirma.
- 400 `datos_invalidos` «Ese cobro ya está ligado a una venta o a un cobro de deuda.»: no se confirma.

### Transferencias a elegir
`GET /api/transferencias-a-elegir`, mismo formato. Ahora un pago puede ser QR o tarjeta a mano, y un candidato puede ser de otra cuenta (mostrar `cuenta_nombre` del candidato y revisar los textos que digan «transferencia»).

### `GET /api/fiscal/tope`
`aclaracion` suma «Cargá solo lo que facturaste fuera del sistema.»

## Elegir el cobro: «Factura pedida» en los candidatos (T-NUE-104)
- **Falta el backend.** `GET /api/transferencias-a-elegir`: cada candidato suma `"factura_pedida": true` cuando tiene un pedido de factura sin procesar (se omite si no). Sin rutas ni errores nuevos.
- Hoy un candidato pedido y todavía sin comprobante llega como `Recibido` y la pantalla dice «Todavía sin factura»; «Factura pedida» sale solo con `estado: "AFacturar"`. El frontend ya lee el campo.
- El 409 `elegir_transferencia` (nota de crédito) dice «a qué transferencia corresponde» y «Facturas pendientes»: ahora puede ser QR o tarjeta; texto sugerido «Primero elegí qué cobro es, en Facturas.»


## Lista de productos: «Cambió hoy» después de importar (auditoría 2026-12-26, U-014)
- **Falta el backend.** Después de importar el catálogo, todos los productos dicen «Cambió hoy». La pantalla no puede distinguirlo: el producto no trae de dónde vino su último cambio de precio (`precio_actualizado_en` es igual a `created_at` también en un alta a mano).
- Lo que haría falta: en `GET /api/productos`, un dato del origen del último cambio de precio (por ejemplo `precio_origen: "importacion"`), que ya está en el historial de precios. Con eso la lista no marca lo que cambió por la importación.

## Cobro: sacar el documento del cliente bajo el tope (propuesta 0157, opción A)
- **Falta el backend.** La pantalla ya deja corregir el documento con «Cambiar» mientras no se cobró ninguna parte. No puede **sacarlo** (que la factura salga a Consumidor Final): al abrir el cobro, «no mandar documento» significa «dejar el guardado» (ADR 0137, punto 4).
- Lo que haría falta: que la apertura del cobro acepte «sin documento» de forma explícita (por ejemplo `"receptor": null` distinto de no mandar el campo), solo bajo el tope de RN-09 y solo sin partes cobradas; sobre el tope sigue siendo obligatorio. Con prueba en `pos/servicio` y enmienda del ADR 0137.

## Facturar un cobro recibido «A revisar»: la duda antes de confirmar (propuesta 0161, punto 12; U-141)
- **Falta el backend.** Hoy la duda llega recién con el rechazo: `POST /api/cobros-recibidos/{id}/facturar` responde 409 `pago_anotado` con `motivos` y `candidatos`, y la pantalla abre una segunda ventana. La lámina I-Facturar-o-no-es-venta dibuja una sola.
- Lo que haría falta: que la lista (`GET /api/cobros-recibidos`) o una lectura por cobro entregue los `motivos` y `candidatos` de un cobro «A revisar» sin pedir el PIN ni facturar nada (solo lectura, sin salida nueva a Mercado Pago: la consulta de devolución sigue yendo después del PIN, ADR 0114). Con eso la pantalla abre directo «Puede ser un pago que ya anotaste».

## Alta de producto y baja de merma: clave de solicitud (auditoría 2026-12-26, F-043 y F-044)
- **Falta el backend.** `POST /api/productos` y `POST /api/mermas` no aceptan `clave_solicitud`. Con la respuesta perdida, la pantalla evita repetir mirando si ya quedó (mismo nombre, tipo y precio y sin códigos; misma merma), solo mientras no se salga del formulario.
- Lo que haría falta: `clave_solicitud` única en las dos rutas, como el ajuste de stock (repetirla devuelve lo primero; con otros datos, 409). El alta de oferta (F-045) tiene el mismo hueco y hoy compara título, tipo, productos y fechas.

## Copias de seguridad: marcar las que ya se borraron (auditoría 2026-12-27, D13)
- **Falta el backend.** `GET /api/backups` (`backups/adaptadores/http/rutas.go`, `backupJSON`) trae `archivo` aunque el recorte de D13 ya haya borrado el archivo: la fila queda y la lista la muestra como una copia normal. La pantalla no puede distinguirla.
- Lo que haría falta: un campo que diga si el archivo sigue en la PC (por ejemplo `en_disco: bool`, con `os.Lstat` sobre `DirBackups`). Con eso la pantalla marca «Ya no está en la PC» y no ofrece restaurarla desde ahí (sigue disponible si subió a Drive).

## Copias de seguridad: `pos-server crear-backup` no recorta (auditoría 2026-12-27, D13)
- **Falta el backend.** La copia por terminal (`cmd/server/crearbackup.go`, `backups.CrearConClave`) no llama a `recortarCopias`: no borra las viejas, y la de la pantalla o la del turno las cuenta en el próximo recorte. Con las últimas 30 de D13, una copia por terminal puede dejar una más de la cuenta hasta la siguiente copia desde la app.
- Lo que haría falta: decidir si la copia por terminal también aplica el tope de 30 (`CopiasLocalesAConservar`), con la misma regla de `SePuedeBorrarLocal`. Si no, dejarlo escrito en el ADR de copias.

## Facturar un cobro recibido: el importe que sale en la lista (auditoría 2026-12-27, D20)
- **Falta el backend.** La primera ventana «¿Facturar este cobro?» muestra el total que entró aunque haya devolución parcial. `GET /api/cobros-recibidos` trae `monto_devuelto_centavos` pero no `monto_a_facturar_centavos` (que solo sale en los `motivos` del 409 `pago_anotado`).
- Lo que haría falta: sumar `monto_a_facturar_centavos` (monto menos devuelto, `MontoAFacturar` de `pagos/dominio`) a cada cobro de la lista, cuando hay devolución. Así la ventana dice lo que va a salir, antes de confirmar. Sin cambio de rutas ni de errores.

## Cierre Z: la vista previa del tope suma el monto entero de un cobro devuelto en parte (auditoría 2026-12-27, D20)
- **Falta el backend.** `VistaPreviaCierre` (`pagos/servicio/facturas_cierre.go`) suma `e.cobro.Monto` al tope de cada CUIT. Con un cobro devuelto en parte, la proyección cuenta lo que ya se devolvió y se muestra más de lo que va a salir.
- Lo que haría falta: sumar `MontoAFacturar()` en esa proyección (y en el monto de las facturas pedidas), igual que el worker. Con prueba que compare la vista previa con lo que el cierre pide.
