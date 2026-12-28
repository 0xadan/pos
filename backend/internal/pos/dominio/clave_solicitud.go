package dominio

import "pos/backend/internal/shared/solicitud"

// ValidarClaveSolicitud exige la clave común (shared/solicitud). nil vale: sin clave (ADR 0084).
func ValidarClaveSolicitud(clave *string) error {
	if clave != nil && !solicitud.ClaveValida(*clave) {
		return DatosInvalidos("La clave de la solicitud no es válida.")
	}
	return nil
}
