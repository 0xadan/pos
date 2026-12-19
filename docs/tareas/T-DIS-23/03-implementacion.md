# Implementación — T-DIS-23

Decisión del Dueño (2026-12-19): las pruebas se escriben en F3 y se corren una sola vez en F5. En F3 solo se compiló (`go vet ./...`, `svelte-check`).

## Tandas (en paralelo, contra el contrato del plan)
| Tanda | Agente | Resultado |
| :--- | :--- | :--- |
| 1–2 backend | dev-backend | migración `0061_grupo_precio.sql`, dominio `grupo_precio.go`, `dinero.MargenSobreCosto`, repo sqlite, servicio `grupos_precio.go` (propagación por `cambiarPreciosTx` → `cambiarPreciosGrupoTx`), HTTP 7 rutas, `permisos.Vedadas`. `go build` y `go vet` limpios. |
| 1–2 pruebas | qa-pruebas | dominio, dinero, migración, servicio (CP-77, CP-78, CP-79, CP-32), aumento, importador, HTTP, permisos. Compilan. |
| 3 pantalla | dev-frontend | `FormProducto` 718 → 327 líneas (orquestador + `CamposFichaProducto`, `ColumnaFichaProducto`, `CamposModalProducto`, `CabeceraFichaProducto`, `AvisosFicha`, `EstadoEAN`), bloque de precio con grupo, 4 modales, lista y ficha del grupo, insignia, pestañas. `svelte-check` 0/0. |
| 3 pruebas | qa-pruebas | Vitest de `grupoPrecio`, `gruposPrecioApi`, `GrupoEnFicha`, modales; e2e `productos-grupos.spec.ts`. |
| conciliación | orquestador + qa-pruebas | rótulos `GRUPO_PRECIO_*` en `auditoriaVista.ts`; selectores y textos de pruebas nuevas y specs afectadas. |

## Desvíos respecto del plan (a revisar en F4)
- `ModificarProducto` conserva su firma: la confirmación va en `DatosProducto.ConfirmarGrupo`.
- `POST /api/grupos-precio/{id}/productos` devuelve `G` en la raíz + `producto`; producto inexistente → 404 `no_existe`.
- Auditoría con motivo `manual` / `alta` / `baja`.
- `columnasProductoPrefijo` (caja y búsqueda por código) no trae el grupo, para no sumar subconsultas.
- Pantalla: botón «Borrar grupo» en el grupo vacío (sin boceto); 07b pide tocar «+ Crear grupo nuevo»; «+ Sumar producto» deshabilitado en un grupo sin guardar; el grupo nuevo desde el alta se crea después del producto; contadores de grupos solo para el Dueño.

## Archivos extra justificados (fuera de la tabla del plan)
Para que `FormProducto` entre en 350 líneas y la lógica quede fuera del DOM: `GrupoFichaProducto.svelte`, `IconoGrupo.svelte`, `CamposModalProducto.svelte` (modal de Compras movido tal cual), `CabeceraFichaProducto.svelte`, `AvisosFicha.svelte`, `EstadoEAN.svelte`, `lib/altaProducto.ts`, `lib/consultaEAN.svelte.ts`, `lib/fichaGrupo.svelte.ts`, `lib/fotoAlta.svelte.ts`. Cambios fuera del plan: `gestion/Buscador.svelte` (prop `tipo`), `lib/auditoriaVista.ts` (rótulos `GRUPO_PRECIO_*`), `e2e/gestion-diseno-a.spec.ts` y `productos-busqueda-caja.spec.ts` (chip de rubro, subtítulo con grupos). `permisos/rutas.go`: el bloque `Vedadas` aparece reescrito solo por gofmt.
