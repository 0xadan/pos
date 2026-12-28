# 0122 — Un cobro que puede ser el pago de un fiado ya facturado queda A revisar

- Estado: aceptada (2026-12-25; propuesta 0124, aprobada por el Dueño)
- Tarea: T-NUE-126
- Requisitos: RF-81, RN-23 punto 3 (f), HU-08, CP-82
- Completa: ADR 0083 y ADR 0114

## Contexto
Un fiado vendido con `C` ya tiene factura. Si el cliente lo paga por transferencia y nadie lo anota en su cuenta, el Cierre Z facturaba ese cobro otra vez.

## Decisión
1. **Una duda más en `dudasDe`**, `fiado_facturado`. Con eso la usan el cierre, su vista previa, el worker antes de emitir, la lista y «Facturar». Va después de `cobro_abierto` y antes de `monto_distinto_venta`: un monto exacto explica más que uno parecido.
2. **Cuándo:** el monto del cobro es justo lo que falta de un fiado facturado, o el saldo completo de un cliente que tiene alguno sin terminar de pagar. No importa si el fiado es anterior o posterior al cobro.
3. **Qué es un fiado facturado:** `movimiento_cc.facturado = 1` y una «C» que no esté descartada ni anulada entera con Nota de Crédito. Si la «C» todavía no salió (falta el punto de venta), cuenta. Con una Nota de Crédito parcial, o entera sin autorizar, también. Se mira el estado de la «C» y no `venta_refacturable`: esa vista da lo anulado y no usado, no si queda factura, y no contempla las descartadas.
4. **Los fiados se leen una vez** por cierre, vista previa o lista, y se comparan en memoria. Una lectura por cobro recorrería todos los fiados facturados de la historia cada vez.
5. **El nombre del cliente** va solo en la respuesta de la API (`fiados[]`). No se guarda en `cobro_retencion` ni en la auditoría, y no va a logs, WebSocket ni a la IA.
6. **Sin migración ni estados nuevos.** Con 20.000 fiados facturados y 100 cobros, la vista previa entera tarda unos 230 ms en la PC de desarrollo.

## Alternativas
Las de la propuesta 0124: montos parecidos, cualquier deuda, frenar todo mientras haya fiados facturados, reconocer por nombre.

## Consecuencias
- Un pago en partes, redondeado o que junta algunos fiados no se detecta.
- El motivo guardado queda aunque el fiado se pague de otra forma; en ese caso la lista ya no nombra a nadie.
- **Al integrar la propuesta 0122** (anular un cobro de cuenta), `FiadosFacturadosSinPagar` tiene que dejar de contar las imputaciones anuladas y no tomar como facturado un cargo sin «C» marcado por un cobro que después se anuló.

## Cómo se revierte
Revertir el commit.
