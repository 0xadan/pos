# Propuesta 0060 — Modelos de cartel de oferta diseñados por el Dueño (RF-16, 7.2)

- Estado: aprobada y aplicada en RF-16 (Dueño, 2026-12-18, v3.16; la entidad de 7.2 se agrega cuando el ADR 0078 decida tabla nueva o columna) — pedido: «los carteles con modelos hacelo ahora, va a ser igual que cuando se imprime una etiqueta»)
- Detectada en: pedido del Dueño (2026-12-18, revisión de las pantallas)
- Secciones del documento maestro: RF-16, 7.2 (entidad nueva)

## Motivo
Los carteles de oferta salen con los modelos fijos del sistema (vertical, horizontal, tira y A4). El Dueño ya sube sus propios modelos de etiqueta (propuesta 0051, ADR 0077) y quiere lo mismo para los carteles: diseñarlos afuera, subirlos y elegirlos al imprimir, con la vista previa que ya tiene la pantalla de carteles.

## Texto actual (RF-16)
> Carteles de ofertas generados desde las Ofertas, con los modelos del diseño del Dueño: en la Epson 80 mm (vertical, horizontal y tira de estante, impresos como imagen) y en A4/PDF (hoja entera, de a 2 y de a 4). […]

## Texto propuesto (RF-16)
> Carteles de ofertas generados desde las Ofertas, con los modelos del diseño del Dueño: en la Epson 80 mm (vertical, horizontal y tira de estante, impresos como imagen) y en A4/PDF (hoja entera, de a 2 y de a 4). **El Dueño puede subir modelos de cartel propios para la Epson 80 mm, igual que los de etiqueta (RF-15): archivo SVG de 576 puntos de ancho en blanco y negro con marcas que el sistema completa (`{{nombre}}`, `{{precio}}`, `{{precio_antes}}`, `{{ahorro}}`, `{{vigencia}}`, `{{precio_kilo}}`, `{{codigo_barras}}`…), revisado con la misma lista blanca antes de guardarlo; aparecen en la galería de modelos con su vista previa.** […]

Entidad nueva en 7.2 (o columna `tipo` en `MODELO_ETIQUETA`, lo decide el ADR 0078):
```
    MODELO_CARTEL {
        int id PK
        string nombre
        string svg "archivo validado"
        int alto_px
        boolean activo
        datetime created_at
        datetime updated_at
    }
```

## Impacto
- Requisitos / CP: RF-16 amplía; CP nuevo de cartel con modelo subido (válido, sin `{{precio}}`, con enlace externo), como CP-76.
- Tareas: T-DIS-14.
- Código: reusa el validador de SVG y el rasterizado de ADR 0077 y la cola `COLA_CARTEL` (ADR 0068). Migración aditiva (riesgo alto: revisor-datos). Solo el Dueño sube y da de baja (RN-21); baja lógica.

## Alternativas
- Solo A4/PDF con modelo propio: no es lo que pidió (él imprime en la Epson).
