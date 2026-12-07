# Cierre — T-PC1-21 Compras manuales

## Qué se hizo
- Compras manuales (RF-65): proveedor, fecha, número opcional y líneas por unidad, pack o kg. Al guardar se actualizan el costo y su historial (origen `COMPRA`), se marca el costo real y el precio de venta no cambia (CP-32).
- Clave idempotente del alta: un doble envío da una sola compra; una clave repetida con otros datos avisa (ADR 0022).
- Número de comprobante repetido por proveedor: aviso con "Guardar igual" o "Volver".
- ABM de proveedores por API y pantalla (alta, cambios, baja y reactivación) (RF-66).
- Pantalla `#/compras` con pestañas Compras, Nueva compra y Proveedores, enlace desde la caja. Sin atajos nuevos.
- Migración `0011_compras.sql` (`compra`, `compra_item`, solo agregado) y `clave_solicitud` única.
- Documentación: ADR `docs/decisiones/0022-compras-manuales.md`, propuesta `docs/propuestas/0013-clave-solicitud-compra.md` (pendiente), índices actualizados y CHANGELOG.
- Revisión (ronda 1 y 2): correcciones de borrador perdido, aviso de clave repetida, alta con código fallido, tope de cantidad y kg en el borrador. Alcance, dinero y caja aprobaron en la ronda 2. Datos no encontró hallazgos de código; su único pendiente (ADR 0022 y propuesta 0013) queda cubierto en esta fase.
- Verificación: `make test` OK (Vitest 1346, Go sin fallas), `make lint` OK, `make test-e2e` 118/118.

## Qué quedó fuera
- Anular o editar compras (decisión del Dueño).
- Stock, listas de reposición, RF-72 y RF-41 (PC-5 y PC-6).
- Impuestos discriminados y BOLETA_IA (lectura de boletas por IA).
- Rol Cajero (PC-4).
- Menores conocidos (ADR 0022, "Pendientes conocidos"): lectura ignorada solo suena; búsqueda sin PLU (RN-20); detalle guardado sin "kg" en pesos enteros; el servidor no compara contenido ante clave repetida.
- Propuesta 0013 (`clave_solicitud` en 7.2): pendiente de aprobación. El documento maestro no se editó.

## Entrada de CHANGELOG
```markdown
- T-PC1-21: ya tenés la pantalla **Compras** (enlace en la caja), sin internet.
  - **Nueva compra:** elegís proveedor, escaneás o buscás cada producto y cargás cantidad y costo, por unidad, por pack o por kg. Al guardar se actualizan el costo y su historial; el precio de venta no cambia.
  - Si el código no existe, lo creás ahí mismo sin perder lo cargado. Si repetís el número de comprobante de un proveedor, te avisa y podés guardarla igual o volver.
  - Si tocás dos veces **Guardar**, se guarda una sola compra. Si una compra ya estaba guardada con otros datos, te lo avisa y podés guardarla como nueva o descartar el borrador.
  - **Lista de compras:** podés filtrarla por proveedor y por fechas, y ver el detalle de cada una.
  - **Proveedores:** alta, cambios, baja y reactivación.
  - Las compras no se editan ni se anulan por ahora.
```

## Mensaje de commit propuesto
```text
T-PC1-21: compras manuales y ABM de proveedores

Carga de compras por unidad, pack o kg, con actualización de costo e
historial (RF-65, CP-32), clave idempotente del alta, aviso de número
repetido y ABM de proveedores (RF-66). Migración 0011_compras.sql.
Decisión en ADR 0022; propuesta 0013 pendiente.

Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>
```

No incluir en el commit: `backend/server`, `backend/cmd/server/server` (binarios), `testdata/starpos/*.csv` de ventas y `docs/propuestas/plan-respaldo-ia-agy.md` (no son de esta tarea; ver ESTADO.md).

## Pasos [Persona]
Ninguno bloqueante. Prueba a mano recomendada (no `[Persona]` según el plan; sirve para confirmar la pantalla antes de commitear):
1. `make dev`, abrir http://127.0.0.1:5173/ y entrar a Compras desde la caja. Crear un proveedor.
2. Nueva compra: un producto con costo $0 (anotar su precio), cantidad 10, costo unitario $3.200, número cualquiera. Guardar. El total tiene que dar $32.000.
3. En Productos: costo nuevo, historial "compra" y el mismo precio de venta.
4. Cargar otra compra con el mismo proveedor y número: tiene que aparecer "Número repetido" con "Guardar igual" y "Volver".

## Aprobación
- Dueño aprobó: <pendiente> · Commit: `<pendiente>`
