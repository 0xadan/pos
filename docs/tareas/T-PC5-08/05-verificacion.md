# Verificación — T-PC5-08 (pantalla)

- `make test`: verde (Go, Vitest, kit de agentes 77). `make test-frontend` tras el último ajuste: Vitest 4567/4567, eslint y svelte-check sin errores.
- `make lint`: verde.
- e2e (las specs de las pantallas de gestión, porque se tocaron piezas compartidas: `EstadoVacio`, `FilaGestion`, `Desplegable`): 140 pasan y 2 fallaban (`gestion-marco` por la barra con el ítem nuevo, `conciliacion-caja` por un arranque sin esperar el turno); corregidas, `gestion-marco` + `conciliacion-caja` + `consultar-ventas*` 12/12 y 8/8. Una corrida de la suite entera superó los 10 min de la herramienta y se cortó: la suite entera la corre el CI en `main`.
- HU-12 `@PC-5`: `conciliacion.spec.ts`, `conciliacion-diseno.spec.ts`, `conciliacion-caja.spec.ts`; CP-68 (fixture), CP-69 (CSV y ZIP reales), RF-89.
- Guardarraíles: 0 errores.
