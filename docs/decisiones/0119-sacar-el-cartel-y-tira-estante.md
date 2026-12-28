# 0119 — Aviso «Sacá el cartel» y tira de estante para cualquier producto

- Estado: aceptada (2026-12-25, Dueño: propuesta 0134)
- Tarea: T-NUE-134
- Requisitos: RF-16, HU-11, 7.2, CP-95
- Cambia: el punto 3 del 0082 (qué modelos no se pueden eliminar)

## Contexto
Al terminar una oferta la caja vuelve sola al precio normal, pero el cartel sigue colgado y nada lo recuerda. `cola_cartel` solo sabe de la Epson, y una oferta `FINALIZADA` no se puede modificar en la base. Además, la única tira de estante de una oferta de precio decía «HOY EN VERDULERÍA».

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Columnas en `oferta` | Sin tabla nueva | El trigger `oferta_estados` no deja tocar una terminada, que es cuando se marca |
| B. Calcularlo con `cola_cartel` | Sin tabla nueva | No sabe de las hojas A4 ni dónde guardar «Ya lo saqué» |
| C. Tabla `oferta_cartel`, una fila por oferta | Cubre Epson y A4; el aviso se calcula | Una tabla más |

## Decisión
Opción C.
1. **Cuándo hay cartel:** en la Epson, cuando sale entera la primera copia, aunque después se corte y quede en la cola; en A4, cuando se arma el PDF, aunque no se imprima. La «Lista de ofertas» y las pruebas de modelo no se anotan.
2. **La anotación va después del papel**, en su propia transacción. Si falla, el cartel sale igual y queda en el registro.
3. **El aviso se calcula:** cartel impreso, sin marcar, y la oferta vencida o `FINALIZADA`. No hay estados nuevos ni tarea que corra sola. Terminó el día que venció o el que se terminó a mano, lo que pasó primero.
4. **«Ya lo saqué»** no pide PIN ni se audita (como imprimir, ADR 0068); la fila guarda quién y cuándo. Repetirlo no cambia nada. Se ignora si la oferta volvió a estar vigente, para no perder el aviso de cuando termine. Imprimir de nuevo borra la marca.
5. **Al actualizar** entran las ofertas `ACTIVA` no vencidas con un cartel `IMPRESA` en `cola_cartel`; las terminadas, no.
6. **Tira «Estante»** (`estante`): primera de la lista en toda oferta de precio. Reemplaza a `verduleria` entre los modelos que no se pueden eliminar.

## Consecuencias
- Migraciones: una rehace `modelo_cartel_fijo` y `modelo_cartel_predeterminado` (cambia un `CHECK`) y otra crea `oferta_cartel`.
- Rutas nuevas, solo del Dueño: `GET /api/ofertas/carteles/colgados` y `POST /api/ofertas/carteles/sacados`. La oferta suma `cartel_colgado`.
- Un PDF guardado y no impreso avisa de más; se va con un toque.
- Una impresión A4 anterior a esta versión no tiene aviso: no quedó anotada.
