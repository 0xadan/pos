package dinero

import "math"

// RedondearPrecio redondea el precio de venta calculado (costo + margen,
// aumento masivo por %, precio de oferta) al múltiplo más cercano indicado en
// centavos; la mitad exacta va hacia arriba (RF-40, CP-43). Un precio mayor que
// cero nunca queda en 0: como mínimo es un múltiplo. Un precio que ya es
// múltiplo no cambia; con múltiplo 0 no redondea. Los cobros no se redondean.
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
	if resto < falta && precio > multiplo {
		return precio - resto, nil
	}
	if precio > math.MaxInt64-falta {
		return 0, ErrDesborde
	}
	return precio + falta, nil
}

// RedondearPrecioDeSuba es RedondearPrecio para un precio que sube desde
// anterior (aumento masivo, costo nuevo): si el múltiplo más cercano no supera
// a anterior, va el primer múltiplo mayor, así una suba nunca deja el precio
// igual ni más bajo (RF-40). Con múltiplo 0 no redondea.
func RedondearPrecioDeSuba(precio, anterior, multiplo Centavos) (Centavos, error) {
	v, err := RedondearPrecio(precio, multiplo)
	if err != nil || multiplo == 0 || v > anterior {
		return v, err
	}
	if anterior < 0 {
		return 0, ErrImporteNegativo
	}
	falta := multiplo - anterior%multiplo
	if anterior > math.MaxInt64-falta {
		return 0, ErrDesborde
	}
	return anterior + falta, nil
}

// RespetarCosto es el piso del redondeo (RF-40): si redondear dejó el precio por
// debajo del costo, cuando sin redondear no lo estaba, va el primer múltiplo
// igual o mayor al costo. Sin costo cargado (0) o sin redondeo no hay piso. Un
// precio que ya era menor que el costo antes de redondear queda como está.
func RespetarCosto(redondeado, sinRedondear, costo, multiplo Centavos) (Centavos, error) {
	if multiplo <= 0 || costo <= 0 || redondeado >= costo || sinRedondear < costo {
		return redondeado, nil
	}
	resto := costo % multiplo
	if resto == 0 {
		return costo, nil
	}
	if costo > math.MaxInt64-(multiplo-resto) {
		return 0, ErrDesborde
	}
	return costo + (multiplo - resto), nil
}
