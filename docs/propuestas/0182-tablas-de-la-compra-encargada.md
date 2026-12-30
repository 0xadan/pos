# Propuesta 0182 — Las tablas de la compra encargada (7.2) y el peso real (RF-78)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.58)
- Detectada en: T-AND2-03 (plan y revisión; ADR 0152)
- Secciones del documento maestro: 4 (RF-78) y 7.2 (modelo de datos)

## Motivo

RF-78, RF-94 y «Queda poco» de RF-18 ya están aprobados, pero 7.2 no tiene dónde guardarlos. Además, RF-78 no dice qué
anotar cuando un producto por kilo pesa distinto de lo pedido: sin el peso real, el vuelto de la rendición da mal.

## Cambios

1. **RF-78**, después de «(escaneando el reemplazo).»: «En un producto por kilo se anota el peso que dio, aunque sea más
   que lo pedido.»
2. **`USUARIO`**: `boolean puede_comprar "«Hace las compras», RF-94; solo Cajero, apagado por defecto"`.
3. **`FALTANTE_ANOTADO`**: `string nivel "ACABADO | POCO (RF-18); no cambia después"`.
4. **`PEDIDO_PROVEEDOR_ITEM`**: `string motivo "SE_ACABO | QUEDA_POCO | SE_VENDE; NULL si se cargó a mano (RF-78)"`.
5. **`ANOTACION_CELULAR.tipo`** suma `COMPRA_RESPUESTA` y `COMPRA_TERMINADA`.
6. **Cuatro tablas nuevas**, de solo agregado, con sus relaciones: `PEDIDO_ENCARGO`, `PEDIDO_ENCARGO_RESPUESTA`,
   `PEDIDO_ENCARGO_CIERRE` y `PEDIDO_ENCARGO_FOTO`. Se suman a la lista de registros.
7. **Nota de estados de 7.2**: «Un pedido mandado a quien compra (RF-78) queda en `ENVIADO`.»

```text
    PEDIDO_ENCARGO {
        int pedido_id PK "un encargo por pedido (RF-78)"
        int comprador_id FK
        int tope_centavos
        int efectivo_centavos "lo que se le da; no mueve la caja (RN-27)"
        int consultar_desde_pb "desde qué aumento consultar; de 1 a 100 %"
        int mandado_por FK
        int dispositivo_id FK
        string clave_solicitud UK
        string huella_solicitud
        datetime created_at
    }
    PEDIDO_ENCARGO_RESPUESTA {
        int id PK
        int pedido_id FK
        int item_id FK
        string resultado "LLEVADO | MENOS | NO_HABIA | CARO | REEMPLAZO"
        int cantidad_milesimas "0 si no llevó"
        int unidades_por_bulto
        int precio_bulto_centavos "el de hoy; en CARO no suma"
        int reemplazo_producto_id FK
        int usuario_id FK
        datetime anotada_en "vale la última de cada renglón"
        datetime created_at
    }
    PEDIDO_ENCARGO_CIERRE {
        int pedido_id PK "«Terminé la compra», una sola vez"
        int gastado_centavos "lo que mostró el celular"
        int usuario_id FK
        datetime anotada_en
        datetime created_at
    }
    PEDIDO_ENCARGO_FOTO {
        int id PK
        int pedido_id FK
        string sha256 "la misma foto no se guarda dos veces"
        string extension "jpg | png"
        int usuario_id FK
        datetime created_at
    }
```

## Impacto
- Requisitos / CP: ninguna regla cambia. Respalda RF-78, RF-94, RF-18, RN-27, CP-106, CP-107 y CP-108.
- Tareas del plan: T-AND2-03.
- Código: migración `backend/migrations/0142_compra_encargada.sql`.
- Estados: ninguno nuevo; 7.4 no cambia.

## Alternativas
- Estados nuevos del pedido: descartada en el ADR 0152.
- Dejar el peso pedido y corregirlo al cargar la compra: el vuelto que rinde quien compra no coincidiría con la plata.
