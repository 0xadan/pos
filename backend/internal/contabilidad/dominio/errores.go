// Package dominio tiene las entidades y reglas de contabilidad: turno de caja
// (documento maestro 7.2, CAJA_TURNO; RF-20) y el cálculo de Más usados
// (RF-63). No importa infraestructura: ni base, ni HTTP, ni JSON (RNF-07).
package dominio

// Error es un error de contabilidad con código de API y mensaje para el
// cajero (rioplatense, corto y sin jerga). El detalle técnico va al log.
type Error struct {
	Codigo  string
	Mensaje string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Mensaje }

// CodigoDatosInvalidos es el código de API de un dato mal cargado (400).
const CodigoDatosInvalidos = "datos_invalidos"

// Errores fijos del turno de caja. Se comparan con errors.Is (identidad).
var (
	ErrFondoInvalido = &Error{CodigoDatosInvalidos, "El fondo fijo tiene que ser un importe entre $0 y $100.000.000."}
	ErrTurnoAbierto  = &Error{"turno_abierto", "La caja ya está abierta."}
	ErrSinTurno      = &Error{"sin_turno", "Abrí la caja con F antes de vender."}
	ErrFaltaDueno    = &Error{"falta_dueno", "Primero configurá el PIN del Dueño."}
)
