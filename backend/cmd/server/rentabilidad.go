package main

import (
	posdom "pos/backend/internal/pos/dominio"
)

// T-PC5-06 (RF-22): config/rentabilidad.json con los umbrales del mapa de productos y del aviso de comisión (RN-26).
// Sin el archivo rigen los valores iniciales; los campos ausentes toman el valor
// inicial y uno inválido o desconocido hace usar los valores iniciales y queda en
// el registro (ADR 0075).
func decodificarConfigRentabilidad(b []byte) (posdom.ConfigRentabilidad, error) {
	return decodificarJSON(b, "rentabilidad.json", posdom.ConfigRentabilidadPorDefecto())
}

func cargarConfigRentabilidad(ruta string) (posdom.ConfigRentabilidad, error) {
	return cargarJSON(ruta, "rentabilidad", "rentabilidad.json", posdom.ConfigRentabilidadPorDefecto())
}
