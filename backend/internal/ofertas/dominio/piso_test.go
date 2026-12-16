// RN-25 (piso de margen: costo total × pb/10000, descuento máximo seguro, costo
// estimado), RN-17 (margen estimado de producto o categoría), RN-06 (pesables
// por kg y gramos), CP-58, RF-85 b (simulador), RNF-12 (enteros): pruebas puras
// de tabla del dominio ofertas. T-PC5-01, tanda 1 (hoy fallan: el paquete no existe).
//
// Contrato que asumen estas pruebas (backend/internal/ofertas/dominio/piso.go;
// tipos Oferta e ItemOferta en oferta_test.go):
//
//	// Costo por unidad (o por kg) del ítem y si es estimado. Real si CostoReal;
//	// si no, ⌈PrecioNormal × 10000 / (10000 + MargenEstimadoPB)⌉ (techo, RN-17).
//	func CostoUnitario(it ItemOferta) (dinero.Centavos, bool, error)
//
//	type Evaluacion struct {
//		PrecioNormalCentavos          dinero.Centavos // Σ cantidad × precio normal del conjunto mínimo
//		PrecioOfertaCentavos          dinero.Centavos // PRECIO, CANTIDAD, COMBO: el precio; CRUZADA: normal − descuento
//		DescuentoCentavos             dinero.Centavos // normal − oferta (CRUZADA en pb: complemento × pb / 10000 truncado)
//		CostoTotalCentavos            dinero.Centavos // C = Σ dinero.ImporteLinea(costo, cantidad)
//		CostoEstimado                 bool            // algún ítem con costo estimado
//		MargenCentavos                dinero.Centavos // oferta − C (M1)
//		MargenPB                      *dinero.PuntosBasicos // ProporcionPB(M1, C) sobre costo, truncado; nil si C == 0
//		MargenSinOfertaCentavos       dinero.Centavos // normal − C (M0)
//		MargenRequeridoCentavos       dinero.Centavos // R = ⌈C × MargenMinimoPB / 10000⌉
//		CumplePiso                    bool            // oferta − C >= R (sin división)
//		DescuentoMaximoSeguroCentavos dinero.Centavos // máx(0, normal − C − R)
//		VentasExtraCada100            *int64          // ⌈100 × M0 / M1⌉ − 100; nil si NoAlcanza
//		NoAlcanza                     bool            // M1 <= 0
//	}
//	func Evaluar(o Oferta) (Evaluacion, error)
//
// El conjunto mínimo es 1 unidad (PRECIO), N (CANTIDAD), los ítems (COMBO) o
// disparadores + complemento (CRUZADA), cada uno con su CantidadMilesimas.
package dominio_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func pesable(id int64, rol dominio.Rol, gramos int64, precioKg, costoKg int64, real bool, margenPB int64) dominio.ItemOferta {
	return dominio.ItemOferta{ProductoID: id, Nombre: "Q", Rol: rol, CantidadMilesimas: dinero.Milesimas(gramos),
		TipoProducto: dominio.TipoProductoPesable, PrecioNormalCentavos: dinero.Centavos(precioKg),
		CostoCentavos: dinero.Centavos(costoKg), CostoReal: real, MargenEstimadoPB: dinero.PuntosBasicos(margenPB)}
}

func conCosto(it dominio.ItemOferta, costo int64) dominio.ItemOferta {
	it.CostoCentavos, it.CostoReal = dinero.Centavos(costo), true
	return it
}

// panManteca es la cruzada de los CP-58: pan dispara ($1.000), manteca es el complemento ($2.000).
func panManteca(costoPan, costoManteca int64, descuento int64) dominio.Oferta {
	return dominio.Oferta{Titulo: "Pan con manteca", Tipo: dominio.TipoCruzada, DescuentoCentavos: dinero.Centavos(descuento),
		MargenMinimoPB: 1500, VigenciaDesde: desde, VigenciaHasta: hasta,
		Items: []dominio.ItemOferta{
			conCosto(itemNormal(60, dominio.RolDisparador, 1000, 100_000), costoPan),
			conCosto(itemNormal(62, dominio.RolComplemento, 1000, 200_000), costoManteca),
		}}
}

func yogures(precio int64, costo int64) dominio.Oferta {
	o := baseOferta(dominio.TipoCantidad)
	o.PrecioCentavos = dinero.Centavos(precio)
	o.Items[0] = conCosto(o.Items[0], costo)
	return o
}

// RN-25 RN-17 RN-06: costo real, estimado con techo y pesables por kg.
func TestPiso_CostoRealYEstimado(t *testing.T) {
	casos := []struct {
		nombre   string
		item     dominio.ItemOferta
		costo    int64
		estimado bool
	}{
		{"real", conCosto(itemNormal(1, dominio.RolItem, 1000, 120_000), 95_000), 95_000, false},
		{"estimado: $1.200 con 20 % = $1.000", dominio.ItemOferta{PrecioNormalCentavos: 120_000, MargenEstimadoPB: 2000}, 100_000, true},
		{"estimado con techo: 100000×10000/13333 = 75001,9 → 75002", dominio.ItemOferta{PrecioNormalCentavos: 100_000, MargenEstimadoPB: 3333}, 75_002, true},
		{"estimado con margen 0 = precio", dominio.ItemOferta{PrecioNormalCentavos: 120_000}, 120_000, true},
		{"estimado exacto no sube: 115000 con 15 % = 100000", dominio.ItemOferta{PrecioNormalCentavos: 115_000, MargenEstimadoPB: 1500}, 100_000, true},
		{"pesable estimado por kg: $12.000 con 50 % = $8.000/kg", pesable(1, dominio.RolComplemento, 100, 1_200_000, 0, false, 5000), 800_000, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, est, err := dominio.CostoUnitario(c.item)
			if err != nil || int64(got) != c.costo || est != c.estimado {
				t.Fatalf("CostoUnitario = %d estimado=%v err=%v; quiero %d estimado=%v", got, est, err, c.costo, c.estimado)
			}
		})
	}

	t.Run("pesable real: 250 g a $7.500/kg cuestan $1.875 (RN-06)", func(t *testing.T) {
		o := panManteca(60_000, 120_000, 30_000)
		o.Items[1] = pesable(61, dominio.RolComplemento, 250, 1_200_000, 750_000, true, 0)
		ev, err := dominio.Evaluar(o)
		if err != nil || ev.CostoTotalCentavos != 247_500 || ev.CostoEstimado { // 60.000 + 187.500
			t.Fatalf("C=%d estimado=%v err=%v; quiero 247500 real", ev.CostoTotalCentavos, ev.CostoEstimado, err)
		}
	})

	t.Run("un ítem estimado marca todo el costo como estimado", func(t *testing.T) {
		o := panManteca(60_000, 0, 30_000)
		o.Items[1] = pesable(61, dominio.RolComplemento, 100, 1_200_000, 0, false, 5000) // 100 g × $8.000/kg = $800
		ev, err := dominio.Evaluar(o)
		if err != nil || ev.CostoTotalCentavos != 140_000 || !ev.CostoEstimado {
			t.Fatalf("C=%d estimado=%v err=%v; quiero 140000 estimado", ev.CostoTotalCentavos, ev.CostoEstimado, err)
		}
		if ev.PrecioNormalCentavos != 220_000 || ev.PrecioOfertaCentavos != 190_000 || ev.MargenCentavos != 50_000 {
			t.Errorf("normal=%d oferta=%d margen=%d; quiero 220000/190000/50000", ev.PrecioNormalCentavos, ev.PrecioOfertaCentavos, ev.MargenCentavos)
		}
	})
}

// CP-58 RN-25: el descuento máximo seguro cumple el piso y un centavo más no.
func TestCP58_DescuentoMaximoSeguro(t *testing.T) {
	t.Run("piso 15 %: máximo $930 cumple, $930,01 no", func(t *testing.T) {
		// Normal $3.000, costo $1.800, piso 15 % = $270 → máximo 3000−1800−270 = $930.
		ok, err := dominio.Evaluar(panManteca(60_000, 120_000, 93_000))
		if err != nil || !ok.CumplePiso || ok.DescuentoMaximoSeguroCentavos != 93_000 || ok.MargenRequeridoCentavos != 27_000 || ok.MargenCentavos != 27_000 {
			t.Fatalf("en el máximo: %+v err=%v", ok, err)
		}
		mas, err := dominio.Evaluar(panManteca(60_000, 120_000, 93_001))
		if err != nil || mas.CumplePiso || mas.DescuentoMaximoSeguroCentavos != 93_000 {
			t.Fatalf("un centavo más: %+v err=%v", mas, err)
		}
	})

	t.Run("el piso se redondea hacia arriba: costo $1.800,01 → piso 27.001, máximo 92.998", func(t *testing.T) {
		ok, _ := dominio.Evaluar(panManteca(60_001, 120_000, 92_998))
		mas, _ := dominio.Evaluar(panManteca(60_001, 120_000, 92_999))
		if !ok.CumplePiso || ok.MargenRequeridoCentavos != 27_001 || ok.DescuentoMaximoSeguroCentavos != 92_998 || mas.CumplePiso {
			t.Fatalf("en el máximo: %+v; un centavo más cumple=%v", ok, mas.CumplePiso)
		}
	})

	t.Run("costo 0: todo el precio es margen, no hay piso y el margen % no existe", func(t *testing.T) {
		ev, err := dominio.Evaluar(panManteca(0, 0, 100_000))
		if err != nil || !ev.CumplePiso || ev.MargenRequeridoCentavos != 0 || ev.DescuentoMaximoSeguroCentavos != 300_000 || ev.MargenPB != nil {
			t.Fatalf("ev = %+v err=%v", ev, err)
		}
	})

	t.Run("sin descuento seguro: costo $950 sobre $1.000 → máximo 0 y $0,01 ya no cumple", func(t *testing.T) {
		o := panManteca(95_000, 95_000, 1)
		o.Items[1].PrecioNormalCentavos = 100_000
		ev, err := dominio.Evaluar(o)
		if err != nil || ev.DescuentoMaximoSeguroCentavos != 0 || ev.CumplePiso {
			t.Fatalf("ev = %+v err=%v; quiero máximo 0 y no cumple", ev, err)
		}
	})

	t.Run("piso en 0: cumple mientras el margen no sea negativo", func(t *testing.T) {
		o := panManteca(60_000, 120_000, 120_000) // oferta = costo → margen 0
		o.MargenMinimoPB = 0
		ev, _ := dominio.Evaluar(o)
		o.DescuentoCentavos = 120_001
		mas, _ := dominio.Evaluar(o)
		if !ev.CumplePiso || ev.DescuentoMaximoSeguroCentavos != 120_000 || mas.CumplePiso {
			t.Fatalf("en el límite: %+v; un centavo más cumple=%v", ev, mas.CumplePiso)
		}
	})

	t.Run("PRECIO: precio mínimo seguro $1.380 de un yogur de $2.000 con costo $1.200", func(t *testing.T) {
		o := baseOferta(dominio.TipoPrecio)
		o.Items[0] = conCosto(o.Items[0], 120_000)
		o.PrecioCentavos = 138_000
		ok, _ := dominio.Evaluar(o)
		o.PrecioCentavos = 137_999
		mal, _ := dominio.Evaluar(o)
		if !ok.CumplePiso || ok.DescuentoMaximoSeguroCentavos != 62_000 || mal.CumplePiso {
			t.Fatalf("en el piso: %+v; un centavo menos cumple=%v", ok, mal.CumplePiso)
		}
	})

	t.Run("CANTIDAD y COMBO usan el conjunto mínimo", func(t *testing.T) {
		ev, err := dominio.Evaluar(yogures(350_000, 120_000)) // conjunto: 2 yogures
		if err != nil || !ev.CumplePiso || ev.CostoTotalCentavos != 240_000 || ev.MargenRequeridoCentavos != 36_000 || ev.DescuentoMaximoSeguroCentavos != 124_000 {
			t.Fatalf("cantidad: %+v err=%v", ev, err)
		}
		c := baseOferta(dominio.TipoCombo)
		c.Items[0], c.Items[1] = conCosto(c.Items[0], 100_000), conCosto(c.Items[1], 90_000) // C = 190.000, R = 28.500
		ev, err = dominio.Evaluar(c)
		if err != nil || ev.PrecioNormalCentavos != 330_000 || ev.DescuentoMaximoSeguroCentavos != 111_500 || !ev.CumplePiso {
			t.Fatalf("combo: %+v err=%v", ev, err)
		}
	})
}

// RF-85 b: margen $ y % sobre costo (truncado), y cuántas ventas más hacen falta.
func TestSimulador_MargenYVentasExtra(t *testing.T) {
	ptr := func(v int64) *int64 { return &v }
	casos := []struct {
		nombre    string
		oferta    dominio.Oferta
		descuento int64
		margen    int64
		pb        int64
		extra     *int64
		noAlcanza bool
	}{
		{"2 yogures a $3.500: margen $1.100 (45,83 %), 46 ventas más", yogures(350_000, 120_000), 50_000, 110_000, 4583, ptr(46), false},
		{"división exacta: margen $800 → 100 ventas más", yogures(320_000, 120_000), 80_000, 80_000, 3333, ptr(100), false},
		{"sin descuento: 0 ventas más", yogures(400_000, 120_000), 0, 160_000, 6666, ptr(0), false},
		{"margen exactamente 0: no alcanza", yogures(240_000, 120_000), 160_000, 0, 0, nil, true},
		{"margen negativo: no alcanza", yogures(200_000, 120_000), 200_000, -40_000, -1666, nil, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ev, err := dominio.Evaluar(c.oferta)
			if err != nil {
				t.Fatal(err)
			}
			if int64(ev.DescuentoCentavos) != c.descuento || int64(ev.MargenCentavos) != c.margen || ev.MargenSinOfertaCentavos != 160_000 {
				t.Errorf("descuento=%d margen=%d sinOferta=%d; quiero %d/%d/160000", ev.DescuentoCentavos, ev.MargenCentavos, ev.MargenSinOfertaCentavos, c.descuento, c.margen)
			}
			if ev.MargenPB == nil || int64(*ev.MargenPB) != c.pb {
				t.Errorf("MargenPB = %v; quiero %d (sobre costo, truncado)", ev.MargenPB, c.pb)
			}
			if ev.NoAlcanza != c.noAlcanza {
				t.Errorf("NoAlcanza = %v", ev.NoAlcanza)
			}
			switch {
			case c.extra == nil && ev.VentasExtraCada100 != nil:
				t.Errorf("VentasExtraCada100 = %d; quiero nil", *ev.VentasExtraCada100)
			case c.extra != nil && (ev.VentasExtraCada100 == nil || *ev.VentasExtraCada100 != *c.extra):
				t.Errorf("VentasExtraCada100 = %v; quiero %d", ev.VentasExtraCada100, *c.extra)
			}
		})
	}

	t.Run("cruzada en porcentaje: 10 % de $333,33 es $33,33 (truncado)", func(t *testing.T) {
		o := panManteca(60_000, 20_000, 0)
		o.DescuentoPB = 1000
		o.Items[1].PrecioNormalCentavos = 33_333
		ev, err := dominio.Evaluar(o)
		if err != nil || ev.DescuentoCentavos != 3_333 || ev.PrecioNormalCentavos != 133_333 || ev.PrecioOfertaCentavos != 130_000 {
			t.Fatalf("ev = %+v err=%v; quiero descuento 3333 sobre 133333", ev, err)
		}
	})
}

// PC-5 H4, RN-25, RN-17: vector compartido testdata/dinero/piso_costo.json con
// shared/dinero y pos/dominio (el costo estimado sube al centavo).
func TestPiso_VectorCompartido_PC5H4(t *testing.T) {
	var v struct {
		Piso []struct {
			Nombre    string `json:"nombre"`
			Precio    int64  `json:"precio_centavos"`
			Margen    int64  `json:"margen_pb"`
			Minimo    int64  `json:"margen_minimo_pb"`
			Costo     int64  `json:"costo_esperado_centavos"`
			Requerido int64  `json:"requerido_esperado_centavos"`
			Cumple    bool   `json:"cumple"`
		} `json:"piso"`
	}
	datos, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "dinero", "piso_costo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Piso) == 0 {
		t.Fatalf("vector inválido: %v", err)
	}
	for _, c := range v.Piso {
		o := baseOferta(dominio.TipoPrecio)
		o.PrecioCentavos = dinero.Centavos(c.Precio)
		o.MargenMinimoPB = dinero.PuntosBasicos(c.Minimo)
		o.Items = []dominio.ItemOferta{{ProductoID: 1, Nombre: "Q", Rol: o.Items[0].Rol, CantidadMilesimas: 1000,
			PrecioNormalCentavos: dinero.Centavos(c.Precio), MargenEstimadoPB: dinero.PuntosBasicos(c.Margen)}}
		ev, err := dominio.Evaluar(o)
		if err != nil {
			t.Fatalf("%s: %v", c.Nombre, err)
		}
		if int64(ev.CostoTotalCentavos) != c.Costo || int64(ev.MargenRequeridoCentavos) != c.Requerido || ev.CumplePiso != c.Cumple {
			t.Errorf("%s: costo %d requerido %d cumple %v; quiero %d %d %v", c.Nombre,
				ev.CostoTotalCentavos, ev.MargenRequeridoCentavos, ev.CumplePiso, c.Costo, c.Requerido, c.Cumple)
		}
	}
}
