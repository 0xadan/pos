# Propuesta 0184 — Dónde se guarda el control de góndola (RN-29, 7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.60)
- Detectada en: T-AND3-04 (análisis)
- Secciones del documento maestro: RN-29 y 7.2 (modelo de datos)

## Motivo

RF-96 pide guardar cuándo se controló cada producto, pero 7.2 no tiene dónde. El control se hace caminando el local, donde
la señal se corta, y RN-29 enumera lo que se puede anotar sin conexión sin nombrarlo.

## Cambio

**RN-29**
- **Texto actual:** «respuestas de una compra encargada, faltantes, costos vistos, fotos, notas de turno, vencimientos y pedidos de etiqueta»
- **Texto propuesto:** «respuestas de una compra encargada, faltantes, costos vistos, fotos, notas de turno, vencimientos, pedidos de etiqueta y controles de góndola»

**7.2, `ANOTACION_CELULAR.tipo`**
- **Texto actual:** `… | COMPRA_TERMINADA | FOTO`
- **Texto propuesto:** `… | COMPRA_TERMINADA | FOTO | CONTROL`

**7.2, tabla nueva, después de `ANOTACION_CELULAR`**
```text
    CONTROL_GONDOLA {
        int id PK
        int producto_id FK
        boolean coincide "el cartel decía el precio que mostró el celular (RF-96)"
        int precio_centavos "el que se comparó; por kilo en un pesable"
        int usuario_id FK
        datetime controlado_en
        datetime created_at
    }
```

## Impacto
- Requisitos / CP: respalda RF-96. Ninguna regla de plata, PIN ni auditoría cambia.
- Tareas del plan: T-AND3-04.
- Código: migración 0143, de solo agregado.

## Alternativas
- Una columna con la última fecha en `PRODUCTO`: no dice quién lo miró ni si estaba mal.
