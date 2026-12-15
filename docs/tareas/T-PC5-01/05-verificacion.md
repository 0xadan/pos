# Verificación — T-PC5-01
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores).
- `make test`: sin fallas nuevas tras la ronda de corrección (Go, Vitest, kit de agentes 23 pruebas, medir-ram e instalación ok). Preexistentes ajenas de main: ver ESTADO de la corrida (pos.db-wal, TestCien_CortesOutboxCeroDuplicados bajo carga).
- Sin e2e: modo backend (pantalla diferida a FRONTEND-PENDIENTE.md).
- Ronda 1 de F4 (4 revisores, 0 bloqueantes) corregida: Modificar con TieneVentas dentro de la transacción, bordes precio==normal, CRUZADA vencida no revive, tope CantidadMinima, aviso_id.
- No hecha: prueba de «PIN ausente del log» (menor).
