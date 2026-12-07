# Implementación — T-PC1-21 Compras manuales

## Tanda A: rojo (2026-12-07)
| Pruebas | Motivo de fallo |
| :--- | :--- |
| `catalogo/dominio/compra_test.go` (RF-65) | no compila: `undefined: dominio.LineaCompra`, `ItemCompra`, `ModoUnidad`, `ModoPack`, `NormalizarLinea` |
| `migrations/compras_test.go` (RF-65, RN-21) | `falta 0011_compras.sql`; `no such table: compra` |

## Tanda A: verde parcial (2026-12-07)
- `catalogo/dominio/compra.go`, `ErrNumeroRepetido` en `errores.go` y `migrations/0011_compras.sql`.
- Pruebas de la tanda en verde. Pendiente (QA/orquestador): `TestEsquema_TablasStrict` (`migrations/esquema_test.go`) falla porque su lista no incluye `compra` ni `compra_item`.
- Sin desvíos del plan.

## Tanda B: rojo (2026-12-07)
| Pruebas | Motivo de fallo |
| :--- | :--- |
| `catalogo/servicio/compras_test.go` (CP-32, RF-65, RF-37, RN-17, RN-21) | no compila: `undefined: servicio.PedidoCompra`, `dominio.Compra`, `RegistrarCompra`, `Compra`, `ItemCompra.Descripcion` |
| `catalogo/adaptadores/http/compras_test.go` (CP-32, RF-65) | `404 page not found` en `/api/compras` (`SinSesion` ya pasa: la corta `sesion.Exigir`) |

- Tope `dinero.MaxImporteCentavos` (unitario, pack y total): `datos_invalidos`.
- ABM de proveedores por API ya cubierto en `proveedores_test.go`.

## Tanda B: verde (2026-12-07)
- `servicio/compras.go`, puerto en `servicio.go`, `sqlite/compras.go`, `AsignarProveedorSiFalta` en `sqlite/productos.go`, `http/compras.go` y rutas; `dominio.Compra` e `ItemCompra.Descripcion`.
- `go test ./...` y lint de Go en verde.
- Detalle: el tope de importes vive en `dominio/compra.go`; `GET /api/compras` no trae `items` y ordena por fecha descendente; el número se guarda sin espacios a los costados (vacío = sin número).

## Tanda C: rojo (2026-12-07)
| Pruebas | Motivo de fallo |
| :--- | :--- |
| `lib/compra.test.ts` (RF-65, CP-32, RN-15) | no existe `lib/compra.ts` |
| `lib/dinero.test.ts` (RF-65; vectores `testdata/dinero/pack.json`) | `costoUnitarioDePack is not a function` (9 casos; el resto en verde) |
| `e2e/compras.spec.ts` (CP-32, RF-65, RF-66, RN-15) | 5/5: no existe la pantalla `#/compras` ni el enlace en la caja |

- `catalogo/dominio/compra_vectores_test.go` lee los mismos vectores y pasa. La prueba de lectura RN-15 quedó en `compra.test.ts` (`destinoLectura`), no en `teclado/`.

## Tanda C: implementación (2026-12-07)
- `lib/{compra,comprasApi}.ts`, `costoUnitarioDePack`, ABM en `lib/proveedores.ts`, `views/Compras.svelte`, `components/compras/`, ruta y enlace en la caja; CHANGELOG.
- `make test` y `make lint` en verde.
- `FormProducto` suma `alCrear` y `textoVolver` (fuera de la lista de archivos del plan).
- La lista de compras filtra por proveedor y fechas. Si el backend devuelve para la misma clave una compra con otro total, se avisa que ya estaba guardada.
- Pendiente del plan: `docs/decisiones/0022-compras-manuales.md` (y propuesta 0013).

## Revisión ronda 1: pruebas (rojo)
| Prueba | Estado |
| :--- | :--- |
| `TestCompra_PrimerCostoReal_CP32` | verde (faltaba cobertura) |
| `TestNormalizarLinea_TopeCantidad_RF65` | rojo: acepta sobre el tope |
| `compra.test.ts` `esLaMismaCompra` | rojo: no existe |
| e2e borrador, clave repetida, código fallido (botón y Esc) | rojo: 4 aserciones |

## Revisión ronda 1: correcciones (verde)
- Borrador en `stores/compra.svelte.ts`; `esLaMismaCompra` se compara antes de reiniciar; `FormProducto.alCrear(p, conCodigo)`; tope de cantidad en `dominio/compra.go`.
- Foco, fondo `inert` y "kg"/"por kg" en el borrador (campo `pesable` en la línea).
- Desvíos: el aviso de clave repetida suma los botones "Es otra compra: guardar como nueva" (renueva la clave) y "Descartar este borrador"; un borrador sin usar toma la fecha de hoy al entrar. El detalle de una compra guardada sigue sin "kg" en pesos enteros.
- `make test` y `make lint` en verde; `make test-e2e`: 118/118.
