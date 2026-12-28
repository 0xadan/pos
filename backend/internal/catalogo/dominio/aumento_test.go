// RF-13 RF-40 @PC-1 HU-06 "Precio redondeado al múltiplo más cercano"
// (T-PC1-20, 02-plan.md "Diseño > Aumento masivo" y "Costo + margen",
// hueco 7): cálculo del aumento masivo y del precio desde el costo.
// % → base + AplicarPorcentaje(base, pb) (al centavo, mitad lejos de cero) y
// después RedondearPrecio al múltiplo más cercano (una suba nunca queda igual
// ni más baja); $ → base + valor, sin
// redondeo. Solo aumentos positivos: pb 1..1.000.000, importe > 0.
//
// Contrato que asumen estas pruebas (catalogo/dominio):
//
//	type TipoAumento string
//	const (AumentoPorcentaje TipoAumento = "PORCENTAJE"; AumentoImporte TipoAumento = "IMPORTE")
//	const MaxAumentoPB = 1_000_000
//	type FiltroAumento struct { CategoriaID, RubroID int64; Marca string; ProveedorID int64 } // cero / "" = sin ese filtro
//	type PedidoAumento struct { Filtro FiltroAumento; Tipo TipoAumento; ValorPB dinero.PuntosBasicos; ValorCentavos dinero.Centavos }
//	func (PedidoAumento) Validar() error // *Error datos_invalidos: tipo, valor o ningún filtro
//	func CalcularAumento(base dinero.Centavos, p PedidoAumento, multiplo dinero.Centavos) (dinero.Centavos, error)
//	func PrecioDesdeCosto(costo dinero.Centavos, margen dinero.PuntosBasicos, multiplo dinero.Centavos) (dinero.Centavos, error)
package dominio_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func porcentaje(pb int64) dominio.PedidoAumento {
	return dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{CategoriaID: 1},
		Tipo:   dominio.AumentoPorcentaje, ValorPB: dinero.PuntosBasicos(pb),
	}
}

func importe(c int64) dominio.PedidoAumento {
	return dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{CategoriaID: 1},
		Tipo:   dominio.AumentoImporte, ValorCentavos: dinero.Centavos(c),
	}
}

func codigoDominio(err error) string {
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		return e.Codigo
	}
	return ""
}

// RF-13 RF-40 HU-06: los números del escenario ($1.000 +13% → $1.150; si da
// $1.180 → $1.200) con múltiplo $50, y los bordes del redondeo.
func TestCalcularAumento(t *testing.T) {
	casos := []struct {
		nombre   string
		base     int64
		pedido   dominio.PedidoAumento
		multiplo int64
		want     int64
	}{
		{"HU-06: +13% sobre $1.000 da $1.130 → $1.150", 100_000, porcentaje(1300), 5000, 115_000},
		{"HU-06: +18% sobre $1.000 da $1.180 → $1.200", 100_000, porcentaje(1800), 5000, 120_000},
		{"ya múltiplo queda igual: +10% sobre $1.000 = $1.100", 100_000, porcentaje(1000), 5000, 110_000},
		{"múltiplo 0: sin redondeo", 100_000, porcentaje(1300), 0, 113_000},
		{"% al centavo mitad lejos de cero: 33.335 × 10% = 3.333,5 → 3.334", 33_335, porcentaje(1000), 0, 36_669},
		{"% al centavo: 33.334 × 10% = 3.333,4 → 3.333", 33_334, porcentaje(1000), 0, 36_667},
		// 1.005 × 10% = 100,5 → 101 → 1.106 → múltiplo 4 → 1.108 (truncando
		// daría 1.105 → 1.104): el centavo se redondea antes.
		{"redondeo al centavo antes del múltiplo", 1005, porcentaje(1000), 4, 1108},
		{"CP-43: baja al más cercano: +12% sobre $1.000 → $1.100", 100_000, porcentaje(1200), 5000, 110_000},
		{"una suba no vuelve al precio anterior: +2% sobre $1.000 → $1.050", 100_000, porcentaje(200), 5000, 105_000},
		{"una suba no queda más baja: +1% sobre $1.060 → $1.100", 106_000, porcentaje(100), 5000, 110_000},
		{"una baja no sube: -2% sobre $1.000 queda igual", 100_000, porcentaje(-200), 5000, 100_000},
		{"una baja no sube: -1% sobre $1.040 queda igual", 104_000, porcentaje(-100), 5000, 104_000},
		{"baja al más cercano: -10% sobre $1.130 → $1.000", 113_000, porcentaje(-1000), 5000, 100_000},
		{"$ no redondea: +$50,50 sobre $1.000 = $1.050,50", 100_000, importe(5050), 5000, 105_050},
		{"precio_kg: +10% sobre $12.000/kg = $13.200/kg", 1_200_000, porcentaje(1000), 5000, 1_320_000},
		{"precio_kg: +13% sobre $12.345/kg = 1.394.985 → 1.395.000", 1_234_500, porcentaje(1300), 5000, 1_395_000},
		{"tope del %: +10.000% (1.000.000 pb)", 100, porcentaje(dominio.MaxAumentoPB), 0, 10_100},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.CalcularAumento(dinero.Centavos(c.base), 0, c.pedido, dinero.Centavos(c.multiplo))
			if err != nil {
				t.Fatalf("CalcularAumento: %v", err)
			}
			if got != dinero.Centavos(c.want) {
				t.Errorf("CalcularAumento(%d) = %d; quiero %d", c.base, got, c.want)
			}
		})
	}
}

// RF-13 (T-NUE-29): se puede bajar, no más del 99,99 %; el desborde de int64 es error.
func TestCalcularAumento_Errores(t *testing.T) {
	invalidos := []struct {
		nombre string
		pedido dominio.PedidoAumento
	}{
		{"pb 0", porcentaje(0)},
		{"baja del 100 %", porcentaje(-10_000)},
		{"pb > 1.000.000", porcentaje(dominio.MaxAumentoPB + 1)},
		{"importe 0", importe(0)},
		{"baja fuera de tope", importe(-int64(dinero.MaxImporteCentavos) - 1)},
		{"tipo desconocido", dominio.PedidoAumento{Filtro: dominio.FiltroAumento{CategoriaID: 1}, Tipo: "BAJA", ValorPB: 1000}},
	}
	for _, c := range invalidos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.CalcularAumento(100_000, 0, c.pedido, 5000)
			if codigoDominio(err) != dominio.CodigoDatosInvalidos {
				t.Errorf("err = %v; quiero datos_invalidos", err)
			}
		})
	}

	desbordes := []struct {
		nombre   string
		base     int64
		pedido   dominio.PedidoAumento
		multiplo int64
	}{
		{"$ pasa de int64", math.MaxInt64 - 10, importe(100), 0},
		{"% pasa de int64", math.MaxInt64 / 2, porcentaje(dominio.MaxAumentoPB), 0},
		// 9.222.449.791.875.588.243 + 0,01% = MaxInt64 − 5, que sube al múltiplo de 10.000.
		{"el múltiplo pasa de int64", 9_222_449_791_875_588_243, porcentaje(1), 10_000},
	}
	for _, c := range desbordes {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.CalcularAumento(dinero.Centavos(c.base), 0, c.pedido, dinero.Centavos(c.multiplo))
			if !errors.Is(err, dinero.ErrDesborde) {
				t.Errorf("err = %v; quiero dinero.ErrDesborde", err)
			}
		})
	}
}

// RF-13 hueco 8 (opción b): al menos un filtro; se combinan en Y.
func TestPedidoAumento_Validar(t *testing.T) {
	ok := []dominio.FiltroAumento{
		{CategoriaID: 3}, {RubroID: 1}, {Marca: "coca-cola"}, {ProveedorID: 2},
		{CategoriaID: 3, Marca: "Coca-Cola"},
	}
	for _, f := range ok {
		p := porcentaje(1000)
		p.Filtro = f
		if err := p.Validar(); err != nil {
			t.Errorf("filtro %+v: %v", f, err)
		}
	}
	for _, f := range []dominio.FiltroAumento{{}, {Marca: "   "}} {
		p := porcentaje(1000)
		p.Filtro = f
		if err := p.Validar(); codigoDominio(err) != dominio.CodigoDatosInvalidos {
			t.Errorf("filtro %+v: err = %v; quiero datos_invalidos (sin filtros)", f, err)
		}
	}
	if err := porcentaje(0).Validar(); codigoDominio(err) != dominio.CodigoDatosInvalidos {
		t.Errorf("pb 0: err = %v; quiero datos_invalidos", err)
	}
	if err := importe(-1).Validar(); err != nil {
		t.Errorf("importe -1 (bajar): err = %v", err)
	}
	// Revisión T-PC1-20 ronda 1 (8): el $ tiene tope propio con mensaje propio.
	if err := importe(int64(dinero.MaxImporteCentavos)).Validar(); err != nil {
		t.Errorf("importe máximo: %v", err)
	}
	err := importe(int64(dinero.MaxImporteCentavos) + 1).Validar()
	if codigoDominio(err) != dominio.CodigoDatosInvalidos || !strings.Contains(err.Error(), "100.000.000") {
		t.Errorf("importe sobre el máximo: err = %v; quiero datos_invalidos con el tope", err)
	}
}

// RF-40 (decisión 9, margen = recargo sobre el costo): precio = costo ×
// (1 + margen/10000), al centavo, y al múltiplo más cercano.
func TestPrecioDesdeCosto(t *testing.T) {
	casos := []struct {
		nombre              string
		costo, margen, mult int64
		want                int64
	}{
		{"$800 + 30% = $1.040 → $1.050", 80_000, 3000, 5000, 105_000},
		{"margen 0: el redondeo no baja del costo", 80_001, 0, 5000, 85_000},
		{"CP-43: costo $110 sin margen → $150", 11_000, 0, 5000, 15_000},
		{"CP-43: costo $100 + 10 % = $110 → $100", 10_000, 1000, 5000, 10_000},
		{"ya múltiplo", 100_000, 2000, 5000, 120_000},
		{"múltiplo 0: sin redondeo", 80_000, 3333, 0, 106_664},
		{"al centavo mitad lejos de cero: 1.005 × 10% = 100,5 → 101", 1005, 1000, 0, 1106},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.PrecioDesdeCosto(dinero.Centavos(c.costo), dinero.PuntosBasicos(c.margen), dinero.Centavos(c.mult))
			if err != nil {
				t.Fatalf("PrecioDesdeCosto: %v", err)
			}
			if got != dinero.Centavos(c.want) {
				t.Errorf("PrecioDesdeCosto(%d, %d) = %d; quiero %d", c.costo, c.margen, got, c.want)
			}
		})
	}
	if _, err := dominio.PrecioDesdeCosto(math.MaxInt64-10, 3000, 0); !errors.Is(err, dinero.ErrDesborde) {
		t.Errorf("desborde: err = %v; quiero dinero.ErrDesborde", err)
	}
}

// RF-40 (ADR 0110): con un redondeo elegido, un aumento en $ tampoco queda igual.
func TestCalcularAumento_ImporteConRedondeoElegido(t *testing.T) {
	m := dinero.Centavos(5000)
	p := importe(1000)
	p.Multiplo = &m
	got, err := dominio.CalcularAumento(100_000, 0, p, 0)
	if err != nil || got != 105_000 {
		t.Errorf("+$10 sobre $1.000 = %d, %v; quiero 105000", got, err)
	}
}

// RF-13 RF-40 (ADR 0110): el piso del aumento masivo es el costo que queda.
func TestCalcularAumento_PisoDeCosto(t *testing.T) {
	casos := []struct {
		nombre            string
		base, costo, want int64
		pb                int64
	}{
		{"$100 + 10 % = $110, costo $110 → $150", 10_000, 11_000, 15_000, 1000},
		{"sin costo → $150 igual (no vuelve a $100)", 10_000, 0, 15_000, 1000},
		{"$104 + 10 % = $114,40, costo $105: la suba ya iba a $150", 10_400, 10_500, 15_000, 1000},
		{"baja a $117, costo $110 → $130 (el precio anterior)", 13_000, 11_000, 13_000, -1000},
		{"baja a propósito bajo el costo: sin piso", 20_000, 18_000, 10_000, -5000},
		{"baja a $112,50, costo $110 → $150", 22_500, 11_000, 15_000, -5000},
	}
	for _, c := range casos {
		got, err := dominio.CalcularAumento(dinero.Centavos(c.base), dinero.Centavos(c.costo), porcentaje(c.pb), 5000)
		if err != nil || got != dinero.Centavos(c.want) {
			t.Errorf("%s: %d, %v; quiero %d", c.nombre, got, err, c.want)
		}
	}
}
