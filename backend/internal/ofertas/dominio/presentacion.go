package dominio

import "strconv"

// Presentacion escribe el contenido neto de un producto para el cartel: «500 g», «1,5 kg»,
// «250 ml», «1,5 L». contenido está en g o ml (1 = 1 g o 1 ml); a partir de 1000 pasa a kg o L.
func Presentacion(contenido int64, unidad string) string {
	chica, grande := " g", " kg"
	if unidad == "ML" {
		chica, grande = " ml", " L"
	}
	if contenido < 1000 {
		return strconv.FormatInt(contenido, 10) + chica
	}
	return decimal(contenido) + grande
}
