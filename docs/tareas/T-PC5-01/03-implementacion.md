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
