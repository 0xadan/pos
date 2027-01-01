# 0153 — Oferta apagada: tabla aparte y aviso de costo por puerto

- Estado: aceptada (2026-12-31, por delegación del Dueño)
- Tarea: T-NUE-157
- Requisitos: RN-25 y CP-150 (propuesta 0192); RF-14 y RF-84 en la caja

## Contexto
RN-25 (maestro v3.65): si el costo de un producto pasa el precio de una oferta, la caja deja de aplicarla a lo que se
cargue desde ese momento, y aparece «Sacá el cartel». Hay que decidir dos cosas. Primero, dónde se guarda que una
oferta está apagada. Segundo, cómo se entera `ofertas` de un cambio de costo que hace `catalogo`, sin que `ofertas`
dependa de `catalogo` y sin apagar de más en medio de una boleta o de un grupo (hay costos a medio cambiar).

Restricciones: una oferta `FINALIZADA` no se puede tocar (trigger `oferta_estados`), y «Ya lo saqué» tiene que andar
también si la oferta terminó antes. Las tablas de registro son de solo agregado.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Columnas en `oferta` (`apagada_en`, `motivo`) | Una fila, sin join | El trigger impide tocar una `FINALIZADA`; no deja historia; mueve `updated_at` |
| B. Tabla aparte `oferta_apagada` y puerto `AlCambiarPrecios` en la misma transacción | Historia de cada apagado y del cartel sacado; no toca `oferta`; el aviso sale una vez, al final | Un join más; un camino nuevo de `catalogo` tiene que usar `enTxConPrecios` |
| C. Triggers SQL sobre `producto` | Imposible olvidarse de un camino | La cuenta del costo saldría del dominio (`BajoCosto` en Go) |
| D. Apagar solo al leer | Sin escritura nueva | Se pierde si el costo sube y vuelve; no hay historia para «Sacá el cartel» |
| E. Outbox | Desacopla los módulos | Entre el cambio y el aviso, la caja vendería un rato bajo el costo |
| F. Puerto por cada producto, sin juntar | Simple | Apaga de más a mitad de una boleta o de un grupo |

## Decisión
Opción B. La tabla `oferta_apagada` (migración 0147, solo agregado, una fila abierta por oferta). `catalogo` avisa a
`ofertas` por `AlCambiarPrecios` una sola vez, al final de la transacción que cambió precio o costo, con todos los
productos juntos (`enTxConPrecios`). Un error de base corta el cambio de costo. Un error al evaluar una oferta se
registra y no frena la compra.

Además, la caja, la copia del celular y los carteles miran `BajoCosto` al leer. Si falta la fila, igual no se vende
bajo el costo.

## Enmienda (2027-01-01, FIX-20270101-oferta-con-pin)
Decisión del Dueño (propuesta 0193, punto c): el PIN con que se guarda o activa una oferta por debajo del piso aprueba el
costo de ese día, no uno nuevo. Antes, una oferta con `bajo_piso_autorizada` no se apagaba nunca.

- La tabla `oferta_costo_autorizado` (migración 0153) guarda el costo aprobado de cada producto, por unidad o kilo, real o el
  estimado de ese día. Cada PIN reemplaza a los anteriores; no es un registro, porque la auditoría (`OFERTA_BAJO_PISO`)
  conserva cada autorización.
- Se apaga solo si queda bajo el costo **y** ese costo es más alto que el aprobado. Precio, por cantidad y escalera se miran
  por producto; combo y cruzada, por el conjunto. Uno que entra después a un grupo se compara con el más alto aprobado.
- Apagada, pierde la autorización. Prenderla bajo el costo pide PIN, aunque el costo haya vuelto al aprobado.
- Las ya autorizadas toman de `historial_precio` el costo del día del PIN. Si ese día era estimado, queda lo que hay en la
  base (en general, 0) y ante la duda se apagan. Las que ya quedaron bajo un costo más alto se apagan al arrancar.
- Se descartó guardar un solo importe por oferta: en un combo con un costo estimado no se puede saber si subió el real.

## Consecuencias
- Migración 0147: `oferta.bajo_piso_autorizada` y la tabla `oferta_apagada`.
- Un camino nuevo que cambia precio o costo corre dentro de `enTxConPrecios`. Si no, `guardar` avisa en el acto, de a un
  producto, y el aviso deja de ser único.
- Cambios en `CLAUDE.md`: sí, la línea de «un camino nuevo usa `cambiarPreciosTx`» suma `enTxConPrecios`. La misma regla
  va en `.claude/rules/dinero.md`.
- Dependencias nuevas: ninguna.

## Cómo se revierte
Dejar sin cablear `ConAlCambiarPrecios` apaga el aviso de `catalogo`, pero la red de lectura sigue activa. Sacar la tabla
exige una migración hacia adelante, porque es de solo agregado. Cualquiera de las dos cosas necesita aprobación del Dueño.
