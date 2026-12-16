// RF-21 (T-PC6-15, ADR 0062): qué cuenta como el mismo envío de un cobro de cuenta.
package dominio_test

import (
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestEsMismoCobroCC(t *testing.T) {
	p := func(s string) *string { return &s }
	c := func(v dinero.Centavos) *dinero.Centavos { return &v }
	cuenta, otraCuenta, cuotas := int64(7), int64(8), 3
	dni := &dominio.ReceptorCC{DocTipo: 96, DocNro: "30123456", CondicionIVA: 5}

	efectivo := dominio.ResultadoCobroCC{Movimiento: dominio.MovimientoCC{ClienteID: 1, Nota: p("a cuenta")},
		Pago: dominio.Pago{Medio: "EFECTIVO", MontoCentavos: 300_000}, EfectivoRecibidoCentavos: 300_000}
	tarjeta := dominio.ResultadoCobroCC{Movimiento: dominio.MovimientoCC{ClienteID: 1}, EfectivoRecibidoCentavos: 300_000, FacturableCentavos: 300_000,
		Pago: dominio.Pago{Medio: "TARJETA", MontoCentavos: 300_000, CuentaCobroID: &cuenta, MarcaTarjeta: p("VISA"), Cuotas: &cuotas, Lote: p("0012"), Cupon: p("000345")}}
	conReceptor := tarjeta
	conReceptor.Movimiento.Receptor = dni
	sinComprobante := tarjeta
	sinComprobante.FacturableCentavos = 0

	pideEfectivo := dominio.PedidoCobroCC{MontoCentavos: 300_000, Nota: p("a cuenta")}
	pideTarjeta := dominio.PedidoCobroCC{MontoCentavos: 300_000, Medio: "TARJETA", CuentaCobroID: &cuenta, MarcaTarjeta: p("VISA"),
		Cuotas: &cuotas, Lote: p("0012"), Cupon: p("000345")}
	con := func(b dominio.PedidoCobroCC, f func(*dominio.PedidoCobroCC)) dominio.PedidoCobroCC { f(&b); return b }

	for nombre, x := range map[string]struct {
		primero dominio.ResultadoCobroCC
		cliente int64
		pedido  dominio.PedidoCobroCC
		sinTope bool
		quiero  bool
	}{
		"medio vacío y recibido ausente": {efectivo, 1, pideEfectivo, false, true},
		"medio, recibido y nota explícitos": {efectivo, 1, con(pideEfectivo, func(q *dominio.PedidoCobroCC) {
			q.Medio, q.EfectivoRecibidoCentavos, q.Nota = "EFECTIVO", c(300_000), p("  a cuenta ")
		}), false, true},
		"otro cliente":             {efectivo, 2, pideEfectivo, false, false},
		"un centavo más":           {efectivo, 1, con(pideEfectivo, func(q *dominio.PedidoCobroCC) { q.MontoCentavos++ }), false, false},
		"sin nota":                 {efectivo, 1, con(pideEfectivo, func(q *dominio.PedidoCobroCC) { q.Nota = nil }), false, false},
		"tarjeta igual":            {tarjeta, 1, pideTarjeta, false, true},
		"tarjeta con espacios":     {tarjeta, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { q.Lote, q.Cupon = p(" 0012"), p("000345 ") }), false, true},
		"otra cuenta":              {tarjeta, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { q.CuentaCobroID = &otraCuenta }), false, false},
		"receptor igual":           {conReceptor, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { r := *dni; q.Receptor = &r }), false, true},
		"receptor quitado":         {conReceptor, 1, pideTarjeta, false, false},
		"agregado bajo el tope":    {tarjeta, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { q.Receptor = dni }), false, true},
		"agregado sin tope":        {tarjeta, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { q.Receptor = dni }), true, false},
		"agregado sin comprobante": {sinComprobante, 1, con(pideTarjeta, func(q *dominio.PedidoCobroCC) { q.Receptor = dni }), true, true},
	} {
		if got := dominio.EsMismoCobroCC(x.primero, x.cliente, x.pedido, x.sinTope); got != x.quiero {
			t.Errorf("%s = %v; quiero %v", nombre, got, x.quiero)
		}
	}
}
