package dominio

import "time"

const duracionDia = 24 * time.Hour

// DesdeParaDesactualizado devuelve el corte: un precio actualizado antes de
// este instante está desactualizado (RF-45).
func DesdeParaDesactualizado(ahora time.Time, dias int) time.Time {
	return ahora.Add(-time.Duration(dias) * duracionDia)
}

// DiasSinCambio cuenta los días enteros (piso de 24 h) desde la última
// actualización; una fecha futura da 0.
func DiasSinCambio(actualizado, ahora time.Time) int {
	d := ahora.Sub(actualizado)
	if d <= 0 {
		return 0
	}
	return int(d / duracionDia)
}
