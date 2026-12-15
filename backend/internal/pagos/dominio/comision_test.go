// RN-26, RF-22, CP-67: tarifas de comisión por cuenta, medio y cuotas.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

func cuotasPtr(n int) *int { return &n }

func dia(d int) time.Time { return time.Date(2026, 12, d, 3, 0, 0, 0, time.UTC) }

func TestValidarComision(t *testing.T) {
	casos := []struct {
		nombre string
		d      dominio.DatosComision
		msg    string
	}{
		{"QR ok", dominio.DatosComision{Medio: "QR", ComisionPB: 99}, ""},
		{"Tarjeta 3 cuotas", dominio.DatosComision{Medio: "TARJETA", Cuotas: cuotasPtr(3), ComisionPB: 350}, ""},
		{"Tarjeta sin cuotas", dominio.DatosComision{Medio: "TARJETA", ComisionPB: 250}, ""},
		{"0 y 10000", dominio.DatosComision{Medio: "TRANSFERENCIA", ComisionPB: 10000}, ""},
		{"medio malo", dominio.DatosComision{Medio: "EFECTIVO"}, "Elegí Transferencia, QR o Tarjeta."},
		{"cuotas con QR", dominio.DatosComision{Medio: "QR", Cuotas: cuotasPtr(2)}, "Las cuotas solo van con Tarjeta."},
		{"cuotas 0", dominio.DatosComision{Medio: "TARJETA", Cuotas: cuotasPtr(0)}, "Las cuotas van de 1 a 99."},
		{"cuotas 100", dominio.DatosComision{Medio: "TARJETA", Cuotas: cuotasPtr(100)}, "Las cuotas van de 1 a 99."},
		{"pb negativo", dominio.DatosComision{Medio: "QR", ComisionPB: -1}, "La comisión va de 0 a 10.000 puntos básicos (0 % a 100 %)."},
		{"pb 10001", dominio.DatosComision{Medio: "QR", ComisionPB: 10001}, "La comisión va de 0 a 10.000 puntos básicos (0 % a 100 %)."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarComision(c.d)
			if c.msg == "" {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				return
			}
			e, ok := err.(*dominio.Error)
			if !ok || e.Codigo != dominio.CodigoDatosInvalidos || e.Mensaje != c.msg {
				t.Fatalf("err = %v; quiero %q", err, c.msg)
			}
		})
	}
}

// RN-26, CP-67: por fecha, y el empate por id.
func TestTarifaVigente_PorFecha(t *testing.T) {
	filas := []dominio.ComisionCobro{
		{ID: 1, CuentaCobroID: 1, Medio: "QR", ComisionPB: 99, VigenteDesde: dia(1)},
		{ID: 2, CuentaCobroID: 1, Medio: "QR", ComisionPB: 80, VigenteDesde: dia(10)},
		{ID: 3, CuentaCobroID: 1, Medio: "QR", ComisionPB: 70, VigenteDesde: dia(10)}, // empate: gana id 3
		{ID: 4, CuentaCobroID: 2, Medio: "QR", ComisionPB: 500, VigenteDesde: dia(1)},
	}
	casos := []struct {
		fecha time.Time
		cta   int64
		ok    bool
		pb    int64
	}{
		{dia(0), 1, false, 0}, // antes de la primera vigencia
		{dia(1), 1, true, 99},
		{dia(9), 1, true, 99},
		{dia(10), 1, true, 70},
		{dia(20), 1, true, 70},
		{dia(5), 2, true, 500},
		{dia(5), 3, false, 0},
	}
	for _, c := range casos {
		got, ok := dominio.TarifaVigente(filas, c.cta, "QR", nil, c.fecha)
		if ok != c.ok || int64(got.ComisionPB) != c.pb {
			t.Errorf("fecha %v cuenta %d: %d %v; quiero %d %v", c.fecha, c.cta, got.ComisionPB, ok, c.pb, c.ok)
		}
	}
}

// RN-26: Tarjeta sin fila para esas cuotas usa la de 1 pago.
func TestRentabilidad_CuotasSinFilaUsaUnPago(t *testing.T) {
	filas := []dominio.ComisionCobro{
		{ID: 1, CuentaCobroID: 1, Medio: "TARJETA", Cuotas: nil, ComisionPB: 250, VigenteDesde: dia(1)},
		{ID: 2, CuentaCobroID: 1, Medio: "TARJETA", Cuotas: cuotasPtr(3), ComisionPB: 350, VigenteDesde: dia(1)},
		{ID: 3, CuentaCobroID: 1, Medio: "TARJETA", Cuotas: cuotasPtr(6), ComisionPB: 600, VigenteDesde: dia(20)},
	}
	for _, c := range []struct {
		cuotas *int
		pb     int64
	}{
		{cuotasPtr(3), 350},
		{cuotasPtr(12), 250}, // sin fila de 12: 1 pago
		{cuotasPtr(6), 250},  // la fila de 6 todavía no rige: 1 pago
		{nil, 250},
		{cuotasPtr(1), 250},
	} {
		got, ok := dominio.TarifaVigente(filas, 1, "TARJETA", c.cuotas, dia(5))
		if !ok || int64(got.ComisionPB) != c.pb {
			t.Errorf("cuotas %v: %d %v; quiero %d", c.cuotas, got.ComisionPB, ok, c.pb)
		}
	}
	if got, _ := dominio.TarifaVigente(filas, 1, "TARJETA", cuotasPtr(6), dia(25)); got.ComisionPB != 600 {
		t.Errorf("6 cuotas vigentes = %d; quiero 600", got.ComisionPB)
	}
	// Sin fila de 1 pago, 3 cuotas sin fila: sin tarifa.
	soloTres := filas[1:2]
	if _, ok := dominio.TarifaVigente(soloTres, 1, "TARJETA", cuotasPtr(12), dia(5)); ok {
		t.Error("no debía haber tarifa")
	}
}

func TestTarjetaCuotasNullEsUnPago(t *testing.T) {
	if dominio.CuotasEfectivas("TARJETA", nil) != 1 || dominio.CuotasEfectivas("QR", cuotasPtr(5)) != 1 || dominio.CuotasEfectivas("TARJETA", cuotasPtr(4)) != 4 {
		t.Error("CuotasEfectivas")
	}
}
