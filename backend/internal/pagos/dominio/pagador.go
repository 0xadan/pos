package dominio

import (
	"strings"
	"unicode"
)

// Medios de un cobro recibido que no es una transferencia (ADR 0100).
const (
	MedioCobroQR    = "qr"
	MedioCobroPoint = "point"
)

// maxLetrasNombre acota cada parte del nombre guardado.
const maxLetrasNombre = 40

// NombreCorto arma «Juan P.» con el nombre y el apellido que informa Mercado Pago (RF-80, ADR 0100): se guarda solo eso,
// nunca el apellido entero, el documento ni el correo. Si el dato trae números o una arroba, no es un nombre y da "".
func NombreCorto(nombre, apellido string) string {
	todo := strings.TrimSpace(nombre + " " + apellido)
	if strings.ContainsFunc(todo, func(r rune) bool { return r == '@' || unicode.IsDigit(r) || unicode.IsControl(r) }) {
		return ""
	}
	n, a := strings.Fields(nombre), strings.Fields(apellido)
	if len(n) == 0 && len(a) > 0 {
		n, a = a[:1], a[1:]
	}
	if len(n) == 0 {
		return ""
	}
	if len(a) == 0 && len(n) > 1 { // nombre completo en un solo dato
		a = n[len(n)-1:]
	}
	primero := []rune(n[0])
	out := string(primero[:min(len(primero), maxLetrasNombre)])
	if len(a) > 0 {
		out += " " + strings.ToUpper(string([]rune(a[0])[:1])) + "."
	}
	return out
}
