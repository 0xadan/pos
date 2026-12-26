package dominio

import (
	"testing"
	"unicode/utf8"
)

// RF-04 (CP-100): el descuento va debajo del ítem; un título largo sigue en otro renglón y no se corta.
func TestRenglonesOferta(t *testing.T) {
	corto := renglonesOferta(AjusteTicket{"Oferta: 2 Pepsi", -100_000}, 42)
	if len(corto) != 1 || utf8.RuneCountInString(corto[0].Texto) != 42 {
		t.Errorf("corto: %+v", corto)
	}
	largo := renglonesOferta(AjusteTicket{"Oferta: 2 Pepsi 1,5 L por $3.500 (2 veces)", -100_000}, 42)
	if len(largo) != 2 || largo[0].Texto != "Oferta: 2 Pepsi 1,5 L por $3.500" || utf8.RuneCountInString(largo[1].Texto) != 42 {
		t.Errorf("largo: %+v", largo)
	}
}
