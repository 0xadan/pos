package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-02, RF-20, RN-21 (T-NUE-20): el Cierre Z cancela los tickets en espera en su misma transacción, con
// auditoría y motivo propio, informa cuántos en la vista previa y guarda la nota del cierre.
func TestCierreZCancelaTicketsEnEspera(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.cont.ConOutbox(e.outbox).ConCancelarEspera(e.pos.CancelarEsperaPorCierre)
	e.prepararProducto("Yerba", 250_000, "7790001000011")
	for range 2 {
		e.escanear("7790001000011", 1)
		if _, err := e.pos.PausarTicketEnCurso(conCaja(t)); err != nil {
			t.Fatal(err)
		}
	}
	previa, err := e.cont.PreviaZ(conCaja(t), 2_000_000)
	if err != nil || previa.TicketsEnEspera != 2 {
		t.Fatalf("previa = %d, %v; quiero 2", previa.TicketsEnEspera, err)
	}
	// Con una nota inválida no se cierra ni se cancela nada.
	if _, err := e.cont.CerrarZConNota(conCaja(t), 2_000_000, 2_000_000, nil, nil, strings.Repeat("a", 201), ""); err == nil {
		t.Fatal("la nota larga tiene que rechazarse")
	}
	if e.contar("SELECT count(*) FROM venta WHERE estado = 'Pausada'") != 2 {
		t.Fatal("no tenía que cancelar nada")
	}
	z, err := e.cont.CerrarZConNota(conCaja(t), 2_000_000, 2_000_000, nil, nil, "  Faltó cambio  ", "")
	if err != nil {
		t.Fatal(err)
	}
	if z.TicketsCancelados != 2 || z.TicketsEnEspera != 0 || z.Nota != "Faltó cambio" {
		t.Fatalf("cierre = %+v", z)
	}
	if e.contar("SELECT count(*) FROM venta WHERE estado = ? AND motivo_cancelacion = 'Cierre de caja'", string(dominio.VentaCancelada)) != 2 ||
		e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO'") != 2 ||
		e.contar("SELECT count(*) FROM item_venta") != 2 {
		t.Fatal("dos canceladas, dos auditorías y ningún ítem borrado")
	}
	l, err := e.cont.ListarCierres(conCaja(t), 1)
	if err != nil || len(l) != 1 || l[0].Nota != "Faltó cambio" {
		t.Fatalf("cierres = %+v, %v", l, err)
	}
	imp, err := e.cont.ImpresionCierre(conCaja(t), z.Resumen.TurnoID, nil)
	if err != nil || imp.TicketsCancelados != 2 || imp.TicketsEnEspera != 0 {
		t.Fatalf("impresión = %+v, %v", imp, err)
	}
}
