# 0014 — Panel lateral, consulta previa de código, pesables y `Supr` completo

- Estado: aceptada (2026-12-03)
- Tarea: T-PC1-12
- Requisitos: RF-01, RF-05, RF-20, RF-27, RF-28, RF-29, RF-31, RF-59, RF-60, RF-63, RF-68, RN-06, RN-15, RN-17, RN-20, RN-21, RNF-03, RNF-07, RNF-08, RNF-09, RNF-12, RNF-16, HU-02, HU-18, CP-40, CP-46

## Contexto
`T-PC1-10` dejó funcionando el agregado de productos, packs y genéricos `01`–`09` por teclado, pero rechazaba los PLU `100`–`399` con `409 no_disponible`. Por su parte, `T-PC1-09` guardaba `caja_turno_mas_usado` al abrir el turno, pero `GET /api/caja/turno/mas-usados` en `contabilidad` devolvía un DTO mínimo sin precios ni rubro, y `TestContabilidad_NoImportaCatalogo` prohíbe acoplar `contabilidad` con `catalogo`.

Había que decidir:
1. Cómo exponer los datos completos del panel lateral sin romper fronteras hexagonales ni contratos existentes de `contabilidad`.
2. Cómo mapear las pestañas de categorías frente a `Alt+1`…`Alt+5` (`RF-63`) cuando el catálogo puede tener más de 4 categorías activas.
3. Cómo consultar `01`–`09` / `100`–`399` y agregar pesables por gramos o por importe preservando exacto el monto de `CP-40`, además de `NORMAL` sin código desde `Más usados`.
4. Cómo resolver `Supr` en líneas `PESABLE` / `GENERICO` y cómo garantizar aritmética sin `float` en el frontend.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| API del panel lateral | Endpoint unificado `GET /api/caja/panel` en `pos`, manteniendo intacto `GET /api/caja/turno/mas-usados` en `contabilidad` | Modificar `GET /api/caja/turno/mas-usados` o hacer N+1 llamadas desde el frontend | Preserva el contrato y la prueba `TestContabilidad_NoImportaCatalogo`; `pos` abre una sola instantánea `EnLectura` y orquesta ambos puertos |
| Pestañas por categoría | Pestañas dinámicas por cada `CATEGORIA` activa con `PRECIO_LIBRE` o `PESABLE` activo; `Más usados` primero (`Alt+1`), prioridad `Fiambrería`, `Panadería`, `Verdulería` + resto alfabético; `Alt+2`…`Alt+5` en las 4 primeras y adicionales por clic | 4 pestañas fijas por rubro (`Fiambrería`, `Panadería`, `Verdulería`, `Otros`) | Mantiene la separación real por categoría del catálogo sin dejar categorías ocultas ni mezclar todo bajo "Otros" (decisión del Dueño en F1) |
| Consulta `01`–`09` / `100`–`399` | `GET /api/caja/ticket/codigo/{codigo}` antes de abrir modal; `404 generico_no_cargado` / `plu_no_cargado` sin alta rápida y `409 pesable_sin_precio` si `precio_kg_centavos <= 0` | Devolver `codigo_inexistente` ofreciendo "Crear producto ahora" | Los rangos `01`–`09` y `100`–`399` son reservados y su alta vive en Configuración/Productos (`T-PC1-20`/`T-PC1-24`), no en alta rápida de caja |
| Venta de pesables | `POST /api/caja/ticket/pesables` con `producto_id` y **exactamente uno** de `gramos_milesimas` o `importe_centavos`; en venta por importe no hay tope de `1.000 kg` (solo `>= 1 g` y `<= MaxImporteCentavos`) | Enviar ambos campos calculados desde el frontend | Evita el recálculo accidental en `CP-40` (`$1.000` → `83 g` nunca se recalcula a `$996`) y mantiene asimetría explícita entre tope de gramos (`1.000 kg`) e importe (`MaxImporteCentavos`) |
| `Supr` en `PESABLE` / `GENERICO` | Borrar la línea completa (`cantidad_milesimas = 0`, `importe_centavos = 0`) sin importar peso ni modo | Restar `1.000 g` si pesa `> 1 kg` | En líneas que no se agrupan (`RF-60`) y pueden haberse vendido por importe, restar `1 kg` recalcularía o deformaría el monto; `Supr` audita `ITEM_BORRADO` sin PIN (`RN-21`) |
| Aritmética en frontend | Enteros con `BigInt` en `frontend/src/lib/dinero.ts`, validados con el vector compartido `testdata/dinero/pesables.json` | `number` con `Math.round` / división flotante | Cumple `RNF-12` (cero `float` en importes/cantidades) y asegura paridad bit a bit con `shared/dinero` |

## Decisión
1. **Endpoint unificado `GET /api/caja/panel` en `pos`:**
   - `contabilidad` conserva intacto `GET /api/caja/turno/mas-usados` y suma `MasUsadosDeTurno(ctx, q, turnoID)` para lectura transaccional desde `pos`.
   - `catalogo` suma `BuscarActivoPorPLU`, `BuscarActivoPorID`, `LeerProductosPanelPorIDs`, `ListarProductosPanel` y expone `RubroNombre`/`CategoriaNombre` en `ProductoParaVenta`.
   - `pos/servicio.PanelLateral` abre una transacción `EnLectura`, obtiene los `Más usados` del turno, los enriquece por `Catalogo`, lista `PRECIO_LIBRE` y `PESABLE` activos y delega la composición en la función pura `dominio.ArmarPanelLateral`.
2. **Ordenamiento, pestañas y atajos del panel:**
   - `Más usados` va primero (`Alt+1`) respetando la `posicion` fijada al abrir el turno, incluyendo dados de baja (`activo: false`) y `NORMAL` sin código con su `precio_venta_centavos`.
   - Las categorías activas (de rubro activo) con al menos un `PRECIO_LIBRE` o `PESABLE` activo se ordenan con prioridad `Fiambrería`, `Panadería`, `Verdulería` y el resto en orden alfabético (`strings.ToLower`, desempate `categoria_id`). Dentro de cada categoría van primero `PRECIO_LIBRE` por `codigo_generico` y luego `PESABLE` por `plu`.
   - Las primeras 4 categorías quedan enlazadas a `Alt+2`…`Alt+5` (resueltas dinámicamente desde `config/atajos.json` vía `teclaDe(mapa, ...)` y habilitadas en `ACCIONES_IMPLEMENTADAS` / ayuda `H`); las adicionales se eligen por clic o toque. En `PC-1` los botones no llevan foto (`PanelGenericos.svelte` recibe la prop opcional `fotosPorProducto` para `PC-5`).
3. **Consulta previa y nuevos endpoints del ticket:**
   - `GET /api/caja/ticket/codigo/{codigo}` resuelve `01`–`09` y `100`–`399` por teclado; devuelve `404 generico_no_cargado` / `plu_no_cargado` sin alta rápida y `409 pesable_sin_precio` si `precio_kg_centavos <= 0`.
   - `POST /api/caja/ticket/pesables` exige `producto_id` y exactamente uno de `gramos_milesimas` (`1..1.000.000 g`) o `importe_centavos` (`> 0`, `<= MaxImporteCentavos`, que redondee a `>= 1 g`, **sin tope de `1.000 kg`** en venta por importe). Preserva exacto `ImporteCentavos` en `CP-40`, nunca agrupa (`RF-60`) y congela `CostoEstimado` (`RN-17`). No aplica `N*`.
   - `POST /api/caja/ticket/productos` agrega un `NORMAL` activo por `producto_id` desde `Más usados`, respetando `N*`.
4. **`Supr`, frontend `BigInt` y `ModalPesable`:**
   - `SuprimirItem` en `pos/dominio/ticket.go` borra la línea completa (`cantidad = 0`, `importe = 0`) cuando el ítem es `PESABLE` o `GENERICO` y registra `ITEM_BORRADO` sin PIN (`RN-21`).
   - `frontend/src/lib/dinero.ts` implementa `importeLinea`, `gramosPorImporte`, `precioCada100g`, `parsearGramosEnteros`, `formatearKg` y `centavosAEntrada` con `BigInt` validado contra `testdata/dinero/pesables.json`.
   - `ModalPesable.svelte` (`tipoModal = 'pesable'`, `RN-15`) alterna foco con `Tab` entre gramos e importe, envía solo el campo indicado por `ultimoEditado` (`CP-40`), valida `precioKgCentavos > 0` y conserva `textoGramos`, `textoImporte`, `ultimoEditado` y `errorLocal` ante restauraciones de `lectorDom` tras ráfagas ignoradas.

## Consecuencias
- Sin nuevas migraciones SQLite ni nuevos eventos de outbox; usa el esquema existente (`0002`, `0005`, `0006`).
- `PanelGenericos.svelte` queda reutilizable (`RNF-09`) y listo para sumar fotos en `T-PC5-04`.
- Se actualizaron las pruebas transitorias de `T-PC1-10` que esperaban `409 no_disponible` / `"próxima versión"` al ingresar `101 + Enter`.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
Quitar los métodos agregados en `catalogo`, `contabilidad/MasUsadosDeTurno`, `pos/dominio/panel.go` y las rutas `GET /api/caja/panel`, `GET /api/caja/ticket/codigo/{codigo}`, `POST /api/caja/ticket/pesables` y `POST /api/caja/ticket/productos` en `pos`, restaurando `ErrNoDisponible` para PLU `100`–`399` y el comportamiento anterior de `SuprimirItem`. En el frontend, quitar `lib/panel.ts`, `stores/panel.svelte.ts`, `PanelGenericos.svelte`, `ModalPesable.svelte` y deshabilitar `panel_pestana_1`…`5` en `teclado/acciones.ts`. No hay migraciones que deshacer.
