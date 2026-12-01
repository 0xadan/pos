package dominio

import "pos/backend/internal/shared/registro"

// maxClave es el largo máximo de la clave del LLM.
const maxClave = 256

// ValidarClave exige de 1 a 256 caracteres ASCII imprimibles sin espacios
// (plan T-PC1-07). No chequea el prefijo: el formato de Google no está
// documentado. El error nunca repite la clave.
func ValidarClave(c registro.Secreto) error {
	if len(c) == 0 || len(c) > maxClave {
		return ErrClaveInvalida
	}
	for i := 0; i < len(c); i++ {
		if c[i] <= 0x20 || c[i] >= 0x7f {
			return ErrClaveInvalida
		}
	}
	return nil
}
