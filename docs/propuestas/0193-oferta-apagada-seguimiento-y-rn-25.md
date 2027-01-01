# Propuesta 0193 — Oferta apagada bajo el costo: seguimiento de 7.2 y aclaraciones de RN-25

- Estado: aprobada (2027-01-01) y aplicada: (a) y (b) en v3.67, por delegación del Dueño; (c) en v3.68, decidido por el Dueño
- Detectada en: T-NUE-157
- Sección del documento maestro: 7.2 (modelo de datos), RN-25, CP-150

## Resolución (2027-01-01)
Cada punto se comprobó contra el código. Donde el texto propuesto no coincidía, el maestro dice lo que hace el código.


- Aplicados (a) y (b). Corregido: la oferta apagada **aparece** en «Sacá el cartel» (el texto decía «sale de»), y la regla vale también para la escalera (0194).
- **(c), decidido por el Dueño:** el PIN aprobó el costo de ese día, no uno nuevo. Si después el costo sube y la oferta queda bajo el costo, se apaga sola igual que las demás. Si el costo no cambió, o bajó, sigue prendida. Volver a prenderla pide PIN. Programado en FIX-20270101-oferta-con-pin; la 7.2 suma `OFERTA_COSTO_AUTORIZADO` (migración 0153).

## Motivo
- (a) La 7.2 no tiene `OFERTA.bajo_piso_autorizada` ni la tabla donde queda el apagado (`OFERTA_APAGADA`). Lo que se implementó sí las usa.
- (b) RN-25 no dice a qué tipos de oferta aplica el apagado, cómo cuenta un grupo, qué pasa con un costo estimado ni cómo se vuelve a prender. Se decidió por delegación.
- (c) RN-25 no resuelve un caso (ver abajo).

## Texto actual
> (a) 7.2, entidad `OFERTA`: no tiene `bajo_piso_autorizada`. No hay entidad para el apagado.
>
> (b) RN-25: «Si queda **por debajo del costo**, deja de aplicarse sola a las unidades que se carguen desde ese momento y avisa «Sacá el cartel»; vuelve cuando el Dueño la corrige.» Y: «Una oferta guardada con PIN por debajo del piso no se apaga sola.»

## Texto propuesto
> (a) 7.2: en la entidad `OFERTA`, agregar `int bajo_piso_autorizada "1 si el Dueño la guardó o activó con PIN por debajo del piso (migración 0147)"`. Y una entidad nueva:
>
> ```
>     OFERTA ||--o{ OFERTA_APAGADA : tiene_apagadas
>     OFERTA_APAGADA {
>         int id PK
>         int oferta_id FK
>         string motivo "SUBIO_COSTO | BAJO_COSTO"
>         int producto_id FK "NULL = costo del conjunto"
>         int costo_centavos
>         int precio_centavos
>         datetime apagada_en
>         datetime resuelta_en "NULL = sigue apagada; se cierra al guardar o activar"
>         datetime sacado_en "NULL = no se marcó «Ya lo saqué»"
>         int sacado_por FK "NULL si no se marcó"
>     }
> ```
>
> (b) En RN-25, después de «…vuelve cuando el Dueño la corrige.», agregar: «Esto vale para las ofertas de precio, por cantidad, combo y cruzada. Cuenta solo con costo real cargado (un costo estimado no apaga) y solo si el precio queda menor que el costo, sin comisión. En una oferta de todo un grupo alcanza con que un producto quede bajo su costo. Si el costo baja después, no vuelve sola: la prende el Dueño al guardar la corrección. Si ya tuvo ventas, «Guardar» la prende y, si sigue bajo el costo, pide PIN. Una oferta apagada sale de «Sacá el cartel» (tenga o no cartel impreso), no se publica, no se ofrece en la caja y no va a la copia del celular.»
>
> (c) Pregunta para el Dueño (no se aplica sin su decisión). Hoy el código exime de apagado a toda oferta guardada con PIN, incluida la que después el costo pasa. Recomendación: apagarla cuando el costo pasa su precio **después** de guardarla, y dejar sin tocar la que el Dueño guardó ya por debajo del costo a propósito (por ejemplo, para liquidar mercadería). Apagarla pierde menos plata.

## Impacto
- Requisitos / CP: CP-150 no cambia (ya dice «Deja de aplicarse sola y avisa «Sacá el cartel»»). RN-25 gana las aclaraciones de (b).
- Tareas del plan: T-NUE-157 (implementada). T-NUE-158 a 160 usan la misma tabla y la misma función de costo.
- Código ya hecho: migración `backend/migrations/0147_oferta_apagada.sql`; `ofertas/dominio/apagado.go`; `ofertas/servicio/apagado.go`; `catalogo/servicio/cambios_precio.go`; Ofertas y Hoy en la pantalla.
- Para (c), el código está en `bajoCosto` (`backend/internal/ofertas/servicio/apagado.go`): si `bajo_piso_autorizada` es 1, no se evalúa el costo.

## Alternativas
- No llevar (a) y (b) al maestro: el código queda por delante del documento.
- Para (c), apagar toda forzada que quede bajo el costo, también la que se guardó así a propósito: rompe la liquidación que RN-25 menciona como ejemplo.
