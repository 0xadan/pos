# Propuesta 0197 — Sorteo con cupones: columna de estado, tablas fuera de 7.2, auditoría, PIN de reimpresión y topes

- Estado: en parte: aprobada (2027-01-01, por delegación del Dueño) y aplicada en v3.67; el texto para un canal y el sorteo suspendido que ya terminó, decididos por el Dueño, en v3.69; láminas aprobadas por el Dueño el mismo día
- Detectada en: T-NUE-161 (sorteo con cupones), al implementar RF-100 y RN-32
- Sección del documento maestro: RF-100, RN-21, RN-32, 7.2 (`erDiagram`), 7.4, 10.5, 12 (CP-138 a CP-142, CP-148, CP-149)
- Decisiones del registro delegado que la piden: `docs/tareas/DELEGADO-20261231.md` filas 46 a 50, 65 a 67, 69 a 70 y 77 a 81

## Resolución (2027-01-01)
Cada punto se comprobó contra el código. Donde el texto propuesto no coincidía, el maestro dice lo que hace el código.


- Aplicados A a J. K no lleva texto en el maestro: los mensajes quedan como están en la app.
- Corregido B: `SORTEO_NUMERO` conserva `venta_id` además de `cupon_id`, `SORTEO_ANULACION` conserva `motivo`, `SORTEO_RESULTADO` conserva `elegido_en`, y la fecha de `SORTEO_RETIRO` es `retirado_en`.
- Corregido C: mientras está suspendido tampoco se elige el ganador.
- Corregido E: después del ganador, toda reimpresión pide PIN, también la de un cupón sin imprimir.
- Agregadas a 10.5 las llaves `sorteos` y `sorteo_gratis_por_dia`, que ya están en el archivo.
- **Láminas** (`docs/tareas/T-NUE-161/laminas.md`): aprobadas por el Dueño (2027-01-01).
- **Decidido por el Dueño y programado en FIX-20270101-sorteo-detalles (v3.69); reemplaza lo que dicen B y J:**
  - Con un enlace de canal, el cupón dice «canal».
  - Un sorteo suspendido cuyo último día de compras ya pasó se puede reanudar si entregó números, para elegir el ganador. No entrega números nuevos; por eso se permite aunque haya otro sorteo programado o en marcha. Sin números entregados, no se reanuda.

## Motivo
La implementación necesita cosas que el maestro (v3.65, propuesta 0192) no dice o dice distinto:

1. Un ganador no puede repetirse sin un estado guardado. Sin columna `sorteo.estado`, dos pedidos a la vez podrían elegir
   dos ganadores. La 0192 aprobó los comportamientos del sorteo, no la columna ni sus transiciones.
2. Hay dos tablas que el 7.2 no tiene (`sorteo_cupon` y `sorteo_impresion`), y varias columnas del 7.2 no coinciden con
   lo que se construye: el número guarda el cupón y no la venta, la anulación guarda la devolución, el resultado guarda
   el índice y la huella de la lista.
3. RN-32 pide que la reimpresión después del ganador tenga PIN. Un Cajero podía sacar varios papeles del mismo número
   sin dejar rastro: hace falta PIN y auditoría ya antes del ganador, cuando el cupón ya salió impreso.
4. Un fallo del sorteo al confirmar una venta no tiene regla de auditoría. Hoy queda en el registro técnico, sin nombres.
5. Faltan topes y reglas de edición: el maestro no dice cuántos números caben por compra, cuántos días de plazo ni qué
   se puede editar con números ya entregados.

## Texto actual
> RN-32 (Sorteo con cupones): «El cupón se reimprime con los mismos números y la palabra «REIMPRESIÓN». Después de
> elegido el ganador, solo con el PIN del Dueño.»
>
> RN-32: «Un sorteo no se borra. Se puede suspender, con motivo y PIN; los números entregados se conservan y mientras
> está suspendido no entrega números. El Dueño lo puede reanudar, con PIN, si todavía no pasó el último día de compras.»
>
> 7.2: `SORTEO_NUMERO` con `venta_id FK "NULL en un cupón gratis"`; `SORTEO_ANULACION` con `motivo`; `SORTEO_RESULTADO`
> con `elegido_en`; `SORTEO` sin columna de estado.

## Texto propuesto

**A. Estado del sorteo (7.4 y 7.2).** Un sorteo tiene la columna `estado` con tres valores: `BORRADOR`, `ACTIVO` o
`SUSPENDIDO`. Lo demás se calcula: «Programado», «En marcha», «Listo para sortear», «Sorteado · sin retirar» y «Premio
retirado». No es una quinta máquina de la 7.4; las cuatro de la 7.4 no cambian.

| Desde | Acción | Hacia | Condición |
| :--- | :--- | :--- | :--- |
| `BORRADOR` | Activar | `ACTIVO` | Datos completos, ningún otro programado ni en marcha, último día sin pasar |
| `ACTIVO` | Suspender, con motivo y PIN | `SUSPENDIDO` | Hasta que haya un ganador elegido (ver C) |
| `SUSPENDIDO` | Reanudar, con PIN | `ACTIVO` | Igual que activar; no se reanuda después del último día de compras |

**B. Tablas de la 7.2.** Se agregan al `erDiagram`:

- `SORTEO_CUPON` (solo agregado): `venta_id` UNIQUE (NULL en un cupón gratis), `sorteo_id`, `base_centavos`,
  `fiado_centavos`, `tope_aplicado`, `usuario_id`, `autorizado_por`, `clave_solicitud` UNIQUE, `creado_en`. Un cupón tiene
  todos los números de una venta. `SORTEO_NUMERO` pasa a `cupon_id` FK (no `venta_id`), con `UNIQUE(sorteo_id, numero)`.
- `SORTEO_IMPRESION` (solo cambia `impreso_en`, una vez): `cupon_id`, `reimpresion`, `clave_solicitud` UNIQUE, `usuario_id`,
  `autorizado_por`, `pedido_en`, `impreso_en`.
- `SORTEO_ANULACION`: `sorteo_numero_id` UNIQUE y `devolucion_id` (NULL si la anulación viene de una venta anulada
  entera), `creado_en`; sin `motivo`.
- `SORTEO_RESULTADO`: `orden`, `retira_hasta`, `en_juego`, `gratis`, `anulados`, `indice`, `lista_sha256`,
  `usuario_id`, `autorizado_por`, `clave_solicitud` UNIQUE; `UNIQUE(sorteo_id, orden)`; en vez de `elegido_en`.
- `SORTEO_RETIRO`: `sorteo_resultado_id` UNIQUE, `clave_solicitud` UNIQUE, `entregado_en`, `usuario_id`.
- `SORTEO_PREMIO`: `UNIQUE(sorteo_id, producto_id)`; `costo_centavos` es el costo unitario al crearlo.

**C. Suspender y reanudar.** Se puede suspender mientras no haya un ganador elegido, también cuando ya está «Listo para
sortear». Con un ganador vigente no se suspende: se corrige con «Elegir otro» (ver D).

**D. Editar y retirar.**
- Con números entregados (incluye los cupones gratis) solo se cambian el nombre y el enlace del grupo. Premio, fechas,
  monto y tope quedan bloqueados. Sin números entregados se edita todo.
- «Marcar el premio como retirado» pide una confirmación en la pantalla, sin PIN. Los productos salen del stock como
  consumo interno, con el motivo «Premio de sorteo». Un retiro no se deshace.
- Devolver una venta después de retirado el premio anula sus números igual; el retiro no se revierte.

**E. Reimprimir.** Un cupón «Sin imprimir» se reimprime sin PIN, como hoy. Un cupón que ya salió impreso pide siempre el
PIN del Dueño y queda en `SORTEO_CUPON_REIMPRESO`, antes o después del ganador. La reimpresión sale con «REIMPRESIÓN» y solo
con los números válidos. Con el ganador elegido, el cupón pendiente no sale solo: la reimpresión pedida con PIN sí.

**F. Auditoría (RN-21).** Quedan en `LOG_AUDITORIA`: `SORTEO_CAMBIADO` (crear, editar, activar, suspender, reanudar),
`SORTEO_GANADOR` (con PIN; cuántos en juego, gratis y anulados, y el número), `SORTEO_PREMIO_RETIRADO` (sin PIN, con
confirmación), `SORTEO_CUPON_GRATIS` (con PIN solo pasado el tope; siempre se audita) y `SORTEO_CUPON_REIMPRESO` (con PIN).
El fallo del sorteo al confirmar una venta **no** va a `LOG_AUDITORIA`: va al registro técnico, sin nombres, y la venta se
cobra igual (ver G).

**G. Fallo del sorteo en una venta.** Si el sorteo falla al confirmar, la venta se cobra sin números y queda en el
registro técnico. No frena el cobro, la factura ni el Cierre Z. Una devolución en cambio no se hace si no se pueden
anular sus números.

**H. Cuánto cuenta una compra y devolución.** Lo fiado no suma números. Las señas, los envases y los recargos (tarjeta,
incluido) no suman ni restan números. Una devolución deja `mín(los que tenía, base / monto, tope)`, nunca suma. Una venta
anulada pierde todos.

**I. Topes y plazos.** Un sorteo tiene como máximo 100 números por compra y 365 días de plazo para retirar. El monto por
número es mayor que cero; el tope, también. Cuando el número pasa de 9999 se escribe con más cifras, sin cortarse.

**J. Cupón.** El cupón no vence. Sale después del ticket, aunque el cajero elija no imprimir ticket, y sin esperar el CAE.
Lleva «grupo» («Entrá al grupo de WhatsApp») aunque el enlace sea de un canal, hasta que el Dueño decida (ver K). Si el
enlace no está, no lleva QR ni esas frases.

**K. Textos nuevos y pedidos del diseño.** Los textos de error que no estaban en el maestro (ver
`docs/tareas/T-NUE-161/laminas.md`, «Textos») se aprueban con esta propuesta: «Escribí el nombre.», «Completá las
fechas.», «El último día va después del primero.», «Poné un número mayor que cero.», «Ya hay otro sorteo.» y el resto de la
lista de errores del contrato.

## Impacto
- Requisitos / CP: RF-100; RN-21 (acciones `SORTEO_*`); RN-30 (el Encargado no arma sorteos); RN-32 (suspensión, reimpresión,
  topes, devolución, venta sin números); CP-138 a CP-142, CP-148 y CP-149, sin cambio de número.
- Tareas del plan: T-NUE-161 (ya implementada en el código; los arreglos de la revisión van en su cierre). Sin otra
  tarea afectada.
- Código ya hecho: migración `0151_sorteo.sql` (ocho tablas, con columna `estado` y las tablas de cupón e impresión);
  `ofertas/servicio/sorteos*.go`; `hardware/servicio/cupon_sorteo.go`; pantalla `frontend/src/components/sorteos/`. Si el
  Dueño decide otra cosa, se corrige con una migración nueva.
- Reglas de `.claude/rules/` que cambian (pedidos, no editados): `impresion.md` (el cupón no vence), `seguridad.md` (qué ve
  el Cajero en Sorteos y que elegir el ganador pide PIN aunque el Dueño esté verificado), `cobros.md` (la devolución anula
  los números en su transacción) y `dinero.md` (las ventas de más suben al peso). Textos sugeridos en
  `docs/tareas/T-NUE-161/06-cierre.md`.

## Alternativas
- **A (estado).** Calcular todo con las fechas y el resultado, sin columna. Descartada: no garantiza un solo ganador sin una
  condición de carrera resuelta por la base.
- **C (suspender).** Cortar la suspensión en el último día de compras, como decía el plan. Descartada: las láminas lo
  muestran como se ve hoy y suspender nunca entrega un premio.
- **E (reimpresión).** Pedir PIN solo después del ganador (como dice el maestro). Descartada: un Cajero podía sacar varios
  papeles del mismo número sin dejar rastro, antes del ganador.
- **G (fallo del sorteo).** Cortar la venta. Descartada: el cobro nunca se frena por el sorteo (offline primero).

## Preguntas para el Dueño (las de `laminas.md`, «Para que mire el Dueño», y las de esta propuesta)
1. ¿Está bien el botón «Editar» en el sorteo, para cambiar nombre y enlace? (D)
2. ¿Le alcanza al Cajero ver las cuatro tarjetas y el premio con las fechas, sin plata? (permisos, `seguridad.md`)
3. «Marcar el premio como retirado» ahora pregunta antes, mostrando número y ticket. ¿Lo querés así? (D)
4. ¿«REIMPRESIÓN» en banda negra con letra blanca, o alcanza con negrita? (J)
5. Con un canal de WhatsApp, el cupón dice «grupo». ¿Cambia a «canal»? (J)
6. Los textos de error propuestos y «Se paga con · Todavía no se puede calcular.» (K)
7. ¿Un fallo del sorteo al confirmar una venta va a `LOG_AUDITORIA` o basta con el registro técnico? (G, F)
8. ¿Se aprueba que la reimpresión de un cupón ya impreso pida PIN y quede auditada, también antes del ganador? (E)
9. ¿Se aprueban los topes de 100 números por compra y 365 días de plazo? (I)
