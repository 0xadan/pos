package usuarios

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"pos/backend/internal/shared/servidor"
)

// pinIncorrectoCelular es ErrPINIncorrecto al autorizar desde un celular, con los intentos que quedan antes de la espera.
type pinIncorrectoCelular struct{ quedan int }

func (pinIncorrectoCelular) Error() string { return ErrPINIncorrecto.Error() }

func (pinIncorrectoCelular) Is(objetivo error) bool { return objetivo == ErrPINIncorrecto }

// ConIntentos devuelve deDominio (la traducción de err en el módulo) sin perder los intentos que quedan en el celular.
// Para cualquier otro error, deDominio tal cual.
func ConIntentos(deDominio, err error) error {
	if p, ok := errors.AsType[pinIncorrectoCelular](err); ok {
		return fmt.Errorf("%w: %w", deDominio, p)
	}
	return deDominio
}

// ResponderBloqueado responde 429 pin_bloqueado con Retry-After si err es un
// bloqueo por PIN (RN-21). Devuelve false si no lo es. Los manejadores de todos
// los módulos lo llaman primero: el bloqueo cumple Is(ErrPINIncorrecto). También
// responde el PIN del Dueño mal puesto en un celular, con los intentos que quedan.
func ResponderBloqueado(w http.ResponseWriter, err error) bool {
	if p, ok := errors.AsType[pinIncorrectoCelular](err); ok {
		ResponderPINIncorrecto(w, p.quedan)
		return true
	}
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
