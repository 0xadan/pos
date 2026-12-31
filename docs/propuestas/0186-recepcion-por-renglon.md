# Propuesta 0186 — Dónde se guarda lo que se recibe y quién abre la compra (RF-98, 7.2)

- Estado: aprobada por delegación del Dueño (2026-12-31); aplicada al maestro (v3.62)
- Detectada en: T-AND3-06 (análisis)
- Secciones del documento maestro: RF-98 y 7.2 (modelo de datos)

## Motivo

RF-98 pide anotar lo que llegó y lo que faltó, pero 7.2 no tiene dónde guardarlo. También dice que al terminar «abre la
compra», y el celular no tiene pantalla para cargar compras.

## Cambio

**RF-98**
- **Texto actual:** «Al terminar abre la compra con lo recibido y el último costo, como «Llegó» de RF-18, y deja anotado lo que faltó.»
- **Texto propuesto:** «Al terminar deja anotado lo que llegó y lo que faltó, y en la PC «Llegó» (RF-18) abre la compra con lo recibido y el último costo; hasta guardarla no cambian el stock ni los costos. Lo usa solo el Dueño, con conexión. Si el pedido viene en partes, se lista lo que falta; hasta cargar la compra se puede volver a recibir y vale la última vez. Una compra encargada (RF-78) no se recibe así: vale lo que respondió quien compró.»

**7.2, tablas nuevas, después de `PEDIDO_ENCARGO_FOTO`**
```text
    PEDIDO_RECEPCION {
        int id PK "vale la última del pedido, hasta que se carga o se une una compra"
        int pedido_id FK
        int usuario_id FK
        int dispositivo_id FK
        string clave_solicitud UK
        string huella_solicitud "SHA-256; la misma clave con otros datos se rechaza"
        datetime created_at
    }
    PEDIDO_RECEPCION_ITEM {
        int recepcion_id PK "FK a PEDIDO_RECEPCION"
        int item_id PK "FK a PEDIDO_PROVEEDOR_ITEM"
        int esperada_milesimas "lo pedido menos lo ya cargado en compras"
        int recibida_milesimas "0 = no llegó"
    }
    PEDIDO_RECEPCION_FOTO {
        int id PK
        int pedido_id FK
        string sha256 "foto del remito; la misma dos veces queda una sola. El archivo no va en el backup"
        string extension
        int usuario_id FK
        datetime created_at
    }
```

**7.2, lista de registros:** se suman las tres.

## Impacto
- Requisitos / CP: respalda RF-98 y CP-117. No hay estados nuevos: el pedido sigue en `ENVIADO` hasta la compra. Ninguna regla de plata ni de PIN cambia.
- Tareas del plan: T-AND3-06.
- Código: migración 0145.

## Alternativas
- Cargar la compra desde el celular: cambia stock y costos, y pide una pantalla que no está dibujada.
- Guardar lo recibido en el celular: la PC no podría abrir la compra con eso.
