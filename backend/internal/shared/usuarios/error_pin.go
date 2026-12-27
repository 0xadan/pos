package usuarios

import (
	"errors"
	"net/http"
)

// ErrorPIN es un error de PIN ya traducido: código y mensaje de la API (RN-21) y su estado HTTP.
type ErrorPIN struct {
	Codigo  string
	Mensaje string
	Estado  int
}

// TraducirErrorPIN traduce el PIN vacío, el formato y el PIN incorrecto a su código, mensaje y estado
// (pin_requerido 409, pin_formato 400, pin_incorrecto 403). ok es false para todo lo demás, incluido el bloqueo
// (que cumple Is(ErrPINIncorrecto): se resuelve antes con ResponderBloqueado o EsBloqueo).
func TraducirErrorPIN(err error) (ErrorPIN, bool) {
	switch {
	case err == nil, EsBloqueo(err):
		return ErrorPIN{}, false
	case errors.Is(err, ErrPINRequerido):
		return ErrorPIN{"pin_requerido", ErrPINRequerido.Error(), http.StatusConflict}, true
	case errors.Is(err, ErrFormatoPIN):
		return ErrorPIN{"pin_formato", ErrFormatoPIN.Error(), http.StatusBadRequest}, true
	case errors.Is(err, ErrPINIncorrecto):
		return ErrorPIN{"pin_incorrecto", ErrPINIncorrecto.Error(), http.StatusForbidden}, true
	}
	return ErrorPIN{}, false
}
