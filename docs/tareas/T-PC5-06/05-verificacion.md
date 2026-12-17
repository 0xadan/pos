# Verificación — T-PC5-06

- `make lint`: verde (go vet, staticcheck, eslint, svelte-check: 0 errores, 0 avisos).
- `make test`: verde. Go `./...` (94 paquetes `ok`, incluidos `migrations`, `cmd/server` y `TestPos_DominioSinInfraestructura`), Vitest 3669 pruebas.
- `make test-e2e`: no corresponde (modo backend, no toca la caja visible).
- Pruebas nuevas: dominio (rentabilidad, mapa, tarifas, bordes), servicio (suma igual al informe, cambio de comisión no toca el pasado), HTTP (contrato y errores), migración (solo agregado, inmutabilidad, excepción de `id_externo`), `fee_details` de MP, alta de comisión con PIN y auditoría, `config/rentabilidad.json`.
- Trazabilidad: RF-22, RN-26, RN-17, RN-08, RN-21, CP-66, CP-67 citados en las pruebas.
- [Persona]: ninguna.

## Pantalla (modo frontend, 2026-12-17)

- `make test`: verde con main adentro — Go 105 paquetes `ok`, Vitest 181 archivos / 4526 pruebas, kit de agentes verde.
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores 0 avisos).
- `make test-e2e` entera (`specs_afectadas.py` dio `TODAS`): 602 pasan, 17 saltadas (capturas), 3 fallan en specs ajenas que dependen del orden y de los datos de la misma parte: `caja-pesables-foto.spec.ts:184` (409 `plu_repetido` al crear PLU 381–384), `publicar.spec.ts:232` y `transferencia-automatica.spec.ts:147`. Corridas solas: 18/18 verdes. Ninguna toca Rentabilidad, Comisiones ni el ítem nuevo del menú.
- Specs de la tarea: `rentabilidad.spec.ts` + `comisiones.spec.ts` 23 pasan (2 de capturas saltadas); con `CAPTURAS_DIR` 25/25 y 17 capturas; prueba del lector con foco en fecha 6/6 con `--repeat-each=6`. Specs del menú y de `PildorasPeriodo` (`caja-diseno*`, `control-diseno`, `notas-diseno`, `operador-cajero`, `informe-control`, `informe-ventas`) 63/63.
- Trazabilidad: HU-12 @PC-5 «La rentabilidad neta descuenta la comisión» y «Mapa de productos», CP-66, CP-67, RN-15 y ADR 0028 citados en Vitest y e2e (`trazabilidad.py`: 7/7).
- Comparación lado a lado: 2 rondas del disenador, pares en `../pos-rediseno/T-PC5-06/pares/`; diferencias restantes en `ESTADO.md`.
- Ronda de pagos (P12): `make test-frontend` 181 archivos / 4530 pruebas, svelte-check 0/0; `comisiones.spec.ts` 13 (12 pasan + 1 de capturas saltada).
