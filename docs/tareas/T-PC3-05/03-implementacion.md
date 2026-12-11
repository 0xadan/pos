# Implementación — T-PC3-05

## Tanda 1 — pruebas de dominio (QA) — en rojo
Paquete `backend/internal/fiscal/dominio` (`go test .`): compila; fallan por aserción contra stubs.

| Archivo | Pruebas | Cubre | Rojo |
| :--- | :--- | :--- | :--- |
| `rubros_test.go` | `TestHabilitaRubros_CP28` (6 casos) | RF-54, CP-28, dec. 2, 3 | stub devuelve (false, nil) |
| `receptor_test.go` | `TestExigeIdentificacion_CP08`, `TestValidarReceptor_RN11` (19 casos) | RN-09, CP-08, RN-11, dec. 7 | stubs: false / nil |
| `politica_receptor_test.go` | `_ReceptorAplicado`, `_SinReceptorSobreTope_NoCrea` (Warn con venta_id y pago_id), `_SinLoggerNoPanica`, `_TopeCero_ConReceptor`; `_EventoViejo99` y `_BajoElTope_SinReceptor_Anonimo` ya pasan (regresión) | RN-09, dec. 12, 16 | `Decidir` aún no usa Receptor/Tope |

### Stubs mínimos (dev-backend los llena)
- `stubs_t_pc3_05.go` (borrar al implementar): `HabilitaRubros(habilitados, delTicket []int64) (ok bool, faltantes []int64)` (rubro 0 = sin rubro, se ignora), `ExigeIdentificacion(monto, tope dinero.Centavos) bool`, `ValidarReceptor(r Receptor, condiciones []int) error` (nil o vacío = respaldo {1,4,5,6}; documento guardado sin guiones).
- `politica.go` (campos agregados, sin lógica): `VentaAFacturar.Receptor *Receptor` y `.TopeCentavos *int64`; `PoliticaDigitales.Log *slog.Logger` (nil = sin log).
- Contrato que fijan las pruebas: tope nil = 99/"0"/5 siempre; tope 0 = aplica receptor si hay, nunca omite; monto ≥ tope sin receptor = no crea ese comprobante (Warn `venta_id`, `pago_id`, sin documento) y crea los demás; la `C` también lleva el receptor.
- Pendiente de otras tandas: Vitest `lib/cobro.test.ts` (tanda de pantalla).

## Tanda 1 — dominio (dev-backend) — verde
`go test ./internal/fiscal/...` y `go vet` en verde; `stubs_t_pc3_05.go` borrado.
- `rubros.go`: `HabilitaRubros` (sin habilitados = todos; rubro 0 ignorado; faltantes sin repetir).
- `receptor.go`: `ExigeIdentificacion` (≥, tope 0 = nunca); `ValidarReceptor` (DNI 7–8 dígitos; CUIT/CUIL 11 sin guiones con DV vía `shared/cuit`; condición en caché o respaldo {1,4,5,6}; 1/4/6 exigen doc 80).
- `politica.go`: `receptorVenta` (tope nil = 99/"0"/5; receptor de la venta si hay; sin receptor y ≥ tope = no se crea y `Warn` con `venta_id`, `pago_id`).
- Rojo→verde: `_ReceptorAplicado`, `_SinReceptorSobreTope_*`, `_TopeCero_ConReceptor`, `TestHabilitaRubros_CP28`, `TestExigeIdentificacion_CP08`, `TestValidarReceptor_RN11`.
- Desvíos: ninguno.
