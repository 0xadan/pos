// RN-28.5 @AND-2 (T-AND2-04): cuándo el cobro de una venta sin sistema se une solo y cuándo solo se ofrece.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

func TestEmparejar_VentaSinSistema(t *testing.T) {
	hora := time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)
	v := dominio.VentanaVinculo{Antes: 10 * time.Minute, Despues: 5 * time.Minute}
	pago := dominio.PagoTransferenciaManual{ID: 1, CuentaCobroID: 3, Monto: 1_300_000, InicioCobro: hora, CreadoEn: hora.Add(30 * time.Hour),
		VentaID: 7, SinSistema: true, Esperando: true, Medio: "TRANSFERENCIA"}
	cobro := dominio.CobroRecibido{ID: 5, CuentaCobroID: 3, Monto: 1_300_000, FechaPago: hora.Add(time.Minute),
		Tipo: dominio.TipoCobroTransferenciaCVU, Estado: dominio.CobroRecibidoRecibido}
	aRevisar := func(m dominio.MotivoARevisar) func(*dominio.PagoTransferenciaManual, *dominio.CobroRecibido) {
		return func(_ *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) {
			c.Estado, c.MotivoGuardado = dominio.CobroRecibidoARevisar, m
		}
	}
	a := func(d time.Duration) func(*dominio.PagoTransferenciaManual, *dominio.CobroRecibido) {
		return func(_ *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) { c.FechaPago = hora.Add(d) }
	}
	for _, c := range []struct {
		nombre         string
		cambio         func(*dominio.PagoTransferenciaManual, *dominio.CobroRecibido)
		une, seOfrece  bool
		otrosCandidato []time.Duration
	}{
		{"un minuto después", a(time.Minute), true, true, nil},
		{"a la hora justa", a(0), true, true, nil},
		{"un milisegundo antes", a(-time.Millisecond), false, true, nil},
		{"cinco minutos antes: pudo ser de otro", a(-5 * time.Minute), false, true, nil},
		{"doce horas antes", a(-12 * time.Hour), false, true, nil},
		{"más de doce horas antes", a(-12*time.Hour - time.Millisecond), false, false, nil},
		{"doce horas después", a(12 * time.Hour), true, true, nil},
		{"más de doce horas después", a(12*time.Hour + time.Millisecond), false, true, nil},
		{"después de pasarla", a(30*time.Hour + 6*time.Minute), false, false, nil},
		{"otro cobro igual, de antes", a(time.Minute), false, true, []time.Duration{-time.Hour}},
		{"devuelto en parte", func(_ *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) { c.MontoDevuelto = 1 }, false, true, nil},
		{"frenado por un ticket", func(_ *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) { c.RetenidoPor = []int64{7} }, false, true, nil},
		{"dijo que no es ninguno", func(p *dominio.PagoTransferenciaManual, _ *dominio.CobroRecibido) { p.NoSeUneSolo = true }, false, true, nil},
		{"el Dueño ya dijo que no tiene cobro", func(p *dominio.PagoTransferenciaManual, _ *dominio.CobroRecibido) { p.SinCobro = true }, false, true, nil},
		{"a revisar por las ventas sin sistema", aRevisar(dominio.MotivoVentaSinSistema), true, true, nil},
		{"a revisar por un pago anotado", aRevisar(dominio.MotivoPagoAnotado), false, true, nil},
		{"a revisar sin motivo", aRevisar(dominio.MotivoNinguno), false, true, nil},
		{"QR: otro ingreso", func(p *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) {
			p.Medio, c.Tipo, c.Estado = "QR", dominio.TipoCobroOtroIngreso, dominio.CobroRecibidoARevisar
		}, true, true, nil},
		{"transferencia: otro ingreso no es", func(_ *dominio.PagoTransferenciaManual, c *dominio.CobroRecibido) {
			c.Tipo, c.Estado = dominio.TipoCobroOtroIngreso, dominio.CobroRecibidoARevisar
		}, false, false, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p, cr := pago, cobro
			c.cambio(&p, &cr)
			cobros := []dominio.CobroRecibido{cr}
			for i, d := range c.otrosCandidato {
				o := cobro
				o.ID, o.FechaPago = int64(10+i), hora.Add(d)
				cobros = append(cobros, o)
			}
			if une := len(dominio.EmparejarTransferenciaManual([]dominio.PagoTransferenciaManual{p}, cobros, v).Pares) == 1; une != c.une {
				t.Errorf("se une solo = %t; quiero %t", une, c.une)
			}
			if of := p.EsCandidato(cr, p.VentanaParaElegir(v)); of != c.seOfrece {
				t.Errorf("se ofrece = %t; quiero %t", of, c.seOfrece)
			}
		})
	}
}
