package dominio

import (
	"strings"

	"pos/backend/internal/shared/dinero"
)

// RF-03, RN-06, RN-20: lectura de etiquetas EAN-13 de la balanza. Todo en
// enteros: nada de float.

// CodigoEtiquetaBalanzaInvalida es el código de API de una etiqueta mal leída.
const CodigoEtiquetaBalanzaInvalida = "etiqueta_balanza_invalida"

// CodigoEtiquetaBalanzaSinValor es el código de una etiqueta sin importe ni peso.
const CodigoEtiquetaBalanzaSinValor = "etiqueta_balanza_sin_valor"

var (
	ErrEtiquetaBalanzaInvalida = &Error{CodigoEtiquetaBalanzaInvalida, "La etiqueta de la balanza no se leyó bien. Escaneala de nuevo."}
	ErrEtiquetaBalanzaSinValor = &Error{CodigoEtiquetaBalanzaSinValor, "La etiqueta de la balanza no trae el valor."}
)

// FormatoBalanza describe el EAN-13 de la balanza (config balanza_ean): el
// bloque inicial (prefijo + relleno) ocupa 12-PLUDigitos-ValorDigitos dígitos,
// luego el PLU, luego el valor (importe o peso) y el verificador.
type FormatoBalanza struct {
	Prefijos     []string
	PLUDigitos   int
	Valor        string // "importe" o "peso"
	ValorDigitos int
	Decimales    int
}

// EtiquetaBalanza es lo que trae una etiqueta: PLU y un importe o un peso.
type EtiquetaBalanza struct {
	PLU             int64
	ImporteCentavos *dinero.Centavos
	GramosMilesimas *dinero.Milesimas
}

// DigitoVerificadorEAN13 calcula el dígito de control de los primeros 12 dígitos.
func DigitoVerificadorEAN13(doce string) int {
	suma := 0
	for i := 0; i < len(doce); i++ {
		d := int(doce[i] - '0')
		if i%2 == 1 {
			d *= 3
		}
		suma += d
	}
	return (10 - suma%10) % 10
}

// EAN13Valido dice si son 13 dígitos con el verificador correcto.
func EAN13Valido(codigo string) bool {
	return len(codigo) == 13 && soloDigitos(codigo) &&
		int(codigo[12]-'0') == DigitoVerificadorEAN13(codigo[:12])
}

func pot10(n int) int64 {
	r := int64(1)
	for range n {
		r *= 10
	}
	return r
}

func parsear(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		n = n*10 + int64(s[i]-'0')
	}
	return n
}

// LeerEtiquetaBalanza interpreta codigo. Devuelve (_, false, nil) si no es una
// etiqueta (largo, caracteres o prefijo no coinciden: sigue la búsqueda normal);
// (_, true, err) si lo es pero no sirve (verificador inválido, sin valor).
func LeerEtiquetaBalanza(codigo string, f FormatoBalanza) (EtiquetaBalanza, bool, error) {
	if len(codigo) != 13 || !soloDigitos(codigo) {
		return EtiquetaBalanza{}, false, nil
	}
	prefijo := false
	for _, p := range f.Prefijos {
		if p != "" && strings.HasPrefix(codigo, p) {
			prefijo = true
			break
		}
	}
	if !prefijo {
		return EtiquetaBalanza{}, false, nil
	}
	if !EAN13Valido(codigo) {
		return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaInvalida
	}
	ini := 12 - f.PLUDigitos - f.ValorDigitos
	if ini < 0 || f.PLUDigitos < 1 || f.ValorDigitos < 1 {
		return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaInvalida
	}
	plu := parsear(codigo[ini : ini+f.PLUDigitos])
	valor := parsear(codigo[ini+f.PLUDigitos : 12])
	if valor == 0 {
		return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaSinValor
	}
	e := EtiquetaBalanza{PLU: plu}
	switch f.Valor {
	case "importe":
		if f.Decimales < 0 || f.Decimales > 2 {
			return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaInvalida
		}
		c := dinero.Centavos(valor * pot10(2-f.Decimales))
		e.ImporteCentavos = &c
	case "peso":
		if f.Decimales < 0 || f.Decimales > 3 {
			return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaInvalida
		}
		m := dinero.Milesimas(valor * pot10(3-f.Decimales))
		e.GramosMilesimas = &m
	default:
		return EtiquetaBalanza{}, true, ErrEtiquetaBalanzaInvalida
	}
	return e, true, nil
}
