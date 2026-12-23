package dominio

// maxClaveSolicitud es el largo máximo de la clave por envío de una devolución (ADR 0084).
const maxClaveSolicitud = 100

// ValidarClaveSolicitud exige una clave de 1 a 100 caracteres ASCII visibles (un UUID). nil vale: sin clave.
func ValidarClaveSolicitud(clave *string) error {
	if clave == nil {
		return nil
	}
	valida := len(*clave) >= 1 && len(*clave) <= maxClaveSolicitud
	for i := 0; valida && i < len(*clave); i++ {
		valida = (*clave)[i] > ' ' && (*clave)[i] <= '~'
	}
	if !valida {
		return DatosInvalidos("La clave de la solicitud no es válida.")
	}
	return nil
}
