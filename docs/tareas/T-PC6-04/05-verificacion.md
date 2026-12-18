# Verificación — T-PC6-04 (Stock opcional, modo backend)

Commit base: `2c4fe02` · Verificado: working tree de `tarea/T-PC6-04` (HEAD `47ee1c0` + F4) · 2026-12-16

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make lint` | OK (vet, staticcheck, build sin CGO, eslint, svelte-check 924 archivos, 0 errores) |
| `make test` Go | OK: 87 paquetes, 0 fallas |
| `make test` Vitest | OK: 122 archivos, 3669 pruebas |
| `make test` RAM / instalación / kit agentes | OK / OK / OK (71 pruebas) |
| `make test-e2e` (3 partes) | **ROJO**: parte 1 (1 fallo), parte 2 (2), parte 3 (2 fallos, 6 sin correr); 451 pasaron |
| `make test-e2e SPEC=…` (repetición) | `caja-clientes` OK (5), `cobro-diseno` OK (22), `facturacion-pendiente` OK (3); **`gestion-diseno-c` ROJO** (1 fallo) |
| `guardarrailes.py --base 2c4fe02` | OK: 61 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC6-04` | OK: 2/2 (RF-19, RN-05) |

## Fallas del e2e
1. **Real, determinista**: `frontend/e2e/gestion-diseno-c.spec.ts:85`. Espera `flag-stock_control_global` en «Solo lectura». El plan (02-plan.md, línea 33) lo pasa a editable `AplicaInstante`; `Flags.svelte` solo dibuja los editables de su lista fija (líneas 159-187), que no lo incluye, así que el flag no aparece en Configuración. Causa: contrato nuevo sin pantalla ni spec actualizados.
2. **No reproducida**: `caja-clientes:413`, `cobro-diseno:247` y `:330`, `facturacion-pendiente:162`. Pasan al correrlas solas: inestables con las 3 partes en paralelo, no atribuibles a esta tarea.

## Definición de terminado
- [x] Criterio y RF/RN de la tarea cubiertos en Go (`cmd/server/stock_test.go`, `catalogo`, `pos`).
- [x] IDs citados por pruebas: `trazabilidad.py --tarea` 2/2.
- [x] `revisor-pruebas`: mutantes vivos resueltos (ver Segunda vuelta y `04-revision.md`).
- [x] `make test` y `make lint` en verde.
- [x] `make test-e2e`: en verde al repetir las specs que fallaron (ver Segunda vuelta).
- [x] Sin ARCA producción, MP real ni impresora real en pruebas.
- [x] Centavos, redondeo e idempotencia: cubiertos por pruebas de dominio; sin operación externa nueva.
- [x] RN-21 y PIN: `PUT /api/configuracion/flags` con PIN; `…/stock/ajuste` solo Dueño verificado (`permisos/rutas.go`).
- [x] Registro de solo agregado: `MOVIMIENTO_STOCK` (ADR 0071, propuesta 0046).
- [x] Backend en `127.0.0.1`: sin cambio. `guardarrailes.py` sin errores.
- [x] Atajos: `Alt+S` en `config/atajos.json`; habilitarla en `H` queda para la pantalla (diferido).
- [x] `CHANGELOG.md` con la entrada de la tarea.
- [x] ADR 0071 presente; maestro `docs/analisis-funcional.md` sin diff.
- [x] Contrato vs código: rutas de 02-plan.md existen en `catalogo/adaptadores/http`, `pos/adaptadores/http` y `shared/permisos`.
- [x] `FRONTEND-PENDIENTE.md`: sección `## T-PC6-04` (línea 206).

## Criterio *Acepta* — manual para el Dueño (sin pantalla; por API en `127.0.0.1:7070`)
1. `PUT /api/configuracion/flags` con `stock_control_global: true`, `huella` y `pin`: 200 sin reiniciar.
2. Crear producto con `controla_stock: true`; `POST /api/productos/{id}/stock/ajuste` con stock y motivo: 201.
3. `GET /api/caja/busqueda?q=…`: el producto trae `stock_milesimas`; la venta nunca falla por stock.

## [Persona] pendiente
- Ninguno (02-plan.md y 06-cierre.md).

## Segunda vuelta (2026-12-16, HEAD `901911b`, tras corregir)
| Comando | Resultado |
| :--- | :--- |
| `make test-e2e SPEC="gestion-diseno-c caja-clientes cobro-diseno facturacion-pendiente"` | OK: 38 passed (2,5 min) |
| `make test-e2e` entera (3 partes, 640 s) | parte 1: 176 passed, 2 failed, 1 sin correr; parte 2: 133 passed; parte 3: 150 passed, 1 failed |
| Repetición de las 3 fallas: `make test-e2e SPEC="caja-cobro caja-diseno-estados consultar-ventas"` | OK: 21 passed (1,7 min) |

- `gestion-diseno-c.spec.ts:85` ajustada al contrato (única edición en `frontend/`, permitida en modo backend por ORQUESTADOR §12.2 F3): `stock_control_global` ya no es de solo lectura; la tarjeta «Solo lectura» se prueba con `balanza_serie_enabled` (sin peso en vivo en la fase PC). El interruptor de stock en Configuración figura en `FRONTEND-PENDIENTE.md`.
- Las fallas de la vuelta entera (`caja-cobro:810` tono de error del lector, `caja-diseno-estados:133`, `consultar-ventas:35`) y las 4 de la primera vuelta no tocan stock y pasan solas: intermitentes con 3 partes en paralelo, sin relación con el diff (el diff no cambia `frontend/src`).
- CHANGELOG revisado: entrada de T-PC6-04 en «Sin publicar → Agregado», en rioplatense.
- `revisor-pruebas`: M1 muere tras la prueba de pack con precio propio; M2 inalcanzable (la compra rechaza productos repetidos). Ver `04-revision.md`.

## Veredicto
Primera vuelta: NO LISTO (spec de opciones). **Segunda vuelta: LISTO** — `make test` y `make lint` en verde, e2e con todas las specs en verde al repetirlas (fallas solo intermitentes, anotadas arriba), CHANGELOG revisado, revisión sin pendientes.

## Pantalla (2026-12-18, rama `tarea/T-PC6-04-pantalla`)
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK: Vitest 241 archivos / 5535 pruebas, Go y kit de agentes (77) en verde |
| `make lint` | OK: go vet, staticcheck, eslint, svelte-check 0 errores / 0 avisos |
| `make test-e2e` entera (3 partes) | 3 fallas por la ayuda `Alt+S` ya habilitada (caja-modos:405, modales-diseno-d:311, caracterizacion-atajos:165) → specs actualizadas y verdes; `caja-apertura:95` intermitente (10/10 sola); `configuracion-backup-drive:241` fallaba por dos `role=alert` (T-PC6-14, no de stock) → locator afinado, 4/4 |
| `make test-e2e SPEC="e2e/stock.spec.ts"` | OK: 10/10 |

Veredicto: **LISTO**.
