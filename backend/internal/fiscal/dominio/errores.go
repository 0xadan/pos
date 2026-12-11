// Package dominio contiene las entidades y reglas puras del módulo fiscal.
// No importa infraestructura ni otros módulos de negocio (RNF-07, RNF-08).
package dominio

// Error es un error de dominio con código de API y mensaje para el usuario.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// Is compara por código y mensaje.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e != nil && t != nil && e.Codigo == t.Codigo && e.Mensaje == t.Mensaje
}

// CodigoDatosInvalidos es el código de API de los datos mal cargados.
const CodigoDatosInvalidos = "datos_invalidos"

// Errores de certificado y datos.
var (
	ErrNoEsPEM             = &Error{CodigoDatosInvalidos, "El archivo tiene que estar en formato PEM (texto con BEGIN y END)."}
	ErrCertificadoInvalido = &Error{CodigoDatosInvalidos, "No se pudo leer el certificado."}
	ErrClaveInvalida       = &Error{CodigoDatosInvalidos, "No se pudo leer la clave privada (tiene que ser RSA)."}
	ErrClaveConFrase       = &Error{CodigoDatosInvalidos, "La clave tiene frase de paso. Cargá una clave sin frase."}
	ErrParNoCoincide       = &Error{CodigoDatosInvalidos, "Esa clave no es la de este certificado."}
	ErrCuitDistinto        = &Error{CodigoDatosInvalidos, "Ese certificado es de otro CUIT."}
	ErrCertificadoVencido  = &Error{CodigoDatosInvalidos, "Ese certificado ya está vencido."}
)

// Errores de datos fiscales.
var (
	ErrPuntoVentaInvalido = &Error{CodigoDatosInvalidos, "El punto de venta tiene que estar entre 1 y 99999."}
	ErrCategoriaInvalida  = &Error{CodigoDatosInvalidos, "La categoría tiene que ser una letra de la A a la K."}
	ErrDomicilioLargo     = &Error{CodigoDatosInvalidos, "El domicilio es demasiado largo (máximo 150 letras)."}
	ErrIIBBLargo          = &Error{CodigoDatosInvalidos, "El número de IIBB es demasiado largo (máximo 30)."}
	ErrInicioInvalido     = &Error{CodigoDatosInvalidos, "El inicio de actividades no es una fecha válida (AAAA-MM-DD)."}
)
