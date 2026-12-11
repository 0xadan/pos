# 0035 — Pagos mixtos digitales, aprobación manual y vínculo con el pago real

- Estado: aceptada (2026-12-11). Extiende ADR 0024, ADR 0030, ADR 0031, ADR 0032, ADR 0033 y ADR 0034 para cobros en tramos y para el vínculo entre un pago aprobado a mano y el pago real de Mercado Pago.
- Tarea: T-PC2-07
- Requisitos: RF-06, RF-08, RF-53, RF-77, RF-80, RN-03, RN-04, RN-08, RN-12, RN-14, RN-21, RN-23 (puntos 1 y 3), CU-01 (Alt. B, D), CP-05, CP-06, CP-21, CP-22, CP-36, CP-37, CP-39, 7.4

## Contexto
Hasta `T-PC2-06` la caja cobraba una venta con un solo medio. Con QR, transferencia o tarjeta Point integrados, el cobro del total quedaba en un único intento, y si Mercado Pago no respondía la salida era cargar el total a mano (`Pasar a Manual`). Faltaban tres cosas que el documento maestro pide:

- **Mixtos (RF-06, RN-04):** un cliente puede pagar parte con QR, parte con transferencia o tarjeta, y el resto en efectivo. Cada pago digital genera su propia factura (RN-04), y la venta no puede quedar confirmada hasta cubrir el total.
- **Aprobación manual (CU-01 Alt. D):** cuando el pago se aprueba a mano y después el sistema recibe el pago real de Mercado Pago (transferencia, QR o Point), no puede quedar un segundo `PAGO` por el mismo dinero (RN-12) ni un cobro recibido suelto que parezca una venta sin cobrar (RN-23).
- **Estados y bloqueos (7.4):** una venta con una parte ya cobrada no puede cancelarse ni editarse sin dejar dinero sin registrar, y un cobro pasado a mano que todavía puede llegar a confirmarse en Mercado Pago tiene que bloquear la venta hasta resolverse.

Los requisitos de fondo ya los fija el documento maestro (RN-04, RN-12, RN-14, RN-23). Lo que hay que decidir es el orden de los tramos, el criterio para vincular, dónde se decide cada caso y qué pasa con el estado de la venta.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Mixtos integrados | Secuencial: cada tramo integrado se cobra por separado; la venta queda en `EsperandoPago` y se confirma una sola vez, con todos los `PAGO` y un único `VentaConfirmada` en outbox | Confirmar cada tramo como venta aparte o abrir varios intentos en paralelo | Una sola confirmación mantiene el total exacto (RN-04) y evita una venta a medio cobrar confirmada |
| Cantidad y repetición | Hasta 5 tramos (`MaxTramosCobro`). Un medio digital se repite solo con otra `cuenta_cobro_id`; `EFECTIVO` y `FIADO` no se repiten; nunca se repite el mismo `(medio, cuenta)` | Sin límite, o repetir el mismo medio con la misma cuenta | El límite acota la carga en caja; repetir la cuenta confunde el vínculo de la transferencia y el de los pagos |
| Recargo de tarjeta por tramo | Manual: cada tramo suma su recargo (acumulado); Point: atómico e idempotente, el `AJUSTE` se guarda en `respuesta_json` y se persiste solo al confirmar `processed` | Un recargo global sobre el total o insertar el `AJUSTE` al iniciar el cobro | Cada `PAGO` lleva su recargo (RN-08) y un cobro que se cancela o pasa a mano no deja ajustes huérfanos (ADR 0034) |
| Point pasado a Manual | Queda en `Timeout` con `pasado_manual = true`; el cierre cancela y consulta la orden en la primera vuelta del poller | Cancelar al pasar a Manual sin consultar | Si la orden ya se cobró, cancelar sin consultar puede dejar un pago real sin registrar (RN-14) |
| Decisión D6 / vínculo / D1 | Se decide dentro de la transacción de la venta: D6 si el monto coincide con un tramo, vínculo 1:1 si hay un pago manual sin `id_externo`, D1 (pago tardío auditado) en otro caso, también con la venta `Cancelada` | Decidir en un paso aparte o solo desde el poller | Evita una ventana en la que un `processed` queda sin registrar o dos caminos cambian la misma venta |
| Criterio de vínculo | 1:1 en los dos sentidos: un `PAGO` manual se vincula con un cobro recibido, y un cobro recibido con un `PAGO` manual. Ventana anclada al inicio del cobro (`InicioCobro − Antes` hasta `pago.created_at + Despues`) | Vincular por primero que llegue, o solo en un sentido | Con dos candidatos la caja no elige por su cuenta; el caso ambiguo queda visible en `ARevisar` |
| Competidor `ARevisar` | Un cobro `ARevisar` sin `pago_id` del mismo monto y ventana cuenta como competidor (da ambigüedad) pero no se vincula | Ignorarlo en el conteo | Un cobro que ya espera revisión por otra causa no debe taparse con un vínculo automático |
| RN-23.3 con 1 candidato | `pago.id_externo` + `cobro_recibido.pago_id` y el cobro queda `ARevisar`, visible como «A revisar · vinculado a la venta N» | Dejar el cobro en `Recibido` o esconderlo | Confirmado por el Dueño delegado (2026-12-11). El cobro sigue a la vista, sin sonido, y no se factura |
| Transferencia integrada con `COBRO_RECIBIDO` previo | Se anota `cobro_recibido.pago_id` sin cambiar el estado (queda `Recibido`) | Cambiar el estado a `ARevisar` | El cobro ya fue visto; el vínculo es solo un enlace a la venta |
| Aislamiento de errores | `SAVEPOINT` por vínculo (`vinculo_cobro`, `vinculo_pasado`): si un vínculo falla, se revierte solo ese vínculo y la venta queda cobrada | Dejar que un vínculo fallido revierta la transacción de la venta | Un vínculo no puede dejar sin confirmar una venta ya cobrada |
| Esquema | Sin migración nueva: se reutilizan `pago.id_externo`, `cobro_recibido.pago_id` (`0016`) y `respuesta_json` del intento (`pasado_manual`) | Migración con columna nueva para el estado de vínculo | Las tablas siguen siendo de solo agregado y el vínculo se apoya en columnas ya existentes |

## Decisión
Elegimos la **opción A** en todos los puntos. Concretamente:

1. **Mixtos (`pos/servicio/cobro_parcial.go`, `pos/dominio/cobro.go`):** el primer tramo integrado pasa la venta de `EnCurso` a `EsperandoPago`. Cada tramo aprobado deja su intento en `Aprobado`, con su `id_externo`, `pago_id` y datos de tarjeta en `respuesta_json`. Mientras la suma sea menor al total, la venta queda en `EsperandoPago` y no se confirma. Con la suma exacta, `CobrarTicket` guarda en una sola transacción todos los `PAGO` (cada integrado con `aprobado_manual = 0`), confirma la venta y publica **un solo** `VentaConfirmada`. Solo se abre el cajón si hay `EFECTIVO`. `ValidarCobroRestante` exige `EsperandoPago`, descuenta los tramos previos que no están `PasadoManual` y rechaza un restante menor o igual a cero.
2. **Tramos:** hasta 5 por venta (`MaxTramosCobro`), con `ValidarCobroVenta` (contabilidad) aplicando la misma regla. Repetir `(medio, cuenta)` falla con `DatosInvalidos`; `EFECTIVO` y `FIADO` no se repiten. Un tramo `QR` o `TRANSFERENCIA` a otra cuenta es válido.
3. **Recargo de tarjeta:** cada tramo de tarjeta manual suma su recargo al `PAGO` que le corresponde, y el `AJUSTE` de la venta es la suma exacta. Point guarda `{cuotas, recargo_pb, recargo_centavos}` en `respuesta_json` al iniciar y persiste el `AJUSTE` solo al `processed`, en la misma transacción que confirma (`cobradoPoint`). Un `processed` repetido no duplica el `AJUSTE`.
4. **Pasado a Manual (`pasado_manual`):** en QR y Point, el intento pasa a `Timeout` con `respuesta_json.pasado_manual = true` y la caja lo muestra como «cobro pasado a mano». El cierre (cancelar y consultar la orden) corre en la primera vuelta del poller de la cuenta. Un `processed` que llegue por esa vía entra por la misma rama que el resto (D6, vínculo o D1), nunca directo a `Cancelado` (RN-14).
5. **D6 / vínculo / D1 (`resolverPago`):** se decide en la transacción de la venta, con los `PAGO` ya guardados. D6 si el monto coincide con un tramo `Aprobado` o pasado a mano. Vínculo si hay un `PAGO` manual de la cuenta sin `id_externo` que cumple el criterio. D1 (pago tardío, auditado en la misma transacción, RN-21) en cualquier otro caso, incluida una venta `Cancelada`. Un `PAGO` cuyo `id_externo` ya está en otro `PAGO` no se vincula (RN-12).
6. **Criterio 1:1 (`pagos/dominio/cobro_recibido.go`, `EmparejarTransferenciaManual`):** solo se vinculan cobros `Recibido` sin `pago_id`, de tipo `TRANSFERENCIA_CVU` o `ENVIO_MP`, con el mismo monto y cuenta, dentro de la ventana. Se vincula un par solo si el pago tiene un único candidato y el cobro es el único candidato de ese pago. Si hay más de uno, ese pago no se vincula y los cobros `Recibido` que quedan sin par pasan a `ARevisar`. Los candidatos son solo `PAGO` de venta, no cuenta corriente ni devoluciones. La ventana es `cobro.fecha ≥ InicioCobro − Antes` y `cobro.fecha ≤ pago.created_at + Despues`; `InicioCobro` es el primer intento de la venta (o el propio pago si no hubo).
7. **RN-23.3 con un candidato:** el par queda vinculado (`pago.id_externo` y `cobro_recibido.pago_id`) y el cobro pasa a `ARevisar`, visible como «A revisar · vinculado a la venta N», sin sonido de cobro sin venta.
8. **Transferencia integrada con cobro previo:** `AnotarCobroRecibidoIntegrado` escribe `pago_id` en el cobro de igual `id_externo` sin cambiar su estado (queda `Recibido`), y el cobro no aparece como candidato de otra venta.
9. **Bloqueos (`pos/dominio/errores.go`):**
   - `cobro_parcial`: con un tramo cobrado la venta no se edita ni se cancela. Ofrece cobrar el resto.
   - `pago_sin_cerrar`: F11, Supr, pausa o edición bloqueados si el `Timeout` ya guardó un `processed`.
   - `intento_sin_resolver`: un cobro pasado a mano bloquea la venta y la cuenta hasta resolverse.
   - Cierre Z (`contabilidad`): muestra el mismo mensaje de bloqueo y no lo cuenta como `ticket_en_curso`.
10. **Respaldo en espera:** `SinConexion` se mantiene en `EsperaQR` y `EsperaPoint`, y `ModalCobro` ofrece «Confirmar a mano» antes de abrir la orden.

## Consecuencias
- Sin migración SQL, sin dependencias nuevas y sin estados nuevos en la máquina de venta, intento ni cobro recibido. `config/atajos.json` y la ayuda `H` no cambian.
- Un mixto a medias deja la venta en `EsperandoPago`. Si la caja se cierra, la venta queda en esa espera y se retoma con `GET /api/caja/ticket` (`pagos_parciales`, `restante_centavos`, `cobro_abierto`), sin depender del WS.
- Los vínculos son automáticos solo con criterio 1:1. Los casos ambiguos no se resuelven solos: quedan en `ARevisar` y son visibles para el Dueño.
- **Nota para T-PC3-11 (obligatoria):** la facturación automática y la manual (`→ AFacturar`) deben excluir todo cobro con `pago_id` no nulo. Un cobro vinculado puede estar en `ARevisar`, pero ya tiene una venta a la que pertenece; `NoEsVenta` queda permitido.
- **Nota sobre RN-03 (aceptada):** el tope `pago.created_at + Despues` es una lectura amplia de RN-03. Se acepta porque el resultado queda siempre en `ARevisar` y visible, así que no hay facturación ni cierre automático sobre él.
- **Dependencia de `ver_cobros` (ADR 0033):** el vínculo de una transferencia manual depende de que la cuenta tenga `ver_cobros` activo, porque el cobro recibido solo entra en la tabla si el poller de cobros lo consulta.
- **Índices (a medir en T-PC2-08):** las consultas `cobrosSinVinculo`, `pagosPendientes` e `PagoExternoUsado` leen sin índice sobre `intento_cobro.respuesta_json` (`pasado_manual`) y sobre `cobro_recibido`. Un índice de expresión exige migración: se decide con medición, no ahora.
- Cambios en `CLAUDE.md`: ninguno. La decisión no cambia stack, reglas ni red (el poller y los límites ya están en ADR 0031 a 0034).

## Cómo se revierte
- En operación: no hay bandera para apagar los mixtos. Un intento abierto se cancela con `Esc` o se pasa a Manual, como antes de esta tarea.
- En código: revertir el commit de T-PC2-07 (no hay migración que deshacer). Los datos ya escritos (`pasado_manual`, `pago_id`, `ARevisar`) quedan en las tablas de solo agregado; la versión anterior no los lee como tramos.

> Nota (T-PC2-08): deuda de índices cerrada por ADR 0036 (migración 0017).
