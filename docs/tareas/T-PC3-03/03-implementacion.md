# T-PC3-03 — Implementación

## T1 — migración 0019_comprobante_fiscal (verde)
- `backend/migrations/comprobante_fiscal_test.go` (10 pruebas) y `0019_comprobante_fiscal.sql` (STRICT, CHECKs, 3 índices
  únicos, triggers de alta/sin delete/inmutables/transición). Sin `error_codigo`; CHECK de origen según v2.1.

## T2 — dominio y adaptadores WSFE (verde)
- `dominio/{comprobante,emision}.go`, errores `SERIE_OCUPADA`/`NUMERO_AJENO`/`CONFLICTO_CAE`/`PV_CAMBIADO`,
  `RechazoARCA.Error()` fijo, `Cliente.http` único, XML en rechazo/incierto, perillas del falso
  (`EmitirPorFuera`, `AlterarEmitido`, `PerderRespuestaVeces`).

## T3 — Emisor y repositorio (verde)
- `servicio/emision.go`, `adaptadores/sqlite/comprobantes.go`; 17 `TestEmitir_*` verdes con `-race`.
- Para revisar: `ErrNumeroAjeno` sin uso; un error de validación deja el número guardado y la serie espera.
- Prueba mal escrita (T2): `TestCliente_ReusaHTTPClient` (`wsfe/cliente_test.go:726`) falla bajo `-race`. No se tocó.

## T4 — manejador de outbox y cableado (verde)
- `servicio/manejador.go`: `EventoComprobanteEmisionPedida`, `EsperaSerieOcupada` (30 s), `NuevoManejadorEmision`,
  `Registrar` con `SinTope`. Incierto/sin conexión/otro error: se devuelve tal cual (el outbox reintenta con `Espera`).
  `ErrSerieOcupada`: `SeguirEn` 30 s, sin sumar intento. Rechazo firme, `CONFLICTO_CAE`, `PV_CAMBIADO`, `no_existe` y payload
  inválido: terminan PROCESADO con código fijo en `ultimo_error` (`rechazo_arca`, etc.), sin texto ni XML de ARCA.
- `cmd/server/main.go`: `NuevoEmisor(NuevoClienteWSFE(..., wsfeDe(modoARCA)))` y `NuevoManejadorEmision(...).Registrar(cola)`,
  antes de `RecuperarHuerfanos`. `wsfeDe` se llama una sola vez. Sin CUIT/PV/certificado no hace nada (solo actúa con
  eventos). NO se conecta `VentaConfirmada`.
- `TestArranque_WSFEUnicoCliente` ahora cuenta llamadas a `wsfeDe` en el AST (no en texto): robusto a formato y comentarios.
- `TestCliente_ReusaHTTPClient`: corregida la carrera propia de la prueba (`httptest.NewUnstartedServer`, `ConnState` antes
  de `Start`). Ya pasa con `-race`.

### Desvíos
- Se agregó `Resultado.Cierre string` a `shared/outbox` (no estaba en el plan): un trigger de la base (0001) impide tocar un
  evento PROCESADO, así que `Aplicar` no podía escribir `ultimo_error` después del cierre. `Cierre` lo escribe en el mismo
  UPDATE (`ultimo_error = NULLIF(?, '')`). Compatible: vacío = comportamiento anterior.

### Verificación
- `go test -race ./internal/fiscal/... ./internal/shared/outbox/... ./cmd/...` verde (servicio 145 s, cmd/server 367 s).
- `make lint` verde.

### Revisión F4, ronda 1 (correcciones)
- `DecidirTrasRechazo(c, numeroPrevio, a, existe, ultimo)`: hay envío previo si `Intentos>0` o si el número ya estaba
  guardado al entrar a `Emitir` (el proceso pudo caer durante `SolicitarCAE` con intentos=0). `enviar(ctx, c, numeroPrevio)`.
  Pruebas: corte con intentos=0 + rechazo del reenvío (incierto si ARCA ya avanzó; libera solo si el último es N-1).
- 0019 (editada, no mergeada): inmutables `monto_centavos`, `doc_tipo`, `doc_nro`, `condicion_iva_receptor` y
  `cbte_asociado_id` desde que hay número o CAE; `numero` NULL a N solo con `NEW.estado='PendienteCAE'`; CHECK
  `estado <> 'RechazadaARCA' OR numero IS NULL`. Las pruebas de transición ahora guardan el número antes de facturar.
- `manejador.go`: un error que no es `*dominio.Error` se devuelve al outbox como `ErrResultadoIncierto` (nada de
  "dial tcp"/URL en `ultimo_error`).
- Pruebas nuevas: existe=true con CAE vacío (queda PendienteCAE, 1 intento, sin reenvío), `// RN-19` fecha nueva tras
  liberar, `Resultado.Cierre` en `shared/outbox`.
- Desvío: `Resultado{}` vacío ahora conserva `ultimo_error` (`COALESCE(NULLIF(?, ''), ultimo_error)`); antes lo borraba.
  Pedido por la revisión ("vacío mantiene lo anterior").
- Borrados: `ErrNumeroAjeno` (sin uso) y `ErrNoImplementado` (ya no hay stubs).

### Cierre de menores, ronda 2 (solo pruebas, sin cambios de producción)
- `migrations/comprobante_fiscal_test.go`: `TestComprobanteFiscal_CheckRechazadaSinNumero` (UPDATE a `RechazadaARCA`
  con número en vuelo y sin liberar: error de CHECK; el INSERT directo lo frena antes el trigger de alta, solo se
  exige que falle) y `TestComprobanteFiscal_CorregirTrasRechazo_TPC308` (número en vuelo, rechazo que libera,
  corrección de doc y monto, vuelve a `PendienteCAE`, puede tomar número nuevo).
- `dominio/emision_test.go`: con `Intentos==0` y `numeroPrevio=true` ya había caso Incierto/RechazoReal; se agregó
  el de ARCA que ya lo tiene con el mismo contenido (Adoptar).
