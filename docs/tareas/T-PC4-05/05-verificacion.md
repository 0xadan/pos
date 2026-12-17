# Verificación — T-PC4-05
- `make test`: verde (Go completo, Vitest 122 archivos / 3669 pruebas, medir-ram, instalación). Primera corrida falló por `TestPos_DominioSinInfraestructura` (el dominio importaba `encoding/json`): el parseo del detalle pasó al adaptador SQLite. Una corrida intermedia falló por tope de disco de /tmp (entorno), repetida en verde.
- `make lint`: verde (vet, staticcheck, eslint, svelte-check; 0 errores).
- e2e: no corresponde (modo backend, sin contrato previo cambiado).
- Pruebas que citan RF-76 / HU-19: dominio (3), servicio (4), HTTP (1).
- Después de las pruebas agregadas por mutación (solo archivos _test de pos) se repitieron vet, staticcheck y `go test ./internal/pos/... ./internal` en verde; `make test` y `make lint` completos eran verdes sobre el mismo código de producción.

## Pantalla (modo frontend, 2026-12-17)
- `make test`: verde (Go `./...` 105 paquetes ok, Vitest 152 archivos / 4040 pruebas, kit 71 pruebas OK). `make lint`: verde (vet, staticcheck, eslint, svelte-check 1007 archivos, 0 errores, 0 avisos).
- Después de las correcciones (solo frontend): `make test-frontend` 4040/4040; `make test-e2e SPEC="informe-control control-diseno caja-diseno-estados"` 16/16; `operador-cajero` 8/8.
- `make test-e2e` completo: parte 1 197/197, parte 2 158/158, parte 3 173/174: falló `modales-diseno-d.spec.ts:131` (total del ticket $2.800 en vez de $4.300: ticket compartido con otra spec de la misma parte, no toca el informe); repetida sola 7/7 verde. Total 528/529 en la corrida, 529 con la repetición.
- Escenario `@PC-4` HU-19 «Informe de aperturas de cajón y anulaciones»: `e2e/informe-control.spec.ts` (3 `G`, 2 devoluciones, eventos con fecha, usuario, autorizante y motivo, Por usuario, CSV). RF-76 citado en Vitest (`ModalInformeControl.test.ts`, `modalesCaja.informeControl.test.ts`, `informesApi.test.ts`).
- Teclas: ninguna (no cambian `atajos.json` ni la ayuda `H`). Backend sin cambios. Maestro sin tocar. CHANGELOG actualizado.
