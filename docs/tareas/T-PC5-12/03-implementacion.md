# Implementación — T-PC5-12

Hecho según `02-plan.md` (sin migración; ADR 0060).

## Desvíos del plan
- `http/combos.go` nuevo (el plan decía `rutas.go` y `salida.go`); `rutas.go` solo registra las rutas.
- `pos/servicio.RentabilidadOferta(ctx, ofertaID, disparadores, margenPB)`: lleva disparadores y margen porque el conjunto y el piso no se calculan sin ellos.
- `ImportesVentas` suma `TuvoPagosDigitales` (para `comision_tipo`) y `ResultadoVentas` lleva los avisos de comisión.
- Dos pruebas de `ofertas/servicio/combos_test.go` corregidas (un "Remate" que sí dejaba margen; tickets repuestos).
- Pruebas de AD-8 y AD-7: `Escritor().Conn()` con timeout detecta la transacción abierta; `EXPLAIN` sobre las consultas del plan.

## Revisión F4 (1 ronda)
Dinero, datos, pruebas (9 mutaciones, 0 vivas) y alcance: sin bloqueantes. Importantes resueltos: invariante comentado en `combos.go`; devoluciones sin líneas, conjunto e índice de `oferta_aviso` anotados como limitaciones en el ADR 0060.
