# Propuesta 0013 — Clave idempotente de la compra en el modelo de datos (7.2 COMPRA)

- Estado: aprobada por el Dueño (2026-12-07) y aplicada al documento maestro.
- Detectada en: T-PC1-21 (plan, aprobado el 2026-12-07; ADR 0022)
- Sección del documento maestro: 7.2 (Modelo de Datos, `erDiagram`, entidad `COMPRA`)

## Motivo
El alta de una compra manual necesita una clave que evite duplicar la compra si el formulario se envía dos veces (doble clic, corte de red). La entidad `COMPRA` de 7.2 no tiene ese campo. La implementación de T-PC1-21 ya lo usa (`compra.clave_solicitud TEXT NOT NULL UNIQUE`, migración `0011_compras.sql`), así que el maestro y el código hoy no coinciden. Además, el número de comprobante no es único y queda fuera del modelo como regla; eso se documenta en el ADR 0022 y no cambia el diagrama.

## Texto actual
> ```
> COMPRA {
>     int id PK
>     int proveedor_id FK
>     int usuario_id FK
>     date fecha
>     string numero_comprobante
>     int total_centavos
>     string origen "MANUAL | BOLETA_IA"
>     string archivo_path
> }
> ```

## Texto propuesto
> ```
> COMPRA {
>     int id PK
>     int proveedor_id FK
>     int usuario_id FK
>     date fecha
>     string numero_comprobante
>     int total_centavos
>     string origen "MANUAL | BOLETA_IA"
>     string archivo_path
>     string clave_solicitud UK "clave idempotente del alta (ADR 0022)"
> }
> ```

## Impacto
- Requisitos / CP: RF-65 (carga de compras sin duplicados); CP-32 no cambia.
- Tareas del plan: T-PC1-21 (implementada, pendiente de cierre). Sin tareas nuevas.
- Código ya hecho: `backend/migrations/0011_compras.sql` (columna `clave_solicitud UNIQUE`), `servicio/compras.go` (`RegistrarCompra`), `frontend/src/lib/compra.ts` (clave UUID por formulario). Si no se aprueba, el código no cambia; solo queda el maestro desactualizado.
- Sin cambios en `CLAUDE.md`, atajos ni estados.

## Alternativas
- No registrar la clave en el modelo (solo en el ADR 0022). Queda fuera del diagrama, que es la fuente de datos de 7.2; el maestro seguiría sin reflejar la tabla real.
- Registrar la clave con el nombre `idempotencia` o `uuid_alta`. Se prefiere `clave_solicitud` porque es el nombre que usa la migración y el código.
- Agregar también `created_at` al diagrama: la migración lo tiene, pero la lista de registros de solo agregado de 7.2 no incluye `COMPRA` ni `COMPRA_ITEM`. Es un cambio menor y se puede sumar a esta propuesta si el Dueño lo aprueba; no se incluye aquí para mantenerla en un solo campo.
