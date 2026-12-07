# Análisis — T-PC1-19 Ajustes, devoluciones y anulaciones

## Tarea (del plan)
> `E`/`D` como líneas `AJUSTE`, devoluciones totales y parciales con motivo (efectivo y fiado), `G` cajón, señas y envases retornables, PIN y auditoría para cada acción de RN-21 que exista hasta acá (RF-33, RF-35, RF-46, RN-08).
> *Acepta:* escenarios de HU-17, CP-41 y una prueba que recorre la tabla de RN-21 y verifica PIN y auditoría para cada acción ya implementada.

Marcas: ninguna.

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-33 | Devoluciones/anulaciones (ítem o venta, total o parcial) con motivo y PIN; salida por efectivo o ajuste CC | Efectivo y fiado en PC-1 (sin medios digitales ni NC; acceso UI a definir) |
| RF-35 | Botones rápidos de señas y envases retornables: impactan arqueo, no estadísticas de venta | Cobro como líneas `SENA`/`ENVASE` y devolución; informe `Alt+Z` los excluye en T-PC1-22 |
| RF-46 | Registro en `LOG_AUDITORIA` de las acciones sensibles de RN-21 | Acciones nuevas de T-PC1-19 + prueba integral de tabla RN-21 (tablero en PC-6) |
| RN-08 | Recargos (`E`) y descuentos (`D`) en `%` o `$` como líneas `AJUSTE` (con `item_ajustado_id` si es por ítem) | Creación/borrado de líneas `AJUSTE` en ticket (`Prorratear` ya está en `shared/dinero`) |
| RN-21 | Auditoría con usuario, autorizante, dispositivo y detalle; PIN del Dueño en las marcadas | Anulación/devolución, `D`, `G` (con PIN); `E` (sin PIN); verificación integral |
| RN-22 | Efectivo esperado incluye `SENA`/`ENVASE` y resta devoluciones en efectivo | Generar `PAGO` negativo con `devolucion_id` y verificar cálculo ya existente en SQL |
| RF-26/27/39 | PIN Dueño PC-1; atajos `config/atajos.json` y ayuda `H`; pulso `ESC p` al cajón | Habilitar `E`, `D`, `G` (y `Alt+T` si se define); `ESC p` en `G` y devolución efectivo |
| RN-15 | Lecturas del lector en modales sin campo de código se ignoran con aviso | Modales nuevos (`E`, `D`, `G`, devolución, seña/envase) ignoran lector |
| 7.2 / 7.4 | `DEVOLUCION`, `PAGO.devolucion_id`, `MOVIMIENTO_CC.AJUSTE`; estados `DevueltaParcial`/`Anulada` | Migración `devolucion` + transiciones 7.4 desde `Confirmada`/`DevueltaParcial` |

### Escenarios de la etapa en curso
- `@PC-1` HU-17 "Devolución parcial de una venta en efectivo" — devolver ítem con motivo y PIN baja esperado y deja `DevueltaParcial` + `LOG_AUDITORIA`.
- `@PC-1` HU-17 "Devolución de una venta fiada" — anular venta fiada con motivo y PIN registra `MOVIMIENTO_CC` `AJUSTE` a favor sin mover cajón.
- `@PC-1` HU-17 "Cancelar un ticket en curso" — `F11` con motivo (ya implementado en T-PC1-16; mantener cubierto).
- `@PC-1` HU-17 "Seña y envase no son ventas" — líneas `SENA`/`ENVASE` suben efectivo esperado y no entran como ventas de productos (exclusión en `Alt+Z` se cierra en T-PC1-22).

### Casos de prueba del criterio *Acepta*
- CP-41 — Venta de $10.000 en efectivo, devolver ítem de $3.000 con motivo y PIN: efectivo esperado baja $3.000, venta `DevueltaParcial` y queda auditado.
- Prueba integral RN-21 — Tabla que recorre todas las acciones de RN-21 implementadas hasta T-PC1-19 verificando PIN (sí/no) y fila en `LOG_AUDITORIA`.

### Reglas de CLAUDE.md que aplican
- Dinero en centavos `int64`; prorrateo RN-08 sin pérdida de centavos.
- Tablas de solo agregado (`venta`, `item_venta`, `devolucion`, `pago`, `movimiento_cc`, `log_auditoria`); `RequierePIN` siempre fuera de la transacción SQLite.
- Offline primero; hardware con `FakeImpresora` y pulso `ESC p` con ventana de 60 s (ADR 0018/0019).
- Ayuda `H` y `CHANGELOG.md` actualizados; sin cambios al doc maestro sin aprobación.

### Acciones de RN-21 hasta T-PC1-19
| Acción en tabla RN-21 | Estado hasta T-PC1-19 | PIN | Código / constante |
| :--- | :--- | :--- | :--- |
| Vender fiado sobre límite | Existente (T-PC1-16) | Sí | `FIADO_SOBRE_LIMITE` (`pos`) |
| Cancelar ticket con ítems (`F11`) | Existente (T-PC1-16) | No | `TICKET_CANCELADO` (`pos`) |
| Borrar ítem (`Supr`) | Existente (T-PC1-10) | No | `ITEM_BORRADO` (`pos`) |
| Retiro `R`, pago prov. `Y`, ingreso `Alt+I` | Existente (T-PC1-18) | No | `RETIRO_CAJA`, `PAGO_PROVEEDOR`, `INGRESO_CAJA` (`contabilidad`) |
| Cierre X y Cierre Z | Existente (T-PC1-18) | No | `CIERRE_X`, `CIERRE_Z` (`contabilidad`) |
| Cambio de precio o costo | Existente (T-PC1-05) | No | `PRECIO_CAMBIADO`, `COSTO_CAMBIADO`, `PRECIO_PACK_CAMBIADO` (`catalogo`) |
| Reimpresión ticket o cierre | Existente (T-PC1-17/18) | No | `TICKET_REIMPRESO`, `CIERRE_REIMPRESO` (`pos`, `contabilidad`) |
| Cambio config / dispositivo / clave IA | Parcial (T-PC1-07/08; pantalla en T-PC1-24) | Sí | `CONFIGURACION_CAMBIADA` (`shared/auditoria`) |
| Abrir cajón sin venta (`G`) | CLI en T-PC1-17; **tecla `G` en T-PC1-19** | Sí | `CAJON_ABIERTO` (`hardware`) |
| Anular venta o devolución (total/parcial) | **Nueva en T-PC1-19** | Sí | Nueva en `pos` (`DEVOLUCION_REGISTRADA`) |
| Descuento manual (`D`) | **Nueva en T-PC1-19** | Sí | Nueva en `pos` (`DESCUENTO_MANUAL`) |
| Recargo manual (`E`) | **Nueva en T-PC1-19** | No | Nueva en `pos` (`RECARGO_MANUAL`) |

*(Además existen `TURNO_ABIERTO`, `PIN_DUENO_CONFIGURADO` y `PIN_RECHAZADO`. Siguen pendientes: cobro digital manual RF-77 en T-PC1-23, backup/actualización en T-PC1-25/26, usuarios Cajero en T-PC4-02.)*

## Fuera de alcance (y quién lo hace)
- `Alt+T` completo e informe `Alt+Z` (CSV y exclusión en reporte) → T-PC1-22.
- Devolución de medios digitales manuales y recargo por cuotas → T-PC1-23.
- NC C (`RF-38`, `CP-11`) y bloqueo por `PendienteCAE` → PC-3 (`T-PC3-07/08`).
- Sesión Cajero (`CP-20`) e informe `RF-76` → PC-4 (`T-PC4-02`, `T-PC4-05`); tablero `HU-15` → PC-6 (`T-PC6-06`).

## Dependencias
- Usa: `RequierePIN` (T-PC1-04), `Prorratear` (T-PC1-02), `venta`/`item_venta` con `AJUSTE`/`SENA`/`ENVASE` y `devuelto_milesimas` (T-PC1-10), `pago` con `devolucion_id` y `movimiento_cc` `AJUSTE` (T-PC1-15/16), consulta RN-22 en `contabilidad/sqlite/movimientos.go` (T-PC1-18), `CajonAperturaPedida` + `CAJON_ABIERTO` (T-PC1-17/18).
- Prepara: `Alt+T` e informes (`T-PC1-22`), devoluciones digitales (`T-PC1-23`), NC C (`T-PC3-07`), `RF-76` (`T-PC4-05`).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `Alt+T` es de T-PC1-22, pero HU-17 lo usa para devolver: ¿cómo se accede en T-PC1-19? | a) Modal mínimo en `Alt+T` (últimas ventas / por ticket + Devolver) b) Solo API sin tecla | a | sí |
| 2 | Señas/envases (`RF-35`): ¿se cobran como ticket normal (solo o mixto) y cómo se devuelven si no hay ticket o días después? | a) Botones rápidos agregan `SENA`/`ENVASE` al ticket; devolución vía `Alt+T` (o egreso rápido si es previo) b) Pantalla aparte | a | sí |
| 3 | `E`/`D`: ¿aplican a ítem seleccionado o total? ¿Se bloquea `total <= 0` y qué pasa con `AJUSTE` si `Supr` borra su ítem? | a) Selector Total / Ítem en modal, bloquear `total <= 0`, `Supr` al ítem anula su ajuste b) Solo total | a | sí |
| 4 | Devolución parcial con ajuste previo, pagos mixtos o turno cerrado: ¿prorratear ajuste, imputar efectivo al turno actual y abrir cajón? | a) Prorratear ajuste con `Prorratear`, `PAGO` en turno abierto actual, pulso `ESC p` en efectivo b) Sin prorrateo | a | sí |
| 5 | Nombres exactos de `LOG_AUDITORIA.accion` para devolución, `D` y `E` | a) `DEVOLUCION_REGISTRADA`, `DESCUENTO_MANUAL`, `RECARGO_MANUAL` b) Distinguir `VENTA_ANULADA`/`DEVOLUCION_PARCIAL` | a | no |

## Riesgos
- Llamar `RequierePIN` dentro de `EnTransaccion` bloquea la única conexión de escritura (siempre verificar PIN antes).
- Devolver ítems de una venta con ajustes sin prorratear rompe la suma exacta contra `total_final_centavos`.
- Triggers en `0006_ventas.sql` y `0007_clientes_cc_pagos.sql` deben respetarse al actualizar `venta.estado`, `item_venta.devuelto_milesimas` e insertar `pago` negativo.
