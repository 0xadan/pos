// RF-17, RNF-12, 7.2 (T-PC6-01): costo unitario por pack y comparación de cotizaciones de listas de
// corredores. Todo en enteros con shared/dinero; nada de float.
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestListaProveedor_CostoUnitarioYDiferencia_RF17(t *testing.T) {
	costos := []struct {
		nombre string
		precio dinero.Centavos
		pack   int64
		quiero dinero.Centavos
		err    error
	}{
		{"pack de 1", 125000, 1, 125000, nil},
		{"exacto", 3_840_000, 12, 320_000, nil},
		{"mitad lejos de cero hacia arriba", 1001, 2, 501, nil}, // 500,5
		{"redondea hacia abajo", 1004, 3, 335, nil},             // 334,67 -> 335; 1004/3
		{"un centavo entre dos queda en 1", 1, 2, 1, nil},       // 0,5 -> 1
		{"menos de un centavo", 1, 3, 0, dominio.ErrCostoUnitarioMenorCentavo},
		{"un centavo entre 9999", 1, 9999, 0, dominio.ErrCostoUnitarioMenorCentavo},
		{"pack cero", 100, 0, 0, dominio.ErrPackInvalido},
		{"pack negativo", 100, -1, 0, dominio.ErrPackInvalido},
		{"pack enorme", 100, 10000, 0, dominio.ErrPackInvalido},
		{"costo cero", 0, 1, 0, dominio.ErrCostoLista},
		{"costo negativo", -5, 1, 0, dominio.ErrCostoLista},
		{"costo sobre el tope", dinero.MaxImporteCentavos + 1, 1, 0, dominio.ErrCostoLista},
	}
	for _, c := range costos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.CostoUnitarioLista(c.precio, c.pack)
			if !errors.Is(err, c.err) {
				t.Fatalf("CostoUnitarioLista(%d, %d) error = %v; quiero %v", c.precio, c.pack, err, c.err)
			}
			if err == nil && got != c.quiero {
				t.Errorf("CostoUnitarioLista(%d, %d) = %d; quiero %d", c.precio, c.pack, got, c.quiero)
			}
		})
	}

	difs := []struct {
		nombre   string
		max, min dinero.Centavos
		centavos dinero.Centavos
		pb       *dinero.PuntosBasicos
	}{
		{"iguales", 500, 500, 0, pbl(0)},
		{"50 por ciento", 1500, 1000, 500, pbl(5000)},
		{"trunca hacia cero", 1000, 999, 1, pbl(10)}, // 10,01 pb
		{"mínimo cero: sin porcentaje", 500, 0, 500, nil},
	}
	for _, d := range difs {
		t.Run("dif "+d.nombre, func(t *testing.T) {
			c, p := dominio.DiferenciaListas(d.max, d.min)
			if c != d.centavos {
				t.Errorf("centavos = %d; quiero %d", c, d.centavos)
			}
			if (p == nil) != (d.pb == nil) || (p != nil && *p != *d.pb) {
				t.Errorf("pb = %v; quiero %v", p, d.pb)
			}
		})
	}
}

func pbl(v dinero.PuntosBasicos) *dinero.PuntosBasicos { return &v }

func cot(id, prov int64, nombre, vig string, precio dinero.Centavos, pack int64) dominio.CotizacionLista {
	return dominio.CotizacionLista{ID: id, ProveedorID: prov, ProveedorNombre: nombre, VigenciaDesde: vig,
		UnidadesPorPack: pack, PrecioCostoCentavos: precio}
}

func TestListaProveedor_ComparacionEmpatesYFechas_RF17(t *testing.T) {
	t.Run("sin cotizaciones", func(t *testing.T) {
		c, err := dominio.CompararCotizaciones(nil)
		if err != nil || c.CantidadProveedores != 0 || len(c.Cotizaciones) != 0 || c.MejorProveedorID != 0 || c.DiferenciaMaxPB != nil {
			t.Errorf("CompararCotizaciones(nil) = %+v, %v", c, err)
		}
	})
	t.Run("un solo proveedor: sin porcentaje", func(t *testing.T) {
		c, err := dominio.CompararCotizaciones([]dominio.CotizacionLista{cot(1, 7, "Norte", "2026-12-01", 1200, 12)})
		if err != nil {
			t.Fatal(err)
		}
		if c.CantidadProveedores != 1 || c.MejorProveedorID != 7 || c.MejorCostoUnitarioCentavos != 100 ||
			c.DiferenciaMaxCentavos != 0 || c.DiferenciaMaxPB != nil || !c.Cotizaciones[0].EsMejor {
			t.Errorf("= %+v", c)
		}
	})
	t.Run("normaliza por pack y elige el más barato por unidad", func(t *testing.T) {
		// A: 12 u a 1.200 = 100 c/u. B: 1 u a 120 = 120 c/u. C: 6 u a 540 = 90 c/u.
		c, err := dominio.CompararCotizaciones([]dominio.CotizacionLista{
			cot(1, 1, "A", "2026-12-01", 1200, 12), cot(2, 2, "B", "2026-12-01", 120, 1), cot(3, 3, "C", "2026-12-01", 540, 6)})
		if err != nil {
			t.Fatal(err)
		}
		if c.MejorProveedorID != 3 || c.MejorCostoUnitarioCentavos != 90 || c.DiferenciaMaxCentavos != 30 ||
			c.DiferenciaMaxPB == nil || *c.DiferenciaMaxPB != 3333 || c.CantidadProveedores != 3 {
			t.Errorf("= %+v", c)
		}
		orden := []int64{3, 1, 2}
		for i, q := range c.Cotizaciones {
			if q.ProveedorID != orden[i] || q.EsMejor != (i == 0) {
				t.Errorf("posición %d: proveedor %d es_mejor %v; quiero %d", i, q.ProveedorID, q.EsMejor, orden[i])
			}
		}
	})
	t.Run("última por proveedor: vigencia_desde y después id", func(t *testing.T) {
		c, err := dominio.CompararCotizaciones([]dominio.CotizacionLista{
			cot(1, 1, "A", "2026-12-10", 900, 1), // más nueva por fecha aunque id menor
			cot(2, 1, "A", "2026-12-01", 100, 1),
			cot(3, 2, "B", "2026-12-05", 800, 1),
			cot(4, 2, "B", "2026-12-05", 850, 1), // misma fecha: gana el id mayor
		})
		if err != nil {
			t.Fatal(err)
		}
		if c.CantidadProveedores != 2 || len(c.Cotizaciones) != 2 {
			t.Fatalf("= %+v", c)
		}
		if c.MejorProveedorID != 2 || c.MejorCostoUnitarioCentavos != 850 || c.DiferenciaMaxCentavos != 50 {
			t.Errorf("= %+v", c)
		}
		if c.Cotizaciones[0].ID != 4 || c.Cotizaciones[1].ID != 1 {
			t.Errorf("ids = %d, %d; quiero 4, 1", c.Cotizaciones[0].ID, c.Cotizaciones[1].ID)
		}
	})
	t.Run("empate: más reciente primero y después id de proveedor", func(t *testing.T) {
		entrada := []dominio.CotizacionLista{
			cot(1, 3, "C", "2026-12-01", 100, 1), cot(2, 2, "B", "2026-12-09", 100, 1), cot(3, 1, "A", "2026-12-09", 100, 1)}
		for _, perm := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 0}} {
			var e []dominio.CotizacionLista
			for _, i := range perm {
				e = append(e, entrada[i])
			}
			c, err := dominio.CompararCotizaciones(e)
			if err != nil {
				t.Fatal(err)
			}
			if c.MejorProveedorID != 1 || c.Cotizaciones[0].ProveedorID != 1 || c.Cotizaciones[1].ProveedorID != 2 || c.Cotizaciones[2].ProveedorID != 3 {
				t.Errorf("orden %v: = %d, %d, %d", perm, c.Cotizaciones[0].ProveedorID, c.Cotizaciones[1].ProveedorID, c.Cotizaciones[2].ProveedorID)
			}
			if c.DiferenciaMaxCentavos != 0 || c.DiferenciaMaxPB == nil || *c.DiferenciaMaxPB != 0 {
				t.Errorf("dif = %d, %v; quiero 0 y 0 pb", c.DiferenciaMaxCentavos, c.DiferenciaMaxPB)
			}
			if !c.Cotizaciones[0].EsMejor || c.Cotizaciones[1].EsMejor {
				t.Error("solo la primera es mejor")
			}
		}
	})
	t.Run("una cotización inválida corta", func(t *testing.T) {
		if _, err := dominio.CompararCotizaciones([]dominio.CotizacionLista{cot(1, 1, "A", "2026-12-01", 1, 3)}); err == nil {
			t.Error("aceptó un costo unitario menor a un centavo")
		}
	})
}
