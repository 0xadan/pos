# Verificación — T-PC4-05
- `make test`: verde (Go completo, Vitest 122 archivos / 3669 pruebas, medir-ram, instalación). Primera corrida falló por `TestPos_DominioSinInfraestructura` (el dominio importaba `encoding/json`): el parseo del detalle pasó al adaptador SQLite. Una corrida intermedia falló por tope de disco de /tmp (entorno), repetida en verde.
- `make lint`: verde (vet, staticcheck, eslint, svelte-check; 0 errores).
- e2e: no corresponde (modo backend, sin contrato previo cambiado).
- Pruebas que citan RF-76 / HU-19: dominio (3), servicio (4), HTTP (1).
- Después de las pruebas agregadas por mutación (solo archivos _test de pos) se repitieron vet, staticcheck y `go test ./internal/pos/... ./internal` en verde; `make test` y `make lint` completos eran verdes sobre el mismo código de producción.
