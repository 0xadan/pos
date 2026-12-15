package dominio

// CodigoDatosInvalidos es el código de un error de validación de la oferta.
const CodigoDatosInvalidos = "datos_invalidos"

// Error es un error de dominio con código estable y mensaje para el usuario.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

func datosInvalidos(mensaje string) error {
	return &Error{Codigo: CodigoDatosInvalidos, Mensaje: mensaje}
}
