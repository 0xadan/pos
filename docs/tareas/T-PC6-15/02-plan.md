# Plan — T-PC6-15 Cobro de cuenta corriente sin pagos dobles

Estado: aprobado (2026-12-15, Dueño delegado; con los cambios del abogado del diablo)

## Resumen (lo que ve el Dueño)
Si al cobrar una cuenta (`Alt+W`) se toca dos veces o se corta la respuesta y se reintenta, queda un solo pago. El sistema reconoce el envío repetido por una clave y devuelve el cobro ya hecho. Dos cobros iguales hechos a propósito siguen valiendo los dos. La protección queda activa en la caja cuando la pantalla mande la clave (entrega de frontend).

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0046_pago_clave_solicitud.sql` | nuevo | columna, índice único y triggers |
| `backend/internal/contabilidad/dominio/clientes.go`, `errores.go` | modif. | clave en el pedido, validación, comparación, `ErrClaveCobroRepetida` |
| `backend/internal/contabilidad/servicio/clientes.go`, `servicio.go` | modif. | buscar la clave al empezar la transacción; puerto del repositorio |
| `backend/internal/contabilidad/adaptadores/sqlite/clientes.go` | modif. | guardar la clave y leer el cobro por clave |
| `backend/internal/contabilidad/adaptadores/http/clientes.go` | modif. | `clave_solicitud` en el cuerpo; 200 si ya estaba |
| pruebas de dominio, servicio, http y migración | nuevo | ver «Plan de pruebas» |

## Diseño
- **Datos.** `pago.clave_solicitud TEXT NULL`, `CHECK` de 1 a 100 caracteres; índice `UNIQUE` parcial (`WHERE clave_solicitud IS NOT NULL`). Un trigger de alta rechaza una clave sin `movimiento_cc_id` o ya usada (cubre `INSERT OR REPLACE`). `pago_inmutable` se recrea igual que en 0041 más `clave_solicitud`. Los pagos existentes quedan en `NULL`. Sin estados nuevos.
- **Servicio.** Orden: cliente válido → forma de la clave → PIN si es Cajero y digital → transacción: **buscar la clave antes que nada** (antes de fiado habilitado, turno, cliente activo, deuda, cuenta y receptor). Así el reintento responde aunque el primer cobro haya dejado saldo 0, se haya cerrado el turno o el cliente esté de baja.
  - Existe y coincide → devuelve el primer resultado; no escribe nada (ni pago, movimiento, imputación, auditoría ni evento).
  - Existe y no coincide → 409 `clave_repetida`; no escribe nada.
  - No existe → el camino de hoy; la clave se inserta en el mismo `INSERT` del `PAGO`.
- **Qué se compara.** Cliente, monto, medio (vacío = EFECTIVO), cuenta de cobro, efectivo recibido (por el vuelto), nota normalizada y, en tarjeta, marca, cuotas, lote y cupón. El receptor, solo si el primer cobro lo guardó: si no hizo falta, se ignoró y no hay con qué comparar. El PIN no se compara ni se guarda. Se comparan valores normalizados: sin espacios en los extremos y recibido ausente = monto.
- **Primer resultado.** `movimiento`, `pago`, `efectivo_recibido` (monto + vuelto), `saldo_anterior` (suma de los movimientos del cliente con id menor; la tabla es de solo agregado) y `saldo_actual` (anterior − monto) son los del primer cobro. `cliente` es la ficha vigente.
- **A la vez.** Hay una sola conexión de escritura: la segunda transacción espera, encuentra la clave y devuelve el primer resultado. El índice único es la red de seguridad.
- **Cajón e impresión.** El cobro de cuenta no publica pulso ni impresión; el reintento no publica ningún evento.
- **Mensaje del trigger.** Propio, para que una clave repetida no salga como `cupon_repetido`.
- **Rechazos.** Un cobro rechazado no guarda la clave: la misma clave sirve para corregir y reenviar.
- **Outbox, estados, puertos externos:** sin cambios.

## Contrato de la API
| Ruta | Pide | Devuelve | Errores | PIN |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/clientes/{id}/pagos` | lo de hoy más `"clave_solicitud"?: string` (UUID del cobro; 1 a 100 caracteres ASCII visibles, sin espacios) | `201` cobro nuevo; `200` la clave ya estaba con los mismos datos: mismo cuerpo, con el primer cobro | los de hoy; `400 datos_invalidos` «La clave de la solicitud no es válida.» (vacía, larga o con espacios); `409 clave_repetida` «Ese cobro ya se registró con otros datos. Revisá la cuenta del cliente.» | igual que hoy |
- Con 200, `cliente` es la ficha vigente: su saldo puede diferir de `saldo_actual_centavos`, que es el del primer cobro.
- Un error de PIN (`pin_*`, 429) en un reintento no significa que no se cobró: la clave se busca después del PIN.
- Sin clave (o `null`): se comporta como hoy. Eventos de WebSocket: ninguno nuevo.

## Pantalla diferida (modo backend)
- `ModalCobroCuenta.svelte`: la clave vive por **cobro sin resolver**, no por apertura del modal.
  - Ante un resultado incierto (corte, timeout, 5xx) se conservan clave y datos por cliente, aunque se cierre el modal o se recargue la pantalla.
  - Al reabrir se reenvía lo mismo con la misma clave antes de permitir otro cobro a ese cliente.
  - Se renueva solo tras un 200/201, o si el cajero decide hacer otro cobro después de ver el primero registrado.
  - Ante `clave_repetida`, avisar y ofrecer ver la cuenta; nunca reenviar solo con otra clave.
- e2e para esa entrega: respuesta cortada → cerrar → reabrir → un solo `PAGO`.
- Condición de cierre de la pantalla: la clave pasa a ser obligatoria en la API.

## Plan de pruebas
| Prueba | Tipo | Cubre |
| :--- | :--- | :--- |
| Mismo envío dos veces, efectivo y QR (primero reproduce el doble) | servicio + HTTP | RF-21, RN-22, CP-29, CP-47 |
| Mismo envío a la vez (8 gorutinas) | servicio | RF-21, RNF-13 |
| Conteos exactos: `pago`, `movimiento_cc`, `imputacion_cc`, `log_auditoria`, `outbox`, efectivo esperado | servicio | RN-22, RN-21, RN-01 |
| Otro monto, cliente, medio, cuenta, recibido, nota, lote, cupón, receptor (si el primero lo guardó) → `clave_repetida` sin escribir | servicio | RF-21 |
| Claves distintas, iguales montos → dos pagos; sin clave → dos pagos | servicio | RF-21 |
| Reintento con saldo 0, turno cerrado, cliente de baja y con movimientos posteriores | servicio | RF-21 |
| Rechazo no quema la clave; Cajero con PIN repite y audita una vez | servicio | RF-77, RN-21 |
| 201, 200, 400, 409 y cuerpos | HTTP | contrato |
| Columna, único, inmutable, sin reemplazo, solo cuenta corriente, pagos viejos en `NULL` | migración | 7.2 |

## Verificación
- `make test`, `make lint` y `make test-e2e` entera (cambia una ruta que ya existía).
- Manual para el Dueño: no aplica hasta que esté la pantalla.

## Decisiones
- ADR nuevo: clave por envío del cobro de cuenta (reemplaza el desvío 6 de ADR 0040, con nota en ese ADR).
- Propuesta al maestro: `PAGO.clave_solicitud` en 7.2 y en la lista de unicidad. Sin editarlo.
- Dependencias nuevas: ninguna.

## Revisores previstos
alcance, datos, pagos, dinero, fiscal, pruebas, verificador.

## Fuera de alcance
- Programar la pantalla; QR o Point en vivo para `Alt+W`; clave idempotente en otras rutas.

## Riesgos
- Hasta que la pantalla mande la clave, la caja sigue como hoy. Queda como condición de cierre en `FRONTEND-PENDIENTE.md` y se dice en el cierre.
- El número 0046 es provisorio (`carril.sh integrar`). Si otra tarea recrea `pago_inmutable`, hay que unir las dos versiones.
