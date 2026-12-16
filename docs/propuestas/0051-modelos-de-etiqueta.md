# Propuesta 0051 — Modelos de etiqueta de góndola diseñados por el Dueño

- Estado: aprobada y aplicada (Dueño, 2026-12-16, v3.14; 2.ª versión: el Dueño aprobó tener modelos el 2026-12-16 y pidió diseñarlos él, en Claude Design u otro programa, en vez de armarlos dentro del sistema)
- Detectada en: pedido del Dueño (2026-12-16, revisión del estilo Almacén)
- Secciones del documento maestro: RF-15, 7.2 (entidad nueva)

## Motivo
La etiqueta tiene un solo formato fijo. El Dueño quiere diseñar sus modelos afuera, subirlos y sacarlos sin pedir un cambio en el programa.

## Texto actual (RF-15)
> Etiquetas de góndola en Epson 80mm desde PC y, en la fase Android, desde el celular, con precio por kg/100 g en fiambres.

## Texto propuesto (RF-15)
> Etiquetas de góndola en Epson 80mm desde PC y, en la fase Android, desde el celular, con precio por kg/100 g en fiambres. El Dueño puede subir **modelos de etiqueta** propios, diseñados afuera, como archivo SVG de 576 puntos de ancho en blanco y negro con marcas que el sistema completa (`{{nombre}}`, `{{precio}}`, `{{precio_kilo}}`, `{{precio_100g}}`, `{{antes}}`, `{{fecha}}` y el recuadro `codigo_barras`). Al subirlo se muestra con un producto real y se puede imprimir una prueba. Un modelo sin `{{nombre}}` o `{{precio}}` no se acepta; para usarlo con pesables tiene que llevar además `{{precio_kilo}}` y `{{precio_100g}}`. Se pueden eliminar, salvo la etiqueta clásica del sistema. Al imprimir se elige el modelo.

Entidad nueva en 7.2:
```
    MODELO_ETIQUETA {
        int id PK
        string nombre
        string svg "archivo validado; NULL = clásica del sistema"
        int alto_px
        boolean para_pesables
        boolean predeterminado
        boolean activo
        datetime created_at
        datetime updated_at
    }
```

## Impacto
- Mismo camino que los carteles (ADR 0068): la pantalla completa el SVG, lo pasa a imagen de 1 bit y sale con `GS v 0`. Necesita su propio ADR.
- Seguridad: el SVG se filtra con una lista blanca (sin scripts, sin enlaces ni imágenes externas) y con tope de tamaño.
- Un nombre largo se achica o pasa a dos renglones dentro del ancho que marca el modelo; nunca se corta el precio.
- La etiqueta clásica de hoy queda igual, como texto, y es la que se usa si un modelo falla.

## Alternativas
- Armador con opciones fijas dentro del sistema (1.ª versión): el Dueño prefiere diseñarlos afuera. Descartada.
- Subir una imagen PNG: no se le puede cambiar el nombre ni el precio. Descartada.
