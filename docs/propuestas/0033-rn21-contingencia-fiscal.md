# Propuesta 0033 — RN-21: reenvío, descarte y destrabe de comprobantes; aclaración de 7.4

- Estado: **aprobada y aplicada (2026-12-12)**, maestro v3.7. Decisión delegada por el Dueño: se aprueba tal como está.
- Detectada en: T-PC3-08 (ADR 0045, decisiones 1, 2, 5 y 10)
- Sección del documento maestro: RN-21 (tabla de acciones sensibles), 7.4 (comprobante fiscal) y CU-02 (alternativo de NC)

## Motivo
T-PC3-08 agrega tres acciones que cambian la fiscalidad de un comprobante y que RN-21 no lista:

1. **Reenviar un comprobante rechazado** (`RechazadaARCA → PendienteCAE`). Corrige el receptor de una factura o una NC rechazada y lo vuelve a enviar a ARCA. Cambia lo que se factura, así que pide PIN y queda en auditoría.
2. **Descartar un comprobante** (`RechazadaARCA → Descartado`). El Dueño decide no facturar. Ya estaba en 7.4 como «el Dueño decide no facturar (PIN, auditado)», pero no en RN-21.
3. **Destrabar una serie fiscal** (`PendienteCAE → FacturadaCAE | RechazadaARCA`). Libera un número bloqueado por un incidente (`CONFLICTO_CAE`, `PV_CAMBIADO`) o un comprobante vencido. Puede liberar un número en ARCA; sin PIN y auditoría sería un cambio fiscal silencioso.

Además, 7.4 no dice dos cosas que el código ya hace (ADR 0045):
- `PendienteCAE → RechazadaARCA` también cubre el caso de un incidente que el Dueño resuelve a mano (destrabe), no solo el rechazo firme de ARCA.
- Una NC rechazada no se descarta: solo se reenvía. Descartarla dejaría la devolución sin NC sin salida.

Es una precisión de reglas que ya existen (ADR 0039 y ADR 0044) y de las transiciones que ya están en 7.4. No agrega estados ni transiciones nuevas.

## Texto actual
> **RN-21, tabla** (última fila de la tabla antes de RN-22):
> `| Cobrar con un rubro no habilitado tras aceptar el aviso (RUBRO_CONFIRMADO; …) | No | Sí |`

> **7.4, comprobante fiscal:**
> ```
> PendienteCAE --> RechazadaARCA: error de validación
> RechazadaARCA --> PendienteCAE: corregir y reenviar
> RechazadaARCA --> Descartado: el Dueño decide no facturar (PIN, auditado)
> ```

## Texto propuesto
> **RN-21, tabla:** agregar al final estas tres filas.
>
> | Acción | PIN del Dueño | Auditoría |
> | :--- | :--- | :--- |
> | Reenviar un comprobante rechazado por ARCA, con receptor corregido (`COMPROBANTE_REENVIADO`; no se reenvía una NC con el receptor cambiado) | Sí | Sí |
> | Descartar un comprobante rechazado: no facturar (`COMPROBANTE_DESCARTADO`; solo facturas, con motivo) | Sí | Sí |
> | Destrabar una serie fiscal bloqueada por un incidente o un comprobante vencido, con motivo (`SERIE_DESTRABADA`; puede liberar un número en ARCA) | Sí | Sí |

> **7.4, comprobante fiscal:** agregar estas dos aclaraciones debajo del diagrama.
> «`PendienteCAE → RechazadaARCA` también cubre el incidente (`CONFLICTO_CAE`, `PV_CAMBIADO`) que el Dueño libera a mano con PIN (RN-21, destrabe). Una NC `RechazadaARCA` no se descarta: solo se reenvía.»

## Impacto
- Requisitos / CP: RN-21 (tres filas nuevas), 7.4 (aclaración, sin estados nuevos), CU-02 (la NC rechazada), RN-19 (límite de 5 días: un comprobante vencido se destraba con PIN). CP-10 sin cambio.
- Tareas del plan: T-PC3-08 (implementada, en corrección de F4; las pruebas de RN-21 ya citan estas acciones); T-PC4-02 (limitar `GET /api/fiscal/pendientes` por rol); RF-89 (conciliación: los descartados).
- Código ya hecho: `cmd/server/rn21_test.go` (las tres acciones con PIN y auditoría); `servicio/contingencia.go` (`Reenviar`, `Descartar`, `Destrabar` bajo el candado de la serie); ADR 0045.

## Alternativas
- **No sumar las acciones a RN-21 y dejarlas solo en ADR 0045.** Menos cambio en el maestro, pero las acciones fiscales quedan fuera de la tabla que define qué pide PIN y qué se audita.
- **Aclarar solo las filas de RN-21 y no 7.4.** Deja el caso del incidente resuelto a mano y la NC rechazada sin texto en el diagrama.
- **Un estado nuevo para «incidente resuelto» en 7.4.** Más explícito, pero agrega estados y exige aprobación para cambiar el diagrama; no hace falta.
