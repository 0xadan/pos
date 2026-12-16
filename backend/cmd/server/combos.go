package main

import (
	ofdom "pos/backend/internal/ofertas/dominio"
)

// T-PC5-12 (RF-85 a): config/combos.json con los umbrales de los combos sugeridos. Sin el archivo
// rigen los valores iniciales; los campos ausentes toman el valor inicial y uno inválido o
// desconocido corta el arranque.
func decodificarConfigCombos(b []byte) (ofdom.ConfigCombos, error) {
	return decodificarJSON(b, "combos.json", ofdom.ConfigCombosPorDefecto())
}

func cargarConfigCombos(ruta string) (ofdom.ConfigCombos, error) {
	return cargarJSON(ruta, "combos", "combos.json", ofdom.ConfigCombosPorDefecto())
}
