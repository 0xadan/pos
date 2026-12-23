# Propuesta 0072 — Transferencia hecha bastante antes de cobrar

- Estado: aprobada la opción 1, «Preguntar» (2026-12-23, el Dueño delegó la decisión en el agente); programada en el ADR 0085, solo para los cobros de cuenta: en una venta frenaría casi todas las facturas de montos repetidos
- Detectada en: auditoría del backend, revisión de la tanda 12 (`docs/auditorias/2026-12-22-backend.md`)
- Sección del documento maestro: RN-03 y RN-23.3

## Motivo

Un cobro por transferencia confirmado a mano se une al cobro recibido de Mercado Pago solo si están cerca en el tiempo (la ventana de RN-03: 3 minutos antes). Si un cliente transfiere a la mañana para pagar su cuenta y se anota a la tarde con `Alt+W`, el sistema no los relaciona. Con la facturación automática de cobros recibidos prendida en esa cuenta salen dos facturas por la misma plata.

Pasa sobre todo con la cuenta corriente; en una venta común el cliente transfiere delante de la caja.

## Opciones

1. **Preguntar (recomendada).** Al confirmar a mano, si hay cobros recibidos sin usar de ese monto exacto y esa cuenta en los últimos 7 días, se listan y se elige uno o «Ninguno de estos». Usa la misma idea que la propuesta 0071.
2. **Agrandar la ventana** solo para `Alt+W`. Es más simple, pero puede unir solo dos pagos distintos del mismo monto.
3. **Dejarlo así** y no prender la facturación automática en las cuentas donde se cobran deudas.

## Hasta que esté programada

No prender la facturación automática de cobros recibidos en una cuenta que también recibe pagos de cuenta corriente, o elegir el cobro recibido en la caja en vez de confirmar a mano.
