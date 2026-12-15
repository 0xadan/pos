# Verificación — T-PC5-06

- `make lint`: verde (go vet, staticcheck, eslint, svelte-check: 0 errores, 0 avisos).
- `make test`: verde. Go `./...` (94 paquetes `ok`, incluidos `migrations`, `cmd/server` y `TestPos_DominioSinInfraestructura`), Vitest 3669 pruebas.
- `make test-e2e`: no corresponde (modo backend, no toca la caja visible).
- Pruebas nuevas: dominio (rentabilidad, mapa, tarifas, bordes), servicio (suma igual al informe, cambio de comisión no toca el pasado), HTTP (contrato y errores), migración (solo agregado, inmutabilidad, excepción de `id_externo`), `fee_details` de MP, alta de comisión con PIN y auditoría, `config/rentabilidad.json`.
- Trazabilidad: RF-22, RN-26, RN-17, RN-08, RN-21, CP-66, CP-67 citados en las pruebas.
- [Persona]: ninguna.
