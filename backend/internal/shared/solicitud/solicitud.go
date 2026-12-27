// Package solicitud tiene la regla común de la clave que hace idempotente un envío.
package solicitud

// maxClave es el largo máximo de la clave por envío (ADR 0062, 0084).
const maxClave = 100

// ClaveValida exige de 1 a 100 caracteres ASCII visibles (un UUID).
func ClaveValida(clave string) bool {
	if len(clave) < 1 || len(clave) > maxClave {
		return false
	}
	for i := range len(clave) {
		if clave[i] <= ' ' || clave[i] > '~' {
			return false
		}
	}
	return true
}
