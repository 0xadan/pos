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
		if p.ValorPB < 1 || p.ValorPB > MaxAumentoPB {
			return DatosInvalidos("El porcentaje tiene que ser mayor que 0% y hasta 10.000%.")
		}
	case AumentoImporte:
		if p.ValorCentavos <= 0 {
			return DatosInvalidos("El importe tiene que ser mayor que cero.")
		}
		if p.ValorCentavos > dinero.MaxImporteCentavos {
			return DatosInvalidos("El importe del aumento puede ser hasta $100.000.000.")
		}
	default:
		return DatosInvalidos("Elegí aumento por porcentaje o por importe.")
	}
	return nil
}

// CalcularAumento devuelve el precio nuevo: por % se suma el porcentaje (al
// centavo, mitad lejos de cero) y se redondea hacia arriba al múltiplo; por $
// se suma el importe sin redondear. RF-13 RF-40.
func CalcularAumento(base dinero.Centavos, p PedidoAumento, multiplo dinero.Centavos) (dinero.Centavos, error) {
	if err := p.validarValor(); err != nil {
		return 0, err
	}
	if p.Tipo == AumentoImporte {
		return sumar(base, p.ValorCentavos)
	}
	return masPorcentaje(base, p.ValorPB, multiplo)
}

// PrecioDesdeCosto devuelve costo + margen (recargo sobre el costo, al
// centavo) redondeado hacia arriba al múltiplo. RF-40.
func PrecioDesdeCosto(costo dinero.Centavos, margen dinero.PuntosBasicos, multiplo dinero.Centavos) (dinero.Centavos, error) {
	return masPorcentaje(costo, margen, multiplo)
}

func masPorcentaje(base dinero.Centavos, pb dinero.PuntosBasicos, multiplo dinero.Centavos) (dinero.Centavos, error) {
	extra, err := dinero.AplicarPorcentaje(base, pb)
	if err != nil {
		return 0, err
	}
	v, err := sumar(base, extra)
	if err != nil {
		return 0, err
	}
	return dinero.RedondearPrecio(v, multiplo)
}

func sumar(a, b dinero.Centavos) (dinero.Centavos, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, dinero.ErrDesborde
	}
	return a + b, nil
}
