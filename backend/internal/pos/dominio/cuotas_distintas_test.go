package dominio

import (
	"testing"

	"pos/backend/internal/shared/dinero"
)

// CP-85, RF-53: los textos del aviso (lámina 0127-2).
func TestTextoCuotasDistintas_CP85(t *testing.T) {
	for _, c := range []struct {
		numero            int64
		elegidas, pagadas int
		recargo           int64
		mensaje, detalle  string
	}{
		{1286, 3, 1, 367_590, "Ticket 1.286: se eligieron 3 cuotas y se pagó en 1.", "Se cobró un recargo de $3.675,90."},
		{12, 1, 6, 0, "Ticket 12: se eligió 1 cuota y se pagó en 6.", "Revisá el costo en Mercado Pago."},
		{12, 3, 6, 120_000, "Ticket 12: se eligieron 3 cuotas y se pagó en 6.", "Se cobró un recargo de $1.200. Revisá el costo en Mercado Pago."},
		{12, 3, 1, 0, "Ticket 12: se eligieron 3 cuotas y se pagó en 1.", ""},
	} {
		m, d := TextoCuotasDistintas(c.numero, c.elegidas, c.pagadas, dinero.Centavos(c.recargo))
		if m != c.mensaje || d != c.detalle {
			t.Errorf("%+v = %q, %q", c, m, d)
		}
	}
}
