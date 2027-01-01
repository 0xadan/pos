# Datos: cobros e intentos

Los pagos, los cobros con Mercado Pago que pueden salir bien o mal, y las cuentas donde entra la plata. Leelo si
vas a sumar plata, consultar un pago o tocar un medio de cobro. Lo que debe un cliente está en
[Cuenta corriente](cuenta-corriente.md) y los pagos que llegan sin ticket, en
[Cobros recibidos](cobros-recibidos.md).

```mermaid
erDiagram
  cuenta_cobro ||--o{ intento_cobro : "se cobra en"
  cuenta_cobro ||--o{ intento_cobro_cc : "se cobra en"
  cuenta_cobro ||--o{ comision_cobro : "cobra de comisión"
  venta ||--o{ intento_cobro : prueba
  cliente ||--o{ intento_cobro_cc : "paga su deuda"
  intento_cobro |o--o| pago : "al confirmar la venta"
  intento_cobro_cc |o--o| pago : "aprobado crea"
  venta |o--o{ pago : "una de tres"
  movimiento_cc |o--o| pago : "una de tres"
  devolucion |o--o{ pago : "una de tres"
```

## Qué es cada tabla

- **`pago`** es plata que se movió. Nace cuando ya está confirmada. Tiene **exactamente un origen**: una venta,
  un cobro de cuenta (`movimiento_cc_id`) o una devolución, que siempre va en negativo. `FIADO` también es un
  medio: esa fila no es plata que entró. Lo inserta solo contabilidad, aunque lo pida otro módulo.
- **`intento_cobro`** es un cobro que se empezó, haya terminado bien o no: una orden de QR, un pedido a la
  terminal o una transferencia que se espera. Una venta puede tener varios. **El `pago` se crea al confirmar la
  venta, no al aprobarse el intento.** Uno `Aprobado` sin un pago que lo apunte puede ser cuatro cosas: una
  parte de un cobro mixto sin terminar; una parte que se devolvió (`devolucion_tramo`); un cobro que se pasó a
  mano, cuyo pago existe pero se reconoce por `id_externo` y no por `intento_cobro_id`; o plata que llegó cuando
  la venta ya no la esperaba y hay que devolver desde Mercado Pago.
- **`intento_cobro_cc`** es lo mismo para una deuda que se paga con QR o Point, sin venta. El enlace va al
  revés: `intento_cobro_cc.pago_id` apunta al pago. En una venta es `pago.intento_cobro_id` el que apunta al
  intento.
- **`espera_transferencia_cc`** es la espera de una transferencia en un cobro de cuenta. No es un intento y no
  crea el pago sola. Desde T-AND1-02 tiene `dispositivo_id` (migración 0135): `NULL` es de la PC; si la inició un celular,
  solo ese celular la confirma o cancela.
- **`pago_celular`** dice de qué celular es un cobro en efectivo o a mano anotado desde un celular (`pago_id` y
  `dispositivo_id`, migración 0135). El cobro por QR o transferencia no pasa por acá: su intento o su espera ya lo dicen.
  Solo de agregado, con disparadores.
- **`solicitud_celular`** guarda la clave de cada cambio de precio o alta que hace un celular (migración 0134), para que un
  corte no lo repita. También la del alta de producto hecha en la PC, pese al nombre. Solo de agregado.
- **`cuenta_cobro`** es una cuenta donde entra plata: una de Mercado Pago (`MP`) o una cargada a mano
  (`MANUAL`): una terminal, o una cuenta que recibe transferencias. Cada terminal a mano es una cuenta propia.
  La cuenta define con qué CUIT se factura.
- **`comision_cobro`** es la comisión que cargó el Dueño, con fecha de vigencia. Cambiarla agrega una fila, para
  que los informes viejos no cambien. **`comision_informada`** es la que Mercado Pago dijo que cobró en cada
  pago, tenga venta o no; se usa solo para comparar con la cargada.

## Cómo se corrige

- **Un pago de una venta** se corrige con una devolución, que agrega un pago negativo.
- **Un cobro de cuenta** se anula con una fila en `anulacion_cobro_cc`. El pago **no cambia**: sigue `APROBADO`.
- **Un intento** no se reabre. Si venció, se crea otro, con clave y referencia nuevas.
- Lo único que cambia en un pago es `id_externo` (el número del pago en Mercado Pago): pasa de vacío a un valor,
  una sola vez, cuando un pago anotado a mano se une con el que llegó.

## Índices únicos que son reglas

| Regla | Dónde |
| :--- | :--- |
| Un pago de afuera sirve para una sola venta | `pago.id_externo` |
| Un intento crea un solo pago | `pago.intento_cobro_id` |
| Repetir un cobro de cuenta no cobra dos veces | `clave_solicitud`, única dentro de `pago`, de `intento_cobro_cc` y de `espera_transferencia_cc`. Entre tablas lo controla solo el servicio: el QR, Point y la espera miran las tres; el cobro directo, `pago` e `intento_cobro_cc` |
| Un cupón no se carga dos veces | Trigger de alta de `pago`: cuenta, lote y cupón, sin contar los anulados |
| Una venta, y una cuenta, tienen un solo cobro abierto | Índices sobre los intentos en `Creado`, `EsperandoPago` o `Timeout` |
| Un usuario de Mercado Pago está en una sola cuenta activa | `cuenta_cobro.mp_user_id` |

El cobro abierto por cuenta vale **entre las dos tablas de intentos**. Un índice no puede mirar dos tablas, así
que lo controlan triggers. `Timeout` cuenta como abierto: no se sabe si se pagó.

## Trampas

- **`pago.estado` no dice si el pago vale.** Todos se guardan `APROBADO` y nadie lo cambia. Para saber si un
  cobro de cuenta sigue en pie hay que mirar `anulacion_cobro_cc`. Sumar solo `pago` cuenta de más.
- **La plata de una anulación va en el turno de la anulación**, que puede ser otro que el del pago. Ver
  `componentes` (`backend/internal/contabilidad/adaptadores/sqlite/movimientos.go`).
- **Buscar un pago de la caja obliga a mirar tres lugares: `pago.id_externo`, `intento_cobro` e
  `intento_cobro_cc`.** Si falta uno, un cobro propio parece un cobro sin ticket y se puede facturar dos veces.
  Se usan dos funciones, y hacen falta las dos: `PagoExternoUsado` busca por el número del pago, y
  `PagoDeIntentoCaja`, por la referencia o la orden. Una orden vencida que se pagó tarde no tiene el número
  guardado.
- **`intento_cobro_cc` aprobado no siempre tiene pago.** Queda en `tardio = PENDIENTE` si la plata llegó después
  de pasar el cobro a mano y no hay un cobro anotado con el que unirla, o si llegó sin ningún turno abierto.
  Sigue así hasta que alguien la anota o marca que la devolvió desde Mercado Pago (`DEVUELTO`, sin pago).
- **`id_externo` se guarda con prefijo**: `mp:` y el número (`IDExternoMP`). Buscar el número pelado no
  encuentra nada.
- **`monto_centavos` ya es neto.** El vuelto está en `vuelto_centavos` y no hay que restarlo: lo que entregó el
  cliente es la suma de los dos.
- El número del pago también está dentro de `intento_cobro.respuesta_json`, con un índice sobre esa expresión.
  Una consulta que la escriba distinto no usa el índice y recorre toda la tabla.
- `admite_tarjeta_manual` y `admite_point` vacíos no son «no»: quieren decir «igual que `admite_tarjeta`».
- Hay valores permitidos que nadie escribe: los otros estados de `pago`, `PAYWAY` (se sacó del alcance) y
  `POINT` como tipo de cuenta. `POINT` sí se usa como medio de un intento.
- El token de Mercado Pago está cifrado en la cuenta. No se copia a otra: el cifrado incluye el número de
  cuenta.

## Dónde se escribe

`pago`: `insertarPago` en `backend/internal/contabilidad/adaptadores/sqlite/clientes.go`. Intentos de venta y
cuentas: `backend/internal/pagos/adaptadores/sqlite/`. Intentos de deuda: `cobro_integrado.go`, en contabilidad.
