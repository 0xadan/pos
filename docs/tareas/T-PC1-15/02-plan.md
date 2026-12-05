# Plan — T-PC1-15 Clientes y cuenta corriente

Estado: **aprobado**

## Resumen (lo que ve el Dueño)
El cajero/Dueño podrá administrar clientes (alta con saldo inicial opcional, límite de fiado y teléfono opcional), buscar y asignar/quitar un cliente al ticket en curso con `W` viendo un aviso destacado amarillo o rojo si tiene deuda (sin frenar el escaneo), registrar pagos en efectivo de cuenta corriente con `Alt+W` (con cálculo de vuelto, baja del saldo y suma automática al efectivo esperado del turno), y consultar la ficha de movimientos y la lista semanal de deudores desde `#/clientes` con enlaces `wa.me` prearmados. Se prueba con tests de esquema SQLite, dominio/servicio/HTTP en Go, pruebas de proceso, Vitest (`whatsapp`, `clientesApi`, teclado) y Playwright E2E sobre caja y `#/clientes`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/migrations/0007_clientes_cc_pagos.sql` | nuevo | Tablas `cliente`, `movimiento_cc`, `pago`, índices, triggers de solo agregado/inmutabilidad/baja con saldo y control referencial de `venta.cliente_id` sin tocar `0006`. |
| `backend/migrations/esquema_test.go` | modif. | Actualizar la lista esperada en `TestEsquema_TablasStrict` sumando `cliente`, `movimiento_cc` y `pago`. |
| `backend/migrations/clientes_cc_pagos_test.go` | nuevo | Pruebas de esquema, SHA-256 `0001`–`0006`, `STRICT`, `CHECK`s, triggers referenciales en `venta.cliente_id`, solo agregado y reemplazo sin `recursive_triggers` (a completar por `qa-pruebas`). |
| `backend/internal/shared/flags/http.go` | nuevo | Exponer `GET /api/caja/features` (solo lectura, `fiado_enabled`) bajo sesión y origen. |
| `backend/internal/contabilidad/dominio/errores.go` | modif. | Errores de dominio de clientes y cuenta corriente (`no_existe`, `doc_repetido`, `cliente_inactivo`, `cliente_con_saldo`, `sin_deuda`, `abono_supera_deuda`, `no_disponible`). |
| `backend/internal/contabilidad/dominio/clientes.go` | nuevo | Entidades `Cliente`, `MovimientoCC`, `Pago`, `Deudor`, `EfectivoEsperadoTurno`, normalización de búsqueda, validaciones (`doc_nro`, límite, saldo inicial, baja, cobro con vuelto, `SuperaLimite`, `EvaluarEstadoDeuda`, días en hora BA). |
| `backend/internal/contabilidad/dominio/clientes_test.go` | nuevo | Pruebas de tabla del dominio de clientes, límites, cobro/vuelto y días en BA (a completar por `qa-pruebas`). |
| `backend/internal/contabilidad/servicio/servicio.go` | modif. | Ampliar puerto `Repositorio` con clientes/CC/pagos/efectivo esperado y agregar `NuevoConFlags(..., fiadoEnabled bool)` manteniendo `Nuevo` compatible. |
| `backend/internal/contabilidad/servicio/clientes.go` | nuevo | Casos de uso: ABM clientes (`SALDO_INICIAL` en la misma tx, baja impedida si saldo ≠ 0), movimientos, lista semanal de deudores, cobro CC `EFECTIVO` en turno abierto (`PAGO` + `MOVIMIENTO_CC`), `EfectivoEsperadoTurnoAbierto` (`RN-22`) y lectura para `pos`. |
| `backend/internal/contabilidad/servicio/clientes_test.go` | nuevo | Pruebas de integración del servicio de clientes/CC/RN-22 con SQLite temporal y `reloj.Falso` (a completar por `qa-pruebas`). |
| `backend/internal/contabilidad/adaptadores/sqlite/clientes.go` | nuevo | Consultas e inserciones SQLite para `cliente`, `movimiento_cc`, `pago`, cálculo de saldo y suma `RN-22` de efectivo del turno. |
| `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` | nuevo | Pruebas del repositorio SQLite de clientes, pagos y efectivo esperado (a completar por `qa-pruebas`). |
| `backend/internal/contabilidad/adaptadores/http/rutas.go` | modif. | Registrar rutas de `/api/clientes*` y `GET /api/caja/turno/efectivo-esperado` y mapear `404` (`no_existe`), `400` (`datos_invalidos`), `409`. |
| `backend/internal/contabilidad/adaptadores/http/clientes.go` | nuevo | Handlers JSON para ABM de clientes, movimientos, cobro CC (`POST /api/clientes/{id}/pagos`) y deudores (`GET /api/clientes/deudores`). |
| `backend/internal/contabilidad/adaptadores/http/turno.go` | modif. | Agregar handler `efectivoEsperado` (`GET /api/caja/turno/efectivo-esperado`) sin alterar el payload de `GET /api/caja/turno`. |
| `backend/internal/contabilidad/adaptadores/http/clientes_test.go` | nuevo | Pruebas HTTP de clientes, cobro CC, deudores, `fiado_enabled`, `sin_turno` y efectivo esperado (a completar por `qa-pruebas`). |
| `backend/internal/pos/dominio/errores.go` | modif. | Errores `ErrFiadoDeshabilitado` (`409 no_disponible`), `ErrClienteInactivo` (`409`), `ErrClienteNoExiste` (`404 no_existe`). |
| `backend/internal/pos/dominio/ticket.go` | modif. | Struct `ClienteVenta` (id, nombre, teléfono, límite, saldo, estadoDeuda) y campo `Cliente *ClienteVenta` en `Venta`. |
| `backend/internal/pos/servicio/servicio.go` | modif. | Puerto `Clientes`, constructor `NuevoConClientes(..., fiadoEnabled bool)` manteniendo `Nuevo` para pruebas previas. |
| `backend/internal/pos/servicio/ticket.go` | modif. | Caso de uso `AsignarCliente` (permite `0` ítems con turno abierto, quita con `nil`) y poblado de `Cliente` en lecturas/mutaciones de `Venta`. |
| `backend/internal/pos/servicio/espera.go` | modif. | Poblar `Cliente` en `ListarTicketsEnEspera` y `RetomarTicketEnEspera`. |
| `backend/internal/pos/servicio/clientes_test.go` | nuevo | Pruebas de `AsignarCliente` (ticket vacío, con ítems, `F3`/`Q`, `EsperandoPago`, `fiado_enabled=false`, cliente inactivo/inexistente) con dobles falsos y SQLite (a completar por `qa-pruebas`). |
| `backend/internal/pos/adaptadores/contabilidad/adaptador.go` | modif. | Implementar `pos/servicio.Clientes` delegando en `contabilidad/servicio.Servicio.ResumenClienteEn`. |
| `backend/internal/pos/adaptadores/falso/adaptadores.go` | modif. | Agregar doble programable `Clientes` (con `FallarCon` y estado activo/inactivo/saldo). |
| `backend/internal/pos/adaptadores/sqlite/repositorio.go` | modif. | Método `ActualizarClienteVenta(ctx, tx, ventaID, clienteID)` con `WHERE id = ? AND estado = 'EnCurso'`. |
| `backend/internal/pos/adaptadores/http/rutas.go` | modif. | Registrar `POST /api/caja/ticket/cliente`. |
| `backend/internal/pos/adaptadores/http/ticket.go` | modif. | Agregar `cliente` en `ventaSalida` y handler `asignarCliente`. |
| `backend/internal/pos/adaptadores/http/clientes_test.go` | nuevo | Pruebas HTTP de `POST /api/caja/ticket/cliente` y serialización de `venta.cliente` en ticket y espera (a completar por `qa-pruebas`). |
| `backend/cmd/server/main.go` | modif. | Cablear `contabilidad.NuevoConFlags(..., features.FiadoEnabled)`, `pos.NuevoConClientes(..., features.FiadoEnabled)` y `flags.Rutas(features, logger)`. |
| `backend/cmd/server/clientes_test.go` | nuevo | Pruebas de proceso con `run`: flujo completo `W` + `Alt+W` + `RN-22` + `fiado_enabled=false` + persistencia tras reinicio (a completar por `qa-pruebas`). |
| `frontend/src/stores/ruta.svelte.ts` | modif. | Agregar ruta `'clientes'` (`#/clientes`). |
| `frontend/src/App.svelte` | modif. | Renderizar `<Clientes />` cuando `ruta.actual === 'clientes'` (con `sesion.estado === 'emparejado'`). |
| `frontend/src/lib/whatsapp.ts` | nuevo | Normalización de teléfonos AR a `549` y construcción de URL `https://wa.me/...` con textos prearmados (`RF-44`). |
| `frontend/src/lib/whatsapp.test.ts` | nuevo | Pruebas Vitest de normalización telefónica AR, caracteres inválidos y URL `wa.me` (a completar por `qa-pruebas`). |
| `frontend/src/lib/clientesApi.ts` | nuevo | Cliente HTTP de `/api/clientes*`, `/api/caja/features` y `/api/caja/turno/efectivo-esperado` con validación entera en centavos. |
| `frontend/src/lib/clientesApi.test.ts` | nuevo | Pruebas Vitest de `clientesApi` (a completar por `qa-pruebas`). |
| `frontend/src/lib/ticket.ts` | modif. | Sumar `clienteId`, `cliente` en `VentaTicket` y `asignarCliente` en `ClienteTicket`. |
| `frontend/src/stores/ticket.svelte.ts` | modif. | Acción `asignarCliente(clienteId)` y refresco de `ticket` tras cobro CC si coincide el cliente asignado. |
| `frontend/src/teclado/acciones.ts` | modif. | Sumar `'asignar_cliente'` y `'cobro_cuenta_corriente'` a `ACCIONES_IMPLEMENTADAS`. |
| `frontend/src/teclado/caja.ts` | modif. | Acciones `'abrir_asignar_cliente'`, `'abrir_cobro_cc'`, navegación `↑`/`↓` en modal de cliente y soporte de `fiadoHabilitado`. |
| `frontend/src/teclado/caja.test.ts` | modif. | Actualizar líneas 486 y 490 (de `no_disponible` a `abrir_asignar_cliente`/`abrir_cobro_cc`) y cubrir `fiadoHabilitado` / modo modal. |
| `frontend/src/components/ModalAsignarCliente.svelte` | nuevo | Modal `W` (`MODAL`, lector ignorado): búsqueda por nombre/DNI/teléfono, navegación `↑`/`↓`, asignar/quitar y enlace a `#/clientes`. |
| `frontend/src/components/ModalCobroCC.svelte` | nuevo | Modal `Alt+W` (`MODAL`, lector ignorado): selector de deudor, monto a cobrar (`<= saldo`), efectivo recibido opcional con vuelto en vivo, confirmación y enlace `wa.me` con nuevo saldo. |
| `frontend/src/views/Clientes.svelte` | nuevo | Pantalla `#/clientes`: pestañas ABM clientes (con saldo inicial solo al crear y baja bloqueada con saldo ≠ 0), lista semanal de deudores (`saldo > 0`, días, filtro `≥ 7 días`, `wa.me`), y ficha de movimientos + cobro en efectivo. |
| `frontend/src/views/CajaPC.svelte` | modif. | Enlace `#/clientes` en barra superior, banner de cliente y aviso de deuda amarillo/rojo no bloqueante, atajos `W`/`Alt+W` y guardia ADR 0013 contra ráfagas del lector iniciadas con `W`. |
| `frontend/e2e/caja-clientes.spec.ts` | nuevo | Pruebas E2E Playwright (`HU-07` tramo PC-1/T-PC1-15, `Acepta` 1 y 2, `W` en ticket vacío, `F3`/`Q` con cliente, `Alt+W` con vuelto y `wa.me`, `RN-15`/`CP-46`, `#/clientes`) (a completar por `qa-pruebas`). |

## Diseño

- **Módulos:**
  - `contabilidad`: dueño de `cliente`, `movimiento_cc`, `pago` (cobros CC y lectura `RN-22` de efectivo del turno). No importa `pos` ni `catalogo` (`modulos_test.go`).
  - `pos`: dueño de la asignación `venta.cliente_id` mediante el puerto `Clientes` (implementado por `pos/adaptadores/contabilidad`). `pos/dominio` y `pos/servicio` no importan `contabilidad`.
  - `shared/flags`: expone `GET /api/caja/features` para que la UI conozca `fiado_enabled` sin acoplarse al disco.

- **Puertos y adaptadores (real / falso):**
  - En `pos/servicio/servicio.go`:
    ```go
    type Clientes interface {
        ObtenerCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error)
    }
    ```
    (El `bool` indica `activo`; si el cliente no existe devuelve `dominio.ErrClienteNoExiste`).
  - Adaptador real: `pos/adaptadores/contabilidad/adaptador.go` delega en `contabilidad/servicio.Servicio.ResumenClienteEn(ctx, q, clienteID)` (traduce errores de `contabilidad` a `pos/dominio`).
  - Adaptador falso: `Clientes` en `pos/adaptadores/falso/adaptadores.go` con mapa en memoria, estado `activo` y `FallarCon(err)`.
  - No hay sistemas externos reales en esta tarea: `wa.me` se construye como enlace URL puro en el cliente (`1.5 [S9]`).

- **Datos: migración `0007_clientes_cc_pagos.sql` (`STRICT`)**
  1. **`cliente`** (maestro, borrado lógico):
     - Columnas (7.2 + trazabilidad estándar): `id INTEGER PRIMARY KEY CHECK (id > 0)`, `nombre TEXT NOT NULL CHECK (length(nombre) BETWEEN 1 AND 100)`, `telefono TEXT CHECK (telefono IS NULL OR length(telefono) BETWEEN 1 AND 40)`, `doc_nro TEXT CHECK (doc_nro IS NULL OR (length(doc_nro) IN (7, 8, 11) AND doc_nro NOT GLOB '*[^0-9]*'))`, `limite_centavos INTEGER NOT NULL DEFAULT 0 CHECK (limite_centavos BETWEEN 0 AND 10000000000)`, `activo INTEGER NOT NULL DEFAULT 1 CHECK (activo IN (0, 1))`, `created_at`, `updated_at`, `deleted_at` (con formato UTC `GLOB` y `CHECK ((activo = 1) = (deleted_at IS NULL))`).
     - Índices: `UNIQUE (doc_nro) WHERE doc_nro IS NOT NULL AND activo = 1`; índice `(activo, nombre COLLATE NOCASE)`.
     - Triggers: `cliente_sin_reemplazo`, `cliente_sin_delete`, `cliente_baja_con_saldo BEFORE UPDATE ON cliente` (aborta si pasa `activo 1 → 0` con `SUM(movimiento_cc.monto_centavos) <> 0`, Decisión 5a).
  2. **`movimiento_cc`** (registro de solo agregado):
     - Columnas (7.2 + `created_at`): `id INTEGER PRIMARY KEY CHECK (id > 0)`, `cliente_id INTEGER NOT NULL REFERENCES cliente (id)`, `venta_id INTEGER REFERENCES venta (id)`, `turno_id INTEGER REFERENCES caja_turno (id)` *(nullable solo cuando `tipo NOT IN ('CARGO', 'PAGO')`, para permitir `SALDO_INICIAL` sin turno abierto, Decisión 5a)*, `usuario_id INTEGER NOT NULL REFERENCES usuario (id)`, `tipo TEXT NOT NULL CHECK (tipo IN ('CARGO', 'PAGO', 'AJUSTE', 'SALDO_INICIAL'))`, `monto_centavos INTEGER NOT NULL CHECK (monto_centavos <> 0 AND monto_centavos BETWEEN -10000000000 AND 10000000000)`, `facturado INTEGER NOT NULL DEFAULT 0 CHECK (facturado IN (0, 1))`, `nota TEXT CHECK (nota IS NULL OR length(nota) <= 500)`, `fecha_hora` (UTC), `created_at` (UTC).
     - `CHECK`s de signo y uso: `tipo = 'CARGO' OR facturado = 0`; `tipo NOT IN ('CARGO', 'PAGO') OR turno_id IS NOT NULL`; `(tipo <> 'CARGO' OR monto_centavos > 0) AND (tipo <> 'PAGO' OR monto_centavos < 0)`.
     - Índices: `(cliente_id, fecha_hora, id)`, parcial `venta_id`, parcial `turno_id`, parcial `(cliente_id, fecha_hora, id) WHERE tipo = 'CARGO' AND facturado = 0` (FIFO `T-PC3-04`).
     - Triggers: `movimiento_cc_sin_reemplazo`, `movimiento_cc_sin_delete`, `movimiento_cc_inmutable BEFORE UPDATE` (bloquea toda mutación salvo `facturado` `0 → 1` en filas `tipo = 'CARGO'`, `CP-47`).
  3. **`pago`** (registro de solo agregado, compatible con `T-PC1-16/18/19/23`, `PC-2`, `PC-3`):
     - Columnas (7.2 + `created_at`): `id INTEGER PRIMARY KEY CHECK (id > 0)`, `venta_id INTEGER REFERENCES venta (id)`, `movimiento_cc_id INTEGER REFERENCES movimiento_cc (id)`, `devolucion_id INTEGER` *(sin `REFERENCES` hasta `T-PC1-19`)*, `turno_id INTEGER NOT NULL REFERENCES caja_turno (id)`, `intento_cobro_id INTEGER` *(sin `REFERENCES` hasta `PC-2`)*, `cuenta_cobro_id INTEGER` *(sin `REFERENCES` hasta `T-PC1-23`)*, `medio TEXT NOT NULL CHECK (medio IN ('EFECTIVO', 'TRANSFERENCIA', 'QR', 'TARJETA', 'FIADO'))`, `monto_centavos INTEGER NOT NULL CHECK (monto_centavos <> 0 AND monto_centavos BETWEEN -10000000000 AND 10000000000)`, `vuelto_centavos INTEGER NOT NULL DEFAULT 0 CHECK (vuelto_centavos BETWEEN 0 AND 10000000000)`, `estado TEXT NOT NULL DEFAULT 'APROBADO' CHECK (estado IN ('APROBADO', 'PENDIENTE', 'RECHAZADO', 'ANULADO'))`, `id_externo TEXT`, `aprobado_manual INTEGER NOT NULL DEFAULT 0 CHECK (aprobado_manual IN (0, 1))`, `autorizado_por INTEGER REFERENCES usuario (id)`, `marca_tarjeta TEXT`, `ultimos4 TEXT CHECK (ultimos4 IS NULL OR (length(ultimos4) = 4 AND ultimos4 NOT GLOB '*[^0-9]*'))`, `cuotas INTEGER CHECK (cuotas IS NULL OR cuotas >= 1)`, `lote TEXT`, `cupon TEXT`, `created_at` (UTC).
     - `CHECK`s: `(venta_id IS NOT NULL) + (movimiento_cc_id IS NOT NULL) + (devolucion_id IS NOT NULL) = 1`; `(devolucion_id IS NULL AND monto_centavos > 0) OR (devolucion_id IS NOT NULL AND monto_centavos < 0)`; `medio = 'EFECTIVO' OR vuelto_centavos = 0`.
     - Índices: `UNIQUE (id_externo) WHERE id_externo IS NOT NULL`; `UNIQUE (cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL`; `(turno_id, medio)`; parciales por `venta_id`, `movimiento_cc_id` y `devolucion_id`.
     - Triggers: `pago_sin_reemplazo`, `pago_sin_delete`, `pago_inmutable BEFORE UPDATE` (solo permite cambiar `estado` o asignar `id_externo` cuando `OLD.id_externo IS NULL AND OLD.aprobado_manual = 1` para el vínculo posterior de `T-PC2-07`; protege todos los importes, medio y FKs).
  4. **Integridad referencial en `venta.cliente_id` sin editar `0006_ventas.sql`:**
     - Índice parcial `venta_cliente ON venta (cliente_id) WHERE cliente_id IS NOT NULL`.
     - Triggers `venta_cliente_insert BEFORE INSERT ON venta` y `venta_cliente_update BEFORE UPDATE OF cliente_id ON venta` que exigen existencia en `cliente (id)` cuando `NEW.cliente_id IS NOT NULL`. *(No usa `ALTER TABLE`, preservando el contrato de `pragma_foreign_key_list('venta')` verificado en `ventas_test.go`.)*

- **Estados (7.4):**
  - No se agregan estados ni transiciones nuevas.
  - `AsignarCliente` (`W`): opera **solo** sobre `VentaEnCurso` (`v.Estado == VentaEnCurso` en dominio y `WHERE id = ? AND estado = 'EnCurso'` en SQLite), rechazando cualquier otro estado con `ErrTransicionInvalida`.
  - Si no existía venta `EnCurso` al usar `W` (Decisión 4a), crea una `VentaEnCurso` con `0` ítems y `cliente_id` asignado:
    - Al escanear luego un producto, `obtenerOCrearEnCurso` la retoma conservando el `cliente_id`.
    - `PausarTicketEnCurso` (`F3`) sigue rechazando tickets con `0` ítems activos (`ErrTicketVacio`), tengan o no `cliente_id`.
    - `RetomarTicketEnEspera` (`Q`) ya invoca `CancelarVacia` sobre cualquier `EnCurso` sin ítems activos, cerrando ordenadamente la venta vacía (aun si tenía `cliente_id`) sin dejar huérfanas ni borrar filas.
    - Al pausar con ítems (`F3`) y retomar (`Q`), `venta.cliente_id` persiste y su resumen `cliente` se hidrata con el saldo vigente.

- **Outbox:**
  - Sin eventos nuevos de outbox en esta tarea (efectos de `Alt+W` y `W` son locales en transacción SQLite única; impresión de recibo/factura de cobros queda fuera de alcance según `01-analisis.md`).

- **Efectivo esperado del turno (`RN-22`):**
  - En `contabilidad`, `EfectivoEsperadoTurnoAbierto` lee el turno `ABIERTO` (409 `sin_turno` si no hay) y suma en una instantánea de lectura:
    `esperado_efectivo_centavos = fondo_fijo_centavos + pagos_efectivo_ventas_centavos + cobros_cc_efectivo_centavos + devoluciones_efectivo_centavos`
    (consultando `pago` del `turno_id` con `medio = 'EFECTIVO' AND estado = 'APROBADO'`, desglosado según `venta_id`, `movimiento_cc_id` y `devolucion_id`).
  - Se expone en `GET /api/caja/turno/efectivo-esperado`, manteniendo intacto el payload de `GET /api/caja/turno` para no exponer el esperado en la barra principal ni romper el arqueo ciego de `F2` (`T-PC1-18`).

- **API (todas bajo `ProtegerOrigen` + `sesion.Exigir`, importes en `*_centavos`, fechas UTC `2006-01-02T15:04:05.000Z`):**
  - `GET /api/caja/features` → `200 {"fiado_enabled": bool}`
  - `GET /api/caja/turno/efectivo-esperado` → `200 {"turno_id", "fondo_fijo_centavos", "pagos_efectivo_ventas_centavos", "cobros_cc_efectivo_centavos", "devoluciones_efectivo_centavos", "esperado_efectivo_centavos"}` (`409 sin_turno`)
  - `GET /api/clientes?incluir_bajas=bool&q=texto` → `200 {"clientes": [...]}`
  - `POST /api/clientes` `{nombre, telefono, doc_nro, limite_centavos, saldo_inicial_centavos}` → `201 {"cliente": ...}` (`400 datos_invalidos`, `409 doc_repetido`, `409 no_disponible`, `409 falta_dueno`)
  - `GET /api/clientes/{id}` → `200 {"cliente": ...}` (`404 no_existe`)
  - `PUT /api/clientes/{id}` `{nombre, telefono, doc_nro, limite_centavos}` → `200 {"cliente": ...}` (`400`, `404`, `409 doc_repetido`, `409 cliente_inactivo`, `409 no_disponible`)
  - `POST /api/clientes/{id}/baja` → `204` (`404`, `409 cliente_inactivo`, `409 cliente_con_saldo`, `409 no_disponible`)
  - `POST /api/clientes/{id}/reactivar` → `204` (`404`, `409 cliente_ya_activo`, `409 doc_repetido`, `409 no_disponible`)
  - `GET /api/clientes/{id}/movimientos` → `200 {"cliente": ..., "movimientos": [...]}` (`404 no_existe`)
  - `POST /api/clientes/{id}/pagos` `{monto_centavos, efectivo_recibido_centavos?, nota?}` → `201 {"cliente", "movimiento", "pago", "efectivo_recibido_centavos", "saldo_anterior_centavos", "saldo_actual_centavos"}` (`400`, `404`, `409 sin_turno | cliente_inactivo | sin_deuda | abono_supera_deuda | no_disponible`)
  - `GET /api/clientes/deudores?min_dias=int` → `200 {"deudores": [{"cliente", "ultimo_movimiento", "dias_deuda"}]}`
  - `POST /api/caja/ticket/cliente` `{"cliente_id": int | null}` → `200 {"venta": VentaSalida | null}` (`400`, `404`, `409 sin_turno | cliente_inactivo | transicion_invalida | no_disponible`)
  - `ventaSalida` (en `GET /api/caja/ticket`, `POST .../escanear`, `POST .../supr`, `GET/POST .../espera`) suma `"cliente": null | {id, nombre, telefono, limite_centavos, saldo_centavos, estado_deuda}`.

- **Frontend:**
  - `stores/ruta.svelte.ts` + `App.svelte`: agrega `#/clientes` → `Clientes.svelte` (barra superior con vuelta a `#/`, ABM con saldo inicial solo al crear y baja bloqueada con saldo ≠ 0, pestaña Lista semanal de deudores ordenada por mayor deuda con días desde último movimiento y filtro opcional `≥ 7 días`, ficha de movimientos en hora `America/Argentina/Buenos_Aires`, cobro en efectivo con turno abierto y botones `wa.me`).
  - `lib/whatsapp.ts`: `normalizarTelefonoAR` (limpia formato, remueve `0`/`15` local y antepone `549` si corresponde; devuelve `null` si falta o no tiene dígitos válidos), `urlWhatsApp` (`https://wa.me/{num}?text={encodeURIComponent(...)}`) y textos prearmados (`RF-44`).
  - `lib/clientesApi.ts`: cliente HTTP estricto con centavos enteros.
  - `CajaPC.svelte`: enlace `"Clientes"` (`#/clientes`) en barra superior; banner de cliente asignado visible aun con 0 ítems y aviso destacado no bloqueante (`amber` para `dentro_limite`, `red` para `limite_superado`); apertura/cierre de `ModalAsignarCliente.svelte` (`W`) y `ModalCobroCC.svelte` (`Alt+W`). Tras confirmar `Alt+W`, recarga el ticket en curso si coincide el cliente para mantener el saldo del banner actualizado.
  - Teclado y lector (`frontend/src/teclado/` y `RN-15`): habilitar `asignar_cliente` y `cobro_cuenta_corriente` en `acciones.ts`; `caja.ts` suma acciones y navegación `↑`/`↓` en modal cliente; ambos modales operan en `tipoModal = 'ignorar'` (`MODAL` en indicador, letras escriben en el modal, `Esc`/`Alt+V` cierran); `CajaPC.svelte` agrega guardia ADR 0013 en `alLeer` para ignorar ráfagas del lector iniciadas con `W` cuando `ModalAsignarCliente` acaba de abrirse (`audio.error()` + `"Cerrá esta ventana antes de escanear."`).

## Plan de pruebas

Todas las pruebas usan SQLite temporal en `t.TempDir()`, reloj falso (`reloj.Falso`), adaptadores/clientes falsos, sin `time.Sleep`, sin red externa y sin rutas de producción (`/var/lib/pos`). Pruebas heredadas que cambian: `backend/migrations/esquema_test.go` (`TestEsquema_TablasStrict` suma `cliente`, `movimiento_cc` y `pago`) y `frontend/src/teclado/caja.test.ts` (líneas 486 y 490: `t('w')` y `t('w', { alt: true })` pasan de `'no_disponible'` a `'abrir_asignar_cliente'` y `'abrir_cobro_cc'`).

### 1. Esquema y migración SQLite (`backend/migrations/esquema_test.go`, `backend/migrations/clientes_cc_pagos_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEsquema_TablasStrict` (sumar `"cliente"`, `"movimiento_cc"` y `"pago"` a la lista ordenada esperada `quiero` y exigir `strict = 1` en todas) | esquema SQLite | `7.2`, `RNF-14` | `backend/migrations/esquema_test.go` |
| `TestClientes0007_MigracionesAnterioresIntactas` (SHA-256 intacto de `0001` a `0006`; `0007_clientes_cc_pagos.sql` registrada en `schema_migraciones` con `version = 7` y su checksum SHA-256) | esquema SQLite | `RNF-14`, `7.2` | `backend/migrations/clientes_cc_pagos_test.go` |
| `TestClientes0007_ColumnasIndicesYCheck` (`STRICT = 1`, columnas y `CHECK`s de `cliente`, `movimiento_cc` y `pago`, unicidades `doc_nro` activo, `id_externo` y `(cuenta_cobro_id, lote, cupon)`, índice parcial FIFO, signos, `vuelto_centavos = 0` fuera de `EFECTIVO`, fechas UTC) | esquema SQLite | `7.2`, `RF-21`, `RF-71`, `RNF-12`, `RNF-14`, `RNF-15` | `backend/migrations/clientes_cc_pagos_test.go` |
| `TestClientes0007_SoloAgregadoReemplazoYBajaConSaldo` (bloquea `DELETE`, `REPLACE`/upsert sin `recursive_triggers`, baja lógica con saldo ≠ 0 e inmutabilidad salvo `facturado 0 → 1` en `CARGO` y vínculo `id_externo` en `pago` manual) | esquema SQLite | `7.2`, `RNF-14`, `RF-21` | `backend/migrations/clientes_cc_pagos_test.go` |
| `TestClientes0007_IntegridadVentaClienteID` (triggers `venta_cliente_insert` y `venta_cliente_update` validan existencia en `cliente`, preservan `venta_estado_final` de `0006` y dejan intacta `pragma_foreign_key_list('venta')`) | esquema SQLite | `7.2`, `RNF-14` | `backend/migrations/clientes_cc_pagos_test.go` |

### 2. Go dominio y SQLite de `contabilidad` (`backend/internal/contabilidad/dominio/clientes_test.go`, `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestValidarCliente_Tabla` (`nombre` 1–100, `telefono` opcional `<= 40`, `doc_nro` 7/8/11 dígitos, `limite_centavos` y `saldo_inicial_centavos` en rango válido) | tabla Go | `RF-21`, `RF-71`, `RNF-12` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestNormalizarBusquedaClientes_Tabla` (búsqueda normalizada sin mayúsculas ni tildes) | tabla Go | `RF-21`, `RF-71` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestEvaluarEstadoDeudaYLimite_Tabla` (sin tope, `dentro_limite`, borde `saldo == limite` → `limite_superado`, `SuperaLimite`) | tabla Go | `RF-71`, `RNF-12`, `@PC-1 HU-07` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestValidarCobroCC_Tabla` (abono parcial/total, vuelto opcional, rechazos `ErrSinDeuda`, `ErrAbonoSuperaDeuda`, `efectivo_recibido < abono`, nota > 500) | tabla Go | `RF-21`, `CP-29`, `RNF-12`, `@PC-1 HU-07` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestCalcularDiasDeudaBA_Tabla` (días calendario en `America/Argentina/Buenos_Aires`, cruce de medianoche UTC/BA y borde 6 vs 7 días) | tabla Go | `RF-71`, `RNF-15` | `backend/internal/contabilidad/dominio/clientes_test.go` |
| `TestSQLiteClientes_CRUDUnicidadYBusqueda` (ABM, `doc_nro` único solo entre activos, búsqueda normalizada, baja/reactivación) | integración SQLite | `RF-21`, `RF-71`, `RNF-14`, `RNF-15` | `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` |
| `TestSQLiteClientes_MovimientosDeudoresYEfectivoEsperadoRN22` (saldo = `SUM(movimiento_cc)`, `ListarDeudores` orden `saldo DESC`, suma `RN-22` filtrando turno/`EFECTIVO`/`APROBADO`) | integración SQLite | `RF-21`, `RF-71`, `RN-22`, `CP-29`, `RNF-12`, `RNF-14` | `backend/internal/contabilidad/adaptadores/sqlite/clientes_test.go` |

### 3. Go servicio y HTTP de `contabilidad` (`backend/internal/contabilidad/servicio/clientes_test.go`, `backend/internal/contabilidad/adaptadores/http/clientes_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestServicioClientes_ABMSaldoInicialYBaja` (alta con `SALDO_INICIAL` atómico sin turno, baja bloqueada con saldo ≠ 0, deudores con `min_dias = 7`) | integración SQLite | `RF-21`, `RF-05`, `RF-71`, `RNF-03`, `RNF-12`, `RNF-14`, `RNF-15` | `backend/internal/contabilidad/servicio/clientes_test.go` |
| `TestServicioClientes_CobroCC_EfectivoRN22YRechazos` (`$20.000` fondo + `$10.000` CC con recibido `$20.000` → vuelto `$10.000`, saldo `$5.000`, esperado `$30.000`; rechazos `ErrSinTurno`, `ErrSinDeuda`, `ErrAbonoSuperaDeuda`, `fiado_enabled=false`; sin filas extra en `log_auditoria`) | integración SQLite | `RF-21`, `RF-20`, `RF-46`, `RN-21`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `RNF-10`, `RNF-12` | `backend/internal/contabilidad/servicio/clientes_test.go` |
| `TestHTTP_Clientes_SeguridadYSinTurno` (`401`/`403`, ABM/deudores sin turno OK, cobro y efectivo esperado `409 sin_turno`) | HTTP `httptest` | `RF-20`, `RF-21`, `RNF-04`, `RNF-09` | `backend/internal/contabilidad/adaptadores/http/clientes_test.go` |
| `TestHTTP_Clientes_ContratoABMDeudoresYMovimientos` (contrato JSON completo, `400`/`404`/`409`, enteros `*_centavos`, UTC `...Z`) | HTTP `httptest` | `RF-21`, `RF-44`, `RF-71`, `RNF-09`, `RNF-12`, `RNF-15` | `backend/internal/contabilidad/adaptadores/http/clientes_test.go` |
| `TestHTTP_Clientes_CobroCC_EfectivoEsperadoYFlags` (`POST /api/clientes/{id}/pagos`, `GET /api/caja/turno/efectivo-esperado` sin filtrar esperado en `GET /api/caja/turno`, `fiado_enabled=false` → `409 no_disponible`) | HTTP `httptest` | `RF-21`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `10.5`, `RNF-10`, `RNF-12` | `backend/internal/contabilidad/adaptadores/http/clientes_test.go` |

### 4. Go `pos` y proceso real (`backend/internal/pos/servicio/clientes_test.go`, `backend/internal/pos/adaptadores/http/clientes_test.go`, `backend/cmd/server/clientes_test.go`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestPOS_AsignarCliente_TicketVacioConItemsYQuitar` (`W` con `0` ítems crea `EnCurso` con `cliente_id`, escaneo posterior la reutiliza, quitar con `nil`, `F3` rechaza vacía, `Q` cancela vacía sin borrar filas) | integración SQLite + falso | `RF-21`, `RF-71`, `RF-02`, `RNF-07`, `RNF-08`, `RNF-14`, `7.4` | `backend/internal/pos/servicio/clientes_test.go` |
| `TestPOS_AsignarCliente_EsperaEstadosYAdaptadorReal` (`F3`/`Q` conserva `cliente_id` e hidrata saldo vigente; adaptador real `contabilidad`; rechazos sin turno, `fiado_enabled=false`, inactivo, `EsperandoPago`/`Confirmada`/`Pausada`) | integración SQLite real/falso | `RF-21`, `RF-71`, `RF-20`, `RNF-07`, `RNF-08`, `RNF-10`, `7.4` | `backend/internal/pos/servicio/clientes_test.go` |
| `TestHTTP_TicketCliente_SeguridadYContrato` (`401`/`403`/`405`/`400`/`404`/`409`, `POST /api/caja/ticket/cliente`, serialización `"cliente"` en ticket/espera) | HTTP `httptest` | `RF-21`, `RF-71`, `RNF-04`, `RNF-09`, `RNF-12` | `backend/internal/pos/adaptadores/http/clientes_test.go` |
| `TestRun_ClientesCC_HU07_RN22_Y_Reinicio` (proceso real `run`: flujo completo `W` + `Alt+W` `$10.000` + `RN-22` `$30.000` + persistencia tras reinicio) | proceso real | `RF-21`, `RF-05`, `RF-44`, `RF-71`, `RN-21`, `RN-22`, `CP-29`, `@PC-1 HU-07`, `RNF-03`, `RNF-04`, `RNF-12`, `RNF-14`, `RNF-15` | `backend/cmd/server/clientes_test.go` |
| `TestRun_FiadoDeshabilitadoPorConfig` (`fiado_enabled: false` en `features.json` → `GET /api/caja/features` `false` y `409 no_disponible`) | proceso real | `10.5`, `RNF-10`, `RF-21` | `backend/cmd/server/clientes_test.go` |

### 5. Frontend Vitest (`frontend/src/lib/whatsapp.test.ts`, `frontend/src/lib/clientesApi.test.ts`, `frontend/src/teclado/caja.test.ts`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `normalizarTelefonoAR` y enlaces `urlWhatsAppSaldo` / `urlWhatsAppPago` (normalización AR a `549`, URL-encoding, centavos sin float, `null` sin teléfono válido) | Vitest | `RF-44`, `RF-71`, `1.5 [S9]`, `RNF-12` | `frontend/src/lib/whatsapp.test.ts` |
| `crearClienteClientesApi` (endpoints clientes/features/efectivo-esperado, validación entera local, propagación `409`/offline) | Vitest | `RF-21`, `RF-05`, `RF-71`, `RN-22`, `RNF-03`, `RNF-09`, `RNF-12` | `frontend/src/lib/clientesApi.test.ts` |
| `teclado/caja.test.ts` (actualización líneas 486/490: `W` → `'abrir_asignar_cliente'`, `Alt+W` → `'abrir_cobro_cc'`, `fiadoHabilitado: false`, navegación modal `↑`/`↓`/`Enter`/`Esc`/`Alt+V`, ayuda `H`) | Vitest | `RF-27`, `RF-21`, `RN-15`, `CP-46`, `RNF-16`, `10.5` | `frontend/src/teclado/caja.test.ts` |

### 6. Frontend Playwright E2E (`frontend/e2e/caja-clientes.spec.ts`)

| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `@PC-1 HU-07` parcial + `Acepta` 1 + `CP-29` ("Juan Pérez" `$15.000`, `W` en ticket vacío con aviso amarillo, `Alt+W` `$10.000` con recibido `$20.000`/vuelto `$10.000`, saldo `$5.000`, `wa.me` con `$10.000` y `$5.000`, efectivo esperado `$30.000` sin mostrarse en cabecera) | Playwright | `@PC-1 HU-07`, `RF-21`, `RF-44`, `RF-71`, `RN-22`, `CP-29`, `CP-46`, `RNF-01`, `RNF-12`, `RNF-16` | `frontend/e2e/caja-clientes.spec.ts` |
| `RF-71` aviso rojo por límite (`saldo >= limite`), `F3`/`Q` conserva cliente, `F3` en ticket vacío con cliente (`audio.error()`) y quitar cliente con `W` | Playwright | `RF-71`, `RF-21`, `RF-02`, `RF-31` | `frontend/e2e/caja-clientes.spec.ts` |
| `Acepta` 2 — `#/clientes`: ABM (baja bloqueada con saldo ≠ `$0`, baja OK con `$0`), ficha de movimientos en hora BA y lista de deudores ordenada por deuda, filtro `≥ 7 días`, enlace `wa.me` y `"Sin teléfono"` | Playwright | `RF-44`, `RF-71`, `RF-21`, `11`, `RNF-15` | `frontend/e2e/caja-clientes.spec.ts` |
| `RN-15`, `CP-37`, `CP-46`, `RF-27`, `RF-31` y offline `RNF-03`: modales `W` y `Alt+W` en modo `MODAL`, lector ignorado (incluida ráfaga iniciada con `W`, ADR 0013) con `tonosError` y `"Cerrá esta ventana antes de escanear."`, `Esc`/`Alt+V`, ayuda `H` con `W`/`Alt+W` activas y cero tráfico externo | Playwright | `RN-15`, `CP-37`, `CP-46`, `RF-27`, `RF-31`, `RF-05`, `RNF-03`, `RNF-16` | `frontend/e2e/caja-clientes.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e`, `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-15`.
- Criterio manual para el Dueño:
  1. Abrir caja con `F` ($20.000). En `#/clientes`, crear un cliente con saldo inicial $15.000, límite $20.000 y teléfono móvil AR.
  2. Volver a `#/`, presionar `W`, elegir el cliente con `↑`/`↓` + `Enter` (sin haber escaneado ítems): verificar que queda asignado y muestra el aviso amarillo de deuda de $15.000 sin bloquear el campo de código.
  3. Presionar `Alt+W`, elegir el cliente, cobrar $10.000 (probando opcionalmente "Efectivo recibido" $20.000 → vuelto $10.000): verificar que su nuevo saldo queda en $5.000, se ofrece el enlace `wa.me` con el nuevo saldo y `GET /api/caja/turno/efectivo-esperado` refleja $30.000 ($20.000 + $10.000).
  4. Ir a `#/clientes` → Lista de deudores: verificar orden por mayor deuda, días transcurridos, filtro `≥ 7 días`, enlace `wa.me` habilitado en clientes con teléfono y botón deshabilitado `"Sin teléfono"` en los que no tienen.
- [Persona]: no aplica.

## Decisiones
- ADR necesarios: `docs/decisiones/0016-clientes-cuenta-corriente.md` (en F6) para registrar triggers referenciales de `venta.cliente_id`, diseño de `pago` compatible con `T-PC1-16..23`/`PC-2`, `movimiento_cc.turno_id` nullable para `SALDO_INICIAL`, endpoint dedicado `GET /api/caja/turno/efectivo-esperado` (preservando arqueo ciego `F2`) y las 5 definiciones aprobadas en F1.
- Propuestas al documento maestro: ninguna en esta tarea.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-datos, revisor-dinero, revisor-pagos, revisor-seguridad, revisor-caja, verificador

## Fuera de alcance
- Cobro con medio `5` Fiado, creación de `CARGO` y disparo de PIN/auditoría `RN-21` por superar el límite (`CP-34`, tramo `5` de `HU-07`) → `T-PC1-16`.
- Impresión de ticket con cliente/saldo o recibo ESC/POS y pulso al cajón en `Alt+W` → `T-PC1-17`.
- Movimientos de caja (`R`, `Alt+I`, `Y`), arqueo ciego `F2`, Cierre `X`/`Z` → `T-PC1-18`.
- Devolución de venta fiada con `AJUSTE` → `T-PC1-19`.
- Cobro de CC por Transferencia/QR/Tarjeta Manual (`T-PC1-23`), MP integrado (`PC-2`), facturación FIFO de cobros digitales CC (`T-PC3-04`, `CP-47`) y envío digital de tickets/facturas (`T-PC3-06`).
- Migración de clientes/saldos desde PostgreSQL de StarPOS (`T-PC1-27`) y restricción de edición de límites por rol Cajero (`T-PC4-02`).

## Riesgos
- **Esquema `pago` compartido hacia adelante (`T-PC1-16/19/23`, `PC-2/3`):** al crearse antes que `devolucion`, `intento_cobro` y `cuenta_cobro`, las columnas y `CHECK`s siguen 7.2 y `pago_inmutable` permite vincular `id_externo` solo si era `aprobado_manual` con `id_externo IS NULL` (`T-PC2-07`), evitando migraciones correctivas.
- **Venta `EnCurso` creada con `W` antes de escanear ítems:** `PausarTicketEnCurso` (`F3`) ya la rechaza con `ErrTicketVacio` y `RetomarTicketEnEspera` (`Q`) la cierra con `CancelarVacia`; en `CajaPC.svelte` la UI debe renderizar el banner del cliente aunque `items.length === 0`.
- **Ráfaga del lector iniciada con `W` en `ESCANEO` (ADR 0013):** la primera tecla abre `ModalAsignarCliente`; la guardia en `alLeer` de `CajaPC.svelte` ignora el resto de la ráfaga con `audio.error()` y `AVISO_MODAL` sin escribir ni tocar el ticket.
- **Arqueo ciego `F2` (`T-PC1-18`) y tests de `turno_test.go`:** exponer `esperado_efectivo_centavos` en `GET /api/caja/turno/efectivo-esperado` deja intacto `GET /api/caja/turno` sin filtrar ese dato a la pantalla de caja.
- **Manejo de `https://wa.me/...` en Tauri 2 / WebKitGTK y Playwright:** usar `<a target="_blank" rel="noopener noreferrer">` para no sacar al cajero de la vista actual; en E2E validar `href` normalizado sin navegar la pestaña.
