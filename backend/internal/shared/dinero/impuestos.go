package dinero

// DesgloseCosto es el costo de un proveedor con sus impuestos (RF-92). El
// IVA y los otros impuestos son solo para mostrar: siempre
// Neto + IVA + Otros == Final.
type DesgloseCosto struct {
	Neto  Centavos
	IVA   Centavos
	Otros Centavos
	Final Centavos
}

// CostoConImpuestos suma al precio sin IVA el IVA y otros impuestos (ambos
// sobre el neto, en puntos básicos). El final sale de un único redondeo
// (mitad lejos de cero) de neto × (1 + iva + otros); el IVA se redondea
// aparte y los otros son lo que falta para llegar al final (RF-92, RNF-12).
func CostoConImpuestos(neto Centavos, ivaPB, otrosPB PuntosBasicos) (DesgloseCosto, error) {
	if neto < 0 {
		return DesgloseCosto{}, ErrImporteNegativo
	}
	if ivaPB < 0 || ivaPB > 10_000 || otrosPB < 0 || otrosPB > 10_000 {
		return DesgloseCosto{}, ErrImporteInvalido
	}
	final, err := MultiplicarDividir(int64(neto), 10_000+int64(ivaPB)+int64(otrosPB), 10_000)
	if err != nil {
		return DesgloseCosto{}, err
	}
	iva, err := MultiplicarDividir(int64(neto), int64(ivaPB), 10_000)
	if err != nil {
		return DesgloseCosto{}, err
	}
	return DesgloseCosto{Neto: neto, IVA: Centavos(iva), Otros: Centavos(final - iva - int64(neto)), Final: Centavos(final)}, nil
}
