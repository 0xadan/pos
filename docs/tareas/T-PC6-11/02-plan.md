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
| `backend/internal/pos/servicio/fallas_disco_test.go` | nuevo | Disco lleno simulado con `PRAGMA max_page_count` en la única conexión de escritura. |
| `backend/internal/pos/servicio/fallas_reloj_test.go` | nuevo | Reloj que se adelanta y se atrasa durante ventas y outbox, con `reloj.Falso`. |
| `backend/internal/fiscal/servicio/fallas_reloj_test.go` | nuevo | Reloj atrasado respecto del último comprobante de la serie y TA vencido por un salto adelante. |
| `backend/internal/fiscal/servicio/fallas_corte_test.go` | nuevo, solo si hace falta | Agrega solo las ventanas de corte fiscal que hoy no tienen prueba (ver Diseño §4). Si todas la tienen, no se crea. |
| `backend/cmd/server/sin_arca_real_test.go` | modif. | `TestMain` borra la carpeta del binario compartido después de `m.Run` (no usa `t.TempDir`, porque la comparten varias pruebas). |
| `backend/cmd/server/semilla_test.go` | modif. | `compilarSinTag` pasa a usar el binario compartido: así hay una sola compilación por corrida. |
| `CHANGELOG.md` | modif. | Solo si se corrige algo visible. |
| Código de producción | ninguno previsto | Solo arreglos mínimos de errores que encuentren las pruebas, cada uno con una prueba que falla antes (tanda 2). |

## Diseño
**1. Corte real (black-box).** Se compila `./cmd/server` sin tags, igual que `make build`. El subproceso recibe un entorno armado desde cero que no hereda `os.Environ`: `POS_DIR_*` dentro de `t.TempDir()`, `POS_DIRECCION=127.0.0.1:0`, `POS_IMPRESORA=falso` (o una FIFO, ver (c)) y `POS_EAN`, `POS_MP`, `POS_ARCA`, `POS_DRIVE` y `POS_LLM` en `falso`. Lleva además `HTTP_PROXY` y `HTTPS_PROXY` apuntados a `127.0.0.1:1`, como cinturón: cualquier salida externa falla. El PIN, la sesión y el turno se preparan con las ayudas que ya existen (`fijarPINPrevio`, `sembrarSesion` y `POST /api/caja/turno/apertura`). La carga va por HTTP (`clienteAPI`). El corte es `Process.Kill()`, o sea SIGKILL. No hay ganchos en producción, ni variables nuevas, ni sleeps fijos: cada espera es «hasta que se cumpla la condición, con un tope de 10 a 15 s».
- **(a) A mitad de venta** (`TestFallas_Kill9_AMitadDeVenta`, semillas fijas 1, 2 y 3): una goroutine manda en serie `escanear` + `cobrar` alternando efectivo, fiado y mixto efectivo + Transferencia Manual. El test mata el proceso después de la respuesta número k (k ∈ [3,8]) más un retardo de 0 a 20 ms, ambos sacados de la semilla, mientras el pedido siguiente está en vuelo. Primero revisa la base con el proceso muerto, después rearranca y vuelve a revisar. Además se cumple esto: cantidad de respuestas 2xx ≤ ventas confirmadas ≤ pedidos de `cobrar` enviados. Nunca se reintenta a ciegas: después del corte, el test consulta el ticket en curso por la API antes de seguir.
- **(b) Cobro abierto** (`TestFallas_Kill9_CobroAbierto`, subcasos QR y Point): cuenta con token `TEST-…` del MP falso. Se abre `POST /api/caja/ticket/cobro-qr` o `cobro-point` y se mata enseguida, antes de los 10 s en que el falso aprueba. Al rearrancar, el MP falso no recuerda la orden y la informa vencida o cancelada. Se verifica que el intento queda cerrado sin `PAGO`, que la venta sigue `EnCurso` con sus ítems y que hay a lo sumo un intento abierto por venta y por cuenta. Después, un intento nuevo lleva clave y `external_reference` distintas (CP-36) y la venta se termina en efectivo: queda 1 venta y 1 pago. El caso «se aprobó mientras el POS estaba caído» no se puede simular entre procesos con el falso. Ya lo cubren `TestCobroQR_Reinicio_RNF08` y `TestCobroPoint_TimeoutRecuperable_CP22`.
- **(c) Outbox entregando** (`TestFallas_Kill9_OutboxEntregando`): `POS_IMPRESORA` apunta a una FIFO del `t.TempDir()` (el adaptador `usblp` acepta FIFO; nunca se usa el dispositivo real). El test es el lector de la FIFO. Para dejar la impresión `EN_PROCESO` de forma determinista, llena el buffer de la tubería sin leerlo. Mata con el evento `EN_PROCESO` (lo confirma por SQL), vacía la FIFO, rearranca y lee hasta que el outbox queda resuelto.

**2. Qué se verifica después de cada corte** (`verificarInvariantes`):
- Ninguna venta `Confirmada` sin ítems, sin pagos que sumen su total, sin su evento `VentaConfirmada` o sin la auditoría que escribe la misma transacción.
- Ningún `PAGO`, intento ni comprobante colgado de una venta no confirmada.
- A lo sumo una venta `EnCurso` por dispositivo.
- Ningún duplicado (con `GROUP BY … HAVING count(*)>1`, aunque ya haya índices únicos): `pago.id_externo`, `(cuenta_cobro_id, lote, cupon)`, `pago.intento_cobro_id`, `pago.clave_solicitud`, `comprobante_fiscal.pago_id`, `(cuit, punto_venta, tipo_cbte, numero)` y `cae`.
- Un intento aprobado tiene exactamente un `PAGO`.
- Ningún evento queda `EN_PROCESO` después del arranque y el drenaje.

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

El adaptador HTTP de caja (con `httptest`) devuelve 5xx con su mensaje genérico de siempre, sin texto de SQLite (regla de mensajes de CLAUDE.md). El disco lleno del backup y del ticket queda afuera: no hay forma de llenarlos sin root ni sin agregar código de producción.

**6. Base bloqueada.** Con `run` corriendo en el mismo proceso, otra conexión del test abre `BEGIN EXCLUSIVE` sobre `pos.db`. Se observa:
- `POST cobrar` falla después de que vence `busy_timeout` (tiempo ≥ 4,5 s y tope de 15 s) con 5xx y un mensaje sin jerga;
- el `GET` del ticket sigue respondiendo, porque WAL deja leer;
- al soltar el bloqueo, reintentar ese mismo envío confirma una sola venta;
- se cumplen todas las invariantes y el outbox se vacía.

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
6. `totalesBase` del original y del restaurado tienen que ser iguales: ventas por estado (cantidad y Σ), pagos por medio (cantidad y Σ), comprobantes por tipo y estado (cantidad y Σ), saldo de cuenta corriente, outbox por tipo y estado para `id ≤` el máximo del restaurado, y cantidad de auditoría.
7. `run` arranca sobre la carpeta restaurada y `GET /api/salud` responde 200.

No se mide el plazo de 15 min de RNF-11.

**9. Tiempo y estabilidad.** Las pruebas con subproceso usan `t.Parallel()`, cada una con su carpeta y su puerto. Estimado:
- compilación con caché caliente: ~5–10 s;
- (a): ~6 s;
- (b): ~4 s;
- (c): ~3 s;
- base bloqueada: ~6 s;
- el resto: <3 s.

Total: ≲ 30 s de reloj. Van en `make test` sin tag. Si en F3 la medición pasa de 40 s, se pasan a `//go:build fallas` con un destino `test-fallas` que llama `make test`. Andan igual sobre `/dev/shm`, porque SIGKILL no pierde la caché de páginas del kernel. La pérdida de luz real (lo que garantiza `synchronous=FULL`) es [Persona] y queda para T-PC6-17.

- Módulos: solo pruebas en `cmd/server`, `pos/servicio` y `fiscal/servicio`. Puertos y adaptadores: sin cambios. Datos: sin migración. Estados (7.4): ninguna transición nueva; se verifican las de venta, intento y comprobante después de cada corte. Outbox: sin eventos nuevos. Frontend: no se toca.

## Contrato de la API
**Sin cambios de API.** No se agregan ni cambian rutas, cuerpos, errores ni eventos de WebSocket. Las pruebas usan rutas que ya existen.

## Pantalla diferida (solo en modo backend)
Ninguna. No se agrega nada a `docs/tareas/FRONTEND-PENDIENTE.md`, salvo que un arreglo cambie un mensaje visible; en ese caso se anota ahí.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestFallas_Kill9_AMitadDeVenta` | integración, subproceso | RNF-14, RNF-08, RN-12, CP-30 | `cmd/server/fallas_proceso_test.go` |
| `TestFallas_Kill9_CobroAbierto/{QR,Point}` | integración, subproceso | RNF-13, RN-12, CP-22, CP-36 | idem |
| `TestFallas_Kill9_OutboxEntregando` | integración, subproceso | RNF-08, RN-13, ADR 0018 | idem |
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
- Carriles: no se reservan números de migración, ADR ni propuesta. Zonas calientes: ninguna. Si un arreglo toca `pos/servicio/cobro*.go`, se toma `cobro`.
- **Riesgo: alto**. Verifica el outbox, los cobros y el fiscal, y los arreglos posibles caerían ahí.

## Revisores previstos
revisor-alcance, verificador, revisor-pruebas (riesgo alto), revisor-pagos (cobro y outbox), revisor-datos (SQL de las invariantes y transacciones), revisor-fiscal (§3, §4 y §7), revisor-seguridad (`cmd/server` y el entorno del subproceso, sin secretos ni red).

## Fuera de alcance
- Funciones, ganchos o variables de entorno nuevas en el binario.
- Disco lleno del backup y del ticket.
- Que la emisión fiscal se vacíe después de un SIGKILL entre procesos (por la limitación del falso).
- El plazo de 15 min de RNF-11.
- UPS y NUT.
- ARCA, Mercado Pago, Drive y la impresora reales.

## Riesgos
- Inestabilidad por tiempos: la mitigan las semillas fijas, invariantes que valen para cualquier punto de corte, esperas por condición con tope y la FIFO para el caso determinista.
- El WSFE falso pierde estado al reiniciarse y podría dar falsos positivos: por eso, con subproceso solo se usan invariantes estructurales de comprobantes (§3).
- Que el tiempo pase el presupuesto: queda la salida con tag `fallas` (§9).
- Que la compilación compartida deje basura: `TestMain` la borra; el `sync.Once` se crea bajo `os.TempDir()`.
- Alternativas descartadas: ganchos de pánico en producción (sería una función nueva); tmpfs con `mount` (pide root); copiar la base en caliente (no es atómico); volver a ejecutar el binario de prueba (no corta el binario real).
