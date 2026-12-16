package dominio

import (
	"crypto/subtle"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/registro"
)

// MaxFrase es el largo máximo de la frase del Dueño, en caracteres.
const MaxFrase = 200

// Errores de la frase del Dueño. Nunca la llevan.
var (
	ErrFraseVacia      = errors.New("la frase está vacía")
	ErrFrasesDistintas = errors.New("las dos frases no coinciden")
	ErrFraseInvalida   = errors.New("la frase tiene espacios en las puntas, caracteres de control o más de 200 caracteres")
	// ErrFraseIlegible: hay una clave guardada, pero no se descifra o su contenido es inválido.
	ErrFraseIlegible = errors.New("la clave guardada de la frase no se puede leer")
)

// ValidarFrase valida la frase que se carga (RNF-04): solo acepta lo que después se puede volver a escribir en
// la terminal para restaurar. Restaurar no la usa: los backups de antes se abren con la frase que sea.
func ValidarFrase(frase, confirmacion registro.Secreto) error {
	f := string(frase)
	switch {
	case f == "":
		return ErrFraseVacia
	case subtle.ConstantTimeCompare([]byte(frase), []byte(confirmacion)) != 1:
		return ErrFrasesDistintas
	case !utf8.ValidString(f), utf8.RuneCountInString(f) > MaxFrase,
		strings.TrimSpace(f) != f, strings.ContainsFunc(f, unicode.IsControl):
		return ErrFraseInvalida
	}
	return nil
}
