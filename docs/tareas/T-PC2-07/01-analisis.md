# Análisis — T-PC2-07 Aprobación manual y pagos mixtos digitales

## Tarea (del plan)
> "Aprobar manualmente" (CU-01 Alternativo D), vínculo posterior del pago real sin duplicar, pagos mixtos con varios medios digitales.
> *Acepta:* un pago aprobado a mano y luego detectado queda como un solo `PAGO` con su ID externo; una venta QR + efectivo se confirma con dos pagos.

Marcas: ninguna.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-06 | Medios Efectivo, Transf. MP, QR MP, Tarjeta, Fiado y mixtos; 1 `PAGO` por medio | Mixtos integrados (QR/Transf./Point + otros) |
| RF-08 | QR estático y detección de transferencias con pago de uso único | Tramos parciales y vínculo posterior |
| RF-53 | Puerto `TerminalTarjeta` con MP Point (PC-2) y respaldo Manual | Tramos mixtos y aprobación manual / tardía |
| RF-77 | Cobros digitales en modo Manual como respaldo desde PC-2 | "Aprobar manualmente" sin bloquear caja |
| RF-80 / RN-23.3 | Cobros recibidos sin duplicar factura; si se aprobó a mano antes, queda `ARevisar` o se vincula | Vínculo `pago_id` / `id_externo` sin duplicar `PAGO` |
| RN-03, RN-12 | Conciliación MP y `UNIQUE` sobre `pago.id_externo` y `(cuenta, lote, cupon)` | Un solo `PAGO` al vincular el pago real |
| RN-04, RN-08 | Cada medio es un `PAGO` por su monto; recargo cuotas en línea `AJUSTE` | Mixto con varios digitales o tarjeta con recargo |
| RN-14 | `Consultar` obligatorio antes de pasar Point a Manual | Respaldo manual en Point y recuperación tardía |
| RN-15, RN-21 | Lector bloqueado en cobro; auditoría `COBRO_DIGITAL_MANUAL` / `COBRO_POINT_MANUAL` | Sin PIN extra en PC-2 (solo opera el Dueño) |
| RN-22 | Arqueo por medio/cuenta; cajón abre solo si hay tramo `EFECTIVO` | Mixto digital + efectivo abre cajón una vez |
| CU-01 (Alt. D) | Aprobación manual (`aprobado_manual=true`, sin `id_externo`) y vínculo posterior sin crear otro `PAGO` | QR, Transferencia y Point |
| 7.2, 7.4 | `PAGO`, `INTENTO_COBRO`, `COBRO_RECIBIDO.pago_id`; máquinas `Venta` e `IntentoCobro` | Respetar estados y solo agregado (`0007`, `0015`, `0016`) |

### Escenarios de la etapa en curso
- No hay escenarios Gherkin etiquetados `@PC-2` en `docs/analisis-funcional.md`. Se cubren los flujos de `CU-01` (Principal, Alt. A, B, C, D y Excepciones) en backend (con adaptadores falsos) y E2E de caja.

### Casos de prueba del criterio *Acepta*
- *Acepta 1* (`CU-01` Alt. D, `RN-12`, `RN-23.3`): pago aprobado a mano (`aprobado_manual=1`) y luego detectado en MP → queda **un solo `PAGO`** con su `id_externo` (`mp:<id>`), sin duplicar `outbox`.
- *Acepta 2* (`RF-06`, `RN-04`, `RN-22`): venta QR integrado + efectivo → confirmada con dos `PAGO`s (`QR` con `id_externo` + `EFECTIVO`) y apertura única de cajón.
- Relacionados PC-2: `CP-05`, `CP-06`, `CP-21`, `CP-22`, `CP-36`, `CP-39`.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64` (cero redondeo en cobros); idempotencia (`X-Idempotency-Key` y `external_reference` por intento); `UNIQUE` en `id_externo`; tablas de solo agregado (`pago`, `intento_cobro`, `cobro_recibido`, `outbox`); offline para aprobación manual; auditoría `RN-21`; controles gráficos visibles sin depender solo de atajos (ADR 0028); sin red real en `make test` (`POS_MP=falso`).

## Fuera de alcance (y quién lo hace)
- Facturación por pago digital en ventas mixtas (`CP-07`, `CP-35`, `HU-08`) y facturación automática de `COBRO_RECIBIDO` (`RF-81`) → etapa PC-3 (`T-PC3-04`, `T-PC3-11`).
- Pedido de PIN al Cajero en `COBRO_DIGITAL_MANUAL` (`RN-21`) → etapa PC-4 (`T-PC4-06`).
- Medición de 50 cobros QR seguidos y criterio de cierre PC-2 → `T-PC2-08`.
- Distinción en pantalla de `401/403` ("token rechazado") vs. "sin conexión" (anotado en ADR 0032) → tarea específica de salud de cuentas si se prioriza aparte.

## Dependencias
- **Ya hecho (`PC-1`, `T-PC2-02`..`06`, `T-PC2-09`):** `0007` (`pago_inmutable` habilita vincular `id_externo` desde `aprobado_manual=1`); `VincularPagoManualQR` para QR tardío (`seguidor_qr.go`); `CobrarTicket` con mixtos manuales; botón **Confirmar a mano** en `ModalCobro.svelte` y **Pasar a Manual** (`PasarCobroQRAManual`).
- **Pendiente de esta tarea:** quitar límite de cobro por el total en QR/Transferencia/Point (`errQRSoloPorTotal`, `errTransfSoloPorTotal`, `errPointSoloPorTotal`, `!enMixto` en `ModalCobro.svelte`, `len(tramos)==1` en `adaptador.go`) y extender el vínculo posterior sin duplicar a Transferencia y Point.
- **Deja listo para:** `T-PC2-08` (medición PC-2) y `T-PC3-04` (una Factura C por cada `PAGO` digital en ventas mixtas).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | ¿Cómo se orquestan los mixtos con medios integrados (ej. QR + Point o QR + Efectivo) en `7.4` (`Venta` `EnCurso`/`EsperandoPago` y `0015` un intento abierto)? | a) Secuencial tramo a tramo guardando tramos parciales ya cobrados (o usando intentos `Aprobado`) hasta completar el total y recién ahí confirmar `Venta` + `outbox`; b) Permitir solo 1 tramo integrado + N tramos manuales/efectivo declarados al inicio y confirmar todo al aprobar el integrado. | **a)** (cubre tanto `QR + Efectivo` como `QR + Point` / `Transf. + QR` que pide la tarea) | **sí** |
| 2 | ¿En un pago mixto se puede repetir el mismo medio digital con distinta cuenta (ej. QR cuenta A + QR cuenta B)? Hoy `ValidarCobroConCuentas` y `ValidarCobroVenta` prohíben repetir `Medio`. | a) Permitir repetir medio digital si difiere `cuenta_cobro_id`; b) Mantener 1 tramo por cada `MedioPago` distinto (`QR + Transf.`, `QR + Tarjeta`). | **a)** para digitales con distinta cuenta | **sí** |
| 3 | ¿"Aprobar manualmente" en `EsperaQR` / `EsperaPoint` sigue exigiendo falla/timeout/60s 429 (`SinConexion`), o debe estar siempre habilitado como en `EsperaTransferencia`? | a) Mantener `SinConexion` en espera (`ModalCobro` ya ofrece `Confirmar a mano` antes de abrir orden); b) Habilitarlo siempre en espera (cancelando orden previa). | **a)** (evita órdenes huérfanas en MP; respeta `CU-01` Excepciones) | no |
| 4 | Transferencia aprobada a mano que aparece luego en `payments/search` (`ADR 0032`, `RN-23.3`): ¿cuándo se vincula automático vs. cuándo va a `ARevisar`? | a) Si hay 1 `PAGO` `TRANSFERENCIA` `aprobado_manual=1` sin `id_externo` de igual monto/cuenta en ventana `RN-03`, vincular `id_externo` + `cobro_recibido.pago_id`; ante 0 o 2+ coincidencias dejar `COBRO_RECIBIDO` en `ARevisar`; b) Vincular solo si hubo `INTENTO_COBRO` previo pasado a Manual y el resto dejarlo `ARevisar`. | **a)** (cumple el *Acepta* y evita duplicados también si se confirmó a mano directo) | **sí** |
| 5 | Point pasado a Manual (`pasarPointAManual` hoy deja el intento en `Cancelado`, no en `Timeout` como QR): ¿se pasa a `Timeout` si no hubo respuesta para recuperar/vincular un pago tardío? | a) Dejar `Timeout` ante sin conexión/sin orden cerrada y vincular `id_externo` al `PAGO` `TARJETA` manual si luego aparece `processed`; b) Mantener `Cancelado` como hoy (`RN-14` pasa a manual completo). | **a)** (unifica criterio con QR y evita pagos tardíos sin rastro) | no |

## Riesgos
- **Doble cobro o pérdida de pago en mixto multi-digital:** si el 1.º tramo integrado (QR/Point) ya se cobró y el 2.º falla o el cajero cancela, la venta no puede descartar el dinero ya acreditado ni confirmar por menos del total; requiere permitir resolver el resto por otro medio (incluso Manual/Efectivo).
- **Inmutabilidad de `venta` e `intento_cobro`:** en `0007` y `0015` un `PAGO` exige `venta_id` y no se puede borrar; confirmar tramos parciales antes de cerrar la venta exige cuidar `ValidarCobroVenta` (`SUM(pagos) == total`), `Confirmada` única en `7.4` y devoluciones si se anula antes de cerrar.
- **Formato heterogéneo de `id_externo` (`ADR 0032`):** QR/Point usan `mp:PAY...` (Orders) y Transferencia/`COBRO_RECIBIDO` usan `mp:<int>` (`payments/search`); nunca comparar IDs de fuentes distintas sin prefijo/origen consistente.
