# 0084 — Correcciones de la auditoría: cobros sin confirmar y devoluciones

- Estado: aceptada (2026-12-23; el Dueño aprobó las tandas y decidió D2, D3 y D4)
- Origen: `docs/auditorias/2026-12-22-backend.md`; sigue al ADR 0083
- Requisitos: RN-03, RN-08, RN-12, RF-07, RF-08, RF-24, RF-33, RF-35, RF-53, RF-77; completa los ADR 0030, 0031, 0034 y 0062

## 1. Cobros QR y con terminal que no se pueden confirmar
- **Terminal sin respuesta** (`Timeout`) y sin orden conocida: pasados `vence_en` + margen se cierra `Cancelado` con la auditoría y el aviso de «cobro sin confirmar», igual que el QR. Antes decía «El cobro venció.» y nadie avisaba que podía estar cobrado.
- **Token rechazado (401/403)**: la cuenta no se consulta más, pero sus cobros vencidos se cierran igual, sin salir a la red y con ese mismo aviso. Antes quedaban abiertos y no dejaban cerrar el turno.
- **Token ilegible** (la clave de datos cambió): se avisa antes de abrir el cobro (`ErrTokenIlegible`), no después.
- Abrir un cobro QR o Point durante la espera ante 429 da `mp_limite`, como ya hacía la transferencia (ADR 0031).

## 2. De qué cuenta sale una devolución
Una venta puede tener el mismo medio en dos cuentas. Cada tramo digital de la devolución se descuenta así:
1. de la cuenta del pago cuya factura se eligió;
2. si no se eligió factura, de los pagos con ese medio en el orden en que se cobraron, hasta lo que le queda a cada cuenta (un tramo «sin nota de crédito» empieza por los pagos sin factura).

Puede quedar más de un `PAGO` negativo por tramo; la suma es siempre el monto del tramo. Las devoluciones ya guardadas no se tocan.

## 3. Venta con todos los productos a $0
El recargo o ajuste global no tiene con qué repartirse: va entero al primer producto. `dinero.Prorratear` sigue rechazando pesos en cero.

## 4. Una devolución repetida no devuelve dos veces
Mismo criterio que el cobro de cuenta (ADR 0062), para la devolución de una venta y la de una seña o envase sin ticket:
- `devolucion.clave_solicitud` (migración 0067): de 1 a 100 caracteres ASCII visibles, única, sin cambios después del alta. NULL en las anteriores.
- **Obligatoria en la API**: sin ella, 400 «Falta la clave de la solicitud.». El servicio acepta `nil` para sus pruebas.
- Mismos datos: `200` con la primera devolución, `repetida: true` y `abrir_cajon: false`; no escribe nada. Se comparan venta, motivo, total o parcial, ítems y, si se eligieron, los montos por medio. La factura elegida para la Nota de Crédito no se compara.
- Otros datos: `409 clave_repetida`. Un pedido rechazado no gasta la clave. El PIN se pide también al repetir.
- La pantalla guarda una clave por venta (y una para señas y envases) hasta tener respuesta, aunque se cierre la ventana. Si la respuesta es «repetida», lo dice y la próxima lleva otra clave. Al reiniciar la aplicación se pierde.
- Texto del documento maestro: propuesta 0070.
