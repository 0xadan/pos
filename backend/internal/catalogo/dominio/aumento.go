package dominio

import (
	"math"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// TipoAumento dice si el aumento masivo es por porcentaje o por importe fijo.
type TipoAumento string

const (
	AumentoPorcentaje TipoAumento = "PORCENTAJE"
	AumentoImporte    TipoAumento = "IMPORTE"
)

// MaxAumentoPB es el tope del aumento por porcentaje (10.000 %).
const MaxAumentoPB = 1_000_000

// FiltroAumento selecciona los productos del aumento masivo. Los filtros dados
// se combinan en Y; cero o "" = sin ese filtro (RF-13, hueco 8).
type FiltroAumento struct {
	CategoriaID int64
	RubroID     int64
	Marca       string
	ProveedorID int64
}

// Vacio dice si no hay ningún filtro.
func (f FiltroAumento) Vacio() bool {
	return f.CategoriaID == 0 && f.RubroID == 0 && strings.TrimSpace(f.Marca) == "" && f.ProveedorID == 0
}

// PedidoAumento es un aumento masivo: filtro y valor (pb si es %, centavos si
// es $). RF-13.
type PedidoAumento struct {
	Filtro        FiltroAumento
	Tipo          TipoAumento
	ValorPB       dinero.PuntosBasicos
	ValorCentavos dinero.Centavos
	// Multiplo es el redondeo elegido en la pantalla (al más cercano; 0 = sin redondear); nil = el
	// configurado, que no se aplica a un aumento en pesos (RF-40). AumentarCosto sube también el costo.
	Multiplo      *dinero.Centavos
	AumentarCosto bool
}

// CalcularCosto devuelve el costo nuevo de un aumento: mismo porcentaje o mismo importe, al centavo y sin
// redondear; un costo sin cargar (0) no cambia y una baja no pasa de 0.
func CalcularCosto(costo dinero.Centavos, p PedidoAumento) (dinero.Centavos, error) {
	if costo <= 0 {
		return costo, nil
	}
	delta := p.ValorCentavos
	if p.Tipo == AumentoPorcentaje {
		var err error
		if delta, err = dinero.AplicarPorcentaje(costo, p.ValorPB); err != nil {
			return 0, err
		}
	}
	v, err := sumar(costo, delta)
	return max(v, 0), err
}

// Validar exige al menos un filtro y un valor positivo (hueco 7).
func (p PedidoAumento) Validar() error {
	if p.Filtro.Vacio() {
		return DatosInvalidos("Elegí al menos un filtro.")
	}
	return p.validarValor()
}

func (p PedidoAumento) validarValor() error {
	switch p.Tipo {
	case AumentoPorcentaje:
		if p.ValorPB == 0 || p.ValorPB <= -10_000 || p.ValorPB > MaxAumentoPB {
			return DatosInvalidos("El porcentaje va de -99,99 % a 10.000 %, sin ser cero.")
		}
	case AumentoImporte:
		if p.ValorCentavos == 0 {
			return DatosInvalidos("El importe no puede ser cero.")
		}
		if p.ValorCentavos > dinero.MaxImporteCentavos || p.ValorCentavos < -dinero.MaxImporteCentavos {
			return DatosInvalidos("El importe del aumento puede ser hasta $100.000.000.")
		}
	default:
		return DatosInvalidos("Elegí aumento por porcentaje o por importe.")
	}
	if p.Multiplo != nil && (*p.Multiplo < 0 || *p.Multiplo > dinero.MaxImporteCentavos) {
		return DatosInvalidos("Ese redondeo no es válido.")
	}
	return nil
}

// CalcularAumento devuelve el precio nuevo: por % se suma el porcentaje (al
// centavo, mitad lejos de cero) y se redondea al múltiplo más cercano; por $
// se suma el importe, redondeado solo si se eligió un múltiplo. Una suba nunca
// deja el precio igual o más bajo por el redondeo (va el múltiplo siguiente) y
// una baja nunca termina subiéndolo. El redondeo no deja el precio por debajo
// de costo, el costo que queda después del aumento (0 = sin piso). RF-13 RF-40.
func CalcularAumento(base, costo dinero.Centavos, p PedidoAumento, multiplo dinero.Centavos) (dinero.Centavos, error) {
	if err := p.validarValor(); err != nil {
		return 0, err
	}
	if p.Multiplo != nil {
		multiplo = *p.Multiplo
	}
	var (
		v   dinero.Centavos
		err error
	)
	switch {
	case p.Tipo == AumentoPorcentaje:
		var extra dinero.Centavos
		if extra, err = dinero.AplicarPorcentaje(base, p.ValorPB); err != nil {
			return 0, err
		}
		v, err = sumar(base, extra)
	default:
		if v, err = sumar(base, p.ValorCentavos); p.Multiplo == nil {
			multiplo = 0
		}
	}
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return v, nil // el servicio lo rechaza: el precio quedaría en cero o menos
	}
	sinRedondear := v
	sube := p.ValorCentavos > 0
	if p.Tipo == AumentoPorcentaje {
		sube = p.ValorPB > 0
	}
	if sube {
		v, err = dinero.RedondearPrecioDeSuba(v, base, multiplo)
	} else {
		v, err = dinero.RedondearPrecio(v, multiplo)
	}
	if err != nil {
		return 0, err
	}
	if v, err = dinero.RespetarCosto(v, sinRedondear, costo, multiplo); err != nil {
		return 0, err
	}
	if (p.ValorPB < 0 || p.ValorCentavos < 0) && v > base {
		return base, nil
	}
	return v, nil
}

// PrecioDesdeCosto devuelve costo + margen (recargo sobre el costo, al
// centavo) redondeado al múltiplo más cercano, sin quedar por debajo del costo
// por el redondeo. RF-40.
func PrecioDesdeCosto(costo dinero.Centavos, margen dinero.PuntosBasicos, multiplo dinero.Centavos) (dinero.Centavos, error) {
	extra, err := dinero.AplicarPorcentaje(costo, margen)
	if err != nil {
		return 0, err
	}
	exacto, err := sumar(costo, extra)
	if err != nil {
		return 0, err
	}
	v, err := dinero.RedondearPrecio(exacto, multiplo)
	if err != nil {
		return 0, err
	}
	return dinero.RespetarCosto(v, exacto, costo, multiplo)
}

func sumar(a, b dinero.Centavos) (dinero.Centavos, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, dinero.ErrDesborde
	}
	return a + b, nil
}
