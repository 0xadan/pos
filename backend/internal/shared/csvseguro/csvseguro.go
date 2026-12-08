// Package csvseguro protege los CSV que se abren en una planilla.
package csvseguro

import (
	"strings"
	"unicode"
)

// Celda neutraliza disparadores de fórmulas en hojas de cálculo (CWE-1236)
// anteponiendo "'" cuando la celda comienza con '=', '+', '-', '@', '\t' o '\r'
// (incluyendo espacios iniciales antes de '=', '+', '-', '@').
func Celda(s string) string {
	if s == "" {
		return s
	}
	if s[0] == '\t' || s[0] == '\r' {
		return "'" + s
	}
	recortado := strings.TrimLeftFunc(s, unicode.IsSpace)
	if recortado != "" {
		switch recortado[0] {
		case '=', '+', '-', '@':
			return "'" + s
		}
	}
	return s
}
