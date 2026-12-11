# Implementación: T-PC2-07

## Tanda 1: dominio (pruebas escritas, estado ROJO)
Solo archivos de prueba; no se tocó código de producción. No se actualizó ninguna prueba vieja: las que afirman "no repetir el medio" usan EFECTIVO/FIADO y siguen vigentes (también el vector `testdata/dinero/cobro.json`).

| Prueba | Cubre | Rojo por |
| :--- | :--- | :--- |
| `TestValidarCobroVenta_MixtoDigitalPorCuenta` (`contabilidad/dominio/clientes_test.go`) | RF-06, RF-08, RN-04, RN-12 | Aserción: hoy rechaza repetir QR/Transf con otra cuenta ("No podés repetir el mismo medio") |
| `TestValidarCobroConCuentas_MixtoYRestante` (`pos/dominio/cobro_test.go`) | RF-06, RF-53, RN-04, RN-08, Nota 1 | `ValidarCobroConCuentas`: aserción (repite medio por cuenta). `ValidarCobroRestante`/`TramoPrevio`: símbolo inexistente (compila con stub temporal, retirado) |
| `TestEmparejarTransferenciaManual` (`pagos/dominio/cobro_recibido_test.go`) | RN-03, RN-23, CU-01, CP-06, Nota 4 | Símbolos inexistentes (no compila) |
| `cobro.test.ts` bloque "cobro mixto digital" | RF-06, RF-08, RF-53, RN-04 | 7 fallos: aserción (repetir por cuenta) y export inexistente |
| `ticket.test.ts` bloque "pagos parciales" | RF-06, CP-05, CP-36 | 3 fallos: claves sin mapear y `cobroHabilitado` inexistente |
| `cobrosRecibidos.test.ts` bloque "vinculado" | RF-80, RN-23, RN-12 | 3 fallos: `etiquetaVinculoCobro` inexistente y suena con `pagoId` |

### Firmas que esperan las pruebas
Go, `pos/dominio/cobro.go`:
- `type TramoPrevio struct { Medio MedioPago; CuentaCobroID int64; MontoCentavos dinero.Centavos; PasadoManual bool }`
- `func ValidarCobroRestante(v *Venta, previos []TramoPrevio, tramos []TramoCobro, fiadoEnabled bool, cuentas map[int64]CuentaCobro) (ResumenCobro, error)`: exige `VentaEsperandoPago` (si no, `ErrTransicionInvalida`); restante = total - previos no `PasadoManual`; (medio, cuenta) y máximo 5 cuentan previos no `PasadoManual` + tramos.
- `ValidarCobroConCuentas` y `contabilidad.ValidarCobroVenta`: repetición por (medio, cuenta) para digitales (EFECTIVO/FIADO nunca) y máximo 5 tramos.

Go, `pagos/dominio/cobro_recibido.go` (función pura, vale para los dos sentidos):
- `type PagoTransferenciaManual struct { ID, CuentaCobroID int64; Monto dinero.Centavos; InicioCobro, CreadoEn time.Time }`
- `type VentanaVinculo struct{ Antes, Despues time.Duration }`; `type ParVinculo struct{ PagoID, CobroID int64 }`
- `type ResultadoVinculo struct { Pares []ParVinculo; ARevisar []int64 }` (ARevisar ordenado por ID)
- `func EmparejarTransferenciaManual(pagos []PagoTransferenciaManual, cobros []CobroRecibido, v VentanaVinculo) ResultadoVinculo`: cobro `Recibido` sin `PagoID`, tipo CVU/ENVIO_MP, misma cuenta y monto, `FechaPago` en `[InicioCobro-Antes, CreadoEn+Despues]` (bordes incluidos); `ARevisar` sin `PagoID` solo es competidor (nunca se vincula ni se devuelve); par solo si 1 pago y 1 cobro mutuamente únicos; si no, los `Recibido` ambiguos van a `ARevisar`.

Frontend:
- `cobro.ts`: `MAX_TRAMOS_COBRO = 5`; `PagoParcialCobro { medio; cuentaCobroId: number | null; montoCentavos; pasadoManual? }`; `restanteCobro(total, parciales)`; `maxTramosEditables(parciales)`; `validarCobro({..., pagosParciales?})` con las reglas del Go.
- `ticket.ts`: `GET /api/caja/ticket` devuelve `pagos_parciales`, `restante_centavos`, `cobro_abierto` como hermanos de `venta`; `obtener()` los mapea a `pagosParciales`, `restanteCentavos`, `cobroAbierto` (sin claves si no vienen); `cobroHabilitado(venta | null): { habilitado, montoCentavos }`.
- `cobrosRecibidos.ts`: `etiquetaVinculoCobro(c, numeroVenta | null): string | null` ("vinculado a la venta N" / "A revisar · vinculado a la venta N"); `evaluarAvisoCobrosNuevos` no suena con `pagoId`.

Decisiones a confirmar: el número de venta del vínculo no está en `CobroRecibido` (solo `pagoId`); la prueba lo recibe por parámetro (Tanda 2/3 decide si el WS agrega `venta_numero`).

### Tanda 1: resultado F3 (VERDE)
- `pos/dominio/cobro.go`: `ValidarCobroConCuentas` y `ValidarCobroRestante` comparten `validarCobroTramos`; `TramoPrevio`, `MaxTramosCobro = 5`, regla (medio, cuenta) solo para digitales (EFECTIVO/FIADO nunca se repiten).
- `contabilidad/dominio/clientes.go`: `ValidarCobroVenta` con máx. 5 tramos y repetición por (medio, cuenta).
- `pagos/dominio/cobro_recibido.go`: `EmparejarTransferenciaManual` y tipos, función pura.
- Corridas: `go build`, `go vet` y `go test` de contabilidad, pos y pagos en verde. Sin desvíos del plan; no hizo falta tocar llamadores.
- Extra: `ValidarCobroRestante` rechaza si el restante es <= 0 ("Esta venta ya no tiene saldo para cobrar").

### Tanda 1 (TS): resultado F3 (VERDE)
- `cobro.ts`: `MAX_TRAMOS_COBRO`, `PagoParcialCobro`, `restanteCobro`, `maxTramosEditables`; `validarCobro` con `pagosParciales`, unicidad (medio, cuenta) solo para digitales y máx. 5.
- `ticket.ts`: `obtener()` mapea `pagos_parciales`/`restante_centavos`/`cobro_abierto` (solo si vienen); `cobroHabilitado(venta)`.
- `cobrosRecibidos.ts`: `etiquetaVinculoCobro`; los cobros con `pagoId` no suenan. Corridas: vitest 1645/1645, svelte-check 0 errores. Sin desvíos.
