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
- [ ] `revisor-pruebas` sin mutantes vivos: no re-verificado aquí (ver `04-revision.md`).
- [x] `make test` y `make lint` en verde.
- [ ] `make test-e2e` en verde: **no** (ver Fallas).
- [x] Sin ARCA producción, MP real ni impresora real en pruebas.
- [x] Centavos, redondeo e idempotencia: cubiertos por pruebas de dominio; sin operación externa nueva.
- [x] RN-21 y PIN: `PUT /api/configuracion/flags` con PIN; `…/stock/ajuste` solo Dueño verificado (`permisos/rutas.go`).
- [x] Registro de solo agregado: `MOVIMIENTO_STOCK` (ADR 0071, propuesta 0046).
- [x] Backend en `127.0.0.1`: sin cambio. `guardarrailes.py` sin errores.
- [x] Atajos: `Alt+S` en `config/atajos.json`; habilitarla en `H` queda para la pantalla (diferido).
- [ ] `CHANGELOG.md` con la entrada de la tarea: archivo modificado; revisar la entrada antes de cerrar.
- [x] ADR 0071 presente; maestro `docs/analisis-funcional.md` sin diff.
- [x] Contrato vs código: rutas de 02-plan.md existen en `catalogo/adaptadores/http`, `pos/adaptadores/http` y `shared/permisos`.
- [x] `FRONTEND-PENDIENTE.md`: sección `## T-PC6-04` (línea 206).

## Criterio *Acepta* — manual para el Dueño (sin pantalla; por API en `127.0.0.1:7070`)
1. `PUT /api/configuracion/flags` con `stock_control_global: true`, `huella` y `pin`: 200 sin reiniciar.
2. Crear producto con `controla_stock: true`; `POST /api/productos/{id}/stock/ajuste` con stock y motivo: 201.
3. `GET /api/caja/busqueda?q=…`: el producto trae `stock_milesimas`; la venta nunca falla por stock.

## [Persona] pendiente
- Ninguno (02-plan.md y 06-cierre.md).

## Veredicto
**NO LISTO**. Falta:
1. `gestion-diseno-c.spec.ts:85` no coincide con el contrato (flag editable): actualizar el spec o decidir dónde se muestra el interruptor, y volver a correr `make test-e2e`.
2. Revisar la entrada de `CHANGELOG.md`.
3. Anotar las 4 fallas inestables del e2e.
