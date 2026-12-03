# Cierre — T-PC1-12 Caja III: genéricos, panel lateral y pesables

Fase F6 (documentación) hecha por `documentador`. Pendiente de aprobación del Dueño en Parada 2 y cierre F7.

## Qué se hizo
- **Panel lateral derecho (`PanelGenericos.svelte`, `GET /api/caja/panel`):** visible con turno abierto, con pestaña fija **Más usados** (`Alt+1`) y pestañas dinámicas por cada `CATEGORIA` activa que tenga `PRECIO_LIBRE` o `PESABLE` activo (prioridad `Fiambrería` → `Panadería` → `Verdulería` → resto alfabético; `Alt+2`…`Alt+5` resueltas desde `config/atajos.json` y adicionales por clic). Los pesables muestran PLU, precio/kg y precio cada `100 g` en Fiambrería (`Sin precio/kg` si `<= 0` y bloqueo sin modal); los `NORMAL` de `Más usados` se agregan directo por `POST /api/caja/ticket/productos` (con `N*`) y los dados de baja quedan deshabilitados; preparado para fotos opcionales en `PC-5`.
- **Genéricos `01`–`09` y consulta previa (`GET /api/caja/ticket/codigo/{codigo}`):** botones rápidos en el panel respetando `N*`, título `"02 — Pan"` en `ModalGenericoImporte`, y error `404 generico_no_cargado` / `plu_no_cargado` sin ofrecer alta rápida cuando `07`–`09` o `100`–`399` no tienen producto cargado.
- **Recuadro bidireccional de pesables (`ModalPesable.svelte`, `POST /api/caja/ticket/pesables`):** foco inicial en **Gramos** ↔ **Importe** con `Tab`, `ultimoEditado` manda para preservar exacto el importe en `CP-40` (`$1.000` a `$12.000/kg` → `83 g` y `$1.000` sin recálculo a `$996`, sin tope de `1.000 kg` en venta por importe, rechazando importes `< 1 g`), sin agrupar (`RF-60`), congelando `CostoEstimado` (`RN-17`), rechazando `N*`, preservando `ultimoEditado` ante ráfagas ignoradas (`RN-15`) y formateando líneas en ticket como `0,250 kg` sin `"x"` con contador `HU-18`.
- **Aritmética entera y `Supr` completo:** espejo `BigInt` en `frontend/src/lib/dinero.ts` validado con Go mediante `testdata/dinero/pesables.json` (`RNF-12`); `Supr` sobre `PESABLE` (aun `> 1 kg` o por importe) y `GENERICO` borra la línea completa y audita `ITEM_BORRADO` sin PIN (`RN-21`).
- **Teclado y ayuda `H`:** `panel_pestana_1`…`panel_pestana_5` habilitadas en `ACCIONES_IMPLEMENTADAS` (`CP-46`).
- **Documentación:** entrada en `CHANGELOG.md`, ADR `0014-panel-lateral-pesables.md` (y fila en `docs/decisiones/README.md`), e índice en `testdata/README.md`.

## Qué quedó fuera
- Etiquetas EAN-13 de balanza y exportación de archivo PLU (`T-PC4-01`); balanza por puerto serie `K` (fuera de fase PC).
- Búsqueda `A`/`M`/`B` con resultados y consultor `V` (`T-PC1-13`).
- Tickets en espera (`T-PC1-14`), clientes y cuenta corriente (`T-PC1-15`), cobro (`T-PC1-16`), impresora TM-T20 (`T-PC1-17`), movimientos/cierres (`T-PC1-18`), ajustes/devoluciones (`T-PC1-19`).
- ABM de pesables/PLU (`T-PC1-20`), edición de genéricos (`T-PC1-24`), carga real del catálogo del Dueño (`T-PC1-28`, Pendiente 6 de `10.6`), fotos (`T-PC5-04`/`T-AND3-01`) y Ofertas (`T-PC5-01`).

## Entrada de CHANGELOG
Escrita en `CHANGELOG.md` bajo `## [Sin publicar]` → `### Agregado`, encima de `T-PC1-11`.

## ADR creado
- `docs/decisiones/0014-panel-lateral-pesables.md` (indexado en `docs/decisiones/README.md`).

## Evidencia de verificación (F5 — `05-verificacion.md`)
- `make test`: Go 37 paquetes (`go test -count=1 ./...`: 595 pruebas + 2151 subpruebas = 2746 PASS, 0 FAIL, 0 SKIP); Vitest 23 archivos (907/907 PASS); `medir-ram_test.sh`: `medir-ram: todo ok` (9/9).
- `make lint`: `go vet ./...`, `go vet -tags e2e ./cmd/server`, `staticcheck` normal y `-tags e2e`, `CGO_ENABLED=0 go build ./...`, `eslint .` y `svelte-check --fail-on-warnings` (0 errors, 0 warnings).
- `make test-e2e`: `go test -tags e2e -run E2ESemilla ./cmd/server` + Playwright 46/46 PASS (`e2e/caja-pesables.spec.ts` 5/5, `e2e/caja-ticket.spec.ts` 4/4, resto 37/37).
- `python3 scripts/agentes/guardarrailes.py --base 95da1b0d3a7823d9a2624556be41fb42c5794298`: 56 archivos, 0 errores, 0 avisos.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-12 --estricto`: 6/6 (`RF-28`, `RF-29`, `RF-59`, `RF-63`, `HU-02`, `CP-40`).
- `python3 scripts/agentes/trazabilidad.py --etapa PC-1`: 43/84 (todos los de `T-PC1-12` cubiertos).

## Pasos manuales (no son [Persona] del plan)
Para validar el criterio *Acepta* (`HU-02` `@PC-1` y `CP-40`) antes o durante el cierre:
1. Ejecutar `make dev`, abrir `http://127.0.0.1:5173/`, emparejar con el PIN del Dueño y abrir turno con `F`.
2. Cargar por API o prueba un pesable (`101 Jamón cocido`, `$12.000/kg`, `Fiambrería`) y verificar en el panel lateral (`Más usados` `Alt+1` + categorías `Alt+2`…`Alt+5`): `PLU 101`, `$12.000/kg`, `$1.200 / 100 g`, foco siempre en `Código`.
3. **HU-02 por gramos:** tocar `101` (o `101` + `Enter`) → foco en **Gramos** → `250` → vista previa `$3.000` → `Enter` agrega `0,250 kg` (sin `"x"`).
4. **HU-02 por importe y CP-40:** abrir `101`, `Tab` a **Importe**, `3000` → `250 g` (`$3.000`). Repetir con `1000` → `83 g` y confirmar línea de **`0,083 kg` por `$1.000`** exacto (no `$996`), persistente tras recargar (`F5`).
5. **Genéricos, `HU-18`, `Supr` y `RN-15`:** `Coca x3 + Jamón` → `4` unidades; `Supr` borra `1,500 kg` entero; `02 — Pan` desde panel con `2*`; `3*101` avisa que no aplica multiplicador; ráfaga del lector dentro del recuadro de pesable suena error y muestra `"Cerrá esta ventana antes de escanear."` preservando lo escrito.

## Pasos [Persona]
- (ninguno en `T-PC1-12`)

## Notas para tareas siguientes
- **`T-PC1-20` (Productos) y `T-PC1-28` (Carga real / Pendiente 6):** hoy no hay pesables sembrados en migración; los pesables cargados allí aparecerán automáticamente en el panel lateral.
- **`T-PC5-04` / `T-AND3-01` (Fotos):** `PanelGenericos.svelte` ya acepta la prop opcional `fotosPorProducto?: ReadonlyMap<number, string>`.

## Archivos a incluir en el commit
Modificados:
- `backend/cmd/server/venta_test.go`
- `backend/internal/catalogo/adaptadores/sqlite/codigos.go`
- `backend/internal/catalogo/adaptadores/sqlite/productos.go`
- `backend/internal/catalogo/adaptadores/sqlite/respaldo_test.go`
- `backend/internal/catalogo/servicio/productos.go`
- `backend/internal/catalogo/servicio/productos_test.go`
- `backend/internal/catalogo/servicio/servicio.go`
- `backend/internal/contabilidad/servicio/turno.go`
- `backend/internal/contabilidad/servicio/turno_test.go`
- `backend/internal/pos/adaptadores/catalogo/adaptador.go`
- `backend/internal/pos/adaptadores/contabilidad/adaptador.go`
- `backend/internal/pos/adaptadores/falso/adaptadores.go`
- `backend/internal/pos/adaptadores/http/rutas.go`
- `backend/internal/pos/adaptadores/http/ticket.go`
- `backend/internal/pos/adaptadores/http/ticket_test.go`
- `backend/internal/pos/dominio/errores.go`
- `backend/internal/pos/dominio/ticket.go`
- `backend/internal/pos/dominio/ticket_test.go`
- `backend/internal/pos/servicio/servicio.go`
- `backend/internal/pos/servicio/ticket.go`
- `backend/internal/pos/servicio/ticket_test.go`
- `backend/internal/shared/dinero/dinero_test.go`
- `frontend/e2e/caja-ticket.spec.ts`
- `frontend/src/App.svelte`
- `frontend/src/components/ModalGenericoImporte.svelte`
- `frontend/src/lib/dinero.test.ts`
- `frontend/src/lib/dinero.ts`
- `frontend/src/lib/ticket.test.ts`
- `frontend/src/lib/ticket.ts`
- `frontend/src/stores/ticket.svelte.test.ts`
- `frontend/src/stores/ticket.svelte.ts`
- `frontend/src/teclado/acciones.ts`
- `frontend/src/teclado/caja.test.ts`
- `frontend/src/teclado/caja.ts`
- `frontend/src/views/CajaPC.svelte`
- `CHANGELOG.md`
- `docs/decisiones/README.md`
- `testdata/README.md`

Sin seguimiento (nuevos):
- `backend/internal/pos/dominio/panel.go`
- `backend/internal/pos/dominio/panel_test.go`
- `frontend/e2e/caja-pesables.spec.ts`
- `frontend/src/components/ModalPesable.svelte`
- `frontend/src/components/PanelGenericos.svelte`
- `frontend/src/lib/panel.test.ts`
- `frontend/src/lib/panel.ts`
- `frontend/src/stores/panel.svelte.test.ts`
- `frontend/src/stores/panel.svelte.ts`
- `testdata/dinero/pesables.json`
- `docs/decisiones/0014-panel-lateral-pesables.md`
- `docs/tareas/T-PC1-12/` (`01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md`, `05-verificacion.md`, `06-cierre.md`, `ESTADO.md`)

**Excluir explícitamente:**
- `backend/server` (binario local compilado sin seguimiento)
- `docs/propuestas/plan-respaldo-ia-agy.md` (archivo ajeno sin seguimiento)
- `testdata/starpos/VENTAS_CABECERA_2026-11-27-135454.csv`, `VENTAS_DETALLE_2026-11-27-135454.csv`, `VENTAS_DETALLE_CABECERA_2026-11-27-135454.csv`, `VENTAS_PIE_2026-11-27-135454.csv` (archivos preexistentes sin seguimiento)
- `docs/PLAN_IMPLEMENTACION.md` (se tilda en F7 tras la aprobación de Parada 2)
- `docs/analisis-funcional.md` (no se edita)

## Mensaje de commit propuesto
```text
T-PC1-12: genéricos, panel lateral y pesables
```
