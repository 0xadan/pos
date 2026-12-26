package dominio

import (
	"slices"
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
// nunca el apellido entero, el documento ni el correo. Si todo viene en un solo dato no se sabe cuál es el apellido
// («PÉREZ JUAN»): quedan las iniciales, salvo que venga «Apellido, Nombre». Con números o una arroba no es un nombre.
func NombreCorto(nombre, apellido string) string {
	if a, n, ok := strings.Cut(nombre, ","); ok && strings.TrimSpace(apellido) == "" {
		nombre, apellido = n, a
	}
	todo := strings.TrimSpace(nombre + " " + apellido)
	if strings.ContainsFunc(todo, func(r rune) bool { return r == '@' || unicode.IsDigit(r) || unicode.IsControl(r) }) {
		return ""
	}
	n, a := strings.Fields(nombre), strings.Fields(apellido)
	if len(n) == 0 || len(a) == 0 {
		// Un solo dato: una sola palabra como nombre de pila se guarda; como apellido o varias, solo iniciales.
		if len(a) == 0 && len(n) == 1 {
			return recortar(n[0])
		}
		var ini []string
		for _, w := range append(n, a...) {
			ini = append(ini, inicial(w))
		}
		return recortar(strings.Join(ini, " "))
	}
	// Si el nombre trae además el apellido, no es la palabra que se muestra.
	for _, w := range n {
		if !slices.ContainsFunc(a, func(x string) bool { return strings.EqualFold(x, w) }) {
			return recortar(w) + " " + inicial(a[0])
		}
	}
	return inicial(n[0]) + " " + inicial(a[0])
}

func inicial(w string) string { return strings.ToUpper(string([]rune(w)[:1])) + "." }

func recortar(w string) string {
	r := []rune(w)
	return string(r[:min(len(r), maxLetrasNombre)])
}
