# Estado — dos e2e en rojo en el CI (cierre de PC-6)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-6` · carril c1 · motor claude

## Qué era
`ci-verde.sh` sobre main `b14bd603` dio rojo (run 49830657357, e2e en una sola parte, en serie): 455 pasadas y 2 fallas.
1. `cobros-recibidos.spec.ts:255` — violación de modo estricto: `getByRole('heading', { name: 'Cobros recibidos' })` encontró 2 `h2` (ventana y panel de la caja) justo después de `toHaveURL(#/cobros-recibidos)`. La URL cambia antes de que se desmonte la caja y el modo estricto falla sin reintentar. Misma falla en 4 de las últimas 6 corridas del CI (49739951124, 49753279511, 49804162520, 49820034066, 49830657357); en las corridas locales con 3 partes no salió.
2. `consultar-ventas-factura.spec.ts:107` — `fila.id` = `antes`: el poll del CAE aceptaba el CAE del comprobante anterior antes de que el worker del outbox creara el nuevo.

## Prueba (roja primero)
El rojo es el del CI (logs de las corridas citadas). No se reproduce de forma determinista en local sin tocar el programa (son carreras de tiempo). Las dos son pruebas de pantalla: el programa no cambia.

## Arreglo (solo pruebas, 2 archivos)
- `cobros-recibidos.spec.ts`: se espera el `h1` de la pantalla de gestión (`level: 1`).
- `consultar-ventas-factura.spec.ts`: el poll espera el CAE de un comprobante con id mayor que `antes`.

## Verificación
- `make test-e2e SPEC="e2e/cobros-recibidos.spec.ts e2e/consultar-ventas-factura.spec.ts"` ✅ 2 corridas seguidas: 9 passed cada una (36 s).
- `make lint` ✅ (svelte-check 924, 0/0). `make test` no corre e2e: sin cambios que lo afecten (verde en `b14bd603`, 5 min 23 s, Go 105, Vitest 3669).
- Revisión: alcance + pruebas, sin hallazgos (`04-revision.md`).
- Después de integrar: `ci-verde.sh` sobre el nuevo main.

## Dueño delegado
VEREDICTO: APROBADO (2026-12-16). Comprobó el log del CI y los `h2`/`h1` citados en el código; acepta no repetir `make test` (el diff no toca nada que corra). Pendiente: `ci-verde.sh` sobre el nuevo main, única prueba real de que las carreras quedaron resueltas.
