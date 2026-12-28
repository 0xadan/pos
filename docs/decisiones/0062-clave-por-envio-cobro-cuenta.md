# 0062 — Clave por envío en el cobro de cuenta corriente

- Estado: aceptada (2026-12-15, Dueño delegado), backend
- Tarea: T-PC6-15
- Requisitos: RF-21, RN-22, RN-01, RN-21, RF-77, RNF-13, CP-29, CP-47. Reemplaza el desvío 6 del ADR 0040.

## Contexto
Un doble toque o una respuesta cortada en `Alt+W` podía dejar dos `PAGO`: la deuda bajaba dos veces, el arqueo esperaba efectivo de más y, en un cobro digital, se podían pedir dos facturas. El ADR 0040 lo había aceptado como riesgo. Solo la tarjeta tenía defensa (cuenta, lote y cupón únicos).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Rechazar un cobro igual hecho hace poco | No necesita clave | Frena dos cobros iguales de verdad y no reconoce un reintento tardío |
| B. Clave por envío en `pago`, con índice único | Un envío, un pago; mismo criterio que las compras (ADR 0022) | La pantalla tiene que guardar la clave hasta saber el resultado |
| C. Tabla aparte con la respuesta completa | Devuelve exactamente la misma respuesta | Duplica datos que ya están en tablas de solo agregado |

**Elegida: B.**

## Decisión
1. `pago.clave_solicitud` (migración `0046_pago_clave_solicitud`): opcional, de 1 a 100 caracteres ASCII visibles sin espacios (un UUID), única, solo en cobros de cuenta y sin cambios después del alta.
2. La clave se busca al empezar la transacción, antes de mirar fiado habilitado, turno, cliente, deuda o cuenta. La única conexión de escritura pone en fila dos envíos a la vez. El índice único queda como red.
3. **Mismos datos:** `200` con el primer cobro y sin escribir nada. Los saldos son los de ese momento; la ficha del cliente es la vigente.
4. **Otros datos:** `409 clave_repetida`, sin escribir nada. Se comparan cliente, monto, medio, cuenta, efectivo recibido, nota y, en tarjeta, marca, cuotas, lote y cupón. El receptor se compara si el primer cobro lo guardó; si no lo guardó, agregar uno da 409 cuando se habría guardado (hay comprobante y no hay tope, ADR 0041). Se diferencia del ADR 0022, que deja la comparación a la pantalla: acá hay plata cobrada.
5. Un cobro rechazado no gasta la clave.
6. El PIN del Cajero (RF-77) se pide también en el reintento, antes de buscar la clave.
7. **La clave es obligatoria** (desde la corrección H11 de la auditoría de PC-6, 2026-12-18). Antes era opcional hasta que la pantalla la mandara; `ModalCobroCC` y `ModalCobroCuenta` ya la mandan siempre. Sin clave (campo ausente o `null`), `POST /api/clientes/{id}/pagos` responde `400 datos_invalidos` «Falta la clave de la solicitud.» y no escribe nada. La exigencia está en la API HTTP; el servicio sigue aceptando `nil` para sus pruebas internas.

## Consecuencias
- Un cliente de la API (PWA de AND-1, script) tiene que mandar la clave: sin ella no cobra.
- La clave es por **cobro sin resolver**, no por apertura del modal: si se renovara al reabrir, el pago doble volvería. Las reglas están en `docs/tareas/historial/FRONTEND-PENDIENTE-2026-12.md`.
- Si el primer cobro ignoró el receptor porque estaba bajo el tope o no había comprobante, un reintento con otro receptor devuelve el primer cobro sin avisar.
- La columna no está en 7.2: propuesta 0040, pendiente del Dueño.

## Cómo se revierte
La columna queda sin uso si la pantalla deja de mandar la clave. La migración no se revierte (RF-74).
