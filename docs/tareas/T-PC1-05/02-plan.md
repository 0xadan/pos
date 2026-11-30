# Plan — T-PC1-05 Catálogo y proveedores

Criterios 4–25 de `01-analisis.md` incluidos, con los ajustes de acá.

## Partes
- **a:** migración completa (seis tablas), rubros, categorías, productos, genéricos, historial y auditoría.
- **b:** códigos de barras con pack, proveedores y `proveedor_id` del producto.

## Archivos
| Archivo (`backend/`) | Parte | Para qué |
| :--- | :--- | :--- |
| `migrations/0002_catalogo.sql` | a | Tablas, índices, triggers, datos iniciales. |
| `internal/catalogo/dominio/producto.go` | a | Tipos y reglas por tipo, formato de referencia, rangos reservados, cambio de tipo, marca. |
| `internal/catalogo/dominio/rubro.go` | a | `Rubro`, `Categoria`, nombres sin distinguir mayúsculas (con acentos). |
| `internal/catalogo/dominio/historial.go` | a | `CampoPrecio`, `OrigenPrecio` (5 de 7.2), `CambiosDePrecio(antes, despues)`. |
| `internal/catalogo/dominio/errores.go` | a | Errores con código de API y mensaje en rioplatense. |
| `internal/catalogo/servicio/{servicio,rubros,productos}.go` | a | `Servicio`, `Actor`, `Acciones()`, ABM; historial y auditoría en la misma transacción; `CambiarPrecios(…, origen)`. |
| `internal/catalogo/adaptadores/sqlite/{rubros,productos,historial}.go` | a | Consultas sobre `db.Ejecutor`; lecturas por el pool. |
| `internal/catalogo/adaptadores/http/{rutas,rubros,productos}.go` | a | Handlers y traducción de errores. |
| `internal/shared/servidor/json.go` (nuevo), `servidor.go` | a | `LeerJSON` (64 KiB, campos desconocidos rechazados), respuestas y errores; `NuevoMux` acepta registradores. |
| `cmd/server/{inicio,main}.go` | a | Acciones de auditoría, dispositivo «Caja PC», rutas bajo `ProtegerOrigen`. |
| `docs/decisiones/0007-modulo-catalogo.md` | a | ADR. |
| `internal/catalogo/dominio/{codigo_barra,proveedor}.go` | b | Pack; proveedor. |
| `internal/shared/cuit/cuit.go` | b | Dígito verificador (lo reutiliza PC-3). |
| `internal/catalogo/servicio/{codigos,proveedores}.go`, `productos.go` | b | Códigos (agregar, mover, quitar, pack auditado), ABM de proveedores, `proveedor_id` activo. |
| `internal/catalogo/adaptadores/{sqlite,http}/{codigos,proveedores}.go` | b | Persistencia y API. |
| `CHANGELOG.md` | a, b | Cambios visibles. |

Puertos: solo `Reloj`. Sin dependencias nuevas, sin outbox, sin estados, sin frontend.

## Migración `0002_catalogo.sql`
`STRICT`, fechas con el `CHECK GLOB` de 0001.
- `rubro`(id, nombre, 3 fechas): único `nombre NOCASE WHERE deleted_at IS NULL`.
- `categoria`(id, rubro_id, nombre, margen_objetivo_pb ≥0, fechas): único `(rubro_id, nombre NOCASE) WHERE deleted_at IS NULL`.
- `proveedor`(columnas 7.2, fechas): cuit NULL o 11 dígitos; `activo=0` ⇔ `deleted_at` no nulo; nombre único entre activos.
- `producto`(7.2 sin columnas futuras): `referencia` NULL o 1–20 dígitos fuera de `01`–`09`/`100`–`399`; `codigo_generico` `0[1-9]`; `plu` 100–399; CHECK por tipo; importes ≥0; costo NOT NULL DEFAULT 0; `categoria_id` NOT NULL; `activo`/`deleted_at`; índices únicos parciales `WHERE activo=1`.
- `codigo_barra`(codigo PK 1–20 dígitos, producto_id, unidades_por_pack ≥1 DEFAULT 1, precio_pack NULL o ≥0 solo con unidades >1): quitar es `DELETE` real.
- `historial_precio`(7.2 + created_at): valores NULL = no aplicaba; anterior ≠ nuevo; triggers sin reemplazo/update/delete.
- Triggers `_sin_delete` en rubro, categoria, producto, proveedor.
- Datos: 4 rubros; 5 categorías (margen_objetivo 3000 provisorio); genéricos 01–06 con 3000 pb, costo estimado 0.
- No se crean `controla_stock`, `stock_milesimas`, `foto_path`, `nota_vencimiento` (los agrega su etapa).

## API (`/api`)
JSON con `*_centavos` y `*_pb`; modificar con `PUT` completo; baja lógica por `POST …/baja`, y `…/reactivar`.
- a: `rubros`, `categorias` (`?rubro_id=`), `productos` (filtros `tipo`, `categoria_id`, `incluir_bajas`, `desde_id`, `limite` ≤500; `GET {id}`), `productos/{id}/historial`. El origen por HTTP es siempre `MANUAL`.
- b: `POST productos/{id}/codigos`, `PUT|DELETE codigos/{codigo}`, `proveedores`.
- Errores: 400 `datos_invalidos`; 404 `no_existe`; 409 `referencia_repetida`, `codigo_generico_repetido`, `plu_repetido`, `codigo_barra_repetido`, `nombre_repetido`, `tiene_activos`, `padre_inactivo`.

## Reglas del servicio
Unicidad revisada dentro de la transacción de escritura (índices de respaldo → 409). Una fila de historial y una de auditoría por campo cambiado (`PRECIO_CAMBIADO`, `COSTO_CAMBIADO`; b: `PRECIO_PACK_CAMBIADO`), sin PIN, usuario Dueño y «Caja PC». `precio_actualizado_en` cambia con precio o precio/kg, no con costo. El alta no genera historial. No se da de baja rubro/categoría con hijos activos; reactivar exige padre activo y sin choques; proveedor con productos sí se puede dar de baja. Límites: nombre 1–100, marca 60, notas 500.

## ADR y propuestas
ADR 0007: paquetes del módulo, PUT completo, activo en rubro/categoría = `deleted_at` nulo, unicidad de nombres, borrado real de códigos, NULL en historial, columnas diferidas, nombres de acciones.
Propuestas opcionales: `PRECIO_PACK` en `HISTORIAL_PRECIO.campo`; aclarar "margen de la categoría" en RN-17.

## Riesgos
`NOCASE` solo ASCII (toda escritura pasa por el servicio, también el importador) · PUT completo pisa cambios concurrentes (versión en AND-1) · cambio de tipo deja precios en NULL con historial · datos iniciales provisorios, 0002 no se edita · sin sesiones toda ruta actúa como el Dueño (127.0.0.1 + Host/Origin).

## Revisores
a: alcance, verificador, datos, dinero, seguridad. b: los mismos + fiscal (CUIT).

## Fuera de alcance
Lo de `01-analisis.md`, búsqueda por texto/código, columnas futuras, sincronización PWA, edición concurrente, PIN de genéricos (T-PC1-24), precio desde costo + margen.

## Plan de pruebas
Solo Go (`make test`), SQLite en `t.TempDir()`, `Reloj` falso; cada prueba cita sus IDs. Sin Vitest ni Playwright (no toca la caja).

### Parte a (rutas bajo `backend/`)
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `migrations/{esquema,catalogo}_test.go` | tablas STRICT, 0001 intacta, sin columnas futuras; datos iniciales; CHECKs (aceptados y rechazados); índices parciales; solo agregado | 7.2, RF-59, RN-17, RN-20, RN-21 |
| `internal/catalogo/dominio/{producto,rubro,historial,errores}_test.go` | reglas por tipo, referencia (casos borde), cambio de tipo, marca y límites, nombres, `CambiosDePrecio`, mensajes | RN-20, RF-37, RF-54 |
| `internal/catalogo/servicio/{productos,genericos,rubros}_test.go` | alta sin historial; precio, precio/kg y costo con historial y auditoría; sin cambios no registra; atomicidad; unicidad y reactivación; genéricos; rubros/categorías; origen `IMPORTACION` | RF-37, RF-59, RN-21, HU-01, HU-02, HU-06 |
| `internal/shared/servidor/json_test.go` | tope, campos desconocidos, decimales en centavos, formato de error | API |
| `internal/catalogo/adaptadores/http/{productos,rubros}_test.go` | ABM, filtros, paginación, 404, historial | RF-37, RF-54 |
| `cmd/server/main_test.go`, `internal/modulos_test.go` | Host/Origin ajeno 403, acciones registradas, dominio sin infraestructura | seguridad, RNF-07 |

### Parte b
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `internal/shared/cuit/cuit_test.go` | dígito verificador, guiones | RF-66 |
| `catalogo/dominio/{codigo_barra,proveedor}_test.go` | pack, validaciones | RF-34, RF-66 |
| `migrations/catalogo_test.go` | DELETE de códigos, CHECKs de proveedor | 7.2 |
| `servicio/{codigos,proveedores}_test.go` | repetidos, mover/quitar, solo NORMAL, pack auditado, 'Distribuidora Sur', `proveedor_id` | RF-34, RF-66, RN-21, HU-20 |
| `adaptadores/http/{codigos,proveedores}_test.go` | API | RF-34, RF-66 |

Cierre: `make test` y `make lint`.

### Prueba manual (con `make dev`, 127.0.0.1:7070)
Ver rubros y genéricos; crear PLU 101 «Jamón cocido» a $12.000/kg, cambiarlo a $13.000 y ver el historial; repetir el PLU (409); (b) alta de «Distribuidora Sur» y un código con pack de 6.

## Resolución de ambigüedades (QA)
1. Sin PIN del Dueño configurado (no existe el usuario): los cambios que se auditan se rechazan con 409 `falta_dueno`, «Primero configurá el PIN del Dueño».
2. Proveedor activo se exige solo cuando `proveedor_id` cambia.
3. No se puede cambiar de NORMAL a otro tipo si tiene códigos de barras (primero se quitan).
4. Un genérico se puede dar de baja y su código queda libre.
5. Los códigos de barras también rechazan los rangos reservados (`01`–`09`, `100`–`399`).
6. CUIT: se aceptan guiones y se guarda sin ellos.
7. PUT: si falta un campo, 400 (los opcionales se mandan como `null`).
8. `limite` > 500: 400.
9. Nombres: se ignoran mayúsculas, no acentos.
10. Genéricos 05 y 06 en la categoría «Almacén».
11. Agregar un código con precio de pack también se audita.
12. CHECK `activo` ⇔ `deleted_at` en producto y proveedor.
13. Márgenes: máximo 1.000.000 pb.
14. `CATEGORIA.controla_stock` va en la lista de columnas diferidas.
