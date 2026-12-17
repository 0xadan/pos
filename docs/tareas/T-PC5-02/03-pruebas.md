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

## Tanda A (pantalla)

| Archivo | Pruebas | Cubre |
| :--- | :--- | :--- |
| Go: `ofertas/dominio/publicacion_test.go` (`TestTextoPropuesto`, 9 casos), `ofertas/servicio/publicacion_test.go`, `cmd/server/ofertas_publicacion_test.go` | texto nuevo «¡Oferta! <título>\n<vigencia_texto>» | RF-57 RF-73 HU-11 (decisión 3) |
| `frontend/src/lib/fixtures/publicacion.json` + `publicacionApi.test.ts` | 5 | RF-57 RF-73 |
| `lib/publicar/plantillas.test.ts` | 5 | RF-57 |
| `lib/publicar/textos.test.ts` | 15 | HU-11 RF-73 |
| `lib/publicar/ajuste.test.ts` | 5 | HU-22 |
| `lib/publicar/pieza.test.ts` | 29 (8 generadas) | HU-11 HU-22 |
| `lib/publicar/portapapeles.test.ts` | 7 | RF-57 HU-11 |

Firmas fijadas (comentario de cabecera de cada test): `Publicacion`/`ItemPublicacion` (camelCase) y `crearClientePublicacion(api)` en `publicacionApi`; `Plantilla = 'unica'|'combo'|'grilla'|'finde'`, `plantillasDisponibles(n)` → siempre 4 `{id,nombre,habilitada}` en ese orden; `ajustarTexto(texto, anchoMax, tamMax, tamMin, medir)` → `{tam, lineas}` (≤ 2 líneas, «…» al mínimo); `armarPieza({publicacion, comercio}, 'posteo'|'estado', plantilla, medir)` → `{ancho, alto, operaciones}` con `texto.y` = línea de base (como SVG), `ZONAS_ESTADO = {arriba:230, abajo:270}`; portapapeles con `entorno` inyectable (2.º argumento) y `suscribirRed(cb, objetivo)` que devuelve la baja.
Elecciones mías donde el plan no fijaba: zona segura medida sobre el tope del texto (`y − tam ≥ 230` y `< 1650`), porque el dibujo pone la vigencia en la banda 1610–1710 con línea de base 1675; «nombre grande» en sin foto = texto con `tam ≥ 70`; «Antes», «$4.200» y «Ahorrás $700» son textos separados como en el dibujo; `tituloPieza` pesable de 1 kg → «1 kg de X».

Rojo: Vitest, los 6 archivos fallan por «Cannot find module» (`publicacionApi`, `publicar/*` no existen). Go: aserción (`TestTextoPropuesto` 9 casos, `TestPublicacion_DatosEnCadaEstado`, `TestRun_PublicacionOferta`) porque el texto de producción aún trae la línea del tipo.
