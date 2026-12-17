# Implementación — T-PC4-05 (pantalla)

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | Tanda 1: `informesApi.control`/`urlCsvControl`, `lib/informeControl.ts`, `ModalInformeControl.svelte` + `control/CuerpoControl.svelte` y `control/BotonCsvControl.svelte`, Vitest | `make test-frontend`: 3740 pasan; eslint y svelte-check sin avisos |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Tarjetas, tabla y botón CSV en dos subcomponentes (`components/control/`) y la carga en `lib/informeControl.ts` | Vitest corre sin DOM: los estados se prueban con `render` de servidor y la lógica aparte | No | — |
| «Otro rango» con una fecha vacía: tarjetas «—» y «Completá las dos fechas.» en la tabla, sin pedir | Estado no dibujado; mismo texto que el informe de ventas | Sí (texto) | — |
