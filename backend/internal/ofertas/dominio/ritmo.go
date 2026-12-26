package dominio

import "pos/backend/internal/shared/dinero"

// NecesitaPorDia es cuánto hay que vender por día con la oferta para ganar lo mismo que sin ella, redondeado
// hacia arriba al paso (RF-85 b, T-NUE-32): 1000 = la unidad entera, 1 = el gramo en una oferta por kilo. ok = false si no venía vendiendo o la oferta no deja margen.
func NecesitaPorDia(vendiaPorDia dinero.Milesimas, margenSin, margenCon dinero.Centavos, paso dinero.Milesimas) (dinero.Milesimas, bool) {
	if vendiaPorDia <= 0 || margenSin <= 0 || margenCon <= 0 {
		return 0, false
	}
	pasos, err := dinero.MultiplicarDividirHaciaArriba(int64(vendiaPorDia), int64(margenSin), int64(margenCon)*int64(paso))
	if err != nil {
		return 0, false
	}
	return dinero.Milesimas(pasos) * paso, true
}
