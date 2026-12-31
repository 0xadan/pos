// RF-82, RN-24, T-NUE-156: un teléfono, documento o CUIT metido en un nombre no llega al modelo.
package herramientas

import "testing"

func TestSinNumerosLargos(t *testing.T) {
	for entra, sale := range map[string]string{
		"Juan 11 5555-4444":               "Juan …",
		"Pedro (011) 5555-4444":           "Pedro …",
		"Ana +54 9 11 5555-4444 (tarde)":  "Ana … (tarde)",
		"Lácteos 20-12345678-6":           "Lácteos …",
		"Carlos DNI 12.345.678":           "Carlos DNI …",
		"MP 20 - 30111222 - 3":            "MP …",
		"Verdu 1155554444 y 30111222":     "Verdu … y …",
		"Tito 11/5555/4444":               "Tito …",
		"Lola 11–5555–4444":               "Lola …",
		"Distribuidora 2000":              "Distribuidora 2000",
		"Mayorista 9 de Julio":            "Mayorista 9 de Julio",
		"Av. San Martín 1234":             "Av. San Martín 1234",
		"Kiosco 24 hs (2)":                "Kiosco 24 hs (2)",
		"Mercado Pago 2":                  "Mercado Pago 2",
		"Distribuidora 3 de Febrero 2000": "Distribuidora 3 de Febrero 2000",
	} {
		if got := sinNumerosLargos(entra); got != sale {
			t.Errorf("%q = %q; quiero %q", entra, got, sale)
		}
	}
}
