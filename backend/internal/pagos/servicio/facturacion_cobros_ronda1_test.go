// RF-81 RN-09 RN-23 RN-21 ADR 0041 @PC-3 (T-PC3-11, revisión ronda 1): motivo de rubro, facturar a mano sobre el tope, auditoría
// del pedido, reanudar sin rubro nuevo y baja de la cuenta.
package servicio_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// M2: un ARevisar cuyo rubro dejó de estar habilitado en CUIT_RUBRO dice «rubro_no_habilitado».
func TestMotivoRubroNoHabilitado(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6001", 80_000, e.reloj.Ahora())
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, ?)`, cuit1, db.Fecha(e.reloj.Ahora()))
	cobros, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range cobros {
		if x.ID == c {
			if x.MotivoARevisar != dominio.MotivoRubroNoHabilitado {
				t.Fatalf("motivo = %q; quiero rubro_no_habilitado", x.MotivoARevisar)
			}
			return
		}
	}
	t.Fatal("el cobro no figura en la lista")
}

// F2/M3/P4: facturar a mano rechaza al pedir si el monto llega al tope (>=) o si el tope es ilegible (ADR 0041).
func TestFacturarAManoRechazaTopeEIlegible(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	e.activarFacturacion()
	en := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6101", topeFx, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, en); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("monto == tope = %v; quiero ErrCobroSobreTope", err)
	}
	debajo := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6102", topeFx-1, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, debajo); err != nil {
		t.Fatalf("monto < tope: %v", err)
	}
	e.svc.ConFacturacionCobros(pub, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 0, errors.New("ilegible") })
	otro := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6103", 1_000, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, otro); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("tope ilegible = %v; quiero rechazo (falla cerrado)", err)
	}
	if n := len(pub.lista()); n != 1 {
		t.Errorf("eventos = %d; quiero 1 (solo el de debajo del tope)", n)
	}
	// tope 0 = sin tope
	e.svc.ConFacturacionCobros(pub, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 0, nil })
	if err := e.svc.FacturarCobroAMano(e.ctx, en); err != nil {
		t.Errorf("tope 0 = sin tope: %v", err)
	}
}

// S1: la auditoría del pedido a mano no afirma que haya factura: detalle pedido=true.
func TestFacturarAManoAuditaPedido(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6201", 80_000, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, c); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND json_extract(detalle_json, '$.pedido') = 1`,
		servicio.AccionCobroFacturadoManual); n != 1 {
		t.Errorf("auditorías con pedido=true = %d; quiero 1", n)
	}
}

// D2: reanudar sin mandar rubro conserva el de la cuenta; sin rubro previo sigue exigiéndolo.
func TestReanudarSinRubroNuevo(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 0, pin); err == nil {
		t.Fatal("activar sin rubro previo ni nuevo debía fallar")
	}
	e.activarFacturacion()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 0, pin); err != nil {
		t.Fatal(err)
	}
	cta, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 0, pin)
	if err != nil || !cta.FacturarAutomatico || cta.RubroID == nil || *cta.RubroID != 1 {
		t.Fatalf("reanudar sin rubro = (%+v, %v); quiero activa con el rubro 1", cta, err)
	}
}

// F7: dar de baja la cuenta apaga la facturación automática (como quitar MP); reactivar no la enciende.
func TestBajaCuentaApagaFacturacion(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	if _, err := e.svc.BajaCuenta(e.ctx, e.cuentaMP, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?`, e.cuentaMP); n != 0 {
		t.Fatalf("facturar_automatico tras la baja = %d; quiero 0", n)
	}
	if _, err := e.svc.ReactivarCuenta(e.ctx, e.cuentaMP, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?`, e.cuentaMP); n != 0 {
		t.Errorf("facturar_automatico tras reactivar = %d; quiero 0", n)
	}
}
