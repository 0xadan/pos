# Pruebas — T-PC5-02 Diseñador de imagen (F3, rojo)

Todas citan `// RF-57` y `// RF-73`. Contrato de Go que no fijaba el plan (nombres de `Publicacion`, `ItemPublicacion`, `Publicada`, `FotosProductos`, firmas de `TextoPropuesto`/`TextoVigencia`/`ConPublicacion`) está en el comentario de cabecera de cada `*_test.go`; dev-backend implementa esos nombres.

| Prueba | Cubre | Archivo | Falla hoy por |
| :--- | :--- | :--- | :--- |
| `TestTextoPropuesto` (9 casos) | RF-57, RF-73, HU-11, HU-22 | `backend/internal/ofertas/dominio/publicacion_test.go` | no compila: `dominio.TextoPropuesto` no existe |
| `TestTextoVigencia` (6 casos) | RF-57 | ídem | no compila: `dominio.TextoVigencia` no existe |
| `TestPublicacion_DatosEnCadaEstado` | RF-57, RF-73 | `backend/internal/ofertas/servicio/publicacion_test.go` | no compila: `Servicio.ConPublicacion` no existe |
| `TestMarcarPublicada` (BORRADOR: 200, sigue BORRADOR, `updated_at` intacto; última fecha; FINALIZADA → `oferta_finalizada`; inexistente) | RF-57 (CU-04 p.5) | ídem | ídem |
| `TestPermisos_RutasPublicacion` | RN-21 (rol) | `backend/internal/shared/permisos/publicacion_test.go` | aserción: las rutas no están en `Vedadas` (Cajero recibe 200) |
| `TestRun_PublicacionOferta` | RF-57, RF-73, @PC-5 HU-11/HU-22 | `backend/cmd/server/ofertas_publicacion_test.go` | aserción: `GET /api/ofertas/{id}/publicacion` = 404 (ruta sin registrar) |

Valores exactos: texto del ejemplo HU-11 (`$3.500`), `$1.250,50`, 12,5 %, 100 g / 1,5 kg, vigencia `18/12 al 20/12` en UTC-3, precios 380000/350000 y 272000/242000.
Verificado con `go test` en permisos y cmd/server; en dominio y servicio el rojo es de compilación (`go vet`).
