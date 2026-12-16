// Package whatsapp arma enlaces wa.me con texto prearmado (RF-90, CP-70, sección 1.5 [S9]).
// Es puro: sin red, sin base y sin credenciales. Es paridad de frontend/src/lib/whatsapp.ts.
package whatsapp

import (
	"strings"
	"unicode"
)

func caracterTelefonoValido(r rune) bool {
	return (r >= '0' && r <= '9') || r == '+' || r == '(' || r == ')' || r == '-' || unicode.IsSpace(r)
}

// NormalizarTelefonoAR lleva un teléfono móvil argentino a «549» + área (sin 0) + número (sin 15).
// Devuelve "" si falta, tiene caracteres inválidos o no queda en 10 dígitos nacionales.
func NormalizarTelefonoAR(telefono string) string {
	limpio := strings.TrimSpace(telefono)
	if limpio == "" {
		return ""
	}
	for _, r := range limpio {
		if !caracterTelefonoValido(r) {
			return ""
		}
	}
	if strings.Contains(limpio[1:], "+") {
		return ""
	}
	var b strings.Builder
	for _, r := range limpio {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digitos := b.String()
	resto := digitos
	switch {
	case strings.HasPrefix(digitos, "549"):
		resto = digitos[3:]
	case strings.HasPrefix(digitos, "54"):
		resto = digitos[2:]
	}
	resto = strings.TrimPrefix(resto, "0")
	if len(resto) == 11 && resto[0] == '9' {
		resto = resto[1:]
	}
	if len(resto) == 12 {
		switch {
		case strings.HasPrefix(resto, "11") && resto[2:4] == "15":
			resto = resto[:2] + resto[4:]
		case resto[3:5] == "15":
			resto = resto[:3] + resto[5:]
		case resto[4:6] == "15":
			resto = resto[:4] + resto[6:]
		}
	}
	if len(resto) == 10 && strings.HasPrefix(resto, "15") {
		resto = "11" + resto[2:]
	}
	if len(resto) != 10 || resto[0] == '0' {
		return ""
	}
	return "549" + resto
}

const sinEscape = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'()"

// codificar equivale a encodeURIComponent de JavaScript (espacio = %20).
func codificar(texto string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(texto); i++ {
		c := texto[i]
		if strings.IndexByte(sinEscape, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// Enlace devuelve https://wa.me/<tel>?text=<texto>. Sin teléfono válido devuelve "": nunca arma wa.me/?text=.
func Enlace(telefono, texto string) string {
	n := NormalizarTelefonoAR(telefono)
	if n == "" {
		return ""
	}
	return "https://wa.me/" + n + "?text=" + codificar(texto)
}
