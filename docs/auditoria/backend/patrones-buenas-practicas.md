# Auditoría del backend — patrones de diseño y buenas prácticas de Go (2026-12-26)

- Base: rama `frontend/desde-cero`, commit `ecad1889`, con los cambios sin commitear del árbol.
- Alcance: `backend/` (772 archivos Go de producción, unas 140.000 líneas; 955 archivos de prueba). Criterio: skills `golang-design-patterns` y `backend-go`.
- Método: conteos con `grep` y con dos programas chicos de `go/ast` (parámetros, largo de función, interfaces, `defer` en bucles), corridos desde la carpeta temporal de la sesión; lectura de los casos; `go vet -copylocks` sobre cuatro paquetes. No se corrió ninguna suite.
- Los conteos son de código de producción (sin `_test.go`), salvo donde dice «pruebas».

## 1. Veredicto

El backend está escrito con mucho cuidado: casi todo lo que esta lista busca **no aparece**. No hay `init()`, no hay `fmt.Print`, no hay SQL armado con datos del usuario, toda salida a red tiene plazo y tope de tamaño, toda transacción pasa por un único ayudante con rollback, y el apagado es ordenado.

Hay **un solo error real** (GO-01: 88 registros salen por el logger global, que no tiene el filtro de secretos ni el formato configurado) y **uno chico** (GO-02). El resto son mejoras de mantenibilidad: el costo de hoy es que agregar o sacar una pieza obliga a tocar muchos lugares.

| Tipo | Cantidad | IDs |
| :-- | :-- | :-- |
| Error real (Medio) | 1 | GO-01 |
| Error real (Bajo) | 2 | GO-02, GO-03 |
| Mejora de mantenibilidad | 11 | GO-04 a GO-14 |

---

## 2. Errores reales

### GO-01 — 88 registros salen por el logger global, sin filtro de secretos, sin formato y sin nivel
- Gravedad: **Medio** (error real).
- Archivos: 88 llamadas a `slog.Warn/Error/Info…` del paquete en 47 archivos (61 en `servicio/`, 24 en `adaptadores/`, 2 en `cmd/server`). Ejemplos:
  - `internal/pagos/adaptadores/mercadopago/pagos.go:185`
  - `internal/fiscal/servicio/emision.go:121`
  - `internal/fiscal/adaptadores/sqlite/repositorio.go:96` (registra `err.Error()` al descifrar un certificado)
  - `internal/pagos/servicio/conexion_mp.go:72`
  - `internal/pos/servicio/cobro_qr.go:520`
- Regla que rompe: `CLAUDE.md`, Stack › Logs («`log/slog` con un filtro que nunca escribe secretos») y skill `backend-go` («envuelto con el filtro de secretos»).
- Qué pasa: `run` arma el logger bueno con `registro.Nuevo` (`cmd/server/main.go:217`) y lo envuelve con `anotadorNoArranca` (`:224`), pero **nunca llama a `slog.SetDefault`** (en producción no hay ninguna llamada; solo en pruebas). Entonces todo `slog.Warn(...)` suelto usa el logger por defecto de Go, que:
  1. no pasa por `reemplazar` (`internal/shared/registro/registro.go:70`): no redacta claves sensibles ni aplica `RedactarTexto` a los errores (32 de las 88 llamadas llevan un `"error"`);
  2. ignora `POS_LOG_FORMATO` y `POS_LOG_NIVEL`: sale como texto de `log` mezclado con las líneas JSON, con hora local en vez de UTC;
  3. no pasa por `anotadorNoArranca`.
  El propio código lo sabe: `internal/compras_ia/adaptadores/gemini/gemini.go:48-51` dice que no hay que «caer en `slog.Default()`, que no filtra».
- Cómo se comprobó: lectura (cadena arriba) más una corrida de un programa mínimo en la carpeta temporal con un logger JSON de nivel `warn` inyectado y llamadas globales. Salida:
  ```
  {"time":"…-03:00","level":"WARN","msg":"inyectado","x":1}
  2026/12/26 15:08:17 INFO global info: sale aunque el nivel configurado sea warn token=abc123
  2026/12/26 15:08:17 WARN global cuenta_id=3
  ```
- Por qué podría ser falso: se buscó `SetDefault` en todo `backend/` (solo pruebas). **No encontré ningún secreto que hoy salga por esas 88 llamadas** (los adaptadores evitan registrar el detalle del error de red); lo roto es la red de seguridad, no un secreto ya expuesto.
- Arreglo sugerido: una línea, `slog.SetDefault(logger)` después de `main.go:224` (y restaurarlo en las pruebas de `run`). Mejor a mediano plazo: inyectar el logger en servicios y adaptadores como ya hacen 168 llamadas, y prohibir el global con una prueba de `grep`.
- Esfuerzo: **S** (la línea) / M (inyectar). Riesgo: bajo; cambia el formato de esas líneas en el journal.

### GO-02 — Errores de la base reconocidos por el texto del mensaje (22 lugares)
- Gravedad: **Bajo** (error real en potencia; hoy funciona).
- Cantidad: 22 `strings.Contains` sobre el texto del error en 12 archivos de `adaptadores/sqlite`; 14 buscan `"UNIQUE constraint failed"` y 8 el texto de un `RAISE` de un trigger. Ejemplos:
  - `internal/fiscal/adaptadores/sqlite/comprobantes.go:91` — **cualquier** UNIQUE de `comprobante_fiscal` se informa como `ErrSerieOcupada`, sin mirar qué índice fue.
  - `internal/fiscal/adaptadores/sqlite/tope.go:41` y `:55`
  - `internal/catalogo/adaptadores/sqlite/repositorio.go:60-80` (`traducirUnico`)
  - `internal/contabilidad/adaptadores/sqlite/clientes.go:279` («saldo distinto de cero», texto de un trigger)
  - `internal/pagos/adaptadores/sqlite/repositorio.go:165` («cuentas activas»)
- Qué pasa: si una migración nueva cambia el texto de un `RAISE`, o suma otro índice único a la tabla, el adaptador devuelve un error de dominio equivocado o un 500, y ninguna prueba de compilación lo avisa. Además cada módulo repite su propia función.
- Cómo se comprobó: lectura. `shared/db/danada.go:19` ya usa la forma correcta (`errors.AsType[*sqlite.Error]` y el código), así que el patrón bueno existe en el repo.
- Forma idiomática: un ayudante en `shared/db` (`EsUnico(err, "tabla.columna")`, `EsAbort(err, "texto")`) que mire `sqlite.Error.Code()` (`SQLITE_CONSTRAINT_UNIQUE`, `SQLITE_CONSTRAINT_TRIGGER`) y recién después el nombre; los textos de `RAISE` como constantes compartidas con una prueba que los busque en las migraciones.
- Esfuerzo: **M**. Riesgo: bajo (hay pruebas por cada traducción).

### GO-03 — Lecturas con error descartado que dejan un aviso sin mandar
- Gravedad: **Bajo**.
- Cantidad: 73 `_ = f(...)` y 20 `_, _ =`. Casi todos son correctos (cierres, `Publicar` por WebSocket, `rand.Read`). Los que importan:
  - `internal/pos/servicio/poller_qr.go:529` — `manualAvisado` ya quedó en `true` (`:522`) y si la lectura falla el aviso del cruce de los 60 s (RF-77) no se manda ni se reintenta en la vuelta siguiente.
  - `internal/pos/servicio/cobro_point.go:430` — no guardar el `OrdenID` recién descubierto se descarta en silencio.
  - `internal/fiscal/servicio/contingencia.go:223`, `:240`, `:363` y `internal/pos/adaptadores/sqlite/informe_control.go:64` — `json.Unmarshal` de un payload propio sin mirar el error: uno dañado se lee como ceros.
  - `internal/contabilidad/servicio/turno.go:99` — correcto, pero el error se pierde sin registro en ese punto (lo registra quien lo implementa).
- Cómo se comprobó: lectura; no armé una prueba que falle (por eso Bajo).
- Arreglo: registrar con `Warn` y, en el poller, marcar `manualAvisado` solo si la lectura salió bien.
- Esfuerzo: **S**. Riesgo: bajo.

---

## 3. Mejoras de mantenibilidad

### GO-04 — Servicios armados con ~100 «setters» y puertos opcionales que se apagan en silencio
- Cantidad: 99 métodos `Con…/Fijar…` sobre `*Servicio` (contabilidad 28, catalogo 23, pos 19, pagos 14, ofertas 9, fiscal 5, backups 1); 63 llamadas en `cmd/server` (61 en `main.go`); 176 guardas `if s.<puerto> == nil` en los servicios (pos 64, contabilidad 42, pagos 21, ofertas 20, catalogo 15, fiscal 14).
- Ejemplos: `internal/pos/servicio/servicio.go:495` (`NuevoCompleto`, 14 parámetros posicionales, dos `bool` y dos `string` seguidos); `:489` (`NuevoConClientes` le pasa `nil, nil, nil`); `internal/pos/servicio/stock.go:25` y `:33` (sin puerto, la venta no descuenta stock y no avisa); `cmd/server/configuracion.go:33` (13 parámetros); `cmd/server/llmclave.go:54` (12).
- Por qué importa: olvidarse un `.ConStock()` en `main.go` no rompe nada al compilar ni al arrancar: la función queda apagada. Es el «valor cero peligroso» de la lista. Para sacar un módulo hay que recorrer 60 líneas de cableado.
- Forma idiomática: un `struct` de dependencias por servicio (`servicio.Deps{…}`, como ya hace `compras_ia` con `s.d`) validado en `Nuevo`, que devuelva error si falta un puerto obligatorio; los opcionales de verdad, con un adaptador «nulo» explícito en vez de `nil`. Las pruebas usan un `depsDePrueba()`.
- Esfuerzo: **L** (por módulo, M). Riesgo: medio (toca todo el armado; hacerlo de a un módulo).

### GO-05 — Interfaces `Repositorio` gigantes
- Cantidad: 9 interfaces con 15 métodos o más. `internal/catalogo/servicio/servicio.go:139` (**159**), `internal/contabilidad/servicio/servicio.go:82` (97), `internal/pagos/servicio/servicio.go:47` (75), `internal/pos/servicio/servicio.go:317` (50), `internal/pos/servicio/cobro_qr.go:82` (`PagosQR`, 32).
- Por qué importa: cualquier falso o doble de prueba tiene que implementar todo; un método nuevo obliga a tocar interfaz, adaptador y falsos. Están bien ubicadas (del lado del que consume), el problema es solo el tamaño.
- Forma idiomática: partirlas por caso de uso (`RepoProductos`, `RepoCompras`, `RepoEtiquetas`…) y que el `Servicio` reciba varias chicas; el adaptador sqlite ya está separado en 24 archivos por tema, así que el corte está hecho del otro lado. `ofertas` ya lo hace (`RepositorioDisenos`, `RepositorioCartel`, `RepositorioPublicacion`).
- Esfuerzo: **M** por módulo. Riesgo: bajo (solo tipos).

### GO-06 — El mismo tipo `Error`, `estadoDe` y `responderFallo` copiados en cada módulo
- Cantidad: 6 `type Error struct{Codigo, Mensaje}` idénticos (`pos`, `catalogo`, `contabilidad`, `pagos`, `fiscal`, `ofertas`, en `dominio/errores.go`), 5 `estadoDe`, 5 `DatosInvalidos`, 3 `traducirError` entre módulos y unos 12 traductores de error a HTTP; el texto «Algo falló. Probá de nuevo.» está escrito 15 veces.
- Ejemplos: `internal/pos/dominio/errores.go:14`, `internal/fiscal/dominio/errores.go:6`, `internal/pos/adaptadores/http/rutas.go:110` y `:126`, `internal/pagos/adaptadores/http/rutas.go:69` y `:82`, `internal/pos/adaptadores/pagos/adaptador.go:32`.
- Por qué importa: cada módulo decide por su cuenta qué código es 400, 403, 404 o 409; un código nuevo que nadie mapea cae en 409 por defecto (`default: return http.StatusConflict` en pos, pagos, fiscal y ofertas). Cruzar un error de un módulo a otro exige un adaptador que lo copie campo a campo.
- Forma idiomática: un `shared/errores` (o `shared/dominio`) con `Error{Codigo, Mensaje, Clase}` donde `Clase` (Invalido, NoExiste, SinPermiso, Conflicto) fija el estado HTTP, y un único `servidor.ResponderFallo(w, r, logger, err)` con ganchos para los casos con datos extra (`CuponRepetido`, `TicketEnCurso`).
- Esfuerzo: **M**. Riesgo: bajo-medio (los códigos y estados tienen que quedar idénticos; hay pruebas HTTP).

### GO-07 — Ayudas de prueba repetidas; solo `fiscal` tiene paquete común
- Cantidad (pruebas): `db.Abrir` a mano 147 veces en 100 archivos; `func nuevoEntorno` 16 veces y 28 variantes `nuevoEntornoXxx`; `slog.New(…)` 59 veces en 52 archivos; `func itoa` 10; `func ids` 10; `conCaja` 8; `INSERT INTO venta` 59 en 37 archivos, `cuenta_cobro` 47/26, `producto` 34/21, turno 33/23, `usuario` 28/22. Paquetes comunes que existen: `internal/fiscal/fiscaltest` (usado por 66 archivos), `fiscal/certprueba`, `shared/pdf/pdfprueba`.
- Ejemplos: `internal/pos/servicio/ticket_test.go`, `internal/contabilidad/servicio/ayudas_test.go`, `internal/catalogo/servicio/ayudas_test.go`, `internal/ofertas/servicio/ofertas_test.go`, `internal/shared/outbox/outbox_test.go`.
- Por qué importa: una migración que agrega una columna `NOT NULL` a `venta` o `producto` rompe decenas de `INSERT` de prueba escritos a mano.
- Forma idiomática: un `internal/shared/postest` con `Base(t)` (base migrada en temporal), `Logger(t)`, y sembradores (`Usuario`, `Turno`, `Producto`, `CuentaCobro`, `Venta`), sobre el que se apoye `fiscaltest`.
- Además: 10 archivos de prueba usan `time.Sleep` (el skill `backend-go` lo prohíbe para sincronizar): `internal/shared/outbox/carriles_test.go`, `internal/fiscal/servicio/emision_plazo_test.go`, `internal/pos/servicio/serie_qr_test.go`, `internal/backups/servicio/conexion_test.go`, `cmd/server/fallas_proceso_test.go` y otros 5. No revisé si alguno es legítimo.
- Esfuerzo: **M-L** (se puede hacer gradual). Riesgo: bajo.

### GO-08 — `main.go`: una función `run` de 676 líneas
- Cantidad: `cmd/server/main.go` 1.089 líneas; `run` (`:204`) 676; `cmd/server` suma 33 archivos y 6.775 líneas de `package main`, con 16 consultas SQL directas.
- Forma idiomática: una función `armar(cfg) (*aplicacion, error)` por módulo que devuelva servicio y rutas, y un tipo `aplicacion` con `Arrancar/Parar` que tenga la lista de «parables» en orden. Eso además evitaría el problema de orden de parada que ya informó el otro agente (ver «Para otros»).
- Esfuerzo: **M**. Riesgo: medio (orden de arranque; está cubierto por pruebas de `cmd/server`).

### GO-09 — Funciones y archivos enormes
- Cantidad: 16 funciones de 150 líneas o más, 102 de 80 o más; 31 archivos de más de 600 líneas.
- Las peores: `internal/catalogo/dominio/importador.go:683` `PlanificarImportacion` (**920 líneas**), `internal/pos/servicio/cobro.go:158` `CobrarTicket` (405), `internal/contabilidad/servicio/clientes.go:386` `cobrarEnTx` (322), `internal/pos/servicio/devolucion.go:174` `RegistrarDevolucion` (269), `cmd/server/actualizacion.go:30` (239).
- Por qué importa: son justo las de plata (cobro, cobro de cuenta, devolución). Cuesta revisarlas y probar un paso solo.
- Forma idiomática: partir en pasos con nombre (validar → calcular → escribir → publicar) que reciban y devuelvan un `struct` de trabajo; sin cambiar el comportamiento.
- Esfuerzo: **L**. Riesgo: **alto** si se hace sin red; conviene solo cuando haya que tocarlas.

### GO-10 — Firmas largas y banderas `bool` en cadena
- Cantidad: 24 funciones con 8 parámetros o más; 10 con 2 o más `bool`.
- Ejemplos: `internal/pos/dominio/rentabilidad.go:338` `linea` (12 parámetros, 3 `bool`), `internal/pagos/servicio/intentos.go:84` `crearIntento` (9), `internal/fiscal/adaptadores/sqlite/comprobantes.go:109` `MarcarFacturada` (8), `internal/contabilidad/adaptadores/sqlite/cierres.go:221` `CerrarTurno` (8), `internal/fiscal/dominio/wsfe.go:101` `NuevaNotaCreditoC` (8).
- Forma idiomática: un `struct` de pedido (`DatosCAE{…}`, `PedidoIntento{…}`); los `bool` como campos con nombre o un tipo propio.
- Esfuerzo: **S** cada una. Riesgo: bajo (el compilador acompaña).

### GO-11 — Ayudas chicas duplicadas entre paquetes
- Cantidad: `soloDigitos` 7 copias, `recortar` 5, `entero` 4, `textoNulo` 3, `exigirUnaFila` 3 (con tres firmas distintas), `boolInt` 2, lectura del `{id}` de la ruta 4 ayudas distintas (`idDe` ×2, `leerID`, `idDeRuta`) más 41 `strconv.ParseInt(r.PathValue(…))` sueltos; escritura atómica de archivo reimplementada 5 veces fuera de `shared/archivo`, que solo tiene 2 usos.
- Ejemplos: `internal/pos/dominio/ticket.go:40`, `internal/fiscal/dominio/receptor.go:68`, `internal/catalogo/dominio/producto.go:204`; `internal/pos/adaptadores/sqlite/repositorio.go:54` y `:356`; `internal/catalogo/adaptadores/fotos/disco.go:81`, `internal/compras_ia/adaptadores/boletas/disco.go:87`, `internal/catalogo/adaptadores/balanza/archivo.go:57`.
- Forma idiomática: `shared/texto` (`SoloDigitos`), `shared/db` (`TextoNulo`, `Opcional[T]`, `ExigirUnaFila`), `servidor.IDDeRuta(w, r, "id")`, y usar `archivo.EscribirAtomico`.
- Esfuerzo: **S-M**. Riesgo: bajo.

### GO-12 — Listados SQL: el mismo bucle 177 veces, 9 sin `defer`
- Cantidad: 177 `QueryContext` con su `for filas.Next() { Scan }`; 162 con `defer Close`, **9 cierran a mano** en cada salida: `internal/contabilidad/adaptadores/sqlite/clientes.go:661` y `:684`, `cierres.go:79` y `:112`, `internal/ofertas/adaptadores/sqlite/repositorio.go:214`, `internal/compras_ia/adaptadores/sqlite/asistente.go:195`, `internal/pos/adaptadores/sqlite/repositorio.go:214`, `internal/fiscal/servicio/nota_credito.go:167`, `internal/fiscal/servicio/facturacion.go:195`. Hoy no pierden nada (revisé las ramas), pero una rama nueva sin `Close` deja tomada una de las 4 conexiones de lectura.
- Forma idiomática (genéricos): `db.Listar[T](ctx, q, sql, args, func(scan func(...any) error) (T, error))`, o un iterador `iter.Seq2[T, error]` para los informes grandes. Hoy hay 13 funciones genéricas y **ningún** iterador en el backend.
- Esfuerzo: **M** (gradual). Riesgo: bajo.

### GO-13 — SQL fuera de los adaptadores y lecturas sin instantánea
- Cantidad: 23 consultas escritas dentro de `fiscal/servicio` (`facturacion.go` 9, `condiciones.go` 5, `rubros.go` 3, `homologacion.go` 3, `facturacion_cobro.go` 2, `nota_credito.go` 1) y 16 en `cmd/server`; ningún otro módulo tiene SQL en `servicio/` ni en `dominio/`. Además `Lector()` se usa directo 189 veces (lectura suelta, fuera de `EnLectura`), contra 191 `EnLectura`.
- Ejemplos: `internal/fiscal/servicio/facturacion.go:195`, `internal/fiscal/servicio/condiciones.go:113`, `cmd/server/restaurarbackup_fiscal.go:112`.
- Forma idiomática: mover esas consultas al repositorio de `fiscal`; para `Lector()`, dejarlo solo para lecturas de una sola consulta y documentarlo en `shared/db`.
- Esfuerzo: **M**. Riesgo: bajo.

### GO-14 — Goroutines de fondo sin `recover`; `context.Background()` en caminos de pedido
- Cantidad: 17 `go` en producción; solo el outbox (`internal/shared/outbox/outbox.go:386`, `:397`) y el pedido de TA (`internal/fiscal/servicio/ta.go:163`) atajan un pánico. Sin `recover`: los tres pollers de `cmd/server/main.go:1010`, `:1034`, `:1055`, `internal/pos/servicio/poller_qr.go:283`, `internal/contabilidad/servicio/cobro_integrado.go:1197`, `internal/catalogo/servicio/ean.go:116`, `internal/catalogo/servicio/fotos_internet.go:368`, `internal/backups/servicio/conexion.go:108`, `internal/fiscal/servicio/condiciones.go:91`. Un pánico ahí (un `nil` de GO-04, por ejemplo) tira abajo todo el proceso en medio de una venta; `net/http` sí ataja los de los handlers.
- `context.Background()`: 9 usos; 5 están en medio de un pedido: `internal/pos/servicio/cobro_qr.go:518`, `internal/pos/servicio/visor.go:126`, `internal/catalogo/dominio/foto.go:69` e `internal/compras_ia/dominio/foto.go:36` (esperan el semáforo de imágenes sin poder cancelarse), `cmd/server/balanza.go:150`. Los 73 `context.WithoutCancel` están comentados y son deliberados (no cortar un cobro o un guardado a mitad).
- Forma idiomática: un `shared/fondo.Ir(logger, nombre, func())` que ataje, registre y siga; pasar `ctx` a `datosCandidata`, `publicarCobroVisor` y a las dos validaciones de foto.
- Esfuerzo: **S-M**. Riesgo: bajo.

---

## 4. Revisado y bien

| Punto de la lista | Resultado |
| :-- | :-- |
| `init()` | 0. |
| Variables de paquete mutables | 214 `var` de paquete: errores, tablas fijas, `regexp` compiladas una vez y 75 comprobaciones `var _ Interfaz = …`. Mutable de verdad solo `imagen.semaforo` (un canal, a propósito) y `cifrado.uidProceso` (costura de prueba). |
| `panic` donde va error | 4, los cuatro por invariantes de programa (`outbox.go:170`, `cifrado/clave.go:181`, `web/web.go:27`, `wsaa/cms.go:46`). |
| `fmt.Print` / `log.Print` | 0. `os.Exit` solo en `main` (2). |
| `%w` y `errors.Is/As` | 1.181 `%w`; 588 `errors.Is/As` y 75 `errors.AsType`; solo 4 comparaciones con `==` (`modelos_etiqueta.go:82`, `:156`, `agenda.go:168`, `importador.go:1040`) y 4 `Errorf` con `%v` en vez de `%w` (`ofertas/…/repositorio.go:366`, `publicacion.go:43`, `catalogo/…/etiquetas.go:171`, `cmd/server/homologacion.go:356`). |
| Mensajes al usuario mezclados con detalle interno | Bien: el detalle va al log y al cliente «Algo falló». Solo `shared/auditoria/http.go:69` y `:109` devuelven `err.Error()` (errores de validación propios). |
| Timeouts de red | Todos los clientes tienen plazo (`http.Client.Timeout` o `context.WithTimeout`): Mercado Pago, WSAA, WSFE, Gemini, Drive, Open Food Facts, Precios Claros, supermercados. Sin redirecciones donde va un token. |
| Tope de respuesta y `Body.Close` | 13 `Do`, 13 `Body.Close`; todas las lecturas con `io.LimitReader`. |
| Servidor HTTP | `ReadHeaderTimeout`, `ReadTimeout`, `IdleTimeout` puestos (`shared/servidor/servidor.go:43`). Sin `WriteTimeout` (ver sospechas). |
| Cuerpo de los pedidos | `servidor.LeerJSON` (137 usos): `MaxBytesReader` de 64 KiB, `DisallowUnknownFields` y un solo valor. Las subidas de archivo tienen su propio tope y devuelven 413. |
| Middleware | Una sola cadena en `main.go:788` (origen → sesión → visor → permisos → mux). No se repite a mano en los handlers. |
| SQL concatenado | 0 `Sprintf` con SQL de datos; las 70 concatenaciones son listas de columnas constantes, marcadores `?,?,?` o nombres de una tabla cerrada (`usuarios/permisos.go:90`). |
| Transacciones | Un solo `BeginTx` de escritura y uno de lectura, en `shared/db/transaccion.go`, con rollback también ante pánico. 277 `EnTransaccion`, 191 `EnLectura`. El escritor se usa fuera de transacción 2 veces (`sesion/servicio.go:204`, `compras_ia/servicio/servicio.go:57`), una sentencia cada una. |
| `rows.Close` | 177 consultas, ninguna sin cerrar (5 lo delegan en `leerEventos`/`leerListaPanel`). |
| `defer` en bucles | 0 (medido con `go/ast`). |
| Tickers y timers | 11 creados, todos con `Stop`. |
| Goroutines con dueño | Las 17 tienen cierre: `WaitGroup` o canal `fin` y función de parada. Apagado ordenado en `main.go:857-879`. |
| `sync.Mutex` copiados | `go vet -copylocks` limpio en `pos/servicio`, `pagos/servicio`, `contabilidad/servicio`, `shared/tiemporeal`. |
| Mapas compartidos | Los de `poller_qr.go`, `pagos/servicio`, `tiemporeal/difusor.go` y `backups/servicio` van con su candado; los cambios en caliente (`FijarBalanza`) también. |
| Interfaces del lado del que consume | Sí: los puertos están en `servicio/` del módulo que los usa. |
| `any` / `interface{}` | Sin abuso: JSON, argumentos de SQL y el asistente de IA. 243 `map[string]any{…}` (105 como respuesta HTTP): funciona, pero un `struct` daría contrato; lo dejo como nota. |
| Reloj | `time.Now()` 32 veces, casi todas en `cmd/server`, Drive y diagnóstico; los servicios usan el puerto `Reloj`. |
| Archivos temporales | 16 `CreateTemp/MkdirTemp`, todos dentro de la carpeta de datos y con limpieza. |

## 5. Sospechas sin comprobar

- **Sin `WriteTimeout` en el servidor** (`shared/servidor/servidor.go:43`). Puede ser a propósito (WebSocket, asistente de 90 s, PDF). Solo escucha en `127.0.0.1`, así que el riesgo es chico.
- **`afectar` en fiscal** (`comprobantes.go:89`): si `comprobante_fiscal` tiene más de un índice único (por pago, por CAE), una violación de otro índice se informaría como «serie ocupada». No revisé los índices de la tabla.
- **`time.Sleep` en 10 pruebas**: pueden ser pruebas lentas o inestables; no las corrí.
- **Cuerpo demasiado grande en JSON**: `LeerJSON` devuelve el error de `MaxBytesReader` y casi todos los handlers responden 400 «datos inválidos» en vez de 413. Cosmético.

## 6. Para otros

- **Datos / arranque:** `pararEsperasCC` y `pararCobrosCC` (`main.go:829`, `:831`) no están en el apagado ordenado de `:869-875`; paran por `defer`, después de `cerrarBase()`. Ya está en `docs/auditoria/backend/datos-backups-arranque.md`.
- **Fiscal:** `Condiciones.Esperar()` (`fiscal/servicio/condiciones.go:97`) no se llama en el apagado; el refresco usa `context.Background()` con plazo propio y puede escribir con la base cerrándose.
- **Seguridad:** GO-01 es también de ese tema (filtro de secretos salteado).
- **Arquitectura / módulos:** GO-04, GO-05 y GO-06 son la razón por la que agregar o sacar un módulo toca muchos archivos.

## 7. No revisado

- Carreras de datos (lo cubre `make test-race`, que no corrí).
- `staticcheck` y `go vet` completos (se corren al final).
- El contenido de las pruebas más allá de contar ayudas repetidas.
- `scripts/` y `backend/migrations/`.
- Correctitud de negocio de las funciones largas de GO-09: solo las medí.
