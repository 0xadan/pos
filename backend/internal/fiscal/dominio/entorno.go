package dominio

import (
	"errors"
	"fmt"
)

// Modos de POS_ARCA (RF-09, RF-10; T-PC6-16).
const (
	EntornoHomologacion = "homologacion"
	EntornoProduccion   = "produccion"
	EntornoFalso        = "falso"
)

// ErrEntornoARCA es la raíz de todo error de entorno de ARCA.
var ErrEntornoARCA = errors.New("entorno de ARCA incompatible con la base")

// ErrEntornoDesconocidoProduccion: base de una versión anterior (sin entorno
// guardado) que se quiere usar en producción.
var ErrEntornoDesconocidoProduccion = fmt.Errorf("%w: base de una versión anterior en producción", ErrEntornoARCA)

// ErrEntornoDistinto: el entorno guardado no coincide con el actual.
type ErrEntornoDistinto struct {
	Guardado, Actual string
}

func (e *ErrEntornoDistinto) Error() string {
	return fmt.Sprintf("%s: guardado %q, actual %q", ErrEntornoARCA, e.Guardado, e.Actual)
}

func (e *ErrEntornoDistinto) Unwrap() error { return ErrEntornoARCA }

func entornoValido(m string) bool {
	return m == EntornoHomologacion || m == EntornoProduccion || m == EntornoFalso
}

// DecidirEntornoARCA decide si el arranque puede seguir y si hay que
// registrar el entorno actual. guardado vacío = base de una versión anterior.
func DecidirEntornoARCA(guardado string, virgen bool, actual string) (registrar bool, err error) {
	if !entornoValido(actual) {
		return false, fmt.Errorf("%w: modo desconocido %q", ErrEntornoARCA, actual)
	}
	if guardado == actual {
		return false, nil
	}
	if virgen {
		return true, nil
	}
	if guardado == "" {
		if actual == EntornoProduccion {
			return false, ErrEntornoDesconocidoProduccion
		}
		return true, nil
	}
	return false, &ErrEntornoDistinto{Guardado: guardado, Actual: actual}
}

// MensajeEntornoARCA devuelve el texto para el usuario (rioplatense, corto).
func MensajeEntornoARCA(err error) string {
	if errors.Is(err, ErrEntornoDesconocidoProduccion) {
		return "La base tiene comprobantes o cobros pendientes de prueba de ARCA (de una versión anterior) y no se puede usar en producción. " +
			"Usá una instalación nueva o un backup de antes de toda prueba fiscal (docs/runbooks/produccion-arca.md, paso 1)."
	}
	var d *ErrEntornoDistinto
	if errors.As(err, &d) {
		switch {
		case d.Actual == EntornoProduccion:
			return fmt.Sprintf("La base tiene comprobantes o cobros pendientes de prueba de ARCA (%s) y no se puede usar en producción. "+
				"Usá una instalación nueva o un backup de antes de toda prueba fiscal (docs/runbooks/produccion-arca.md, paso 1).", d.Guardado)
		case d.Guardado == EntornoProduccion:
			return fmt.Sprintf("La base tiene comprobantes de producción de ARCA y POS_ARCA=%s. "+
				"Arrancá con POS_ARCA=produccion; para probar usá otra carpeta de datos o pos-server homologacion.", d.Actual)
		default:
			return fmt.Sprintf("La base tiene comprobantes emitidos con POS_ARCA=%s y ahora es %s. "+
				"Volvé a arrancar con POS_ARCA=%s o usá otra carpeta de datos.", d.Guardado, d.Actual, d.Guardado)
		}
	}
	return "El modo de ARCA no es válido. Usá homologacion, produccion o falso."
}
