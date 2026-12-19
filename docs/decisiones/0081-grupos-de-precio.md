# 0081 — Grupos de precio: copia del precio en el producto, propagación en `cambiarPreciosTx` y pertenencia con respaldo en el servidor

- Estado: aceptada (Dueño, 2026-12-19, con el plan de T-DIS-23).
- Tarea: T-DIS-23
- Requisitos: RF-93, RF-13 (aumento masivo y etiqueta), RF-40 (redondeo de precios calculados), RF-92 y RN-17 (`costo_real`), RF-37 (historial), RN-21 (auditoría y permisos del Cajero), maestro 7.2 (`GRUPO_PRECIO`, `PRODUCTO.grupo_precio_id`).

## Contexto
RF-93 pide que varios productos compartan costo, margen y precio: cambiar uno cambia todos, con una fila de historial y una etiqueta por producto. Las lecturas de caja, búsqueda, ofertas, etiquetas, balanza (PLU) e informes leen el precio del producto, y eso no debe cambiar. Hoy todo cambio de precio o costo pasa por `cambiarPreciosTx` (`catalogo/servicio/productos.go`), que es el único camino que escribe historial, auditoría, etiquetas y PLU. El maestro (7.2) fija los nombres de tabla y columna; el contrato de la API lo fija esta decisión.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Copia del precio, costo y `costo_real` en cada producto del grupo; la propagación pasa por `cambiarPreciosTx` en la misma transacción | Caja, búsqueda, ofertas, etiquetas, PLU e informes siguen igual; un solo camino de escritura | Hay que mantener la copia en sincronía; la propagación escribe N filas |
| B. El precio vive solo en el grupo y el producto lo lee con JOIN | Una sola fuente de verdad | Tocaba caja, búsqueda, ofertas, informes y balanza: toda la lectura de precios del sistema |
| C. Baja que deja el producto dentro del grupo (inactivo) | No cambia la pertenencia al dar de baja | Quedan miembros inactivos con precio viejo; el grupo no se puede borrar «vacío»; al reactivar hay que resincronizar con un aviso que no está diseñado |

## Decisión
Opción A, con las reglas siguientes.

1. **Copia.** Con grupo, el `precio_venta_centavos`, el `costo_centavos` y el `costo_real` del producto son una copia de los del grupo (`GRUPO_PRECIO`). Nada más lee el grupo para precios. El nombre de campo es el del maestro 7.2 (`precio_venta_centavos`); el plan y la propuesta decían `precio_centavos`, y se usa el del maestro.

2. **Propagación en `cambiarPreciosTx`.** Si el producto tiene grupo, `cambiarPreciosTx` llama a `cambiarPreciosGrupoTx(ctx, tx, grupoID, pedido, origen, lote)`, que aplica el cambio a todos los productos **activos** del grupo (en orden de id) con `guardar` (historial, auditoría `PRECIO_CAMBIADO`/`COSTO_CAMBIADO` con `grupo_precio_id`, etiqueta según el origen), y después escribe el grupo. Todo va en la misma transacción que el llamador: cualquier error deshace todo. Ningún otro camino escribe precios de productos agrupados. Regla para el resto del código: todo cambio de precio o costo pasa por `cambiarPreciosTx`.

3. **Etiquetas por origen.** Encolan `MANUAL` (`PRECIO_MANUAL`) y `AUMENTO_MASIVO`. `COMPRA`, `BOLETA_IA` e `IMPORTACION` no encolan (hueco 3a del análisis): una compra que solo cambia el costo no genera ruido de góndola. No hay opción de no encolar (hueco 10 del análisis).

4. **Margen implícito.** `margen_pb` del grupo es informativo: `dinero.MargenSobreCosto(costo, precio)` (mitad lejos de cero, como `margenImplicitoPb`). Es nulo si el costo es 0, si hay desborde o si el grupo está vacío. El precio no se recalcula desde el margen: un cambio de costo deja el precio como está (hueco 1a).

5. **Baja saca del grupo.** `BajaProducto` saca al producto del grupo y audita `GRUPO_PRECIO_PRODUCTO_SACADO` con motivo `baja`. Al sacar, el producto conserva su último precio y costo. Si el grupo queda vacío, precio, costo y margen pasan a nulos. Con esto no quedan miembros inactivos con precio viejo, y el grupo vacío se puede borrar.

6. **Respaldo del servidor.** `confirmar_grupo` (409 con la cantidad en el mensaje) lo pide la API para cambiar precio o costo de un agrupado. La confirmación de la pantalla es la primera barrera; el servidor la vuelve a exigir, así que una llamada sin confirmar no cambia nada.

7. **Permisos.** El Cajero no cambia el precio ni el costo de un producto agrupado (`ErrGrupoSoloDueno`, `sin_permiso`, 403); ve el nombre del grupo y el grupo en las lecturas. Las rutas `/api/grupos-precio*` están en `permisos.Vedadas`. El chequeo de rol sale del operador del contexto: sin operador (workers, importador) no se chequea rol. Ese caso no se alcanza por HTTP, porque las rutas de precio siempre llevan operador. El rol Dueño no exige Dueño verificado, igual que cambiar un precio suelto (RN-21 no lo lista).

8. **Pertenencia.** Solo productos NORMAL: el tipo PESABLE y PRECIO_LIBRE no se agrupan (regla en dominio, `ValidarProducto` y triggers `producto_grupo_solo_normal_ins/_upd`). Un producto puede estar en un solo grupo. Sumar a un grupo vacío copia precio, costo y `costo_real` del producto sin historial ni etiqueta (hueco 5a). Sumar a un grupo con precio distinto pide `confirmar_diferencia` (409 `precio_distinto`); confirmado, el producto toma el del grupo con historial `MANUAL`, y etiqueta si cambió el precio.

9. **Aumento masivo.** Una vez por grupo: `AplicarAumento` calcula un solo aumento sobre el precio del grupo (no uno por hermano) y saltea a los hermanos; la vista previa lista a todos los productos del grupo y la huella los incluye (RF-13). El filtro de marca alcanza al grupo entero.

10. **Compras, boletas IA e importación.** Pasan por `cambiarPreciosTx` como cualquier producto. Con dos hermanos en la misma compra con costos distintos, gana el último ítem y cada uno deja su historial (hueco 11a).

11. **`AUTOINCREMENT` en `grupo_precio`.** El id no se reutiliza después de borrar un grupo: la auditoría de `GRUPO_PRECIO_BORRADO` no puede apuntar a un grupo nuevo.

12. **Lecturas de caja sin grupo.** `columnasProductoPrefijo` (búsqueda por código y caja) no trae el grupo, para no sumar subconsultas por fila en la caja. La ficha y la lista de productos sí lo traen (`grupo_precio: {id, nombre, cantidad_productos}`, también para el Cajero, sin claves de costo).

13. **Nombre.** 1 a 60 caracteres, sin espacios a los costados ni caracteres de control, único sin distinguir mayúsculas ni tildes (índice `grupo_precio_nombre` con `lower(replace(…))`, igual que `modelo_cartel_nombre_activo`). Crear, renombrar, borrar y sumar o sacar un producto se auditan (`GRUPO_PRECIO_CREADO`, `_RENOMBRADO`, `_BORRADO`, `_PRODUCTO_SUMADO`, `_PRODUCTO_SACADO`) sin PIN (hueco 6a): el cambio de precio de un producto suelto tampoco pide PIN.

14. **Sin estados nuevos.** No agrega estados de máquina (7.4) ni eventos de outbox. No agrega eventos de WebSocket.

15. **Tabla.** `GRUPO_PRECIO` no es de solo agregado: se puede borrar cuando está vacío. `HISTORIAL_PRECIO` y `LOG_AUDITORIA` siguen siendo de solo agregado.

## Consecuencias
- Un cambio de precio o costo nuevo que se escriba fuera de `cambiarPreciosTx` rompe la copia del grupo. Las pruebas de propagación (CP-77, CP-78, CP-79, CP-32) cubren el camino.
- Un grupo grande escribe N filas de historial, auditoría y etiquetas en una transacción. Aceptable para decenas; sin tope.
- `columnasProducto` tiene subconsultas por fila (nombre y cantidad del grupo), con índice parcial `producto_grupo_precio`. Se revisa en el cierre de etapa.
- La ficha del producto se parte en componentes (`FormProducto` queda como orquestador). La variante `modal` del alta desde Compras no cambia y no tiene grupo.
- Ofertas siguen por producto (RF-93). Pesables y precio libre no se agrupan.
- Cambios en `CLAUDE.md`: una línea en «Reglas que no se rompen» (propagación por `cambiarPreciosTx`).
- Sin teclas nuevas: `config/atajos.json` y la ayuda `H` no cambian.

## Cómo se revierte
1. Pasar cada producto del grupo a su precio actual (ya tienen la copia) y quitar `grupo_precio_id` con una migración hacia adelante; no editar `0061`.
2. Quitar la rama de grupo de `cambiarPreciosTx` y las rutas `/api/grupos-precio*` de la API y de `permisos.Vedadas`.
3. Dejar `grupo_precio` sin uso (no se borra si tiene auditoría).
