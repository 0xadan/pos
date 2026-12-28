# 0139 — Cobro con QR o tarjeta que queda sin confirmar y se paga

- Estado: **aceptada** (2026-12-27, el Dueño tomó la recomendación B; **sin programar**: falta dibujar el aviso en el lienzo y comprobar la orden pagada)
- Tarea: T-NUE-153 (auditoría 2026-12-26, N-41; antes duda S1 de `INFORME_BACKEND.md` §4)
- Enmienda, si se aprueba: ADR 0030, ADR 0031 (punto 6, R2-1) y ADR 0128

## Para el Dueño

A veces se corta la conexión justo al cobrar con QR o con la terminal, y el POS no llega a saber si el cliente pagó.
Hoy avisa «revisá en Mercado Pago», cierra el cobro y no vuelve a preguntar nunca.
Si el cliente sí pagó, esa plata no queda anotada ni facturada; y si le cobrás de nuevo, puede pagar dos veces sin que el POS se entere.
Se propone que el POS siga preguntando solo, aunque se apague la PC, y te avise en la caja: «El cliente pagó $X».
Vas a poder juntarlo con el cobro que anotaste a mano, o devolverlo desde Mercado Pago; nunca se anota ni se factura solo.
Si no lo resolvés, queda en Cobros recibidos como «A revisar».

## Contexto

La orden puede llegar a Mercado Pago y perderse la respuesta. El cobro se cierra `Cancelado` con `COBRO_QR_SIN_CONFIRMAR` (`sinConfirmar`, `sinConfirmarCC`) y **no se vuelve a consultar**. Ese cierre alcanza a:

- QR de una venta y de una deuda;
- Point de una venta (`cerrarSinSaber`). Desde B-030 llega más seguido: un rechazo al reenviar ya no cierra como `Rechazado`, queda en `Timeout` y puede terminar así. El cobro de una deuda todavía no tiene Point;
- cobros **sin** orden conocida (se perdió la respuesta del alta) y también **con** `mp_order_id`: token rechazado (`cerrarSinToken`, `cerrarSinTokenCC`).

**Cobros recibidos tampoco lo muestra** (comprobado leyendo el código, sin prueba nueva). `consultarTramoCobros` saltea todo pago cuya `external_reference` u orden sea de un intento de caja (`PagoDeIntentoCaja`), **sin mirar el estado**, no lo guarda y avanza `ultima_consulta_en`. Después solo relee 5 minutos hacia atrás. Ejemplo: pago a las 10:02, intento cancelado a las 10:15: ese pago ya no se vuelve a leer.

## Opciones

| | Opción | A favor | En contra |
| :-- | :-- | :-- | :-- |
| A | Que Cobros recibidos deje de saltear los pagos de un intento cerrado sin confirmar | Cambio chico | **No alcanza:** el pago que entró antes del cierre ya se salteó y no se relee. Además, solo sirve en las cuentas con `ver_cobros` |
| B | **Seguir consultando** cada cobro cerrado sin confirmar y avisar si aparece pagado | Sirve en todas las cuentas y avisa sin que nadie mire | Pedidos nuevos, una tabla nueva y pantalla nueva |
| C | B, y además anotarlo solo | Nada que hacer a mano | La venta pudo cobrarse de otra forma y no admite un segundo pago |
| D | Seguir reenviando el alta con la misma clave hasta recuperar la orden | Usa lo que ya existe | No está probado qué contesta Mercado Pago pasado el vencimiento; un reenvío que cree una orden vieja la deja cargada en la caja o en la terminal |

Para que A funcionara habría que **guardar los pagos salteados** (o releer desde la creación del intento). Eso es parte del trabajo de B.

## Recomendación: B, avisando, con Cobros recibidos como último recurso

1. **Qué se sigue.** Todo cobro cerrado con `COBRO_QR_SIN_CONFIRMAR`, con o sin orden, QR o Point, de venta o de deuda. La transacción que lo cierra anota el seguimiento en una **tabla nueva** (migración), así persiste tras reiniciar.
2. **Cómo se consulta.** Con orden: `GET /v1/orders/{id}`. Sin orden: `GET /v1/payments/search` filtrado por `external_reference`. Nunca se crea ni se reenvía una orden.
3. **Qué pago vale.** El de esa referencia y además: mismo monto exacto, fecha entre la creación del intento y su vencimiento (más el margen) y cobrador igual al de la cuenta. Hace falta porque al restaurar una copia se repiten las referencias `venta-{id}-{n}` y `cuenta-{id}`.
4. **Hasta cuándo y con qué ritmo.** A 1, 5 y 30 minutos del cierre y después cada 2 horas, hasta 24 horas, por el candado de la cuenta y con la misma espera ante 429. El plazo **no se da por cumplido sin al menos una consulta contestada**: sin conexión o con el token rechazado, queda pendiente.
5. **Si aparece pagado: avisar, nunca anotar solo.** El intento sigue `Cancelado` (es final) y **no hay estados nuevos** ni cambia el diagrama 7.4. Se reusan las salidas de ADR 0030:
   - venta sin cobrar todavía (D6): «El cliente ya pagó $X, no le cobres de otra forma»; se cobra a mano por la misma cuenta y se unen;
   - ya se anotó a mano por la misma cuenta, medio y monto (D1): se unen 1 a 1 (en una venta o en una deuda);
   - si no coincide, o la venta se cobró de otra forma: «Devolvelo desde Mercado Pago», queda hasta «Entendido». Una venta confirmada no admite otro `PAGO`.
6. **Dónde queda el pago (RN-12).** El intento final no admite cambios en `respuesta_json`, así que el id externo se guarda en la tabla nueva, una sola vez. Al unirlo pasa a `pago.id_externo`, que ya cuenta. Si se resuelve como «devuelto», `PagoExternoUsado` tiene que mirar también esa tabla.
7. **Último recurso.** Si al cumplirse el plazo hay un pago encontrado sin resolver, el seguimiento **lo inserta él** en `cobro_recibido` como «A revisar», con un motivo nuevo que **nunca se factura solo**, ni en el Cierre Z ni después. No depende de que el poller lo vuelva a leer.

## Qué cambia en las reglas

- **`CLAUDE.md`, Red:** suma este uso de `GET /v1/payments/search` y de `GET /v1/orders/{id}`, con su ritmo.
- **`CLAUDE.md`, Idempotencia:** no cambia. Es consultar, no reintentar.
- **ADR 0030:** el cierre sin confirmar deja de ser el final del seguimiento; D6 y D1 se aplican también a estos pagos.
- **ADR 0031, punto 6:** dice que pasado `vence_en + 30 s` «no puede entrar un pago nuevo». Es cierto para un pago **nuevo**, pero no contempla el hecho **antes** de vencer y que nadie llegó a ver.
- **ADR 0128:** el mismo seguimiento para las deudas, y «ese pago nunca entra en Cobros recibidos» pasa a tener la excepción del punto 7.
- El aviso, sus botones y el motivo nuevo son pantalla: hay que dibujarlos en el lienzo antes de programarlos.

## Por comprobar antes de programar

- Que `payments/search` acepte filtrar por `external_reference` y que el pago de una orden de QR y de Point la traiga.
- Cómo se ve en «Cobros recibidos» un cobro de una cuenta con `ver_cobros` apagado (punto 7).
- Qué pasa si se quiere quitar Mercado Pago o dar de baja la cuenta con un seguimiento pendiente.

## Comprobado el 2026-12-27 (documentación y sandbox)

Con la documentación oficial y con el vendedor de prueba de la aplicación de QR (sandbox, órdenes `ORDTST…`, sucursal y caja de prueba `CAJAPRUEBA0139`; sin credenciales reales ni pagos reales):

- **`GET /v1/orders/{id}`** está documentado para QR y Point. Se decide por `status`: `processed` (pagada), `expired`, `canceled`, `refunded`; en Point una devolución parcial es `processed` / `partially_refunded`. El id del pago es `transactions.payments[].reference_id` (no `payments[].id`, que es `PAY…`) y lo pagado, `paid_amount`. Sirve hasta 3 meses después de creada la orden.
- **`GET /v1/orders?begin_date=…&end_date=…&external_reference=…` devuelve las órdenes de QR** (probado: 200 con la orden `created` y con la `expired`, con su `id`, estado y transacciones; `data` vacío si la referencia no existe). Las dos fechas son obligatorias (sin ellas, 400 `missing_required_params`) y el intervalo admite hasta 30 días. La documentación lo publica solo para pagos online; para QR funciona en el sandbox. **Es el camino para los cobros sin orden conocida**, en lugar de `payments/search`.
- **`GET /v1/payments/search?external_reference=…`** acepta el filtro, pero nada documenta que el pago de una orden traiga la referencia de la orden, y la guía de Point pide no usar la API de pagos para los cobros hechos con Orders. No se usa para este seguimiento.
- Una orden de 30 s pasa sola a `expired` / `expired`.

**El punto 2 de la recomendación cambia:** sin orden conocida se busca la orden con `GET /v1/orders` por `external_reference` (ventana desde la creación del intento hasta su vencimiento más el margen) y, encontrada, se sigue con `GET /v1/orders/{id}`.

**Sigue sin comprobar:**

- La orden **pagada**: qué trae `reference_id` y `paid_amount`, y si ese `reference_id` es el `id` que usa `payments/search` (hace falta para RN-12). El simulador del conector rechaza aprobar una orden de QR; hay que pagarla con el comprador de prueba desde la app de Mercado Pago, o con un pago real chico.
- **Point:** la búsqueda por referencia no se probó (no hay terminal de prueba).
- En el sandbox, cancelar una orden de QR después de crear otra en la misma caja dio 400 `in_store_order_delete_error` y la primera siguió `created`. No se sabe si pasa igual en producción.

## Preguntas para el Dueño

1. ¿Va B, o queda como hoy (solo el aviso «revisá en Mercado Pago»)?
2. ¿Alcanza con seguir 24 horas?
