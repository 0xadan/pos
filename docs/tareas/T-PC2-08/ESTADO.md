# Estado — T-PC2-08 Medición y criterio de PC-2

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada (PC-2 cerrada con aprobación del Dueño, 2026-12-12) |
| Próximo paso | Ninguno; la corrida real de 50 cobros [Persona] queda para la validación final |
| Cierre aprobado | sí (Dueño delegado) |
| Plan aprobado | sí (Dueño delegado, 2026-12-11, con 3 condiciones) |
| Commit base | 18ad8b9 (main) |
| Etapa | PC-2 |
| Marcas | corrida real de 50 cobros = [Persona] opcional |
| Rama | `tarea/T-PC2-08` |

## Decisiones tomadas en la tarea
- (Dueño delegado, pendiente de confirmar en Parada 1) 50 cobros en Go con MP falso y reloj falso + e2e corto de ~5; índice/migración solo si 10.000 filas superan 50 ms; corrida real = [Persona] opcional.

- (Dueño delegado) Condiciones del plan: (1) la serie de 50 usa `pagosfalso.NuevasOrdenesMP(reloj)` + decorador mediante un constructor variante de `nuevoEntornoQR` (hoy usa el stub `mpOrdenes` con `pagoID: "PAY1"`); (2) el cambio en `falso/ordenes.go` es solo aditivo (marca de tiempo por consulta), sin tocar `demoraPagoQR` ni prefijos; (3) si la carrera "paga al vencer" revela un bug: arreglo mínimo con prueba roja primero + `revisor-pagos`; si toca la máquina de estados o exige migración → PARAR. Índices: el EXPLAIN decide qué índices (ADR 0035 nombra también `pasado_manual` y `cobro_recibido`); 50 ms medidos en PC de desarrollo, HDD del local para `revisor-rendimiento` en el cierre de etapa.
- Abogado del diablo: sus objeciones ya estaban incorporadas en el plan (borrador previo); el Dueño delegado aprobó con ojos nuevos. Riesgo alto.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F1 | `01-analisis.md` listo, sin huecos bloqueantes. |
| 2026-12-11 | Claude Code (autónomo) | F2→F3 | Parada 1: APROBADO por el Dueño delegado con 3 condiciones. |
| 2026-12-11 | Claude Code (autónomo) | F3 | Pruebas (serie 50, pago único, concurrente 0 BUSY, e2e 5 cobros) en verde, sin bug en la carrera de cobro (el CAST en `intentos.go`/`cobros_recibidos.go` corrige una comparación número/texto de `id_externo`). Medición 10.000 filas: cobrosSinVinculo 108 s, pagosPendientes 82 ms → migración `0017_indices_intento_cobro.sql` + ADR 0036 + CAST en consultas: 65 y 83 ms (dominado por devolver miles de filas sintéticas pendientes), PagoExternoUsado 14 ms→0,06 ms. Commit 72342ef. |
