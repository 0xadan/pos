package dominio

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// ImpuestoCompra es un impuesto con nombre que se suma al costo sin impuestos (RF-92). Los de IVA son
// fijos (21 % y 10,5 %); los demás los administra el Dueño.
type ImpuestoCompra struct {
	ID     int64
	Nombre string
	PB     dinero.PuntosBasicos
	EsIVA  bool
}

const (
	MsgRevisarImpuestos     = "Revisá los impuestos del costo."
	MsgCostoNoCoincide      = "El costo no coincide con los impuestos elegidos."
	MaxNombreImpuestoCompra = 40
)

// SepararImpuestos devuelve el IVA (el del único impuesto de IVA elegido, 0 si no hay) y la suma de los
// demás; más de un IVA o una suma de otros mayor a 100 % es un error.
func SepararImpuestos(elegidos []ImpuestoCompra) (iva, otros dinero.PuntosBasicos, err error) {
	hayIVA := false
	for _, i := range elegidos {
		if i.EsIVA {
			if hayIVA {
				return 0, 0, DatosInvalidos(MsgRevisarImpuestos)
			}
			hayIVA = true
			iva = i.PB
			continue
		}
		otros += i.PB
	}
	if otros > maxOtrosImpPB {
		return 0, 0, DatosInvalidos(MsgRevisarImpuestos)
	}
	return iva, otros, nil
}

// ValidarNombreImpuestoCompra recorta y controla el nombre (1 a 40 caracteres).
func ValidarNombreImpuestoCompra(n string) (string, error) {
	n = strings.TrimSpace(n)
	if c := utf8.RuneCountInString(n); c < 1 || c > MaxNombreImpuestoCompra {
		return "", DatosInvalidos("El nombre del impuesto va de 1 a 40 letras.")
	}
	return n, nil
}

// IDsUnicos ordena y quita repetidos.
func IDsUnicos(ids []int64) []int64 {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
