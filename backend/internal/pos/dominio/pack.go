package dominio

import (
	"fmt"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// PackTicket es un código de barras de un producto con su precio de pack.
type PackTicket struct {
	Codigo         string
	PrecioCentavos dinero.Centavos
}

// ElegirPack devuelve el código que suma otro pack a una línea de precio
// unitario precioLinea (RF-34): el de ese mismo precio o, si todos valen igual,
// el primero. Con precios distintos y ninguno igual al de la línea no elige
// solo: el error dice qué códigos hay. "" = no quedan códigos de pack.
func ElegirPack(packs []PackTicket, precioLinea dinero.Centavos) (string, error) {
	if len(packs) == 0 {
		return "", nil
	}
	iguales := true
	textos := make([]string, len(packs))
	for i, p := range packs {
		if p.PrecioCentavos == precioLinea {
			return p.Codigo, nil
		}
		iguales = iguales && p.PrecioCentavos == packs[0].PrecioCentavos
		textos[i] = fmt.Sprintf("%s (%s)", p.Codigo, dinero.FormatearPantalla(p.PrecioCentavos))
	}
	if iguales {
		return packs[0].Codigo, nil
	}
	ultimo := len(textos) - 1
	return "", DatosInvalidos(fmt.Sprintf("Ese pack tiene más de un código. Escaneá el que corresponde: %s o %s.",
		strings.Join(textos[:ultimo], ", "), textos[ultimo]))
}
