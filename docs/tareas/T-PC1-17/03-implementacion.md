# Implementación — T-PC1-17 Impresora Epson TM-T20II y cajón

## Pruebas en rojo — tanda 1: dominio y golden (`qa-pruebas`, 2026-12-05)

### Archivos
- `backend/internal/hardware/dominio/ayudas_test.go` (N): datos de ejemplo (CP-04: $4.950, paga $5.000, vuelto $50; pesable por gramos y por importe; fiado; mixto con descuento; acentos), tabla PC858 de referencia (códec `cp858` de Python), bytes de los comandos y `volcar` (volcado legible).
- `…/dominio/pc858_test.go` (N): `TestPC858_Tabla`, `TestPC858_TablaCompleta`, `TestPC858_UnBytePorCaracter`.
- `…/dominio/escpos_test.go` (N): `TestEscpos_Comandos`, `TestEscpos_PulsoCajon`, `TestEscpos_PaginaPrueba`.
- `…/dominio/ticket_test.go` (N): `TestComponerTicket_Lineas` (CP-04 completo a 48 y 42, pesables, descripción en 2 líneas, hora de Buenos Aires, comercio incompleto, ajustes, fiado, mixto, saldo negativo, REIMPRESIÓN, columnas inválidas), `TestComponerTicket_AnchoMaximo`.
- `…/dominio/golden_test.go` (N): `TestGolden_Escpos` con flag `-actualizar`; compara `.bin`, exige que el `.txt` sea su volcado y verifica a mano líneas clave y la ausencia de pulso en los tickets.
- `…/dominio/config_test.go` (N): `TestConfigImpresora_Validacion`, `TestComercio_Validacion`.
- `backend/internal/hardware/servicio/config_test.go` (N): `TestCargarConfigImpresora`, `TestCargarComercio`.
- `config/impresora.json` (N) `{ "columnas": 48, "cajon_pin": 2 }`; `config/comercio.json` (N) con datos de ejemplo (nada real).
- `testdata/escpos/*.bin` + `*.txt` (N): `efectivo-vuelto`, `pesable`, `fiado-cliente-saldo`, `mixto-efectivo-fiado`, `acentos-enie`, `reimpresion`, `solo-pulso`. Falta `pagina-prueba` (se genera con la implementación).
- `testdata/README.md` (M): cómo regenerar y revisar.

### API que fijan las pruebas
`hardware/dominio` (puro, sin IO ni reloj):
- `type Comercio struct{ NombreFantasia, Direccion, Telefono string }` y `(Comercio) Validar() error` → `ErrComercioInvalido` con caracteres de control (C0, DEL, C1).
- `type ConfigImpresora struct{ Columnas, CajonPin int }`, `ConfigImpresoraPorDefecto()` = `{48, 2}`, `(ConfigImpresora) Validar() error` → `ErrColumnasInvalidas` (solo 42/48) o `ErrPinCajonInvalido` (solo 2/5).
- `DatosTicket{Comercio, NumeroTicket int64, FechaHora time.Time, Operador string, Items []ItemTicket, Ajustes []AjusteTicket, TotalCentavos, Pagos []PagoTicket, VueltoCentavos, Cliente *ClienteTicket, Reimpresion bool}`; `ItemTicket{Descripcion, Pesable, CantidadMilesimas, PrecioUnitarioCentavos, ImporteCentavos}`; `AjusteTicket{Descripcion, ImporteCentavos}`; `PagoTicket{Medio string, MontoCentavos, RecibidoCentavos}` (se imprime el recibido si es mayor que el monto); `ClienteTicket{Nombre, SaldoCentavos}`.
- `type Linea struct{ Texto string; Alineacion Alineacion; Negrita, DobleAlto bool }`, `AlinearIzquierda` (cero), `AlinearCentro`, `AlinearDerecha`.
- `ComponerTicket(d DatosTicket, columnas int) ([]Linea, error)`; `CodificarLineas([]Linea) []byte`; `ImpresoTicket(d, columnas) ([]byte, error)` = componer + codificar; `CodificarPC858(string) []byte`; `PulsoCajon(pin int) ([]byte, error)`; `PaginaPrueba(c Comercio, columnas int) ([]byte, error)`.

`hardware/servicio`: `CargarConfigImpresora(ruta) (dominio.ConfigImpresora, error)` y `CargarComercio(ruta) (dominio.Comercio, error)`: estrictos (campo desconocido, faltante, null, tipo erróneo o datos de más → error y valor cero); sin archivo, por defecto (`{48, 2}` y comercio vacío); una carpeta en la ruta es error. Texto vacío en el comercio es válido.

### Especificación que quedó fijada (precisa lo que el plan dejaba abierto)
- Bytes: inicio `ESC @` `ESC t 19`; estilos solo cuando cambian, en orden `ESC a n`, `ESC E n`, `GS ! 1/0`; `LF` por línea; fin `GS V 66 0` (sin `ESC d` extra: `GS V 66` ya avanza hasta el corte). Pulso `ESC p m 25 250` (pin 2 → `m=0`, pin 5 → `m=1`; 50 ms / 500 ms, pausa > 4× el pulso), sin `ESC @`.
- PC858: tabla completa de 128 valores; fuera de tabla, controles C0/C1, DEL y UTF-8 inválido → `?` (un byte por carácter). Una descripción no puede inyectar `ESC p` ni `GS V`.
- Orden del ticket: comercio (nombre centrado en negrita, dirección, `Tel. …`; el vacío no va), `REIMPRESIÓN` (centrado, negrita), separador `-`×N, `Ticket Nº 123` + fecha a la derecha, `Operador: …` (si hay), separador, ítems (descripción en hasta 2 líneas cortadas por palabra, palabra más larga que N se corta; detalle `  3 x $1.000,00` o `  0,350 kg x $8.000,00/kg` + importe tal cual a la derecha), ajustes, separador, `TOTAL` (negrita y doble alto), pagos, `Vuelto` (si > 0), `Cliente: …` y `Saldo` (si hay cliente), separador, `Documento no válido como factura` centrado. Ninguna línea pasa de N caracteres.

### Golden: cómo se generaron (no aprobados a ciegas)
Los 6 tickets y `solo-pulso` se generaron **antes de la implementación** con un oráculo independiente en Python (códec `cp858`, fuera del repo) que sigue la especificación de arriba. Se verificó que contienen las líneas que `golden_test.go` exige a mano y que el volcado Go de cada `.bin` coincide con su `.txt`. La implementación Go tiene que darlos byte por byte; `-actualizar` no debería cambiarlos (`git diff testdata/escpos` vacío salvo `pagina-prueba`). Volcado de CP-04 revisado:

```
[ESC @][ESC t 19][ESC a 1][ESC E 1]Almacén La Esquina[LF]
[ESC E 0]Av. Siempre Viva 742[LF]
Tel. 11 4444-5555[LF]
[ESC a 0]------------------------------------------------[LF]
Ticket Nº 123                   05/12/2026 14:30[LF]
Operador: Dueño[LF]
------------------------------------------------[LF]
Leche La Serenísima 1 L[LF]
  3 x $1.000,00                        $3.000,00[LF]
Galletitas Criollitas[LF]
  1 x $1.950,00                        $1.950,00[LF]
------------------------------------------------[LF]
[ESC E 1][GS ! 1]TOTAL                                  $4.950,00[LF]
[ESC E 0][GS ! 0]Efectivo                               $5.000,00[LF]
Vuelto                                    $50,00[LF]
------------------------------------------------[LF]
[ESC a 1]Documento no válido como factura[LF]
[GS V 66 0]
```

`pagina-prueba` se genera con `-actualizar` cuando exista `PaginaPrueba`; su volcado se pega acá y se revisa (la prueba ya exige encabezado, `áéíóúüñÑ¿¡º$`, regla exacta de N columnas, corte y nada de pulso).

Volcado de `pagina-prueba` (48 columnas), generado en F3 tanda 1 (`dev-backend`):

```
[ESC @][ESC t 19][ESC a 1][ESC E 1]Almacén La Esquina[LF]
[ESC E 0]Av. Siempre Viva 742[LF]
Tel. 11 4444-5555[LF]
[ESC a 0]------------------------------------------------[LF]
[ESC a 1][ESC E 1]Prueba de impresora[LF]
[ESC a 0][ESC E 0]Ancho: 48 columnas[LF]
áéíóúüñÑ¿¡º$[LF]
123456789012345678901234567890123456789012345678[LF]
------------------------------------------------[LF]
[ESC a 1]Si se lee bien, está lista.[LF]
[GS V 66 0]
```

Los otros 7 golden no cambiaron: antes de regenerar, `TestGolden_Escpos` pasaba byte por byte en los 7 y solo fallaba `pagina-prueba` por archivo faltante (`testdata/escpos/` todavía no está versionado, así que `git diff` no aplica; la prueba previa a `-actualizar` es la evidencia).

### Evidencia de rojo
| Paquete / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| `internal/hardware/dominio` (todas) | `[build failed]`: `no non-test Go files` (no existe el paquete) | ✅ |
| `internal/hardware/servicio` (todas) | `[build failed]`: `no non-test Go files` | ✅ |

Control extra con stubs temporales que devolvían valores cero (borrados después; no quedó código de producción): las pruebas compilan, `go vet` y `staticcheck` limpios, y fallan por aserción: bytes vacíos en `TestEscpos_*`/`TestPC858_*`, líneas vacías en `TestComponerTicket_*`, validaciones que no rechazan, cargadores sin error; `TestGolden_Escpos` falla por "falta la línea …" y `pagina-prueba` por "falta …pagina-prueba.bin". Ningún `.txt` dio "no es el volcado". Pasaban solo los casos "sin archivo = por defecto" (el stub devolvía el cero, igual que su propio por defecto; con la implementación quedan cubiertos por `TestConfigImpresora_Validacion`).

Otros controles: `gofmt -l` limpio; `trazabilidad.py --tarea T-PC1-17`: 3/3; `guardarrailes.py --base 3689851 --estricto`: 33 archivos, 0 errores. `make test` queda en rojo hasta implementar la tanda 1.

## Pruebas en rojo — tanda 2: integración (`qa-pruebas`, 2026-12-06)

### Archivos
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `backend/internal/pos/servicio/repartidor_test.go` (N) | `TestEventos_NombresYVentanas`, `TestRepartidor_PublicaDerivados` (efectivo, sin imprimir, fiado, fiado sin imprimir, mixto, rollback), `TestRepartidor_EventoViejo` | RF-39, RN-13, RNF-08, CP-04, HU-04 |
| `…/pos/servicio/reimpresion_test.go` (N) | `TestServicioAcciones_IncluyeTicketReimpreso`, `TestReimprimirUltimo` (sin dispositivo, sin ventas, dispositivo/cancelada, cualquier turno, modo nunca, ticket en curso intacto, auditoría en la tx) | RF-47, RN-21 |
| `…/pos/servicio/ticket_impreso_test.go` (N) | `TestDatosTicket_Venta` (CP-04 sin suprimido, pesables + ajuste, fiado con saldo fijo al reimprimir, mixto, efectivo con cliente, inexistente/EnCurso) | RF-04, 11.1 |
| `…/contabilidad/adaptadores/sqlite/clientes_test.go` (M, suma) | `TestSQLiteClientes_SaldoHastaVenta` | 11.1 |
| `…/pos/adaptadores/http/reimpresion_test.go` (N) | `TestHTTP_ReimprimirUltimo` (401/403/405, 404 `sin_ticket`, 202) | RF-47 |
| `…/hardware/servicio/manejadores_test.go` (N) | `TestManejadores_Constantes`, `TestNuevosManejadores_Valida`, `TestCajon_Ventana`, `TestTicket_Ventana`, `TestManejadores_Idempotencia`, `TestAvisos` | RF-39, RN-13, RF-47, RNF-08 |
| `…/hardware/adaptadores/usblp/impresora_test.go` (N) | `TestUsblp_Errores` (inexistente, sin permiso, FIFO sin lector, envío completo, vence sin bytes, vence a mitad, paralelo, ctx cancelado) | RNF-05 |
| `…/hardware/adaptadores/falso/impresora_test.go` (N) | `TestFake_ArchivoYFallas` | RNF-05 |
| `…/hardware/adaptadores/tiemporeal/avisador_test.go` (N) | `TestAvisador_MensajeWS` | RF-47 |
| `…/hardware/hardware_test.go` (N) | `TestEventos_IgualesEnPosYHardware`, `TestFlujo_CP04_Golden` (CP-04 con P, HU-04 sin imprimir, reimpresión, mixto) | CP-04, HU-04, RF-04, RF-39, RF-47 |
| `…/shared/config/config_test.go` (M) | `TestConfig_POSImpresora`; se suma `Impresora: config.ImpresoraPorDefecto` a las dos comparaciones de struct existentes y `POS_IMPRESORA` a "vacía = no definida" | RNF-05 |
| `backend/cmd/server/pruebaimpresora_test.go` (N) | `TestPruebaImpresora` (golden `pagina-prueba`, 42 col, `cajon` pin 2/5, args, config inválida, no encontrada, sin permiso) | RNF-05, [Persona] |
| `backend/cmd/server/sin_impresora_real_test.go` (N) | `TestSinImpresoraReal` (ayudas, ningún test nombra el dispositivo, `dev-backend` y `servidor.sh`) | CLAUDE.md |
| `backend/cmd/server/main_test.go` (M) | `entorno()` devuelve `POS_IMPRESORA=falso` si no está definida | CLAUDE.md |

### API que fijan las pruebas
`pos/dominio`: `CodigoSinTicket = "sin_ticket"`, `ErrSinTicketReimprimir = &Error{"sin_ticket", "No hay ticket para reimprimir."}` (HTTP 404).

`pos/servicio`:
- `EventoVentaConfirmada`, `EventoCajonAperturaPedida = "CajonAperturaPedida"`, `EventoTicketImpresionPedida = "TicketImpresionPedida"`, `VentanaCajon = 60s`, `VentanaTicket = 120s`.
- `VentaConfirmada` suma `confirmada_en` (UTC, = `venta.fecha_hora`).
- `NuevoRepartidor(pub PublicadorOutbox, r reloj.Reloj, log *slog.Logger) *Repartidor` (outbox.Manejador). En `Aplicar`: cajón (si `abrir_cajon`) y después ticket (si `imprimir`); `vence_en = confirmada_en + ventana`; vencido, sin `confirmada_en` o ilegible → no publica, PROCESADO.
- Payloads: cajón `{venta_id, numero_ticket, dispositivo_id, vence_en}`; ticket igual + `reimpresion` (bool explícito).
- `AccionTicketReimpreso = "TICKET_REIMPRESO"` en `Acciones()`; `ResultadoReimpresion{VentaID, NumeroTicket}`; `ReimprimirUltimo(ctx)`: última Confirmada del dispositivo, cualquier turno, auditoría (`entidad venta`, sin `autorizado_por`, detalle `{venta_id, numero_ticket}`) + evento con `vence_en = ahora + 120s` en una tx, `Despertar` después del commit.
- `TicketImpreso{VentaID, NumeroTicket, FechaHora, Operador, Items []ItemImpreso, Ajustes []AjusteImpreso, TotalCentavos, Pagos []PagoImpreso, VueltoCentavos, Cliente *ClienteImpreso}`; `ItemImpreso{Descripcion, Pesable, CantidadMilesimas, PrecioUnitarioCentavos, ImporteCentavos}`; `AjusteImpreso{Descripcion, ImporteCentavos}`; `PagoImpreso{Medio dominio.MedioPago, MontoCentavos, VueltoCentavos}`; `ClienteImpreso{Nombre, SaldoCentavos}` (solo con fiado). `DatosTicket(ctx, ventaID)` sin sesión; error si no existe o no está Confirmada.
- Puerto `Clientes` + `SaldoHastaVenta(ctx, q, clienteID, ventaID) (dinero.Centavos, bool, error)`; igual en `contabilidad/adaptadores/sqlite.Repositorio` (suma hasta el CARGO de esa venta inclusive; sin cargo → `false`).

HTTP: `POST /api/caja/ticket/reimprimir-ultimo` → `202 {"numero_ticket"}` (solo esa clave) / `404 {"error":{"codigo":"sin_ticket",…}}`.

`hardware/servicio`:
- `EventoCajonAperturaPedida`, `EventoTicketImpresionPedida` (iguales a pos), `MaxIntentosImpresora = 8`, `AvisoReintentando/AvisoDescartado/AvisoOK`, `ObjetoTicket = "ticket"`, `ObjetoCajon = "cajon"`, `ErrNoEnviado`, `ErrIncierto`.
- `Impresora{Enviar(ctx, []byte) error}`, `FuenteTicket{DatosTicket(ctx, ventaID) (dominio.DatosTicket, error)}`, `Aviso{Estado, Objeto string; NumeroTicket, DispositivoID int64; Mensaje string}`, `Avisador{Avisar(Aviso)}`.
- `Dependencias{Impresora, Fuente, Avisador, Comercio, Config, Reloj, Log}`; `NuevosManejadores(d) (*Manejadores, error)` (error con config/comercio inválidos o puertos nil); `Cajon()`, `Ticket()` → `outbox.Manejador`.
- Comportamiento: ticket = `ImpresoTicket` con `Comercio` de Dependencias y `Reimpresion` del payload; pulso = `PulsoCajon(CajonPin)`. Pulso reintenta solo con `ErrNoEnviado` (incierto o error desconocido → descarta). Ticket reintenta con cualquier error (también de la fuente). Vencido, sin `vence_en` o payload ilegible → PROCESADO sin enviar, Warn, nunca ERROR. Con las esperas del outbox: 5 intentos del pulso, 6 del ticket. Ids enviados en memoria: el mismo evento no sale dos veces. Avisos: "reintentando" en la 1.ª falla, "descartado", "ok" en el envío que sale tras una falla; mensajes de descarte: "No se imprimió el ticket Nº 123. Revisá la impresora y apretá P para reimprimir." / "No se pudo abrir el cajón. Revisá la impresora."

`hardware`: `Nuevo(servicio.Dependencias) (*Modulo, error)`, `(*Modulo) Registrar(*outbox.Outbox)` con `Politica{MaxIntentos: 8}`.

Adaptadores: `falso.NuevaImpresora(ruta)` ("" = memoria; archivo 0600 creado en el 1.er envío, agrega), `FallarProximos(errs...)`, `Envios()`, `Intentos()`; `usblp.Nueva(ruta, limite)`, `usblp.LimitePorDefecto = 5s` (errores envuelven también `fs.ErrNotExist`/`fs.ErrPermission`); `pos.NuevaFuente(*posservicio.Servicio)` (EFECTIVO → "Efectivo", FIADO → "Fiado", recibido = monto + vuelto); `tiemporeal.NuevoAvisador(*tiemporeal.Difusor)` → WS `{"tipo":"impresora","datos":{estado, objeto, numero_ticket, dispositivo_id, mensaje}}`.

`shared/config`: `Config.Impresora`, `ImpresoraPorDefecto = "/dev/epson-pos"`, `ImpresoraFalsa = "falso"`; acepta vacío, `falso` o ruta absoluta.

`cmd/server`: `subcomandoPruebaImpresora = "prueba-impresora"`, `runPruebaImpresora(ctx, getenv, lector LectorPIN, args, stdout, stderr) error` (desde la decisión del Dueño del 2026-12-06: `cajon` pide el PIN y audita `CAJON_ABIERTO`); falso → `<POS_DIR_DATOS>/impresora-falsa.bin`; mensajes "No se encontró la impresora <ruta>" y uno con "permiso"; `Uso:` con args desconocidos. `Makefile` (`dev-backend`) y `frontend/e2e/servidor.sh` fijan `POS_IMPRESORA=falso`.

### Evidencia de rojo
Sin implementación (estado actual):

| Paquete | Falla por | OK |
| :--- | :--- | :---: |
| `pos/servicio`, `shared/config`, `contabilidad/adaptadores/sqlite`, `cmd/server` | `[build failed]`: `undefined` de la API nueva (`servicio.TicketImpreso`, `ReimprimirUltimo`, `config.ImpresoraPorDefecto`, `SaldoHastaVenta`, `runPruebaImpresora`…) | ✅ |
| `hardware`, `hardware/servicio`, `hardware/adaptadores/{falso,usblp,tiemporeal}` | `[build failed]`: paquetes sin archivos no-test | ✅ |
| `pos/adaptadores/http` (compila) | `TestHTTP_ReimprimirUltimo`: `GET = 404; quiero 405`, `reimprimir = 404 page not found` (la ruta no existe) | ✅ |

Control con stubs temporales de valor cero (borrados; `config.go` restaurado con `git checkout`): todo compila, `go vet` y `staticcheck` limpios; **solo** fallan las pruebas nuevas, por aserción (`err = <nil>; quiero ErrSinTicketReimprimir`, `confirmada_en = <nil>`, `Ajustes = []`, `SaldoHastaVenta = 0, false; quiero 1840000, true`, `ImpresoraPorDefecto = ""`, `Envios = []`, `envíos = 0; quiero [solo-pulso, efectivo-vuelto]`, `NuevosManejadores no devolvió error`, `con ErrNoEnviado Manejar tiene que devolver error`, `no llegó el mensaje`, `subcomando = ""`, `la receta dev-backend no fija POS_IMPRESORA=falso`…). Algunas fallas de `manejadores_test` con el stub dicen "evento sin tipo" / "no había nada vencido" porque el stub tenía nombres vacíos y no registraba nada. Con el stub pasan, como corresponde, los casos de "no publicar nada" de `TestRepartidor_EventoViejo`. Toda la suite previa quedó verde con los cambios a `config_test.go` y a `entorno()`. El control encontró un error de la prueba (al flujo le faltaba el PIN del Dueño) y se corrigió; el número de ticket 123 ya se verifica.

`gofmt -l` limpio; `trazabilidad.py --tarea T-PC1-17`: 3/3.

## Pruebas en rojo — tanda 3: pantalla (`qa-pruebas`, 2026-12-06)

### Archivos
| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| `frontend/src/teclado/caja.test.ts` (M) | Bloque nuevo `P reimprime el último ticket (T-PC1-17)`: P/Shift+P en Escaneo, cualquier turno (abierto o sin turno), con aviso y con entrada; no en carga/error de turno, repetida, ráfaga, Ctrl/Meta/Alt ni sin mapa; Búsqueda escribe; modales no; cobro efectivo/fiado sigue `confirmar_imprimir`; G y F6 siguen `no_disponible`; reasignación. Se saca `t('p')` de "teclas todavía no disponibles" (cambio a propósito) | RF-47, RN-15, RF-27, CP-04, HU-04 |
| `frontend/src/teclado/mapa.test.ts` (M) | La aserción "Próximamente" de `reimprimir_ultimo` pasa a habilitada (cambio a propósito); `abrir_cajon` (G) y `reimprimir_cierres` (F6) siguen "Próximamente" | Ayuda `H`, RF-47 |
| `frontend/src/stores/impresora.svelte.test.ts` (N) | Cliente (ruta, POST sin cuerpo, 202, 404 `sin_ticket`, número inválido), store (`Reimprimiendo ticket Nº 123` + ok, 404 + error, sin conexión, error raro, doble P en vuelo, cerrar), `leerAvisoImpresora` (válidos e inválidos) y avisos WS (descartado ticket/cajón, reintentando, ok borra el del mismo objeto, otro dispositivo o sin dispositivo se ignora, cerrar) | RF-47, RF-39, RF-31 |
| `frontend/e2e/caja-impresora.spec.ts` (N) | CP-04 de punta a punta con el archivo de la impresora falsa (Enter: solo el pulso; P con ticket en curso: una sola reimpresión con `REIMPRESI`, `Ticket Nº N`, importes, corte; ticket en curso intacto; sin tonos de error ni tráfico externo); P sin ticket (404 simulado con `page.route`) + tono de error; p en Búsqueda escribe; aviso WS inyectado con `routeWebSocket` no bloquea (escaneo y cobro siguen), otro dispositivo no se muestra | CP-04, HU-04, RF-39, RF-47, RN-15 |
| `frontend/e2e/caja-cobro.spec.ts` (M) | Ayuda `H`: `reimprimir_ultimo` habilitada (cambio a propósito); G y F6 "Próximamente" | Ayuda `H` |
| `frontend/e2e/ayudas.ts` (M), `frontend/playwright.config.ts` (M), `frontend/e2e/servidor.sh` (M) | Infra para leer la impresora falsa (no existía): `playwright.config.ts` crea `POS_E2E_TMP` con `mkdtemp` (los workers y `servidor.sh` la heredan); `servidor.sh` la usa como carpeta temporal si viene (si no, `mktemp` como antes; la borra igual); `rutaImpresoraFalsa()` y `leerImpresoraFalsa()` en `ayudas.ts` | RF-39, RF-47 |

### API que fijan las pruebas
`frontend/src/lib/impresora.ts`:
- `RUTA_REIMPRIMIR_ULTIMO = '/api/caja/ticket/reimprimir-ultimo'`; `ResultadoReimpresion{numeroTicket}`; `ClienteImpresora{reimprimirUltimo()}`; `crearClienteImpresora(api)`: POST sin cuerpo, `numero_ticket` no entero positivo → `ErrorApi('error_interno', MENSAJE_GENERICO)`.
- `mensajeReimprimiendo(n)` = `Reimprimiendo ticket Nº ${n}`.
- `EstadoAvisoImpresora = 'reintentando'|'descartado'|'ok'`, `ObjetoImpresora = 'ticket'|'cajon'`, `AvisoImpresora{estado, objeto, numeroTicket, dispositivoId, mensaje}`; `leerAvisoImpresora(m: MensajeWS)`: `{tipo:'impresora', datos:{…}}` → aviso; otro tipo o datos inválidos (estado/objeto desconocido, mensaje vacío o no string, números no enteros, dispositivo null) → `null`, nunca tira. `numero_ticket` entero ≥ 0.

`frontend/src/stores/impresora.svelte.ts`:
- `crearEstadoImpresora(cliente, audio)`; `impresora` (instancia de la app). Estado `{enviando, mensaje: {texto, error} | null, aviso: AvisoImpresora | null}`, inicial `{false, null, null}`.
- `reimprimirUltimo(): Promise<boolean>` nunca tira: 202 → `audio.ok()` y mensaje sin error; error → `audio.error()` y el mensaje de `ErrorApi` (genérico si no es `ErrorApi`); con uno en vuelo devuelve `false` sin pedir de nuevo.
- `alMensajeWS(m, dispositivoId)`: solo `dispositivo_id === dispositivoId` (null → ignora); `reintentando`/`descartado` reemplazan el aviso; `ok` borra el aviso si es del mismo objeto. `cerrarMensaje()`, `cerrarAviso()`. El aviso no toca el mensaje de P ni `enviando`.

`frontend/src/teclado/caja.ts` y `acciones.ts`: `AccionCaja` suma `'reimprimir_ultimo'`; `ACCIONES_IMPLEMENTADAS` suma `reimprimir_ultimo` (no `abrir_cajon` ni `reimprimir_cierres`). En Escaneo, la tecla de `reimprimir_ultimo` → `'reimprimir_ultimo'` con turno `abierto` o `sin_turno` (también con aviso o entrada); `cargando`/`error` → `'ninguna'`.

Pantalla (`CajaPC.svelte`, `AvisoImpresora.svelte`, `ws` en `conexion.svelte.ts` → `impresora.alMensajeWS(m, sesion.dispositivo?.id ?? null)`): `data-testid="mensaje-reimpresion"` (`role="status"`) con el texto exacto del mensaje de P; `data-testid="aviso-impresora"` (`role="alert"`, no diálogo, no toma el foco ni cambia el modo) con el mensaje del backend.

### Evidencia de rojo
| Archivo / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| `stores/impresora.svelte.test.ts` | `Cannot find module '../lib/impresora'` | ✅ |
| `caja.test.ts` bloque T-PC1-17 (4 de 9) | `expected false to be true` (no está en `ACCIONES_IMPLEMENTADAS`), `expected 'no_disponible' / 'ninguna' to be 'reimprimir_ultimo'`; los 5 restantes (los "no") pasan, como corresponde | ✅ |
| `mapa.test.ts` P habilitada | `toMatchObject` recibe `disponible: false, nota: 'Próximamente'` | ✅ |
| `caja-impresora.spec.ts` CP-04 | Pasa hasta el pulso en el archivo (backend e infra andan); falla en `mensaje-reimpresion`: `element(s) not found` | ✅ |
| `caja-impresora.spec.ts` P sin ticket | `mensaje-reimpresion`: `element(s) not found` | ✅ |
| `caja-impresora.spec.ts` aviso | `aviso-impresora`: `element(s) not found` | ✅ |
| `caja-cobro.spec.ts` F11/ayuda H | `Received string: "PReimprimir último ticketPróximamente"` | ✅ |

Resto de `caja.test.ts` y `mapa.test.ts` en verde (186 pasan). `eslint` limpio en los archivos tocados; `bash -n servidor.sh` ok. `svelte-check` va a fallar por el módulo que falta hasta implementar.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | F3 tanda 1 (`qa-pruebas`): pruebas de dominio, cargadores, golden y `config/*.json` | `hardware/dominio` y `hardware/servicio` no compilan (falta el paquete); con stubs, fallan por aserción |
| 2 | F3 tanda 1 (`dev-backend`): `hardware/dominio/{config,pc858,escpos,ticket}.go` y `hardware/servicio/config.go` (RF-04, RF-39, RF-47, 11.1, RNF-05) | 13 pruebas (108 con subpruebas) en verde; los 7 golden previos dan byte por byte; `pagina-prueba` generado con `-actualizar` y revisado arriba; `make test` y `make lint` en verde; sin cambios en pruebas ni golden existentes |
| 3 | F3 tanda 2 (`qa-pruebas`): pruebas de integración (repartidor, reimpresión, datos del ticket, saldo, HTTP, manejadores, usblp, falso, avisador, flujo CP-04, config, subcomando, sin impresora real) | No compilan por la API nueva; con stubs, solo las nuevas fallan y por aserción |
| 4 | F3 tanda 2 (`dev-backend`): `pos/servicio/{eventos,repartidor,reimpresion,ticket_impreso}.go`, `confirmada_en` en `cobro.go`, puertos en `servicio.go`; `pos/adaptadores/sqlite/ticket_impreso.go` (`UltimaConfirmada`, `VentaParaTicket`), `SaldoHastaVenta` en los adaptadores `contabilidad` y `falso`; `pos/dominio` `ErrSinTicketReimprimir`; HTTP `reimpresion.go` + ruta (404 para `sin_ticket`); `contabilidad` `SaldoHastaVenta` (sqlite, puerto y `SaldoHastaVentaEn`); `hardware/servicio/{puertos,manejadores}.go`, `hardware/hardware.go`, adaptadores `usblp` (con `drenaje_linux.go`/`drenaje_otros.go`), `falso`, `pos`, `tiemporeal`; `shared/config` `POS_IMPRESORA`; `cmd/server/{main,pruebaimpresora}.go`; `Makefile` y `frontend/e2e/servidor.sh` con `POS_IMPRESORA=falso` (RF-04, RF-39, RF-47, RN-13, RN-21, RNF-05, RNF-08, CP-04) | Las 22 pruebas nuevas o modificadas de la tanda en verde (también con `-race -count=3` en `hardware/...` y `pos/servicio`); `make test` (Go + 1053 Vitest + medir-ram) y `make lint` en verde; guardarraíles 0 errores; trazabilidad 3/3. Sin cambios en pruebas, golden, migraciones ni `go.mod` |
| 5 | F3 tanda 3 (`qa-pruebas`): Vitest de `P` (caja, mapa), store de impresora; Playwright CP-04 con la impresora falsa, P sin ticket, aviso que no bloquea, ayuda `H`; infra `POS_E2E_TMP` | Fallan por la pantalla que falta (módulo inexistente, acción no implementada, `element(s) not found`) |
| 6 | F3 tanda 3 (`dev-frontend`): `lib/impresora.ts` (cliente, `mensajeReimprimiendo`, `leerAvisoImpresora`), `stores/impresora.svelte.ts`, `components/AvisoImpresora.svelte`, `reimprimir_ultimo` en `teclado/caja.ts` y `acciones.ts` (G y F6 siguen deshabilitadas), `CajaPC.svelte` (P → POST, `mensaje-reimpresion`, `aviso-impresora`), `stores/conexion.svelte.ts` (`alMensaje` → `impresora.alMensajeWS`) (RF-47, RF-39, RF-31, RN-15, CP-04) | Vitest 1084/1085: falla solo `caja.test.ts:405` (lista exacta de T-PC1-16 sin `reimprimir_ultimo`, contradice `:1113`; no se tocó, la corrige `qa-pruebas`); Go en verde; `make lint` en verde. `make test-e2e`: 82 pasan, falla `caja-impresora.spec.ts:207` (`toBe(errores0 + 1)`: `contarTonosError` cuenta osciladores y el sonido de error tiene dos notas sawtooth, un error suma 2; las otras specs usan `toBeGreaterThan`) y por `serial` no corre la del aviso. Con una copia temporal con `toBeGreaterThan(errores0)` (borrada después) pasan las 3 de `caja-impresora` |
| 7 | F4 ronda 1 (`dev-backend`): `descartar` deja el evento como resuelto hasta `vence_en` (mapa `enviados` → `resueltos`; nueva entrega sin `Enviar` ni segundo aviso); `ReimprimirUltimo` usa `s.ahora()` (vence_en en ms) y el repartidor trunca `confirmada_en` a ms; usblp, tras abrir, `Stat` y solo acepta dispositivo de caracteres o FIFO (si no, `ErrNoEnviado` "… no es un dispositivo de impresora"); `paquete.sh` arranca `pos-server` con `POS_IMPRESORA=falso` | Rojo visto: `TestManejadores_Idempotencia/cajón incierto descartado` (Enviar 1 → 2), `TestReimprimirUltimo` y `TestRepartidor_EventoViejo/…nanosegundos` (vence_en con ns), `TestUsblp_Errores/archivo común` (err nil). Después: `make test` y `make lint` en verde |
| 8 | Decisión del Dueño (2026-12-06, RN-21, `dev-backend`): `prueba-impresora cajon` pide el PIN del Dueño sin eco (`LectorPIN` inyectable; en `main.go`, `nuevoLectorTerminal`), lo verifica con `usuarios.RequierePIN` (los rechazos quedan como `PIN_RECHAZADO`) y, con PIN correcto, manda el pulso y audita `CAJON_ABIERTO` (Dueño, `autorizado_por` Dueño, «Caja PC», `{"origen":"consola","envio":"ok"|"incierto"}`). Sin PIN configurado, PIN incorrecto, formato inválido o lectura cancelada: no hay pulso. La página de prueba no pide PIN ni abre la base. Acción nueva en `hardware/servicio/auditoria.go` (`AccionCajonAbierto`, `Acciones()`), sumada al catálogo en `inicializar` | Rojo visto: `cmd/server` no compilaba (`runPruebaImpresora` sin lector). Después `TestPruebaImpresora` y `TestPruebaImpresoraCajonPIN` (PIN correcto, incorrecto, formato, sin PIN, cancelado) en verde; `make test` y `make lint` en verde |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| `TestPC858_TablaCompleta`, `TestPC858_UnBytePorCaracter`, `TestEscpos_PulsoCajon`, `TestEscpos_PaginaPrueba`, `TestComponerTicket_AnchoMaximo`, `TestComercio_Validacion` además de los nombres del plan | Separar casos; mismo alcance | No | — |
| Pruebas extra `TestEventos_*`, `TestManejadores_Constantes`, `TestNuevosManejadores_Valida`, `TestAvisador_MensajeWS` (contrato WS) | Mismo alcance | No | — |
| Golden con `.txt` de volcado versionado al lado del `.bin` | Revisión legible en el diff | No | — |
| Detalles no fijados por las pruebas (`dev-backend`): datos del comercio, operador, medio, ajuste y cliente más largos que N se recortan a N (no se parten); cantidad no pesable con fracción sale con 3 decimales (`1,500 x …`); `Comercio.Validar` también rechaza UTF-8 inválido; la página de prueba suma "Prueba de impresora", "Ancho: N columnas" y "Si se lee bien, está lista." | La especificación solo exige no pasar de N | Sí (texto impreso) | — |
| Tanda 2 (`dev-backend`): el operador que audita `TICKET_REIMPRESO` es `DuenoConPIN` (como el resto de la caja en PC-1: no hay sesión de usuario) | La prueba exige el Dueño; mismo criterio que alta de venta | No | — |
| `VentaParaTicket` lee `usuario.nombre` y `pago` (APROBADO, por id) desde `pos/adaptadores/sqlite` en vez de pedirlo a contabilidad; el saldo sí va por el puerto `Clientes` | Una sola lectura para el worker; `pos/sqlite` ya lee `usuario` (`DuenoConPIN`) | No | — |
| `SaldoHastaVenta` ordena por `id` (no por `fecha_hora`): suma hasta el id del CARGO | `movimiento_cc` es de solo agregado: el id es el orden real | No | — |
| Venta con pago FIADO sin CARGO del cliente → `DatosTicket` devuelve error (el ticket se reintenta y después se descarta con aviso) | No imprimir un saldo inventado; no debería pasar (cargo y pago van en la misma tx) | No | — |
| Ticket que `ImpresoTicket` no puede componer → se descarta enseguida (Warn + aviso "descartado"), no se reintenta | Es determinista: reintentar no lo arregla. El resto de errores del ticket (fuente, impresora) reintenta | Sí (aviso) | — |
| Ids enviados (y fallados, para los avisos) en memoria por manejador, podados al pasar su `vence_en` | Pasado `vence_en` la ventana ya descarta el evento: no hace falta recordarlo | No | — |
| Drenaje de usblp con `ppoll` directo (`syscall.SYS_PPOLL`, archivo `drenaje_linux.go`; no-op fuera de Linux) | El poller de Go solo espera después de un `EAGAIN`; sin dependencias nuevas (no se usa `x/sys`). Se valida en la [Persona] | No | — |
| Textos no fijados por las pruebas: "No se pudo imprimir el ticket Nº N. Reintentando…", "Se imprimió el ticket Nº N.", "No se pudo abrir el cajón. Reintentando…", "Se abrió el cajón."; `prueba-impresora`: ENXIO/ENODEV se informan como "No se encontró la impresora", EBUSY como "ocupada", `ErrIncierto` como "recibió solo una parte" | Mensajes cortos para el cajero / el Dueño | Sí | — |
| `main.go`: el difusor y los servicios se arman antes de registrar los manejadores; `RecuperarHuerfanos` y el worker arrancan después del registro (siguen antes de escuchar). Log Info con ruta, columnas y pin de la impresora | Repartidor y hardware necesitan `svcPOS` y el difusor; registrar antes de `RecuperarHuerfanos` | No | — |
| `hardware/doc.go` se mantiene (el comentario del paquete no se movió a `hardware.go`) | `TestModulosRNF07` exige `doc.go` en cada módulo | No | — |
| Tanda 3: test del store como `stores/impresora.svelte.test.ts` (no `impresora.test.ts`) | Convención de los demás stores (`espera.svelte.test.ts`) | No | — |
| Tanda 3: infra e2e para leer `impresora-falsa.bin` (`POS_E2E_TMP` en `playwright.config.ts`, `servidor.sh`, `ayudas.ts`) | Ningún e2e la leía y la carpeta de `servidor.sh` era aleatoria | No | — |
| Tanda 3: también cambia `t('p')` en "teclas todavía no disponibles" de `caja.test.ts` (tercera aserción de P pendiente, además de las dos del plan) | P ya está implementada | No | — |
| Tanda 3: P anda también sin turno abierto (no con turno cargando o en error) | "Último ticket de cualquier turno" y no toca el ticket en curso (como `V`). A confirmar | Sí | — |
| Tanda 3: "P sin ventas" en e2e con 404 simulado (`page.route`) y aviso con WS inyectado (`routeWebSocket`) | El backend e2e es compartido y ya tiene ventas; la impresora falsa no puede fallar desde Playwright. El 404 real y los avisos reales los cubren `TestHTTP_ReimprimirUltimo` y `TestAvisos` | No | — |
| Tanda 3 (`dev-frontend`): `lib/ws.ts` sin cambios; el cableado WS va en `stores/conexion.svelte.ts` (`alMensaje` ya existía en `crearConexion`) | Es donde se arma la conexión; lo pedía la sección «API que fijan las pruebas» | No | — |
| Tanda 3 (`dev-frontend`): el mensaje de P (`mensaje-reimpresion`) se va solo a los 5 s; el aviso de la impresora queda hasta "ok" del mismo objeto o el botón Cerrar (Esc no lo cierra, para no pisar el aviso de la caja) | No estaba fijado; el aviso descartado tiene que verse hasta que el cajero actúe | Sí | — |
| F4 r1: un evento descartado por vencido se recuerda hasta su `vence_en`, que ya pasó: si se vuelve a entregar después (falló el cierre), se poda y repite el aviso "descartado" (sin efecto físico) | Se pidió "hasta `vence`"; repetir el aviso es inocuo | No | — |
| F4 r1 (`dev-frontend`, caja 1-2 y menor P): `estado.aviso` pasa a `estado.avisos = {ticket, cajon}` y `cerrarAviso(objeto)`; un "ok" limpia solo el de su objeto. Suena `audio.error()` cuando llega una falla nueva para ese objeto (no había aviso, cambió el estado o es otro ticket); el mismo estado repetido no suena. P con pedido en curso suena error. `AvisoImpresora.svelte`: contenedor `aviso-impresora` (se mantiene para los e2e) con un `role="alert"` por objeto, testids nuevos `aviso-impresora-ticket` / `aviso-impresora-cajon`. Rojo visto (15 pruebas) en `stores/impresora.svelte.test.ts`, después verde | Hallazgos de revisor-caja | Sí (sonido y dos avisos a la vez) | — |
| Decisión 2026-12-06: el «dispositivo consola» se registra como dispositivo «Caja PC» con `origen: "consola"` en `detalle_json` (no hay fila «consola» en `dispositivo`) | Agregar un dispositivo pedía una migración fuera del plan; mismo criterio que `llm-clave` (origen en el detalle) | No | — |
| Decisión 2026-12-06: `CAJON_ABIERTO` también se audita si la escritura del pulso quedó incierta (`envio: "incierto"`); con `ErrNoEnviado` no se audita | El cajón pudo abrirse; sin bytes enviados no se abrió | No | — |
