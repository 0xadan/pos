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

// CodigoSinPermiso es el mismo código que da una ruta vedada al Cajero (shared/permisos): 403.
const CodigoSinPermiso = "sin_permiso"

// Errores de certificado y datos.
var (
	ErrNoEsPEM             = &Error{CodigoDatosInvalidos, "El archivo tiene que estar en formato PEM (texto, no binario)."}
	ErrCertificadoInvalido = &Error{CodigoDatosInvalidos, "No se pudo leer el certificado."}
	ErrClaveInvalida       = &Error{CodigoDatosInvalidos, "No se pudo leer la clave privada (tiene que ser RSA)."}
	ErrClaveConFrase       = &Error{CodigoDatosInvalidos, "La clave tiene frase de paso. Cargá una clave sin frase."}
	ErrParNoCoincide       = &Error{CodigoDatosInvalidos, "Esa clave no es la de este certificado."}
	ErrCuitDistinto        = &Error{CodigoDatosInvalidos, "Ese certificado es de otro CUIT."}
	ErrCertificadoVencido  = &Error{CodigoDatosInvalidos, "Ese certificado ya está vencido."}
	// ErrCertificadoAunNoVigente: el NotBefore del certificado es futuro.
	ErrCertificadoAunNoVigente = &Error{CodigoDatosInvalidos, "Ese certificado todavía no está vigente."}
)

// ServicioWSFE es el único servicio de ARCA cuyo TA maneja el sistema.
const ServicioWSFE = "wsfe"

// Errores de servicio y de certificado frente a ARCA.
var (
	ErrServicioNoSoportado     = &Error{"servicio_no_soportado", "Ese servicio de ARCA no está soportado."}
	ErrCertificadoNoAutorizado = &Error{"certificado_no_autorizado", "El certificado no está autorizado para facturar en ARCA."}
	ErrCertificadoDanado       = &Error{"certificado_danado", "Certificado o clave dañados; cargalos de nuevo."}
)

// Errores de datos fiscales.
var (
	ErrPuntoVentaInvalido = &Error{CodigoDatosInvalidos, "El punto de venta tiene que estar entre 1 y 99999."}
	ErrCategoriaInvalida  = &Error{CodigoDatosInvalidos, "La categoría tiene que ser una letra de la A a la K."}
	ErrDomicilioLargo     = &Error{CodigoDatosInvalidos, "El domicilio es demasiado largo (máximo 150 letras)."}
	ErrIIBBLargo          = &Error{CodigoDatosInvalidos, "El número de IIBB es demasiado largo (máximo 30)."}
	ErrInicioInvalido     = &Error{CodigoDatosInvalidos, "El inicio de actividades no es una fecha válida (AAAA-MM-DD)."}
)

// Códigos de API de la configuración fiscal (T-PC3-01, tanda 2).
const (
	CodigoNoExiste       = "no_existe"
	CodigoPINRequerido   = "pin_requerido"
	CodigoPINIncorrecto  = "pin_incorrecto"
	CodigoPINFormato     = "pin_formato"
	CodigoFaltaDueno     = "falta_dueno"
	CodigoCuitDeBaja     = "cuit_de_baja"
	CodigoSinCertificado = "sin_certificado"
)

// Errores de configuración fiscal.
var (
	ErrCuitNoExiste   = &Error{CodigoNoExiste, "Ese CUIT no existe."}
	ErrCuitDeBaja     = &Error{CodigoCuitDeBaja, "Ese CUIT está dado de baja."}
	ErrSinCertificado = &Error{CodigoSinCertificado, "Ese CUIT todavía no tiene certificado cargado."}
	ErrPINRequerido   = &Error{CodigoPINRequerido, "Ingresá el PIN del Dueño."}
	ErrPINIncorrecto  = &Error{CodigoPINIncorrecto, "El PIN del Dueño no coincide."}
	ErrPINFormato     = &Error{CodigoPINFormato, "El PIN tiene que tener entre 4 y 6 números."}
	ErrFaltaDueno     = &Error{CodigoFaltaDueno, "Falta configurar el PIN del Dueño."}
	// ErrFacturasAtrasadas: al guardar saldrían solas facturas de cobros anteriores; hay que confirmarlo.
	ErrFacturasAtrasadas = &Error{"facturas_atrasadas", "Van a salir facturas atrasadas. Hay que confirmarlo."}
)
