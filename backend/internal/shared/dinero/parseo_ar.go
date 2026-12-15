package dinero

import (
	"strconv"
	"strings"
)

// Parseo de números escritos a la argentina (T-PC5-09, RNF-12): miles con «.», decimal con
// «,». Lo usa la lectura de boletas: el LLM da el texto literal y la conversión es de Go.
// Todo lo ambiguo o con letras es error; nunca se redondea ni se usa float.

// maxLargoTextoAR acota el texto antes de mirarlo.
const maxLargoTextoAR = 64

// ParsearImporteAR convierte un importe escrito a la argentina a centavos: «1.150» = 115000,
// «1.150,50» = 115050, «$ 980» = 98000. «.» seguido de exactamente 3 dígitos es miles; con 1 o
// 2 dígitos es decimal; «,» siempre es decimal. Más de 2 decimales o formato ambiguo = error.
func ParsearImporteAR(texto string) (Centavos, error) {
	v, err := parsearAR(strings.TrimSpace(texto), 2, true)
	return Centavos(v), err
}

// ParsearCantidadAR convierte una cantidad escrita a la argentina a milésimas: «2,350» = 2350,
// «1.500» = 1.500.000. Más de 3 decimales o formato ambiguo = error.
func ParsearCantidadAR(texto string) (Milesimas, error) {
	v, err := parsearAR(strings.TrimSpace(texto), 3, false)
	return Milesimas(v), err
}

// parsearAR devuelve el valor × 10^decimales. admitePesos permite el prefijo «$».
func parsearAR(s string, decimales int, admitePesos bool) (int64, error) {
	if admitePesos {
		s = strings.TrimSpace(strings.TrimPrefix(s, "$"))
	}
	if s == "" || len(s) > maxLargoTextoAR || strings.Trim(s, "0123456789.,") != "" {
		return 0, ErrImporteInvalido
	}
	var entera, frac string
	if i := strings.IndexByte(s, ','); i >= 0 {
		entera, frac = s[:i], s[i+1:]
		if strings.ContainsAny(frac, ".,") || frac == "" || entera == "" {
			return 0, ErrImporteInvalido
		}
		if !esEnteroConMiles(entera) {
			return 0, ErrImporteInvalido
		}
		entera = strings.ReplaceAll(entera, ".", "")
	} else if strings.Contains(s, ".") {
		partes := strings.Split(s, ".")
		ultima := partes[len(partes)-1]
		if len(partes) == 2 && (len(ultima) == 1 || len(ultima) == 2) {
			// decimal con punto
			if partes[0] == "" {
				return 0, ErrImporteInvalido
			}
			entera, frac = partes[0], ultima
		} else if esEnteroConMiles(s) {
			entera = strings.ReplaceAll(s, ".", "")
		} else {
			return 0, ErrImporteInvalido
		}
	} else {
		entera = s
	}
	if strings.Contains(entera, ".") || len(frac) > decimales {
		return 0, ErrImporteInvalido
	}
	frac += strings.Repeat("0", decimales-len(frac))
	n, err := strconv.ParseInt(entera+frac, 10, 64)
	if err != nil {
		return 0, ErrDesborde
	}
	return n, nil
}

// esEnteroConMiles dice si s es un entero con o sin separador de miles: un solo grupo de
// dígitos, o un primer grupo de 1 a 3 dígitos (sin cero inicial) y grupos de exactamente 3.
func esEnteroConMiles(s string) bool {
	if !strings.Contains(s, ".") {
		return s != ""
	}
	for i, g := range strings.Split(s, ".") {
		if i == 0 && (len(g) < 1 || len(g) > 3 || g[0] == '0') {
			return false
		}
		if i > 0 && len(g) != 3 {
			return false
		}
	}
	return true
}
