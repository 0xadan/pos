// RF-53, RF-07, RN-03, RN-08, RN-14, RNF-13: contrato de TerminalTarjeta para
// MP Point, recargo de cuotas en PB y ErrTerminalOcupada (T-PC2-06, tanda 1).
//
// Contrato que asumen estas pruebas (backend/internal/pagos/dominio):
//
//	PedidoTerminalCobro suma: Token registro.Secreto, ReferenciaExterna string,
//	  Descripcion string, Vencimiento time.Duration
//	type PedidoTerminalEstado struct {
//	  CuentaCobroID     int64
//	  OrdenID           string
//	  ClaveIdempotencia string
//	  Token             registro.Secreto
//	  PedidoOriginal    *PedidoTerminalCobro
//	}
//	RespuestaTerminal suma: OrdenID string, PagoID string, StatusMP string,
//	  CancelacionPendiente bool, RequiereAccion bool
//	PedidoTerminalDevolucion suma: Token registro.Secreto, OrdenID string
//	TerminalTarjeta: Consultar/Cancelar reciben PedidoTerminalEstado
//	var ErrTerminalOcupada = &Error{...}
//	type TerminalMP struct { ID, SucursalID, Modo string; ... }
//	CuentasMP suma: ListarTerminales(ctx, token registro.Secreto) ([]TerminalMP, error)
package dominio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type terminalNula struct{}

func (terminalNula) Cobrar(context.Context, dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	return dominio.RespuestaTerminal{}, nil
}

func (terminalNula) Consultar(context.Context, dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	return dominio.RespuestaTerminal{}, nil
}

func (terminalNula) Cancelar(context.Context, dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	return dominio.RespuestaTerminal{}, nil
}

func (terminalNula) Devolver(context.Context, dominio.PedidoTerminalDevolucion) (dominio.RespuestaTerminal, error) {
	return dominio.RespuestaTerminal{}, nil
}

var _ dominio.TerminalTarjeta = terminalNula{}

// RF-53, RF-07, RNF-13: forma de los mensajes de TerminalTarjeta y TerminalMP.
func TestTerminal_TiposYCampos_RF53_RF07(t *testing.T) {
	ped := dominio.PedidoTerminalCobro{
		ClaveIdempotencia: "11111111-2222-4333-8444-555555555555",
		CuentaCobroID:     3,
		TerminalID:        strPtr("PAX_A910__SMARTPOS123"),
		MontoCentavos:     115_000,
		Token:             registro.Secreto("TEST-point-1"),
		ReferenciaExterna: "venta-7-1",
		Descripcion:       "Venta #7",
		Vencimiento:       15 * time.Minute,
	}
	est := dominio.PedidoTerminalEstado{
		CuentaCobroID:     3,
		OrdenID:           "ORD_PT_1",
		ClaveIdempotencia: ped.ClaveIdempotencia,
		Token:             ped.Token,
		PedidoOriginal:    &ped,
	}
	resp := dominio.RespuestaTerminal{
		Estado:               dominio.TerminalPendiente,
		OrdenID:              "ORD_PT_1",
		PagoID:               "PAY_PT_1",
		StatusMP:             "action_required",
		CancelacionPendiente: true,
		RequiereAccion:       true,
		MarcaTarjeta:         "visa",
		Cuotas:               3,
	}
	dev := dominio.PedidoTerminalDevolucion{
		ClaveIdempotencia: "dev-1",
		CuentaCobroID:     3,
		OrdenID:           "ORD_PT_1",
		Token:             ped.Token,
		MontoCentavos:     50_000,
		IDExternoOriginal: strPtr("PAY_PT_1"),
	}
	termMP := dominio.TerminalMP{
		ID:         "PAX_A910__SMARTPOS123",
		SucursalID: "S1",
		Modo:       "PDV",
	}

	if est.PedidoOriginal == nil || est.PedidoOriginal.ReferenciaExterna != "venta-7-1" {
		t.Errorf("PedidoOriginal = %+v", est.PedidoOriginal)
	}
	if !resp.CancelacionPendiente || !resp.RequiereAccion || resp.StatusMP != "action_required" {
		t.Errorf("RespuestaTerminal = %+v", resp)
	}
	if dev.OrdenID != "ORD_PT_1" || termMP.Modo != "PDV" {
		t.Errorf("dev = %+v, termMP = %+v", dev, termMP)
	}
}

// RF-53: ErrTerminalOcupada (409 already_queued_order_for_terminal) debe ser
// distinguible de los demás errores de pagos y terminales.
func TestErrTerminalOcupada_RF53(t *testing.T) {
	errs := []*dominio.Error{
		dominio.ErrTerminalOcupada,
		dominio.ErrMPSinConexion,
		dominio.ErrMPTokenRechazado,
		dominio.ErrOrdenMPRechazada,
		dominio.ErrOrdenMPClaveUsada,
		dominio.ErrOrdenMPBloqueada,
		dominio.ErrOrdenMPYaCancelada,
		dominio.ErrTerminalNoDisponible,
		dominio.ErrTerminalRechazada,
	}
	for i, a := range errs {
		if a == nil || a.Codigo == "" || a.Mensaje == "" {
			t.Fatalf("error %d sin código o mensaje: %v", i, a)
		}
		for j, b := range errs {
			if errors.Is(a, b) != (i == j) {
				t.Errorf("errors.Is(%v, %v) = %v; quiero %v", a, b, errors.Is(a, b), i == j)
			}
		}
	}
}

// RN-08: cálculo del recargo por cuotas en puntos básicos sin float (mitad lejos de cero).
func TestRecargoCuotasPB_RN08(t *testing.T) {
	casos := []struct {
		nombre  string
		base    dinero.Centavos
		pb      dinero.PuntosBasicos
		recargo dinero.Centavos
		total   dinero.Centavos
	}{
		{"sin recargo (0 pb)", 495_000, 0, 0, 495_000},
		{"$10.000 + 15% (1500 pb)", 1_000_000, 1500, 150_000, 1_150_000},
		{"mitad exacta 500,50 -> 501 (lejos de cero)", 10_010, 500, 501, 10_511},
		{"debajo de mitad 500,25 -> 500", 10_005, 500, 500, 10_505},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			rec, err := dinero.AplicarPorcentaje(c.base, c.pb)
			if err != nil {
				t.Fatalf("AplicarPorcentaje(%d, %d): %v", c.base, c.pb, err)
			}
			if rec != c.recargo || c.base+rec != c.total {
				t.Errorf("recargo=%d total=%d; quiero recargo=%d total=%d", rec, c.base+rec, c.recargo, c.total)
			}
		})
	}
}
