# 0007 — Módulo de catálogo: paquetes, API y esquema

- Estado: aceptada (2026-11-30). Implementada la parte (a) de T-PC1-05; la (b) suma códigos de barras y proveedores sobre el mismo esquema.
- Tarea: T-PC1-05
- Requisitos: RF-34, RF-37, RF-54 (parte), RF-59, RF-66, RN-17, RN-20, RN-21, RNF-07, documento maestro 7.2

## Contexto
T-PC1-05 crea el primer módulo de negocio con API (`internal/catalogo`). Hay que fijar cómo se reparte en paquetes, cómo es la API de escritura, cómo se marcan las bajas y la unicidad, y qué columnas de 7.2 entran ahora. El documento maestro da las tablas y las reglas, no estos detalles.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. `dominio` / `servicio` / `adaptadores/{sqlite,http}`, puerto de repositorio en `servicio` | El dominio queda sin infraestructura (RNF-07); el puerto recibe `db.Ejecutor` y compone en la misma transacción que la auditoría | El puerto vive fuera del dominio (porque `db.Ejecutor` es infraestructura) |
| B. Puerto en `dominio` con tipos propios de transacción | Puerto "puro" | Duplica `db.Ejecutor` o esconde la transacción; más código sin beneficio hoy |

## Decisión
Opción A, con estas reglas:
- **Paquetes:** `catalogo/dominio` (tipos, validaciones, errores con código de API), `catalogo/servicio` (casos de uso y el puerto `Repositorio`), `catalogo/adaptadores/sqlite` y `catalogo/adaptadores/http`. `cmd/server` arma todo y monta las rutas con `servidor.NuevoMux(version, registradores...)` bajo `ProtegerOrigen`.
- **API:** `PUT` completo. Si falta un campo o sobra uno, responde 400. Los opcionales se mandan como `null`. Las bajas son `POST …/baja` y `POST …/reactivar` (204), y `DELETE` no existe. Las listas devuelven un arreglo en orden de id. Para paginar: `desde_id` (exclusivo) y `limite` (1–500, 500 si no viene). Los cuerpos se leen con `servidor.LeerJSON`: hasta 64 KiB, sin campos desconocidos y con importes enteros.
- **Activo:** en rubro y categoría, activo quiere decir `deleted_at` nulo (no hay columna `activo`, igual que en 7.2). En producto y proveedor está la columna `activo`, con `CHECK` de que `activo = 0` si y solo si `deleted_at` no es nulo.
- **Unicidad:** el servicio la revisa dentro de la transacción de escritura. Referencia, genérico y PLU se comparan entre los activos. Los nombres de rubro y categoría (la categoría, dentro de su rubro) se comparan sin mayúsculas, también las acentuadas, pero distinguen acentos (`strings.EqualFold`). Los índices únicos parciales son el respaldo: `NOCASE` solo cubre ASCII.
- **Códigos de barras:** se quitan con un `DELETE` real (no son un maestro con baja lógica). Llevan `created_at` y `updated_at`.
- **Historial:** `NULL` en `valor_anterior` o `valor_nuevo` quiere decir que el campo no aplicaba (cambio de tipo). El anterior y el nuevo siempre son distintos, y la tabla es de solo agregado (triggers).
- **Columnas diferidas:** `controla_stock`, `stock_milesimas`, `foto_path` y `nota_vencimiento` (producto) y `controla_stock` (categoría) las agrega la migración de su etapa.
- **Auditoría:** las acciones son `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` (y en la parte b, `PRECIO_PACK_CAMBIADO`). Va una por cada campo que cambia, sin pedir el PIN, del Dueño en «Caja PC», en la misma transacción que el historial. Si no hay Dueño, o si el Dueño todavía no tiene PIN (`pin_hash` nulo, como lo deja el primer arranque), responde 409 `falta_dueno` y no cambia nada. Lo que no se audita (alta, nombre, margen) anda igual.
- **`CambiarPrecios` (contrato):** es la entrada de los orígenes que no son `MANUAL` (importador, aumento masivo, compras, boleta IA). Recibe `dominio.PreciosACambiar`, con los tres importes como punteros. Un importe `nil` **no se modifica**: no queda en 0 ni en `NULL`. Para dejar un precio en `NULL` hay que cambiar el tipo con `ModificarProducto`. El resultado (lo actual más lo enviado) se valida contra el tipo del producto, y deja historial y auditoría solo de lo que cambió. Si no se envía nada, no cambia nada y no da error. El origen tiene que ser uno de los cinco de 7.2. Por HTTP no hay origen: siempre es `MANUAL`, con `PUT` completo.
- **Maestros sin reemplazo:** rubro, categoría, proveedor y producto tienen `*_sin_delete` y `*_sin_reemplazo`. El segundo rechaza `INSERT OR REPLACE`, `REPLACE` e `INSERT OR IGNORE` sobre un id existente, aunque la conexión no tenga `recursive_triggers`, como pasa en la consola `sqlite3`.

## Consecuencias
- Cada módulo nuevo registra sus rutas con un `func(*http.ServeMux)` y suma sus acciones al catálogo de auditoría en `cmd/server/inicio.go`.
- El importador (T-PC1-06) tiene que escribir por el servicio (`CambiarPrecios` con su origen) para que se cumplan la unicidad sin distinguir mayúsculas y el historial.
- Un `PUT` completo pisa los cambios que hayan hecho otros al mismo tiempo. El control de versión llega con AND-1.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
Con una migración nueva que cambie el esquema, y el código del módulo con su propio ADR. `0002_catalogo.sql` no se edita.
