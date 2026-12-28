package dominio

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Largo máximo de la nota y de la seña del ticket, en letras.
const (
	maxNota = 120
	maxSena = 30
)

// NormalizarNota junta los espacios y saltos de línea; vacía es "sin nota" (nil). La nota va cruda a la
// impresora, así que no admite caracteres de control.
func NormalizarNota(s string) (*string, error) { return textoDelTicket("nota", s, maxNota) }

// NormalizarSena limpia la seña de un ticket en espera como la nota; vacía es "sin seña" (nil). RF-02.
func NormalizarSena(s string) (*string, error) { return textoDelTicket("seña", s, maxSena) }

func textoDelTicket(que, s string, maximo int) (*string, error) {
	limpia := strings.Join(strings.Fields(s), " ")
	if !utf8.ValidString(s) || strings.ContainsFunc(limpia, unicode.IsControl) {
		return nil, DatosInvalidos(fmt.Sprintf("La %s tiene letras que no se pueden guardar.", que))
	}
	if limpia == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(limpia) > maximo {
		return nil, DatosInvalidos(fmt.Sprintf("La %s puede tener hasta %d letras.", que, maximo))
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

// FijarSena pone o borra (nil) la seña de un ticket abierto o en espera (RF-02).
func (v *Venta) FijarSena(sena *string) error {
	if v.Estado != VentaEnCurso && v.Estado != VentaPausada {
		return ErrTransicionInvalida
	}
	v.Sena = sena
	return nil
}
