package servicio_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// soloPoint apaga la tarjeta a mano de la cuenta y deja prendido el Point (T-NUE-73).
func (e *entornoPoint) soloPoint(cuenta int64) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(),
		`UPDATE cuenta_cobro SET admite_tarjeta_manual = 0, admite_point = 1 WHERE id = ?`, cuenta); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoPoint) cobrarTarjetaAMano(cuenta int64) (servicio.ResultadoCobro, error) {
	tr := e.tarjetaManual(1_000_000, 1, 0)
	tr.CuentaCobroID = &cuenta
	return e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{tr}})
}

// RF-53, RF-77, RN-14, I59: una cuenta «solo Point» cobra la tarjeta a mano solo en la venta cuyo
// Point se pasó a manual, llegue el pago antes o después, y el pago queda vinculado sin duplicarse.
func TestSoloPointPasadoAManual_CobraAMano_RF77_RN14(t *testing.T) {
	const noCobraAMano = "Esa cuenta no cobra tarjeta a mano."
	for _, pagoAntes := range []bool{false, true} {
		nombre := "el pago llega después de cobrar"
		if pagoAntes {
			nombre = "el pago llega antes de cobrar"
		}
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-ok-1")
			e.conTerminalManual()
			e.soloPoint(e.cuenta)
			otra := e.crearCuentaPoint("Otra solo Point", "TEST-usuario-9-otra", true, "")
			e.soloPoint(otra)
			v := e.escanear(codPoint2, 1) // $10.000

			if _, err := e.cobrarTarjetaAMano(e.cuenta); mensajePos(err) != noCobraAMano {
				t.Fatalf("sin Point pasado a manual = %v; quiero «%s»", err, noCobraAMano)
			}
			if a, err := e.pos.AptitudCobro(conCaja(t)); err != nil || len(a.PointAMano) != 0 {
				t.Fatalf("PointAMano = %v, %v; quiero vacío", a.PointAMano, err)
			}

			e.iniciarPoint(1_000_000, 1, 0)
			e.aManualPoint()
			llega := func() {
				e.reloj.Avanzar(10 * time.Second)
				e.seguir()
				e.seguir()
			}
			if pagoAntes {
				llega()
			}
			e.quieroEstados(v.ID, "EnCurso/Timeout")
			if a, err := e.pos.AptitudCobro(conCaja(t)); err != nil || !slices.Equal(a.PointAMano, []int64{e.cuenta}) {
				t.Fatalf("PointAMano = %v, %v; quiero [%d]", a.PointAMano, err, e.cuenta)
			}
			if _, err := e.cobrarTarjetaAMano(otra); mensajePos(err) != noCobraAMano {
				t.Fatalf("otra cuenta solo Point = %v; quiero «%s»", err, noCobraAMano)
			}
			res, err := e.cobrarTarjetaAMano(e.cuenta)
			if err != nil || res.Venta.Estado != dominio.VentaConfirmada {
				t.Fatalf("cobrar a mano con la misma cuenta = %+v, %v", res.Venta.Estado, err)
			}
			if !pagoAntes {
				llega()
			}
			e.quieroEstados(v.ID, "Confirmada/Aprobado")
			if e.contar("SELECT count(*) FROM pago") != 1 ||
				e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 1000000 AND id_externo LIKE 'mp:PAY%'") != 1 {
				t.Fatal("tiene que quedar un solo PAGO de tarjeta, vinculado al pago del Point")
			}

			// La venta siguiente no hereda el permiso.
			e.escanear(codPoint2, 1)
			if _, err := e.cobrarTarjetaAMano(e.cuenta); mensajePos(err) != noCobraAMano {
				t.Fatalf("venta siguiente = %v; quiero «%s»", err, noCobraAMano)
			}
		})
	}
}
