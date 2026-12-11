# Implementación — T-PC2-08

## Pruebas en rojo (antes de implementar)
No hay registro de pruebas en rojo previas. `ESTADO.md` solo anota F3 en verde (serie 50, pago único, concurrente 0 BUSY, e2e de 5 cobros).

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 8a47995 (F1) | Análisis | sin huecos bloqueantes |
| 5fde3c8 (F2) | Plan aprobado por el Dueño delegado, con 3 condiciones | — |
| 72342ef (F3) | Serie de 50, pago único, concurrente, e2e, medición, migración 0017, ADR 0036 | verde según `ESTADO.md` |
| 679c314 (F4) | Estado a F4 | — |
| Árbol de trabajo (ronda 1) | Ajustes de pruebas y migración (staged, sin commit) | `make test`, `make lint`, `make test-e2e` verdes (ver 05) |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Migración `0017` ejecutada (el plan la preveía si alguna consulta ≥ 50 ms) | Medición: 65 y 83 ms con 10.000 filas | ADR 0036, CHANGELOG | Por regla del plan |
| CAST a TEXT en `intentos.go` y `cobros_recibidos.go` (código de producción; el plan decía "sin código de producción") | `id_externo` numérico en el JSON no coincidía con el texto de pago | ADR 0036 | No explícito |
| Índice `intento_cobro_venta_creado` sacado de 0017 | EXPLAIN usa el UNIQUE de 0015; 0017 no se aplicó en producción | ADR 0036 | Ronda 1 |
| Pruebas extra: 429 en `CancelarOrden` y `PagoExternoUsado` con id numérico | Cobertura que faltaba en la ronda 1 | Pruebas | Ronda 1 |
| `ESTADO.md` dice "sin bug de producción" | Inconsistente: el CAST corrige un caso de producción | — | Corregir la bitácora |
| Una sola nota en ADR 0035 (línea 63, enlace a 0036) | Cierre de la deuda de índices | ADR 0035 | — |
