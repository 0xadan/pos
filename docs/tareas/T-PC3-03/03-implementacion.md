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
