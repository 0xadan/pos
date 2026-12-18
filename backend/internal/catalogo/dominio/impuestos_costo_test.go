// RF-92 CP-75 @PC-6 (T-PC6-20, tanda 1): costo con impuestos en el catálogo.
// Valida el IVA admitido {0, 10,5 %, 21 %} y los otros impuestos (0–100 %), y
// rechaza un costo final por encima de dinero.MaxImporteCentavos.
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-92 CP-75 "Costo final por encima del tope"
func TestCalcularCostoConImpuestos_Tope(t *testing.T) {
	casos := []struct {
		nombre     string
		neto       dinero.Centavos
		iva, otros dinero.PuntosBasicos
		final      dinero.Centavos
		mensaje    string // vacío = pasa
	}{
		{"$1.200 + 21 % + 3 % (CP-75)", 120000, 2100, 300, 148800, ""},
		{"justo el tope pasa", 8_064_516_129, 2100, 300, 10_000_000_000, ""},
		{"un centavo sobre el tope", 8_064_516_130, 2100, 300, 0, "demasiado alto"},
		{"IVA 27 % no está admitido", 120000, 2700, 0, 0, "21 %, 10,5 % o sin IVA"},
		{"otros impuestos sobre 100 %", 120000, 2100, 10001, 0, "0 a 100 %"},
		{"neto negativo", -1, 2100, 0, 0, "negativo"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, err := dominio.CalcularCostoConImpuestos(c.neto, c.iva, c.otros)
			if c.mensaje == "" {
				if err != nil || d.Final != c.final {
					t.Fatalf("final = %d, err = %v; quiero %d", d.Final, err, c.final)
				}
				return
			}
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || !strings.Contains(e.Mensaje, c.mensaje) {
				t.Fatalf("err = %v; quiero datos_invalidos con %q", err, c.mensaje)
			}
		})
	}
}

// RF-92 7.2: la preferencia del proveedor admite IVA 0, 1050 y 2100 y otros 0–10000.
func TestValidarPreferenciaImpuestos(t *testing.T) {
	ok := []dominio.PreferenciaImpuestos{
		{CostoSinImpuestos: false, IVAPB: 2100, OtrosPB: 0},
		{CostoSinImpuestos: true, IVAPB: 1050, OtrosPB: 300},
		{CostoSinImpuestos: true, IVAPB: 0, OtrosPB: 10000},
	}
	for _, p := range ok {
		if err := dominio.ValidarPreferenciaImpuestos(p); err != nil {
			t.Errorf("%+v rechazada: %v", p, err)
		}
	}
	malas := map[string]dominio.PreferenciaImpuestos{
		"IVA 27 %":        {IVAPB: 2700},
		"IVA negativo":    {IVAPB: -1},
		"otros 10001":     {IVAPB: 2100, OtrosPB: 10001},
		"otros negativos": {IVAPB: 2100, OtrosPB: -1},
	}
	for nombre, p := range malas {
		var e *dominio.Error
		if err := dominio.ValidarPreferenciaImpuestos(p); !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s: err = %v; quiero datos_invalidos", nombre, err)
		}
	}
}
