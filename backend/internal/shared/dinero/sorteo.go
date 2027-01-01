package dinero

import (
	"math"
	"math/bits"
)

// VentasDeMas dice cuánto hay que vender de más para cubrir un costo con ese margen sobre las ventas, hacia arriba al
// peso (RF-100). ok es false sin margen (0 o menos) o si el resultado no entra.
func VentasDeMas(costo Centavos, margen PuntosBasicos) (Centavos, bool) {
	if margen <= 0 || margen > math.MaxInt64/100 {
		return 0, false
	}
	if costo <= 0 {
		return 0, true
	}
	hi, lo := bits.Mul64(uint64(costo), 10_000)
	divisor := uint64(margen) * 100 // el cociente queda en pesos enteros
	if hi >= divisor {
		return 0, false
	}
	pesos, resto := bits.Div64(hi, lo, divisor)
	if resto > 0 {
		pesos++
	}
	if pesos > math.MaxInt64/100 {
		return 0, false
	}
	return Centavos(pesos * 100), true
}
