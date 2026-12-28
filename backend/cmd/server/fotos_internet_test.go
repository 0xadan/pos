package main

import (
	"testing"

	catalogodom "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/flags"
)

// RF-12 ADR 0135 (punto 6): la llave «supermercados» manda sobre Carrefour y Jumbo, y sobre ninguna otra fuente.
func TestFuenteEANPrendida_Supermercados(t *testing.T) {
	for _, prendida := range []bool{true, false} {
		f := flags.Features{FuentesCodigos: flags.FuentesCodigos{OpenFoodFacts: !prendida, PreciosClaros: !prendida, Supermercados: prendida}}
		for fuente, quiero := range map[string]bool{catalogodom.FuenteCarrefour: prendida, catalogodom.FuenteJumbo: prendida,
			catalogodom.FuenteOpenFoodFacts: !prendida, catalogodom.FuentePreciosClaros: !prendida} {
			if got := fuenteEANPrendida(f, fuente); got != quiero {
				t.Errorf("supermercados=%v: fuenteEANPrendida(%s) = %v; quiero %v", prendida, fuente, got, quiero)
			}
		}
	}
}
