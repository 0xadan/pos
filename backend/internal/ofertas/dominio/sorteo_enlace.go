package dominio

import (
	"regexp"
	"strings"
)

// Solo grupo o canal de WhatsApp, con host exacto (RN-32). No se conecta a nada.
var reEnlaceGrupo = regexp.MustCompile(`^https://(chat\.whatsapp\.com|whatsapp\.com/channel)/[A-Za-z0-9_-]+$`)

// maxEnlaceGrupo es el tope del enlace (ASCII: caracteres = bytes); el QR del cupón no admite más.
const maxEnlaceGrupo = 120

// NormalizarEnlaceGrupo recorta espacios y lo que siga a «?» o «#». Vacío es válido (el enlace es opcional).
func NormalizarEnlaceGrupo(s string) (enlace string, ok bool) {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return "", true
	}
	if len(s) > maxEnlaceGrupo || !reEnlaceGrupo.MatchString(s) {
		return "", false
	}
	return s, true
}
