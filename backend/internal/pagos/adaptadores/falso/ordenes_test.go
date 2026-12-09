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

// RF-08, 429 (T-PC2-04): prefijos "TEST-qr-limite-" (429 sin encabezado) y
// "TEST-qr-limite5-" (429 con 5 s) y contador de llamadas por token.
func TestFalsoOrdenes_PrefijosLimite(t *testing.T) {
	f := falso.NuevasOrdenesMP(reloj.NuevoFalso(time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)))
	ctx := t.Context()
	pedido := dominio.PedidoOrdenQR{ClaveIdempotencia: "k1", ReferenciaExterna: "venta-1-1", ExternalPosID: "CAJA1",
		Monto: 495000, Vencimiento: time.Minute}
	casos := []struct {
		token  registro.Secreto
		espera time.Duration
	}{{"TEST-qr-limite-1", 0}, {"TEST-qr-limite5-1", 5 * time.Second}}
	for _, k := range casos {
		ops := map[string]error{}
		_, ops["crear"] = f.CrearOrdenQR(ctx, k.token, pedido)
		_, ops["consultar"] = f.ConsultarOrden(ctx, k.token, "ORD1")
		ops["cancelar"] = f.CancelarOrden(ctx, k.token, "ORD1", "k")
		for op, err := range ops {
			l, ok := errors.AsType[*dominio.LimiteMP](err)
			if !errors.Is(err, dominio.ErrMPLimite) || errors.Is(err, dominio.ErrMPSinConexion) || !ok || l.Espera != k.espera {
				t.Errorf("%s %s: err = %v; quiero LimiteMP{%v}", k.token, op, err, k.espera)
			}
		}
		if n := f.Llamadas(k.token); n != 3 {
			t.Errorf("Llamadas(%s) = %d; quiero 3 (también cuentan las limitadas)", k.token, n)
		}
	}
	// El contador es por token y no confunde otros.
	if _, err := f.CrearOrdenQR(ctx, "TEST-otro", pedido); err != nil {
		t.Fatal(err)
	}
	if f.Llamadas("TEST-otro") != 1 || f.Llamadas("TEST-qr-limite-1") != 3 || f.Llamadas("TEST-nunca") != 0 {
		t.Errorf("contadores = %d, %d, %d", f.Llamadas("TEST-otro"), f.Llamadas("TEST-qr-limite-1"), f.Llamadas("TEST-nunca"))
	}
}
