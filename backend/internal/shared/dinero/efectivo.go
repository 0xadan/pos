package dinero

// RedondearEfectivo redondea hacia abajo, a favor del cliente, el importe que
// se paga en efectivo al múltiplo indicado en centavos (RF-40, CP-43). Con
// múltiplo 0, o un importe menor que el múltiplo, no redondea.
// diferencia = redondeado − importe (nunca positiva).
func RedondearEfectivo(importe, multiplo Centavos) (redondeado, diferencia Centavos, err error) {
	if importe < 0 {
		return 0, 0, ErrImporteNegativo
	}
	if multiplo < 0 {
		return 0, 0, ErrMultiploInvalido
	}
	if multiplo == 0 || importe < multiplo {
		return importe, 0, nil
	}
	redondeado = importe - importe%multiplo
	return redondeado, redondeado - importe, nil
}
