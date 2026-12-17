# Verificación — T-PC4-07 (2026-12-15)
- `make test`: exit 0; 91 paquetes Go `ok`, sin FAIL; Vitest 3669 pasan; scripts de instalación y kit de agentes (20) ok.
- `make lint`: go vet, staticcheck, eslint y svelte-check (924 archivos, 0 errores, 0 avisos) limpios.
- `make test-e2e`: no corresponde (modo backend, sin pantalla ni cambio de contrato de caja).
- Trazabilidad: RF-86, CP-62, CP-63 y HU-07 con pruebas que los citan.

## Pantalla (modo frontend)
- `make test` (F5, 2026-12-17): exit 0 en la corrida de cierre; 105 paquetes Go `ok`, sin FAIL. Vitest: 154 archivos, 4079 pruebas, todas pasan. Ojo: una corrida anterior del mismo `make test` falló sin log guardado, y la siguiente pasó; falta identificar la prueba inestable.
- `make lint`: exit 0. go vet, staticcheck, build sin CGO, eslint y svelte-check (1013 archivos, 0 errores, 0 avisos).
- `make test-e2e` completo: 543 pasadas de 543 (parte 1/3: 202; parte 2/3: 162; parte 3/3: 179).
- `scripts/agentes/guardarrailes.py`: 0 archivos, 0 errores, 0 avisos.
- `scripts/agentes/trazabilidad.py --tarea T-PC4-07`: RF-86, CP-62, CP-63 y HU-07 cubiertos (4/4).
- Pruebas de frontend que citan HU-07 @PC-4 y CP-62/63:
  - CP-62: `frontend/src/lib/clientesApi.test.ts` (l. 354), `frontend/src/lib/clientesVista.test.ts` (l. 196), `frontend/e2e/clientes-vencido.spec.ts`.
  - CP-63: `frontend/src/lib/whatsapp.test.ts` (l. 127), `frontend/src/lib/vencidoCaja.test.ts`, `frontend/e2e/caja-cliente-vencido.spec.ts`, `frontend/e2e/clientes-vencido.spec.ts`.
- Veredicto F5: sin fallas en la corrida de cierre. Pendiente: la falla intermitente de `make test` (sin log) debe investigarse antes de cerrar.
