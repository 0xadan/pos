// T-DIS-06 (decisión 1), RF-21: saldo corrido de la cuenta del cliente. La lista viene de la más nueva a la más vieja
// (fecha_hora DESC, id DESC) y cada fila lleva el saldo después de ese movimiento, en centavos int64.
package dominio_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestConSaldoCorrido(t *testing.T) {
	mov := func(monto int64) dominio.MovimientoCC {
		return dominio.MovimientoCC{MontoCentavos: dinero.Centavos(monto)}
	}
	casos := []struct {
		nombre string
		montos []int64 // más nuevo primero
		quiero []int64
	}{
		{"sin movimientos", nil, []int64{}},
		{"solo saldo inicial", []int64{1_500_000}, []int64{1_500_000}},
		{"compra, pago y saldo inicial", []int64{620_000, -1_000_000, 1_500_000}, []int64{1_120_000, 500_000, 1_500_000}},
		{"queda a favor", []int64{-300_000, 100_000}, []int64{-200_000, 100_000}},
		{"ajuste que salda", []int64{-1, 1}, []int64{0, 1}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			movs := make([]dominio.MovimientoCC, 0, len(c.montos))
			for _, m := range c.montos {
				movs = append(movs, mov(m))
			}
			out := dominio.ConSaldoCorrido(movs)
			got := make([]int64, 0, len(out))
			for _, m := range out {
				got = append(got, int64(m.SaldoDespuesCentavos))
			}
			if fmt.Sprint(got) != fmt.Sprint(c.quiero) {
				t.Errorf("saldos = %v; quiero %v", got, c.quiero)
			}
		})
	}
}
