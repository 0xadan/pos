package dominio

import "pos/backend/internal/shared/dinero"

// NecesitaPorDia es cuánto hay que vender por día con la oferta para ganar lo mismo que sin ella, redondeado
// hacia arriba a la unidad (RF-85 b, T-NUE-32). ok = false si no venía vendiendo o la oferta no deja margen.
func NecesitaPorDia(vendiaPorDia dinero.Milesimas, margenSin, margenCon dinero.Centavos) (dinero.Milesimas, bool) {
	if vendiaPorDia <= 0 || margenSin <= 0 || margenCon <= 0 {
		return 0, false
	}
	unidades, err := dinero.MultiplicarDividirHaciaArriba(int64(vendiaPorDia), int64(margenSin), int64(margenCon)*1000)
	if err != nil {
		return 0, false
	}
	return dinero.Milesimas(unidades * 1000), true
}
