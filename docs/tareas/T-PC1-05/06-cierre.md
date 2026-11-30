# Cierre — T-PC1-05, parte a

Estado: listo para cerrar la parte a. La tarea **no** está completa (falta la parte b: códigos de barras con pack y proveedores). Sigue sin tildarse en `docs/PLAN_IMPLEMENTACION.md`.

## Qué se hizo
- Catálogo por API en `backend/internal/catalogo/` (dominio, servicio, adaptadores SQLite y HTTP), montado en `cmd/server` bajo `ProtegerOrigen`.
- Rubros (4: Almacén, Fiambrería, Panadería, Verdulería) y categorías (5, con «General» en Almacén), todos con margen objetivo provisorio del 30%.
- Productos `NORMAL`, `PRECIO_LIBRE` (genéricos 01 a 06, margen estimado 30%) y `PESABLE` (PLU 100 a 399, precio por kg). Alta, modificación completa (`PUT`), baja y reactivación por `POST`. No hay `DELETE`.
- Unicidad entre activos de referencia, código genérico y PLU. Nombres de rubro y categoría sin distinguir mayúsculas (sí distingue acentos).
- Historial de precio y costo, origen `MANUAL`, solo de agregado (triggers que rechazan `UPDATE` y `DELETE`). La auditoría `PRECIO_CAMBIADO` y `COSTO_CAMBIADO` se escribe en la misma transacción.
- Cambios de precio o costo sin PIN en la acción, pero exigen que el Dueño tenga PIN cargado: si no, responde 409 `falta_dueno`. Lo que no se audita (alta, nombre, margen) funciona igual.
- Migración `backend/migrations/0002_catalogo.sql` con el esquema de 7.2 del catálogo, incluidas `codigo_barra` y `proveedor` (la parte b las usa).
- ADR `docs/decisiones/0007-modulo-catalogo.md`, aceptada por el Dueño en el cierre. Fila del índice actualizada.
- Correcciones de las dos rondas de revisión incorporadas (hallazgos 1, 2 y 4 a 9).

Verificación (detalle en `05-verificacion.md`):
- `make test`: 1259 pruebas y subpruebas, 0 fallas.
- `make lint`: en verde.
- `guardarrailes.py`: 0 errores. Un aviso heredado de T-PC1-04 (log que registra la carpeta de secretos, no la clave).
- Trazabilidad: RF-37 y RF-59 cubiertos. RF-54 (parte) con pruebas. RF-34 y RF-66 quedan para la parte b.
- Prueba manual contra un servidor temporal: todo como se esperaba.

## Qué quedó fuera
- Parte b: códigos de barras con precio de pack (RF-34, con `DELETE` real) y ABM de proveedores (RF-66).
- Uso del pack al escanear (T-PC1-10) y búsqueda por código (RN-20, T-PC1-10).
- Venta de genéricos (T-PC1-12) y pantallas de productos (T-PC1-20).
- `CUIT_RUBRO` (PC-3).
- Columnas diferidas: `controla_stock`, `stock_milesimas`, `foto_path` y `nota_vencimiento` (productos), y `controla_stock` (categorías). Las agrega la migración de su etapa.
- Escenarios `@PC-1` completos: ninguno. Quedan probadas las precondiciones de HU-01, HU-02 y HU-06.

## Pendientes
1. **Historial del precio de pack, antes de publicar `backend/migrations/0002_catalogo.sql`.** Hoy el cambio de precio de pack (`PRECIO_PACK_CAMBIADO`, parte b) se audita pero no queda en `HISTORIAL_PRECIO`, porque el campo de esa tabla no admite ese valor. El criterio 14 del plan lo aprobó así. Antes de publicar hay que confirmarlo o pedir que se agregue el valor al campo. Una vez publicada, la migración no se edita: un cambio sería `0003`. No confundir con la propuesta 0002 (redondeo).
2. **Tope máximo de importes, antes de T-PC1-06.** Hoy no hay tope para precios, costos ni importes; solo el margen tiene máximo (1.000.000 pb). El documento maestro no lo define. Lo decide el Dueño antes de que el importador cargue datos de StarPOS.
3. **Pantalla de Proveedores sin tarea en el plan** (ya señalado en 01-analisis.md). Decidir si se agrega una tarea.
4. **Genéricos sin PIN**: el plan lo deja para T-PC1-24 (deuda anotada).
5. **Para la parte b**: la resolución 3 (cambiar de NORMAL a otro tipo con códigos) toca `ModificarProducto`; `Repositorio.base` no tiene uso (hallazgo 10); y el `PUT` pisa cambios hechos en paralelo por otro usuario hasta que llegue el control de versión (AND-1).
6. **ADR 0007**: aceptado con el cierre de la parte a.

## Entrada de CHANGELOG
Ya está en `CHANGELOG.md` (sección «Sin publicar», «Agregado»). Se revisó contra el código y no hace falta cambiarla. Texto actual:
```markdown
- T-PC1-05 (primera parte): ya existe el catálogo de productos, por ahora solo por la API, sin pantallas. Trae cuatro rubros (Almacén, Fiambrería, Panadería y Verdulería), cada uno con su categoría y una «General» en Almacén, todas con un margen objetivo provisorio del 30%. También trae los genéricos de precio libre 01 Fiambres, 02 Pan, 03 Facturas, 04 Verdulería, 05 Huevos y 06 Oferta, con margen estimado del 30%. Se pueden dar de alta, modificar, dar de baja y reactivar productos, rubros y categorías. No se puede repetir la referencia, el código genérico ni el PLU entre productos activos; si uno está dado de baja, su código queda libre. Del 01 al 09 están reservados para genéricos y del 100 al 399 para PLU de pesables. Cada cambio de precio, precio por kilo o costo queda en el historial del producto y en el registro de auditoría, con fecha y usuario, y ese historial no se puede editar ni borrar. Mientras no cargues el PIN del Dueño (`pos-server dueno-pin`; en desarrollo, `make dev-pin`), los cambios de precio y de costo se rechazan con el aviso «Primero configurá el PIN del Dueño». Cargar productos o cambiarles el nombre sí anda. Los proveedores y los códigos de barras llegan en la segunda parte.
```

## Mensaje de commit propuesto
```text
T-PC1-05: catálogo y genéricos por API (parte a)

Agrega rubros, categorías y productos (normales, genéricos y pesables)
con alta, modificación, baja y reactivación por API. Unicidad de
referencia, código genérico y PLU entre activos. Historial de precio y
costo, y auditoría en la misma transacción. Migración 0002_catalogo.sql
con el esquema completo del catálogo (incluye proveedor y códigos de
barras, para la parte b). ADR 0007 aceptado.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```
Nota: la plantilla de la tarea sugiere «catálogo y proveedores por API», pero los proveedores son de la parte b. Por eso el título dice «catálogo y genéricos».

## Pasos [Persona]
El plan no marca pasos [Persona] para T-PC1-05. Para aprobar el criterio *Acepta*, el Dueño corre el bloque de prueba de `05-verificacion.md`:
1. Con el programa cerrado, `make dev-pin` (si ya hay PIN, no lo cambia). Después `make dev` y dejarlo abierto.
2. Desde otra terminal, ejecutar el bloque de `curl`.

Usa `./.dev-data`, no `/var/lib/pos`. Si ya cargó un producto con PLU 101, el alta da 409.

## Aprobación
- Dueño aprobó: sí (2026-11-30) · Commit: el que lleva este archivo (parte a)
