# Implementación — T-NUE-157

## Tanda 1 — dominio (verde)
- Pruebas (qa-pruebas): `ofertas/dominio/apagado_test.go`, `pos/dominio/ofertas_apagada_test.go`, `pos/dominio/ofertas_terminadas_test.go` (foto de las terminadas, pasaba antes y sigue pasando). Rojo: no compilaban por `BajoCosto`, `Apagada`, `CartelColgado.Apagada`, `AvisoCartel.Tipo/.Apagada` y `OfertaTicket.Apagada`.
- Código (dev-backend): `ofertas/dominio/apagado.go` (nuevo), `cartel_colgado.go`; `pos/dominio/ofertas.go`, `ofertas_competencia.go`, `ofertas_menos_juegos.go`, `ticket.go`. `go test` de los dos paquetes, `go build ./...` y `go vet` en verde.
- Desvíos del plan:
  - `ofertas_menos_juegos.go` no estaba en la lista de archivos.
  - La apagada de PRECIO también se topea por línea, no solo la cruzada.
  - En PRECIO y CANTIDAD sin grupo, `Apagada` lleva el producto; en grupo saltea los dados de baja e informa el de mayor costo.
  - `MejorPrecioOferta` y `MejorPorCantidad` ignoran las apagadas.
- Para la tanda 2:
  - `Aplicables` devuelve las apagadas presentes en el ticket (también las de líneas AJUSTE) con `Vigente=false, Apagada=true`; las apagadas que no están puestas no entran.
  - En `pos/servicio/ticket.go`, `ConOferta`/`ConOfertaPorKilo` (también «+» y producto rápido) reciben vigentes + apagadas, no `vigentesDe`. `AvisoCruzada` y las consultas, solo vigentes.
  - La marca es el campo privado `ProductoTicket.apagadas`: el mismo valor tiene que llegar a `AgregarProducto`.
  - Deshacer: alcanza con que `renglonQuitado.antes` traiga todas las líneas cambiadas, AJUSTE anulados incluidos; se prueba por la API.

## Tanda 3 — pantalla (Vitest verde; e2e pendiente de correr)
- Pruebas (qa-pruebas): `frontend/src/lib/ofertasApagada.test.ts` (18, rojas por campos sin mapear, `motivoApagada`, estado, filtros y orden) y `frontend/e2e/oferta-apagada.spec.ts` (3, CP-150 por pantalla).
- Láminas nuevas (disenador, aprobadas por delegación): 9 en `docs/diseno/desde-cero/propuestas-2026-12-31-sorteo-ofertas/project/` (`P-Oferta-apagada*`, `P-Ofertas-apagadas-*`, `I-Hoy-*apagada*`), generadas por `gen_apagada.py`.
- Código (dev-frontend): `lib/{ofertasApi,ofertasVista,cartelesApi,hoyVista}.ts`, `components/ofertas/{ListaOfertas,FichaOferta}.svelte`. Vitest de ofertas, carteles, Hoy y diseño: 199/199; svelte-check y eslint limpios.
- Desvíos: `Hoy.svelte`, `Ofertas.svelte` y el store no hizo falta tocarlos. `Oferta.apagada`, `EvaluacionOferta.bajoCosto` y `AvisoCartel.tipo/apagada` quedaron opcionales para no romper pruebas viejas.
- Diferencias con las láminas, para revisar en F4: la ficha sigue titulada «Oferta»; la lista no pone las apagadas arriba; el campo de PIN no toma el foco al aparecer (igual que el de margen); si falla la lectura de avisos, Ofertas no muestra error.

## Tanda 2 — integración (verde con 4 pruebas a corregir por qa)
- Pruebas (qa-pruebas): `cmd/server/ofertas_apagada_test.go`, `migrations/oferta_apagada_test.go`, `ofertas/servicio/apagado_test.go`, `pos/servicio/ofertas_apagada_test.go`, `catalogo/servicio/cambios_precio_test.go`. Rojo: faltaban `RevisarTodas`, `ConAlCambiarPrecios`, `CambioProducto`, el campo `apagada` y `bajo_piso_autorizada`.
- Código (dev-backend): `migrations/0147_oferta_apagada.sql`; nuevos `ofertas/servicio/apagado.go`, `ofertas/adaptadores/sqlite/apagado.go`, `catalogo/servicio/cambios_precio.go`; modificados `ofertas/{servicio,adaptadores}`, `catalogo/{servicio,adaptadores/ofertas}`, `pos/{servicio,adaptadores/ofertas}`, `cmd/server/main.go`; fixture `frontend/src/lib/fixtures/oferta.json`.
- Pruebas con error propio, las corrige qa: ayudante `oferta()` de `cmd/server` (esperaba `{"oferta":…}`), `TestRutasCarteles_Colgados` (faltaban `tipo` y `apagada`), `TestEsquema_TablasStrict` (faltaba la tabla), y `sembrarPesable` (costo $7.500/kg con oferta a $1.500/kg: por RN-25 ya no rige).
- Desvíos: `apagada` viene solo en ACTIVA no vencida y, si falta la fila guardada, sale calculada (`BAJO_COSTO`, desde = ahora); las alertas incluyen las apagadas aunque cumplan el piso; el 409 «por debajo del costo ($X)» en por cantidad muestra N × costo; con ventas, la ya forzada conserva su autorización al guardar; `restaurar.go` no hizo falta y se tocó `pos/servicio/ofertas.go`.
- Pendiente: `publicar` no se rechaza en el backend para una apagada (solo lo oculta la pantalla). qa escribe la prueba y dev-backend lo corrige.
