package dominio

import "pos/backend/internal/shared/dinero"

// NumerosPorCompra dice cuántos números saca lo que cuenta de una venta (división entera) y si el tope recortó
// (RN-32, CP-138).
func NumerosPorCompra(base, montoPorNumero dinero.Centavos, tope int) (numeros int, topeAplicado bool) {
	if base <= 0 || montoPorNumero <= 0 || tope <= 0 {
		return 0, false
	}
	q := int64(base) / int64(montoPorNumero)
	if q > int64(tope) {
		return tope, true
	}
	return int(q), false
}

// QuedanTrasDevolver dice cuántos números le quedan a una venta que tenía «tenia» cuando de su base ya se devolvió
// «devuelto» en total. Nunca suma (CP-139).
func QuedanTrasDevolver(tenia int, base, devuelto, montoPorNumero dinero.Centavos, tope int) int {
	n, _ := NumerosPorCompra(base-devuelto, montoPorNumero, tope)
	return max(0, min(tenia, n))
}
