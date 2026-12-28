# 0069 — Agenda de proveedores: pagos pendientes, vínculo compra-pedido y aviso

- Estado: aceptada (2026-12-16; decisión del Dueño delegado con ajustes del abogado del diablo, Parada 1). Backend en T-PC6-03; pantalla pendiente (`docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`).
- Cambiada por: ADR 0129 (puntos 9 y 10: el pedido de una compra se puede cambiar y un recibido puede volver a enviado)
- Tarea: T-PC6-03
- Requisitos: RF-43 (pagos pendientes a proveedores y aviso de vencimiento), RF-90 (pedido al proveedor y recepción contra pedido), RN-22 (el efectivo sale con `Y`), RN-21 (sin PIN ni `LOG_AUDITORIA` para estos cambios), RNF-14 (solo agregado), CP-71, HU-14 «Faltantes al recibir la compra», ADR 0022 (clave idempotente), ADR 0062 (misma clave con otros datos → 409), propuesta 0044 (tabla en 7.2).

## Contexto
El Dueño necesita anotar lo que debe a cada proveedor con su vencimiento (RF-43) y, al recibir mercadería, comparar lo que llegó con lo que se pidió (RF-90). El maestro pide ambas cosas, pero:
- `pago pendiente a proveedor` no aparece como entidad en 7.2 (es un hueco del modelo, no un requisito nuevo).
- No fija qué pasa al marcar un pago como pagado (¿mueve caja?), ni si un pago anulado se puede reabrir, ni cómo se pide pagar a un proveedor con efectivo sin duplicar el `Y` de RN-22.
- Un pedido puede recibirse en varias entregas, y no está dicho si el pedido se cierra solo.
- El aviso de vencimiento podría ir en `/api/salud/avisos` (RF-75), pero esa ruta la ve el Cajero y alimenta la previa y el Cierre Z.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Tabla propia `pago_pendiente_proveedor` (`PENDIENTE` → `PAGADO` o `ANULADO`, finales), marcar pagado solo cambia el estado, aviso en ruta propia | Simple; no toca caja ni compras; el Cajero no ve montos de proveedores | Una tabla más en el modelo (se aclara en la propuesta 0044) |
| B. Derivar los pendientes de las compras (cada compra es una deuda) | Sin tabla nueva | No todas las compras se pagan a plazo ni con la misma fecha; no sirve para «pagar en 15 días» |
| C. Mover caja al marcar pagado | Un solo lugar para la plata | Duplica el `Y` de RN-22 y mezcla el arqueo con pagos que quizás son transferencias |
| D. Aviso dentro de `/api/salud/avisos` | Una sola ruta de avisos | El Cajero vería montos de proveedores y el Cierre Z cambiaría (RF-75 es lista cerrada) |

## Decisión
Opción A, con estas reglas:

1. **Tabla** `pago_pendiente_proveedor` (migración `0051_agenda_proveedores.sql`, provisoria hasta `carril.sh integrar`): STRICT, solo agregado, `monto_centavos` entero 1..`MaxImporte`, `vence` `AAAA-MM-DD` del día local (America/Argentina/Buenos_Aires), `clave_solicitud UNIQUE`. Sin `DELETE` ni `INSERT OR REPLACE`.
2. **Estados** (columna simple, no es una máquina de 7.4): `PENDIENTE` → `PAGADO` o `ANULADO`. `PAGADO` y `ANULADO` son **finales**: los triggers rechazan cualquier otra transición. **Revertir** un pago marcado por error = crear otro pendiente con los datos correctos; la fila vieja queda como está.
3. **Marcar pagado no mueve caja.** Solo cambia el estado (y `cerrado_por_usuario_id`, `cerrado_en`). Si el pago fue en efectivo, el Dueño lo registra con `Y` (RN-22), como hoy. Así no hay dos registros del mismo egreso.
4. **Sin PIN y sin `LOG_AUDITORIA`.** RN-21 no lista estas acciones. La propia fila guarda quién cargó, quién cerró y cuándo, igual que los pedidos (propuesta 0028). Solo el Dueño las puede hacer.
5. **Alta idempotente** (ADR 0022): la clave se busca **antes** de validar `vence` y el proveedor. Misma clave y mismos datos → `200` con el primero. Misma clave con otros datos → `409 solicitud_repetida`. `aceptar_repetido` no entra en esa comparación: solo afecta la validación de repetidos.
6. **Pago repetido:** si ya hay un `PENDIENTE` con igual proveedor, monto y `vence`, `409 pago_repetido` salvo `aceptar_repetido: true` (mismo patrón que `aceptar_numero_repetido` de compras).
7. **Tope de fecha** `vence` entre hoy−365 y hoy+365 días: es una validación **defensiva**, para evitar errores de tipeo (`2062` por `2026`). No es una regla de negocio.
8. **Aviso** en `GET /api/pagos-pendientes/avisos`, ruta propia y solo Dueño. `vence < hoy` → `PAGO_PROVEEDOR_VENCIDO` (grave); `vence` = hoy o mañana → `PAGO_PROVEEDOR_POR_VENCER` (advertencia); después, sin aviso. Los `PAGADO` y `ANULADO` no avisan. El día se calcula con `s.ahora()` y el huso de Buenos Aires.
9. **Vínculo compra-pedido:** `compra.pedido_id` se fija **al crear** la compra, pedido `ENVIADO` del mismo proveedor (el servicio valida primero y el trigger `compra_pedido_valido` lo repite en la base). Como `compra` es de solo agregado, el vínculo no se cambia después: el `ADD COLUMN` no dispara `compra_sin_update` (precedente 0040). La mención en 7.2 ya existe (`COMPRA.pedido_id`).
10. **Entregas parciales:** el pedido sigue `ENVIADO` y admite varias compras. Se cierra **a mano** como `RECIBIDO` (`POST /api/pedidos/{id}/recibido`) o `ANULADO`. Nunca se cierra solo. Con alguna compra vinculada, anular da `409 pedido_con_compras` (servicio y trigger `pedido_proveedor_anular_sin_compras`).
11. **Comparación** (`GET /api/pedidos/{id}/comparacion`): solo lectura, sin importes, disponible en `ENVIADO` y `RECIBIDO` (`409` en `BORRADOR` y `ANULADO`). Suma las compras vinculadas; no toca costos, precios ni stock.

## Consecuencias
- **Trigger que vuelve inalcanzable el `UNIQUE` de la clave.** `pago_pendiente_proveedor_sin_reemplazo` rechaza cualquier insert con la misma `clave_solicitud` antes de que salte el `UNIQUE`. El servicio busca la clave antes de insertar, con una sola conexión de escritura, así que el resultado es el mismo. Queda anotado a propósito: si algún día el servicio dejara de buscar, el error sería el trigger y no el índice.
- La tabla es nueva en el modelo: la propuesta 0044 la suma a 7.2 y a la lista de registros de solo agregado (hasta que se apruebe, el maestro queda por detrás del código en esa tabla).
- El `ORDER BY cerrado_en` de los listados finales no tiene índice propio. Con el volumen del local es despreciable; si hace falta, va en una migración nueva.
- `AvisosPagos` carga los `PENDIENTE` en memoria: es un conjunto chico del local.
- La comparación lee pedido, compras y renglones sin una transacción de lectura común: una compra cargada en el medio puede desalinear la respuesta una vez. Es solo informativo; la siguiente consulta lo corrige.
- Cambios en `CLAUDE.md`: ninguno (no cambia versiones del stack ni reglas de `CLAUDE.md`).

## Cómo se revierte
- Las rutas son nuevas y solo del Dueño: se quitan del registro y de `permisos.Vedadas`.
- La tabla y la columna `compra.pedido_id` quedan (migraciones solo hacia adelante). Una compra vinculada sigue siendo válida sin el pedido: `pedido_id` es opcional.
- El aviso se apaga quitando la ruta; no afecta a `/api/salud/avisos`.

## Enmienda (2026-12-27, auditoría B-105)

El código `solicitud_repetida` pasa a `clave_repetida` (igual HTTP 409 y mensaje) y la clave se valida como en el resto del sistema: de 1 a 100 caracteres ASCII visibles (`shared/solicitud`). Vale también para stock, compras y listas.
