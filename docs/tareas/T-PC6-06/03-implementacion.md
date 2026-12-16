
## Tanda 1 — pruebas
Archivos (solo pruebas): `backend/internal/shared/auditoria/consulta_test.go` (8 pruebas, 18+ casos de tabla), `backend/internal/shared/auditoria/http_test.go` (1 prueba con 5 subpruebas), `backend/cmd/server/auditoria_tablero_test.go` (2 pruebas). Citan RF-46, RN-21 y HU-15 @PC-6.

Rojo confirmado:
- `go test ./internal/shared/auditoria/`: no compila (símbolos que faltan, ver abajo). Las pruebas viejas del paquete quedan tapadas por la compilación hasta que dev cree los símbolos.
- `go test ./cmd/server -run TestTableroAuditoria`: compila y falla por aserción: `HU15` llega hasta `GET /api/auditoria` (alta de Ana, venta, devolución con PIN y vuelta al Dueño andan) y recibe 404; `CajeroRecibe403` recibe 404 en vez de 403.

Símbolos a crear en `shared/auditoria` (contrato que fijan las pruebas):
- `var ErrFiltroInvalido error`; `LeerFiltro` devuelve errores que cumplen `errors.Is(err, ErrFiltroInvalido)` con `err.Error()` = mensaje exacto del contrato.
- `func LeerFiltro(q url.Values, acciones []string) (FiltroConsulta, error)`
- `type FiltroConsulta struct { Desde, Hasta time.Time /* UTC, Hasta exclusivo */; Accion string; UsuarioID int64; Limite int /* 100 por defecto */; AntesDe int64 }`
- `func (s *Servicio) Consultar(ctx context.Context, f FiltroConsulta) (PaginaConsulta, error)`
- `type PaginaConsulta struct { Entradas []EntradaConsulta /* nunca nil */; SiguienteAntesDe *int64 }`
- `type EntradaConsulta struct { ID int64; FechaHora time.Time; Accion string; Usuario Persona; Autorizante *Persona; Dispositivo Persona; Entidad string; EntidadID *int64; Detalle json.RawMessage }`; `type Persona struct { ID int64; Nombre string }` (JSON: `id`, `nombre`)
- `func (s *Servicio) Filtros(ctx context.Context) (Filtros, error)`; `type Filtros struct { Acciones []string; Usuarios []UsuarioFiltro }`; `type UsuarioFiltro struct { ID int64; Nombre, Rol string; Activo bool }` (JSON `acciones`, `usuarios`, `id`, `nombre`, `rol`, `activo`; sin otras claves)
- `func Rutas(s *Servicio, logger *slog.Logger) servidor.Registrador`
Además: registrar en `cmd/server/main.go` y en `permisos.Vedadas`.

## Tanda 2 — implementación
- Archivos: `backend/internal/shared/auditoria/{consulta.go,consulta_sqlite.go,http.go}` (nuevos); `backend/internal/shared/permisos/rutas.go` (2 rutas en `Vedadas`); `backend/cmd/server/main.go` (import + `auditoria.Rutas(ini.auditoria, logger)`).
- `go test ./internal/shared/... ./cmd/server/...`: todos los paquetes de `shared` en verde (incluido `shared/auditoria` y `permisos`); en `cmd/server` falla solo `TestTableroAuditoria_HU15` (ver desvío).
- `make lint`: verde (vet, staticcheck, eslint, svelte-check 0 errores).
- Desvío / bloqueo: la prueba `auditoria_tablero_test.go:104` espera `entidad == "venta"` y `entidad_id == venta.ID` para `DEVOLUCION_REGISTRADA`, pero `pos/servicio/devolucion.go` (T-PC5-01) escribe `entidad = "devolucion"` y `entidad_id = id de la devolución`; el id de venta va en `detalle.venta_id`. La prueba (y el plan) parten de un supuesto equivocado. No se tocó la prueba; falta decisión del orquestador. `make test` no se corrió completo por esa falla.

## Tanda 3 — correcciones del orquestador
- `cmd/server/auditoria_tablero_test.go`: la devolución se audita con `entidad="devolucion"` y su propio id (`pos/servicio/devolucion.go`); la venta va en `detalle.venta_id`. La prueba esperaba `entidad="venta"` (supuesto equivocado del plan): se corrigió la prueba, no la acción existente.
- `shared/auditoria/consulta_test.go`: el orden esperado del catálogo no era alfabético (el contrato lo pide alfabético); se corrigió la prueba.
- `make test` verde (Go 101 paquetes ok, Vitest 122 archivos / 3669 pruebas); `make lint` verde (svelte-check 0 errores).
