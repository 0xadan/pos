// T-NUE-161 (tanda 1): cuántos números saca una compra y cuántos le quedan tras una devolución. RF-100, RN-32,
// CP-138, CP-139.
//
// Contrato (archivo de producción: ofertas/dominio/sorteo_numeros.go):
//
//	func NumerosPorCompra(base, montoPorNumero dinero.Centavos, tope int) (numeros int, topeAplicado bool)
//	func QuedanTrasDevolver(tenia int, base, devuelto, montoPorNumero dinero.Centavos, tope int) int
//
// «base» es lo que cuenta de la venta (pos/dominio.BaseSorteo). topeAplicado es true solo si el tope recortó.
package dominio_test

import (
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-100 RN-32 CP-138: un número cada $10.000,00 y tope 5.
func TestSorteoNumerosPorCompra_CP138(t *testing.T) {
	for _, c := range []struct {
		base    dinero.Centavos
		numeros int
		tope    bool
	}{
		{-100, 0, false},
		{0, 0, false},
		{999_999, 0, false},
		{1_000_000, 1, false},
		{3_500_000, 3, false},
		{5_000_000, 5, false},
		{6_000_000, 5, true},
		{8_000_000, 5, true},
	} {
		n, tope := dominio.NumerosPorCompra(c.base, 1_000_000, 5)
		if n != c.numeros || tope != c.tope {
			t.Errorf("base %d: %d números, tope %v; quiero %d, %v", c.base, n, tope, c.numeros, c.tope)
		}
	}
}

// RN-32 CP-139: quedan los que corresponden a lo pagado menos todo lo devuelto; nunca suman.
func TestSorteoQuedanTrasDevolver_CP139(t *testing.T) {
	for _, c := range []struct {
		nombre         string
		tenia          int
		base, devuelto dinero.Centavos
		quiero         int
	}{
		{"de 35.000 devuelve 10.000", 3, 3_500_000, 1_000_000, 2},
		{"de 35.000 devuelve 4.000", 3, 3_500_000, 400_000, 3},
		{"con tope, de 80.000 devuelve 10.000", 5, 8_000_000, 1_000_000, 5},
		{"devuelve todo", 3, 3_500_000, 3_500_000, 0},
		{"devuelve más de lo que contaba", 2, 2_500_000, 3_000_000, 0},
		{"nunca suma", 1, 3_500_000, 0, 1},
		{"no tenía", 0, 8_000_000, 100, 0},
	} {
		if n := dominio.QuedanTrasDevolver(c.tenia, c.base, c.devuelto, 1_000_000, 5); n != c.quiero {
			t.Errorf("%s: quedan %d; quiero %d", c.nombre, n, c.quiero)
		}
	}
}
