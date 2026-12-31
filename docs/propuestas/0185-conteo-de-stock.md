# Propuesta 0185 — Dónde se guarda el conteo de stock (RF-97, 7.2)

- Estado: aprobada por delegación del Dueño (2026-12-31); aplicada al maestro (v3.61)
- Detectada en: T-AND3-05 (análisis)
- Secciones del documento maestro: RF-97 y 7.2 (modelo de datos)

## Motivo

RF-97 pide que un conteo sin aplicar se pueda retomar, pero 7.2 no tiene dónde guardarlo. Tampoco dice qué pasa si se vende
o se corrige un producto entre que se cuenta y se aplica.

## Cambio

**RF-97**, al final
- **Texto propuesto:** «Hay un solo conteo abierto a la vez, y lo comparten los celulares. La diferencia se calcula contra lo que decía el sistema al contar cada producto y se suma al stock del momento de aplicar: lo que se vende en el medio no se pierde. Si en el medio se corrigió a mano el stock de un producto, hay que contarlo de nuevo.»

**7.2, tablas nuevas, después de `CONTROL_GONDOLA`**
```text
    CONTEO_STOCK {
        int id PK
        int usuario_id FK "quién lo empezó"
        string cierre "null = abierto; APLICADO | DESCARTADO. Uno solo abierto"
        int cerrado_por FK
        int autorizado_por FK "el Dueño que puso el PIN; solo APLICADO"
        datetime cerrado_en
        datetime created_at
    }
    CONTEO_STOCK_RENGLON {
        int id PK
        int conteo_id FK
        int producto_id FK "vale el último renglón de cada producto"
        string clave_solicitud UK
        string modo "CONTAR | SUMAR | SACAR"
        int cantidad_milesimas "lo que se mandó"
        int contado_milesimas "cuánto hay; null = se sacó del conteo"
        int sistema_milesimas "lo que decía el sistema al contarlo; SUMAR y SACAR conservan el del renglón anterior"
        int tras_movimiento_id "último MOVIMIENTO_STOCK del producto al contarlo; 0 = ninguno"
        int usuario_id FK
        int dispositivo_id FK
        datetime created_at
    }
```

**7.2, lista de registros:** se suma `CONTEO_STOCK_RENGLON`.

## Impacto
- Requisitos / CP: respalda RF-97 y CP-116. Ninguna regla de plata ni de PIN cambia: lo usan el Dueño y el Cajero, con conexión; el Encargado, que no ve stock, no. Descartar no pide PIN.
- Tareas del plan: T-AND3-05.
- Código: migración 0144.

## Alternativas
- Poner el stock igual a lo contado al aplicar: borra las ventas hechas mientras se cuenta.
- Guardar el conteo en el celular: se pierde con el teléfono y no lo puede seguir otra persona.
