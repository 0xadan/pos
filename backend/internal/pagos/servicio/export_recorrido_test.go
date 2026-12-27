package servicio

import "time"

// TopeRecorridoCobros cambia el tope de una puesta al día y devuelve cómo reponerlo.
func TopeRecorridoCobros(d time.Duration) func() {
	antes := topeRecorridoCobros
	topeRecorridoCobros = d
	return func() { topeRecorridoCobros = antes }
}
