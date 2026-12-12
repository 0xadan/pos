# Revisión de dinero T-PC3-06

Diff `023d059..HEAD`. Reglas: CLAUDE.md "Dinero en centavos", RN-06, RF-40.

## BLOQUEANTE
Ninguno.

## IMPORTANTE
Ninguno.

## MENOR
1. `backend/internal/fiscal/dominio/qr.go:29`: `URLQR` no valida `MontoCentavos > 0`. Con 0 o negativo arma un QR con `"importe":0.00` o `-1.00`. Un comprobante con CAE nunca debería tener ese monto (wsfe lo rechaza antes), pero conviene devolver `ErrQRIncompleto`. Es defensivo, no cambia ningún cálculo.
2. `frontend/src/lib/whatsapp.ts` (`urlWhatsAppFactura`): valida entero seguro, pero acepta importes <= 0. Mismo criterio que el punto 1. Es opcional.

## Verificado sin hallazgos
- El QR arma el importe con `dinero.FormatearPunto(c.MontoCentavos)` (`qr.go:45`). El resultado es "1234.56", sin float, y el test cubre 4950.00 y 1234.56.
- La Factura C imprime `TOTAL` con `dinero.FormatearImpreso` (`hardware/dominio/factura.go:100`). No hay redondeo ni cuenta: toma `MontoCentavos` tal cual desde el comprobante (`fuente.go:135`).
- La API expone `monto_centavos` como `int64` (`fiscal/adaptadores/http/comprobantes.go:19`). El frontend lo mapea a `montoCentavos` entero (`comprobantesApi.ts`).
- El texto de WhatsApp usa `formatearPantalla(centavos)` con `exigirEnteroSeguro`. No usa `parseFloat`, `toFixed` ni `Intl` con floats.
- `ComprobantesVenta.svelte` muestra el importe con `formatearPantalla`.
- Fuera de `shared/dinero` no hay `math.Round`, división flotante ni `float` en el código nuevo (grep sobre el diff sin tests). Los `Sprintf` nuevos solo formatean punto de venta y número.
- No hay prorrateo ni recargo nuevos en esta tarea. La entrega y la migración 0023 no tocan importes.
