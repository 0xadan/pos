package dominio

import (
	"errors"

	"pos/backend/internal/shared/cuit"
	"pos/backend/internal/shared/dinero"
)

// Tipos de documento del receptor (ARCA).
const (
	DocCUIT = 80
	DocCUIL = 86
	DocDNI  = 96
)

// ExigeIdentificacion: el monto igual o superior al tope exige receptor (RN-09); tope 0 = nunca.
func ExigeIdentificacion(monto, tope dinero.Centavos) bool {
	return tope > 0 && monto >= tope
}

// condicionesRespaldo: RI, Exento, Consumidor Final, Monotributo (caché vacía).
var condicionesRespaldo = []int{1, 4, 5, 6}

// ValidarReceptor valida documento (DNI 7–8 dígitos; CUIT/CUIL 11 con DV, sin guiones) y condición IVA.
// condiciones nil o vacío usa el respaldo. Las condiciones 1, 4 y 6 exigen CUIT (ADR 0041).
func ValidarReceptor(r Receptor, condiciones []int) error {
	switch r.DocTipo {
	case DocDNI:
		if n := len(r.DocNro); n < 7 || n > 8 || !soloDigitos(r.DocNro) {
			return errors.New("DNI inválido")
		}
	case DocCUIT, DocCUIL:
		if len(r.DocNro) != 11 {
			return errors.New("CUIT o CUIL inválido")
		}
		if _, err := cuit.Normalizar(r.DocNro); err != nil {
			return errors.New("CUIT o CUIL inválido")
		}
	default:
		return errors.New("tipo de documento inválido")
	}
	if len(condiciones) == 0 {
		condiciones = condicionesRespaldo
	}
	esta := false
	for _, c := range condiciones {
		if c == r.CondicionIVA {
			esta = true
			break
		}
	}
	if !esta {
		return errors.New("condición IVA inválida")
	}
	switch r.CondicionIVA {
	case 1, 4, 6:
		if r.DocTipo != DocCUIT {
			return errors.New("esa condición exige CUIT")
		}
	}
	return nil
}

func soloDigitos(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
