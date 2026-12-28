package servicio_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
)

// RN-21 RF-47 (auditoría 2026-12-26, B-027): reimprimir el comprobante de un cobro de cuenta queda en la auditoría,
// como la reimpresión de un ticket o de un cierre: sin PIN, con quién lo pidió, de qué cliente y qué cobro. Uno
// anulado no se reimprime y no deja rastro de reimpresión.
func TestReimprimirCobroCC_QuedaAuditado_B027(t *testing.T) {
	e := conPIN(t, 800_000)
	e.reloj.Avanzar(time.Hour)
	pago := e.cobrar(e.efectivo(300_000, 300_000)).Pago.ID
	if n := len(e.auditorias(servicio.AccionCobroCCReimpreso)); n != 0 {
		t.Fatalf("antes de reimprimir hay %d auditorías; quiero 0", n)
	}
	if err := e.svc.ReimprimirCobroCC(conCaja(t), e.cliente, pago); err != nil {
		t.Fatal(err)
	}
	filas := e.auditorias(servicio.AccionCobroCCReimpreso)
	if len(filas) != 1 {
		t.Fatalf("auditorías de reimpresión = %d; quiero 1", len(filas))
	}
	f := filas[0]
	var det struct {
		PagoID    int64 `json:"pago_id"`
		ClienteID int64 `json:"cliente_id"`
	}
	if err := json.Unmarshal([]byte(f.Detalle), &det); err != nil {
		t.Fatal(err)
	}
	if f.UsuarioID != e.dueno || f.AutorizadoPor != nil || f.DispositivoID != e.caja || f.Entidad != "cliente" ||
		f.EntidadID == nil || *f.EntidadID != e.cliente || det.PagoID != pago || det.ClienteID != e.cliente {
		t.Errorf("auditoría = %+v, detalle %+v", f, det)
	}

	e.anular(pago)
	if err := e.svc.ReimprimirCobroCC(conCaja(t), e.cliente, pago); !errors.Is(err, dominio.ErrCobroAnulado) {
		t.Fatalf("reimprimir uno anulado: %v; quiero %v", err, dominio.ErrCobroAnulado)
	}
	if n := len(e.auditorias(servicio.AccionCobroCCReimpreso)); n != 1 {
		t.Errorf("tras el rechazo hay %d auditorías de reimpresión; quiero 1", n)
	}
}
