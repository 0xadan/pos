package dinero

import "math"

// RedondearPrecio redondea hacia arriba el precio de venta calculado (costo +
// margen o aumento masivo por %) al múltiplo indicado en centavos (RF-40,
// CP-43). Un precio que ya es múltiplo no cambia; con múltiplo 0 no redondea.
// Los cobros no se redondean.
func RedondearPrecio(precio, multiplo Centavos) (Centavos, error) {
	if precio < 0 {
		return 0, ErrImporteNegativo
	}
	if multiplo < 0 {
		return 0, ErrMultiploInvalido
	}
	if multiplo == 0 {
		return precio, nil
	}
	resto := precio % multiplo
	if resto == 0 {
		return precio, nil
	}
	falta := multiplo - resto
	if precio > math.MaxInt64-falta {
		return 0, ErrDesborde
	}
	return precio + falta, nil
}
