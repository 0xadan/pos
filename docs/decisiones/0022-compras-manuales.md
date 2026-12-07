# 0022 — Compras manuales: packs, clave idempotente y costo real

- Estado: aceptada (2026-12-07); la clave `clave_solicitud` no está en 7.2 hasta aprobar la propuesta 0013
- Tarea: T-PC1-21
- Requisitos: RF-65, RF-66, RF-37, RN-15, RN-17, RN-21, CP-32, 7.2 (`COMPRA`, `COMPRA_ITEM`, `HISTORIAL_PRECIO`), 11 (Proveedores y compras); migración `0011_compras.sql`

## Contexto
RF-65 pide cargar a mano una compra a un proveedor (ítems, cantidades y costo) y que actualice el costo y su historial. CP-32 exige que el primer costo real deje al producto "costo real" sin tocar su precio de venta. El maestro no dice cómo tratar un pack (una caja de 12 cobrada como un solo precio), qué pasa si se guarda dos veces la misma compra (doble clic, corte de red) ni si se puede editar o anular. El Dueño respondió esas preguntas el 2026-12-07:

1. Packs: las dos formas, elegidas por línea.
2. No se anula ni se edita una compra.
3. El ABM de proveedores entra en esta tarea.
4. Toda línea es un producto; se puede dar de alta desde la compra sin perder lo cargado.
5. El precio de venta no se toca.

Este ADR fija el modelo de línea, la clave del alta y el alcance del cambio de costo.

## Opciones

### Pack y costo (RF-65, 7.2 `COMPRA_ITEM`)
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Solo costo por unidad (el usuario divide) | un solo camino, sin ambigüedad | obliga a hacer la cuenta a mano; error frecuente |
| B. Modo por línea: `UNIDAD`, `PACK` (packs × unidades) o `PESABLE` (por kg); se guarda el costo unitario | refleja la boleta; el unitario sale solo y se muestra | dos formas que confunden si no se ven |
| C. Pack obligatorio para todo | uniforme | no sirve para productos sueltos ni pesables |

**Elegida: B.** En `PACK` (solo productos `NORMAL`) se carga `packs`, `unidades por pack` y `costo del pack`; el unitario es `dinero.MultiplicarDividir(pack, 1, unidades)` (mitad lejos de cero) y la cantidad guardada es `packs × unidades × 1000` milésimas. En `PESABLE` se carga por kg y solo como `UNIDAD`. El total es la suma de `dinero.ImporteLinea(unitario, cantidad)` por línea. Con packs el total puede diferir unos centavos de la boleta (pack de $10,00 / 12 = $0,83, suma $9,96); se acepta y queda anotado en la pantalla. La regla de redondeo es la de ADR 0004, sin redondeo propio.

### Clave idempotente del alta
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Sin clave; el número de comprobante evita duplicados | simple | sin número, o con el número repetido a propósito, no hay protección; un doble envío duplica |
| B. Clave UUID por formulario, `UNIQUE` en la base; clave repetida devuelve la compra guardada (200) sin escribir nada; el frontend compara y avisa | un doble envío da una sola compra; no hay reintento a ciegas | el servidor no compara contenido (ver "Comportamiento de clave repetida") |
| C. Clave repetida con otro contenido responde 409 | el servidor decide solo | un formulario que se reenvía con un cambio legítimo queda bloqueado sin salida |

**Elegida: B.** Es la misma idea que las claves de los cobros (una operación, una clave), aplicada a una operación sin externos: no hay red que reintentar, pero sí un doble clic.

### Número de comprobante repetido
Se rechaza (409 `numero_repetido`) cuando el mismo proveedor ya tiene una compra con ese número. El aviso ofrece "Guardar igual" (el cajero confirma que es otra cosa, p. ej. dos remitos con el mismo número) o "Volver". El número es opcional; vacío o con solo espacios queda sin número y no se revisa si está repetido.

### Alcance del cambio de costo
Reutiliza `cambiarPreciosTx` (catálogo) con origen `COMPRA` y lote `compra-<id>`: escribe `HISTORIAL_PRECIO` con origen `COMPRA`, marca `costo_real` y registra `COSTO_CAMBIADO` en la auditoría. No pide PIN (RN-21: cambio de costo auditado, sin PIN). No genera etiquetas ni cambia el precio de venta. Un costo `0` no toca el costo; un costo igual al actual no escribe historial; una fecha vieja sí actualiza (vale la última carga). Las ventas hechas antes conservan su costo (RN-17).

## Comportamiento de clave repetida
- El formulario genera la clave al abrirse y la manda en cada guardado. Un borrador sin usar toma la fecha de hoy al entrar.
- Si la clave ya existe, el backend no escribe nada: responde 200 con la compra guardada (el alta nueva responde 201).
- El frontend compara la compra guardada con el borrador (`esLaMismaCompra`: proveedor, fecha, número y, por cada línea, producto, cantidad, costo unitario y pack). Si coincide, la pantalla la muestra como guardada: es la misma compra, no se duplica.
- Si no coincide, avisa "Esa compra ya estaba guardada con otros datos" y ofrece "Es otra compra: guardar como nueva" (renueva la clave y guarda) o "Descartar este borrador". Nunca borra líneas del borrador en ese aviso.
- Por eso, un doble envío da una sola compra y el historial no se duplica.

## Decisión
- Opción B para pack y para la clave, y las reglas de cambio de costo y número repetido de arriba.
- Compra y líneas se guardan en una sola transacción con su costo. Las tablas `compra` y `compra_item` son de solo agregado (triggers que rechazan `UPDATE`, `DELETE` y reemplazo); `clave_solicitud` es `UNIQUE`; `compra_item` tiene `UNIQUE (compra_id, producto_id)` (un producto por compra).
- Sin estados nuevos, sin puertos nuevos y sin outbox: todo queda en el módulo `catalogo`.
- La pantalla **Compras** (`#/compras`) tiene tres pestañas (Compras, Nueva compra, Proveedores), con enlace desde la caja. Lector y alta por código siguen RN-15: en el formulario el lector llena el campo de código y no agrega al ticket. Sin atajos nuevos (`config/atajos.json` y la ayuda `H` no cambian). `Enter` agrega la línea y `Esc` cierra solo el modal.
- Desvíos del plan aceptados en la revisión: los botones "Es otra compra: guardar como nueva" y "Descartar este borrador"; la lista de compras filtra por proveedor y fechas (no estaba en el plan); el alta de un código desconocido reutiliza `FormProducto` con `alCrear` y `textoVolver`.

## Consecuencias
- El costo nuevo y su entrada en el historial (origen `compra`) quedan en el producto; el precio de venta no cambia.
- `clave_solicitud` existe en la base y el código lo usa, pero el documento maestro 7.2 todavía no la lista: queda en la propuesta 0013, pendiente de aprobación del Dueño. Hasta entonces, el maestro no se edita.
- No hay anulación ni edición de compras (decisión del Dueño). Un error de carga no se corrige en el registro: queda la compra tal como se guardó.
- Cambios en `CLAUDE.md`: ninguno.

### Pendientes conocidos (menores de la revisión, no bloquean el cierre)
- Una lectura del lector que se ignora solo suena (no muestra mensaje).
- Una lectura en medio de una línea a medio cargar descarta lo tipeado en esa línea.
- La búsqueda no resuelve por código PLU (RN-20).
- Si la respuesta de un guardado llega mientras se agrega otra línea, puede borrar esa línea recién agregada (caso muy poco probable).
- El detalle de una compra guardada muestra un pesable de peso entero sin "kg" (sí lo muestra en el borrador).
- El servidor no compara el contenido de una clave repetida; el aviso de "otros datos" depende del frontend. Un cliente sin esa lógica recibiría la compra anterior sin error.

## Cómo se revierte
- Las compras guardadas no se borran (tablas de solo agregado, RN-21). Revertir la decisión significa un ADR nuevo y una migración hacia adelante (`0012_*` o posterior), nunca editar `0011_compras.sql`.
- Si se quiere quitar el modo `PACK`, se oculta en la pantalla y se deja de aceptar en la API con un ADR; las líneas ya guardadas conservan su unitario.
- Si la clave dejara de ser necesaria, el constraint `UNIQUE` se mantiene; un cambio de esquema va en una migración nueva.
