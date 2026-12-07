# Plan — T-PC1-21 Compras manuales
Estado: aprobado (2026-12-07)

## Archivos
- `backend/migrations/0011_compras.sql` (N) + `compras_test.go`.
- `backend/internal/catalogo/`: `dominio/compra.go` (N), `dominio/errores.go` (`numero_repetido`), `servicio/compras.go` (N), `servicio/servicio.go` (repositorio), `adaptadores/sqlite/compras.go` (N), `sqlite/productos.go` (asignar proveedor si vacío), `adaptadores/http/compras.go` (N) y `rutas.go`.
- `frontend/src/lib/`: `comprasApi.ts` (N), `compra.ts` (N, borrador puro), `proveedores.ts` (ver/modificar/baja/reactivar), `dinero.ts` (`costoUnitarioDePack`, solo para mostrar).
- `frontend/src/views/Compras.svelte`, `components/compras/{ListaCompras,DetalleCompra,FormCompra,Proveedores}.svelte` (N); `stores/ruta.svelte.ts`, `App.svelte`, `views/CajaPC.svelte` (ruta `#/compras` y enlace).
- `frontend/e2e/compras.spec.ts`, `CHANGELOG.md`, `docs/decisiones/0022-compras-manuales.md`.

## Diseño
- Todo en `catalogo` (ya tiene proveedores, costos, historial y `cambiarPreciosTx`). Sin puertos nuevos, estados ni outbox.
- `compra`: proveedor_id, usuario_id, fecha `YYYY-MM-DD` (local), numero_comprobante NULL, total_centavos>=0, origen CHECK(MANUAL,BOLETA_IA), archivo_path NULL, **clave_solicitud UNIQUE** (no está en 7.2: ADR 0022 + propuesta 0013).
- `compra_item`: campos de 7.2; cantidad>0, unidades_por_pack>=1, costo_unitario>=0, UNIQUE(compra_id, producto_id). Índice (proveedor_id, numero). Ambas de solo agregado (triggers).
- UNIDAD: cantidad y costo tal cual, unidades=1. PACK (solo NORMAL): packs>=1, unidades>=2, costo_pack; unitario = `dinero.MultiplicarDividir(pack,1,unidades)` (mitad lejos de cero); cantidad = packs·unidades·1000. PESABLE: solo UNIDAD, por kg.
- Total = Σ `dinero.ImporteLinea(unitario, cantidad)`.
- `RegistrarCompra`, una sola `EnTransaccion`: actor (`falta_dueno`) → clave repetida devuelve la compra → proveedor activo y fecha no futura (AR) → número repetido (`numero_repetido` salvo `aceptar_numero_repetido`) → productos activos NORMAL/PESABLE, descripción = nombre → insertar → costo>0: `cambiarPreciosTx` origen COMPRA, lote `compra-<id>` → asignar proveedor si vacío.
- API: `GET /api/compras?desde&hasta&proveedor_id`, `GET /api/compras/{id}`, `POST /api/compras` (201; 200 si repite clave; 409 `numero_repetido`).
- Pantalla: pestañas Compras / Nueva compra / Proveedores. Lector llena el campo código (RN-15); código desconocido ofrece alta en modal con `FormProducto` sin perder el borrador. UUID de clave al abrir el formulario. `Enter` agrega, `Esc` cierra modal. Sin atajos nuevos.

## Tandas de F3
A. dominio + migración · B. servicio + SQLite + HTTP · C. pantalla (Vitest + Playwright) + CHANGELOG.

## Revisores
alcance, verificador, datos, dinero, caja. Aplica `make test-e2e`.

## Fuera de alcance
RF-72, RF-41, stock/reposición, anular o editar compras, impuestos discriminados, BOLETA_IA.

## Riesgos
Con pack el total puede diferir unos centavos de la boleta (pack $10,00 / 12 = $0,83 → suma $9,96). Confusión pack/unitario: modo explícito por línea y se muestra el unitario. Mismo costo que antes: no escribe historial.

## Pruebas
Datos en carpetas temporales, `Reloj` falso, `POS_EAN=falso`. Tipos: tabla (T), integración (I), Vitest (V), Playwright (E).

| Archivo | Caso | Cubre | Tipo |
| :--- | :--- | :--- | :--- |
| **Tanda A** | | | |
| `catalogo/dominio/compra_test.go` | Pack: unitario mitad lejos de cero (1000/12=83), cantidad = packs·unidades·1000 | RF-65 | T |
| id. | Total = Σ `ImporteLinea` (pesable 2,350 kg; caso 996 centavos) | RF-65 | T |
| id. | Rechaza: cantidad 0, costo negativo, unidades de pack < 2, pack en `PESABLE`, repetido, sin líneas | RF-65 | T |
| `migrations/compras_test.go` | Aplica sobre base con datos; CHECK y UNIQUE (clave, compra+producto) | RF-65 | I |
| id. | `UPDATE`/`DELETE` en `compra` y `compra_item` fallan | RF-65, RN-21 | I |
| **Tanda B** | | | |
| `catalogo/servicio/compras_test.go` | Compra cambia costo, `costo_real`, historial `COMPRA`; precio de venta igual, sin etiquetas | CP-32, RF-65, RF-37, RN-17 | I |
| id. | Auditoría `COSTO_CAMBIADO` sin PIN; sin Dueño, `falta_dueno` | RN-21 | I |
| id. | Costo 0 no toca costo; mismo costo no escribe historial; fecha vieja sí actualiza | RF-65, RF-37 | T/I |
| id. | Clave repetida devuelve la misma compra sin duplicar historial | RF-65 | I |
| id. | `numero_repetido` por proveedor; con `aceptar_numero_repetido` guarda | RF-65 | I |
| id. | Rechaza proveedor inactivo, fecha futura (borde de medianoche AR), producto inactivo o de otro tipo | RF-65 | T/I |
| id. | Falla en la 2.ª línea: no queda compra, ítems ni costos | RF-65 | I |
| id. | Asigna proveedor solo si estaba vacío | RF-65 | I |
| id. | Venta anterior conserva su costo | RN-17 | I |
| `adaptadores/http/compras_test.go` | 201, 200 repetida, 409, filtros de lista, detalle; sin sesión rechaza | RF-65, RF-66 | I |
| id. | ABM de proveedores: ver, modificar, baja, reactivar (solo lo que falte cubrir) | RF-66 | I |
| **Tanda C** | | | |
| `lib/compra.test.ts` | Borrador: agregar, quitar, repetido, total, payload por unidad y pack | RF-65 | V |
| `lib/dinero.test.ts` | `costoUnitarioDePack` con vectores iguales a Go (`testdata/`) | RF-65 | V |
| `teclado/` (prueba del modal) | Lectura en compra llena el código, no agrega al ticket | RN-15 | V |
| `e2e/compras.spec.ts` | Cargar compra; costo e historial actualizados, precio igual | CP-32, RF-65 | E |
| id. | Código desconocido: alta en modal sin perder borrador; `Esc` cierra solo el modal | RF-65, RN-15 | E |
| id. | Aviso de número repetido y confirmación; doble envío da una sola compra | RF-65 | E |
| id. | Proveedores: alta, edición, baja y reactivación | RF-66 | E |
| id. | Enlace desde la caja y vuelta con el ticket intacto; `Y` sigue andando | RF-65 | E |

### Prueba a mano (Dueño)
1. `make dev`, entrar a Compras desde la caja y crear un proveedor.
2. Nueva compra: escanear un producto, cargar un pack de 12 y un pesable por kg; revisar unitario y total.
3. Guardar; en Productos ver costo nuevo, historial "compra" y precio de venta sin cambios.
4. Repetir con el mismo número: tiene que avisar.
