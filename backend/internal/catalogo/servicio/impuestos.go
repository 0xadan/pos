package servicio

import (
	"context"
	"errors"
	"strconv"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// Costo con impuestos (RF-92, CP-75): aritmética pura, sin tocar la base.

// maxLineasCostoImpuestos es el mismo tope que revisar-costos.
const maxLineasCostoImpuestos = 200

// LineaCostoImpuestos es un precio del proveedor (sin impuestos) con su IVA y
// otros impuestos.
type LineaCostoImpuestos struct {
	NetoCentavos dinero.Centavos
	IVAPB        dinero.PuntosBasicos
	OtrosPB      dinero.PuntosBasicos
}

// CostosConImpuestos calcula el desglose y el costo final de cada línea, en el
// mismo orden. De 1 a 200 líneas; el error nombra la línea.
func (s *Servicio) CostosConImpuestos(_ context.Context, lineas []LineaCostoImpuestos) ([]dinero.DesgloseCosto, error) {
	if len(lineas) < 1 || len(lineas) > maxLineasCostoImpuestos {
		return nil, dominio.DatosInvalidos("Mandá entre 1 y 200 costos.")
	}
	out := make([]dinero.DesgloseCosto, 0, len(lineas))
	for i, l := range lineas {
		d, err := dominio.CalcularCostoConImpuestos(l.NetoCentavos, l.IVAPB, l.OtrosPB)
		if err != nil {
			var e *dominio.Error
			if errors.As(err, &e) {
				return nil, dominio.DatosInvalidos("Línea " + strconv.Itoa(i+1) + ": " + minuscula(e.Mensaje))
			}
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func minuscula(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}
