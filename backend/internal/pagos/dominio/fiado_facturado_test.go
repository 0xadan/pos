// RN-23.3 CP-82 (T-NUE-126, propuesta 0124): qué fiados ya facturados pueden ser un cobro recibido.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestFiadosQueCoinciden_RN23(t *testing.T) {
	marta := func(falta, saldo dinero.Centavos) dominio.FiadoFacturado {
		return dominio.FiadoFacturado{ClienteID: 1, Cliente: "Marta G.", Falta: falta, Saldo: saldo}
	}
	juan := dominio.FiadoFacturado{ClienteID: 2, Cliente: "Juan P.", Falta: 400_000, Saldo: 900_000}
	for nombre, c := range map[string]struct {
		fiados []dominio.FiadoFacturado
		quiero []dominio.FiadoPosible
	}{
		"lo que falta de un fiado": {[]dominio.FiadoFacturado{marta(400_000, 700_000)}, []dominio.FiadoPosible{{1, "Marta G.", 400_000, false}}},
		"todo el saldo":            {[]dominio.FiadoFacturado{marta(100_000, 400_000)}, []dominio.FiadoPosible{{1, "Marta G.", 400_000, true}}},
		"el fiado es todo lo que debe": {[]dominio.FiadoFacturado{marta(400_000, 400_000)},
			[]dominio.FiadoPosible{{1, "Marta G.", 400_000, false}}},
		"un cliente sale una vez, y manda el fiado exacto": {[]dominio.FiadoFacturado{marta(100_000, 400_000), marta(400_000, 400_000), marta(400_000, 400_000)},
			[]dominio.FiadoPosible{{1, "Marta G.", 400_000, false}}},
		"dos clientes": {[]dominio.FiadoFacturado{marta(400_000, 400_000), juan},
			[]dominio.FiadoPosible{{1, "Marta G.", 400_000, false}, {2, "Juan P.", 400_000, false}}},
		"un centavo de diferencia": {[]dominio.FiadoFacturado{marta(400_001, 399_999)}, nil},
		"una parte":                {[]dominio.FiadoFacturado{marta(800_000, 800_000)}, nil},
		"sin fiados":               {nil, nil},
	} {
		if got := dominio.FiadosQueCoinciden(400_000, c.fiados); !slices.Equal(got, c.quiero) {
			t.Errorf("%s: %+v; quiero %+v", nombre, got, c.quiero)
		}
	}
}
