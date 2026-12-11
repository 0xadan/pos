// RF-53, RNF-08 @PC-1: adaptador TerminalManual síncrono y sin red para cobros
// con tarjeta en modo Manual (plan T-PC1-23, Tanda 2).
//
// Contrato que asumen estas pruebas (backend/internal/pagos/adaptadores/manual):
//
//	type TerminalManual struct{}
//	func NuevaTerminal() *TerminalManual // implementa dominio.TerminalTarjeta
package manual_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pagos/adaptadores/manual"
	"pos/backend/internal/pagos/dominio"
)

var _ dominio.TerminalTarjeta = (*manual.TerminalManual)(nil)

func ptr(s string) *string { return &s }

// RF-53, RNF-08 @PC-1
func TestPagos_TerminalManualYFalsaYCrudPIN(t *testing.T) {
	term := manual.NuevaTerminal()

	t.Run("Cobrar aprobado síncrono sin red", func(t *testing.T) {
		resp, err := term.Cobrar(t.Context(), dominio.PedidoTerminalCobro{
			ClaveIdempotencia: "venta-1-manual",
			CuentaCobroID:     1,
			MontoCentavos:     1_100_000,
			MarcaTarjeta:      "Visa",
			Ultimos4:          ptr("1234"),
			Cuotas:            3,
			Lote:              "001",
			Cupon:             "0042",
		})
		if err != nil {
			t.Fatalf("Cobrar: %v", err)
		}
		if resp.Estado != dominio.TerminalAprobado || resp.MarcaTarjeta != "Visa" ||
			resp.Cuotas != 3 || resp.Lote != "001" || resp.Cupon != "0042" {
			t.Fatalf("resp = %+v; quiero APROBADO con los datos del cupón", resp)
		}
		if resp.Ultimos4 == nil || *resp.Ultimos4 != "1234" {
			t.Errorf("Ultimos4 = %v; quiero 1234", resp.Ultimos4)
		}
	})

	t.Run("Cobrar con datos inválidos rechaza en dominio", func(t *testing.T) {
		casos := []struct {
			nombre string
			ped    dominio.PedidoTerminalCobro
		}{
			{"monto cero", dominio.PedidoTerminalCobro{CuentaCobroID: 1, MontoCentavos: 0, MarcaTarjeta: "Visa", Cuotas: 1, Lote: "001", Cupon: "0042"}},
			{"sin marca", dominio.PedidoTerminalCobro{CuentaCobroID: 1, MontoCentavos: 100_000, MarcaTarjeta: " ", Cuotas: 1, Lote: "001", Cupon: "0042"}},
			{"cuotas 0", dominio.PedidoTerminalCobro{CuentaCobroID: 1, MontoCentavos: 100_000, MarcaTarjeta: "Visa", Cuotas: 0, Lote: "001", Cupon: "0042"}},
			{"sin lote", dominio.PedidoTerminalCobro{CuentaCobroID: 1, MontoCentavos: 100_000, MarcaTarjeta: "Visa", Cuotas: 1, Lote: "", Cupon: "0042"}},
			{"sin cupón", dominio.PedidoTerminalCobro{CuentaCobroID: 1, MontoCentavos: 100_000, MarcaTarjeta: "Visa", Cuotas: 1, Lote: "001", Cupon: ""}},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				_, err := term.Cobrar(t.Context(), c.ped)
				var domErr *dominio.Error
				if !errors.As(err, &domErr) || domErr.Codigo != dominio.CodigoDatosInvalidos {
					t.Errorf("err = %v; quiero datos_invalidos", err)
				}
			})
		}
	})

	t.Run("Devolver y Cancelar síncronos", func(t *testing.T) {
		dev, err := term.Devolver(t.Context(), dominio.PedidoTerminalDevolucion{
			ClaveIdempotencia: "dev-1-manual",
			CuentaCobroID:     1,
			MontoCentavos:     1_100_000,
		})
		if err != nil {
			t.Fatalf("Devolver: %v", err)
		}
		if dev.Estado != dominio.TerminalDevuelto {
			t.Errorf("Devolver estado = %s; quiero DEVUELTO", dev.Estado)
		}

		can, err := term.Cancelar(t.Context(), dominio.PedidoTerminalEstado{ClaveIdempotencia: "venta-1-manual"})
		if err != nil {
			t.Fatalf("Cancelar: %v", err)
		}
		if can.Estado != dominio.TerminalCancelado {
			t.Errorf("Cancelar estado = %s; quiero CANCELADO", can.Estado)
		}
	})
}
