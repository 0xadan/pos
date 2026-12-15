# Implementación — T-PC5-01

## Tanda 2a (ofertas: migración, servicio, adaptadores, rutas del ABM)
- `0039_ofertas.sql`, `ofertas/servicio`, `ofertas/adaptadores/{sqlite,catalogo,usuarios,http}`, rutas en `shared/permisos`, flag `oferta_margen_minimo_pb` (opcional en el archivo: si falta vale 1500, como `fiado_plazo_dias`) y cableado en `cmd/server`.
- Verificación con una `0038_temporal.sql` (`SELECT 1;`) local, ya borrada: sin la 0038 real (entra por merge) el runner rechaza la 0039 y toda prueba con base falla. Con ella, `ofertas`, `permisos` y `migrations -run Oferta` pasan.
- El PIN de oferta bajo el piso se pide siempre (`SiemprePIN`: no vale la exención del Dueño verificado) y el formato se valida antes de `RequierePIN` (sin auditar `PIN_RECHAZADO`).
- Sin `WITHOUT ROWID` en `oferta_item`: el orden de inserción de los ítems importa (primer disparador).
- Las rutas de aviso de caja (`/api/caja/ofertas/aviso*`) están clasificadas en `Permitidas` pero se registran en la tanda 2b (pos).

## Tanda 2b (aplicación en el ticket: pruebas rojas, qa-pruebas)
| Archivo | Pruebas | Rojo por |
| :--- | :--- | :--- |
| `pos/servicio/ofertas_test.go` | `TestCP59_SuprDisparadorQuitaElAjusteDeOferta`, `TestOfertas_VigenciaYEstados`, `TestDevolucion_ConAjusteDeOferta` | no compila: falta `pos/adaptadores/ofertas` y `Servicio.ConOfertas`; con stubs vacíos fallan por aserción (total sin oferta) |
| `cmd/server/ofertas_test.go` | `TestEscenarioOfertaSeAplicaEnCaja`, `TestEscenarioCruzadaConPiso` (incluye CP-59 por HTTP), `TestPermisos_RutasOfertas` | aserción ($3.800 ≠ $3.500) y 404 en las rutas de aviso; `TestPermisos_TodosLosPatronesClasificados` roja hasta registrar las 3 rutas |
| `pos/adaptadores/sqlite/tiene_ajuste_oferta_test.go` | `TestSQLite_TieneAjusteIgnoraAjusteDeOferta_RF60` | aserción: `tiene_ajuste` cuenta el ajuste de oferta |
- El contrato (puerto `Ofertas`, `ConOfertas`, adaptador, rutas de aviso) está al inicio de cada archivo. Con la 0038 temporal local las bases abren.

## Tanda 2b (aplicación en el ticket: implementación)
- `pos/servicio/ofertas.go`: puerto `Ofertas`, `ConOfertas` (nil = sin ofertas), `aplicarOfertas` (anula y agrega ajustes en la misma transacción), `AvisoCruzada` / `MarcarAvisoCruzada`, y el control AD-2 de la devolución (`oferta_incompleta`, antes del PIN, solo con devolución parcial). Se aplica en escanear, pesable, por ID, sumar y Supr; el alta rápida y los ajustes del cajero no reaplican.
- Desvío: `dominio.OfertaTicket` gana `Vigente bool`. Sin él pos no distingue una oferta finalizada o vencida que solo está porque hay líneas suyas (hueco 12) de una vigente, y etiquetaría líneas nuevas con ella. `ConOferta` y `AvisoCruzada` reciben solo las vigentes; `AplicarOfertas`, todas.
- `ofertas/servicio.ParaCaja(ctx, q, id)` (cualquier estado, con precios de hoy) lo usa el adaptador `pos/adaptadores/ofertas`, que traduce `aviso_no_corresponde` al error de pos.
- Rutas de aviso en `pos/adaptadores/http/ofertas.go`; «mostrado» y «aceptado» solo valen si la oferta es el candidato del ticket o ya tiene aviso en esa venta (409 `aviso_no_corresponde`; sin ticket, 404 `sin_ticket`).
- Desvío: las respuestas de «mostrado» y «aceptado» llevan `aviso_id` y también `id` (igual valor): `idDe(t, b, "")` de `cmd/server/ofertas_test.go` lee `id`, no `aviso_id` como dice el contrato. Quitar `id` si qa corrige la prueba.
- Pendiente (prueba, no se cambió): `TestDevolucion_ConAjusteDeOferta/PUT de una oferta con ventas` espera un `*pos/dominio.Error` con código `oferta_con_ventas`, pero `ofs.Modificar` devuelve `*ofertas/dominio.Error` (lo que pide `ofertas/servicio/ofertas_test.go`). Los dos tipos no se pueden satisfacer a la vez; la prueba de pos tiene que mirar el error de ofertas.
- Verde: `pos/adaptadores/sqlite`, `pos/dominio`, `ofertas/...`, `shared/permisos`, `cmd/server -run Oferta|Permisos|Cruzada`, `pos/servicio` salvo lo de arriba. Fuera de esta tarea y rojos en la suite: `cmd/server` `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado` (queda `pos.db-wal`, punto 6 pendiente del plan de la corrida) y `fiscal/servicio` `TestCien_CortesOutboxCeroDuplicados` (30 s contra 20 s, corriendo con la suite entera en paralelo).
