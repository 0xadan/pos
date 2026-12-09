package dinero

import "strconv"

// FormatearImpreso devuelve el importe para tickets e informes, siempre con
// centavos: "$3.000,00", "-$30,00". Guion ASCII (PC858 no tiene U+2212).
func FormatearImpreso(c Centavos) string {
	return formatear(c, true)
}

// FormatearPantalla devuelve el importe para la pantalla, sin ",00":
// "$3.000", "$1.250,50", "-$30".
func FormatearPantalla(c Centavos) string {
	return formatear(c, false)
}

func formatear(c Centavos, conCentavos bool) string {
	u := abs(int64(c))
	pesos, cent := u/100, u%100

	digitos := strconv.FormatUint(pesos, 10)
	b := make([]byte, 0, len(digitos)+len(digitos)/3+6)
	if c < 0 {
		b = append(b, '-')
	}
	b = append(b, '$')
	for i := range len(digitos) {
		if i > 0 && (len(digitos)-i)%3 == 0 {
			b = append(b, '.')
		}
		b = append(b, digitos[i])
	}
	if conCentavos || cent != 0 {
		b = append(b, ',', byte('0'+cent/10), byte('0'+cent%10))
	}
	return string(b)
}

// FormatearCSV devuelve el importe para exportar (RF-64): coma decimal, siempre
// 2 decimales, sin "$" ni separador de miles.
func FormatearCSV(c Centavos) string {
	return formatearPlano(c, ',')
}

// FormatearPunto devuelve el importe como lo piden las APIs externas: "1234.50".
func FormatearPunto(c Centavos) string {
	return formatearPlano(c, '.')
}

func formatearPlano(c Centavos, separador byte) string {
	u := abs(int64(c))
	b := make([]byte, 0, 24)
	if c < 0 {
		b = append(b, '-')
	}
	b = strconv.AppendUint(b, u/100, 10)
	cent := u % 100
	return string(append(b, separador, byte('0'+cent/10), byte('0'+cent%10)))
}

// FormatearCantidadCSV devuelve la cantidad para exportar (RF-64): coma decimal
// y sin ceros finales.
func FormatearCantidadCSV(m Milesimas) string {
	u := abs(int64(m))
	b := make([]byte, 0, 24)
	if m < 0 {
		b = append(b, '-')
	}
	b = strconv.AppendUint(b, u/1000, 10)
	if r := u % 1000; r != 0 {
		b = append(b, ',', byte('0'+r/100), byte('0'+r/10%10), byte('0'+r%10))
		for b[len(b)-1] == '0' {
			b = b[:len(b)-1]
		}
	}
	return string(b)
}
