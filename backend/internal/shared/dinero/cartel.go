package dinero

// Cuentas de los carteles de ofertas (RF-16, T-PC6-18). Los redondeos viven
// acá y en ningún otro paquete: ofertas/dominio no divide importes.

// PorcentajeHaciaAbajo devuelve el ahorro como porcentaje entero de lo que
// costaba antes, truncado hacia cero: 33,99 % es 33. antes tiene que ser
// positivo.
func PorcentajeHaciaAbajo(ahorro, antes Centavos) (int64, error) {
	return MultiplicarDividirHaciaCero(int64(ahorro), 100, int64(antes))
}

// PrecioCadaUna devuelve el precio de cada unidad de una oferta por cantidad:
// precio / n, mitad lejos de cero. n tiene que ser positivo y el precio no
// negativo.
func PrecioCadaUna(precio Centavos, n int64) (Centavos, error) {
	if precio < 0 {
		return 0, ErrPrecioInvalido
	}
	v, err := MultiplicarDividir(int64(precio), 1, n)
	return Centavos(v), err
}

// PrecioMedida es un precio llevado a una medida de referencia: por 1000
// unidades de medida (kg o l) y por 100 (100 g o 100 ml).
type PrecioMedida struct {
	PorMil  Centavos
	PorCien Centavos
}

// PrecioPorMedida lleva el precio de una cantidad con la medida dada (g o ml,
// N × contenido) al precio por 1000 y por 100, una sola división cada uno y
// mitad lejos de cero. medida tiene que ser positiva y el precio no negativo.
func PrecioPorMedida(precio Centavos, medida int64) (PrecioMedida, error) {
	if precio < 0 {
		return PrecioMedida{}, ErrPrecioInvalido
	}
	mil, err := MultiplicarDividir(int64(precio), 1000, medida)
	if err != nil {
		return PrecioMedida{}, err
	}
	cien, err := MultiplicarDividir(int64(precio), 100, medida)
	if err != nil {
		return PrecioMedida{}, err
	}
	return PrecioMedida{PorMil: Centavos(mil), PorCien: Centavos(cien)}, nil
}
