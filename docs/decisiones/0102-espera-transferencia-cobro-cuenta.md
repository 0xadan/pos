# 0102 — «Esperar transferencia» en el cobro de cuenta

- Estado: aceptada (2026-12-23, T-NUE-45)
- Contexto: el cobro de cuenta (`Alt+W`, ADR 0062) solo se anotaba a mano. La pantalla pide la misma detección automática de la caja (ADR 0032).

## Decisión
- Tabla propia `espera_transferencia_cc` (migración 0085), de solo agregado: `intento_cobro` exige una venta. Estados `EsperandoPago` → `Aprobado` o `Cancelado`. Una abierta por cliente, con `clave_solicitud` única que después es la del pago.
- Validaciones (deuda, saldo a favor, receptor y tope) al abrirla. La confirmación no las repite: la plata ya llegó. Si la deuda bajó mientras tanto, lo que sobra queda a favor (ADR 0097).
- Búsqueda: la de la caja (`GET /v1/payments/search`, monto exacto, ventana de RN-03), en una vuelta cada 2 s propia de contabilidad, a lo sumo una consulta por cuenta. Comparte con los otros pollers la espera ante 429 y el candado por cuenta (ADR 0031). Vencida la ventana más 30 s no consulta sola.
- Confirma el cajero, sin PIN (lo verificó Mercado Pago), en una transacción: movimiento, pago (`aprobado_manual = 0`, `id_externo = mp:<id>`, comisión), imputación, cobro recibido anotado, auditoría `COBRO_CC_TRANSFERENCIA` y pedido de factura. Un pago usado no se ofrece ni se acepta (índice único de `pago.id_externo`).
- No duplica la factura: si el cobro recibido ya se facturó, el cobro de cuenta no factura (RN-23.3). La transferencia a elegir de los ADR 0084 y 0085 no aplica: acá el ID del pago se conoce.
- Un cobro de cuenta anotado a mano cancela la espera abierta del cliente. Sin internet, el modo Manual sigue igual.

- 2026-12-25 (aprobado por el Dueño, I12): «Buscar de nuevo» busca desde que se abrió la espera (con los minutos previos de RN-03) hasta el momento en que se toca, con un tope de 12 h después de abrirla (`TopeBuscarDeNuevo`). La búsqueda automática no cambia: ventana de RN-03 más 30 s. Sigue confirmando el cajero. Para el cobro de cuenta reemplaza lo que el ADR 0032 decía de un pago tardío.
- 2026-12-25 (aprobado por el Dueño, I10): lo que llega se avisa aunque la ventana esté cerrada. Al cambiar las candidatas sale `esperas_cuenta_cambio` por `/ws`, sin datos; la caja relee `GET /api/clientes/transferencias` (esperas sin confirmar, con cliente, monto y si llegó; nunca quién pagó) y muestra un aviso que abre `Alt+W` en ese cliente. La vista previa del Cierre Z trae la misma lista en `esperas_cuenta`, tenga o no la cuenta «ver cobros». No traba el cierre ni cancela la espera. El aviso va después del de la impresora y el cajón, y se relee también al cobrar un ticket, que pudo usar esa transferencia.

## Consecuencias
- Con una venta y una deuda esperando en la misma cuenta, esa cuenta recibe hasta dos consultas cada 2 s; el 429 las frena a las dos.
- Si entre abrir y confirmar lo facturable pasara a exigir receptor, lo resuelve el control fiscal (el comprobante queda a la vista), no se rechaza el cobro.
