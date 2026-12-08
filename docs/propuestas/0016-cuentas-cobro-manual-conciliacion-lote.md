# Propuesta 0016 — Medios admitidos en CUENTA_COBRO, CONCILIACION_LOTE, RN-21/22 e impresos 11.1

- Estado: aprobada por el Dueño (2026-12-08) y aplicada al documento maestro.
- Detectada en: T-PC1-23 (análisis, huecos 2, 3 y 7 de `01-analisis.md`; revisión de datos; ADR 0024)
- Sección del documento maestro: 7.2 (Modelo de Datos: lista de registros, `erDiagram`, `CUENTA_COBRO`, `CUIT_MONOTRIBUTO` y nueva entidad `CONCILIACION_LOTE`), RN-21, RN-22 y 11.1 (Contenido mínimo de los impresos). Relacionado: RF-06, RF-07, RF-20, RF-53, RF-77, CP-39.

## Motivo
1. **Filtrar cuentas `MANUAL` por medio en el cobro (`2`, `3`, `4`).** En 7.2 `CUENTA_COBRO` no tiene columnas para indicar si una cuenta admite Transferencia, QR o Tarjeta. En una cuenta `MANUAL`, distinguir solo por `alias`/`cvu` vs. `terminal_id` es ambiguo (una cuenta bancaria puede aceptar transferencia y QR, o solo uno de los dos).
2. **Baja lógica consistente en `CUIT_MONOTRIBUTO` y `CUENTA_COBRO`.** El esquema implementado agrega `deleted_at` junto con `activo` en ambos maestros para mantener trazabilidad temporal de altas y bajas.
3. **Persistencia de la conciliación por lote (`CONCILIACION_LOTE`, RN-22).** RN-22 dice «la tarjeta Manual se concilia por lote», pero 7.2 no tiene tabla donde guardar el monto esperado, declarado, diferencia y estado por `(turno, cuenta, lote)`. Sin esa tabla de solo agregado, las reimpresiones `F6` del Cierre Z no pueden reproducir la conciliación, ni queda registro de lotes pendientes o con diferencia (cierre no bloqueante).
4. **Precisión en RN-21 y 11.1.** RN-21 ya contempla confirmar a mano un cobro digital (RF-77) pidiendo PIN solo al Cajero; conviene mencionar explícitamente también el cobro con tarjeta Manual (RF-53, auditado como `COBRO_DIGITAL_MANUAL`). En 11.1, los Cierres X y Z (propuesta 0010) necesitan incluir el desglose por cuenta de cobro y los lotes de tarjeta, y el ticket no fiscal los medios Transferencia, QR y Tarjeta.

## Texto actual
> Lista de registros (sección 7.2):
> > **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `COMPROBANTE_FISCAL`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`) son de solo agregado: …
>
> En `erDiagram` (sección 7.2):
> ```
>     CUENTA_COBRO {
>         int id PK
>         string cuit FK
>         string tipo "MP | POINT | PAYWAY | MANUAL"
>         string nombre
>         string alias
>         string cvu
>         string mp_user_id
>         string mp_store_id
>         string mp_external_pos_id
>         string terminal_id
>         string token_cifrado
>         boolean activo
>     }
>     CUIT_MONOTRIBUTO {
>         ...
>         boolean activo
>     }
> ```
>
> En RN-21 (sección 4):
> > | Confirmar a mano un cobro digital (RF-77) | Solo si el operador es Cajero | Sí |
>
> En RN-22 (sección 4):
> > * **RN-22 (Efectivo esperado en el arqueo):** … El arqueo de los demás medios se discrimina por cuenta de cobro; la tarjeta Manual se concilia por lote.
>
> En 11.1 (Cierre X y Cierre Z):
> > **Cierre X y Cierre Z (PC-1):** … totales de ventas por medio (efectivo neto de vuelto y fiado siempre; otros medios cuando correspondan); …

## Texto propuesto
> Lista de registros (sección 7.2):
> > **Registros** (`VENTA`, `ITEM_VENTA`, `PAGO`, `INTENTO_COBRO`, `DEVOLUCION`, `DEVOLUCION_ITEM`, `CONCILIACION_LOTE`, `COMPROBANTE_FISCAL`, `MOVIMIENTO_CAJA`, `MOVIMIENTO_CC`, `HISTORIAL_PRECIO`, `OUTBOX`, `LOG_AUDITORIA`) son de solo agregado: …
>
> En `erDiagram` (sección 7.2), sumar relaciones y campos:
> ```
>     CAJA_TURNO ||--o{ CONCILIACION_LOTE : concilia
>     CUENTA_COBRO ||--o{ CONCILIACION_LOTE : agrupa
>     USUARIO ||--o{ CONCILIACION_LOTE : registra
>
>     CUENTA_COBRO {
>         int id PK
>         string cuit FK
>         string tipo "MP | POINT | PAYWAY | MANUAL"
>         string nombre
>         string alias
>         string cvu
>         string mp_user_id
>         string mp_store_id
>         string mp_external_pos_id
>         string terminal_id
>         string token_cifrado
>         boolean admite_transferencia
>         boolean admite_qr
>         boolean admite_tarjeta
>         boolean activo
>         datetime created_at
>         datetime updated_at
>         datetime deleted_at
>     }
>     CUIT_MONOTRIBUTO {
>         ...
>         boolean activo
>         datetime created_at
>         datetime updated_at
>         datetime deleted_at
>     }
>     CONCILIACION_LOTE {
>         int id PK
>         int turno_id FK "UNIQUE junto con cuenta_cobro_id y lote"
>         int cuenta_cobro_id FK
>         string lote
>         int esperado_centavos
>         int declarado_centavos "null si queda pendiente"
>         int diferencia_centavos "declarado - esperado"
>         boolean conciliado
>         int usuario_id FK
>         datetime created_at
>     }
> ```
> Regla: en `CUENTA_COBRO`, al menos uno de `admite_transferencia`, `admite_qr` o `admite_tarjeta` debe ser verdadero.
>
> En RN-21 (sección 4):
> > | Confirmar a mano un cobro digital o tarjeta manual (RF-53, RF-77) | Solo si el operador es Cajero | Sí |
>
> En RN-22 (sección 4):
> > * **RN-22 (Efectivo esperado en el arqueo):** … El arqueo de los demás medios se discrimina por cuenta de cobro; la tarjeta Manual se concilia por lote al Cierre Z registrando monto declarado y diferencia por `(cuenta, lote)` en `CONCILIACION_LOTE` (no bloquea el cierre si queda pendiente o con diferencia; avisa en el resumen y en el impreso).
>
> En 11.1:
> > **Ticket no fiscal (PC-1):** … pagos por medio (Efectivo, Transferencia, QR, Tarjeta, Fiado) y vuelto; …
> >
> > **Cierre X y Cierre Z (PC-1):** … totales de ventas por medio (efectivo neto de vuelto y fiado siempre; Transferencia, QR y Tarjeta cuando correspondan); **ventas por cuenta de cobro** (cuando haya cobros digitales o con tarjeta); … **lotes de tarjeta** (cuenta, lote, monto declarado o esperado, y estado `Conciliado` / `Sin diferencia` / `Dif.` o `Pendiente`); …

## Impacto
- Requisitos / CP: RF-06, RF-07, RF-20, RF-53, RF-77, RN-21, RN-22, 11.1, CP-39.
- Tareas del plan: T-PC1-23 (implementada); deja consistente la base para T-PC1-24 (UI de cuentas en Configuración) y PC-2/PC-3. Sin tareas nuevas.
- Código ya hecho: `backend/migrations/0013_cuentas_cobro_manual.sql`, `backend/internal/pagos/`, `backend/internal/contabilidad/`, `backend/internal/hardware/dominio/cierre.go`.
- Documento maestro: **no se edita en esta tarea.** Si se aprueba, se aplica en un commit aparte (`POS_DOC_APROBADO=1 git commit -m "Docs: aplica propuesta 0016"`).

## Alternativas
- Inferir el medio de `CUENTA_COBRO` desde `alias`/`cvu` vs. `terminal_id`. Descartada: no distingue entre Transferencia y QR en modo Manual.
- Hacer bloqueante la conciliación por lote en el Cierre Z. Descartada: si el posnet se corta o un lote queda pendiente, impediría cerrar la caja del día.
