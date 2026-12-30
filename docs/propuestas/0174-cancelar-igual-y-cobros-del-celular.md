# Propuesta 0174 — «Cancelar igual» y los cobros que anota un celular (RN-21, 7.2)

- Estado: aprobada por el Dueño (2026-12-29); aplicada al maestro (v3.50)
- Detectada en: T-AND1-02 (`docs/tareas/T-AND1-02/03-implementacion.md`, cierres de la tanda 5 y de la ronda 2 de revisión)
- Sección del documento maestro: RN-21 (dos filas), 7.2 (`ESPERA_TRANSFERENCIA_CC`, nueva `PAGO_CELULAR`)
- Relación con 0173 (aplicada): 0173 ya suma la fila de RN-21 «Cancelar desde la PC la venta abierta en un celular» y la tabla `SOLICITUD_CELULAR`. Esta propuesta no repite nada de eso: cambia esa fila (sin «primero se consulta» cuando el Dueño elige «Cancelar igual») y agrega dos cosas que 0173 no cubría.

## Motivo

Cancelar desde la PC la venta de un celular es un paso de RN-21 (sin PIN, auditado). Desde la última versión del maestro cambiaron tres cosas que el maestro no nombra:

1. **«Cancelar igual».** Si Mercado Pago no contesta, la fila de 0173 («primero se consulta a Mercado Pago») deja la venta trabada. El Dueño aprobó que con «Cancelar igual» se cancele igual: el intento queda en `Timeout` pasado a mano y la venta, `Cancelada`. Si el pago informado no coincide con el cobro (otro monto, o ya usado en otra venta o en un cobro de cuenta), también se cancela, el pago queda como «sin venta» (`PAGO_QR_NO_COINCIDE`) y la PC avisa. Eso es una excepción a RN-21 que hay que escribir.
2. **Espera de transferencia de deuda.** Una espera iniciada desde un celular la confirma o cancela solo ese dispositivo; la PC puede siempre. `ESPERA_TRANSFERENCIA_CC` no guardaba de qué dispositivo es (migración 0135, columna nueva).
3. **Cobros en efectivo o a mano anotados desde un celular.** Hace falta saber de qué celular salió cada uno (el Cierre Z y la auditoría lo muestran). El cobro por QR o transferencia ya lo dice su intento o su espera, así que la tabla es solo para los demás medios (migración 0135, `pago_celular`).

## Texto actual

> RN-21, fila de 0173, tal como está en el maestro (v3.49):
>
> | Cancelar desde la PC la venta abierta en un celular (con motivo; si había un cobro en curso, primero se consulta a Mercado Pago) | No | Sí |

> 7.2, `ESPERA_TRANSFERENCIA_CC`: no tiene campo de dispositivo. Su último campo es `pago_id FK "NULL hasta aprobar"`.
>
> 7.2: no existe la tabla de pagos anotados desde un celular.

## Texto propuesto

> RN-21, reemplazar la fila de 0173 por esta:
>
> | Cancelar desde la PC la venta abierta en un celular (con motivo; si había un cobro en curso, primero se consulta a Mercado Pago, salvo con «Cancelar igual») | No | Sí |
>
> RN-21, agregar esta fila debajo:
>
> | «Cancelar igual» en una venta de un celular: sin respuesta de Mercado Pago, la venta se cancela y el intento queda en `Timeout` pasado a mano; con un pago que no coincide, se cancela y el pago queda «sin venta» (`PAGO_QR_NO_COINCIDE`; motivo `pago_en_otra_venta` si ya estaba usado en otra venta o en un cobro de cuenta) | No | Sí |
>
> 7.2, `ESPERA_TRANSFERENCIA_CC`: agregar, después de `pago_id`:
>
> `int dispositivo_id FK "NULL = la PC; quien la inició la confirma o cancela"`
>
> y en el diagrama `DISPOSITIVO ||--o{ ESPERA_TRANSFERENCIA_CC : inicia`.
>
> 7.2, nueva entidad (solo de agregado, con `PAGO` como clave):
>
> ```
> PAGO_CELULAR {
>     int pago_id PK FK "un cobro en efectivo o a mano anotado desde un celular"
>     int dispositivo_id FK
> }
> ```
>
> y en el diagrama `PAGO ||--o| PAGO_CELULAR : anotado_desde` y `DISPOSITIVO ||--o{ PAGO_CELULAR : anota`.
>
> 7.4: sin cambios. No hay estados nuevos; `Timeout` pasa a `Cancelado` como hoy.

## Impacto

- Requisitos / CP: sin números nuevos. Las pruebas están en `docs/tareas/T-AND1-02/02b-pruebas.md`, `cancelar_celular_revision_test.go` y `cancelar_celular_no_coincide_test.go` (`pos/servicio`).
- Tareas del plan: T-AND1-02.
- Código ya hecho (sin commit): migración 0135 (`espera_transferencia_cc.dispositivo_id` y `pago_celular`), `CancelarTicketCelular` con `cancelar_igual`, y la auditoría `PAGO_QR_NO_COINCIDE`.
- Decisiones: ADR 0144 (puntos 9 y 10).
- Pendiente de decidir si el Dueño quiere lo mismo en RF-21 («solo ese dispositivo la confirma o cancela»). Hoy la propuesta lo deja en 7.2 y en el ADR, no en RF-21.

## Alternativas

- Sin «Cancelar igual», es decir, no cancelar sin respuesta de Mercado Pago: la venta queda trabada hasta que vuelva la conexión. Sigue siendo el camino por defecto; «Cancelar igual» es una opción explícita del Dueño, con aviso.
- Que cualquier celular pueda confirmar o cancelar una espera de transferencia, sin dispositivo: el plan (ajuste 12) lo descarta, porque un celular podría cerrar la espera de otro.
