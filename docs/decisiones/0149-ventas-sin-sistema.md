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
   lo disputa: otra venta, otro pago a mano de la caja o un ticket sin cobrar. Para elegir a mano se mira también 12 h antes.
6. **El Cierre Z no factura** un cobro cerca (12 h) de una venta de esa cuenta que espera o sigue en un celular, ni uno del mismo
   monto que una venta sin unir, de cualquier cuenta, a 7 días (motivo `venta_sin_sistema`).
7. **`ventas_en_celular` no es un registro**: cada aviso pisa al anterior. Lo identifica la app, no el dispositivo, para que volver a
   vincular el celular no cuente dos veces lo mismo.
8. **El efectivo ya contado** se calcula solo con los cierres anteriores a pasar la venta: reimprimir un Z viejo no cambia.

## Consecuencias

- El esperado del turno sube con el efectivo pasado aunque ya se haya contado antes (RN-22 no cambia): el renglón lo explica.
- Una venta digital sin cobro queda sin factura hasta que el Dueño decida.
- `pos` lee `caja_turno` y `dispositivo`, y `pagos` lee `ventas_en_celular`: tres lecturas nuevas entre módulos, solo de lectura.
