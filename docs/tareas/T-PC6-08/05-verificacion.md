# Verificación — T-PC6-08 (2026-12-18, carril c3, motor claude)

Base: `main` = `2fed97f0` (merge de T-PC6-06 pantalla) + esta rama.

| Control | Resultado |
| :--- | :--- |
| `trazabilidad.py --etapa PC-1` | 81/82; falta solo RF-61 (migración desde PostgreSQL de StarPOS), descartado por el Dueño (T-PC1-27, 2026-12-08) |
| `--etapa PC-2` / `PC-3` / `PC-4` / `PC-5` / `PC-6` | 15/15, 35/35, 19/19, 45/45, 41/41 |
| `guardarrailes.py --todo` | 0 errores, 30 avisos (pruebas de frontend sin IDs y un `toFixed` ya conocidos) |
| `make test` | ✅ Go 104 paquetes `ok`; Vitest 266 archivos / 5995 pruebas; kit de agentes (77) e instalación ok |
| `make lint` | ✅ vet, staticcheck, eslint, svelte-check (1390 archivos, 0 errores, 0 avisos) |
| `make test-e2e` (corrida 1) | ❌ 2 fallas en la parte 1 (ver abajo) |
| `make test-e2e` (corrida 2, con la corrección) | ✅ **853 pasadas, 0 fallas** (301 + 268 + 284) |
| Escenarios `@PC-1` a `@PC-6` | 67 etiquetas; las 12 HU con escenarios de etapa están citadas en pruebas (HU-01, 02, 03, 05, 07, 08, 12, 13, 17, 18, 20, 23) |

## Hallazgo y corrección (solo pruebas)
Las dos fallas de la corrida 1 eran de **aislamiento entre specs**, no del programa: las specs de una parte comparten base y backend, y al sumarse `auditoria*.spec.ts` el reparto en 3 partes puso `asistente-borradores.spec.ts` antes de `caja-busqueda.spec.ts` y `caja-cierre.spec.ts` en la misma parte.
- `asistente-borradores` dejaba el producto «Yerba Playadito 1 kg» activo → `caja-busqueda` veía 4 yerbas en vez de 3. Ahora lo da de baja en `afterAll`.
- `asistente-borradores` crea el proveedor «Distribuidora Asistente E2E» → el filtro «Distri» de `caja-cierre` (dos usos) elegía ese en vez de «Distribuidora Sur». Ahora filtra por «Distribuidora Sur».
Cada par reproducía la falla antes y pasa después (`make test-e2e SPEC=…`).

## Criterio de PC-6
«Lista de reposición semanal generada en minutos»: la cubre T-PC6-02 (`RENDIMIENTO-PC-6.md`: 67–163 ms con 4.000 productos y 3 años de historia; pantalla en `e2e/compras-reposicion.spec.ts`).

## Revisión F4 (ronda 1)
- revisor-alcance: sin hallazgos (pidió la línea del criterio de PC-6, agregada).
- revisor-pruebas: la baja del producto iba detrás de un `expect` y podía no correr; ahora va primero y comprueba su estado (corregido; las 3 specs juntas 43/0). `compras-listas.spec.ts` crea el mismo producto sin darlo de baja, pero corre después de `caja-busqueda` en el reparto alfabético: queda anotado como riesgo menor, sin tocar.
