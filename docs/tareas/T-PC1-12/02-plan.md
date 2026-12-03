# Plan — T-PC1-12 Caja III: genéricos, panel lateral y pesables

> Diseño técnico por `arquitecto` y plan de pruebas por `qa-pruebas`.

## Decisiones cerradas con el Dueño (F1)
1. **Pestañas dinámicas por `CATEGORIA` (Hueco #1 = opción c):** `Más usados` va primero (`Alt+1`), seguido por categorías activas con al menos un `PRECIO_LIBRE` o `PESABLE` activo, priorizando `Fiambrería` (`Alt+2`), `Panadería` (`Alt+3`), `Verdulería` (`Alt+4`) y el resto en orden alfabético (`Almacén` inicial queda en `Alt+5`); si hay más de 4 categorías, las adicionales son accesibles por clic/toque.
2. **Confirmaciones #2–#9 (opción a):**
   - `N*` no aplica a pesables (avisa); sí aplica a genéricos y `NORMAL` del panel.
   - `07`–`09` o PLU `100`–`399` sin producto cargado: sonido de error + aviso claro sin ofrecer alta rápida.
   - `Supr` borra la línea completa en `PESABLE` (aun `> 1 kg` o vendido por importe) y en `GENERICO`.
   - Campo gramos acepta solo enteros positivos (`1`..`1.000.000`); en venta por importe exigir `importe > $0` y gramos redondeados `>= 1 g`; manda el último campo editado (`CP-40`).
   - Sin `foto_path` en `PC-1` (componente preparado con prop opcional para `PC-5`).
   - Precio cada `100 g` en pesables del rubro `Fiambrería`; formato `0,250 kg` sin `"x"` y `$12.000/kg` en ticket; `"02 — Pan"` en `ModalGenericoImporte`.
   - En `Más usados`: inactivos deshabilitados; `NORMAL` sin código activo agrega directo por `producto_id` respetando `N*` y `RF-60`.
   - Sin pesables ficticios sembrados en migración (Pendiente 6 sigue abierto para carga real del Dueño).

## Arquitectura y fronteras hexagonales

### Endpoint unificado de panel en `pos`: `GET /api/caja/panel`
- Se agrega `GET /api/caja/panel` en `pos/adaptadores/http` (bajo `ProtegerOrigen` + `sesion.Exigir`, exigiendo turno abierto).
- **`GET /api/caja/turno/mas-usados` en `contabilidad` se mantiene intacto** (`TestGetMasUsados_Forma` y `TestContabilidad_NoImportaCatalogo` sin cambios).
- `contabilidad/servicio` suma solo `MasUsadosDeTurno(ctx, q, turnoID)` (lectura dentro de transacción `EnLectura` iniciada por `pos`).
- `pos/servicio` suma métodos en los puertos `VerificadorTurno` (`MasUsadosDeTurno`) y `Catalogo` (`BuscarActivoPorPLU`, `BuscarActivoPorID`, `LeerProductosPanelPorIDs`, `ListarProductosPanel`).
- `pos/servicio.PanelLateral` abre una sola instantánea `EnLectura`, obtiene los `Más usados` del turno, los enriquece con precios/rubro/estado vigente desde `catalogo`, lista `PRECIO_LIBRE` + `PESABLE` activos y delega el armado/ordenamiento determinista a la función pura `dominio.ArmarPanelLateral`.
- `cmd/server/main.go` no requiere cambios de cableado.
- **Migraciones SQLite:** ninguna (`0002_catalogo.sql`, `0005_caja_turno.sql`, `0006_ventas.sql` ya cubren el esquema).
- **Estados (7.4) y Outbox:** opera exclusivamente en `Venta.Estado == EnCurso`; outbox corresponde a `T-PC1-16`.

### Ordenamiento y filtrado de pestañas (`dominio.ArmarPanelLateral`)
1. Pestaña 0 (`Alt+1`): `Más usados` en el orden exacto de `posicion` fijado al abrir turno, incluyendo dados de baja con `activo: false`.
2. Pestañas 1..K: solo categorías activas (de rubro activo) con al menos un `PRECIO_LIBRE` o `PESABLE` activo.
3. Prioridad de ordenamiento: `Fiambrería` → `Panadería` → `Verdulería` → restantes alfabéticamente (`strings.ToLower`, desempate `categoria_id`).
4. Dentro de cada categoría: primero `PRECIO_LIBRE` por `codigo_generico`, luego `PESABLE` por `plu` (desempate nombre / `producto_id`).
5. `Alt+1`…`Alt+5` apuntan a `Más usados` y las primeras 4 categorías; las adicionales quedan accesibles por clic/toque.

### Backend (Go)
- **`pos/dominio`**:
  - `errores.go`: `GenericoNoCargado` (`404`), `PLUNoCargado` (`404`), `ErrPesableSinPrecio` (`409`).
  - `ticket.go`: `AgregarPesablePorGramos` (`1..1.000.000 g`, `dinero.ImporteLinea`, sin agrupar `RF-60`, `CostoEstimado` `RN-17`), `AgregarPesablePorImporte` (`dinero.GramosPorImporte`, exige `>= 1 g`, preserva exacto `ImporteCentavos` sin recalcular `CP-40`), y `SuprimirItem` borrando la línea completa (`cantidad = 0`, `importe = 0`) en `ItemPesable` e `ItemGenerico` (`RN-21`).
  - `panel.go`: tipos `ProductoPanel`, `CategoriaPanel`, `PanelLateral` y `ArmarPanelLateral`.
- **`pos/servicio` y `pos/adaptadores/http`**:
  - `PanelLateral(ctx)` → `GET /api/caja/panel`.
  - `ConsultarCodigoCaja(ctx, codigo)` → `GET /api/caja/ticket/codigo/{codigo}` (resuelve `01`–`09` y PLU `100`–`399`, devolviendo `404 generico_no_cargado`/`plu_no_cargado` o `409 pesable_sin_precio`).
  - `AgregarPesable(ctx, pedido)` → `POST /api/caja/ticket/pesables` (`producto_id` + exactamente uno de `gramos_milesimas` o `importe_centavos`).
  - `AgregarProductoPorID(ctx, pedido)` → `POST /api/caja/ticket/productos` (`producto_id` + `multiplicador`, para `NORMAL` en `Más usados`).
  - `EscanearCodigo`: soporta PLU `100`–`399` en teclado (rechazando `multiplicador != 1` o ambos campos simultáneos) y devuelve `generico_no_cargado`/`plu_no_cargado` en lugar de `codigo_inexistente`/`no_disponible`.
- **`catalogo`**: `BuscarActivoPorPLU`, `BuscarActivoPorID`, `LeerProductosPanelPorIDs`, `ListarProductosPanel` y `RubroNombre`/`CategoriaNombre` en `ProductoParaVenta`.
- **`contabilidad`**: `MasUsadosDeTurno(ctx, q, turnoID)`.

### Frontend (Svelte 5 + TypeScript)
- **`frontend/src/lib/dinero.ts`**: aritmética entera con `BigInt` sin `float` (`importeLinea`, `gramosPorImporte`, `precioCada100g`, `parsearGramosEnteros`, `formatearKg`, `centavosAEntrada`), validada contra `testdata/dinero/pesables.json`.
- **`frontend/src/teclado/`**: habilitar `panel_pestana_1`…`panel_pestana_5` (`Alt+1`…`Alt+5`) en `acciones.ts`, `caja.ts` y ayuda `H`; agregar `esCodigoPLU`.
- **`frontend/src/lib/panel.ts` + `stores/panel.svelte.ts`**: carga `GET /api/caja/panel` al abrir turno y al reconectar WS (`RNF-03`), gestiona pestaña activa.
- **`frontend/src/components/PanelGenericos.svelte` (`RNF-09`)**: panel lateral derecho con `Más usados` (`Alt+1`) + pestañas dinámicas (`Alt+2`…`Alt+5` + clic), precios `/kg`, `/100 g` en Fiambrería, precio unitario en `NORMAL`, inactivos deshabilitados, `tabindex="-1"` para no robar foco, preparado para foto opcional en `PC-5`.
- **`frontend/src/components/ModalPesable.svelte`**: recuadro gramos (foco inicial) ↔ importe, `Tab` alterna entre ambos inputs, `ultimoEditado` decide qué enviar (`CP-40`), `tipoModal = 'pesable'` (`RN-15`), `Enter` confirma, `Esc`/`Alt+V` cancelan.
- **`frontend/src/components/ModalGenericoImporte.svelte`**: muestra código y nombre (`"02 — Pan"`).
- **`frontend/src/views/CajaPC.svelte`**: layout 2 columnas con turno abierto, `0,250 kg` sin `"x"` y `$12.000/kg`, rechazo de `N*` en pesables, foco preservado en `#campo-codigo`.

## Archivos a crear / modificar

### Nuevos
| Archivo | Propósito |
| :--- | :--- |
| `testdata/dinero/pesables.json` | Vectores compartidos Go ↔ Vitest para pesables (`ImporteLinea`, `GramosPorImporte`, `/100 g`, `CP-40`). |
| `backend/internal/pos/dominio/panel.go` | Tipos del panel lateral y función pura `ArmarPanelLateral`. |
| `backend/internal/pos/dominio/panel_test.go` | Pruebas de tabla de `ArmarPanelLateral` (`RF-63`, `RF-28`, `RF-59`, > 5 pestañas, inactivos). |
| `frontend/src/lib/panel.ts` | Cliente HTTP y tipos de `GET /api/caja/panel` y `GET /api/caja/ticket/codigo/{codigo}`. |
| `frontend/src/lib/panel.test.ts` | Pruebas Vitest de `panel.ts`. |
| `frontend/src/stores/panel.svelte.ts` | Store Svelte 5 con runas para el estado del panel y pestaña activa. |
| `frontend/src/stores/panel.svelte.test.ts` | Pruebas Vitest del store de panel. |
| `frontend/src/components/PanelGenericos.svelte` | Panel lateral derecho reutilizable (`RNF-09`). |
| `frontend/src/components/ModalPesable.svelte` | Recuadro bidireccional gramos ↔ importe (`RF-63`, `RN-06`, `CP-40`, `RN-15`). |
| `frontend/e2e/caja-pesables.spec.ts` | Suite E2E Playwright (`HU-02`, `HU-18`, `CP-40`, `CP-46`, `RN-15`, `Supr`, `N*`, `Más usados`). |

### Modificados
| Archivo | Propósito |
| :--- | :--- |
| `backend/internal/shared/dinero/dinero_test.go` | Validar `testdata/dinero/pesables.json`. |
| `backend/internal/catalogo/servicio/{servicio,productos}.go` | Ampliar `ProductoParaVenta`, sumar `ProductoPanel` y consultas de PLU/ID/panel. |
| `backend/internal/catalogo/adaptadores/sqlite/{productos,codigos,respaldo_test}.go` | Consultas SQLite de PLU, por ID y panel con rubro/categoría + pruebas. |
| `backend/internal/contabilidad/servicio/{turno,turno_test}.go` | Agregar y probar `MasUsadosDeTurno(ctx, q, turnoID)`. |
| `backend/internal/pos/dominio/{errores,ticket,ticket_test}.go` | Errores específicos, `AgregarPesablePorGramos`/`PorImporte`, `SuprimirItem` completo en pesable/genérico + pruebas. |
| `backend/internal/pos/servicio/{servicio,ticket,ticket_test}.go` | Puertos y casos de uso de panel, consulta de código, pesables y producto por ID + pruebas. |
| `backend/internal/pos/adaptadores/{catalogo,contabilidad,falso}/adaptador*.go` | Implementar nuevos métodos en adaptadores reales y falsos. |
| `backend/internal/pos/adaptadores/http/{rutas,ticket,ticket_test}.go` | Nuevos endpoints HTTP JSON, mapeo `404`/`409` y pruebas. |
| `backend/cmd/server/venta_test.go` | Prueba de proceso end-to-end del backend (`run` real). |
| `frontend/src/lib/{dinero,dinero.test,ticket,ticket.test}.ts` | Espejos `BigInt` con vector compartido + métodos `agregarPesable`/`agregarProducto`. |
| `frontend/src/teclado/{acciones,caja,caja.test}.ts` | Habilitar `panel_pestana_1`…`panel_pestana_5` y `esCodigoPLU`. |
| `frontend/src/stores/{ticket.svelte,ticket.svelte.test}.ts` | Acciones de consulta de código, pesables y producto del panel. |
| `frontend/src/components/ModalGenericoImporte.svelte` | Título con código y nombre (`"02 — Pan"`). |
| `frontend/src/views/CajaPC.svelte` | Layout 2 columnas, `PanelGenericos`, `ModalPesable`, `Alt+1..5`, formato `0,250 kg` sin `"x"`, `N*` y foco. |
| `frontend/e2e/caja-ticket.spec.ts` | Actualizar test transitorio de `101` (`"No hay un pesable cargado con el PLU 101."`). |
| `docs/decisiones/0014-panel-lateral-pesables.md` | (F6) ADR de diseño de `T-PC1-12`. |
| `CHANGELOG.md` | (F6) Entrada de `T-PC1-12`. |

## Plan de pruebas

> Diseñado por `qa-pruebas` (F2). Todas las pruebas corren con base SQLite en `t.TempDir()`, puerto `Reloj` falso, adaptadores falsos y sin red externa (`RNF-03`), sin `time.Sleep`, sin `/var/lib/pos`, sin impresora real ni credenciales externas.

### 1. Matriz de pruebas trazadas a requisitos y casos de prueba

Vector compartido Go ↔ frontend: `testdata/dinero/pesables.json` (casos exactos `ImporteLinea`, `GramosPorImporte`, `/100 g`, bordes `0 g` / `0,5 g`, negativos `−2,5 → −3` y `CP-40` verificando que `$1.000 / $12.000/kg → 83 g` no recalcula a `$996`).

| Archivo de prueba | Nombre de prueba / casos clave | Tipo | IDs que cita |
| :--- | :--- | :--- | :--- |
| `backend/internal/shared/dinero/dinero_test.go` | `TestPesablesVectorCompartido_RN06_CP40`: lee `testdata/dinero/pesables.json`; `$12.000/kg × 250 g = $3.000` (`HU-02`), `$1.000` a `$12.000/kg → 83 g` sin recálculo a `$996` (`CP-40`), `/100 g` en Fiambrería (`$12.000/kg → $1.200`), redondeo mitad lejos de cero (`2,5 → 3`, `−2,5 → −3`), borde `0,5 g → 1 g` vs `< 0,5 g → 0 g`, desbordes sin `float`. | tabla Go | `// RF-29, RF-63, RN-06, RNF-12, CP-40, HU-02` |
| `backend/internal/catalogo/servicio/productos_test.go` | `TestCatalogo_PanelYConsultasPLU_RF63`: `BuscarActivoPorPLU` (activo con `RubroNombre`/`CategoriaNombre`, dado de baja devuelve `false`), `BuscarActivoPorID` (activo vs baja), `ListarProductosPanel` (solo `PRECIO_LIBRE` + `PESABLE` activos con categoría/rubro activos), `LeerProductosPanelPorIDs` (conserva IDs dados de baja con `Activo=false` para `Más usados`). | integración SQLite | `// RF-28, RF-59, RF-63, RN-17, RN-20, HU-02` |
| `backend/internal/catalogo/adaptadores/sqlite/respaldo_test.go` | `TestRespaldo_PLUActivoUnicoYReutilizableTrasBaja_RF63`: índice `producto_plu_activo` rechaza PLU duplicado entre activos y permite reutilizarlo tras baja lógica (`activo = 0`). | integración SQLite | `// RF-59, RF-63, RN-20` |
| `backend/internal/contabilidad/servicio/turno_test.go` | `TestMasUsadosDeTurno_EnLectura_RF63`: `MasUsadosDeTurno(ctx, q, turnoID)` dentro de lectura externa respeta el orden de `posicion` fijado al abrir, refleja bajas posteriores (`activo=false`) y falla si el turno no coincide o está cerrado. | integración SQLite | `// RF-20, RF-59, RF-63` |
| `backend/internal/pos/dominio/panel_test.go` | `TestArmarPanelLateral_PestanasYOrden_RF63`: `Más usados` primero según `posicion` (con inactivos `activo:false` y `NORMAL` sin código con precio), pestañas dinámicas por `CATEGORIA` activa con `PRECIO_LIBRE`/`PESABLE` (`Fiambrería` → `Panadería` → `Verdulería` → alfabético), `> 5` pestañas (primeras 5 mapeadas a `Alt+1`..`Alt+5`, resto accesible por clic), catálogo vacío de pesables (solo genéricos `01`–`06`, excluye `General` vacía), orden interno (`PRECIO_LIBRE` por código, luego `PESABLE` por PLU). | tabla Go | `// RF-28, RF-59, RF-63, HU-02, RNF-07, RNF-12` |
| `backend/internal/pos/dominio/ticket_test.go` | `TestAgregarPesablePorGramos_RN06_HU02`: `$12.000/kg × 250 g = $3.000`, `rubro_id`, `CostoEstimado` (`RN-17`), bordes `1 g` y `1.000.000 g` aceptados, `0 g` / `<0` / `>1.000.000 g` / `ErrPesableSinPrecio` rechazados, **no agrupa** líneas `PESABLE` (`RF-60`), `Unidades()` = `4` para `Coca x3 + Jamón 250 g` (`RF-68`, `HU-18`).<br>`TestAgregarPesablePorImporte_RF29_RN06_CP40`: `CP-40` (`$1.000 → 83 g`, `ImporteCentavos = 100_000` sin recalcular), `HU-02` (`$3.000 → 250 g`), rechaza `<= $0`, `> MaxImporteCentavos` y monto que redondea a `0 g` (`$1` en `$12.000/kg`); acepta borde `0,5 g → 1 g`; no agrupa.<br>`TestSuprimirItem_PesableYGenerico_RN21`: `Supr` sobre `PESABLE` `1.500 g` (`> 1 kg`), `PESABLE` por importe (`83 g`, `$1.000`) y `GENERICO` borra la línea completa (`CantidadMilesimas = 0`, `ImporteCentavos = 0`), reajusta `UltimoItemID` y totales. | tabla Go | `// RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-17, RN-20, RN-21, RNF-12, HU-02, HU-18, CP-40` |
| `backend/internal/pos/servicio/ticket_test.go` | `TestPanelLateral_ArmadoYEstados_RF63`, `TestConsultarCodigoCaja_RN20`, `TestAgregarPesable_PorGramosEImporte_RF29_CP40`, `TestAgregarProductoPorID_NormalDesdeMasUsados_RF63`, `TestSuprimirItem_PesableMasDe1KgAuditado_RN21`. | integración SQLite | `// RF-01, RF-05, RF-20, RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-05, RN-06, RN-17, RN-20, RN-21, RNF-03, RNF-12, RNF-15, HU-02, HU-18, CP-40` |
| `backend/internal/pos/adaptadores/http/ticket_test.go` | Amplía seguridad (`401`/`403`/`405`) con las 4 rutas nuevas; `TestGetPanel_200YOrden_RF63`, `TestGetCodigoCaja_200YErrores_RN20`, `TestPostPesables_GramosEImporte_RF29_CP40`, `TestPostProductosPanel_200YValidacion_RF63`, `TestPostSuprimirItem_PesableCompleto_RN21`. | HTTP (`httptest`) | `// RF-01, RF-05, RF-20, RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-17, RN-20, RN-21, RNF-04, RNF-12, RNF-15, HU-02, HU-18, CP-40` |
| `backend/cmd/server/venta_test.go` | `TestRun_PanelYPesablesCP40YReinicio_RF63`: `run` real con apertura, panel, pesable por gramos y `CP-40`, genérico `02`, `unidades` (`HU-18`), reinicio verificando persistencia exacta de `$1.000`/`83 g` y `Supr` completo auditado. | proceso `cmd/server` | `// RF-05, RF-20, RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-20, RN-21, RNF-03, RNF-04, RNF-12, HU-02, HU-18, CP-40` |
| `frontend/src/lib/dinero.test.ts` | `pesables: vectores compartidos con Go` (`testdata/dinero/pesables.json`), `importeLinea`, `gramosPorImporte` (`CP-40`), `precioCada100g`, `parsearGramosEnteros`, `formatearKg`, `centavosAEntrada` y guardia sin `float`. | Vitest | `// RF-29, RF-63, RN-06, RNF-12, CP-40, HU-02` |
| `frontend/src/lib/panel.test.ts` | `panel API`: parseo de `GET /api/caja/panel` y `GET /api/caja/ticket/codigo/{codigo}`, errores `404`/`409`, sin reintentos. | Vitest | `// RF-28, RF-29, RF-59, RF-63, RN-20, RNF-12, HU-02` |
| `frontend/src/lib/ticket.test.ts` | `ticket API: agregarPesable y agregarProducto`: cuerpo exacto (`gramos_milesimas` o `importe_centavos`, `CP-40`), enteros estrictos, sin reintentos. | Vitest | `// RF-29, RF-60, RF-63, RF-68, RN-06, RNF-12, HU-02, CP-40` |
| `frontend/src/stores/panel.svelte.test.ts` | `panel store`: ciclo de turno, recarga WS (`RNF-03`), `seleccionarPestana` (`Alt+1`..`Alt+5` y adicionales). | Vitest | `// RF-28, RF-63, RF-27, RNF-03, HU-02` |
| `frontend/src/stores/ticket.svelte.test.ts` | `ticket store`: consulta `01`–`09`/`100`–`399`, `07`/`199` sin alta rápida, `3*101` rechazado, `agregarPesable`, `agregarProductoPanel` (`NORMAL` con `N*`), `suprimirSeleccionado` en `PESABLE`. | Vitest | `// RF-28, RF-29, RF-31, RF-59, RF-60, RF-63, RF-68, RN-06, RN-20, RN-21, HU-02, HU-18, CP-40` |
| `frontend/src/teclado/caja.test.ts` | `Alt+1`..`Alt+5` → `panel_pestana_1`..`panel_pestana_5` (`CP-46`), aislamiento en `ModalPesable`, `esCodigoPLU`. | Vitest | `// RF-27, RF-63, RN-15, RN-20, CP-46, RNF-16, HU-02` |
| `frontend/e2e/caja-ticket.spec.ts` | Regresión `CP-01`, `CP-02`, `RF-05` + actualización `101`/`07` no cargados sin alta rápida. | Playwright E2E | `// RF-01, RF-05, RF-27, RF-28, RF-31, RF-60, RF-68, RN-15, RN-20, RNF-01, RNF-03, CP-01, CP-02` |
| `frontend/e2e/caja-pesables.spec.ts` | `HU-02` completo (gramos, importe exacto, `CP-40` con reload y borde `0 g`), `HU-18` contador `4` unidades, `Supr` completo en `1,500 kg`, `02 — Pan` desde panel con `2*`, `N*` rechazado en pesable, `Más usados` (`NORMAL` y baja deshabilitada), `> 5` pestañas, `RN-15` lector en `ModalPesable`, ayuda `H` (`CP-46`), 0 requests externas. | Playwright E2E | `// RF-01, RF-05, RF-27, RF-28, RF-29, RF-31, RF-59, RF-60, RF-63, RF-68, RN-06, RN-15, RN-17, RN-20, RN-21, RNF-01, RNF-03, RNF-16, CP-01, CP-40, CP-46, HU-02, HU-18` |

### 2. Pruebas transitorias de `T-PC1-10` / `T-PC1-11` que se actualizan

| Archivo | Prueba existente | Nuevo comportamiento esperado |
| :--- | :--- | :--- |
| `backend/internal/pos/servicio/ticket_test.go` | `TestTicket_EscanearRN20_OrdenYProductosDeBaja` | `"101"` sin cargar → `404 plu_no_cargado`; `"07"` sin cargar → `404 generico_no_cargado`; lector con `"101"` sigue en `codigo_inexistente`. |
| `backend/internal/pos/adaptadores/http/ticket_test.go` | `TestPostEscanear_CodigosEstadoYValidacion` | `{"codigo":"101","origen":"teclado"}` sin pesable → `404 plu_no_cargado` (y `"07"` → `404 generico_no_cargado`). |
| `frontend/src/teclado/caja.test.ts` | `ACCIONES_IMPLEMENTADAS` y `no_disponible` | Suma `'panel_pestana_1'`…`'panel_pestana_5'` a `ACCIONES_IMPLEMENTADAS`; `Alt+1` y `Alt+5` pasan a acciones activas. |
| `frontend/e2e/caja-ticket.spec.ts` | `código reservado 100-399` | Espera `"No hay un pesable cargado con el PLU 101."` (sin *"Crear producto ahora"*), ticket intacto; `caja-pesables.spec.ts` deja el PLU `101` dado de baja al terminar. |

### 3. Comandos de verificación y checklist manual (*Acepta*)

```bash
make test
make lint
make test-e2e
python3 scripts/agentes/guardarrailes.py --base 95da1b0d3a7823d9a2624556be41fb42c5794298
python3 scripts/agentes/trazabilidad.py --tarea T-PC1-12 --estricto
python3 scripts/agentes/trazabilidad.py --etapa PC-1
```

**Checklist manual (`HU-02` `@PC-1` y `CP-40`):**
1. Con turno abierto, ver panel derecho (`Más usados` `Alt+1` + categorías dinámicas `Alt+2`…`Alt+5` y clic si hay > 4); con `101 Jamón cocido` `$12.000/kg` en `Fiambrería`, confirmar `$12.000/kg`, `$1.200 / 100 g` y `PLU 101`.
2. Tocar `101` (o `101` + `Enter`) → foco en **gramos**, ingresar `250` → `$3.000` → `Enter` agrega `0,250 kg` (sin `"x"`) y vuelve foco a `Código`.
3. Abrir `101`, `Tab` a **importe**, ingresar `3000` → `250 g` (`$3.000`). Repetir con `1000` → `83 g` y línea de **`0,083 kg` por `$1.000`** exacto (no `$996`), incluso tras `F5`.
4. Confirmar contador `4` unidades (`Coca x3 + Jamón`), `Supr` borrando `1,500 kg` entero, `02 — Pan` desde panel con `2*`, y lector ignorado dentro de `ModalPesable` con `"Cerrá esta ventana antes de escanear."`.

## Riesgos y mitigaciones
- **Recálculo accidental en `CP-40`:** `ModalPesable` envía solo `importe_centavos` cuando `ultimoEditado === 'importe'` y `POST /api/caja/ticket/pesables` rechaza ambos campos simultáneos.
- **Aritmética flotante en TS:** `BigInt` en `frontend/src/lib/dinero.ts` + vector compartido `testdata/dinero/pesables.json`.
- **Robo de foco / `Tab`:** `tabindex="-1"` en el panel, `enfocarCampo()` al cerrar/tocar, `retenerFoco` y captura local de `Tab` en `ModalPesable`.
- **Pruebas transitorias de `T-PC1-10`:** actualizar explícitamente las expectativas de `101` y `ACCIONES_IMPLEMENTADAS`.

## Revisores previstos (F4)
- `revisor-alcance`, `revisor-dinero`, `revisor-datos`, `revisor-caja`, `verificador`.

## Fuera de alcance
- Etiquetas EAN-13 de balanza y exportación PLU (`T-PC4-01`), balanza serie (`K`), búsqueda `A`/`M`/`B` y consultor `V` (`T-PC1-13`), tickets en espera (`T-PC1-14`), clientes/cc (`T-PC1-15`), cobro (`T-PC1-16`), impresión/cajón (`T-PC1-17`), ABM de pesables/PLU (`T-PC1-20`), edición de genéricos (`T-PC1-24`), carga real del catálogo (`T-PC1-28`), fotos (`T-PC5-04`/`T-AND3-01`), Ofertas (`T-PC5-01`).
