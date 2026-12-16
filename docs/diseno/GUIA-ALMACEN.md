# Guía de estilo «Almacén»

El Dueño la eligió el 2026-12-16 (ADR 0076). **Reemplaza a «Mostrador» en colores, letra y armado de la caja.** Todo lo que no figura acá (esqueletos de gestión, botones, tablas, avisos, tono de los textos) sigue como en `GUIA-MOSTRADOR.md`.

Dibujos: `../pos-rediseno/almacen/project/*.dc.html` (553 pantallas). Para verlos o compararlos: `make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="Main Cobro"`. El lienzo viejo queda solo como origen.

## 1. Colores
Se cambian los valores en `@theme` (`frontend/src/app.css`); los nombres no cambian.

| Token | Antes | Ahora |
|---|---|---|
| `fondo` | `#F4F3EF` | `#F3EEE3` |
| `superficie-2` | `#ECEAE4` | `#EDE6D8` |
| `suave` | `#FAF9F6` | `#FAF7F0` |
| `borde` | `#D6D3CB` | `#DCD3C1` |
| `borde-fuerte` | `#C9C5BB` | `#CFC4AE` |
| `tinta` | `#1B1D1F` | `#20251F` |
| `tinta-suave` | `#3A3D40` | `#3B4139` |
| `tinta-2` | `#4A4D51` | `#50564D` |
| `tinta-3` | `#6F7276` | `#656B61` |
| `punto-vacio` | `#8C8B87` | `#868C82` |
| `marca` (nuevo) | — | `#123F33`: cabecera de la caja, menú lateral, botón primario, pestaña activa |

- `cobrar` `#0F7F5C` sigue siendo solo para Cobrar y «Volver a la caja». `foco`, `info`, `exito`, `aviso` y `error` no cambian.
- `destacado` (amarillo) no se usa más en el último ítem del ticket.

**Rubros** (color / tinte). El color acompaña siempre al nombre, nunca solo.

| Rubro | Color | Tinte |
|---|---|---|
| Fiambrería | `#B94F78` | `#F9E9F0` |
| Panadería | `#A06A1F` | `#F7EDDC` |
| Verdulería | `#6F8222` | `#F0F3DD` |
| Almacén | `#4A6FA5` | `#E8EFF8` |
| Bebidas | `#24808D` | `#E0F1F3` |
| Lácteos | `#7563B0` | `#EEEBF8` |
| Perfumería | `#7B706A` | `#EFECE9` |

Los rubros los crea el Dueño: uno sin color propio usa `superficie-2` y `tinta-2`.

## 2. Letra y formas
- **Inter**, incluida en la app (ADR 0076). Nunca se baja de internet; si falta el archivo, sigue la letra del sistema.
- Radios: modal 20, ticket, botones de producto y Cobrar 16, campos y botones 10 a 12, filtros en píldora.

## 3. Caja
- Cabecera `marca`. A la izquierda código, filtros por rubro y productos en 3 columnas; a la derecha el ticket (34,25em) con el total, Cliente / Factura / En espera / Más, y **Cobrar** abajo.
- **Botón de producto:** tinte del rubro, foto o dibujo, nombre, código y precio. Los pesables llevan precio por kilo y por 100 g.
- **Ticket:** el último ítem va más grande y en negrita (RF-68), sin cartel ni color. El renglón elegido muestra **− cantidad +** (`/sumar` y `/supr`, que ya existen); uno por peso muestra «Quitar».
- **Pagos que no pasaron por la caja:** un solo botón al pie. No hay aviso arriba. Cuando entra un pago se ilumina (borde `foco`, fondo `info`, «N nuevos») y suena según RF-80.
- El botón final del cobro lleva el importe: «Cobrar $23.200».

## 4. Gestión
- Menú lateral en `marca`, con el ítem activo en blanco.
- Informes con una barra fina por fila, proporcional al mayor, siempre junto al número.
- En las listas, el nombre y el importe van en negrita; el resto en `tinta-2`.

## 5. Ofertas para WhatsApp (RF-57, RF-73)
Fondos fuertes (verde, amarillo, crema, bordó), foto grande, precio enorme, «Antes» tachado, «Ahorrás $…» y vigencia. Posteo 1080×1350 y estado 1080×1920. Sin foto, el nombre ocupa su lugar.

## 6. Aprobación
El Dueño aprobó el estilo y las mejoras mirando la galería. Al programar cada pantalla se compara contra su dibujo, como pide `diseno-mostrador`.
