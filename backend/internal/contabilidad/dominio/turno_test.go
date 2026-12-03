// RF-20 (apertura con fondo fijo), confirmación C4 del Dueño (de $0 a
// $100.000.000) y RNF-12 (centavos int64, sin desborde). T-PC1-09.
package dominio_test

import (
	"errors"
	"math"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-20 C4 RNF-12
func TestValidarFondoFijo_RF20(t *testing.T) {
	if dominio.FondoFijoMaximo != dinero.MaxImporteCentavos {
		t.Errorf("FondoFijoMaximo = %d; quiero dinero.MaxImporteCentavos ($100.000.000)", dominio.FondoFijoMaximo)
	}
	if dinero.MaxImporteCentavos != 10_000_000_000 {
		t.Errorf("dinero.MaxImporteCentavos = %d; quiero 10000000000", dinero.MaxImporteCentavos)
	}
	casos := []struct {
		nombre string
		fondo  dinero.Centavos
		ok     bool
	}{
		{"$0 (C4)", 0, true},
		{"un centavo", 1, true},
		{"$20.000 (HU-18)", 2_000_000, true},
		{"$100.000.000 (tope)", 10_000_000_000, true},
		{"−1 centavo", -1, false},
		{"tope + 1 centavo", 10_000_000_001, false},
		{"MinInt64", math.MinInt64, false},
		{"MaxInt64", math.MaxInt64, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarFondoFijo(c.fondo)
			if c.ok && err != nil {
				t.Errorf("ValidarFondoFijo(%d) = %v; quiero nil", c.fondo, err)
			}
			if !c.ok && !errors.Is(err, dominio.ErrFondoInvalido) {
				t.Errorf("ValidarFondoFijo(%d) = %v; quiero ErrFondoInvalido", c.fondo, err)
			}
		})
	}
}

// 7.4 / decisión 9: los dos estados del turno se escriben como en la base.
func TestEstadoTurno_Valores(t *testing.T) {
	if dominio.EstadoAbierto != "ABIERTO" || dominio.EstadoCerrado != "CERRADO" {
		t.Errorf("estados = %q, %q; quiero ABIERTO y CERRADO", dominio.EstadoAbierto, dominio.EstadoCerrado)
	}
	var tu dominio.Turno
	tu.Estado = dominio.EstadoAbierto
	tu.FondoFijoCentavos = 2_000_000
	tu.Apertura = apertura
	if tu.Estado != "ABIERTO" || tu.FondoFijoCentavos != 2_000_000 {
		t.Errorf("Turno = %+v", tu)
	}
}
