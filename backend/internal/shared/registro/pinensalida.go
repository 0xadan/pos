package registro

import "strings"

// PINEnSalida dice si el PIN aparece en una salida (log, cuerpo, stderr). Sirve a las
// pruebas de RNF-04 ("secretos nunca en logs"). Un PIN que empieza o termina en
// dígito no cuenta si está pegado a otros dígitos: así no se confunde con los
// nanosegundos de la hora del log, que lo volvían intermitente.
func PINEnSalida(salida, pin string) bool {
	if pin == "" {
		return false
	}
	esDigito := func(b byte) bool { return b >= '0' && b <= '9' }
	for desde := 0; ; {
		i := strings.Index(salida[desde:], pin)
		if i < 0 {
			return false
		}
		i += desde
		fin := i + len(pin)
		pegadoAntes := esDigito(pin[0]) && i > 0 && esDigito(salida[i-1])
		pegadoDespues := esDigito(pin[len(pin)-1]) && fin < len(salida) && esDigito(salida[fin])
		if !pegadoAntes && !pegadoDespues {
			return true
		}
		desde = i + 1
	}
}
