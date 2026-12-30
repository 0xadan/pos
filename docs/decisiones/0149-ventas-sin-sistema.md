# 0149 — Ventas sin sistema: se pasan en lote, con clave por venta, y lo digital espera su cobro

- Estado: aceptada (2026-12-30, por delegación del Dueño, `docs/tareas/DELEGADO-20261230.md`)
- Tarea: T-AND2-04
- Requisitos: RF-95, RN-28, RN-23.7, CP-109 a CP-112, CP-118, CP-120 a CP-123

## Contexto

Con un corte de luz se vende desde el celular con la copia de precios (ADR 0148). Al volver el sistema esas ventas tienen que
entrar una sola vez, con lo que se cobró, y sin facturar dos veces un pago que Mercado Pago también informa.

## Opciones

| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Rearmar cada venta en la caja con el camino de siempre | Reusa todo | Recalcula precios y ofertas: contra RN-28.1 |
| B. Un camino propio que guarda la venta ya confirmada | Entra tal como se cobró | Hay que controlar aparte que las cuentas cierren |
| C. Un estado fiscal nuevo «esperando cobro» | Explícito | Cambia una máquina de estados; ya existe `transferencia_a_elegir` |

## Decisión

Opción B, con la espera que ya existe en lugar de C.

1. **Una clave por venta** (`venta.clave_contingencia`, única) y la huella de lo vendido. Repetida igual: `ya_pasada`. Con otros
   datos: se rechaza.
2. **El lote va en una transacción, con un savepoint por venta.** Un dato que no cierra rechaza solo esa venta, que queda en el
   celular. Un error de la base aborta todo.
3. **La venta ocurre a su hora** (`fecha_hora`) y entra al turno abierto (`created_at`). El fiado lleva esa fecha y entra aunque el
   cliente esté dado de baja: la mercadería ya salió.
4. **Todo pago digital queda en `transferencia_a_elegir`**, salvo la tarjeta de una cuenta que no mira sus cobros, que se factura
   al pasar (RN-28.6). Esa espera no se suelta sola aunque no haya candidatos.
5. **Se une solo** si hay un único cobro posible de esa cuenta y monto, desde la hora de la venta y hasta 12 h después, y nadie más
   lo disputa: otra venta (pasada o en otro celular), otro pago a mano de la caja, un cobro abierto de una deuda o un ticket sin
   cobrar. Para elegir a mano se mira también 12 h antes. Si quien pasa dice «Ninguno de estos», o había varios y no eligió, ese pago
   no se une más solo (`pago_sin_union`): lo decide el Dueño. Lo elegido queda en la auditoría (`TRANSFERENCIA_ELEGIDA`).
6. **El Cierre Z no factura** un cobro cerca (12 h) de una venta de esa cuenta que espera o sigue en un celular, ni uno del mismo
   monto que una venta que espera, de cualquier cuenta, a 7 días (motivo `venta_sin_sistema`). Una ya resuelta, o la tarjeta anotada en
   la terminal equivocada, la frena `pago_anotado`.
7. **`ventas_en_celular` no es un registro**: cada aviso pisa al anterior. Lo identifica la app, no el dispositivo, para que volver a
   vincular el celular no cuente dos veces lo mismo.
8. **El efectivo ya contado** se calcula solo con los cierres anteriores a pasar la venta: reimprimir un Z viejo no cambia.

9. **Desde el tope de RN-09** un pago digital no entra sin el cliente identificado: después no habría cómo facturarlo. Un rubro que el
   CUIT no factura avisa y se audita (`RUBRO_CONFIRMADO`), sin frenar: ya se cobró.
10. **Sin sistema, la tarjeta va en 1 cuota**: el recargo por cuotas (RF-53) lo calcula la caja.
11. **Las marcadas por error** viajan con su clave (`venta_contingencia_anulada`): se auditan una vez y el celular borra solo las que la
   caja confirmó.

## Consecuencias

- El esperado del turno sube con el efectivo pasado aunque ya se haya contado antes (RN-22 no cambia): el renglón lo explica.
- Una venta digital sin cobro queda sin factura hasta que el Dueño decida. Si la plata nunca entró, lo único que puede hacer hoy es
  dejarla ahí: el documento maestro no tiene una acción para darla por perdida (pregunta en `docs/tareas/PARA-EL-DUENO.md`).
- `pos` lee `caja_turno` y `dispositivo`, y `pagos` lee `ventas_en_celular`: tres lecturas nuevas entre módulos, solo de lectura.
