# 0016 — Clientes, cuenta corriente, tabla `pago`, `movimiento_cc` y efectivo esperado

- Estado: aceptada (2026-12-05)
- Tarea: T-PC1-15
- Cambiado en parte por: ADR 0120 (la deuda inicial se puede corregir después de crear el cliente)
- Requisitos: RF-21, RF-44, RF-71, RF-05, RF-06, RF-20, RF-27, RF-31, RF-46, RN-15, RN-21, RN-22, RNF-01, RNF-03, RNF-04, RNF-07, RNF-08, RNF-09, RNF-12, RNF-14, RNF-15, RNF-16, HU-07, CP-29, CP-37, CP-46, 1.5 [S9], 7.2, 7.4, 10.5, 11

## Contexto
`T-PC1-10` dejó `venta.cliente_id` en `0006_ventas.sql` sin `REFERENCES` porque `cliente` aún no existía, y `T-PC1-11` dejó `W` (`asignar_cliente`) y `Alt+W` (`cobro_cuenta_corriente`) como no disponibles. Hacía falta incorporar el ABM de clientes, la cuenta corriente (`movimiento_cc`), los cobros en efectivo del turno (`pago`) integrados al cálculo de efectivo esperado (`RN-22`), la asignación al ticket (`W`), el aviso de deuda y la lista semanal de deudores con enlaces `wa.me`, manteniendo compatibilidad con las migraciones previas (`0001`–`0006`), con el arqueo ciego `F2` (`T-PC1-18`) y con las tareas posteriores que comparten `pago` y `movimiento_cc` (`T-PC1-16`, `T-PC1-18`, `T-PC1-19`, `T-PC1-23`, `PC-2`, `PC-3`).

Durante el análisis (F1), el Dueño aprobó cinco definiciones de comportamiento visible:
1. **Acceso a Clientes (1a):** vista dedicada `#/clientes` desde la barra superior de la caja + enlace/botón en los modales `W` y `Alt+W`, sin modificar `config/atajos.json`.
2. **Cobro `Alt+W` (2a):** abono acotado a `> $0` y `<= saldo_actual`, con campo opcional «Efectivo recibido» para calcular vuelto (`vuelto_centavos` en `pago`); solo el neto abonado impacta en el saldo y en el efectivo esperado (`RN-22`).
3. **Lista semanal de deudores y `wa.me` (3a):** lista de todos los clientes activos con `saldo > $0` ordenados por mayor deuda, días desde el último movimiento en hora de Buenos Aires y filtro opcional `≥ 7 días`; `telefono` opcional en el alta y botón `wa.me` deshabilitado (`"Sin teléfono"`) si falta o es inválido.
4. **Asignar cliente `W` (4a):** permitido con turno abierto incluso antes de escanear el primer ítem (creando `VentaEnCurso` con `0` ítems y `cliente_id`); aviso destacado no bloqueante en caja (amarillo dentro del límite, rojo si lo alcanzó o superó).
5. **Saldo inicial manual y baja lógica (5a):** campo opcional «Saldo inicial» solo al crear el cliente (genera `SALDO_INICIAL` inmutable en `movimiento_cc` en la misma transacción); impedir la baja lógica si `saldo ≠ $0`.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Integridad de `venta.cliente_id` | Índice parcial `venta_cliente` y triggers `venta_cliente_insert` / `venta_cliente_update` en `0007_clientes_cc_pagos.sql` sin editar `0006_ventas.sql` | Editar `0006_ventas.sql` o recrear la tabla `venta` en `0007` | Las migraciones aplicadas no se editan (`RNF-14`); recrear `venta` cambiaría `pragma_foreign_key_list('venta')` verificado en `ventas_test.go` |
| Esquema `pago` | Crear `pago` completo según 7.2 desde `0007`, dejando `devolucion_id`, `intento_cobro_id` y `cuenta_cobro_id` como enteros nullable sin `REFERENCES` hasta `T-PC1-19`/`PC-2`/`T-PC1-23` | Crear un `pago` reducido solo para `EFECTIVO` y alterarlo después | Evita migraciones correctivas y recreación de tablas con triggers; mantiene la restricción `(venta_id IS NOT NULL) + (movimiento_cc_id IS NOT NULL) + (devolucion_id IS NOT NULL) = 1` desde el inicio |
| `movimiento_cc.turno_id` para `SALDO_INICIAL` | Columna `turno_id` nullable con `CHECK (tipo NOT IN ('CARGO', 'PAGO') OR turno_id IS NOT NULL)` | Exigir `turno_id NOT NULL` para todos los movimientos | El alta inicial de clientes con deuda previa (manual o por migración `T-PC1-27`) debe poder hacerse desde `#/clientes` sin exigir caja abierta; `CARGO` y `PAGO` sí exigen turno |
| Protección ante `UPDATE OR REPLACE` / `REPLACE` con `recursive_triggers = 0` | En `pago_inmutable`, verificar que un nuevo `id_externo` no colisione con otra fila; en `cliente`, agregar `cliente_doc_unico_update` (`BEFORE UPDATE OF doc_nro, activo`) y ampliar `cliente_sin_reemplazo` | Confiar solo en índices `UNIQUE` y `BEFORE DELETE` | En SQLite con `PRAGMA recursive_triggers = 0`, `UPDATE OR REPLACE` y `REPLACE` borran la fila colisionante por índice único sin disparar `BEFORE DELETE`; los triggers `BEFORE INSERT`/`UPDATE` lo abortan antes de borrar |
| Exposición de efectivo esperado (`RN-22`) | Endpoint dedicado `GET /api/caja/turno/efectivo-esperado` en `contabilidad`, dejando `GET /api/caja/turno` sin ese campo | Sumar `esperado_efectivo_centavos` dentro de `GET /api/caja/turno` y ocultarlo en UI | Evita exponer el efectivo esperado en la carga normal de caja y preserva intacto el arqueo ciego `F2` (`T-PC1-18`) y los contratos de `turno_test.go` |
| Frontera hexagonal `pos` / `contabilidad` | Puerto `pos/servicio.Clientes` implementado por `pos/adaptadores/contabilidad` delegando en `contabilidad/servicio.Servicio.ResumenClienteEn`, y doble programable en `pos/adaptadores/falso` | Importar `contabilidad` desde `pos/servicio` o consultar la tabla `cliente` desde `pos/adaptadores/sqlite` | Respeta `RNF-07`/`RNF-08`: `contabilidad` es el único dueño de `cliente`, `movimiento_cc` y `pago` |
| Feature flag `fiado_enabled` (`10.5`) | Endpoint de solo lectura `GET /api/caja/features` en `shared/flags` y `NuevoConFlags` / `NuevoConClientes` rechazando con `409 no_disponible` cuando está apagado | Leer `features.json` solo al compilar o ignorar el flag hasta `T-PC1-24` | Permite apagar fiado por configuración sin recompilar y mantiene consistente backend, `ACCIONES_IMPLEMENTADAS` y ayuda `H` |

## Decisión
1. **Migración `0007_clientes_cc_pagos.sql` (`STRICT`):**
   - Crea `cliente` (maestro con borrado lógico `activo`/`deleted_at`, `doc_nro` único entre activos cuando se informa, `limite_centavos` y triggers `cliente_sin_reemplazo`, `cliente_sin_delete`, `cliente_id_inmutable`, `cliente_doc_unico_update` y `cliente_baja_con_saldo`).
   - Crea `movimiento_cc` (solo agregado; tipos `CARGO`, `PAGO`, `AJUSTE`, `SALDO_INICIAL`; `turno_id` obligatorio en `CARGO`/`PAGO` y nullable en `SALDO_INICIAL`/`AJUSTE`; `facturado` solo mutable `0 → 1` en `CARGO` para `CP-47`; índice parcial FIFO `(cliente_id, fecha_hora, id) WHERE tipo = 'CARGO' AND facturado = 0`).
   - Crea `pago` (solo agregado; medios `EFECTIVO`, `TRANSFERENCIA`, `QR`, `TARJETA`, `FIADO`; `CHECK` de pertenencia exclusiva a `venta_id`, `movimiento_cc_id` o `devolucion_id`; `vuelto_centavos = 0` fuera de `EFECTIVO`; índices únicos `pago_id_externo` y `pago_cupon_manual`; `pago_inmutable` solo habilita cambiar `estado` o asignar un `id_externo` no colisionante desde `aprobado_manual = 1`).
   - Agrega el índice parcial `venta_cliente` y los triggers `venta_cliente_insert` / `venta_cliente_update` sobre `venta`.
2. **Módulo `contabilidad` y efectivo esperado (`RN-22`):**
   - `contabilidad/dominio/clientes.go` implementa validaciones en `dinero.Centavos` (`int64`), normalización de búsqueda sin mayúsculas ni tildes, evaluación de deuda/límite (`sin_deuda`, `dentro_limite`, `limite_superado` cuando `limite > 0 && saldo >= limite`), validación de cobro CC con vuelto opcional y cálculo de días de deuda calendario en `America/Argentina/Buenos_Aires`.
   - `contabilidad/servicio/clientes.go` ejecuta ABM (con `SALDO_INICIAL` atómico en el alta sin exigir turno), listado de deudores, ficha de movimientos, cobro CC `EFECTIVO` en turno `ABIERTO` (inserta `movimiento_cc` `PAGO` negativo + `pago` `EFECTIVO` positivo en la misma transacción) y `EfectivoEsperadoTurnoAbierto`.
   - Expone `/api/clientes*` y `GET /api/caja/turno/efectivo-esperado`, dejando `GET /api/caja/turno` sin cambios.
3. **Asignación de cliente en `pos` (`W`):**
   - `POST /api/caja/ticket/cliente` (`AsignarCliente`) solo opera en estado `EnCurso` (`7.4`) con turno abierto. Si no hay ticket en curso, crea uno vacío con el `cliente_id`; al escanear luego se reutiliza, `F3` rechaza tickets vacíos (`ErrTicketVacio`), `Q` cancela una venta vacía ordenadamente (`CancelarVacia`), y pausar/retomar un ticket con ítems preserva `cliente_id` e hidrata su saldo vigente.
4. **Frontend, teclado y `wa.me`:**
   - Nueva vista `#/clientes` (`Clientes.svelte`) y modales `ModalAsignarCliente.svelte` (`W`) y `ModalCobroCC.svelte` (`Alt+W`), ambos en modo `MODAL` (`tipoModal = 'ignorar'`, lector rechazado con sonido de error y `"Cerrá esta ventana antes de escanear."`, incluida la guardia ADR 0013 para lecturas iniciadas con `W`).
   - `CajaPC.svelte` muestra enlace a `#/clientes`, banner del cliente asignado (aun con 0 ítems) con aviso amarillo/rojo no bloqueante, y filtra `asignar_cliente` y `cobro_cuenta_corriente` de la ayuda `H` cuando `!fiadoHabilitado`.
   - `frontend/src/lib/whatsapp.ts` normaliza teléfonos móviles argentinos a `549` y construye enlaces `https://wa.me/...` con textos prearmados (`RF-44`), sin APIs ni credenciales externas (`1.5 [S9]`).
5. **Auditoría y PIN (`RN-21`):**
   - Ninguna acción de `T-PC1-15` pide PIN ni escribe en `log_auditoria` porque la tabla cerrada de `RN-21` reserva el PIN y la auditoría para «Vender fiado por encima del límite del cliente» (`T-PC1-16` / `CP-34`).

## Consecuencias
- Quedan listas las tablas `cliente`, `movimiento_cc` y `pago` para `T-PC1-16` (`5` Fiado y `CP-34`), `T-PC1-18` (arqueo/cierres `RN-22`), `T-PC1-19` (devoluciones con `AJUSTE`), `T-PC1-23` (medios manuales), `T-PC1-27` (migración StarPOS), `PC-2` y `PC-3` (`CP-47`).
- Se actualizaron dos pruebas heredadas según el plan: `backend/migrations/esquema_test.go` (`TestEsquema_TablasStrict` suma `cliente`, `movimiento_cc`, `pago`) y `frontend/src/teclado/caja.test.ts` (`W` y `Alt+W` pasan de `'no_disponible'` a `'abrir_asignar_cliente'` y `'abrir_cobro_cc'`).
- `config/atajos.json` y `docs/analisis-funcional.md` no cambian.
- Cambios en `CLAUDE.md`: ninguno.

## Cómo se revierte
1. Si la migración `0007_clientes_cc_pagos.sql` todavía no se aplicó en producción, eliminar `0007_clientes_cc_pagos.sql` y `clientes_cc_pagos_test.go`, y restaurar `esquema_test.go`. Si ya se aplicó, restaurar el backup previo a la actualización (`RF-74`) o crear una migración nueva hacia adelante que retire triggers/tablas.
2. Quitar `backend/internal/shared/flags/http.go`, `clientes*.go` de `contabilidad`, el puerto `Clientes` y `AsignarCliente` de `pos`, y revertir el cableado en `backend/cmd/server/main.go`.
3. En el frontend, quitar `#/clientes`, `Clientes.svelte`, `ModalAsignarCliente.svelte`, `ModalCobroCC.svelte`, `lib/whatsapp.ts` y `lib/clientesApi.ts`, retirar `'asignar_cliente'` y `'cobro_cuenta_corriente'` de `ACCIONES_IMPLEMENTADAS`, y revertir `CajaPC.svelte`, `ModalEspera.svelte`, `ticket.ts`, `ticket.svelte.ts`, `caja.ts` y `caja.test.ts`.
