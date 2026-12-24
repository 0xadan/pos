package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Facturado fuera del sistema (T-NUE-102, RN-02): un total por CUIT y mes que carga el Dueño.

// MaxFacturadoExterno es el tope de un mes cargado ($ 1.000.000.000).
const MaxFacturadoExterno dinero.Centavos = 100_000_000_000

var (
	ErrFacturadoExternoInvalido = &Error{CodigoDatosInvalidos, "Revisá el mes (no puede ser futuro) y el monto."}
	ErrFacturadoExternoNoExiste = &Error{CodigoNoExiste, "No hay nada cargado en ese mes."}
)

// FacturadoExterno es lo facturado fuera del sistema en un mes ("AAAA-MM").
type FacturadoExterno struct {
	ID    int64
	CUIT  string
	Mes   string
	Monto dinero.Centavos
}

// MesesDelTope son el primer y el último mes que cuentan para la ventana (desdeExclusivo, hasta] de VentanaTope: cuenta
// todo mes que tenga algún día adentro, así la alerta nunca llega tarde.
func MesesDelTope(desdeExclusivo, hasta string) (desdeMes, hastaMes string, err error) {
	d, err := time.Parse("2006-01-02", desdeExclusivo)
	if err != nil {
		return "", "", err
	}
	h, err := time.Parse("2006-01-02", hasta)
	if err != nil {
		return "", "", err
	}
	return d.AddDate(0, 0, 1).Format("2006-01"), h.Format("2006-01"), nil
}

// ValidarFacturadoExterno exige un mes "AAAA-MM" no posterior al actual y un monto positivo.
func ValidarFacturadoExterno(mes string, monto dinero.Centavos, mesActual string) error {
	if !MesValido(mes) || mes > mesActual || monto <= 0 || monto > MaxFacturadoExterno {
		return ErrFacturadoExternoInvalido
	}
	return nil
}

// MesValido dice si es "AAAA-MM".
func MesValido(mes string) bool {
	t, err := time.Parse("2006-01", mes)
	return err == nil && t.Format("2006-01") == mes
}
