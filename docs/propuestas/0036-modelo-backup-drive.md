# Propuesta 0036 — Tablas del backup en Google Drive (7.2), registro de solo agregado y estados de la cola (7.4)

- Estado: aprobada y aplicada (2026-12-15, Dueño; maestro v3.10)
- Detectada en: T-PC4-03 (parte a, backend; ADR 0051, decisiones 15 y 16)
- Sección del documento maestro: 7.2 (modelo de datos y lista de registros), 7.4 (ciclos de vida); RF-25, RN-07

## Motivo
El maestro pide el backup de cada Cierre Z local y en Google Drive (RF-25, RN-07, CP-19), pero su modelo de datos (7.2) no tiene las entidades que hacen falta para cumplirlo:
- no hay registro de qué backup se creó para cada turno (sin él no se sabe si el Z tiene respaldo local ni cuál archivo es);
- no hay cola de subidas, con su ID remoto, sus intentos y su próxima espera;
- no hay configuración de la conexión con Drive.

La implementación de T-PC4-03 (migraciones 0033 y 0034) ya las creó. Para que el maestro no contradiga el código, hace falta aprobar estas tablas. Además, la cola tiene cuatro estados, y `CLAUDE.md` pide actualizar 7.4 antes de agregar estados nuevos a la base.

## Texto actual
> Registros (`VENTA`, `ITEM_VENTA`, `PAGO`, …, `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado: llevan `created_at`, cambian de estado pero **nunca se borran**.

> Los estados de `PEDIDO_PROVEEDOR` y `NOTA_TURNO` son una columna simple, como los de `CAJA_TURNO`: 7.4 no cambia y no se suma una quinta máquina de estados.

(7.2 no tiene ninguna entidad `BACKUP`, `BACKUP_SUBIDA` ni `DRIVE_CONEXION`.)

## Texto propuesto
En 7.2, agregar a la lista de registros de solo agregado: `BACKUP` (un registro por Cierre Z, `UNIQUE(turno_id)`, sin reemplazo).

En 7.2, agregar al diagrama de relaciones:
```mermaid
    CAJA_TURNO ||--o| BACKUP : respalda
    BACKUP ||--o| BACKUP_SUBIDA : se_sube_con
```
y las entidades:
```mermaid
    BACKUP {
        integer id PK
        integer turno_id FK
        text estado "CREADO | FALLIDO | SIN_FRASE"
        text archivo
        integer tamano_bytes
        text sha256
        text error
        text created_at
    }
    BACKUP_SUBIDA {
        integer backup_id PK
        text estado "PENDIENTE | SUBIENDO | SUBIDO | ERROR"
        text drive_file_id
        integer intentos
        text proximo_intento
        text subido_en
    }
    DRIVE_CONEXION {
        integer id PK "fila única"
        text estado "DESCONECTADA | CONECTADA | REAUTORIZAR"
        text carpeta_id
    }
```
Una nota después del diagrama: «`BACKUP_SUBIDA` es una cola técnica de la subida a Drive, de solo agregado en su cierre: no se borra la fila. `DRIVE_CONEXION` es configuración de fila única; los tokens viven cifrados en `SECRETO`.»

En 7.4, agregar una aclaración: «La cola de subida a Drive (`BACKUP_SUBIDA`) tiene estados en columna (`PENDIENTE`, `SUBIENDO`, `SUBIDO`, `ERROR`) y sus transiciones están en el dominio de backups. No es una quinta máquina de estados, igual que `PEDIDO_PROVEEDOR` y `NOTA_TURNO`.»

## Impacto
- Requisitos / CP: RF-25, RN-07 (sin cambio de texto); CP-19. RF-75 sin cambio.
- Tareas del plan: T-PC4-03 (ya implementada en la parte a con este modelo); T-PC4-04 (avisos de backup) lee `BACKUP` y `BACKUP_SUBIDA`.
- Código ya hecho: `backend/migrations/0033_backup_drive.sql`, `0034_backup_id_inmutable.sql`; `backend/internal/backups/`. ADR 0051.
- Si no se aprueba: el código sigue como está (el maestro queda desactualizado), o hay que rehacer las tablas por una decisión de producto.

## Alternativas
- Dejar las tablas fuera de 7.2 y documentarlas solo en ADR 0051. Descartado: 7.2 es la fuente del modelo de datos y de la regla de solo agregado; sin esto el maestro queda incompleto para PC-4.
- Guardar el estado de la subida en una columna de `BACKUP`. Descartado: se pierden los intentos, la próxima espera y el ID remoto, que la cola necesita para no subir dos veces.
