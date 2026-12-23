// RF-40 (T-DIS-13): «Calcular» con el margen propio. PrecioSugerido acepta un
// margen opcional en puntos básicos que gana sobre el de la categoría; sin
// margen usa el de la categoría como antes. Siempre costo + margen como
// recargo sobre el costo, redondeado hacia arriba al múltiplo ($50 acá).
//
//	func (*Servicio) PrecioSugerido(ctx, costo dinero.Centavos, categoriaID int64, margen *dinero.PuntosBasicos) (SugerenciaPrecio, error)
//	servicio.MargenSugeridoMaxPB = 100_000 (1.000 %)
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
)

func TestPrecioSugerido_MargenPropio_RF40(t *testing.T) {
	ta := nuevaTiendaAumento(t) // Bebidas 30 %, múltiplo $50
	casos := []struct {
		nombre    string
		costo     int64
		categoria int64
		margen    *dinero.PuntosBasicos
		precio    int64
		margenPB  int64
		error     string
	}{
		{"sin margen propio: el de la categoría", 80_000, ta.bebidas, nil, 105_000, 3000, ""},
		{"margen propio gana sobre la categoría", 80_000, ta.bebidas, pb(5000), 120_000, 5000, ""},
		// $800 + 40,10 % = $1.120,80 → hacia arriba a $1.150 (al más cercano sería $1.100).
		{"redondea siempre hacia arriba", 80_000, ta.bebidas, pb(4010), 115_000, 4010, ""},
		{"margen 0: el costo redondeado", 80_010, ta.bebidas, pb(0), 85_000, 0, ""},
		{"margen propio sin categoría", 80_000, 0, pb(2500), 100_000, 2500, ""},
		{"margen propio con categoría que no existe", 80_000, 99_999, pb(2500), 100_000, 2500, ""},
		{"tope 1.000 %", 80_000, 0, pb(100_000), 880_000, 100_000, ""},
		// Precio por kg de un pesable: $1.234,56/kg + 25 % = $1.543,20 → $1.550.
		{"precio por kg", 123_456, 0, pb(2500), 155_000, 2500, ""},
		{"margen negativo", 80_000, ta.bebidas, pb(-1), 0, 0, "El margen va de 0 a 1000 %."},
		{"margen arriba del tope", 80_000, ta.bebidas, pb(100_001), 0, 0, "El margen va de 0 a 1000 %."},
		{"sin categoría y sin margen", 80_000, 0, nil, 0, 0, "Esa categoría no existe."},
		{"costo 0 con margen", 0, 0, pb(3000), 0, 0, "El costo tiene que ser mayor que cero."},
		{"precio pasa el máximo", int64(dinero.MaxImporteCentavos), 0, pb(3000), 0, 0, "Con ese costo el precio pasa el máximo."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s, err := ta.svc.PrecioSugerido(t.Context(), dinero.Centavos(c.costo), c.categoria, c.margen)
			if c.error != "" {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Mensaje != c.error || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("error = %v; quiero datos_invalidos %q", err, c.error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// «Cómo sale el precio»: costo + margen = sin redondear; + redondeo = precio.
			if int64(s.SinRedondearCentavos) != c.costo+int64(s.MargenCentavos) || s.SinRedondearCentavos+s.RedondeoCentavos != s.PrecioCentavos {
				t.Errorf("desglose que no cierra: %+v", s)
			}
			s.MargenCentavos, s.SinRedondearCentavos, s.RedondeoCentavos = 0, 0, 0
			quiero := servicio.SugerenciaPrecio{PrecioCentavos: dinero.Centavos(c.precio), MargenPB: dinero.PuntosBasicos(c.margenPB), MultiploCentavos: multiploPrueba}
			if s != quiero {
				t.Errorf("sugerencia = %+v; quiero %+v", s, quiero)
			}
		})
	}
}

// RF-40: el ejemplo de la ficha: costo final $1.936 + 35 % = $2.613,60 → $2.650 (+$36,40).
func TestPrecioSugerido_Desglose_RF40(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	s, err := ta.svc.PrecioSugerido(t.Context(), 193_600, 0, pb(3500))
	if err != nil {
		t.Fatal(err)
	}
	if s.MargenCentavos != 67_760 || s.SinRedondearCentavos != 261_360 || s.RedondeoCentavos != 3_640 || s.PrecioCentavos != 265_000 {
		t.Errorf("desglose = %+v", s)
	}
}
