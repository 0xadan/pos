# 0146 — Una transferencia no confirma dos ventas

- Estado: aceptada (2026-12-30, por delegación del Dueño)
- Tareas: T-NUE-154 y T-NUE-155 (deudas). Reglas: RN-03, RN-12, RN-21, RN-23 (propuestas 0175 y 0176)

## Contexto

Un pago cargado a mano no tiene ID externo, así que el `UNIQUE` de `pago.id_externo` no evita que la misma transferencia
pague otra venta. Pasaba en tres órdenes: a mano y a mano, a mano y en la espera, en la espera y a mano.

## Decisión

1. **Se pregunta, no se bloquea.** Con un cobro parecido, `CobrarTicket` y `ConfirmarTransferencia` contestan 409
   `transferencia_repetida` con la lista. El pedido se repite con `transferencias_vistas`. Si apareció otro que no estaba en
   esa lista, se pregunta de nuevo.
2. **Parecido** es: misma cuenta, monto exacto y hasta `ticket_max_horas` (12 h) antes. Al confirmar una transferencia solo
   cuentan los pagos sin ID externo, porque los que tienen otro ID son otra plata. Al cargar a mano cuentan todos, y también
   las partes ya cobradas de una venta sin cerrar.
3. **El control corre en la transacción que cobra.** Antes se mira una vez más por fuera, para preguntar antes del PIN.
4. **Elige quien opera, sin PIN nuevo,** y queda `COBRO_OTRA_TRANSFERENCIA`. La excepción: si la transferencia es candidata
   de un pago que espera la elección del Dueño (ADR 0084), usarla en otra venta suelta esa factura, así que pide su PIN y
   guarda `autorizado_por`. Vale para cualquier cuenta y aunque no haya un cobro parecido.
5. **«Es otra» no saltea ninguna espera de factura** (ADR 0084, 0113 y 0114).
6. **El cobro de una deuda sigue las mismas reglas** (T-NUE-155), en `CobrarCuentaCorriente` y `ConfirmarEsperaCC`. La búsqueda es
   la misma, en `pagos`. Primero se mira la clave de la solicitud: repetir un cobro ya hecho lo devuelve, sin preguntar. La auditoría
   va sobre el pago de la deuda.

## Consecuencias

- Sin migración ni estados nuevos. La búsqueda recorre los pagos de esa cuenta: 50 a 80 ms con 240.000 pagos en la PC de
  desarrollo. Si en el local se nota, alcanza con un índice parcial por cuenta, monto y fecha.
- Una venta devuelta o una parte devuelta siguen contando: la transferencia existió. A lo sumo pregunta de más.
- En el celular, el PIN escrito para «Cargar a mano» queda en una variable mientras se contesta la pregunta. Se suelta al
  contestar, con Atrás o al cambiar de persona. No se guarda ni se loguea.
- **Límites:** no pregunta pasadas las 12 horas, en otra cuenta, ni con QR ni tarjeta a mano.
