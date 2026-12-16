# Propuesta 0045 — Tabla `COLA_CARTEL` para los carteles de ofertas en la Epson

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.12)
- Detectada en: T-PC6-18 (plan, Parada 1; Dueño delegado: «redactarla antes de F3 para aplicarla junto con 0043»)
- Sección del documento maestro: 7.2 (diagrama y entidades), historial de decisiones

## Motivo
La propuesta 0043 (aprobada) imprime los carteles de 80 mm «por la cola de etiquetas», con reintento y descarte. `COLA_ETIQUETA` no sirve tal cual: cada fila es de un producto (`producto_id` obligatorio, una pendiente por producto y motivo fijo), y un cartel es de una oferta (o de la «Lista de ofertas», sin oferta) y lleva la imagen que se manda a la impresora. Hace falta una tabla propia con el mismo ciclo, listada junto con las etiquetas en `Alt+E`.

## Texto actual (7.2)
No existe la entidad. En el diagrama: `PRODUCTO ||--o{ COLA_ETIQUETA : espera`.

## Texto propuesto (7.2)
En el diagrama, debajo de `OFERTA ||--|{ OFERTA_ITEM : contiene`:
> `OFERTA ||--o{ COLA_CARTEL : se_imprime_en`

Entidad nueva, después de `COLA_ETIQUETA`:
```
    COLA_CARTEL {
        int id PK
        int oferta_id FK "NULL = Lista de ofertas"
        string descripcion
        int copias "1 a 10"
        int alto_px "imagen de 576 puntos de ancho"
        string huella "sha256 de la imagen; una pendiente por huella"
        string version "de las partes de la oferta al armar el cartel"
        blob imagen_png "solo mientras está PENDIENTE"
        string estado "PENDIENTE | IMPRESA | DESCARTADA"
        datetime intento_en
        datetime impresa_en
        datetime created_at
        datetime updated_at
    }
```
Historial de decisiones: una fila «Carteles de 80 mm en su propia cola (`COLA_CARTEL`), mismo ciclo que las etiquetas; la imagen se borra al imprimirse o descartarse; un cartel cuya oferta cambió no se reimprime (propuesta 0045)».

## Impacto
- Requisitos / CP: ninguno nuevo; detalla cómo se cumple RF-16 según 0043.
- Tareas del plan: T-PC6-18 (migración `NNNN_carteles_contenido_neto`), T-PC5-03 (la pantalla la lista en `Alt+E`).
- Código ya hecho: ninguno.

## Alternativas
- Reusar `COLA_ETIQUETA` con `producto_id` nulo y una columna de imagen: rompe su regla de una pendiente por producto y mezcla dos cosas distintas. Descartada.
- Sin cola (imprimir o fallar): si la Epson no responde el Dueño pierde el cartel armado; RF-16 según 0043 pide el mismo comportamiento que las etiquetas. Descartada.
