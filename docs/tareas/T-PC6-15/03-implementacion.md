# Implementación — T-PC6-15

| Tanda | Rojo | Verde |
| :--- | :--- | :--- |
| Servicio | `TestCobroCC_MismoEnvioUnSoloPago`: 2 pagos, 2 movimientos, 2 auditorías, 2 eventos y efectivo esperado de $26.000 en vez de $23.000. `TestCobroCC_MismoEnvioALaVez`: 2 pagos con 8 envíos a la vez | La clave se busca al empezar la transacción; un solo pago |
| Migración | Sin columna | `0046_pago_clave_solicitud`: columna, índice único, trigger de alta y `pago_inmutable` |
| HTTP | El cuerpo con `clave_solicitud` daba 400 (campo desconocido) | 201, 200, 400 y 409 |

## Detalles
- `dominio.EsMismoCobroCC` compara el pedido con el primer cobro; `sqlite.CobroCCPorClave` lo lee con los saldos de ese momento.
- `clientes_cc_pagos_test.go` (lista de columnas de `pago`) suma `clave_solicitud`.

## Desvíos del plan
- La clave tiene que ser de caracteres ASCII visibles, sin espacios (un UUID lo es).
- Las pruebas de HTTP y de migración se escribieron antes de implementar, pero su rojo no se corrió por separado; sí el del servicio.
