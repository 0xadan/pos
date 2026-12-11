package dominio

import (
	"time"
	"unicode/utf8"
)

// Largos máximos de los datos fiscales (decisión de T-PC3-01).
const (
	MaxDomicilio = 150
	MaxIIBB      = 30
)

// DatosFiscalesCuit son los datos fiscales editables de un CUIT.
// PuntoVenta nil = sin cargar. InicioActividades en YYYY-MM-DD.
type DatosFiscalesCuit struct {
	Domicilio         string
	InicioActividades string
	IIBB              string
	PuntoVenta        *int
	Categoria         string
}

// Validar comprueba los datos; todo es opcional. Devuelve *Error datos_invalidos.
func (d DatosFiscalesCuit) Validar() error {
	if utf8.RuneCountInString(d.Domicilio) > MaxDomicilio {
		return ErrDomicilioLargo
	}
	if utf8.RuneCountInString(d.IIBB) > MaxIIBB {
		return ErrIIBBLargo
	}
	if d.InicioActividades != "" {
		if _, err := time.Parse("2006-01-02", d.InicioActividades); err != nil {
			return ErrInicioInvalido
		}
	}
	if d.PuntoVenta != nil && (*d.PuntoVenta < 1 || *d.PuntoVenta > 99999) {
		return ErrPuntoVentaInvalido
	}
	if d.Categoria != "" && (len(d.Categoria) != 1 || d.Categoria[0] < 'A' || d.Categoria[0] > 'K') {
		return ErrCategoriaInvalida
	}
	return nil
}
