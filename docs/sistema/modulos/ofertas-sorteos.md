# ofertas: sorteo con cupones

Un sorteo con nombre, premio, fechas y un número cada cierto monto de compra (RF-100, RN-32). Cada venta que alcanza el
monto recibe un cupón aparte del ticket, con sus números; un cupón gratis da un número sin compra, con tope diario; el
ganador se elige al azar, una sola vez, y el premio retirado sale del stock como consumo interno. Leelo si vas a tocar
cómo se cuentan los números, cómo se anulan al devolver, el cupón impreso, el ganador, el retiro o el costo del premio.
El tipo general de oferta está en [ofertas](ofertas.md); las tablas, en [Datos: ofertas, carteles y etiquetas](../datos/ofertas-carteles-etiquetas.md);
el paso a paso de la venta, en el [flujo del sorteo](../flujos/sorteo.md). Las decisiones, en
[ADR 0157](../../decisiones/0157-sorteo-con-cupones-numeros-en-la-venta-y-cupon-por-outbox.md).

## Para qué está

| Quiero cambiar | Dónde |
| :--- | :--- |
| Cuántos números da una compra (monto, tope, redondeo) | `ofertas/dominio/sorteo_numeros.go` (`NumerosPorCompra`) y `pos/dominio/base_sorteo.go` (`BaseSorteo`, lo que cuenta) |
| Lo que cuenta de una devolución y cuántos números quedan | `pos/dominio/base_sorteo.go` (`DevueltoSorteo`) y `ofertas/dominio/sorteo_numeros.go` (`QuedanTrasDevolver`) |
| Cómo se asignan los números en la venta (savepoint, cupón) | `ofertas/servicio/sorteo_cupones.go` (`EntregarTx`), `pos/servicio/sorteos.go` y el puerto `Sorteos` |
| Qué pasa al devolver (anulación en la misma transacción) | `ofertas/servicio/sorteo_cupones.go` (`AnularTx`) y `pos/servicio/devolucion.go` |
| El cupón impreso: diseño, QR, «REIMPRESIÓN» | `hardware/dominio/cupon_sorteo.go` (`ImpresoCuponSorteo`) y `hardware/servicio/cupon_sorteo.go` |
| Cuándo y cómo sale el cupón (outbox, reintentos) | `hardware/servicio/cupon_sorteo.go` y `hardware/adaptadores/ofertas/cupon.go`; la política de reintentos está en [segundo plano](../arquitectura/segundo-plano.md) |
| El cupón gratis y su tope diario | `ofertas/servicio/sorteo_cupones.go` (`CuponGratis`); llave `sorteo_gratis_por_dia` en `config/features.json` |
| El ganador y el retiro | `ofertas/servicio/sorteo_ganador.go` (`ElegirGanador`, `Retirar`), `ofertas/adaptadores/azar/azar.go` |
| La situación («Programado», «En marcha», «Listo para sortear»…) | `ofertas/dominio/sorteo_situacion.go` (`SituacionDelSorteo`) |
| El enlace del grupo de WhatsApp | `ofertas/dominio/sorteo_enlace.go` (`NormalizarEnlaceGrupo`); sin red |
| Costo del premio y «cuánto vender de más» | `ofertas/servicio/sorteo_vistas.go` y `shared/dinero` (`VentasDeMas`) |
| Pantalla del Dueño y del Cajero | [pantalla](../frontend/gestion-ofertas-y-etiquetas.md); `frontend/src/components/sorteos/` |
| Quién puede qué | `backend/internal/shared/permisos/rutas.go`; flujo [permisos y PIN](../flujos/permisos-y-pin.md) |

## Qué hace

El Dueño arma el sorteo en la pestaña «Sorteos» de Ofertas: nombre, premio (productos del catálogo con su cantidad),
desde y hasta (compras), fecha del sorteo, monto por número, tope de números por compra, plazo para retirar y el enlace
del grupo, si lo hay. Solo puede haber un sorteo activo (en marcha o programado) a la vez; pasado su último día de compras
ya se puede activar otro. Un sorteo se guarda como `BORRADOR` (sin terminar) o `ACTIVO`, y se puede suspender con motivo.

`Reanudar` vuelve a activar un suspendido, con PIN. Hasta el último día de compras pide que no haya otro programado ni en
marcha. Después, solo si ya entregó números (aunque estén anulados): queda «Listo para sortear», no entrega números nuevos
y no importa si hay otro sorteo, porque ya no compite con él (propuesta 0197).

Un número vale mientras el sorteo está `ACTIVO` y la venta se confirma entre el primer y el último día de compras (hora de
Buenos Aires). La llave `sorteos` (en `config/features.json`, prendida si falta) apaga los números y los cupones gratis;
apagada, conserva lo ya entregado. La llave `sorteo_gratis_por_dia` (10 si falta) fija el tope diario de cupones gratis. No es retroactivo: un sorteo que se activa después no da números a ventas anteriores. Las ventas sin
sistema (RF-95) no dan números; las de la caja y del celular con sistema, sí.

## Cuántos números da una compra

- Cuenta lo pagado en el momento, después de ofertas y descuentos. No cuentan las señas, los envases ni los recargos de
  tarjeta, y el fiado no suma: de $40.000 con $15.000 fiados, con un número cada $10.000, salen 2 (CP-148).
- Números = `mín(base / monto, tope)`, con división entera en centavos. Con $9.999,99 y un número cada $10.000, no sale ninguno.
- Un cupón tiene todos los números de la venta (`sorteo_cupon`, uno por venta como mucho). Los números son correlativos
  y únicos dentro del sorteo (`sorteo_numero`, `UNIQUE(sorteo_id, numero)`), y se asignan en la misma transacción de la
  venta, con máximo más uno. Dos ventas a la vez van en fila por la única conexión de escritura.

## Venta: el sorteo nunca frena el cobro

Los caminos de cobro (efectivo, mixto, fiado, manuales, celular y cobro integrado) llaman a `EntregarTx` dentro de un
savepoint, antes de publicar la venta confirmada. Si el sorteo falla, la venta se confirma igual, sin números, y queda
en el registro técnico sin nombres. Solo un fallo del savepoint mismo corta el cobro. La factura, el Cierre Z y el
cobro no cambian. El cupón sale después del ticket, aunque el cajero elija no imprimir ticket.

## Devolución: los números se anulan en la misma transacción

`AnularTx` corre dentro de la transacción de la devolución, **sin** savepoint (decisión 80). Queda lo pagado menos todo
lo devuelto (sin recargos, señas ni envases): cada venta conserva `mín(los que tenía, base / monto, tope)` y se anulan
los que sobran, del último al primero. Nunca se suman números. Una venta anulada pierde todos. Si no se pueden anular,
la devolución no queda hecha y se repite con su clave: así un número de una compra devuelta nunca puede ganar.

La base de la compra y lo devuelto usan el mismo reparto de centavos, para que una devolución total deje exactamente cero
números (arreglo de la revisión de T-NUE-161).

Una nota de crédito sin devolución no toca los números. Devolver después de retirado el premio anula los números igual;
el retiro no se revierte. Devolver después del sorteo puede habilitar «Elegir otro» si el número ganador queda anulado.

## El cupón impreso

`hardware/servicio/cupon_sorteo.go` es el manejador del outbox. El repartidor publica `CuponSorteoImpresionPedida` después
del ticket, en la misma transacción que la venta, sin vencimiento (a diferencia del ticket, que se descarta a los 120 s).
El evento lleva solo ids; los datos se leen al imprimir.

- Antes de imprimir, cierra sin imprimir si `impreso_en` ya tiene fecha, si hay una impresión más nueva del mismo cupón,
  si no quedan números válidos o si ya hay ganador. Un cupón pendiente no sale solo después del ganador (decisión 77).
- Si sale bien, `MarcarImpresoTx` marca `impreso_en` en la misma transacción que cierra el evento. Un corte entre el
  papel y esa marca puede repetir el papel con los mismos números; no da ventaja.
- Con la impresora apagada el cupón queda «Sin imprimir», la caja no avisa, y la política `SinTope` reintenta con una
  espera que duplica hasta 10 minutos, también después de reiniciar. Al prenderla sale una vez, en hasta 10 minutos.
- El papel: comercio, nombre del sorteo en doble alto y ancho, fecha del sorteo, premio, «TU NÚMERO» o «TUS NÚMEROS», los
  números a triple tamaño (tres por renglón, dos si tienen cinco cifras), ticket o «Cupón gratis», el QR del enlace (solo
  si hay enlace, con «Entrá al grupo de WhatsApp» o «al canal» si empieza con `https://whatsapp.com/channel/`; la vista
  previa, `frontend/src/lib/sorteosCupon.ts`, repite la regla) y «Sin obligación de compra». La reimpresión lleva «REIMPRESIÓN» en banda negra, con letra invertida
  (`GS B`). Ancho de 42 columnas; un corte propio y sin pulso de cajón.

## Reimprimir y cupón gratis

- **Reimprimir** (`Reimprimir`): agrega una fila en `sorteo_impresion` y publica su evento. Antes del ganador no pide PIN
  y no audita. Si el original seguía en la cola, queda reemplazado: sale un solo papel. Un cupón que ya salió impreso pide
  el PIN del Dueño y audita `SORTEO_CUPON_REIMPRESO`; el papel sale solo con los números válidos (decisión 81).
- **Cupón gratis** (`CuponGratis`): un número, mientras el sorteo está `ACTIVO` y en marcha. Cuenta los del día de
  Buenos Aires dentro de la transacción; pasado el tope (`sorteo_gratis_por_dia`, 10 por defecto) pide PIN. Siempre audita
  `SORTEO_CUPON_GRATIS`. `clave_solicitud` evita que un doble clic dé dos cupones.

## Ganador y retiro

- **Elegir** (`ElegirGanador`): solo el Dueño, con PIN (siempre, aunque ya esté verificado; decisión 66), desde las 00:00
  del día del sorteo, y solo si hay números válidos. En una transacción relee los números válidos en orden, elige un
  índice con `crypto/rand` (`azar.go`) y guarda el resultado: cuántos había en juego, gratis y anulados, el índice y la
  huella SHA-256 de la lista (números en decimal, uno por renglón, en orden). Audita `SORTEO_GANADOR`.
- Con la misma clave devuelve el mismo ganador. Con otra, `409 ya_hay_ganador`. Un trigger impide un segundo resultado
  vigente si el anterior no tiene retiro.
- **Elegir otro**: solo si el premio no se retiró y el plazo venció (el plazo corre desde cada elección; vencido, se puede
  elegir desde el día siguiente) o si el número ganador quedó anulado. El pedido lleva `reemplaza_a`; los números que ya ganaron quedan afuera.
- **Retirar** (`Retirar`): solo el Dueño, sin PIN, con confirmación en pantalla (decisión 70) y auditoría
  `SORTEO_PREMIO_RETIRADO`. En la misma transacción guarda el retiro y un `CONSUMO_INTERNO` por producto del premio,
  motivo «Premio de sorteo», al costo de ese momento (RF-51). Un producto inactivo o sin stock no lo traba.

## Costo y cuánto vender de más

- Premio = suma de los costos guardados con el sorteo (`sorteo_premio.costo_centavos`, unitario).
- Margen = ganancia neta / ventas del mes en curso, en puntos básicos. «Cuánto vender de más» = costo / margen, hacia
  arriba al peso (`shared/dinero`, `VentasDeMas`): $22.501,60 al 21 % da $107.151. Con margen de 0 o menos, o sin ventas,
  se muestra «Todavía no se puede calcular.».
- El Cajero no ve costos ni margen: su lista trae premio (nombre y cantidad), fechas y conteos.

## Tablas propias

Ocho, en la migración `backend/migrations/0151_sorteo.sql`: `sorteo`, `sorteo_premio`, `sorteo_cupon`, `sorteo_numero`,
`sorteo_anulacion`, `sorteo_impresion`, `sorteo_resultado` y `sorteo_retiro`. Están en la 7.2 del maestro. Las de registro son de solo agregado con triggers; `sorteo` no se
borra, y `sorteo_impresion` solo cambia `impreso_en`, una vez. El esquema completo está en
[columnas](../generado/columnas.md) y [tablas](../generado/tablas.md).

## Rutas

Todas son solo de la PC; el celular no las tiene y el Encargado recibe 403 (RN-30). «D» = Dueño; «C» = también Cajero.

| Ruta | Quién | Nota |
| :--- | :--- | :--- |
| `GET /api/sorteos`, `POST /api/sorteos`, `GET /api/sorteos/{id}`, `PUT /api/sorteos/{id}` | D | Alta y edición; `PUT` con números entregados solo cambia nombre y enlace |
| `POST /api/sorteos/simular` | D | Costo y cuánto vender de más, sin guardar |
| `GET /api/sorteos/en-marcha` | C | Premio sin costos, fechas, monto, tope y conteos |
| `GET /api/sorteos/{id}/cupones` | C | Lista de a 50; al Cajero sin total, fiado ni devuelto |
| `POST /api/sorteos/{id}/cupones-gratis` | C | Con PIN pasado el tope |
| `POST /api/sorteos/cupones/{id}/reimprimir` | C | PIN si el cupón ya salió impreso |
| `POST /api/sorteos/{id}/suspender`, `POST /api/sorteos/{id}/reanudar` | D | Con PIN |
| `POST /api/sorteos/{id}/ganador`, `POST /api/sorteos/{id}/retiro` | D | Elegir, con PIN siempre; retirar sin PIN |

Lista completa, con su permiso: [rutas](../generado/rutas.md).

## Eventos

Solo `CuponSorteoImpresionPedida`, en el outbox (solo ids). No hay eventos de WebSocket nuevos. Las acciones quedan en
`LOG_AUDITORIA`: `SORTEO_CAMBIADO`, `SORTEO_GANADOR`, `SORTEO_PREMIO_RETIRADO`, `SORTEO_CUPON_GRATIS` y
`SORTEO_CUPON_REIMPRESO` (RN-21). Lista en [eventos](../generado/eventos.md).

## Quién depende de él

- `pos`: llama a `Sorteos` (`pos/servicio/sorteos.go`) al confirmar una venta y al devolver; su adaptador está en
  `pos/adaptadores/ofertas/sorteos.go`.
- `hardware`: imprime el cupón por su puerto (`hardware/adaptadores/ofertas/cupon.go`).
- `contabilidad`: registra el consumo interno del premio (`contabilidad/servicio/mermas.go`).
- `shared`: permisos (`shared/permisos/rutas.go`), flags (`sorteos`, `sorteo_gratis_por_dia`) y dinero (`VentasDeMas`).

## Reglas que no se rompen

- Dinero en centavos `int64`; las ventas de más se redondean hacia arriba al peso, solo en `shared/dinero`.
- Los números se asignan en la transacción de la venta, nunca en el outbox: RN-32 lo pide.
- La anulación de una devolución va en su transacción, sin savepoint: si falla, la devolución no queda hecha.
- Ninguna consulta ni papel lleva nombre ni teléfono del participante. El enlace no va a logs ni a la IA.
- Cada cupón, ganador, retiro y reimpresión tiene `clave_solicitud`. Nunca reintentar a ciegas un ganador.
- Las tablas de registro son de solo agregado. No se edita la `0151` aplicada; los cambios van en una migración nueva.
- Elegir el ganador pide PIN siempre (decisión 66); reimprimir un cupón ya impreso también (decisión 81).

## Trampas

- El fiado no suma números (CP-148). Si alguien suma el fiado en una consulta nueva, los números salen de más.
- Una devolución de recargo de tarjeta, seña o envase no resta números (decisión 47). Contar el recargo en lo devuelto los quita de más.
- El cupón no vence: no conviene copiar `VentanaTicket` (120 s) para él (CP-140).
- Las devoluciones y las ventas anuladas se miran en la misma transacción que el ganador (`ElegirGanador` relee los válidos).
  Leer los válidos fuera de la transacción deja elegir un número que se acaba de anular.
- El reloj es el de `shared/reloj`; la PC con la hora corrida cambia elegibilidad y fecha del sorteo.
- Con la impresora sin papel y muchos cupones pendientes, un ticket que ya falló una vez queda detrás de los cupones
  viejos (orden de la cola en `shared/outbox`). Ver [ideas](../../ideas.md).

## Pruebas que lo cuidan

- Dominio: `ofertas/dominio/sorteo_numeros_test.go` (CP-138, CP-139), `sorteo_situacion_test.go`, `sorteo_enlace_test.go`,
  `sorteo_test.go`; `pos/dominio/base_sorteo_test.go` (CP-148); `hardware/dominio/golden_cupon_sorteo_test.go`
  (los volcados de `testdata/escpos/cupon_sorteo_*`).
- Integración: `backend/migrations/sorteo_test.go` (solo agregado y UNIQUE), `backend/cmd/server/sorteo_test.go`,
  `sorteo_ganador_test.go` (CP-141, CP-142), `sorteo_venta_test.go` (números en cada camino), `sorteo_outbox_test.go`
  (cupón tras reiniciar y sin ticket) y `sorteo_ayudas_test.go` (API y permisos).
- Pantalla: `frontend/src/lib/sorteos*.test.ts` y `frontend/e2e/sorteo.spec.ts`; la e2e usa rutas simuladas para elegir
  ganador y retirar, porque el reloj del servidor de e2e no se fija.

## Dónde tocar

1. Cambia la cuenta de números: `sorteo_numeros.go` y `base_sorteo.go`, con sus pruebas de CP-138 y CP-148 primero.
2. Cambia la devolución: `base_sorteo.go` y `sorteo_cupones.go` (`AnularTx`); probar CP-139 y la devolución con fiado.
3. Cambia el cupón: `cupon_sorteo.go` (dominio y servicio), con su golden. Tocar `escpos.go` solo sumando campos.
4. Cambia la API o los permisos: `ofertas/adaptadores/http/sorteos.go` y `shared/permisos/rutas.go`; revisar `rutas-sin-celular.txt`.
