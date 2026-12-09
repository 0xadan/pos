// RF-08, RN-03, CP-05, CP-36 @PC-2: Mercado Pago falso de órdenes, elegido por
// prefijo de token y manejado por reloj. T-PC2-03, tanda 2.
package falso_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

var _ dominio.OrdenesMP = (*falso.OrdenesMP)(nil)

func TestOrdenesFalsas_PorPrefijoYReloj_CP05_CP36(t *testing.T) {
	r := reloj.NuevoFalso(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	f := falso.NuevasOrdenesMP(r)
	ctx := t.Context()
	pedido := func(clave string) dominio.PedidoOrdenQR {
		return dominio.PedidoOrdenQR{ClaveIdempotencia: clave, ReferenciaExterna: "venta-1-" + clave,
			ExternalPosID: "CAJA1", Monto: 495000, Vencimiento: 30 * time.Second}
	}
	crear := func(token registro.Secreto, clave string) dominio.OrdenMP {
		t.Helper()
		o, err := f.CrearOrdenQR(ctx, token, pedido(clave))
		if err != nil || o.ID == "" || o.Status != "created" || o.PagoID != "" || o.Monto != 495000 {
			t.Fatalf("crear = %+v, %v", o, err)
		}
		return o
	}
	consultar := func(token registro.Secreto, id string) dominio.OrdenMP {
		t.Helper()
		o, err := f.ConsultarOrden(ctx, token, id)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}

	paga, vence, cancela := crear("TEST-uno", "a"), crear("TEST-qr-vence-1", "b"), crear("TEST-uno", "c")
	if otra := crear("TEST-uno", "a"); otra.ID != paga.ID {
		t.Errorf("misma clave dio otra orden: %s y %s", paga.ID, otra.ID)
	}
	distinto := pedido("a")
	distinto.Monto = 1
	if _, err := f.CrearOrdenQR(ctx, "TEST-uno", distinto); !errors.Is(err, dominio.ErrOrdenMPClaveUsada) {
		t.Errorf("misma clave, otro cuerpo: %v", err)
	}
	if err := f.CancelarOrden(ctx, "TEST-uno", cancela.ID, "k"); err != nil {
		t.Fatal(err)
	}
	r.Avanzar(9 * time.Second)
	if o := consultar("TEST-uno", paga.ID); o.Status != "created" {
		t.Errorf("a los 9 s = %+v", o)
	}
	r.Avanzar(time.Second)
	o := consultar("TEST-uno", paga.ID)
	if o.Status != "processed" || !strings.HasPrefix(o.PagoID, "PAY") || o.ReferenciaExterna != "venta-1-a" {
		t.Errorf("a los 10 s = %+v", o)
	}
	if err := f.CancelarOrden(ctx, "TEST-uno", paga.ID, "k2"); err == nil {
		t.Error("canceló una orden pagada")
	}
	if o := consultar("TEST-uno", cancela.ID); o.Status != "canceled" || o.PagoID != "" {
		t.Errorf("cancelada = %+v", o)
	}
	r.Avanzar(21 * time.Second)
	if o := consultar("TEST-qr-vence-1", vence.ID); o.Status != "expired" || o.PagoID != "" {
		t.Errorf("vencida = %+v", o)
	}
	if _, err := f.CrearOrdenQR(ctx, "TEST-qr-caido-1", pedido("d")); !errors.Is(err, dominio.ErrMPSinConexion) {
		t.Errorf("caído: %v", err)
	}
	if _, err := f.CrearOrdenQR(ctx, "APP-otro", pedido("e")); !errors.Is(err, dominio.ErrMPTokenRechazado) {
		t.Errorf("sin TEST-: %v", err)
	}
}
