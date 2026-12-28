package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-20: el conteo billete por billete tiene que sumar lo declarado.
func TestValidarConteo(t *testing.T) {
	billete := func(valor dinero.Centavos, n int64) dominio.RenglonConteo {
		return dominio.RenglonConteo{ValorCentavos: &valor, Cantidad: &n}
	}
	monedas := func(m dinero.Centavos) dominio.RenglonConteo { return dominio.RenglonConteo{MonedasCentavos: &m} }
	for nombre, c := range map[string]struct {
		detalle []dominio.RenglonConteo
		contado dinero.Centavos
		quiero  error
	}{
		"sin detalle":        {nil, 500, nil},
		"billetes y monedas": {[]dominio.RenglonConteo{billete(2_000_000, 6), billete(1_000_000, 0), monedas(30_000)}, 12_030_000, nil},
		"no suma":            {[]dominio.RenglonConteo{billete(100_000, 2)}, 200_001, dominio.ErrConteoNoCoincide},
		"valor repetido":     {[]dominio.RenglonConteo{billete(100, 1), billete(100, 1)}, 200, dominio.ErrConteoInvalido},
		"monedas dos veces":  {[]dominio.RenglonConteo{monedas(1), monedas(1)}, 2, dominio.ErrConteoInvalido},
		"cantidad negativa":  {[]dominio.RenglonConteo{billete(100, -1), monedas(200)}, 100, dominio.ErrConteoInvalido},
		"renglón vacío":      {[]dominio.RenglonConteo{{}}, 0, dominio.ErrConteoInvalido},
		"cantidad enorme":    {[]dominio.RenglonConteo{billete(dinero.MaxImporteCentavos, 1_000_000)}, 1, dominio.ErrConteoNoCoincide},
	} {
		if err := dominio.ValidarConteo(c.detalle, c.contado); !errors.Is(err, c.quiero) {
			t.Errorf("%s: %v; quiero %v", nombre, err, c.quiero)
		}
	}
}
