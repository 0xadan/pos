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
	// El título se parte en el ancho que deja libre el importe (42 − 10 − 1 = 31 letras): «$3.500» ya no entra
	// en el primer renglón y pasa entero al segundo, que lleva el importe a la derecha.
	if len(largo) != 2 || largo[0].Texto != "Oferta: 2 Pepsi 1,5 L por" ||
		largo[1].Texto != "$3.500 (2 veces)                -$1.000,00" || utf8.RuneCountInString(largo[1].Texto) != 42 {
		t.Errorf("largo: %+v", largo)
	}
}
