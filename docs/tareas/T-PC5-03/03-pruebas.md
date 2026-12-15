# Pruebas — T-PC5-03 Carteles A4/PDF (F3, qa-pruebas, tandas 1 a 4)

Todas citan RF-16 y fallan hoy por **símbolos indefinidos** (compilación: falta la implementación; sin errores de sintaxis).
Sin tocar producción ni `frontend/`. El contrato de cada API nueva está en el comentario de cabecera de cada archivo.

| Tanda | Prueba | Archivo |
| :-: | :--- | :--- |
| 1 | `TestWinAnsi_Codificar`, `TestWinAnsi_DecodificarVuelta` | `backend/internal/shared/pdf/winansi_test.go` |
| 1 | `TestAncho_Helvetica` | `backend/internal/shared/pdf/metricas_test.go` |
| 1 | `TestCadena_Escapa`, `TestDocumento_Estructura`, `_VariasPaginas`, `_Determinista` | `backend/internal/shared/pdf/documento_test.go` |
| 1 | `TestValidar_DetectaRoturas` (autoprueba de `pdfprueba`) | `backend/internal/shared/pdf/pdfprueba/validar_test.go` |
| 2 | `TestFormatearPorcentaje`, `TestArmarCartel_PorTipo`, `_CantidadPesable`, `_Vigencia` (bordes 02:59:59Z/03:00:00Z), `_TipoDesconocido` | `backend/internal/ofertas/dominio/cartel_test.go` |
| 3 | `TestCartel_Golden` (flag `-actualizar`), `TestCartel_TextoLargo` (márgenes y «…») | `backend/internal/ofertas/adaptadores/cartel/pdf_test.go` |
| 4 | `TestServicio_Cartel`, `TestServicio_CartelSinComercio` (solo lectura) | `backend/internal/ofertas/servicio/cartel_test.go` |
| 4 | `TestCartel_HTTP` (200/404/400/403, cabeceras, PDF válido) | `backend/cmd/server/ofertas_test.go` |
| 4 | `rutasABMOfertas` suma `GET /api/ofertas/{id}/cartel.pdf` | `backend/internal/shared/permisos/ofertas_test.go` |

## Decisiones donde el plan no fija el detalle (lo más simple)
- `shared/pdf`: `Fuente` = `Normal`/`Negrita`; `Nuevo() *Documento`, `Pagina() *Pagina`, `Bytes() []byte`; `Codificar`, `Decodificar`, `Cadena` exportadas.
- Contenido: una operación por texto, `BT /F<n> <pt> Tf <x>.00 <y>.00 Td (<cadena>) Tj ET`.
- `pdfprueba` (código de apoyo, lo escribe dev): `Validar(b) error` y `Textos(b) ([]Texto, error)`, `Texto{Fuente, Puntos, X, Y int; Cadena []byte}`.
- `cartel.Generar(dominio.Cartel) ([]byte, error)`; `servicio.Cartel(ctx, id) (dominio.Cartel, error)`; `ConComercio` devuelve `*Servicio`.
- `Productos` en orden de `Items` (CRUZADA: disparadores, luego complementos); `Detalle` solo en CRUZADA; el complemento va como en Productos («100 g de Queso»).
- Goldens (`testdata/carteles/{precio,cantidad,combo,cruzada,sin_comercio}.pdf`): los genera dev con `go test ./internal/ofertas/adaptadores/cartel -run TestCartel_Golden -args -actualizar`; hasta entonces la prueba falla pidiéndolo.

## Rojo
`cd backend && go vet ./...`: `undefined: dominio.FormatearPorcentaje`, `e.svc.ConComercio undefined`, y paquetes `shared/pdf`, `pdfprueba`, `cartel` sin archivos de producción (rojo esperado).
