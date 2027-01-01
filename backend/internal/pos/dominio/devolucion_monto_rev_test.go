// T-NUE-160 (F4): el importe de cada renglón devuelto al perder el descuento por monto. RF-33, RN-18, CP-144.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-18, CP-144: al perderlo, los $13.600 se reparten según lo pagado ($9.500 y $5.000; el centavo que sobra va al
// mayor); en la devolución siguiente cada renglón va por su valor sin descuento ($10.000 y $5.000).
func TestMontoRev_ImportePorRenglonDevuelto_CP144(t *testing.T) {
	v := confirmada(t,
		ofLinea(1, mtA, nil, 2, 1_000_000), // $20.000, con 5 %
		ofLinea(2, mtB, nil, 2, 500_000),   // $10.000, sin descuento
		ofLinea(3, mtC, nil, 1, 800_000),   // $8.000, con 5 %
		ajusteMonto(4, 1, 100_000, 3_000_000, 500),
		ajusteMonto(5, 3, 40_000, 3_000_000, 500))
	if v.TotalFinalCentavos != 3_660_000 {
		t.Fatalf("total %d", v.TotalFinalCentavos)
	}
	quiero := func(res dominio.ResumenDevolucion, uno, dos dinero.Centavos) {
		t.Helper()
		m := map[int64]dinero.Centavos{}
		for _, it := range res.Items {
			m[it.ItemID] = it.MontoCentavos
		}
		if len(res.Items) != 2 || m[1] != uno || m[2] != dos {
			t.Errorf("renglones %+v; quiero %d y %d", res.Items, uno, dos)
		}
	}
	var ya dinero.Centavos
	res := devMonto(t, v, &ya, parcial(1, 1000, 2, 1000))
	quieroDev(t, res, 1_360_000, 1_450_000)
	quiero(res, 891_035, 468_965)

	res = devMonto(t, v, &ya, parcial(1, 1000, 2, 1000))
	quieroDev(t, res, 1_500_000, 1_500_000) // ya perdido: no se descuenta nada de nuevo
	quiero(res, 1_000_000, 500_000)
}
