package dominio

import "pos/backend/internal/shared/dinero"

// RenglonConteo es un renglón del conteo del cajón (RF-20): un valor de billete con su cantidad, o las
// monedas juntas.
type RenglonConteo struct {
	ValorCentavos   *dinero.Centavos `json:"valor_centavos,omitempty"`
	Cantidad        *int64           `json:"cantidad,omitempty"`
	MonedasCentavos *dinero.Centavos `json:"monedas_centavos,omitempty"`
}

const (
	maxRenglonesConteo = 30
	maxCantidadConteo  = 1_000_000
)

var (
	// ErrConteoInvalido: un renglón mal armado o un valor repetido.
	ErrConteoInvalido = &Error{CodigoDatosInvalidos, "El conteo de billetes no es válido."}
	// ErrConteoNoCoincide: la suma del conteo no da el efectivo declarado.
	ErrConteoNoCoincide = &Error{CodigoDatosInvalidos, "El conteo de billetes no suma lo que declaraste."}
)

// ValidarConteo comprueba que el detalle (opcional: vacío no se valida) sume exactamente lo contado.
func ValidarConteo(detalle []RenglonConteo, contado dinero.Centavos) error {
	if len(detalle) == 0 {
		return nil
	}
	if len(detalle) > maxRenglonesConteo {
		return ErrConteoInvalido
	}
	var suma dinero.Centavos
	valores := map[dinero.Centavos]bool{}
	monedas := false
	for _, r := range detalle {
		var parte dinero.Centavos
		switch {
		case r.MonedasCentavos != nil && r.ValorCentavos == nil && r.Cantidad == nil:
			if monedas || *r.MonedasCentavos < 0 || *r.MonedasCentavos > dinero.MaxImporteCentavos {
				return ErrConteoInvalido
			}
			monedas, parte = true, *r.MonedasCentavos
		case r.MonedasCentavos == nil && r.ValorCentavos != nil && r.Cantidad != nil:
			valor, n := *r.ValorCentavos, *r.Cantidad
			if valor <= 0 || valor > dinero.MaxImporteCentavos || valores[valor] || n < 0 || n > maxCantidadConteo {
				return ErrConteoInvalido
			}
			valores[valor] = true
			// Con los topes de arriba, ni el producto ni la suma desbordan int64.
			parte = valor * dinero.Centavos(n)
		default:
			return ErrConteoInvalido
		}
		if parte > dinero.MaxImporteCentavos {
			return ErrConteoNoCoincide
		}
		suma += parte
	}
	if suma != contado {
		return ErrConteoNoCoincide
	}
	return nil
}
