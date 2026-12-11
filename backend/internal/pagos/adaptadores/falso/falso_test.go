// RF-53, RNF-08 @PC-1: adaptador falso TerminalFalsa para pruebas sin red
// (aprueba, rechaza, timeout/error programable y registro de llamadas).
// Plan T-PC1-23, Tanda 2.
//
// Contrato que asumen estas pruebas (backend/internal/pagos/adaptadores/falso):
//
//	type TerminalFalsa struct{...}
//	func NuevaTerminal() *TerminalFalsa // implementa dominio.TerminalTarjeta
//	func (*TerminalFalsa) ApruebaSiempre()
//	func (*TerminalFalsa) ProgramarRechazo(mensaje string)
//	func (*TerminalFalsa) FallarCon(err error)
//	func (*TerminalFalsa) LlamadasCobro() []dominio.PedidoTerminalCobro
package falso_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
)

var _ dominio.TerminalTarjeta = (*falso.TerminalFalsa)(nil)

// RF-53, RNF-08 @PC-1
func TestPagos_TerminalManualYFalsaYCrudPIN(t *testing.T) {
	ped := dominio.PedidoTerminalCobro{
		ClaveIdempotencia: "venta-10-1",
		CuentaCobroID:     2,
		MontoCentavos:     500_000,
		MarcaTarjeta:      "Mastercard",
		Cuotas:            1,
		Lote:              "002",
		Cupon:             "0099",
	}

	t.Run("por defecto aprueba y registra llamadas", func(t *testing.T) {
		tf := falso.NuevaTerminal()
		resp, err := tf.Cobrar(t.Context(), ped)
		if err != nil {
			t.Fatalf("Cobrar: %v", err)
		}
		if resp.Estado != dominio.TerminalAprobado || resp.Lote != "002" || resp.Cupon != "0099" {
			t.Fatalf("resp = %+v; quiero APROBADO", resp)
		}
		if got := tf.LlamadasCobro(); len(got) != 1 || got[0].ClaveIdempotencia != ped.ClaveIdempotencia {
			t.Fatalf("LlamadasCobro = %+v", got)
		}
	})

	t.Run("rechazo programable sin error de red", func(t *testing.T) {
		tf := falso.NuevaTerminal()
		tf.ProgramarRechazo("Fondos insuficientes")
		resp, err := tf.Cobrar(t.Context(), ped)
		if err != nil {
			t.Fatalf("rechazo no debería devolver error de red: %v", err)
		}
		if resp.Estado != dominio.TerminalRechazado || resp.Mensaje != "Fondos insuficientes" {
			t.Fatalf("resp = %+v; quiero RECHAZADO", resp)
		}
	})

	t.Run("timeout o error programable", func(t *testing.T) {
		tf := falso.NuevaTerminal()
		tf.FallarCon(dominio.ErrTerminalNoDisponible)
		_, err := tf.Cobrar(t.Context(), ped)
		if !errors.Is(err, dominio.ErrTerminalNoDisponible) {
			t.Fatalf("err = %v; quiero ErrTerminalNoDisponible", err)
		}
		if _, err := tf.Consultar(t.Context(), dominio.PedidoTerminalEstado{ClaveIdempotencia: ped.ClaveIdempotencia}); !errors.Is(err, dominio.ErrTerminalNoDisponible) {
			t.Errorf("Consultar err = %v; quiero ErrTerminalNoDisponible", err)
		}
		if _, err := tf.Cancelar(t.Context(), dominio.PedidoTerminalEstado{ClaveIdempotencia: ped.ClaveIdempotencia}); !errors.Is(err, dominio.ErrTerminalNoDisponible) {
			t.Errorf("Cancelar err = %v; quiero ErrTerminalNoDisponible", err)
		}
		if _, err := tf.Devolver(t.Context(), dominio.PedidoTerminalDevolucion{ClaveIdempotencia: "dev-1", CuentaCobroID: 2, MontoCentavos: 500_000}); !errors.Is(err, dominio.ErrTerminalNoDisponible) {
			t.Errorf("Devolver err = %v; quiero ErrTerminalNoDisponible", err)
		}

		tf.ApruebaSiempre()
		resp, err := tf.Cobrar(t.Context(), ped)
		if err != nil || resp.Estado != dominio.TerminalAprobado {
			t.Fatalf("tras ApruebaSiempre = %+v, %v", resp, err)
		}
	})
}
