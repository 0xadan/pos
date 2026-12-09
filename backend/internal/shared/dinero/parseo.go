package dinero

import (
	"math/big"
	"strings"
)

// maxLargoDecimal acota la longitud de una cadena numérica (RNF-12, DoS).
const maxLargoDecimal = 64

var bigDiez = big.NewInt(10)

// decimalParsed representa (-1 si negativo) × entero / 10^decimales.
type decimalParsed struct {
	negativo  bool
	entero    *big.Int
	decimales int
}

// parsearDecimal interpreta un número decimal estricto con '.' o ',' como único
// separador decimal, sin separadores de miles, exponentes ni símbolos.
func parsearDecimal(texto string) (decimalParsed, error) {
	if len(texto) > maxLargoDecimal*4 {
		return decimalParsed{}, ErrImporteInvalido
	}
	s := strings.TrimSpace(texto)
	if len(s) == 0 || len(s) > maxLargoDecimal {
		return decimalParsed{}, ErrImporteInvalido
	}

	var neg bool
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	if len(s) == 0 {
		return decimalParsed{}, ErrImporteInvalido
	}

	sepIdx := -1
	var buf strings.Builder
	buf.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			buf.WriteByte(c)
			continue
		}
		if c == '.' || c == ',' {
			if sepIdx >= 0 || i == 0 || i == len(s)-1 {
				return decimalParsed{}, ErrImporteInvalido
			}
			sepIdx = i
			continue
		}
		return decimalParsed{}, ErrImporteInvalido
	}

	decimales := 0
	if sepIdx >= 0 {
		decimales = len(s) - sepIdx - 1
	}
	n, ok := new(big.Int).SetString(buf.String(), 10)
	if !ok {
		return decimalParsed{}, ErrImporteInvalido
	}
	return decimalParsed{
		negativo:  neg,
		entero:    n,
		decimales: decimales,
	}, nil
}

func potencia10(exp int) *big.Int {
	if exp <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(bigDiez, big.NewInt(int64(exp)), nil)
}

// dividirRedondeandoBigInt devuelve num/den redondeado mitad lejos de cero
// (num >= 0, den > 0) y aplica el signo negativo si corresponde.
func dividirRedondeandoBigInt(num, den *big.Int, negativo bool) (int64, error) {
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	dobleR := new(big.Int).Lsh(r, 1)
	if dobleR.Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if negativo && q.Sign() > 0 {
		q.Neg(q)
	}
	if !q.IsInt64() {
		return 0, ErrDesborde
	}
	return q.Int64(), nil
}

func parsearCentesimas(texto string) (int64, error) {
	d, err := parsearDecimal(texto)
	if err != nil {
		return 0, err
	}
	if d.decimales <= 2 {
		val := new(big.Int).Mul(d.entero, potencia10(2-d.decimales))
		if d.negativo && val.Sign() > 0 {
			val.Neg(val)
		}
		if !val.IsInt64() {
			return 0, ErrDesborde
		}
		return val.Int64(), nil
	}
	den := potencia10(d.decimales - 2)
	return dividirRedondeandoBigInt(d.entero, den, d.negativo)
}

// ParsearCentavos convierte una cadena decimal ('.' o ',' único) a Centavos
// usando aritmética entera exacta y redondeo mitad lejos de cero (RNF-12).
func ParsearCentavos(texto string) (Centavos, error) {
	v, err := parsearCentesimas(texto)
	return Centavos(v), err
}

// ParsearPuntoExacto lee un importe de una API externa ("1234.50"): sin signo,
// espacios ni coma, y con hasta 2 decimales. Nunca redondea (RNF-12).
func ParsearPuntoExacto(texto string) (Centavos, error) {
	if texto == "" || strings.Trim(texto, "0123456789.") != "" {
		return 0, ErrImporteInvalido
	}
	d, err := parsearDecimal(texto)
	if err != nil {
		return 0, err
	}
	if d.decimales > 2 {
		return 0, ErrImporteInvalido
	}
	return ParsearCentavos(texto)
}

// ParsearPorcentajePB convierte una cadena decimal de porcentaje a
// PuntosBasicos (1% = 100 pb) con redondeo mitad lejos de cero (RNF-12).
func ParsearPorcentajePB(texto string) (PuntosBasicos, error) {
	v, err := parsearCentesimas(texto)
	return PuntosBasicos(v), err
}

// ParsearCostoConIVA calcula costo × (1 + iva/100) en centavos en un único
// paso entero exacto con redondeo mitad lejos de cero (RNF-12, RF-49, CP-12).
// Si ivaTexto está vacío, asume 0%.
func ParsearCostoConIVA(costoTexto, ivaTexto string) (Centavos, error) {
	if len(ivaTexto) > maxLargoDecimal*4 {
		return 0, ErrImporteInvalido
	}
	c, err := parsearDecimal(costoTexto)
	if err != nil {
		return 0, err
	}
	if c.negativo && c.entero.Sign() > 0 {
		return 0, ErrImporteNegativo
	}
	if c.negativo {
		return 0, ErrImporteInvalido
	}

	var iva decimalParsed
	if strings.TrimSpace(ivaTexto) == "" {
		iva = decimalParsed{entero: big.NewInt(0), decimales: 0}
	} else {
		iva, err = parsearDecimal(ivaTexto)
		if err != nil {
			return 0, err
		}
		if iva.negativo {
			return 0, ErrImporteInvalido
		}
	}

	// centavos = (N * (100 * 10^m + M)) / 10^(k + m)
	factor := new(big.Int).Mul(big.NewInt(100), potencia10(iva.decimales))
	factor.Add(factor, iva.entero)
	num := new(big.Int).Mul(c.entero, factor)
	den := potencia10(c.decimales + iva.decimales)

	v, err := dividirRedondeandoBigInt(num, den, false)
	return Centavos(v), err
}
