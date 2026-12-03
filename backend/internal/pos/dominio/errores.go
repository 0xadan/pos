// Package dominio contiene las entidades, máquinas de estados y reglas puras
// del módulo pos (ticket, ítems y validaciones). No importa infraestructura,
// adaptadores ni otros módulos de negocio (RNF-07, RNF-08).
package dominio

// Error es un error de dominio de caja con código de API y mensaje corto en
// español rioplatense para el cajero. El detalle técnico va solo al log.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// Códigos de API del módulo pos.
const (
	CodigoDatosInvalidos      = "datos_invalidos"
	CodigoNoExiste            = "no_existe"
	CodigoCodigoInexistente   = "codigo_inexistente"
	CodigoSinTurno            = "sin_turno"
	CodigoNoDisponible        = "no_disponible"
	CodigoTransicionInvalida  = "transicion_invalida"
	CodigoCodigoBarraRepetido = "codigo_barra_repetido"
	CodigoFaltaDueno          = "falta_dueno"
)

// Errores fijos de caja y ticket. Se comparan con errors.Is (identidad).
var (
	ErrNoExiste            = &Error{CodigoNoExiste, "Eso no existe en el ticket."}
	ErrCodigoInexistente   = &Error{CodigoCodigoInexistente, "Ese código no existe."}
	ErrSinTurno            = &Error{CodigoSinTurno, "Abrí la caja con F antes de vender."}
	ErrNoDisponible        = &Error{CodigoNoDisponible, "Los pesables por código llegan en una próxima versión."}
	ErrTransicionInvalida  = &Error{CodigoTransicionInvalida, "No se puede hacer ese cambio en el estado actual de la venta."}
	ErrCodigoBarraRepetido = &Error{CodigoCodigoBarraRepetido, "Ese código de barras ya está cargado."}
	ErrFaltaDueno          = &Error{CodigoFaltaDueno, "Primero configurá el PIN del Dueño."}
)

// DatosInvalidos devuelve un error datos_invalidos con un mensaje claro para el cajero.
func DatosInvalidos(mensaje string) *Error {
	return &Error{CodigoDatosInvalidos, mensaje}
}
