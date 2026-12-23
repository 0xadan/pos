package servicio_test

import (
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// RF-20, RN-21 (T-NUE-21): el efectivo del cajón lo ve un Cajero solo con el PIN del Dueño.
func TestVerEfectivoEnCajon(t *testing.T) {
	e := nuevoCCDigital(t, 800_000)
	e.svc.ConPIN(pinFijo{e.dueno})
	cajero := e.cajero("Caro")
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: cajero, Rol: "CAJERO", DispositivoID: e.caja})
	for _, pin := range []string{"", "9999"} {
		if _, err := e.svc.VerEfectivoEnCajon(ctx, registro.Secreto(pin)); err == nil {
			t.Fatalf("con PIN %q tiene que fallar", pin)
		}
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'EFECTIVO_ESPERADO_VISTO'"); n != 0 {
		t.Fatalf("auditorías sin PIN = %d", n)
	}
	esperado, err := e.svc.EfectivoEsperadoTurnoAbierto(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.svc.VerEfectivoEnCajon(ctx, registro.Secreto("1234"))
	if err != nil || got != esperado {
		t.Fatalf("visto = %+v, %v; quiero %+v", got, err, esperado)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'EFECTIVO_ESPERADO_VISTO' AND usuario_id = ? AND autorizado_por = ?", cajero, e.dueno); n != 1 {
		t.Fatalf("auditoría = %d; quiero 1", n)
	}
}
