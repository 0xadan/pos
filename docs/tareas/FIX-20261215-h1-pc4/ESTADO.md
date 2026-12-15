# Estado — Corrección H1 de PC-4 (`AUDITORIA-PC-4.md`, fila 1)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Sigue H2 (`corregir/pc-4-2`), después H3 y H4 |
| Rama | `corregir/pc-4-1` |
| Riesgo | medio (cierre de la base), sin cambio de datos |
| Requisitos | ADR 0005 (cierre ordenado y limpio) |

## Qué era
Al apagar, el escritor quedaba con 0 conexiones (`database/sql` descarta la de una tx con ctx cancelado) y la última en cerrarse era de lectura: no hacía checkpoint y quedaba `pos.db-wal`.

## Arreglo
`Base.Cerrar`: cierra el lector, corre `PRAGMA wal_checkpoint(TRUNCATE)` en el escritor (el pool abre una conexión nueva) y cierra el escritor. Prueba determinista `TestCerrar_SinConexionDeEscrituraNoDejaWAL` (rojo antes, verde después).

## Evidencia
- `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado`: 10/10 verdes (antes 29 de 30 en rojo).
- `go test ./internal/shared/...` verde; `make lint` verde.
- No se hizo (c) (tx del outbox con `WithoutCancel`): opcional, queda anotado.
