// RN-14, RF-53 (PC-2 H8): el cobro con tarjeta que arma la clave "venta-<id>-manual" sin INTENTO_COBRO solo lo
// atiende una terminal Manual (o la falsa); una terminal integrada se rechaza antes de llamarla y no queda pago.
package servicio_test

import (
	"testing"

	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

func TestCobroTarjeta_GuardaTerminalSinIntento(t *testing.T) {
	cobrar := func(e *entornoPagosManual, cuenta int64) error {
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio: dominio.MedioTarjeta, MontoCentavos: 500_000, CuentaCobroID: &cuenta,
				MarcaTarjeta: ptrS("Visa"), Cuotas: ptrI(1), Lote: ptrS("001"), Cupon: ptrS("0042"),
			}},
		})
		return err
	}

	t.Run("terminal integrada (Point): se rechaza sin cobrar ni dejar pago", func(t *testing.T) {
		point := pagosfalso.NuevaTerminalPoint(nil)
		e := nuevoEntornoPagosManual(t, point)
		cuenta := e.cuenta("Posnet", false, false, true)
		e.prepararProducto("Dulce", 500_000, "7795000000059")
		v := e.escanear("7795000000059", 1)
		if err := cobrar(e, cuenta); err == nil {
			t.Fatal("una terminal integrada cobró por el camino sin intento; quiero error")
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID); n != 0 {
			t.Errorf("pagos = %d; quiero 0", n)
		}
	})

	t.Run("Manual y falsa siguen cobrando; el mismo cupón en la misma cuenta no se registra dos veces", func(t *testing.T) {
		for nombre, term := range map[string]*entornoPagosManual{
			"manual": nuevoEntornoPagosManual(t, pagosmanual.NuevaTerminal()),
			"falsa":  nuevoEntornoPagosManual(t, pagosfalso.NuevaTerminal()),
		} {
			e := term
			cuenta := e.cuenta("Posnet", false, false, true)
			e.prepararProducto("Dulce", 500_000, "7795000000059")
			e.escanear("7795000000059", 1)
			if err := cobrar(e, cuenta); err != nil {
				t.Fatalf("%s: primer cobro: %v", nombre, err)
			}
			e.escanear("7795000000059", 1)
			if err := cobrar(e, cuenta); err == nil {
				t.Fatalf("%s: el cupón repetido (UNIQUE cuenta, lote, cupón) se registró dos veces", nombre)
			}
			if n := e.contar("SELECT count(*) FROM pago WHERE lote = '001' AND cupon = '0042'"); n != 1 {
				t.Errorf("%s: pagos con ese cupón = %d; quiero 1", nombre, n)
			}
		}
	})
}
