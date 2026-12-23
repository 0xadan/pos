package dominio

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxNota es el largo máximo de la nota del ticket, en letras.
const maxNota = 120

// NormalizarNota junta los espacios y saltos de línea; vacía es "sin nota" (nil). La nota va cruda a la
// impresora, así que no admite caracteres de control.
func NormalizarNota(s string) (*string, error) {
	if !utf8.ValidString(s) {
		return nil, DatosInvalidos("La nota tiene letras que no se pueden guardar.")
	}
	limpia := strings.Join(strings.Fields(s), " ")
	if limpia == "" {
		return nil, nil
	}
	if strings.ContainsFunc(limpia, unicode.IsControl) {
		return nil, DatosInvalidos("La nota tiene letras que no se pueden guardar.")
	}
	if utf8.RuneCountInString(limpia) > maxNota {
		return nil, DatosInvalidos("La nota puede tener hasta 120 letras.")
	}
	return &limpia, nil
}

// FijarNota pone o borra (nil) la nota de una venta EnCurso.
func (v *Venta) FijarNota(nota *string) error {
	if v.Estado != VentaEnCurso {
		return ErrTransicionInvalida
	}
	v.Nota = nota
	return nil
}
