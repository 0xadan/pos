# Cierre — T-PC1-05 (partes a y b)

Estado: la parte a está cerrada y commiteada (`a2c2984`). La parte b está lista para cerrar; con ella la tarea queda completa, pero **no** se tilda en `docs/PLAN_IMPLEMENTACION.md` hasta tu aprobación (F7). Las secciones de la parte a se conservan tal cual; la de la parte b va al final.

## Parte a: qué se hizo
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

## Parte a: qué quedó fuera
- Parte b: códigos de barras con precio de pack (RF-34, con `DELETE` real) y ABM de proveedores (RF-66).
- Uso del pack al escanear (T-PC1-10) y búsqueda por código (RN-20, T-PC1-10).
- Venta de genéricos (T-PC1-12) y pantallas de productos (T-PC1-20).
- `CUIT_RUBRO` (PC-3).
- Columnas diferidas: `controla_stock`, `stock_milesimas`, `foto_path` y `nota_vencimiento` (productos), y `controla_stock` (categorías). Las agrega la migración de su etapa.
- Escenarios `@PC-1` completos: ninguno. Quedan probadas las precondiciones de HU-01, HU-02 y HU-06.

## Parte a: pendientes
1. **Historial del precio de pack, antes de publicar `backend/migrations/0002_catalogo.sql`.** Hoy el cambio de precio de pack (`PRECIO_PACK_CAMBIADO`, parte b) se audita pero no queda en `HISTORIAL_PRECIO`, porque el campo de esa tabla no admite ese valor. El criterio 14 del plan lo aprobó así. Antes de publicar hay que confirmarlo o pedir que se agregue el valor al campo. Una vez publicada, la migración no se edita: un cambio sería `0003`. No confundir con la propuesta 0002 (redondeo).
2. **Tope máximo de importes, antes de T-PC1-06.** Hoy no hay tope para precios, costos ni importes; solo el margen tiene máximo (1.000.000 pb). El documento maestro no lo define. Lo decide el Dueño antes de que el importador cargue datos de StarPOS.
3. **Pantalla de Proveedores sin tarea en el plan** (ya señalado en 01-analisis.md). Decidir si se agrega una tarea.
4. **Genéricos sin PIN**: el plan lo deja para T-PC1-24 (deuda anotada).
5. **Para la parte b**: la resolución 3 (cambiar de NORMAL a otro tipo con códigos) toca `ModificarProducto`; `Repositorio.base` no tiene uso (hallazgo 10); y el `PUT` pisa cambios hechos en paralelo por otro usuario hasta que llegue el control de versión (AND-1).
6. **ADR 0007**: aceptado con el cierre de la parte a.

## Parte a: entrada de CHANGELOG
Ya está en `CHANGELOG.md` (sección «Sin publicar», «Agregado»). Se revisó contra el código y no hace falta cambiarla. Texto actual (en la parte b se le quitó la última frase, que ya no aplica):
```markdown
- T-PC1-05 (primera parte): ya existe el catálogo de productos, por ahora solo por la API, sin pantallas. Trae cuatro rubros (Almacén, Fiambrería, Panadería y Verdulería), cada uno con su categoría y una «General» en Almacén, todas con un margen objetivo provisorio del 30%. También trae los genéricos de precio libre 01 Fiambres, 02 Pan, 03 Facturas, 04 Verdulería, 05 Huevos y 06 Oferta, con margen estimado del 30%. Se pueden dar de alta, modificar, dar de baja y reactivar productos, rubros y categorías. No se puede repetir la referencia, el código genérico ni el PLU entre productos activos; si uno está dado de baja, su código queda libre. Del 01 al 09 están reservados para genéricos y del 100 al 399 para PLU de pesables. Cada cambio de precio, precio por kilo o costo queda en el historial del producto y en el registro de auditoría, con fecha y usuario, y ese historial no se puede editar ni borrar. Mientras no cargues el PIN del Dueño (`pos-server dueno-pin`; en desarrollo, `make dev-pin`), los cambios de precio y de costo se rechazan con el aviso «Primero configurá el PIN del Dueño». Cargar productos o cambiarles el nombre sí anda. Los proveedores y los códigos de barras llegan en la segunda parte.
```

## Parte a: mensaje de commit (ya commiteado)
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

## Parte a: pasos [Persona]
El plan no marca pasos [Persona] para T-PC1-05. Para aprobar el criterio *Acepta*, el Dueño corre el bloque de prueba de `05-verificacion.md`:
1. Con el programa cerrado, `make dev-pin` (si ya hay PIN, no lo cambia). Después `make dev` y dejarlo abierto.
2. Desde otra terminal, ejecutar el bloque de `curl`.

Usa `./.dev-data`, no `/var/lib/pos`. Si ya cargó un producto con PLU 101, el alta da 409. Desde la parte b el bloque de la parte a ya no sirve tal cual: el cuerpo de producto necesita `"proveedor_id":null`. Para la parte a, usar el bloque de la parte b.

## Parte a: aprobación
- Dueño aprobó: sí (2026-11-30) · Commit: `a2c2984` (parte a)

---

## Parte b: estado

Lista para cerrar. Con esta parte la tarea completa su *Acepta*. Commit base: `a2c2984`. Sin commitear, sin tildar.

## Parte b: qué se hizo
- **Códigos de barras por API** (RF-34): `POST /api/productos/{id}/codigos` (201), `PUT /api/codigos/{codigo}` (cambia el pack o mueve el código a otro producto, 200) y `DELETE /api/codigos/{codigo}` (204, borrado real). Solo en productos `NORMAL` activos. Un producto puede tener varios códigos, cada uno con sus unidades de pack y un precio de pack opcional.
- **Reglas de códigos:** no se repite nunca (ni con un producto dado de baja); no cae en 01–09 ni en 100–399; `105`, `02`, `ABC` y un pack con precio y 1 unidad dan 400.
- **Precio de pack auditado** (`PRECIO_PACK_CAMBIADO`, RN-21): alta con precio, cambio, quitar y mover (origen y destino). Va en el registro de auditoría con el código, precio y unidades antes y después. No va a `HISTORIAL_PRECIO` (decisión del Dueño). Sin PIN del Dueño cargado, responde 409 `falta_dueno`.
- **Proveedores por API** (RF-66): `GET|POST /api/proveedores` (lista con `incluir_bajas`), `GET|PUT /api/proveedores/{id}`, `POST …/baja` y `…/reactivar` (204). Nombre único entre activos sin mayúsculas; CUIT con guiones que se guardan sin ellos y con dígito verificador (sin prefijos), repetible; baja con productos permitida.
- **`proveedor_id` en el producto:** opcional, con `PUT` completo. No se puede asignar un proveedor dado de baja (409 `padre_inactivo`).
- **Resolución 3 del plan:** un `NORMAL` con códigos no pasa a `PESABLE` ni a `PRECIO_LIBRE` (400, pide quitar los códigos antes).
- **Mover y destinos:** agregar a un producto inexistente da 404; mover a uno inexistente da 400; hacia uno dado de baja, 409 `padre_inactivo`. Quitar códigos de un producto dado de baja está permitido.
- **Sin cambios de migración:** `0002_catalogo.sql` no se toca. Se quitó `Repositorio.base` (sin uso).
- **ADR 0007** actualizado (encabezado, criterios de destino, auditoría con unidades, proveedores) y fila del índice. Sigue «aceptada».
- **CHANGELOG:** entrada «T-PC1-05 (segunda parte)», revisada contra el código; sin cambios. La frase «llegan en la segunda parte» se quitó de la entrada de la parte a.

## Parte b: qué quedó fuera
- Pantallas de códigos y proveedores (T-PC1-20; la pantalla de Proveedores no tiene tarea, ver pendientes).
- Uso del pack al escanear y búsqueda por código (RN-20, T-PC1-10).
- Consulta por API de los códigos de un producto (T-PC1-10 o T-PC1-20). Hoy no hay `GET` de códigos.
- Tope máximo de importes y de unidades por pack (ver pendientes).

## Parte b: evidencia (detalle en `05-verificacion.md`, sección parte b)
- `make test`: 1442 pruebas y subpruebas, 0 fallas, sin caché.
- `go test -race` en catálogo, `shared/cuit`, `cmd/server`, migraciones y módulos: OK.
- `make lint` (vet, staticcheck, build sin CGO, gofmt): OK.
- `make test-e2e`: no aplica (no hay frontend, T-PC1-08).
- `guardarrailes.py --base a2c2984`: 0 errores, 0 avisos.
- `trazabilidad.py --tarea T-PC1-05`: 4/4 (RF-34, RF-37, RF-59, RF-66).
- Prueba manual en un servidor temporal (`127.0.0.1:7391`, datos en carpeta temporal, PIN de prueba): todos los casos esperados, incluidos 400, 404, 409 y 405. Ninguna prueba tocó `/var/lib/pos` ni `./.dev-data`.
- Criterio *Acepta* de la tarea completa: ABM por API con pruebas (cumplido); cambio de precio con historial (cumplido: `PRECIO` 150000 a 180000, origen `MANUAL`); referencia, genérico y PLU no repetidos entre activos (cumplido).

## Parte b: revisión
Una ronda, sin bloqueantes. Veredictos de alcance, datos, dinero, seguridad y fiscal: APROBADO (la ronda 04-revision.md, sección parte b). Hallazgos MENORES: corregidos b1, b2, b4, b5 (se permite, a confirmar) y b6; b8 se cierra con este documento. Quedan como pendientes b3, b7, b9 y b10 (ver abajo).

## Parte b: desvíos del plan
Los listó la implementación en `03-implementacion.md`, sección «Desvíos del plan». Ninguno cambia el alcance acordado. Los que el Dueño puede notar: `falta_dueno` también cuando el Dueño no tiene PIN (ya estaba en la parte a) y los códigos de destino 400 y 404 descritos arriba.

## Parte b: pendientes
1. **Tope máximo de importes y de unidades por pack, antes de T-PC1-06.** Hoy no hay tope para precios, costos, importes ni unidades por pack. El documento maestro no lo define. Lo decide el Dueño antes de que el importador cargue datos de StarPOS (hallazgo b9 y pendiente 2 de la parte a).
2. **Resuelto (b3):** cambiar solo las unidades de un pack con precio ahora se audita. El Dueño delegó la decisión.
3. **Resuelto (b5):** cambiar el pack de un código de un producto dado de baja se sigue permitiendo. El Dueño delegó la decisión.
4. **Pantalla de Proveedores sin tarea en el plan** (sigue de la parte a). Decidir si se agrega una tarea.
5. **Sin consulta por API de los códigos de un producto** hasta T-PC1-10 o T-PC1-20 (hallazgo b7).
6. **Genéricos sin PIN**: el plan lo deja para T-PC1-24 (sigue de la parte a).
7. **El `PUT` pisa cambios hechos en paralelo** hasta que llegue el control de versión (AND-1). Sigue de la parte a.
8. **Comentario de `cuit_test.go`** sin la salvedad de prefijos (hallazgo b10): anotado, sin cambio.
9. **Resueltos en esta parte:** el historial del precio de pack (pendiente 1 de la parte a) queda solo en la auditoría, por decisión del Dueño. `0002` no cambia. La resolución 3 y `Repositorio.base` también quedan resueltos.
10. **Bloque de la parte a** de `05-verificacion.md`: el cuerpo del producto necesita `"proveedor_id":null`. Ya está corregido en el bloque de la parte b.

## Parte b: entrada de CHANGELOG
Revisada contra el código y la verificación: sin cambios. Está en «Sin publicar», «Agregado», encima de la parte a.

## Parte b: mensaje de commit propuesto
```text
T-PC1-05: códigos de barras y proveedores por API (parte b)

Agrega códigos de barras por producto normal, con unidades de pack y
precio de pack opcional (RF-34), y el ABM de proveedores con CUIT
validada (RF-66). El producto gana proveedor_id. El precio de pack se
audita con sus unidades, sin historial de precio. ADR 0007 completo.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

## Parte b: pasos [Persona]
El plan no marca pasos [Persona] para T-PC1-05. Para el criterio *Acepta* de la tarea completa, el Dueño corre el bloque de la parte b de `05-verificacion.md`:
1. Con el programa cerrado, `make dev-pin` (si ya hay PIN, no lo cambia). Después `make dev` y dejarlo abierto.
2. En otra terminal con `bash`, pegar el bloque de la parte b de a una línea, poniendo los `"id"` que devuelven el proveedor y la gaseosa.
3. Ejecutar el bloque del genérico repetido.

Usa `./.dev-data`, no `/var/lib/pos`. Si ya hay datos con esos nombres, referencias o códigos, la respuesta va a ser «repetido».

## Parte b: aprobación
- Dueño aprobó: sí (2026-11-30), delegando b3 y b5. Commit: el que lleva este archivo (parte b). Tarea tildada.
- Después de b3: `make test` y `make lint` en verde, guardarraíles sin errores. El conteo de 1442 pruebas es anterior a este cambio.
