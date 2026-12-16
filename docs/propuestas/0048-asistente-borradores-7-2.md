# Propuesta 0048 — Asistente con borradores en 7.2: adjunto, revisión de la boleta y origen de la compra

- Estado: para aprobar (pendiente de aprobación del Dueño; no bloquea la tarea)
- Detectada en: T-PC6-09 (ADR 0073)
- Sección del documento maestro: 7.2 (modelo de datos: lista de registros, diagrama y entidades `COMPRA`, `LECTURA_BOLETA`, `ASISTENTE_ADJUNTO`); RF-83

## Motivo
RF-83 y la relación `ASISTENTE_CONVERSACION ||--o{ ASISTENTE_ADJUNTO` ya están en 7.2, pero el maestro no define las columnas de `ASISTENTE_ADJUNTO`. Tampoco dice dónde se guarda la revisión de una boleta que el asistente deja a revisar (la «compra a revisar» tiene que seguir abierta 24 h después de cerrar el chat, ADR 0073).

Hay además un desvío: 7.2 pone `COMPRA.origen` con el valor `ASISTENTE` y `COMPRA.asistente_paso_id`. T-PC6-09 no lo implementa: la compra que arma el asistente sigue siendo `BOLETA_IA`, porque tocar el alta de compras (costos, `COSTO_CAMBIADO`) excede esta tarea. La traza queda por el adjunto y la lectura. El maestro tiene que decir lo mismo que el código.

Por último, el vínculo entre un pedido BORRADOR y el asistente no tiene columna en 7.2 y no la necesita: vive en el resultado del paso.

Esto es un hueco del modelo y una aclaración, no un requisito nuevo. Sin la propuesta, el maestro queda por detrás del código.

## Texto actual
> **Registros** (`VENTA`, …, `ASISTENTE_PASO`, `ASISTENTE_ADJUNTO`, `BACKUP`, `LECTURA_BOLETA`, `LECTURA_BOLETA_RESULTADO` y los `PEDIDO_PROVEEDOR` enviados con sus ítems) son de solo agregado…

Diagrama (`erDiagram`):
> `ASISTENTE_CONVERSACION ||--o{ ASISTENTE_ADJUNTO : adjunta`
> `ASISTENTE_PASO ||--o{ COMPRA : origina`
> `LECTURA_BOLETA ||--o| LECTURA_BOLETA_RESULTADO : termina_en`

Entidad `COMPRA`:
> `string origen "MANUAL | BOLETA_IA | ASISTENTE"` … `int asistente_paso_id FK "NULL si no la creó el asistente"`

Entidad `LECTURA_BOLETA`: sin columna de adjunto del asistente.

No hay definición de `ASISTENTE_ADJUNTO` ni de una tabla de revisión de la boleta.

## Texto propuesto
En la lista de registros, después de `LECTURA_BOLETA_RESULTADO`:
> …`LECTURA_BOLETA`, `LECTURA_BOLETA_RESULTADO`, `LECTURA_BOLETA_REVISION` y los `PEDIDO_PROVEEDOR` enviados con sus ítems…

En el diagrama:
> `ASISTENTE_MENSAJE ||--o| ASISTENTE_ADJUNTO : lleva`
> `ASISTENTE_ADJUNTO ||--o| LECTURA_BOLETA : se_lee_en`
> `LECTURA_BOLETA ||--o| LECTURA_BOLETA_REVISION : guarda`

Quitar `ASISTENTE_PASO ||--o{ COMPRA : origina`.

Nueva entidad, después de `ASISTENTE_MENSAJE`:
> `ASISTENTE_ADJUNTO { int id PK; int conversacion_id FK; int mensaje_id FK "UNIQUE"; string tipo "BOLETA"; int proveedor_id FK; string mime "image/jpeg | image/png"; int bytes "1 a 10 MiB"; string sha256 "64 caracteres hex"; datetime created_at }`

Nota bajo la lista de registros:
> La foto de `ASISTENTE_ADJUNTO` no tiene ruta en la base: vive como pendiente de la lectura de la boleta, fuera del backup, y se purga a las 24 h (RF-41).

En `LECTURA_BOLETA`, después de `usuario_id`:
> `int asistente_adjunto_id FK "NULL si la lectura no sale de un adjunto del asistente"`

Nueva entidad, después de `LECTURA_BOLETA_RESULTADO`:
> `LECTURA_BOLETA_REVISION { int lectura_id PK FK; string lineas_json "revisión de la lectura, ≤ 512 KiB"; datetime created_at }`

Nota bajo la lista de registros, junto a la de `PEDIDO_PROVEEDOR`:
> `LECTURA_BOLETA_REVISION` es de solo agregado. Guarda la revisión de las lecturas del asistente para que la compra a revisar se pueda abrir después, mientras no pasen 24 h desde la lectura.

En `COMPRA`: `origen` vuelve a `"MANUAL | BOLETA_IA"` y se quita `asistente_paso_id`. Nota:
> La compra que arma el asistente es `BOLETA_IA`. Su traza es `COMPRA.archivo_path` → `LECTURA_BOLETA.boleta_token` → `LECTURA_BOLETA.asistente_adjunto_id` → `ASISTENTE_ADJUNTO` → `ASISTENTE_MENSAJE` → `ASISTENTE_PASO` (herramienta `cargar_boleta`).

En `PEDIDO_PROVEEDOR`: sin cambios. El vínculo con el asistente se guarda en el resultado del `ASISTENTE_PASO` (`pedido_id`, `ya_habia`).

En `COLA_ETIQUETA` y `OFERTA`: sin cambios (`origen` y `asistente_paso_id` ya están en 7.2 con esos nombres).

## Impacto
- Requisitos / CP: RF-83 (sin cambio de texto); RF-41 (la foto del asistente sigue la regla de la lectura de boletas); RNF-14 (`ASISTENTE_ADJUNTO` y `LECTURA_BOLETA_REVISION` entran en la lista de solo agregado). CP-54, CP-56 y CP-57 sin cambio de texto. Sin estados nuevos en 7.4.
- Tareas del plan: T-PC6-09 (implementada en backend; pantalla pendiente en `docs/tareas/FRONTEND-PENDIENTE.md`).
- Código ya hecho: migración `0053_asistente_borradores.sql` (provisoria) con esas tablas y columnas, y `TestEsquema_TablasStrict` y `TestMigracion0052_*`. Si se aprueba, el código no cambia. Si se cambia la forma de la compra, habría que tocar el alta de compras, y eso lo decide el Dueño.

## Alternativas
- No aprobar: el maestro queda sin `ASISTENTE_ADJUNTO` con columnas y con un `origen`/FK de `COMPRA` que el código no usa. No bloquea nada del código (como la 0032).
- Dejar `COMPRA.origen = ASISTENTE` y `asistente_paso_id` en 7.2 y cambiar el código en una tarea de alta de compras. Más trabajo, toca `COSTO_CAMBIADO` y `historial_precio`.
- Aprobar solo las tablas y no la nota de la compra: el maestro seguiría diciendo `ASISTENTE` en `COMPRA`, que es lo que este ADR corrige.
