# 0071 — Stock opcional: tabla de movimientos, saldo por trigger y ajuste solo del Dueño

- Estado: aceptada (2026-12-16, Dueño delegado)
- Tarea: T-PC6-04
- Requisitos: RF-19, RN-05, RF-65, RF-41, RF-90 (CP-71), RF-22 (mapa, capital parado), RN-17, RN-21, RNF-14, HU-14; documento maestro §5 (`Alt+S`), §7.2 (`producto.controla_stock`, `producto.stock_milesimas`, `categoria.controla_stock`) y §10.5 (`stock_control_global`)

## Contexto
RF-19 pide un control de stock opcional por producto o categoría, apagado hasta la PC-6. RN-05 dice que con el stock apagado no se descuenta ni se bloquea el cobro. Hasta hoy las columnas no existen (ADR 0007: cada etapa agrega las suyas) y no hay registro de los movimientos.

Hacía falta decidir cómo se guarda el movimiento, cómo se mantiene el saldo sin que se desincronice, qué ítems mueven stock, cómo se devuelve y compra, quién puede corregir el saldo y quién puede prender o apagar el control. El maestro (7.2) ya tiene las tres columnas, pero no la tabla de movimientos: esa tabla queda fuera de 7.2 y se propone en la propuesta 0046.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Saldo | Columna `producto.stock_milesimas` que solo mueve un movimiento (trigger). Saldo = Σ delta por construcción | Calcular Σ de los movimientos al leer | La búsqueda de caja y el mapa leen muchos productos; Σ al leer es lento |
| Dónde se descuenta | En la misma transacción de la confirmación, antes de `EventoVentaConfirmada` | Por outbox | El descuento no es un efecto externo; por outbox se separaría de la venta y rompería la consistencia |
| Bloqueo | Nunca bloquea; el saldo puede quedar negativo | Bloquear la venta si no hay stock | RN-05: el cobro no se bloquea. La confirmación de un pago ya aprobado (QR, Point, efectivo offline) no puede fallar por stock |
| Combos y ofertas | Son líneas de ajuste sobre productos reales: se descuenta cada producto vendido | Explotar el combo en componentes | El maestro no pide explotar combos; la explosión agrega reglas sin pedido |
| Devolución | Repone solo si existe el movimiento `VENTA` de ese ítem, aunque hoy el control esté apagado | Reponer según el control vigente | Evita que el saldo quede corto sin explicación si el control se apagó entre la venta y la devolución |
| Ajuste manual | Solo Dueño verificado, motivo obligatorio, clave de solicitud, sin PIN ni `LOG_AUDITORIA` (rastro en el movimiento) | Con PIN, como RN-21 | RN-21 no lista el ajuste de stock: se deja fuera del alcance y el PIN con su auditoría va a `docs/ideas.md` (`AJUSTE_STOCK`) |
| Cambiar `controla_stock` | Solo Dueño verificado, sin PIN; Cajero o Dueño sin verificar con valor distinto, 403 | Cualquier usuario con permiso de producto | Un Cajero no tiene por qué cambiar qué se controla; el Dueño ya no pide PIN para lo que ya es suyo |
| Flag global | `stock_control_global` pasa a editable al instante (`AplicaInstante`), con el mismo PIN y auditoría de la pantalla de configuración | Editable al reiniciar | Prender el control sin reiniciar es lo que pidió el Dueño; se lee en cada movimiento y lectura |

## Decisión
1. **Datos** (`0054_stock_opcional`, migración de solo hacia adelante): `producto.controla_stock` y `categoria.controla_stock` (0/1, por defecto 0); `producto.stock_milesimas` (entero, por defecto 0, con el rango ±10¹² del CHECK); tabla `movimiento_stock` de solo agregado.
2. **Movimiento**: `tipo` (`VENTA`, `DEVOLUCION`, `COMPRA`, `AJUSTE`), referencia al origen (ítem de venta, devolución o compra), `delta_milesimas` distinto de 0, `stock_anterior_milesimas` y `stock_nuevo_milesimas` (`nuevo = anterior + delta`), usuario, dispositivo, motivo y clave de solicitud solo en `AJUSTE`. Las referencias se validan con un CHECK por tipo.
3. **Saldo por trigger**: un `BEFORE INSERT` exige que el `stock_anterior` sea el saldo actual del producto; un `AFTER INSERT` fija el saldo nuevo; un `BEFORE UPDATE` sobre `stock_milesimas` aborta si el último movimiento del producto no respalda el cambio (un `UPDATE` directo no pasa); un `BEFORE INSERT` sobre `producto` aborta si nace con stock. `movimiento_stock` no admite `UPDATE`, `DELETE` ni reemplazo.
4. **Saldos encadenados**: el servicio lee el saldo una vez por producto dentro de la transacción; cada línea del mismo producto usa como anterior el saldo que dejó la línea previa. Así dos pesables del mismo producto dan dos movimientos correlativos.
5. **Control efectivo** (regla pura en `catalogo/dominio`): `global && (producto || categoría) && tipo != PRECIO_LIBRE`. Con el global apagado nada cambia (RN-05). Un genérico nunca controla.
6. **Qué mueve**: en la venta, solo las líneas `PRODUCTO` y `PESABLE` con producto y cantidad mayor que 0. Delta = −(cantidad × unidades por pack), con multiplicación controlada; un pesable usa milésimas de kg. No mueven `GENERICO`, `AJUSTE`, `SENA`, `ENVASE` ni los suprimidos. Combos y ofertas descuentan cada producto real.
7. **Confirmación nunca falla por stock**: no hay validación de saldo. Si una línea no puede calcular su delta (desborde) o su saldo saldría del CHECK, se saltea sin movimiento y se deja un aviso en el registro. Solo un error de la base aborta la transacción.
8. **Enganches en la misma transacción**: `cobro.go` (cobro en efectivo y mixto) y `confirmarIntegrado` (pagos digitales ya aprobados, que usa `cobro_parcial.go` y `cobro_transferencia.go`), antes de publicar `VentaConfirmada`; `RegistrarDevolucion` tras insertar los ítems; `RegistrarCompra` tras insertar la compra (la boleta de RF-41 entra por el mismo camino). RF-90 y CP-71 (comparación pedido contra recibido) no mueven stock. Nada va por outbox.
9. **Devolución**: repone `cantidad × pack` si hay movimiento `VENTA` del ítem, aunque el control esté apagado hoy. Sin ese movimiento, no repone.
10. **Compra**: suma `Cantidad` tal cual. `normalizarPack` ya la guarda como packs × unidades × 1000, así que no se vuelve a multiplicar. Solo si el control es efectivo al registrar.
11. **Idempotencia** (patrón ADR 0069): índices únicos parciales por origen (`VENTA` por ítem; `DEVOLUCION` por devolución e ítem; `COMPRA` por compra y producto; `AJUSTE` por clave de solicitud). El servicio busca primero y el índice es el respaldo. Una clave repetida devuelve el primer movimiento.
12. **Ajuste manual** (`POST /api/productos/{id}/stock/ajuste`): solo Dueño verificado. Motivo obligatorio (hasta 200 letras), saldo nuevo dentro de ±1 millón de unidades (más angosto que el CHECK), control efectivo y saldo anterior igual al actual (si no, 409 `stock_cambio`). Sin PIN ni `LOG_AUDITORIA`; el rastro queda en `movimiento_stock` con usuario, dispositivo, motivo y saldos. **Cambiado el 2026-12-25 (punto 17): ahora también queda en `LOG_AUDITORIA`.**
13. **Cambiar `controla_stock`** de producto o categoría: lo valida el servicio, no la ruta. Solo Dueño verificado, sin PIN. Un valor distinto del actual de un Cajero o de un Dueño sin verificar da 403. Mismo valor o sin el campo, pasa. Cambiarlo no mueve el saldo ni lo recalcula; apagado conserva el saldo y deja de mover (salvo la reposición de una devolución ya descontada).
14. **Flag global**: `stock_control_global` pasa a `AplicaInstante` en `shared/flags`. Se edita con `PUT /api/configuracion/flags` (huella, PIN, `CONFIGURACION_CAMBIADA`). Se lee con `vigentes.Actual()` en cada movimiento y lectura: sin reinicio.
15. **Mapa** (RF-22): en Inmovilizado con control efectivo, `capital_parado = stock × costo` con `shared/dinero` (negativo cuenta 0). Si el costo es estimado (RN-17), la fila lo marca. Si la multiplicación desborda, la fila va con capital `null` y el mapa no falla.
16. **Merma y consumo interno** (RF-51, agregado el 2026-12-25, T-NUE-117): la baja descuenta en su misma transacción con un movimiento `AJUSTE` (motivo «Merma N» o «Consumo interno N», clave `merma:<id>`), solo con control efectivo y también para el Cajero, que puede dar de baja. No bloquea: el saldo puede quedar negativo. Sin tipo `MERMA` propio, para no rehacer la tabla ni cambiar 7.2. Las bajas anteriores a este cambio no se descuentan: el stock se corrige contando.
17. **Movimientos a la vista y ajuste en Auditoría** (propuesta 0133, agregado el 2026-12-25, T-NUE-137; CP-94): `GET /api/productos/{id}/stock/movimientos` lista cómo se llegó al stock, del más nuevo al más viejo, de a 50 y con `sin_ventas`; vedada al Cajero, como el historial de costos. Es solo lectura y se sigue viendo con el control apagado.
    - La tabla no cambia. Qué `AJUSTE` es sale de la clave que pone el sistema (`stock-inicial:`, `merma:`, `compra-anulada:`); cualquier otra es un ajuste a mano, y el ajuste a mano no acepta una clave con «:» (`datos_invalidos`). Esos prefijos no se pueden cambiar sin perder esa lectura.
    - Una venta que confirma el sistema (un QR aprobado, sin sesión) guarda al Dueño en el movimiento: la lista muestra a quien tenía el ticket (`venta.usuario_id`).
    - El ajuste a mano escribe `AJUSTE_STOCK` en `LOG_AUDITORIA` en su misma transacción, con el antes, el después y el motivo, sin pedir el PIN. Repetir el pedido no audita de nuevo. El stock inicial, la merma y la compra anulada no suman esa fila.

## Consecuencias
- **Amplía el §4 del ADR 0025.** Ese ADR listaba `stock_control_global` entre los flags de PC-6 que se muestran deshabilitados. Desde esta decisión es editable al instante. La pantalla de Configuración lo mostrará como interruptor cuando se programe el frontend.
- **Tabla fuera de 7.2.** `movimiento_stock` no está en el maestro: la propuesta 0046 pide agregarla a 7.2 y a la lista de registros de solo agregado (RNF-14). Hasta que se apruebe, la tabla vive en la migración y en este ADR.
- **Sin dependencias nuevas.** Sin estados nuevos (7.4), sin outbox, sin eventos de WebSocket.
- **La confirmación nunca se bloquea por stock.** El saldo puede quedar negativo y el aviso de desborde queda solo en el registro; el Dueño lo corrige con un ajuste.
- **Ajuste sin PIN.** Es un riesgo aceptado por el Dueño delegado: un Dueño sin PIN verificado no puede ajustar, pero el ajuste no queda con PIN ni en `LOG_AUDITORIA`. `docs/ideas.md` lo recoge como `AJUSTE_STOCK` con PIN en RN-21. (Resuelto el 2026-12-25 por la propuesta 0133: queda en `LOG_AUDITORIA`, sin PIN; punto 17.)
- **Cambios en `CLAUDE.md`:** ninguno. La regla de registros de solo agregado ya cubre `movimiento_stock` y el stock no es parte del stack.
- **Migración provisoria.** `0054_stock_opcional` se renumera al integrar (`carril.sh integrar`). Su nombre cita el número de la tarea y el ADR no depende del número.

## Cómo se revierte
1. Quitar las rutas de `POST /api/productos/{id}/stock/ajuste` y los campos `controla_stock`, `stock_milesimas` y `capital_parado_centavos` de las respuestas.
2. Quitar los enganches de `confirmarIntegrado`, `cobro.go`, `cobro_parcial.go`, `RegistrarDevolucion` y `RegistrarCompra`.
3. Volver `stock_control_global` a editable al reiniciar (o deshabilitado hasta PC-6) en `shared/flags` y en `config/features.json`.
4. La migración `0054_stock_opcional` no se edita ni se borra: se deja aplicada, con las columnas en cero y la tabla sin uso. Una corrección va en una migración nueva (RF-74: la vuelta atrás de una actualización restaura el backup previo).
