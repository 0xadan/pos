# Plan: T-PC6-11 Pruebas de fallas

Estado: **borrador**

## Resumen (lo que ve el Dueño)
No cambia nada en la caja. Se suman pruebas automáticas que matan el programa de verdad (`kill -9`) en tres momentos: a mitad de una venta, con un cobro QR o Point abierto y con la impresión pendiente en el outbox. Después lo vuelven a arrancar y revisan la base. También simulan disco lleno, base bloqueada y reloj corrido, y restauran el backup de un Cierre Z en una carpeta vacía para comparar los totales con los del original. Si aparece un error, se arregla con una prueba que primero falla. Todo corre dentro de `make test`, solo con adaptadores falsos.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/cmd/server/fallas_proceso_test.go` (`//go:build linux`) | nuevo | Ayudas para el subproceso: compila el binario una vez (`sync.Once`), lo lanza con un entorno armado desde cero, lee la dirección de la línea «servidor escuchando» del log JSON, le manda SIGKILL, lo rearranca y espera condiciones con tope. Contiene las 3 pruebas de corte. |
| `backend/cmd/server/fallas_invariantes_test.go` | nuevo | `verificarInvariantes(t, rutaDB)` y `totalesBase(t, rutaDB)`: solo `SELECT` sobre una conexión aparte, sin migrar. Se reusan en todas las pruebas. |
| `backend/cmd/server/fallas_bloqueo_test.go` | nuevo | Base bloqueada por otra conexión, con `run` en el mismo proceso (`arrancar`). |
| `backend/cmd/server/fallas_restaurar_test.go` | nuevo | Backup del Cierre Z real, restaurado en una carpeta limpia, con totales comparados y arranque. |
| `backend/internal/pos/servicio/fallas_disco_test.go` | nuevo | Disco lleno (`PRAGMA max_page_count` en la única conexión de escritura) y base bloqueada (`BEGIN EXCLUSIVE` desde otra conexión), probados en `CobrarTicket` y en el registro del `PAGO` del seguidor QR y Point (§5 y §6). |
| `backend/internal/pos/servicio/fallas_caida_test.go` | nuevo | «MP aprobó durante la caída»: QR y Point, un solo `PAGO`, efectivo rechazado (§1 b′). |
| `backend/cmd/server/fallas_backup_z_test.go` | nuevo | `TestFallas_CorteEntreZYBackup` (§8 b): primero falla y después exige la fila `FALLIDO` y el aviso. |
| `backend/internal/backups/servicio/servicio.go` (o un `arranque.go` nuevo en ese paquete) | modif./nuevo | **Arreglo (§8 b):** `AnotarZSinBackup(ctx)`. Si el último turno cerrado con Z no tiene fila en `backup`, llama al `RegistrarBackup` que ya existe con un error de corte: queda `FALLIDO` con `fallo_crear`. |
| `backend/internal/backups/servicio/arranque_test.go` | nuevo | Prueba de tabla del arreglo: Z sin fila, Z con fila, sin turnos, turno sin Z, Z viejo sin fila con el último con fila. |
| `backend/internal/backups/adaptadores/sqlite/repositorio.go` | modif. (si hace falta) | Consulta de solo lectura «último turno con Z y sin fila en `backup`». |
| `backend/cmd/server/main.go` | modif. | Una llamada a `svcBackups.AnotarZSinBackup` después de migrar y antes de escuchar, junto a `RecuperarHuerfanos` (`main.go:525`). |
| `CHANGELOG.md` | modif. | «Si el programa se corta justo al cerrar la caja, al volver a abrir avisa que ese backup no se hizo». |
| `docs/ideas.md` | modif. | Solo la idea «rehacer al arrancar el backup del Z cortado» (§8 b). |
| `backend/internal/pos/servicio/fallas_reloj_test.go` | nuevo | Reloj que se adelanta y se atrasa durante ventas y outbox, con `reloj.Falso`. |
| `backend/internal/fiscal/servicio/fallas_reloj_test.go` | nuevo | Reloj atrasado respecto del último comprobante de la serie y TA vencido por un salto adelante. |
| `backend/internal/fiscal/servicio/fallas_corte_test.go` | nuevo, solo si hace falta | Agrega solo las ventanas de corte fiscal que hoy no tienen prueba (ver Diseño §4). Si todas la tienen, no se crea. |
| `backend/cmd/server/sin_arca_real_test.go` | modif. | `TestMain` borra la carpeta del binario compartido después de `m.Run` (no usa `t.TempDir`, porque la comparten varias pruebas). |
| `backend/cmd/server/semilla_test.go` | modif. | `compilarSinTag` pasa a usar el binario compartido: así hay una sola compilación por corrida. |
| Otro código de producción | solo si aparece un error real | Arreglo mínimo con una prueba que falla antes (tanda 2). |

## Diseño
**1. Corte real (black-box).** Se compila `./cmd/server` sin tags, igual que `make build`. El subproceso recibe un entorno armado desde cero que no hereda `os.Environ`: `POS_DIR_*` dentro de `t.TempDir()`, `POS_DIRECCION=127.0.0.1:0`, `POS_IMPRESORA=falso` (o una FIFO, ver (c)) y `POS_EAN`, `POS_MP`, `POS_ARCA`, `POS_DRIVE` y `POS_LLM` en `falso`. Lleva además `HTTP_PROXY` y `HTTPS_PROXY` apuntados a `127.0.0.1:1`, como cinturón: cualquier salida externa falla. Cada subproceso se mata en `t.Cleanup` (`Process.Kill` + `Wait`), aunque la prueba falle o se corte por `Fatal`. Como el subproceso no queda bajo el `TestMain` solo-loopback, al arrancar se afirma que **cada adaptador quedó en falso**. El fiscal se afirma por API: `GET /api/fiscal/cuits` → `"entorno":"falso"` (`fiscal/adaptadores/http/rutas.go:137`). Los demás no tienen ruta que los exponga, y agregarla sería una función nueva. Por eso se afirman con las líneas JSON del log de arranque que lee el test: `consulta EAN modo=falso`, `Drive modo=falso`, `Mercado Pago modo=falso`, `terminal tarjeta`, `ARCA modo=falso` con `wsaa`/`wsfe` sin URL externa e `impresora ruta=…` dentro del `t.TempDir()` (`cmd/server/main.go:318,376,398,399,411,523`). Si alguna falta o no dice `falso`, se mata y falla. `POS_LLM` no tiene línea de log al arrancar: lo cubren solo el entorno armado (`POS_LLM=falso`) y el proxy cerrado. El PIN, la sesión y el turno se preparan con las ayudas que ya existen (`fijarPINPrevio`, `sembrarSesion` y `POST /api/caja/turno/apertura`). La carga va por HTTP (`clienteAPI`). El corte es `Process.Kill()`, o sea SIGKILL. No hay ganchos en producción, ni variables nuevas, ni sleeps fijos: cada espera es «hasta que se cumpla la condición, con un tope de 10 a 15 s».
- **(a) A mitad de venta** (`TestFallas_Kill9_AMitadDeVenta`, semillas fijas 1, 2 y 3). Antes de la carga se arman CUIT, PV y certificado de prueba con la ayuda de §8, más una cuenta de cobro de ese CUIT y un cliente con límite. Así las invariantes de comprobante corren sobre filas reales. Una goroutine manda en serie `escanear` + `cobrar`. Cada pedido usa un producto propio (precio único por índice) para saber a qué pedido corresponde cada venta y cuántos tramos lleva. Los medios se alternan entre efectivo, fiado y mixto efectivo + Transferencia Manual o Tarjeta Manual de esa cuenta: medios digitales que facturan (ADR 0040) y no hablan con MP. El test mata el proceso después de la respuesta número k (k ∈ [3,8]) más un retardo de 0 a 20 ms, ambos sacados de la semilla, mientras el pedido siguiente está en vuelo. Primero revisa la base con el proceso muerto, después rearranca y vuelve a revisar. Además se cumple esto: cantidad de respuestas 2xx ≤ ventas confirmadas ≤ pedidos de `cobrar` enviados. Nunca se reintenta a ciegas: después del corte, el test consulta el ticket en curso por la API antes de seguir. **Cobertura fiscal del corte:** el manejador de `VentaFacturacionPedida` solo escribe en la base. Después del rearranque se exige que se vacíe y que cada pago digital de una venta confirmada tenga **exactamente 1** comprobante. La **emisión** (`ComprobanteEmisionPedida`) no se exige vaciada, porque el WSFE falso olvida la numeración al reiniciarse (`fiscal/adaptadores/falso/wsfe.go`: `ultimoNro` en memoria) y el número siguiente choca con `comprobante_fiscal_numero`. Esa parte la cubren, en el mismo proceso, las pruebas de §3.
- **(b) Cobro abierto** (`TestFallas_Kill9_CobroAbierto`, subcasos QR y Point). No depende del reloj de pared: QR usa el token `TEST-qr-vence-…`, que nunca aprueba, y Point usa `TEST-point-action-…`, que queda siempre pendiente con `action_required` (`pagos/adaptadores/falso/ordenes.go:23`, `point.go` `ver`). Se abre `POST /api/caja/ticket/cobro-qr` o `cobro-point` y se mata. Con el proceso muerto, el SQL muestra la venta `EsperandoPago` (no `EnCurso`: `ventaParaCobrar`, `pos/servicio/cobro_parcial.go:207`), un intento abierto y 0 `PAGO`. Al rearrancar, **antes** de terminar la venta:
  1. `cobrar` en efectivo mientras el intento sigue abierto se rechaza (`ErrCobroEnCurso`) sin crear nada.
  2. Se espera, con tope, a que el seguidor resuelva el intento viejo. El falso nuevo no conoce la orden y la da vencida o cancelada. El intento queda en un estado final de 7.4, sin `PAGO`, y no queda ningún intento abierto por venta ni por cuenta.
  3. Recién entonces se abre un intento nuevo, que lleva clave y `external_reference` distintas (CP-36). Se cancela y la venta se termina en efectivo: queda 1 venta confirmada, 1 `PAGO` y 1 `VentaConfirmada`.
- **(b′) Aprobado durante la caída** (`TestFallas_AprobadoDuranteLaCaida/{QR,Point}`, en el mismo proceso: entre procesos no se puede, porque el falso pierde la orden). `TestCobroQR_Reinicio_RNF08/"pagado mientras estaba apagado"` solo afirma `quieroEstados(v.ID, "Confirmada/Aprobado")` (`cobro_qr_test.go:555-563`): no cuenta `PAGO` ni prueba el efectivo. `TestCobroPoint_TimeoutRecuperable_CP22` cuenta 1 `PAGO` (`cobro_point_test.go:545`), pero sin reinicio. La prueba nueva usa `nuevoEntornoQR`/`nuevoEntornoPoint` y `reiniciar()`:
  - el MP falso queda en `processed` con el POS «caído»;
  - antes de `seguir()`, `CobrarTicket` en efectivo → `ErrCobroEnCurso`, con 0 `PAGO`;
  - `seguir()` → `Confirmada/Aprobado`, **exactamente 1** `PAGO` con `id_externo`, 1 `VentaConfirmada` y, en Point, 1 `AJUSTE` como en CP-22;
  - un segundo `seguir()` y un `CobrarTicket` posterior (→ `ErrTicketVacioCobro`) no agregan nada.
- **(c) Outbox entregando** (`TestFallas_Kill9_OutboxEntregando`): `POS_IMPRESORA` apunta a una FIFO del `t.TempDir()` (el adaptador `usblp` acepta FIFO; nunca se usa el dispositivo real). El test es el lector de la FIFO. Para dejar la impresión `EN_PROCESO` de forma determinista, llena el buffer de la tubería sin leerlo. Mata con el evento `EN_PROCESO` (lo confirma por SQL), vacía la FIFO, rearranca y lee hasta que el outbox queda resuelto.

**2. Qué se verifica después de cada corte** (`verificarInvariantes`). Se apunta a los duplicados que **la base sí permite**. Los que ya impide un índice único (`pago_id_externo`, `pago_cupon_manual`, `pago_intento_cobro`, `pago_clave_solicitud`, `comprobante_fiscal_pago`/`_numero`/`_c_venta`) no se vuelven a probar con `GROUP BY`. Por cada venta `Confirmada` se exige `count = 1`, no `≤ 1`:
- **exactamente 1** evento `VentaConfirmada` (`json_extract(payload_json,'$.venta_id')`; el outbox no tiene índice por venta, `migrations/0001_inicial.sql`);
- **a lo sumo 1** `VentaFacturacionPedida` por venta, y exactamente 1 si tiene un pago digital;
- con fiado, **exactamente 1** `CARGO` en `movimiento_cc` (sin índice único por venta, `0007_clientes_cc_pagos.sql:70-81`);
- **exactamente 1** fila de auditoría por cada acción que escribe la transacción del cobro (`AccionCobroDigitalManual` y `AccionFiadoSobreLimite`, `pos/servicio/cobro.go:461,498`). No hay una auditoría «de venta» en cada cobro, así que no se exige;
- cantidad de `PAGO` = cantidad de tramos del pedido que la generó, y Σ pagos = total;
- tiene ítems activos;
- cada pago digital tiene exactamente 1 comprobante (§1 a).

Además:
- ningún `PAGO`, intento, comprobante ni evento colgado de una venta no confirmada;
- a lo sumo una venta `EnCurso` por dispositivo;
- un intento aprobado tiene exactamente 1 `PAGO`, y uno final no aprobado, 0;
- después del drenaje, ningún evento queda `EN_PROCESO` y no hay `PENDIENTE` fuera de la emisión fiscal (§1 a).

**3. «Efecto una sola vez», por manejador** (sin inventar requisitos):
- **Facturación y emisión (RN-10, RN-12):** a lo sumo un comprobante por pago y por venta (tipo C); ningún número ni CAE repetido en la serie. Ojo: el WSFE falso olvida la numeración al reiniciarse, cosa que ARCA real no hace. Por eso, con subproceso solo se exigen estas invariantes estructurales y **no** que la emisión fiscal se vacíe después del corte. Que la emisión fiscal pendiente salga una sola vez después de un reinicio lo prueban, en el mismo proceso y con el falso persistente, `TestCien_CortesOutboxCeroDuplicados` (2 reinicios con huérfanos), `TestManejador_ReinicioConRespuestaPerdidaCP24` y `TestReinicio_AlMenosUnaVezEfectoUnaVez`.
- **Impresión (ADR 0018, al menos una vez con ventana corta):** cada venta confirmada antes del corte aparece al menos una vez en los bytes leídos, porque se rearranca dentro de los 120 s. Un ticket repetido solo puede ser de un evento que estaba `EN_PROCESO` al cortar. El pulso del cajón no se repite si ya había llegado algún byte; si no llegó ninguno, puede salir una vez más. No se exige «exactamente una vez», porque el ADR no lo promete.
- **Auditoría y demás efectos en la base:** van en la misma transacción que la venta, así que cada venta tiene exactamente una fila.

**4. Ventanas de corte fiscal.** El QA arma una matriz con las ventanas: evento `EN_PROCESO` sin comprobante, número reservado sin envío, envío marcado sin respuesta, CAE guardado y evento sin `PROCESADO`. Contra cada ventana anota la prueba que ya la cubre, y solo agrega en `fallas_corte_test.go` la que falte, usando el arnés de `fiscal/adaptadores/cortes`.

**5. Disco lleno (sin root).** Se arma el servicio de `pos` sobre una base en archivo y se fija `PRAGMA max_page_count` en la conexión de escritura (es una sola y no vence). Se llena hasta el tope. Se observa:
- `CobrarTicket` falla con un error que envuelve `SQLITE_FULL`;
- la venta sigue `EnCurso` con sus ítems;
- no cambian las cantidades de pagos, outbox ni auditoría;
- al subir el tope, el mismo cobro sale una vez, sin reiniciar nada.

El adaptador HTTP de caja (con `httptest`) devuelve 5xx con su mensaje genérico de siempre, sin texto de SQLite (regla de mensajes de CLAUDE.md).
- **Registro del `PAGO` por el seguidor** (QR y Point, sin ganchos: `nuevoEntornoQR`/`nuevoEntornoPoint`, con el falso en `processed`; mismo molde que el subcaso «fallo al confirmar» de `TestCobroQR_Reinicio_RNF08`, que usa un trigger). Con la base llena:
  - `seguir()` falla;
  - el intento sigue abierto (`EsperandoPago/EsperandoPago`) y `sinPagos()`;
  - `CobrarTicket` en efectivo → `ErrCobroEnCurso`.

  Al subir el tope, `seguir()` registra **1** `PAGO` y 1 `VentaConfirmada`, y un segundo `seguir()` no agrega nada.

El disco lleno del backup y del ticket queda afuera: no hay forma de llenarlos sin root ni sin agregar código de producción. `crear-backup` exige terminal (`lectorpin.go:41`) y el backup del Z escribe en `DirBackups` sin un puerto que se pueda reemplazar.

**6. Base bloqueada.** Con `run` corriendo en el mismo proceso, otra conexión del test abre `BEGIN EXCLUSIVE` sobre `pos.db`. Se observa:
- `POST cobrar` falla después de que vence `busy_timeout` (tiempo ≥ 4,5 s y tope de 15 s) con 5xx y un mensaje sin jerga;
- el `GET` del ticket sigue respondiendo, porque WAL deja leer;
- al soltar el bloqueo, reintentar ese mismo envío confirma una venta;
- **reenviar otra vez** el mismo cuerpo después del éxito: `cobrar` no tiene clave idempotente por ticket, pero el ticket ya no está abierto, así que se rechaza con `ErrTicketVacioCobro` (`pos/servicio/cobro.go:185`) y siguen 1 venta, sus `PAGO` y 1 `VentaConfirmada`;
- se cumplen todas las invariantes y el outbox se vacía.
- **Registro del `PAGO` con la base bloqueada** (en `pos/servicio/fallas_disco_test.go`, QR y Point en paralelo): con `BEGIN EXCLUSIVE` tomado, `seguir()` falla después de `busy_timeout`. El intento sigue abierto, con 0 `PAGO`, y el efectivo da `ErrCobroEnCurso`. Al soltar, 1 `PAGO`, y un segundo `seguir()` no agrega nada.

No se toca `busy_timeout`.

**7. Reloj corrido** (solo lo que ya garantizan RNF-15, ADR 0018 y ADR 0039):
- Con el reloj atrasado 2 h o adelantado 1 día en medio de ventas: cada venta se guarda con la hora UTC que dio el reloj, no se duplica nada y el outbox entrega todo cuando el reloj llega al próximo intento.
- Ticket con el reloj adelantado más de 120 s: se descarta según ADR 0018 y la venta queda intacta. Se agrega solo si no está cubierto.
- Fiscal: con el reloj atrasado respecto de la fecha del último comprobante, el falso rechaza (10016) y el comprobante sigue el camino de ADR 0039, sin número ni CAE duplicados y sin dos números en vuelo. Un salto adelante que vence el TA pide uno nuevo, sin un segundo CAE.

Si algo peor aparece (turno con cierre anterior a la apertura, por ejemplo), se anota como hallazgo y se pregunta: no se inventa una regla.

**8. Restauración** (`TestFallas_RestaurarCierreZEnCarpetaLimpia`):
1. `POS_ARCA=falso`, con el CUIT, el PV y el certificado de prueba armados igual que `jornada_starpos_test.go:471-510`, extraídos a una ayuda compartida.
2. Ventas en efectivo, fiado, Transferencia Manual con factura, cobro de cuenta y una devolución.
3. Frase cargada con `POST /api/backups/frase` (ADR 0063) y outbox vacío.
4. Cierre Z por la API, y espera hasta que exista el `.posbkp`.
5. `runRestaurarBackup` con la frase en una carpeta vacía, sin base ni clave.
6. `totalesBase` del original y del restaurado tienen que ser iguales: ventas por estado (cantidad y Σ), pagos por medio (cantidad y Σ), comprobantes por tipo y estado (cantidad y Σ) y saldo de cuenta corriente. El outbox se compara **por tipo y cantidad, sin estado**, y junto con la auditoría solo con `id ≤` el máximo del restaurado: entre el `VACUUM INTO` y la comparación, el original sigue procesando y agregando filas.
7. `run` arranca sobre la carpeta restaurada y `GET /api/salud` responde 200. Después se **espera, con tope, a que se vacíe su outbox**, y recién ahí se corren `verificarInvariantes` y una segunda comparación de `totalesBase` contra el original (ventas, pagos, comprobantes y saldo de cuenta corriente iguales, y outbox por tipo y cantidad).

**8 b. Corte entre el commit del Cierre Z y `RegistrarBackup`: es un error y se corrige** (decisión del Dueño delegado, vuelta 2). `BackupCierreZ` corre después del commit del Z, en el mismo pedido y no por el outbox (`backups/servicio/frase.go:94-123`, `main.go:377`). Si el proceso muere ahí, el Z queda cerrado sin fila en `backup` y el arranque no lo detecta. Así no hay aviso `BACKUP_NO_CREADO` (`contabilidad/dominio/salud.go:20,69`), y RN-07 y RF-75 quedan sin rastro.

- **Prueba** `TestFallas_CorteEntreZYBackup` (`// RN-07 RF-75`, en `cmd/server`):
  1. `arrancar` con frase cargada, turno y ventas por API, y `apagar`.
  2. El test cierra el Z con el servicio de contabilidad real sobre ese mismo archivo, con un `ConBackup` que hace `panic("corte")` y se recupera, igual que el corte de `TestCobroQR_Reinicio_RNF08`. Si armar ese servicio fuera del `run` resulta desproporcionado, el estado se siembra por SQL tal como lo deja el commit del Z (molde: `insertarMovimientoPendiente`, `cierre_test.go:215`), y se anota.
  3. `arrancar` otra vez.

  **Sin el arreglo falla:** 0 filas en `backup` para ese turno y ningún aviso en la ruta de salud (la que usa `salud_test.go`).
  **Con el arreglo:**
  - hay **exactamente 1** fila `backup` de ese turno, `FALLIDO` con `error = fallo_crear`;
  - salud muestra `BACKUP_NO_CREADO` (`CodigoBackupNoCreado`);
  - el Z, sus ventas y sus totales no cambian (`totalesBase` antes y después);
  - un tercer arranque no agrega nada (lo respaldan `UNIQUE(turno_id)` y `backup_sin_reemplazo`, `0033_backup_drive.sql:9,22`);
  - abrir un turno nuevo, venderle y cerrar su Z por API deja ese backup `CREADO` y saca el aviso.

  **Caso negativo:** un Z que ya tiene su fila (`CREADO` o `SIN_FRASE`) no cambia al arrancar.
- **Arreglo mínimo:** `AnotarZSinBackup(ctx)` en `backups/servicio`. Toma **solo el último** turno cerrado con Z; si no tiene fila en `backup`, llama al `RegistrarBackup` que ya existe (`servicio.go:191`) con `ruta=""` y un error de corte, y queda `FALLIDO`/`fallo_crear`. Los Z históricos sin fila no se tocan. No rehace el backup, no toca el Z ni sus totales, y no agrega migración, ruta, estado ni auditoría. Lo llama `run` después de migrar y de armar `svcBackups`, y antes de escuchar (junto a `RecuperarHuerfanos`, `main.go:525`). Si falla, se registra en el log con `Error` y el servidor arranca igual: el backup es informativo y no puede frenar la caja (offline primero). Si apareciera la necesidad de una migración, una ruta o un estado, se frena y se pregunta.
- **Tabla del arreglo** (`backups/servicio/arranque_test.go`): último Z sin fila → 1 `FALLIDO`; último Z con fila → nada; sin turnos o con el último turno abierto sin Z → nada; Z viejo sin fila y último con fila → nada; dos llamadas → 1 fila.
- **`docs/ideas.md`:** «al arrancar, rehacer el backup del Z cortado (y limpiar un `.posbkp` huérfano)». Es una función nueva y no se implementa.

No se mide el plazo de 15 min de RNF-11.

**9. Tiempo y estabilidad.** Las pruebas con subproceso usan `t.Parallel()`, cada una con su carpeta y su puerto. Estimado:
- compilación con caché caliente: ~5–10 s;
- (a): ~6 s;
- (b): ~4 s más la espera del seguidor (2 s por ciclo);
- (c): ~3 s;
- base bloqueada: ~6 s, más 2 × ~5 s del seguidor bloqueado, en paralelo;
- el resto: <3 s.

Total: ≲ 35 s de reloj. Van en `make test` sin tag. Si en F3 la medición pasa de 40 s, se pasan a `//go:build fallas` con un destino `test-fallas` que llama `make test`. Andan igual sobre `/dev/shm`, porque SIGKILL no pierde la caché de páginas del kernel. La pérdida de luz real (lo que garantiza `synchronous=FULL`) es [Persona] y queda para T-PC6-17.

- Módulos: pruebas en `cmd/server`, `pos/servicio`, `fiscal/servicio`, `contabilidad` (Z y aviso de salud, solo lectura) y `backups`. El arreglo vive en `backups/servicio`, con su consulta en `backups/adaptadores/sqlite` y la llamada en `cmd/server/main.go` (§8 b). Puertos y adaptadores: sin cambios. Datos: sin migración; se usa la tabla `backup` tal como está. Estados (7.4): ninguna transición nueva; se verifican las de venta, intento y comprobante después de cada corte. Outbox: sin eventos nuevos. Frontend: no se toca.

## Contrato de la API
**Sin cambios de API.** No se agregan ni cambian rutas, cuerpos, errores ni eventos de WebSocket. Las pruebas usan rutas que ya existen.

## Pantalla diferida (solo en modo backend)
Ninguna. No se agrega nada a `docs/tareas/FRONTEND-PENDIENTE.md`, salvo que un arreglo cambie un mensaje visible; en ese caso se anota ahí.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestFallas_Kill9_AMitadDeVenta` | integración, subproceso | RNF-14, RNF-08, RN-12, CP-30 | `cmd/server/fallas_proceso_test.go` |
| `TestFallas_Kill9_CobroAbierto/{QR,Point}` | integración, subproceso | RNF-13, RN-12, CP-22, CP-36 | idem |
| `TestFallas_AprobadoDuranteLaCaida/{QR,Point}` | integración | RNF-08, RNF-13, RN-12, CP-22 | `pos/servicio/fallas_caida_test.go` |
| `TestFallas_RegistroPago_DiscoLlenoYBloqueo/{QR,Point}` | integración | RNF-14, RN-12 | `pos/servicio/fallas_disco_test.go` |
| `TestFallas_CorteEntreZYBackup` | integración, `run` | RN-07, RF-75, CP-19 | `cmd/server/fallas_backup_z_test.go` |
| `TestAnotarZSinBackup` | tabla | RN-07, RF-75 | `backups/servicio/arranque_test.go` |
| `TestFallas_Kill9_OutboxEntregando` | integración, subproceso | RNF-08, RN-13, ADR 0018 | `cmd/server/fallas_proceso_test.go` |
| `TestFallas_DiscoLleno_SinVentaAMedias` | integración, SQLite | RNF-14 | `pos/servicio/fallas_disco_test.go` |
| `TestFallas_BaseBloqueada` | integración, `run` | RNF-14 | `cmd/server/fallas_bloqueo_test.go` |
| `TestFallas_RelojCorrido_Ventas` / `_Fiscal` | tabla | RNF-15, RN-10, CP-24 | `*/fallas_reloj_test.go` |
| `TestFallas_RestaurarCierreZEnCarpetaLimpia` | integración | RNF-11, RN-07, CP-19, CP-44 | `cmd/server/fallas_restaurar_test.go` |
| filas que falten de §4 | tabla | RN-10, RNF-13, CP-48 | `fiscal/servicio/fallas_corte_test.go` |

Cada prueba cita sus IDs en un comentario (`// RNF-14 RN-12 CP-30`). Los detalles los completa `qa-pruebas`.

**Tandas de F3.** Tanda 1: `qa-pruebas` escribe todas las pruebas y mide el tiempo. Tanda 2: por cada prueba que falla por un error real, `dev` hace el arreglo mínimo con esa prueba como evidencia. Si el arreglo cambia un contrato, un estado de 7.4 o una migración, se frena y se pregunta. Tanda 3: `make test` y `make lint`, con el tiempo anotado en `03-implementacion.md`.

## Verificación
- Comandos: `make test` y `make lint`. `make test-e2e` no hace falta, porque no se toca la caja.
- [Persona]: corte de luz real con la impresora y la UPS (T-PC6-17), fuera de `make test`.

## Decisiones
- ADR: ninguno. Propuestas al maestro: ninguna. Dependencias nuevas: ninguna; se usan `os/exec`, `syscall` y el driver que ya está.
- Carriles: no se reservan números de migración, ADR ni propuesta. Zonas calientes: ninguna (backups y `main.go` no son zona). Si un arreglo toca `pos/servicio/cobro*.go`, se toma `cobro`.
- **Riesgo: alto**. Verifica el outbox, los cobros y el fiscal, y los arreglos posibles caerían ahí.

## Revisores previstos
revisor-alcance, verificador, revisor-pruebas (riesgo alto), revisor-pagos (cobro y outbox), revisor-datos (SQL de las invariantes y la consulta y la inserción del arreglo de §8 b sobre `backup`), revisor-fiscal (§3, §4 y §7), revisor-seguridad (`cmd/server`, el entorno del subproceso sin secretos ni red, y la llamada del arreglo en `main.go`).

## Fuera de alcance
- Funciones, ganchos o variables de entorno nuevas en el binario. La única excepción es el arreglo de §8 b, que anota el error y no es una función nueva.
- Rehacer al arrancar el backup del Z cortado y limpiar `.posbkp` huérfanos (va a `docs/ideas.md`).
- Los Z históricos sin fila en `backup` (solo se mira el último).
- Disco lleno del backup y del ticket.
- Que la emisión fiscal se vacíe después de un SIGKILL entre procesos (por la limitación del falso).
- El plazo de 15 min de RNF-11.
- UPS y NUT.
- ARCA, Mercado Pago, Drive y la impresora reales.

## Riesgos
- Inestabilidad por tiempos: la mitigan las semillas fijas, invariantes que valen para cualquier punto de corte, esperas por condición con tope y la FIFO para el caso determinista.
- El WSFE falso pierde estado al reiniciarse: en (a) se exige el comprobante (que solo usa la base), pero no la emisión, y se excluye `ComprobanteEmisionPedida` del drenaje (§1 a).
- Arreglo de §8 b: podría marcar como `FALLIDO` un Z cuyo `.posbkp` sí llegó a escribirse antes del corte. Se acepta, porque el archivo sin fila no se puede verificar (sin tamaño ni sha256), y rehacerlo va a `docs/ideas.md`. Un error en la consulta del arranque nunca frena la caja: se registra y se sigue.
- Subproceso huérfano o con red: se mata en `t.Cleanup`, se afirman los modos falsos al arrancar y se usan proxies cerrados (§1).
- Que el tiempo pase el presupuesto: queda la salida con tag `fallas` (§9).
- Que la compilación compartida deje basura: `TestMain` la borra; el `sync.Once` se crea bajo `os.TempDir()`.
- Alternativas descartadas: ganchos de pánico en producción (sería una función nueva); tmpfs con `mount` (pide root); copiar la base en caliente (no es atómico); volver a ejecutar el binario de prueba (no corta el binario real).

## Cambios de la Parada 1
| # | Pedido | Dónde quedó |
| :--- | :--- | :--- |
| 1 | Duplicados que la base sí permite, `count = 1` por venta | Diseño §2 (con la evidencia de que no hay índice en outbox, `movimiento_cc` ni auditoría, y de que no hay una auditoría «de venta» en cada cobro) |
| 2 | Corte (a) con comprobantes reales | §1 (a): CUIT, PV y Transferencia o Tarjeta Manual; facturación exigida 1 por pago, emisión excluida con su motivo y cubierta en §3 |
| 3 | Aprobado durante la caída; no terminar en efectivo sin resolver el intento | §1 (b′) prueba nueva (las existentes no cuentan `PAGO` ni prueban el efectivo, con líneas citadas); §1 (b) pasos 1–3 |
| 4 | Disco lleno y bloqueo al registrar el `PAGO` del seguidor | §5 y §6, en el mismo proceso, sin ganchos; `TestFallas_RegistroPago_DiscoLlenoYBloqueo` |
| 5 | (b) sin el reloj de pared | §1 (b): `TEST-qr-vence-…` y `TEST-point-action-…` |
| 6 | Carrera en el paso 6 de §8 | §8 paso 6: outbox por tipo y cantidad, auditoría con `id ≤` máx. |
| 7 | Drenaje, invariantes y totales después de restaurar | §8 paso 7 |
| 8 | Reenvío después del éxito | §6: segundo envío → `ErrTicketVacioCobro`, nada nuevo |
| 9 | Corte entre el Z y `RegistrarBackup` | §8 b: se corrige en esta tarea (ver vuelta 2) |
| 10 | Subproceso fuera de solo-loopback | §1: `t.Cleanup` con Kill+Wait; fiscal por API y el resto por el log de arranque (no hay ruta que los exponga) |

## Cambios de la Parada 1, vuelta 2
| # | Pedido | Dónde quedó |
| :--- | :--- | :--- |
| 1 | `TestFallas_CorteEntreZYBackup` primero falla y después exige `FALLIDO`, el aviso, idempotencia, `CREADO` en el Z siguiente y el caso negativo | §8 b «Prueba» y Plan de pruebas |
| 2 | Arreglo mínimo al arrancar, solo el último Z, con `RegistrarBackup` | §8 b «Arreglo mínimo» y la tabla `TestAnotarZSinBackup` |
| 3 | Archivos de producción listados | Archivos (`backups/servicio`, `backups/adaptadores/sqlite`, `main.go`, `CHANGELOG.md`, `docs/ideas.md` solo para la idea) |
| 4 | Coherencia | Módulos, Fuera de alcance, Riesgos, fila 9, revisores (`revisor-datos` y `revisor-seguridad` para el arreglo) |
| 5 | Archivo de `Kill9_OutboxEntregando` | Plan de pruebas: `cmd/server/fallas_proceso_test.go` |
| 6 | `POS_LLM` sin log de arranque | §1: lo cubren solo el entorno y el proxy cerrado |
