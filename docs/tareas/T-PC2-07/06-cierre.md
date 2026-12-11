# Cierre — T-PC2-07 Aprobación manual y pagos mixtos digitales

## Qué se hizo
- Cobros en tramos (QR, transferencia, Point, efectivo, fiado o Manual), hasta 5 por venta; un medio digital se repite solo con otra cuenta. La venta se confirma una sola vez, con todos los `PAGO` y un evento de outbox. Recargo de tarjeta por tramo.
- Pasado a Manual en QR y Point: queda en `Timeout` con `pasado_manual`; el cierre resuelve por D6, vínculo 1:1 o D1 (auditado). Point cancela y consulta en la primera vuelta del poller.
- Vínculo de transferencia aprobada a mano con el cobro recibido (RN-23.3, un candidato → `ARevisar` visible); bloqueos `cobro_parcial`, `pago_sin_cerrar`, `intento_sin_resolver` y mensaje en Cierre Z.
- ADR 0035, CHANGELOG, `03-implementacion.md` corregido; skills y roles alineados y adaptadores regenerados. Sin migración SQL ni dependencias nuevas; `CLAUDE.md`, el maestro y el plan sin cambios.

## Qué quedó fuera
- Facturación automática y manual de cobros con `pago_id`: T-PC3-11 debe rechazar `→ AFacturar` si `pago_id` no es nulo (`NoEsVenta` sí).
- Índices para `respuesta_json` y consultas de cobros recibidos: se miden en T-PC2-08 (un índice de expresión exige migración).
- PIN del Cajero en `COBRO_DIGITAL_MANUAL` (T-PC4-06); prueba con credenciales reales de Mercado Pago (opcional, fuera de `make test`).

## Entrada de CHANGELOG
```markdown
- T-PC2-07: pagos mixtos y aprobación manual (cobros en partes con QR, transferencia y Point; vínculo automático de la transferencia aprobada a mano; «A revisar · vinculado a la venta N»; Point pasado a Manual libera la terminal).
```

## Mensaje de commit propuesto
```text
T-PC2-07: aprobación manual y pagos mixtos digitales

Cobros en hasta 5 tramos con QR, transferencia y Point; repetir un medio
digital con otra cuenta; pasado a Manual con vínculo 1:1 a cobros recibidos
(RN-23.3) y bloqueo de venta con parte cobrada. ADR 0035. Sin migración SQL.

Co-Authored-By: Claude Fable 5.2 <noreply@anthropic.com>
```

## Evidencia (de 05-verificacion.md, HEAD ab32afc)
- `make test`: Go 58 paquetes ok, 0 FAIL (más 13 pruebas de scripts); Vitest 50 archivos, 1660 pruebas, 0 fallas (~57 s). `make lint`: 0 errores, 0 avisos.
- `make test-e2e`: 172 passed, 0 failed (11 min 27 s).
- Guardarraíles: 72 archivos, 0 errores. Trazabilidad CU-01: cubierto (20 archivos).
- Revisión: ronda 1 con 1 BLOQUEANTE y 8 IMPORTANTES, todos resueltos; ronda 2 sin BLOQUEANTE ni IMPORTANTE abiertos. Mutaciones de riesgo alto: 9 de 9 muertas.

## Cómo probar el Acepta a mano (`make dev`, `POS_MP=falso`)
Preparación: `make frontend-deps` (una vez) y `make dev`; abrir `http://127.0.0.1:5173/`.
1. **Acepta 1 (vínculo):** venta por $X con transferencia al CVU, **Pasar a Manual** y cobrar. Después, en Cobros recibidos, el cobro de $X. Hay 1 solo pago y el cobro dice «A revisar · vinculado a la venta N», sin sonido. Con `POS_MP=falso` no verifiqué cómo llega la detección; si no se puede, usar el backend sin `POS_MP` con una cuenta de prueba (T-PC2-02).
2. **Acepta 2 (QR + efectivo):** venta por $X, QR por un monto menor, **Confirmar a mano** si hace falta, recargar (F5). Cobrar habilitado por el restante; efectivo por el resto. Dos pagos (QR y EFECTIVO) y el cajón abre una sola vez.
3. **Offline:** cortar la red y repetir el paso 2 con Efectivo y Manual. La venta cierra sin trabarse y el cajón abre una vez.
4. **Lector:** con el modal de cobro abierto, pasar un código. Se ignora con sonido de error y el ticket no cambia.

## Pendientes anotados (menores de 04-revision.md, sin cambio)
- Ronda 1: #13 cobro con `cubierto > total` (casi inalcanzable, la edición está bloqueada); #14 consultas sin índice (T-PC2-08); #15 textos de bloqueo largos (el Dueño puede acortarlos); #16 Quitar/Sumar fuera del `Tab`; #17 Pasar a Manual en QR no audita el pase (el cierre sí, `COBRO_DIGITAL_MANUAL`).
- Ronda 2: el `AJUSTE` describe las cuotas del primer tramo cuando hay dos tarjetas; un vínculo fallido solo deja aviso en el log; `cancelarYConsultarPoint` sin tope de reintentos (acotado por el 429); rótulos `text-xs` restantes en `ModalCobro`; guardas defensivas sin prueba propia.

## Pasos [Persona]: (ninguno obligatorio; la prueba real de Mercado Pago es opcional)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
