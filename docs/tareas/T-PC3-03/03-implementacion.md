# T-PC3-03 — Implementación

## T1 — migración 0019_comprobante_fiscal (verde)
- Pruebas: `backend/migrations/comprobante_fiscal_test.go` (10): único número por serie, un número en vuelo por serie,
  solo agregado, liberar número solo con rechazo, Facturada exige número y CAE, grafo 7.4, CHECK de origen, tipo/monto,
  un pago una factura (RN-04 como dato). Rojo: `no such table: comprobante_fiscal`.
- Código: `backend/migrations/0019_comprobante_fiscal.sql` (tabla STRICT, CHECKs, 3 índices únicos, triggers
  `_alta`, `_sin_delete`, `_inmutable`, `_transicion`). Sin `error_codigo`.
- Desvíos: `esquema_test.go` suma `comprobante_fiscal` a las tablas STRICT; CHECK de origen según v2.1;
  INSERT solo en `PendienteCAE`.

## T2 — dominio y adaptadores WSFE (verde)
- Pruebas: `dominio/emision_test.go`, `dominio/wsfe_test.go`, `adaptadores/wsfe/cliente_test.go`,
  `adaptadores/falso/wsfe_test.go`. Rojo: símbolos inexistentes (`Comprobante`, `EmitirPorFuera`) y `RequestXML = ""`.
- Código: `dominio/comprobante.go`, `dominio/emision.go`, errores `SERIE_OCUPADA`/`NUMERO_AJENO`/`CONFLICTO_CAE`/
  `PV_CAMBIADO`, `RechazoARCA.Error()` fijo, `Cliente.http` único, XML en rechazo/incierto, perillas del falso
  (`EmitirPorFuera`, `AlterarEmitido`, `PerderRespuestaVeces`).
- Desvío del orquestador: `DecidirTrasRechazo` con `Intentos>0` y otro contenido devuelve `Conflicto`.

## T3 — pruebas: Emisor y repositorio (rojo)
Solo pruebas, sin stubs en el repo. Archivo: `backend/internal/fiscal/servicio/emision_test.go` (el contrato de nombres
está en su encabezado: `servicio.NuevoEmisor(b, repo RepoComprobantes, cli *ClienteWSFE, rel)`, `(*Emisor).Emitir(ctx, id) error`,
resultados por `errors.Is/As`). Fixture nuevo: `fiscaltest.(*Entorno).NuevoComprobante(cuit, DatosComprobante)` (venta
Confirmada + pago TRANSFERENCIA + comprobante tipo 11 `PendienteCAE`, con el PV guardado del CUIT).

| Prueba | Cubre |
| :--- | :--- |
| `NumeroGuardadoAntesDeEnviar` | RN-10: dentro de `SolicitarCAE` la base ya tiene número y fecha |
| `RespuestaPerdidaRecuperaCAE` | CP-24: incierto, Emisor nuevo, consulta, adopta; 1 sola `SolicitarCAE` |
| `NoExisteReenviaMismoNumero`, `NoExisteYUltimoSuperaEsIncierto` | RN-10 (v2.4) |
| `ConflictoNoAdopta`, `IncidenteBloqueaSerie` | v2.3: queda con número, la serie espera (`ErrSerieOcupada`) |
| `RechazoLiberaNumeroYFecha`, `RechazoEnReenvioConsultaAntesDeLiberar` (3 ramas) | v2.1.3 |
| `Idempotente` | outbox al menos una vez: 0 llamadas a ARCA/WSAA |
| `MismaSerieSerializa` (`-race`), `OtraSerieEnParalelo` | RN-10 (máx. 1 en vuelo; 2 CUIT a la vez) |
| `SecuenciaSinHuecos` | CP-24: uno incierto en el medio, números 1..5 sin huecos |
| `FechaCongelada`, `PVCambiado`, `CondicionIVAPorDefecto5` | v2.9, RN-11 |
| `DosEmisoresMismaBase` (2 casos) | v2.6: la base impide duplicar |
| `ARCANuncaDentroDeTransaccion` | espía: `BeginTx` con tope de 3 s desde cada llamada; vigila todas las pruebas |

### Evidencia de rojo
Sin los símbolos nuevos no compila (`undefined: servicio.NuevoEmisor`, `Emisor`, `RepoComprobantes`), como en T2.
Verificado con un stub temporal (ya borrado) que `NuevoEmisor`/`Emitir` devuelvan nil: las pruebas compilan, el fixture
anda y 15 de 16 fallan por aserción (p. ej. `SolicitarCAE vista 0 veces`, `quiero *RechazoARCA`, `quiero arca_incierto`);
`Idempotente` pasa con el stub vacío (trivial) y se prueba de verdad con la implementación.

### Supuestos para el dev
- `RechazadaARCA` o `FacturadaCAE` repetidos: `nil` sin llamar a ARCA ni WSAA; el rechazo se informa solo la primera vez.
- Reservar número chocando con el UNIQUE o con el índice "en vuelo" se mapea a `ErrSerieOcupada` (dos emisores).
- `fecha_cbte` se guarda como `AAAA-MM-DD` de Buenos Aires; al enviar, `FechaCbte(s.Fecha)` tiene que dar esa misma fecha.
- `ErrNumeroAjeno` no tiene prueba propia en esta tanda (v2.4 lo deja para un caso no alcanzable con el falso actual).

## T3 — Emisor y repositorio (verde)
- Código: `servicio/emision.go`, `adaptadores/sqlite/comprobantes.go`, `dominio.ErrComprobanteNoExiste`.
- 17 `TestEmitir_*` verdes con `-race`; `make lint` y `make test` verdes.
- Diseño: candado por serie (luego TA); UNIQUE/índice en vuelo → `ErrSerieOcupada`; `intentos+1` solo en incierto;
  consulta previa al rechazo solo si `intentos>0`. `FechaCbte` = mediodía UTC del día BA (igual al enviar y releer).
- Para revisar: `ErrNumeroAjeno` sin uso; un error de validación deja el número guardado y la serie espera.
- Prueba mal escrita (T2): `TestCliente_ReusaHTTPClient` (`wsfe/cliente_test.go:726`) asigna `ConnState` con el
  servidor iniciado; falla bajo `-race` (`make test` no usa `-race`). No se tocó.
