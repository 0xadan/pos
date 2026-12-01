# Revisión — T-PC1-06 Importador StarPOS (CSV)

## Ronda 1 (2026-12-01)

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 1 |
| `revisor-dinero` | CAMBIOS REQUERIDOS | 0 | 1 | 2 |
| `revisor-seguridad` | CAMBIOS REQUERIDOS | 0 | 1 | 1 |
| `revisor-datos` | CAMBIOS REQUERIDOS | 0 | 1 | 2 |

### Hallazgos consolidados (Ronda 1)
1. **[IMPORTANTE — `revisor-dinero`]** `backend/internal/catalogo/dominio/importador.go:850-879,1057-1077`: cuando la columna `costo` no está mapeada o la celda está vacía (`inf.costoStr == ""`), `actualizar_existentes=true` pisa el `CostoCentavos > 0` de un producto existente llevándolo a `0`, y en `TipoPrecioLibre` agrega advertencia de actualización aunque `cambio.CostoCentavos == nil`.
   - *Resolución:* distinguir `tieneCosto := inf.costoStr != ""` para no incluir `CostoCentavos` al actualizar si no se informó; agregar advertencia en `TipoPrecioLibre` solo si `cambio.CostoCentavos != nil`; sumar prueba.
2. **[IMPORTANTE — `revisor-seguridad`]** `backend/internal/catalogo/servicio/importador.go:220-285`: `ExportarResumenStarPOSCSV` no neutraliza disparadores de fórmulas de hoja de cálculo (`=`, `+`, `-`, `@`, `\t`, `\r`) en celdas de texto (CWE-1236).
   - *Resolución:* aplicar `sanitizarCeldaCSV` a todas las celdas de texto (manteniendo enteros `strconv` intactos) y sumar pruebas en `servicio` y `http`.
3. **[IMPORTANTE — `revisor-datos`]** `backend/internal/catalogo/dominio/importador.go:1015-1139`: con `incluir_inactivos=true`, una fila `activo=N` podía actualizar precios de un producto activo existente (`actualizar_existentes=true`) o consumir `vistosRefOrig` antes de una fila activa del mismo CSV; además faltaba prueba de integración SQLite para `incluir_inactivos=true`.
   - *Resolución:* si `inf.inactivo` es `true`, no modificar un producto activo existente (tratar como `OMITIDO` sin pisar) ni bloquear `vistosRefOrig` de filas activas; sumar prueba de integración SQLite verificando `activo=0`, `deleted_at` UTC y ausencia de `codigo_barra`/`importacion_mapeo`.
4. **[MENOR — `revisor-alcance`]** Mensaje `"10 MiB"` fijo en `servicio/importador.go:31` y `http/importador.go:203` en vez de formatear desde `maxBytes`. *(Se corrige en esta vuelta.)*
5. **[MENOR — `revisor-dinero`]** Rechazo consistente de `"-0"` / `"-0.004"` en `dominio/importador.go` y chequeo previo de longitud en `ParsearCostoConIVA` antes de `TrimSpace`. *(Se corrige en esta vuelta.)*
6. **[MENOR — `revisor-seguridad`]** Agregar `X-Content-Type-Options: nosniff` en la descarga CSV de `http/importador.go:440-442`. *(Se corrige en esta vuelta.)*
7. **[MENOR — `revisor-datos`]** Agregar casos `""` para `origen` y `clave_origen` en `TestMigracion0003_ImportacionMapeo`, y unificar clave normalizada de categorías con `MismoNombre`. *(Se corrige en esta vuelta.)*

## Ronda 2 (2026-12-01)

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-dinero` | APROBADO | 0 | 0 | 0 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-datos` | APROBADO | 0 | 0 | 0 |

Todos los hallazgos de Ronda 1 (3 importantes y 6 menores) quedaron resueltos y verificados sin observaciones. F4 aprobada.
