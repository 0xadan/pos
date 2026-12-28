// RF-53, RN-03, RN-14, RNF-08, RNF-13, CP-22 @PC-2: adaptador falso
// TerminalPoint, programable y determinista por prefijo de token TEST-point-*.
// T-PC2-06, tanda 1.
//
// Contrato que asumen estas pruebas (backend/internal/pagos/adaptadores/falso):
//
//	type TerminalPoint struct{...}
//	func NuevaTerminalPoint(r reloj.Reloj) *TerminalPoint // implementa dominio.TerminalTarjeta
//	Prefijos de token:
//	  "TEST-point-rechaza-"    -> Consultar resuelve RECHAZADO (StatusMP "failed")
//	  "TEST-point-ocupada-"    -> Cobrar devuelve dominio.ErrTerminalOcupada (409)
//	  "TEST-point-action-"     -> Consultar devuelve PENDIENTE (StatusMP "action_required", RequiereAccion true)
//	  "TEST-point-202-"        -> Cancelar devuelve PENDIENTE (CancelacionPendiente true) y luego Consultar resuelve CANCELADO
//	  "TEST-point-limite-"     -> devuelve *dominio.LimiteMP{Espera: 0}
//	  "TEST-point-limite5-"    -> devuelve *dominio.LimiteMP{Espera: 5 * time.Second}
//	  "TEST-point-timeout-ok-" -> primer Cobrar devuelve ErrMPSinConexion, pero crea/aprueba la orden y Consultar sin OrdenID la recupera (CP-22)
//	  "TEST-point-caido-"      -> Cobrar y Consultar devuelven dominio.ErrMPSinConexion
//	  "TEST-point-cuotas-<n>-" -> como «otro», pero informa <n> cuotas aunque el pedido lleve otras (T-NUE-131)
//	  otro "TEST-"             -> Cobrar devuelve PENDIENTE y tras >= 10s Consultar devuelve APROBADO (StatusMP "processed")
//	  sin "TEST-"              -> dominio.ErrMPTokenRechazado
//	Programación en pruebas:
//	  func (*TerminalPoint) ApruebaSiempre()
//	  func (*TerminalPoint) ProgramarRechazo(mensaje string)
//	  func (*TerminalPoint) FallarCon(err error)
//	  func (*TerminalPoint) PagarEnCuotas(n int) // 0: no informa las cuotas
//	  func (*TerminalPoint) LlamadasCobro() []dominio.PedidoTerminalCobro
//	  func (*TerminalPoint) LlamadasConsulta() []dominio.PedidoTerminalEstado
package falso_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/falso"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

var _ dominio.TerminalTarjeta = (*falso.TerminalPoint)(nil)

func pedidoPointFalso(token registro.Secreto, clave string) dominio.PedidoTerminalCobro {
	termID := "TERM-1"
	return dominio.PedidoTerminalCobro{
		ClaveIdempotencia: clave,
		CuentaCobroID:     3,
		TerminalID:        &termID,
		MontoCentavos:     115_000,
		Token:             token,
		ReferenciaExterna: "venta-10-" + clave,
		Descripcion:       "Venta #10",
		Vencimiento:       15 * time.Minute,
	}
}

// RF-53, RN-03, RNF-08, RNF-13: flujo normal con reloj falso e idempotencia por clave.
func TestTerminalPointFalsa_FlujoNormalYReloj_RF53(t *testing.T) {
	r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	tp := falso.NuevaTerminalPoint(r)
	ctx := t.Context()
	tok := registro.Secreto("TEST-point-ok-1")
	ped := pedidoPointFalso(tok, "k-ok-1")

	resp, err := tp.Cobrar(ctx, ped)
	if err != nil {
		t.Fatalf("Cobrar: %v", err)
	}
	if resp.Estado != dominio.TerminalPendiente || resp.OrdenID == "" {
		t.Fatalf("Cobrar = %+v; quiero PENDIENTE con OrdenID", resp)
	}

	// Misma clave y mismos datos es idempotente; otros datos con igual clave falla.
	otra, err := tp.Cobrar(ctx, ped)
	if err != nil || otra.OrdenID != resp.OrdenID {
		t.Fatalf("Cobrar repetido = %+v, %v; quiero mismo OrdenID %q", otra, err, resp.OrdenID)
	}
	distinta := ped
	distinta.MontoCentavos = 200_000
	if _, err := tp.Cobrar(ctx, distinta); !errors.Is(err, dominio.ErrOrdenMPClaveUsada) {
		t.Errorf("misma clave distinto monto: err = %v; quiero ErrOrdenMPClaveUsada", err)
	}

	est := dominio.PedidoTerminalEstado{
		CuentaCobroID:     3,
		OrdenID:           resp.OrdenID,
		ClaveIdempotencia: ped.ClaveIdempotencia,
		Token:             tok,
		PedidoOriginal:    &ped,
	}
	antes, err := tp.Consultar(ctx, est)
	if err != nil || antes.Estado != dominio.TerminalPendiente {
		t.Fatalf("Consultar antes de 10s = %+v, %v; quiero PENDIENTE", antes, err)
	}

	r.Avanzar(10 * time.Second)
	despues, err := tp.Consultar(ctx, est)
	if err != nil {
		t.Fatalf("Consultar tras 10s: %v", err)
	}
	if despues.Estado != dominio.TerminalAprobado || despues.StatusMP != "processed" ||
		despues.PagoID == "" || despues.IDExterno == nil || *despues.IDExterno == "" {
		t.Errorf("despues = %+v; quiero APROBADO con PagoID e IDExterno", despues)
	}
}

// RF-53, RN-14, RNF-08: prefijos deterministas TEST-point-* para rechazo, 409,
// 202 cancelación, action_required, 429, caído y sin prefijo.
func TestTerminalPointFalsa_Prefijos_RF53_RN14(t *testing.T) {
	ctx := t.Context()

	t.Run("rechaza (failed)", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		tok := registro.Secreto("TEST-point-rechaza-1")
		ped := pedidoPointFalso(tok, "k-rec")
		resp, err := tp.Cobrar(ctx, ped)
		if err != nil {
			t.Fatal(err)
		}
		r.Avanzar(10 * time.Second)
		got, err := tp.Consultar(ctx, dominio.PedidoTerminalEstado{
			CuentaCobroID: 3, OrdenID: resp.OrdenID, ClaveIdempotencia: ped.ClaveIdempotencia, Token: tok,
		})
		if err != nil || got.Estado != dominio.TerminalRechazado || got.StatusMP != "failed" {
			t.Errorf("got = %+v, %v; quiero RECHAZADO (failed)", got, err)
		}
	})

	t.Run("409 ocupada", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		_, err := tp.Cobrar(ctx, pedidoPointFalso("TEST-point-ocupada-1", "k-ocu"))
		if !errors.Is(err, dominio.ErrTerminalOcupada) {
			t.Errorf("err = %v; quiero ErrTerminalOcupada", err)
		}
	})

	t.Run("action_required", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		tok := registro.Secreto("TEST-point-action-1")
		ped := pedidoPointFalso(tok, "k-act")
		resp, err := tp.Cobrar(ctx, ped)
		if err != nil {
			t.Fatal(err)
		}
		r.Avanzar(10 * time.Second)
		got, err := tp.Consultar(ctx, dominio.PedidoTerminalEstado{
			CuentaCobroID: 3, OrdenID: resp.OrdenID, ClaveIdempotencia: ped.ClaveIdempotencia, Token: tok,
		})
		if err != nil || got.Estado != dominio.TerminalPendiente || got.StatusMP != "action_required" || !got.RequiereAccion {
			t.Errorf("got = %+v, %v; quiero PENDIENTE con action_required y RequiereAccion=true", got, err)
		}
	})

	t.Run("202 cancelación pendiente que luego resuelve cancelada", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		tok := registro.Secreto("TEST-point-202-1")
		ped := pedidoPointFalso(tok, "k-202")
		resp, err := tp.Cobrar(ctx, ped)
		if err != nil {
			t.Fatal(err)
		}
		est := dominio.PedidoTerminalEstado{
			CuentaCobroID: 3, OrdenID: resp.OrdenID, ClaveIdempotencia: ped.ClaveIdempotencia, Token: tok,
		}
		can, err := tp.Cancelar(ctx, est)
		if err != nil {
			t.Fatalf("Cancelar: %v", err)
		}
		if can.Estado != dominio.TerminalPendiente || !can.CancelacionPendiente {
			t.Errorf("Cancelar = %+v; quiero PENDIENTE con CancelacionPendiente=true", can)
		}
		r.Avanzar(2 * time.Second)
		got, err := tp.Consultar(ctx, est)
		if err != nil || got.Estado != dominio.TerminalCancelado || got.StatusMP != "canceled" {
			t.Errorf("Consultar tras cancelar = %+v, %v; quiero CANCELADO", got, err)
		}
	})

	t.Run("429 límite con y sin Retry-After", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		_, err0 := tp.Cobrar(ctx, pedidoPointFalso("TEST-point-limite-1", "k-lim0"))
		l0, ok0 := errors.AsType[*dominio.LimiteMP](err0)
		if !errors.Is(err0, dominio.ErrMPLimite) || !ok0 || l0.Espera != 0 {
			t.Errorf("limite0 = %v, %+v", err0, l0)
		}
		_, err5 := tp.Cobrar(ctx, pedidoPointFalso("TEST-point-limite5-1", "k-lim5"))
		l5, ok5 := errors.AsType[*dominio.LimiteMP](err5)
		if !errors.Is(err5, dominio.ErrMPLimite) || !ok5 || l5.Espera != 5*time.Second {
			t.Errorf("limite5 = %v, %+v", err5, l5)
		}
	})

	t.Run("caído y token sin TEST-", func(t *testing.T) {
		r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
		tp := falso.NuevaTerminalPoint(r)
		if _, err := tp.Cobrar(ctx, pedidoPointFalso("TEST-point-caido-1", "k-cai")); !errors.Is(err, dominio.ErrMPSinConexion) {
			t.Errorf("caído = %v; quiero ErrMPSinConexion", err)
		}
		if _, err := tp.Cobrar(ctx, pedidoPointFalso("real-token", "k-bad")); !errors.Is(err, dominio.ErrMPTokenRechazado) {
			t.Errorf("sin TEST- = %v; quiero ErrMPTokenRechazado", err)
		}
	})
}

// CP-22, RN-14, RNF-13: timeout en Cobrar (sin recibir OrdenID) recuperable por
// Consultar sin provocar un segundo cobro.
func TestTerminalPointFalsa_TimeoutRecuperable_CP22(t *testing.T) {
	r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	tp := falso.NuevaTerminalPoint(r)
	ctx := t.Context()
	tok := registro.Secreto("TEST-point-timeout-ok-1")
	ped := pedidoPointFalso(tok, "k-cp22")

	// Simula timeout al crear la orden (la terminal igual creó/aprobó la orden).
	if _, err := tp.Cobrar(ctx, ped); !errors.Is(err, dominio.ErrMPSinConexion) {
		t.Fatalf("Cobrar = %v; quiero ErrMPSinConexion simulando timeout", err)
	}

	r.Avanzar(10 * time.Second)
	got, err := tp.Consultar(ctx, dominio.PedidoTerminalEstado{
		CuentaCobroID:     3,
		OrdenID:           "",
		ClaveIdempotencia: ped.ClaveIdempotencia,
		Token:             tok,
		PedidoOriginal:    &ped,
	})
	if err != nil {
		t.Fatalf("Consultar(CP-22): %v", err)
	}
	if got.Estado != dominio.TerminalAprobado || got.StatusMP != "processed" || got.OrdenID == "" || got.PagoID == "" {
		t.Errorf("got = %+v; quiero APROBADO recuperado con OrdenID y PagoID", got)
	}
	if calls := tp.LlamadasCobro(); len(calls) != 1 {
		t.Errorf("LlamadasCobro = %d; quiero 1 (sin segundo cobro)", len(calls))
	}
	if cons := tp.LlamadasConsulta(); len(cons) != 1 {
		t.Errorf("LlamadasConsulta = %d; quiero 1", len(cons))
	}
}

// RF-53, RNF-08: modo programable (ProgramarRechazo, FallarCon, ApruebaSiempre).
func TestTerminalPointFalsa_Programable(t *testing.T) {
	r := reloj.NuevoFalso(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	tp := falso.NuevaTerminalPoint(r)
	ctx := t.Context()
	tok := registro.Secreto("TEST-point-prog")
	ped := pedidoPointFalso(tok, "k-prog-1")

	tp.FallarCon(dominio.ErrTerminalNoDisponible)
	if _, err := tp.Cobrar(ctx, ped); !errors.Is(err, dominio.ErrTerminalNoDisponible) {
		t.Fatalf("FallarCon Cobrar = %v; quiero ErrTerminalNoDisponible", err)
	}

	tp.ProgramarRechazo("Fondos insuficientes")
	resp, err := tp.Cobrar(ctx, pedidoPointFalso(tok, "k-prog-2"))
	if err != nil || resp.Estado != dominio.TerminalRechazado || resp.Mensaje != "Fondos insuficientes" {
		t.Fatalf("ProgramarRechazo = %+v, %v", resp, err)
	}

	tp.ApruebaSiempre()
	resp2, err := tp.Cobrar(ctx, pedidoPointFalso(tok, "k-prog-3"))
	if err != nil || resp2.Estado != dominio.TerminalPendiente {
		t.Fatalf("ApruebaSiempre Cobrar = %+v, %v", resp2, err)
	}
	r.Avanzar(10 * time.Second)
	got, err := tp.Consultar(ctx, dominio.PedidoTerminalEstado{
		CuentaCobroID: 3, OrdenID: resp2.OrdenID, ClaveIdempotencia: "k-prog-3", Token: tok,
	})
	if err != nil || got.Estado != dominio.TerminalAprobado {
		t.Errorf("tras ApruebaSiempre Consultar = %+v, %v; quiero APROBADO", got, err)
	}
}
