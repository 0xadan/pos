# Análisis — T-DIS-23 Ficha de producto a la vista y grupos de precio

## Tarea (del plan)
> Ficha y alta con todo a la vista (precio grande con el grupo al lado, cálculo costo → impuestos → otros → margen siempre abierto, categoría con insignia de rubro, proveedor, referencia, contenido, tipo, códigos, nota, «Dar de baja»; stock en tarjeta a la derecha) + grupos de precio: `GRUPO_PRECIO`, `PRODUCTO.grupo_precio_id`, cambio de precio y costo propagado al grupo en la misma transacción desde ficha, compras, boletas IA y aumento masivo, con historial y etiqueta por producto; pestaña «Grupos de precio», ficha del grupo y modales (elegir, aviso, confirmación). Riesgo medio.
> *Acepta:* CP-77 a CP-79 y CP-32 en verde; pesables y precio libre no se agrupan; el cajero no ve costo ni margen; ficha en 1366×768 como los bocetos 01, 02, 05, 06 y 13.

Marcas: ninguna. Modo `frontend` con backend incluido (migración, servicio, API, pantalla). Propuesta 0063 aprobada y aplicada (maestro v3.18). Diseño aprobado v2.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-93 (Should, PC-6) | Grupo con nombre; comparten costo, margen y precio; cambio en uno = todos, 1 fila de historial por producto y 1 etiqueta por producto; confirmar «cuántos cambian» en la ficha; sumar toma precio/costo del grupo con aviso si difiere; grupo vacío sin precio (toma el del primero); máx. 1 grupo; sacar deja último precio/costo; borrar solo vacío; solo tipo Normal; ofertas por producto; cajero ve el grupo sin cambiarlo | total |
| RF-13 | Aumento masivo alcanza al grupo entero; la vista previa lo muestra. Etiqueta `PRECIO_MANUAL` en cambio manual | solo la frase de grupos (+ etiqueta del grupo) |
| RF-40 | Precio calculado redondea hacia arriba; precio escrito a mano no | respetar al recalcular el precio del grupo |
| RF-92 / RN-17 | Costo con impuestos (T-PC6-20); `costo_real` (false = estimado); compra deja «costo real» | respetar: el grupo lleva `costo_real` |
| RN-21 | Auditoría de acciones sensibles; cajero no ve costo ni margen | cajero: ve grupo, sin costo/margen/historial/Guardar |
| 7.2 | `GRUPO_PRECIO` (id, nombre UK, costo_centavos NULL, costo_real, margen_pb, precio_venta_centavos NULL, created_at, updated_at); `PRODUCTO.grupo_precio_id` FK NULL; `HISTORIAL_PRECIO` (campo PRECIO/PRECIO_KG/COSTO; origen MANUAL/AUMENTO_MASIVO/COMPRA/IMPORTACION/BOLETA_IA) | total |

Nota: el plan y la propuesta hablan de `precio_centavos`; el maestro 7.2 dice `precio_venta_centavos` (manda el maestro).

### Escenarios de la etapa en curso
- No hay escenarios Gherkin con etiqueta de grupos de precio (grep: ninguno). RF-93 es `PC-6`; la tarea se verifica con los CP.

### Casos de prueba del criterio *Acepta*
- CP-77 — grupo de 3 a $2.500; uno a $2.800 (confirmado) → 3 a $2.800, 3 filas de historial, 3 etiquetas.
- CP-78 — compra solo de frutilla (grupo de 4) → costo de los 4 cambia y quedan «costo real».
- CP-79 — producto $2.400 y grupo $2.500: aviso de diferencia, confirmado queda $2.500 con historial y etiqueta; un pesable no se puede sumar.
- CP-32 — compra manual con producto de costo $0: costo actualizado, historial, «costo real» (sin grupo; no se rompe).

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`, margen en puntos básicos; redondeo hacia arriba al múltiplo solo en precios calculados (`shared/dinero`).
- Migración nueva solo hacia adelante (número con `scripts/agentes/reservar.py`; la última es 0060).
- `HISTORIAL_PRECIO` y `LOG_AUDITORIA` son de solo agregado; una fila por producto y campo.
- Todo en la misma transacción (ya hay una conexión de escritura: usar `cambiarPreciosTx`, no abrir otra).
- Etiqueta: máx. una pendiente por producto; no encola precio libre.
- Toda función por API (Android reutiliza). Interfaz operable con mouse/táctil (ADR 0028); sin plegables (memoria del Dueño: «todo a la vista»).
- Mensajes en español rioplatense; CHANGELOG; ayuda `H` si hay teclas nuevas; maestro no se edita.
- No correr pruebas en tandas: una sola vez al final (decisión del Dueño 2026-12-19).

## Superficies existentes que se tocan
- Único camino de precio: `catalogo/servicio/productos.go` `cambiarPreciosTx` (l.264) → `guardar` (l.292: historial, auditoría `PRECIO_CAMBIADO`/`COSTO_CAMBIADO`, `encolarTx`, PLU). Llamadores: `ModificarProducto`/`CambiarPrecios` (ficha), `compras.go` l.178 (compra y boleta IA: origen `COMPRA`/`BOLETA_IA`, lote `compra-<id>`), `aumento.go` l.72 y `calcularLote` l.87 (vista previa), `importador.go` l.203.
- `etiquetas.go` `motivoPorOrigen`: hoy solo MANUAL y AUMENTO_MASIVO encolan; COMPRA/BOLETA_IA/IMPORTACION no (ver hueco 3).
- Costo: `costos.go` `RevisarCostos`/`revisarProducto` (alerta de costo/margen) y `impuestos_costo.go`; `PrecioSugerido` (aumento.go l.162).
- Repo: `catalogo/adaptadores/sqlite/productos.go` `ActualizarProducto` (l.382), `historial.go`, `etiquetas.go`; `servicio.go` (interfaz del repositorio); dominio `producto.go`, `historial.go`; HTTP `rutas.go`, `productos.go`, `aumento.go`; `compras_ia/.../herramientas/catalogo.go` (lee historial).
- Backup/modelo: tablas de registro; `GRUPO_PRECIO` no es de solo agregado (se renombra y borra vacío).
- Frontend: `views/Productos.svelte` (pestañas), `components/productos/{FormProducto,BloquePrecioProducto,ListaProductos,HistorialPrecio,AumentoMasivo,FilaStock,CodigosProducto,NotaVencimiento,FotoProducto}.svelte`, `ModalProductoRapido.svelte`, `lib/productosApi.ts`, `lib/formProducto.ts`, `lib/precioProducto.ts`; pantalla de compras/boletas (vista previa de grupo si aplica).
- Caja y búsqueda siguen leyendo `producto.precio_venta_centavos` copiado (no cambiar).

## Fuera de alcance
- Ofertas por grupo (siguen por producto, RF-93) → ninguna.
- Pantallas de etapas posteriores o sin relación (Etiquetas y carteles, Configuración).
- Grupos de pesables/precio libre.
- Editar el maestro (hay un desvío de nombre de campo: solo avisar).

## Dependencias
- Usa: T-DIS-21 (bloque Precio), T-DIS-22 (alta por código), T-PC6-20 (costo con impuestos), T-PC5-09 (boleta IA), RF-13 (aumento y cola de etiquetas), RF-37 (historial).
- Deja: nada posterior. Cierra el requisito RF-93.

## Preguntas del diseñador: estado
Respondidas por propuesta 0063 / maestro / cambios del 2026-12-19: **1** (sin «Más datos», todo a la vista) · **2** (códigos y «Dar de baja» a la vista) · **3** (grupo vacío sin precio, toma el del primero) · **4** (solo se borra vacío) · **5** (grupo elegible en el alta) · **6** (pesable/precio libre: fila oculta; la propuesta dice «no muestran la fila») · **7** (confirmación en ficha, también al cambiar solo el costo; compras/boletas/aumento alcanza la vista previa) · **8** (aviso también si solo difiere el costo) · **9** (cajero ve el nombre, no lo cambia) · **10** (sin opción de no encolar).
**Abiertas: ninguna de las 10.** Quedan los huecos de abajo, que el diseño y la propuesta no definen.

## Huecos y preguntas
| # | Pregunta | Opciones | Default propuesto | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Cambio de costo en un grupo: ¿qué pasa con precio y margen? Hoy `cambiarPreciosTx` con solo costo deja el precio y el margen es derivado | a) precio no cambia, `margen_pb` del grupo se recalcula; b) precio se recalcula con el margen (RF-40 hacia arriba) | a) igual que un producto suelto (CP-78 solo dice que cambia el costo) | no |
| 2 | Cambio de precio solo en un grupo: ¿el `margen_pb` del grupo queda informativo (implícito) como en BloquePrecio? | a) se recalcula implícito; b) se guarda el escrito | a) | no |
| 3 | Etiquetas por compra/boleta/importación de un grupo: RF-93 dice «etiquetas de todos a la cola (… o el del cambio que lo originó)», pero hoy COMPRA y BOLETA_IA no encolan y solo cambian costo | a) mantener: solo encola si cambió el precio (compra no lo cambia); b) encolar siempre en grupos | a) (CP-78 no pide etiquetas; evita ruido) | no |
| 4 | Producto con precio/costo propio distinto al sumarlo: el historial de la «toma del grupo» lleva qué `origen` y qué usuario | a) `MANUAL`; b) origen nuevo (migración del CHECK) | a) `MANUAL` (CP-79 pide historial + etiqueta; `MANUAL` encola) | no |
| 5 | Sumar un producto al grupo cuando el grupo está vacío: ¿el grupo toma precio, costo, margen y `costo_real` del producto sin historial ni etiqueta? | a) sí, sin etiqueta; b) con etiqueta | a) (el producto no cambia) | no |
| 6 | Sacar del grupo: ¿queda auditado? ¿y crear/renombrar/borrar grupo, sumar producto? RN-21 no lo lista; ¿pide PIN? | a) auditoría `GRUPO_PRECIO_*` sin PIN; b) con PIN; c) nada | a) auditoría sin PIN (el cambio de precio hoy tampoco pide PIN al Dueño) | no, pero conviene confirmar |
| 7 | Nombre del grupo: ¿único sin distinguir mayúsculas/acentos? ¿longitud máxima? Un nombre repetido, ¿qué mensaje? | a) único sin mayúsculas, 1–60 car.; b) exacto | a) mensaje «Ya hay un grupo con ese nombre.» | no |
| 8 | Aumento masivo con producto del grupo seleccionado y otros del grupo fuera del filtro; dos productos del mismo grupo en el lote: ¿se aplica el aumento una vez al grupo? | a) una vez por grupo sobre su precio; b) por producto | a) una vez; vista previa lista todos los productos del grupo (RF-13) | no |
| 9 | Aumento masivo y pesables/precio libre: ya no agrupan; ¿qué ocurre al pasar a pesable o precio libre un producto agrupado (`ModificarProducto` cambia tipo)? | a) rechazar con mensaje «Sacalo del grupo primero.»; b) sacarlo solo | a) | no |
| 10 | Dar de baja un producto agrupado: ¿queda en el grupo? ¿se cuenta en «cuántos cambian»? ¿y su etiqueta? | a) sale del grupo al darlo de baja; b) queda inactivo, no se propaga ni encola | b) (la reactivación vuelve a tomar el precio del grupo con aviso si difiere) | no |
| 11 | Concurrencia/idempotencia: la compra y el aumento repiten la huella; ¿dos productos del grupo en una misma compra con costos distintos? | a) gana el último ítem; b) rechazar | a) con historial por cada cambio | no |
| 12 | Nombre de campo: plan/propuesta `precio_centavos` vs maestro 7.2 `precio_venta_centavos`; y el contrato de API de grupos (rutas, errores) no está en el maestro | — | Usar el del maestro; contrato lo fija el arquitecto en F2 | no |
| 13 | «Cajero ve el grupo»: el cajero solo accede a la ficha desde la búsqueda (Alt+S/ficha de stock). ¿El cajero ve la lista de hermanos? | a) solo el nombre; b) hermanos | a) solo el nombre (boceto 13) | no |

## Riesgos
- Toca el único camino de precios y costos: una regresión afecta caja, informes, etiquetas, balanza (PLU `despertarPLU`/`publicarPLU` por cada hermano) y compras.
- Grupo grande: muchas filas de historial, auditoría y etiquetas en una transacción (un grupo de decenas es aceptable; fijar tope en el plan si hace falta).
- Cambio de `HISTORIAL_PRECIO.origen` o CHECK de la tabla requeriría migración con reconstrucción (evitado con default 4a).
- Nombre de campo distinto entre maestro y propuesta.
- La ficha tiene 718 líneas (`FormProducto.svelte`): el rediseño sin plegables en 1366×768 puede exigir partirla (decisión del arquitecto).
- Sin preguntas bloqueantes.
