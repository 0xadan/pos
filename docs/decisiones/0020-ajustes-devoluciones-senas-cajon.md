# 0020 — Ajustes E/D, devoluciones parciales/totales, señas/envases sin ticket y cajón G

- Estado: aceptada (2026-12-06)
- Tarea: T-PC1-19
- Requisitos: RF-33, RF-35, RF-39, RF-46, RN-08, RN-15, RN-21, RN-22, HU-17 (@PC-1), CP-41, sec. 5, 7.2 y 7.4

## Contexto
Con la tabla `venta`/`item_venta` (`0006`, ADR 0012), `pago`/`movimiento_cc` (`0007`, ADR 0016), el cobro efectivo/fiado (ADR 0017) y la impresora ESC/POS con pulso de cajón de 60 s (`CajonAperturaPedida`, ADR 0018/0019), T-PC1-19 incorpora recargos (`E`) y descuentos (`D`), señas/envases retornables (`RF-35`), devoluciones totales/parciales (`RF-33`), la tecla `G` para abrir el cajón sin venta y la verificación integral de `RN-21`.

Al diseñar la tarea surgieron cuatro definiciones técnicas que debían quedar fijadas:
1. El diagrama `7.2` definía `DEVOLUCION.venta_id FK` sin distinguir si una devolución corresponde a una venta previa o a la restitución de una seña o envase retornable sin ticket (`RF-35`).
2. En ventas con ajustes globales o por ítem (`RN-08`), devolver unidades o fracciones sucesivamente requiere no perder ni duplicar centavos y evitar que una venta devuelta al 100% en pesos quede bloqueada en `DevueltaParcial`.
3. Las tablas `venta` e `item_venta` son de solo agregado (`0006` con triggers `sin_delete`), por lo que `Supr` no puede hacer `DELETE` sobre líneas `AJUSTE` vinculadas a un ítem borrado.
4. La apertura manual del cajón (`G`, `RF-39`/`RN-21`) puede necesitarse antes de abrir turno o después de cerrarlo, sin alterar ningún turno ni movimiento.

## Opciones
| Tema | Opción A (elegida) | Opción B (descartada) | Por qué |
| :--- | :--- | :--- | :--- |
| Devolución de seña/envase sin ticket (`RF-35`) | Agregar `tipo` (`VENTA \| SENA \| ENVASE`) en `devolucion` y hacer `venta_id` nullable con `CHECK` de consistencia; registrar `PAGO` negativo en el turno actual | Crear una tabla separada para egresos de señas/envases o exigir siempre ticket previo | Mantiene una única tabla `devolucion` de solo agregado, respeta `RN-22` sin alterar el saldo por fuera de `PAGO` y permite devolver días después sin ticket |
| Prorrateo en devoluciones parciales sucesivas (`RN-08`) | Prorrateo acumulativo `Acum(D+Δ) - Acum(D)` (`dinero.MultiplicarDividir`) sobre `shared/dinero.Prorratear`; exigir devolución total si un ítem queda `<= 0` o en `$0` o si cubre el remanente | Prorratear por unidad aislada o permitir devolución parcial por el total remanente | Evita pérdida/exceso de centavos por truncamiento entre múltiples parciales y garantiza que devolver todo el dinero deje la venta en `Anulada` |
| Cascada de `Supr` sobre líneas `AJUSTE` | En `Venta.SuprimirItem`, anular en `0` (`cantidad_milesimas = 0`, `importe_centavos = 0`) los `AJUSTE` vinculados (`item_ajustado_id`), y los globales si no quedan ítems no-ajuste activos | Hacer `DELETE` de las filas `AJUSTE` o dejar ajustes huérfanos sobre ítems borrados | Respeta los triggers de solo agregado de `0006` y evita totales negativos o descuentos huérfanos |
| Apertura del cajón sin venta (`G`) | Permitir `G` con o sin turno abierto, validando PIN del Dueño fuera de tx, auditando `CAJON_ABIERTO` y publicando `CajonAperturaPedida` (60 s) | Exigir turno abierto para usar `G` | Permite abrir el cajón ante olvidos al cierre o antes de `F`, manteniendo PIN obligatorio y trazabilidad completa en `LOG_AUDITORIA` |

## Decisión
1. **Esquema `0009_devoluciones.sql` (`tipo` y `venta_id` nullable).**
   - Crea `devolucion` (`STRICT`, solo agregado con triggers `devolucion_sin_reemplazo`, `devolucion_sin_update`, `devolucion_sin_delete`), con `tipo TEXT NOT NULL CHECK (tipo IN ('VENTA', 'SENA', 'ENVASE'))`, `venta_id INTEGER REFERENCES venta (id)` nullable, `CHECK ((tipo = 'VENTA') = (venta_id IS NOT NULL))` y `CHECK (tipo = 'VENTA' OR total = 1)`.
   - Para `VENTA` (`RF-33`): actualiza `item_venta.devuelto_milesimas` **antes** de `UPDATE venta SET estado = ? WHERE id = ? AND estado = ?` (respetando `item_venta_solo_curso` y `venta_estado_final` de `0006`), genera `PAGO` negativo en el **turno abierto actual** si hay efectivo (imputando al arqueo `RN-22` y publicando `CajonAperturaPedida` 60 s) y `MOVIMIENTO_CC` `AJUSTE` negativo (`nota = motivo`) si hay fiado.
   - Para `SENA` / `ENVASE` sin ticket (`RF-35`): inserta `devolucion` con `venta_id = NULL` y `total = 1`, `PAGO` negativo en efectivo en el turno abierto actual, audita `DEVOLUCION_REGISTRADA` y publica `CajonAperturaPedida` (60 s).
2. **Prorrateo acumulativo y regla de devolución total (`pos/dominio/devolucion.go`).**
   - `ProrratearItemsVenta` aplica primero los `AJUSTE` propios (`item_ajustado_id`) y luego reparte los globales entre ítems no-ajuste activos con `shared/dinero.Prorratear`.
   - En devolución parcial (`ValidarDevolucion`), cada ítem calcula `Acum(D+Δ) - Acum(D)` usando `dinero.MultiplicarDividir(ValorTotalCentavos, nuevoDevuelto, CantidadMilesimas) - dinero.MultiplicarDividir(ValorTotalCentavos, devueltoPrevio, CantidadMilesimas)`.
   - Se rechaza la devolución parcial y se exige devolución total cuando: (a) el valor prorrateado del ítem es `<= 0`, (b) la fracción solicitada da monto `$0`, o (c) `montoDevolver == remanenteVenta && !completaTodo` (evita dejar ítems con remanente `$0` sin pasar la venta a `Anulada`).
3. **Cascada de `Supr` sin `DELETE` (`pos/dominio/ticket.go`).**
   - `AgregarAjuste` (`E`/`D`) rechaza neto de ítem `<= 0` y `total_final_centavos <= 0`.
   - `SuprimirItem` anula en `0` (`cantidad_milesimas = 0`, `importe_centavos = 0`) las líneas `AJUSTE` vinculadas por `item_ajustado_id` al ítem borrado o decrementado (y los ajustes globales si no quedan ítems no-ajuste activos), sin ejecutar `DELETE` y revirtiendo en memoria sin mutar si el total resultante sería `<= 0`.
4. **Tecla `G` con o sin turno abierto (`pos/servicio/cajon.go` + `frontend/src/teclado/caja.ts`).**
   - `POST /api/caja/cajon/abrir` (`AbrirCajonSinVenta`) funciona en modo Escaneo tanto con turno abierto como sin turno (`ctx.turno === 'abierto' || ctx.turno === 'sin_turno'`).
   - Verifica el PIN del Dueño **fuera** de la transacción (`s.pin.VerificarDueno`) antes de abrir `EnTransaccion` para auditar `CAJON_ABIERTO` y publicar `CajonAperturaPedida` (ventana de 60 s). `hardware/servicio` admite `DevolucionID` opcional en el payload para trazabilidad de logs y emite avisos WS con `objeto: "cajon"`.

## Consecuencias
- Quedan registradas tres nuevas acciones de auditoría en `pos/servicio` (`DEVOLUCION_REGISTRADA`, `DESCUENTO_MANUAL` con PIN y `RECARGO_MANUAL` sin PIN), cubriendo junto a `CAJON_ABIERTO` (`G`) toda la tabla `RN-21` implementada hasta PC-1 (`TestRN21_TablaCompletaPC1_19`).
- Se redacta la propuesta `0011` al documento maestro (sin editarlo) para reflejar `devolucion.tipo`/`venta_id` nullable y `G` sin turno abierto.
- Cambios en `CLAUDE.md`: **ninguno** (la definición de la base, los módulos y el pulso de cajón siguen las reglas vigentes de `CLAUDE.md`).

## Cómo se revierte
1. Agregar una migración posterior que elimine la tabla `devolucion` (nunca editar `0009_devoluciones.sql` si ya se aplicó).
2. En `backend/`: quitar `ajustes.go`, `devolucion.go` y `cajon.go` de `pos/{dominio,servicio,adaptadores/http}`, los métodos asociados en `pos/adaptadores/sqlite` y `contabilidad/{dominio,servicio,adaptadores/sqlite}`, y el campo `DevolucionID` en `hardware/servicio/manejadores.go`.
3. En `frontend/`: quitar `ModalAjuste`, `ModalAbrirCajon`, `ModalConsultarVentas`, `ModalSenaEnvase`, `lib/devolucionesApi.ts`, las acciones en `stores/ticket.svelte.ts` y volver `recargo`, `descuento`, `abrir_cajon` y `consultar_ventas` a deshabilitadas en `teclado/acciones.ts`.
