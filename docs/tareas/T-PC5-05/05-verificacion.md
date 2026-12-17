# Verificación — T-PC5-05 Visor cliente

## Backend (2026-12-16)
Ver `06-cierre.md` (cerrada salvo [Frontend]).

## Pantalla (modo frontend, 2026-12-17)
- `make test` (sobre fb79af40): exit 0; 105 paquetes Go `ok`, sin FAIL; Vitest 156 archivos, 4102 pruebas.
- `make lint`: exit 0 (go vet, staticcheck, eslint, svelte-check 1021 archivos, 0 errores, 0 avisos).
- `make test-frontend` tras la última corrección (venta abierta sin ítems): Vitest 4105, eslint y svelte-check limpios.
- e2e `visor-cliente.spec.ts`: 3/3 (HU-13 @PC-5 / CP-16 con caja y visor en dos pestañas, descuento, apagado).
- `make test-e2e` completo:
  - Corrida 1 (E2E_PARTES=4): 541 pasadas, 2 fallas. `visor-cliente` encontró un caso real (venta abierta sin ítems se veía «0 artículos · $0»): corregido con `hayTicketVisible` + Vitest. `modales-diseno-d` (lector bajo la carga de 4 partes) pasa sola.
  - Corrida 2 (3 partes): 3 fallas de lector/foco (`caja-busqueda` CP-25, `caja-modos` foco en Buscar, `caracterizacion-modales` senaEnvase); con el flag encendido las mismas specs pasan solas: 63/63 (`make test-e2e SPEC=…`). Son las specs del lector que fallan con carga (`candado.sh`), con otros carriles corriendo `make test` a la vez.
  - Corrida 3 (cierre, sobre el último commit, 3 partes): **546 pasadas de 546** (parte 1: 202; parte 2: 162; parte 3: 182), exit 0.
- `scripts/agentes/guardarrailes.py`: 0 errores.
- `scripts/agentes/trazabilidad.py --tarea T-PC5-05`: RF-52 y CP-16 cubiertos (2/2); HU-13 en `visor-cliente.spec.ts`.
- Comparación lado a lado (`comparacion.md`): ronda 2 OK en los 10 dibujos; quedan los menores M2 (✓) y M3 (Inter).
