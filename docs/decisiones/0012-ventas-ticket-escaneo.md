# 0012 — Ventas, ticket en curso, escaneo y audio local

- Estado: aceptada (2026-12-03)
- Tarea: T-PC1-10
- Requisitos: RF-01, RF-05, RF-20, RF-27, RF-28, RF-31, RF-34, RF-46, RF-59, RF-60, RF-63, RF-68, RN-05, RN-15, RN-17, RN-20, RN-21, RNF-01, RNF-03, RNF-04, RNF-07, RNF-08, RNF-10, RNF-12, RNF-14, RNF-15, RNF-16, documento maestro 7.2 (`VENTA`, `ITEM_VENTA`), 7.4 (estados de `VENTA`), 10.5 (`agrupar_escaneos`), `CP-01`, `CP-02`

## Contexto
`T-PC1-10` introduce el módulo `pos`, las tablas `venta` e `item_venta` (`backend/migrations/0006_ventas.sql`), la conexión real de `VentasRecientes` en `contabilidad` (pedida por ADR 0011) y el flujo interactivo del ticket en curso en la pantalla de caja. El documento maestro fija las tablas base (7.2), la máquina de 7 estados (7.4) y las reglas de negocio (`RN-17`, `RN-20`, `RN-21`, `RF-34`, `RF-60`, `RF-68`), pero deja sin detallar decisiones operativas necesarias para implementar sin romper invariantes:

1. Cómo representar packs con `precio_pack_centavos` propio sin errores de redondeo por unidad y cómo contabilizarlos en `RF-68`.
2. Cómo persistir la tecla `Supr` sobre líneas de un ticket `EnCurso` manteniendo `item_venta` como tabla de solo agregado (`CLAUDE.md`, sin `DELETE` físico).
3. Cómo garantizar un único ticket `EnCurso` por `dispositivo_id` y `numero_ticket` correlativo único en SQLite, incluso sin `recursive_triggers`.
4. Cómo ejecutar el alta rápida "Crear producto ahora" (`CP-02`) de forma atómica entre `catalogo` y `pos` sin cruzar fronteras hexagonales ni producir interbloqueos con `MaxOpenConns = 1`.
5. Cómo conectar `VentasRecientes` real en `contabilidad` reemplazando `SinVentas{}`.
6. Cómo reproducir alertas sonoras locales (`RF-31`) offline bajo CSP `default-src 'self'`.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Packs con precio propio (`RF-34`) | Columna `item_venta.unidades_por_pack` + línea de pack con precio y costo multiplicado por `U` | Dividir `precio_pack_centavos / U` y redondear por unidad | Dividir pierde centavos (`6 × round(5000/6) = $4.998 ≠ $5.000`); `unidades_por_pack` conserva exactitud al centavo y permite contar unidades reales en `RF-68`. |
| `Supr` sobre ítems `EnCurso` | `cantidad_milesimas = 0` e `importe_centavos = 0` habilitado por trigger **solo** en `EnCurso` + auditoría `ITEM_BORRADO` | `DELETE` físico en `EnCurso` (o tabla aparte de eventos de línea) | `DELETE` rompe la regla de solo agregado de `CLAUDE.md`; poner `0` solo en `EnCurso` respeta `item_venta_sin_delete`, preserva el historial auditado y simplifica las lecturas con `cantidad_milesimas > 0`. |
| Alta rápida `CP-02` | `CrearProductoConCodigoTx` en `catalogo` ejecutado dentro de la transacción `EnTransaccion` de `pos` | Llamar a `CrearProducto` en una transacción y agregar al ticket en otra | Dos transacciones permiten que quede el producto creado sin agregarse si falla el ticket y arriesgan interbloqueo con `MaxOpenConns = 1`. |
| Sonidos locales (`RF-31`) | Puerto `ReproductorAudio` con Web Audio API sintetizada en memoria + `crearAudioFalso()` | Archivos `.mp3`/`.wav` externos o `<audio>` con URLs remotas | Web Audio API no hace peticiones de red, cumple CSP `default-src 'self'` y funciona offline sin assets extra. |

## Decisión

1. **Esquema `venta` e `item_venta` (`backend/migrations/0006_ventas.sql`, `STRICT`, solo agregado).**
   - `venta` e `item_venta` siguen 7.2 con `created_at` UTC (`GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z'`) y los 7 estados de 7.4 (`EnCurso`, `Pausada`, `Cancelada`, `EsperandoPago`, `Confirmada`, `DevueltaParcial`, `Anulada`).
   - Las FKs hacia tablas de etapas posteriores (`venta.cliente_id` → `T-PC1-15` y `item_venta.oferta_id` → `PC-5`) quedan sin `REFERENCES` hasta su migración correspondiente.
   - `venta_estado_final` bloquea mutaciones en `Cancelada` y `Anulada`, y en `Confirmada`/`DevueltaParcial` solo admite transiciones válidas (manteniendo inmutables `fecha_hora`, `cliente_id`, `total_bruto_centavos`, `ajustes_centavos`, `total_final_centavos`, `facturar_manual` y `motivo_cancelacion`).

2. **Columna `item_venta.unidades_por_pack` para packs (`RF-34`, `RF-68`, `RN-17`).**
   - `item_venta` agrega `unidades_por_pack INTEGER NOT NULL DEFAULT 1 CHECK (unidades_por_pack >= 1)` y `CHECK (tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE') OR unidades_por_pack = 1)`.
   - Al escanear un código con pack:
     - Si `precio_pack_centavos == nil`: agrega `N × unidades_por_pack` unidades al precio unitario del producto (`unidades_por_pack = 1` en la línea).
     - Si `precio_pack_centavos != nil`: agrega una línea de pack con `unidades_por_pack = U`, `cantidad_milesimas = N × 1000`, `precio_unitario_centavos = *precio_pack_centavos` y `costo_unitario_centavos = CostoCentavos × U` (con control de desborde), manteniendo exactitud al centavo.
   - `Venta.Unidades()` (`RF-68`, `HU-18`) suma `unidades × unidades_por_pack` para líneas `PRODUCTO` y `1` por cada línea activa `PESABLE` o `GENERICO`.
   - `RF-60` (regulado por `flags.Features.AgruparEscaneos`) agrupa líneas `PRODUCTO` activas que coinciden en `producto_id`, `precio_unitario_centavos`, `unidades_por_pack`, `oferta_id == nil` y sin ajuste asociado (`TieneAjuste == false`).

3. **Persistencia de `Supr` sin `DELETE` físico (`cantidad_milesimas = 0` en `EnCurso` + `ITEM_BORRADO`).**
   - Triggers `venta_sin_delete`, `item_venta_sin_delete`, `venta_sin_reemplazo` e `item_venta_sin_reemplazo` prohíben todo `DELETE`, `REPLACE` o `INSERT OR REPLACE` (verificado también con `PRAGMA recursive_triggers = 0`).
   - En `EnCurso`, `Supr` decrementa `cantidad_milesimas` en `1000` si es `> 1000`; si era `<= 1000`, actualiza la fila a `cantidad_milesimas = 0` e `importe_centavos = 0`. El trigger `item_venta_solo_curso` permite mutar cantidad/importe **únicamente** mientras `venta.estado = 'EnCurso'` (y `devuelto_milesimas` monótono creciente solo en `Confirmada`/`DevueltaParcial`), protegiendo el resto de las columnas congeladas (`descripcion`, `precio_unitario_centavos`, `costo_unitario_centavos`, `unidades_por_pack`, etc.).
   - Toda consulta sobre ítems activos del ticket, totales, `RF-60`, `RF-68` y `VentasRecientes` (`RF-63`) filtra `cantidad_milesimas > 0`.
   - En la misma transacción SQLite que actualiza la línea y los totales de la venta, `SuprimirItem` registra `ITEM_BORRADO` (`servicio.AccionItemBorrado`) en `log_auditoria` sobre `item_venta` con usuario Dueño activo con PIN, dispositivo de sesión, `autorizado_por = NULL` (sin PIN según `RN-21`) y detalle JSON (`venta_id`, `producto_id`, `descripcion`, `cantidad_anterior_milesimas`, `cantidad_nueva_milesimas`). `cmd/server/inicio.go` suma `pos.Acciones()` al registro de `auditoria.NuevoServicio`.

4. **Unicidad de ticket `EnCurso` por `dispositivo_id` y `numero_ticket` correlativo.**
   - Índice único parcial `venta_en_curso_dispositivo ON venta (dispositivo_id) WHERE estado = 'EnCurso'`, acompañado por los triggers `venta_sin_reemplazo` (`BEFORE INSERT`) y `venta_en_curso_unica_update` (`BEFORE UPDATE`).
   - `numero_ticket` es `INTEGER NOT NULL UNIQUE CHECK (numero_ticket > 0)` y se asigna correlativamente en la transacción de creación de la venta (`COALESCE(MAX(numero_ticket), 0) + 1`).
   - `LeerEnCurso` recupera la venta `EnCurso` del `dispositivo_id` de sesión con sus ítems activos en orden de creación, garantizando persistencia tras recargas o reinicios (`RF-05`) sin colisión entre dispositivos.

5. **Alta mínima atómica `CrearProductoConCodigoTx` y arquitectura hexagonal de `pos`.**
   - `catalogo/servicio.CrearProductoConCodigoTx` recibe `tx db.Ejecutor` para crear producto `NORMAL` + código de barras (`unidades_por_pack = 1`) dentro de la transacción única iniciada por `pos/servicio.CrearProductoRapidoYAgregar` (validar turno → crear producto/código → obtener o crear venta `EnCurso` → insertar ítem con `N*` → actualizar totales). Evita interbloqueos bajo `MaxOpenConns = 1` y asegura rollback completo ante cualquier falla.
   - `pos/dominio` no importa infraestructura ni otros módulos; `pos/servicio` depende solo de puertos propios (`Repositorio`, `VerificadorTurno`, `Catalogo`), adaptados en `pos/adaptadores/{sqlite,contabilidad,catalogo}` y simulados en `pos/adaptadores/falso`.
   - Toda operación del ticket valida `ExigirTurnoAbierto` (`RF-20`, ADR 0011) y responde `409 sin_turno` si no hay turno `ABIERTO`.
   - API HTTP bajo `ProtegerOrigen` + `sesion.Exigir`: `GET /api/caja/ticket`, `POST /api/caja/ticket/escanear`, `POST /api/caja/ticket/items/{id}/supr` y `POST /api/caja/ticket/producto-rapido`, con importes enteros `*_centavos`/`*_milesimas` y fechas UTC `2006-01-02T15:04:05.000Z`.

6. **Conexión real de `VentasRecientes` en `contabilidad` (`RF-63`, ADR 0011).**
   - `contabilidad/adaptadores/sqlite.NuevoVentas()` implementa `servicio.VentasRecientes` consultando `venta` + `item_venta` en `[desde, hasta)`, filtrando `v.estado IN ('Confirmada', 'DevueltaParcial')`, `iv.tipo IN ('PRODUCTO', 'GENERICO', 'PESABLE')`, `iv.producto_id IS NOT NULL`, `iv.cantidad_milesimas > 0` y `iv.devuelto_milesimas < iv.cantidad_milesimas`.
   - `cmd/server/main.go` reemplaza `SinVentas{}` por `contabilidadsqlite.NuevoVentas()`; `SinVentas{}` queda solo para pruebas unitarias sin migración de ventas, y `TestVentasRecientes_PendienteT_PC1_10` en `cmd/server/caja_test.go` verifica la conexión real en `/api/caja/turno/mas-usados`.

7. **Audio local con Web Audio API compatible con CSP `'self'` (`RF-31`, `RNF-03`).**
   - `frontend/src/lib/audio.ts` define el puerto `ReproductorAudio` (`error()`, `ok()`), la implementación real `crearAudioWeb()` con `AudioContext` y tonos sintetizados localmente (sin red, sin archivos externos ni violaciones de `default-src 'self'`, tolerante a entornos sin audio o contexto suspendido) y `crearAudioFalso()` para pruebas Vitest.

8. **Alcance acotado de teclado, genéricos y aritmética entera en frontend.**
   - `01`–`09` por teclado abren `ModalGenericoImporte` para cerrar `CP-01` literal sin esperar el panel lateral (`T-PC1-12`); `100`–`399` devuelven `409 no_disponible` sin modificar el ticket.
   - `frontend/src/lib/dinero.ts` suma `parsearMultiplicador` (`1..1000`) y `formatearCantidadEntera` con aritmética entera pura (`RNF-12`).
   - `config/atajos.json`, modos formales, ayuda `H` y detección por ráfaga del lector quedan para `T-PC1-11`.

## Consecuencias
- `venta` e `item_venta` soportan ya los 7 estados de `7.4` y el historial de líneas suprimidas sin `DELETE` físico; las tareas siguientes (`T-PC1-14` `Pausada`, `T-PC1-16` `Confirmada` + outbox, `T-PC1-19` `DevueltaParcial`/`Anulada`) operan sobre este mismo esquema y máquina de estados.
- Las pruebas de migraciones de `T-PC1-15` y `PC-5` deberán considerar que `cliente_id` y `oferta_id` se enlazaron sin `REFERENCES` en `0006_ventas.sql` (o validar en aplicación / nuevas migraciones según corresponda).
- `MasUsados` al abrir turno ya refleja ventas reales `Confirmada`/`DevueltaParcial`.
- Cambios en `CLAUDE.md`: ninguno (sin dependencias nuevas ni cambios de stack).

## Cómo se revierte
Las migraciones SQL son solo hacia adelante (`CLAUDE.md`). La vuelta atrás de una actualización restaura el backup previo (`RF-74`); no se edita `0006_ventas.sql` ni se borran filas de `venta`, `item_venta` o `log_auditoria`. Cualquier cambio futuro al esquema o a estas reglas requiere un nuevo ADR que reemplace a este y una nueva migración numerada.
