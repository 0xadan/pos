// CODIGO_BARRA (7.2, RF-34): varios códigos por producto con precio de pack
// opcional. Criterios 4 y 13 de 01-analisis.md (solo dígitos 1–20; pack con
// unidades > 1 y precio ≥ 0 o vacío) y resolución 5 de 02-plan.md (los
// códigos también rechazan 01–09 y 100–399). T-PC1-05 (b).
package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-34 criterio 4 resolución 5: mismo formato y rangos que la referencia.
func TestValidarCodigoBarra_RF34(t *testing.T) {
	casos := []struct {
		codigo string
		ok     bool
	}{
		{"7790387000013", true}, // EAN-13 de la yerba
		{"7790387000020", true},
		{"1", true},
		{"00", true},
		{"10", true},
		{"099", true},
		{"400", true},
		{"0100", true},
		{"12345678901234567890", true},
		{"01", false}, // genérico (resolución 5)
		{"09", false},
		{"100", false}, // PLU (resolución 5)
		{"101", false},
		{"399", false},
		{"", false},
		{"123456789012345678901", false}, // 21 dígitos
		{"779038700001X", false},
		{" 7790387000013", false},
		{"7790387000013 ", false},
		{"-5", false},
		{"１２", false},
	}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			err := dominio.ValidarCodigoBarra(c.codigo)
			if c.ok && err != nil {
				t.Errorf("ValidarCodigoBarra(%q) = %v; quiero nil", c.codigo, err)
			}
			if !c.ok {
				quiereCodigo(t, err, "datos_invalidos")
			}
		})
	}
}

// RF-34 criterio 13: unidades ≥ 1; precio de pack solo con más de una unidad
// y nunca negativo. Pack de 6 a $2.500 (250000 centavos).
func TestValidarPack_RF34(t *testing.T) {
	casos := []struct {
		nombre string
		d      dominio.DatosCodigoBarra
		ok     bool
	}{
		{"unidad suelta", dominio.DatosCodigoBarra{UnidadesPorPack: 1}, true},
		{"pack de 6 sin precio", dominio.DatosCodigoBarra{UnidadesPorPack: 6}, true},
		{"pack de 6 a $2.500", dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(250000)}, true},
		{"pack de 2 a $0", dominio.DatosCodigoBarra{UnidadesPorPack: 2, PrecioPackCentavos: centavos(0)}, true},
		{"cero unidades", dominio.DatosCodigoBarra{UnidadesPorPack: 0}, false},
		{"unidades negativas", dominio.DatosCodigoBarra{UnidadesPorPack: -6}, false},
		{"precio con una unidad", dominio.DatosCodigoBarra{UnidadesPorPack: 1, PrecioPackCentavos: centavos(45000)}, false},
		{"precio negativo", dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(-1)}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarPack(c.d)
			if c.ok && err != nil {
				t.Errorf("ValidarPack(%+v) = %v; quiero nil", c.d, err)
			}
			if !c.ok {
				quiereCodigo(t, err, "datos_invalidos")
			}
		})
	}
}

// RF-34, RNF-12, RF-49: tope máximo de 10.000 unidades/pack y $100.000.000
// en precio de pack. T-PC1-06.
func TestValidarPack_TopeMaximoUnidadesYPrecio(t *testing.T) {
	if dominio.MaxUnidadesPorPack != 10_000 {
		t.Fatalf("MaxUnidadesPorPack = %d; quiero 10_000", dominio.MaxUnidadesPorPack)
	}
	topeImporte := int64(dinero.MaxImporteCentavos)

	validos := []struct {
		nombre string
		d      dominio.DatosCodigoBarra
	}{
		{"unidades en el tope sin precio", dominio.DatosCodigoBarra{UnidadesPorPack: 10_000}},
		{"unidades y precio en el tope", dominio.DatosCodigoBarra{UnidadesPorPack: 10_000, PrecioPackCentavos: centavos(topeImporte)}},
		{"pack de 6 con precio en el tope", dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(topeImporte)}},
	}
	for _, c := range validos {
		t.Run("acepta "+c.nombre, func(t *testing.T) {
			if err := dominio.ValidarPack(c.d); err != nil {
				t.Errorf("ValidarPack(%+v) = %v; quiero nil", c.d, err)
			}
		})
	}

	invalidos := []struct {
		nombre string
		d      dominio.DatosCodigoBarra
	}{
		{"unidades superan tope sin precio", dominio.DatosCodigoBarra{UnidadesPorPack: 10_001}},
		{"unidades superan tope con precio", dominio.DatosCodigoBarra{UnidadesPorPack: 10_001, PrecioPackCentavos: centavos(250_000)}},
		{"precio pack supera tope", dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(topeImporte + 1)}},
	}
	for _, c := range invalidos {
		t.Run("rechaza "+c.nombre, func(t *testing.T) {
			err := dominio.ValidarPack(c.d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
}
