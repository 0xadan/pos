package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/hardware/servicio"
)

// RF-04 11.1: mensaje_pie es opcional, de hasta 42 letras, y no se borra si el pedido no lo trae.
func TestComercio_MensajePie(t *testing.T) {
	const viejo = `{"nombre_fantasia":"","direccion":"","telefono":""`
	leer := func(extra string) (string, error) {
		c, err := servicio.DecodificarComercio([]byte(viejo + extra + `}`))
		return c.MensajePie, err
	}
	if got, err := leer(""); err != nil || got != "" {
		t.Errorf("sin el campo = %q, %v", got, err)
	}
	largo := strings.Repeat("ñ", 42)
	if got, err := leer(`,"mensaje_pie":"` + largo + `"`); err != nil || got != largo {
		t.Errorf("42 letras = %q, %v", got, err)
	}
	for _, mal := range []string{largo + "x", `a\u001b`} {
		if _, err := leer(`,"mensaje_pie":"` + mal + `"`); err == nil {
			t.Errorf("aceptó %q", mal)
		}
	}
	anterior := []byte(viejo + `,"mensaje_pie":"Gracias"}`)
	for extra, quiero := range map[string]string{"": "Gracias", `,"mensaje_pie":""`: "", `,"mensaje_pie":"Chau"`: "Chau"} {
		nuevo := []byte(viejo + extra + `}`)
		c, err := servicio.DecodificarComercio(nuevo)
		if err != nil {
			t.Fatal(err)
		}
		if got := servicio.CompletarMensajePie(anterior, nuevo, c).MensajePie; got != quiero {
			t.Errorf("completar %q = %q; quiero %q", extra, got, quiero)
		}
	}
}
