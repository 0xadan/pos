# Implementación — T-PC6-05

## Tanda 1 — rojo
Solo pruebas; sin código de producción. Rojo confirmado el 2026-12-16.

| Prueba | Archivo | Cita | Falla por |
| :--- | :--- | :--- | :--- |
| `TestDesactualizado_Limite` | `catalogo/dominio/desactualizado_test.go` | RF-45, HU-15 | no compila: faltan `DesdeParaDesactualizado` y `DiasSinCambio` |
| `TestValidarNotaVencimiento` | `catalogo/dominio/producto_test.go` | RF-36 | no compila: falta `ValidarNotaVencimiento` y `Producto.NotaVencimiento` |
| `TestDecodificar_PrecioDesactualizadoDias` | `shared/flags/flags_test.go` | RF-45, RN-21 | aserción: `Decodificar` acepta 0 y 366 (hoy sin validar rango) |
| `TestCatalogo_RNF10` (ajuste) | `shared/flags/edicion_test.go` | RF-45 | aserción: la clave aún no es editable ni `instante` |
| `TestCatalogo_Columnas` (ajuste) | `migrations/catalogo_test.go` | RF-36, 7.2 | aserción: `producto` tiene 20 columnas; falta `nota_vencimiento` |
| `TestMigracion_NotaVencimiento` | `migrations/nota_vencimiento_test.go` | RF-36, 7.2 | aserción: falta la columna (migración provisoria 0050 no existe) |

Firmas asumidas (a respetar en producción):
- `dominio.DesdeParaDesactualizado(ahora time.Time, dias int) time.Time` (= ahora − dias×24 h; desactualizado si `actualizado` es estrictamente anterior).
- `dominio.DiasSinCambio(actualizado, ahora time.Time) int` (piso de 24 h; futuro = 0).
- `dominio.ValidarNotaVencimiento(*string) (*string, error)`: trim; nil o vacío = `nil, nil`; error `*dominio.Error` con código `datos_invalidos`, mensaje del largo «La nota de vencimiento puede tener hasta 120 letras.»; rechaza controles (`\n`, `\x00`, `\t`).
- `dominio.Producto.NotaVencimiento *string`.
- `Features.PrecioDesactualizadoDias`: error de `Decodificar` nombra `precio_desactualizado_dias`; 1–365.
- Migración: `producto.nota_vencimiento TEXT` nula, CHECK 1–120.

Nota: `-1`, `-30` y `1.5` ya los rechaza `Decodificar`; la prueba los conserva.

## Tanda 2 — rojo
Solo pruebas. No compilan: faltan `Servicio.FijarDiasPrecioDesactualizado`, `PreciosDesactualizados`, `CambiarNotaVencimiento` y `servicio.ListaDesactualizados` (las rutas HTTP caen después, por 404). Archivos: `catalogo/servicio/desactualizados_test.go` (HU15_Arroz45Dias, LimiteXyXmas1, Caminos, Filtros, XAlInstante, NotaVencimiento_GuardarYBorrar), `catalogo/adaptadores/http/desactualizados_test.go` (HTTP_Desactualizados, HTTP_NotaVencimiento, HTTP_Permisos_Desactualizados), `shared/configuracion/http_test.go` (`TestConfiguracion_PrecioDesactualizadoDias`: ya pasa, la tanda 1 dejó la clave editable).
Firmas asumidas (`catalogo/servicio`):
- `(*Servicio).FijarDiasPrecioDesactualizado(f func() int)`
- `(*Servicio).PreciosDesactualizados(ctx, desde, limite int) (ListaDesactualizados, error)`
- `(*Servicio).CambiarNotaVencimiento(ctx, id int64, nota *string) (dominio.Producto, error)` (recorta, vacío/nil = borra; `datos_invalidos` > 120 letras; `no_existe`)
- `ListaDesactualizados{Dias int; ActualizadoAntesDe time.Time; Total int; Productos []ProductoDesactualizado}`; `ProductoDesactualizado{ProductoID int64; Nombre string; Tipo dominio.TipoProducto; PrecioActualizadoEn time.Time; DiasSinCambio int}` (puede tener más campos). `Total` ignora `desde`/`limite`.
- La compra se prueba con `CambiarPrecios(..., OrigenCompra)` solo de costo (no mueve la fecha).
- HTTP: nota con `{"nota_vencimiento": string|null}`; el listado/`GET` de producto traen `nota_vencimiento` (null en el alta).
