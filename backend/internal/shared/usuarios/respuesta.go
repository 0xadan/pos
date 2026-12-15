package usuarios

import (
	"errors"
	"net/http"
	"strconv"

	"pos/backend/internal/shared/servidor"
)

// ResponderBloqueado responde 429 pin_bloqueado con Retry-After si err es un
// bloqueo por PIN (RN-21). Devuelve false si no lo es. Los manejadores de todos
// los módulos lo llaman primero: el bloqueo cumple Is(ErrPINIncorrecto).
func ResponderBloqueado(w http.ResponseWriter, err error) bool {
	var bloq ErrPINBloqueado
	if !errors.As(err, &bloq) {
		return false
	}
	seg := int((bloq.Espera + 999_999_999) / 1_000_000_000)
	if seg < 1 {
		seg = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(seg))
	servidor.ResponderError(w, http.StatusTooManyRequests, "pin_bloqueado",
		"Demasiados intentos. Probá de nuevo en "+strconv.Itoa(minutos(seg))+" min.")
	return true
}

// EsBloqueo dice si err es un bloqueo por PIN; los adaptadores lo devuelven
// sin traducir para que llegue al manejador.
func EsBloqueo(err error) bool {
	var bloq ErrPINBloqueado
	return errors.As(err, &bloq)
}
