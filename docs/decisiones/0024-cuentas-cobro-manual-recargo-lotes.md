# 0024 — Cuentas de cobro Manual, recargo por cuotas, auditoría y conciliación de lotes

- Estado: aceptada (2026-12-08)
- Tarea: T-PC1-23
- Requisitos: RF-06, RF-07, RF-20, RF-33, RF-46, RF-53, RF-77, RN-04, RN-08, RN-12, RN-15, RN-21, RN-22, RNF-08, RNF-12, RNF-13, RNF-16, HU-16 (@PC-1), CP-39

## Contexto
Con efectivo y fiado ya operativos (ADR 0017) y la tabla `pago` preparada en `0007_clientes_cc_pagos.sql`, T-PC1-23 suma las cuentas de cobro en modo `MANUAL` asociadas a un `CUIT_MONOTRIBUTO` (RF-07), Transferencia (`2`), QR (`3`) y Tarjeta (`4`) con el puerto `TerminalTarjeta` (RF-53, RF-77), pagos mixtos `1`–`5`, recargo por cuotas en tarjeta, devoluciones por esos medios (`Alt+T`), arqueo por cuenta en `X`/`F2`/`Z`/`F6` y conciliación de lotes de tarjeta al cierre `Z` (RN-22).

El documento maestro necesitaba definiciones concretas para PC-1:
1. Cómo filtrar en `2`/`3` vs. `4` qué cuentas `MANUAL` admiten Transferencia, QR o Tarjeta, y cómo manejar la baja lógica de los maestros (`cuit_monotributo`, `cuenta_cobro`).
2. Cómo modelar el recargo por cuotas en Tarjeta Manual sin romper la suma de pagos ni la integridad contable.
3. Cómo persistir la conciliación por lote (RN-22) respetando la regla de solo agregado y sin bloquear el Cierre Z.
4. Qué auditoría corresponde a los cobros manuales en PC-1 (RN-21) y cómo se selecciona el adaptador de `TerminalTarjeta` sin tocar red.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Medios por cuenta (`cuenta_cobro`) | Columnas explícitas `admite_transferencia`, `admite_qr`, `admite_tarjeta` (`0/1`) con `CHECK (suma >= 1)` | Inferir el medio por `alias`/`cvu` vs. `terminal_id` | Una cuenta `MANUAL` puede operar transferencia y QR con los mismos datos bancarios; los flags explícitos evitan ambigüedad |
| Baja lógica en `cuit_monotributo` y `cuenta_cobro` | `activo` (`0/1`) + `deleted_at` nullable con `CHECK ((activo = 1) = (deleted_at IS NULL))` | Solo `activo` sin `deleted_at` | Alinea los maestros con el resto de 7.2 y permite validar integridad al dar de baja/reactivar (`RowsAffected() == 1`) |
| Recargo por cuotas en Tarjeta Manual | `%` en puntos básicos (`recargo_pb`, 1 cuota = `0` por defecto) sobre el tramo tarjeta; genera línea `item_venta` `AJUSTE` (`ModoImporte`, `ItemAjustadoID = nil`) en la misma tx mientras sigue `EnCurso` y suma al `PAGO` `TARJETA` | Guardar el recargo solo en `pago` sin línea `AJUSTE` | Con `AJUSTE` en `item_venta`, `total_final_centavos` cuadra con `SUM(pago)`, el ticket lo imprime y `ProrratearItemsVenta` lo reparte al centavo en devoluciones |
| Conciliación por lote (`conciliacion_lote`) | Tabla de solo agregado `(turno_id, cuenta_cobro_id, lote)` insertada en `CerrarZ` antes de cerrar el turno; no bloquea `Z` si queda pendiente o con diferencia | Solo listado en memoria/impreso sin persistir, o bloquear `Z` hasta conciliar | Sin persistencia `F6` (reimprimir Z) no puede reproducir lo conciliado; no bloquear `Z` evita frenar el cierre del local |
| Auditoría `COBRO_DIGITAL_MANUAL` | Auditar cobros manuales `2`/`3`/`4` con acción `COBRO_DIGITAL_MANUAL` sin pedir PIN en PC-1 (solo rol Dueño; en PC-4 pedirá PIN al Cajero según RN-21) | Pedir PIN también al Dueño en PC-1 o no auditar | Mantiene fluida la caja en PC-1 (el Dueño es el único operador) y deja lista la traza de RN-21 para PC-4 |
| Adaptador de terminal (`POS_TERMINAL`) | Variable `POS_TERMINAL`: `manual` (defecto, síncrono sin red) \| `falso` (`TerminalFalsa` para pruebas) | Elegir solo por `config/features.json` en runtime | Permite inyectar `TerminalFalsa` en pruebas HTTP/e2e con `make test` sin exponer fallas simuladas en producción |

## Decisión
1. **Esquema (`0013_cuentas_cobro_manual.sql`, `STRICT`, fechas UTC):**
   - `cuit_monotributo`: PK `cuit` (11 dígitos normalizados con `shared/cuit`), `razon_social`, columnas fiscales nullables de 7.2 para PC-3, `activo`, `created_at`, `updated_at`, `deleted_at` (`CHECK ((activo = 1) = (deleted_at IS NULL))`) y triggers `sin_reemplazo`, `sin_delete`, `inmutable` y `baja_con_cuentas`.
   - `cuenta_cobro`: columnas 7.2 más `admite_transferencia`, `admite_qr`, `admite_tarjeta` (`CHECK (admite_transferencia + admite_qr + admite_tarjeta >= 1)`), `deleted_at` (`CHECK ((activo = 1) = (deleted_at IS NULL))`), índice único `nombre` activo y triggers `sin_reemplazo`, `cuit_activo_insert/update`, `sin_delete`, `inmutable`, `nombre_unico_update`.
   - `pago` (`0007`): índice `pago_cuenta_cobro` y triggers `BEFORE INSERT/UPDATE` que validan existencia en `cuenta_cobro(id)`.
   - `conciliacion_lote`: `(id, turno_id FK, cuenta_cobro_id FK, lote, esperado_centavos, declarado_centavos NULL, diferencia_centavos NULL, conciliado, usuario_id FK, created_at)`, `UNIQUE(turno_id, cuenta_cobro_id, lote)`, `CHECK ((declarado_centavos IS NULL) = (diferencia_centavos IS NULL))`, `CHECK (conciliado = 0 OR declarado_centavos IS NOT NULL)` y triggers de solo agregado (`sin_reemplazo`, `sin_update`, `sin_delete`) más `turno_abierto` (se inserta dentro de `CerrarZ` antes de pasar el turno a `CERRADO`).
2. **Módulo `pagos` y `POS_TERMINAL` (`shared/config`):**
   - Puerto `pagos/dominio.TerminalTarjeta` (`Cobrar`, `Consultar`, `Cancelar`, `Devolver`), con `TerminalManual` (síncrono, sin red ni tabla `intento_cobro`, que queda para PC-2) y `TerminalFalsa`.
   - `POS_TERMINAL`: `manual` (por defecto) o `falso`. Valor inválido impide arrancar.
   - API CRUD `/api/cuits` y `/api/cuentas-cobro` protegida con PIN del Dueño y auditoría `CONFIGURACION_CAMBIADA`, sin exponer `token_cifrado`.
3. **Cobro, recargo por cuotas y devoluciones (`pos`):**
   - `ValidarCobroConCuentas` exige suma de tramos base igual a `TotalFinalCentavos`, cuenta activa `MANUAL` compatible con el medio, y en `TARJETA` `marca_tarjeta`, `cuotas >= 1`, `lote`, `cupon` (`ultimos4` opcional).
   - `CalcularRecargoCuotas` calcula `dinero.AplicarPorcentaje(baseTarjeta, recargo_pb)` en `int64` (mitad lejos de cero; los cobros no se redondean).
   - `CobrarTicket` llama a `TerminalTarjeta.Cobrar` **fuera de `EnTransaccion`**. Dentro de la transacción única: si `recargo > 0`, inserta `item_venta` `AJUSTE` mientras la venta sigue `EnCurso`, actualiza totales, confirma la venta, inserta los `PAGO` (el de tarjeta incluye el recargo), audita `COBRO_DIGITAL_MANUAL` (sin PIN en PC-1) y publica `VentaConfirmada` (`AbrirCajon = true` solo si hay tramo `EFECTIVO`). Un cupón repetido (`UNIQUE(cuenta_cobro_id, lote, cupon)`) devuelve `409 ErrCuponRepetido` y revierte todo incluido el `AJUSTE`.
   - `ValidarDevolucion` habilita `2`/`3`/`4`: el reintegro hereda `cuenta_cobro_id` del pago original con `lote = NULL, cupon = NULL` (no colisiona con `pago_cupon_manual`) y no abre cajón. `ProrratearItemsVenta` reparte el `AJUSTE` de cuotas al centavo.
4. **Arqueo, conciliación e impresos (`contabilidad`, `hardware`):**
   - `X`, `F2`, `Z` y `F6` discriminan `ventas_por_cuenta[]` y `lotes_tarjeta[]`. `CerrarZConLotes` registra cada lote conciliado o pendiente en `conciliacion_lote` sin bloquear el cierre; informa `lotes_pendientes` y `lotes_con_diferencia`.
   - El frontend (`ModalCobro`, `ModalDeclaracion`, `ResumenCierre`, `ModalConsultarVentas`, `teclado/caja.ts`) opera `100%` offline y mantiene bloqueado el lector de códigos en todos los subpasos de cobro (RN-15).
5. **Sin dependencias nuevas** ni cambios en versiones del stack.

## Consecuencias
- Nueva tabla de solo agregado `conciliacion_lote` y nuevas columnas `admite_*` y `deleted_at` en `cuenta_cobro` / `cuit_monotributo` (propuesta 0016 para llevarlas a 7.2, RN-21/22 y 11.1).
- `T-PC1-24` construye la pantalla de Configuración de CUITs y cuentas sobre `/api/cuits` y `/api/cuentas-cobro` sin duplicar lógica.
- `PC-2` sumará `INTENTO_COBRO` y `EsperandoPago` sobre `CUENTA_COBRO` y `TerminalTarjeta` ya existentes; `PC-4` activará el pedido de PIN de Cajero para `COBRO_DIGITAL_MANUAL`.
- Cambios en `CLAUDE.md`: **ninguno** (no hay dependencias nuevas, no cambia el stack ni salen llamadas externas por red; `POS_TERMINAL` es local/offline igual que `POS_LLM`).

## Cómo se revierte
1. Volver `ValidarCobro` y `ValidarDevolucion` a `EFECTIVO`/`FIADO`, quitar el cableado de `pagos` y `POS_TERMINAL` en `cmd/server` y deshabilitar `2`/`3`/`4` en `ModalCobro.svelte`.
2. Las tablas de `0013_cuentas_cobro_manual.sql` no se editan ni se borran (solo hacia adelante; la vuelta atrás de una actualización restaura el backup previo, RF-74).
