// RF-08, RN-03, RNF-08: puerto de órdenes QR de Mercado Pago (T-PC2-03, tanda 1).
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

type ordenesNulas struct{}

func (ordenesNulas) CrearOrdenQR(context.Context, registro.Secreto, dominio.PedidoOrdenQR) (dominio.OrdenMP, error) {
	return dominio.OrdenMP{}, nil
}

func (ordenesNulas) ConsultarOrden(context.Context, registro.Secreto, string) (dominio.OrdenMP, error) {
	return dominio.OrdenMP{}, nil
}

func (ordenesNulas) CancelarOrden(context.Context, registro.Secreto, string, string) error {
	return nil
}

// Fija la forma del puerto y de sus datos (centavos, nunca float).
var (
	_ dominio.OrdenesMP = ordenesNulas{}
	_                   = dominio.PedidoOrdenQR{
		ClaveIdempotencia: "k", ReferenciaExterna: "venta-1-1", ExternalPosID: "CAJA1",
		Monto: dinero.Centavos(123450), Vencimiento: 10 * time.Minute,
	}
	_ = dominio.OrdenMP{
		ID: "ORD1", ReferenciaExterna: "venta-1-1", Status: "processed",
		PagoID: "PAY1", Monto: dinero.Centavos(123450),
	}
)

// RN-03: el servicio decide distinto ante cada error, no pueden confundirse.
func TestErroresOrdenMP_Distinguibles_RN03(t *testing.T) {
	errs := []*dominio.Error{
		dominio.ErrMPSinConexion, dominio.ErrMPTokenRechazado, dominio.ErrOrdenMPRechazada,
		dominio.ErrOrdenMPClaveUsada, dominio.ErrOrdenMPBloqueada, dominio.ErrOrdenMPYaCancelada,
	}
	for i, a := range errs {
		if a.Codigo == "" || a.Mensaje == "" {
			t.Errorf("error %d sin código o mensaje", i)
		}
		for j, b := range errs {
			if errors.Is(a, b) != (i == j) {
				t.Errorf("errors.Is(%v, %v) = %v", a, b, i != j)
			}
		}
	}
}
