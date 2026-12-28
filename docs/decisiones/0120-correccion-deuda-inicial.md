# 0120 — Corrección de la deuda inicial de un cliente

- Estado: aceptada (2026-12-25, Dueño)
- Tarea: T-NUE-122 (propuesta 0123, auditoría I14)
- Requisitos: RF-21, RF-86, RN-01, RN-21, HU-07, CP-81
- Cambia: ADR 0016, punto 5 («Saldo inicial solo al crear el cliente»). El `SALDO_INICIAL` sigue siendo inmutable y el alta no cambia.

## Contexto
La deuda que un cliente traía del cuaderno se cargaba una sola vez, al crearlo. Si estaba mal o faltaba, la única salida era anotar un cobro inventado, que descuadra la caja o los cobros de una cuenta.

## Decisión
1. **Un `AJUSTE` por la diferencia**, sin venta ni turno, más una fila en `correccion_deuda_inicial` (migración `0115`, solo agregado) con la deuda anterior, la nueva, el motivo (hasta 120 letras), la clave, quién la hizo y quién la autorizó. `movimiento_cc` no cambia; el motivo va también en su `nota`, como en la devolución.
2. **Qué es deuda inicial.** Un movimiento es de la deuda inicial si es `SALDO_INICIAL` o tiene fila en `correccion_deuda_inicial`. No se deduce del tipo `AJUSTE`: hay otros ajustes. La vigente es la suma de esos movimientos, y un trigger exige que `anterior_centavos` sea la vigente y que el monto del `AJUSTE` sea la diferencia.
3. **Imputación (RN-01).** La que baja se imputa a las deudas iniciales, de la más vieja a la más nueva y con `facturable = 0`, hasta lo que tengan sin pagar. Lo que sobra queda sin imputar y sigue el camino de cualquier saldo a favor. La que sube es una deuda más; si el cliente tenía saldo a favor, se usa en el momento, igual que con un fiado nuevo (ADR 0097).
4. **Antigüedad (RF-86).** Mismo orden: la corrección que baja descuenta primero la deuda inicial y recién el resto entra al FIFO.
5. **API.** `POST /api/clientes/{id}/deuda-inicial` con `anterior_centavos`, `nueva_centavos`, `motivo`, `clave_solicitud` y `pin`. Repetir la clave devuelve la primera corrección (200); con otros datos, 409 `clave_repetida`. Si la deuda inicial ya no es la `anterior_centavos`, 409 `deuda_inicial_cambio`. Todo va en una transacción.
6. **PIN y auditoría.** Hace falta el PIN del Dueño, salvo que esté verificado en la pantalla (ADR 0052). `DEUDA_INICIAL_CORREGIDA` se guarda siempre.
7. **Fiado apagado.** Se puede bajar, no cargar ni subir.
8. **Transferencia en espera.** Corregir no cancela la espera: la plata puede estar en camino. Si llega más de lo que se debe, el resto queda a favor.

## Consecuencias
- `GET /api/clientes/{id}` informa `deuda_inicial_centavos`; `/movimientos` suma `deuda_inicial_pagada_centavos` y `correccion_deuda_inicial` en cada ajuste que lo sea.
- Lo que un pago digital ya cubrió de una deuda inicial que después se corrige para abajo queda a favor y no sale solo en una factura (riesgo aceptado en la propuesta 0123).

## Cómo se revierte
Quitar la ruta y la acción. La tabla queda: sus filas explican ajustes ya hechos.
