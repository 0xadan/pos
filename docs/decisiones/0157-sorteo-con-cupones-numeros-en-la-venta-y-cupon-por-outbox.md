# 0157 — Sorteo con cupones: dentro de `ofertas`, números en la transacción de la venta, cupón por el outbox y ganador con azar del sistema

- Estado: aceptada (2027-01-01, por delegación del Dueño, `docs/tareas/DELEGADO-20261231.md` filas 46 a 50, 65 a 67, 77 a 81)
- Tarea: T-NUE-161
- Requisitos: RF-100, RN-21, RN-30, RN-32, RF-51, RF-95, RNF-07; CP-138 a CP-142, CP-148 y CP-149

## Contexto
El sorteo con cupones (RF-100, RN-32) reparte un número cada cierto monto de compra. Un número es un premio en
potencia, así que hay que decidir cinco cosas que el maestro no dice o dice de forma ambigua: en qué módulo vive, cuándo
se asigna el número, qué pasa con el número al devolver, cómo se elige el ganador sin que nadie lo repita y qué PIN pide
cada acción.

Restricciones: el cobro nunca se frena por el sorteo (offline primero, CLAUDE.md); la impresora puede estar apagada y el
cupón no puede perderse (CP-140); un número de una compra devuelta no puede ganar (CP-139); el premio se entrega una
sola vez; los datos de quien compra no se guardan (RN-32); las tablas de registro son de solo agregado; la base tiene una
sola conexión de escritura, así que las ventas a la vez van en fila; RNF-07 fija diez módulos, y `modulos_test.go` lo
cuida.

## Opciones
| Tema | Opción | A favor | En contra |
| :--- | :--- | :--- | :--- |
| Módulo | A. Módulo nuevo `sorteos` | Aislado | Rompe RNF-07 (diez módulos) |
| Módulo | B. Dentro de `ofertas`, con archivos y tipos propios (`Sorteos`) | Sin módulo nuevo; ya tiene PIN, catálogo y ventas por puertos | `ofertas` crece; hay que evitar tocar el cálculo de ofertas |
| Asignar números | A. En el outbox, al imprimir | No frena la venta | Dos impresiones o dos ventas pueden repetir un número; un corte pierde el vínculo venta-número |
| Asignar números | B. En la transacción de la venta, con `UNIQUE(sorteo_id, numero)` | Un número por venta, nunca repetido; el cupón es solo el papel | Un fallo del sorteo podría frenar el cobro |
| Fallo en la venta | A. Se corta la venta | Ningún número sin registrar | Un problema del sorteo frena la caja |
| Fallo en la venta | B. Savepoint: la venta se confirma sin números, con registro técnico | El cobro nunca se frena (decisión 77) | Una venta puede quedar sin número; se ve en el registro |
| Anulación por devolución | A. En un savepoint, como la venta | Un fallo no frena la devolución | Se podría devolver la plata y dejar un número vivo que puede ganar |
| Anulación por devolución | B. En la misma transacción de la devolución, sin savepoint (decisión 80) | Si no se anula, la devolución no queda hecha y se reintenta con su clave | Un fallo en la anulación frena la devolución |
| Cupón | A. Se imprime desde la caja, en línea | Simple | La venta espera a la impresora |
| Cupón | B. Evento de outbox, con `impreso_en` marcado en la misma transacción que cierra el evento | Entrega al menos una vez, idempotente; la venta no espera | Un corte entre el papel y la marca repite el papel (mismos números) |
| Cupón: reintentos | A. Con tope, y después se descarta | Cola corta | Un cupón se pierde con la impresora apagada (CP-140) |
| Cupón: reintentos | B. Sin tope, en la política `SinTope`, hasta 10 minutos entre intentos | El cupón sale cuando vuelve la impresora | Una cola larga puede demorar un ticket (ver `docs/ideas.md`) |
| Azar | A. Semilla o generador propio | Reproducible | No es azar para un premio |
| Azar | B. `crypto/rand` sobre la lista ordenada de válidos, en una transacción | Impredecible; la lista se rearma con SHA-256 | Hay que guardar la prueba (cantidad, índice, huella) |
| Estado del sorteo | A. Calcularlo siempre con fechas y resultado | Sin columna nueva | No se puede garantizar un solo ganador sin un estado guardado |
| Estado del sorteo | B. Columna `estado` con tres valores (`BORRADOR`, `ACTIVO`, `SUSPENDIDO`); el resto se calcula | Un ganador por vez y una suspensión clara | Es una columna fuera de la 7.4 (ver propuesta 0197) |
| PIN | A. Igual que siempre: el Dueño verificado no repite | Menos campos | Un Cajero podía sacar varios papeles del mismo número sin dejar rastro |
| PIN | B. Elegir el ganador y reimprimir un cupón ya impreso piden siempre PIN; el PIN vale solo para esa acción | Gana quien presenta el cupón, no quien está con la caja abierta (decisión 81) | Un PIN más en la pantalla |

## Decisión
- **Módulo (decisión 65).** El sorteo vive en `ofertas`, con `ofertas/dominio/sorteo*.go`, `ofertas/servicio/sorteo*.go` y
  sus adaptadores. `pos` lo llama por el puerto `Sorteos` (`pos/servicio/sorteos.go`), `hardware` imprime por su puerto y
  `contabilidad` registra el consumo interno. No se crea un módulo nuevo.
- **Números en la venta (decisiones 65 y 77).** `EntregarTx` corre dentro de `db.EnSavepoint` antes de publicar
  `VentaConfirmada`, en los caminos de cobro (efectivo, mixto, fiado, manuales, celular y cobro integrado). Si el sorteo
  falla, la venta se confirma sin números y queda en `slog` sin nombres; no es una acción de RN-21. Solo
  `ErrSavepointRoto` corta el cobro. La venta sin sistema (`contingencia.go`) no llama al sorteo.
- **Anulación en la devolución (decisión 80).** `AnularTx` corre dentro de la transacción de `RegistrarDevolucion`, sin
  savepoint. Lo que cuenta es lo pagado menos todo lo devuelto (sin recargos, señas ni envases), con el tope: quedan
  `mín(los que tenía, base / monto, tope)`, se anulan del último al primero y nunca se suman. Si la anulación falla, la
  devolución entera no queda y se repite con su clave.
- **Cupón por outbox (decisión 50).** Cada venta con números publica `CuponSorteoImpresionPedida` después del ticket, en
  la misma transacción, sin vencimiento. Cuando sale, `Aplicar` marca `impreso_en` en la misma transacción que cierra el
  evento. El manejador no imprime si ya hay una impresión más nueva, si no quedan números válidos o si ya hay ganador
  (decisión 77); la reimpresión pedida con PIN sí sale. La política es `SinTope`, con reintentos que duplican la espera
  hasta 10 minutos. Un pedido repetido no imprime dos veces: `impreso_en` solo se marca una vez, y cada venta tiene como
  mucho un cupón (`venta_id` UNIQUE).
- **Ganador (decisión 49).** Solo el Dueño, con PIN, desde las 00:00 del día del sorteo. En una transacción relee los
  números válidos en orden, elige un índice con `crypto/rand.Int` y guarda el resultado con su prueba: cuántos había en
  juego, gratis y anulados, el índice y la huella SHA-256 de la lista (números decimales en orden, uno por renglón, en
  decisión 77). `UNIQUE(sorteo_id, orden)` y un trigger impiden un segundo ganador vigente. «Elegir otro» exige retiro
  vencido (desde el día siguiente) o número anulado, y el pedido lleva `reemplaza_a`.
- **PIN (decisiones 66 y 81).** Elegir el ganador pide el PIN aunque el Dueño ya esté verificado. Reimprimir un cupón que
  ya salió impreso pide el PIN y queda en `SORTEO_CUPON_REIMPRESO`; un cupón «Sin imprimir» se reimprime como antes. El
  cupón gratis pide PIN solo pasado el tope diario (`sorteo_gratis_por_dia`, 10), y siempre audita
  `SORTEO_CUPON_GRATIS`. El PIN puesto en un sorteo vale solo para esa acción: no deja al Dueño verificado. Las acciones
  de RN-21 quedan en `LOG_AUDITORIA`: `SORTEO_CAMBIADO`, `SORTEO_GANADOR`, `SORTEO_PREMIO_RETIRADO` (sin PIN, con
  confirmación en pantalla), `SORTEO_CUPON_GRATIS` y `SORTEO_CUPON_REIMPRESO`.
- **Estado guardado de tres valores (decisión 67).** `sorteo.estado` vale `BORRADOR`, `ACTIVO` o `SUSPENDIDO`. Lo demás
  («Programado», «En marcha», «Listo para sortear», «Sorteado · sin retirar», «Premio retirado») se calcula con las
  fechas, el resultado y el retiro. No es una quinta máquina de la 7.4; sus transiciones van en la propuesta 0197.
- **Privacidad (RN-32).** No hay nombre ni teléfono del participante en ninguna tabla, ruta, evento ni papel. El enlace
  del grupo se valida en el servidor y no va a logs ni a la IA. El asistente no lee sorteos.
- **Tablas.** Ocho, de la migración `0151_sorteo.sql`: `sorteo`, `sorteo_premio`, `sorteo_cupon`, `sorteo_numero`,
  `sorteo_anulacion`, `sorteo_impresion`, `sorteo_resultado` y `sorteo_retiro`. Dos no están en la 7.2
  (`sorteo_cupon` y `sorteo_impresion`). Todas menos `sorteo`, `sorteo_premio` y `sorteo_impresion` son de solo agregado
  con triggers. `sorteo_impresion` solo cambia `impreso_en`, una vez.

## Consecuencias
- La venta y la devolución suman una llamada cada una. El costo en la caja es una lectura por índice cuando no hay sorteo
  activo, y la confirmación con 10.000 números se mide antes de cerrar la tanda 2b.
- Una venta puede quedar sin números (fallo del sorteo); se ve en el registro técnico y no se factura ni se cobra distinto.
- Un corte entre el papel y la marca de `impreso_en` repite el papel con los mismos números. No da ventaja: el número no cambia.
- El cupón no vence: a diferencia del ticket (120 s, ADR 0018), sale cuando vuelve la impresora. `.claude/rules/impresion.md`
  todavía dice que el ticket se descarta; el cambio va como pedido al Dueño.
- Cambios en `CLAUDE.md`: ninguno. Cambios en `.claude/rules/`: ninguno en esta tarea; los textos sugeridos van en
  `docs/tareas/T-NUE-161/06-cierre.md` como pedido.
- Las columnas y tablas fuera de la 7.2, el estado guardado y las acciones de auditoría se proponen en la 0197.

## Cómo se revierte
- Apagar `sorteos` en `config/features.json`: no entrega números ni cupones gratis y conserva lo hecho.
- Para quitar el sorteo del código, sacar `ConSorteos` de `pos/servicio/servicio.go` y la llamada en `cobro.go`,
  `cobro_parcial.go` y `devolucion.go`. Las tablas quedan: son de solo agregado y no se borran (CLAUDE.md).
- Una migración nueva que corrija algo; la `0151` ya aplicada no se edita.
