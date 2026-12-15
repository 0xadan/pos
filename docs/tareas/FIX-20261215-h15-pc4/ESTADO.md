# FIX-20261215-h15-pc4 — H15 de la auditoría PC-4

Fase actual: F7 — cerrada

- Causa: `crearWALResiduales` escribía un `-shm` de 12 bytes; SQLite no puede escribir con él (`disk I/O error`). No era el arreglo de H1: el `-shm` basura rompe la primera escritura (el PIN audita) del subcaso `--volver-atras`. El `-wal` basura corto sí se tolera.
- Arreglo: la prueba arma un `-shm` de 32 KiB (realista). Sin cambios de código de producción.
- Pruebas: `go test ./cmd/server` verde; `make test` verde (una corrida previa falló una vez sin identificar, intermitente conocido de TestRun…); `make lint` verde.
- Pendiente de la auditoría: H4 (nota_turno.turno_origen_id), H5–H14.
